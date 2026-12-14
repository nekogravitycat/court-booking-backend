package child

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository persists children and their skill levels. Every child lookup is
// scoped to the guardian, and soft-deleted children are invisible.
type Repository interface {
	// Create inserts the child unless the guardian already has MaxPerUser.
	Create(ctx context.Context, c *Child) error
	Get(ctx context.Context, userID, id string) (*Child, error)
	List(ctx context.Context, userID string) ([]*Child, error)
	Update(ctx context.Context, c *Child) error
	// Delete soft-deletes the child unless it still has an active enrollment
	// with a session that has not ended.
	Delete(ctx context.Context, userID, id string) error

	ListSkillLevels(ctx context.Context, childID string) ([]*SkillLevel, error)
	SetSkillLevel(ctx context.Context, childID, sportID string, level int) (*SkillLevel, error)
	DeleteSkillLevel(ctx context.Context, childID, sportID string) error
}

type pgxRepository struct {
	pool *pgxpool.Pool
}

func NewPgxRepository(pool *pgxpool.Pool) Repository {
	return &pgxRepository{pool: pool}
}

const childColumns = "id, user_id, name, birth_date, gender, created_at, updated_at"

func scanChild(row pgx.Row) (*Child, error) {
	var c Child
	if err := row.Scan(&c.ID, &c.UserID, &c.Name, &c.BirthDate, &c.Gender, &c.CreatedAt, &c.UpdatedAt); err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *pgxRepository) Create(ctx context.Context, c *Child) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// Locking the guardian serializes concurrent creations against the limit.
	if _, err := tx.Exec(ctx, "SELECT id FROM public.users WHERE id = $1 FOR NO KEY UPDATE", c.UserID); err != nil {
		return fmt.Errorf("lock guardian failed: %w", err)
	}
	var count int
	if err := tx.QueryRow(ctx, "SELECT count(*) FROM public.children WHERE user_id = $1 AND is_active", c.UserID).Scan(&count); err != nil {
		return fmt.Errorf("count children failed: %w", err)
	}
	if count >= MaxPerUser {
		return ErrLimitReached
	}
	if err := tx.QueryRow(ctx, `INSERT INTO public.children (user_id, name, birth_date, gender)
		VALUES ($1, $2, $3, $4) RETURNING id, created_at, updated_at`,
		c.UserID, c.Name, c.BirthDate, c.Gender).Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt); err != nil {
		return fmt.Errorf("create child failed: %w", err)
	}
	return tx.Commit(ctx)
}

func (r *pgxRepository) Get(ctx context.Context, userID, id string) (*Child, error) {
	c, err := scanChild(r.pool.QueryRow(ctx,
		"SELECT "+childColumns+" FROM public.children WHERE id = $1 AND user_id = $2 AND is_active", id, userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get child failed: %w", err)
	}
	return c, nil
}

func (r *pgxRepository) List(ctx context.Context, userID string) ([]*Child, error) {
	rows, err := r.pool.Query(ctx,
		"SELECT "+childColumns+" FROM public.children WHERE user_id = $1 AND is_active ORDER BY created_at, id", userID)
	if err != nil {
		return nil, fmt.Errorf("list children failed: %w", err)
	}
	defer rows.Close()
	out := []*Child{}
	for rows.Next() {
		c, err := scanChild(rows)
		if err != nil {
			return nil, fmt.Errorf("scan child failed: %w", err)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *pgxRepository) Update(ctx context.Context, c *Child) error {
	err := r.pool.QueryRow(ctx, `UPDATE public.children SET name = $3, birth_date = $4, gender = $5, updated_at = now()
		WHERE id = $1 AND user_id = $2 AND is_active RETURNING updated_at`,
		c.ID, c.UserID, c.Name, c.BirthDate, c.Gender).Scan(&c.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("update child failed: %w", err)
	}
	return nil
}

func (r *pgxRepository) Delete(ctx context.Context, userID, id string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// Enrollment takes a shared lock on the child, so it cannot slip in between
	// the check below and the delete.
	var locked string
	err = tx.QueryRow(ctx, "SELECT id FROM public.children WHERE id = $1 AND user_id = $2 AND is_active FOR UPDATE", id, userID).Scan(&locked)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("lock child failed: %w", err)
	}
	var enrolled bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM public.enrollments e
		JOIN public.course_sessions s ON s.course_id = e.course_id
		WHERE e.child_id = $1 AND e.status = 'active' AND s.status = 'scheduled' AND s.end_at > now())`, id).Scan(&enrolled); err != nil {
		return fmt.Errorf("check child enrollments failed: %w", err)
	}
	if enrolled {
		return ErrHasEnrollments
	}
	if _, err := tx.Exec(ctx, "UPDATE public.children SET is_active = false, updated_at = now() WHERE id = $1", id); err != nil {
		return fmt.Errorf("delete child failed: %w", err)
	}
	return tx.Commit(ctx)
}

const skillLevelSelect = `SELECT csl.sport_id, s.name, csl.skill_level, sl.label, (s.is_active AND sl.is_active), csl.updated_at
	FROM public.child_skill_levels csl
	JOIN public.sports s ON s.id = csl.sport_id
	JOIN public.skill_levels sl ON sl.sport_id = csl.sport_id AND sl.level = csl.skill_level`

func scanSkillLevel(row pgx.Row) (*SkillLevel, error) {
	var l SkillLevel
	if err := row.Scan(&l.SportID, &l.SportName, &l.SkillLevel, &l.Label, &l.IsActive, &l.UpdatedAt); err != nil {
		return nil, err
	}
	return &l, nil
}

func (r *pgxRepository) ListSkillLevels(ctx context.Context, childID string) ([]*SkillLevel, error) {
	rows, err := r.pool.Query(ctx, skillLevelSelect+" WHERE csl.child_id = $1 ORDER BY s.name, s.id", childID)
	if err != nil {
		return nil, fmt.Errorf("list child skill levels failed: %w", err)
	}
	defer rows.Close()
	out := []*SkillLevel{}
	for rows.Next() {
		l, err := scanSkillLevel(rows)
		if err != nil {
			return nil, fmt.Errorf("scan child skill level failed: %w", err)
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func (r *pgxRepository) SetSkillLevel(ctx context.Context, childID, sportID string, level int) (*SkillLevel, error) {
	if _, err := r.pool.Exec(ctx, `INSERT INTO public.child_skill_levels (child_id, sport_id, skill_level)
		VALUES ($1, $2, $3)
		ON CONFLICT (child_id, sport_id) DO UPDATE SET skill_level = EXCLUDED.skill_level, updated_at = now()`,
		childID, sportID, level); err != nil {
		return nil, fmt.Errorf("set child skill level failed: %w", err)
	}
	l, err := scanSkillLevel(r.pool.QueryRow(ctx, skillLevelSelect+" WHERE csl.child_id = $1 AND csl.sport_id = $2", childID, sportID))
	if err != nil {
		return nil, fmt.Errorf("get child skill level failed: %w", err)
	}
	return l, nil
}

func (r *pgxRepository) DeleteSkillLevel(ctx context.Context, childID, sportID string) error {
	ct, err := r.pool.Exec(ctx, "DELETE FROM public.child_skill_levels WHERE child_id = $1 AND sport_id = $2", childID, sportID)
	if err != nil {
		return fmt.Errorf("delete child skill level failed: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return ErrSkillLevelNotSet
	}
	return nil
}
