package child

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/nekogravitycat/court-booking-backend/internal/skilllevel"
	"github.com/nekogravitycat/court-booking-backend/internal/sports"
	"github.com/nekogravitycat/court-booking-backend/internal/user"
)

// CreateRequest carries a new child. BirthDate is "YYYY-MM-DD".
type CreateRequest struct {
	Name      string
	BirthDate string
	Gender    string
}

// UpdateRequest is a partial update; nil fields are unchanged.
type UpdateRequest struct {
	Name      *string
	BirthDate *string
	Gender    *string
}

// Service manages a guardian's children. userID is always the guardian, so no
// call can reach another account's child.
type Service interface {
	Create(ctx context.Context, userID string, req CreateRequest) (*Child, error)
	Get(ctx context.Context, userID, id string) (*Child, error)
	List(ctx context.Context, userID string) ([]*Child, error)
	Update(ctx context.Context, userID, id string, req UpdateRequest) (*Child, error)
	Delete(ctx context.Context, userID, id string) error

	ListSkillLevels(ctx context.Context, userID, childID string) ([]*SkillLevel, error)
	SetSkillLevel(ctx context.Context, userID, childID, sportID string, level int) (*SkillLevel, error)
	DeleteSkillLevel(ctx context.Context, userID, childID, sportID string) error
}

type service struct {
	repo   Repository
	sports sports.Service
	levels skilllevel.Service
}

func NewService(repo Repository, sportsService sports.Service, skillLevelService skilllevel.Service) Service {
	return &service{repo: repo, sports: sportsService, levels: skillLevelService}
}

func normalizeName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > MaxNameLength {
		return "", ErrInvalidName
	}
	return name, nil
}

func (s *service) Create(ctx context.Context, userID string, req CreateRequest) (*Child, error) {
	name, err := normalizeName(req.Name)
	if err != nil {
		return nil, err
	}
	birth, err := user.ParseBirthDate(req.BirthDate)
	if err != nil {
		return nil, err
	}
	if !user.IsValidGender(req.Gender) {
		return nil, user.ErrInvalidGender
	}
	c := &Child{UserID: userID, Name: name, BirthDate: birth, Gender: req.Gender}
	if err := s.repo.Create(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *service) Get(ctx context.Context, userID, id string) (*Child, error) {
	return s.repo.Get(ctx, userID, id)
}

func (s *service) List(ctx context.Context, userID string) ([]*Child, error) {
	return s.repo.List(ctx, userID)
}

func (s *service) Update(ctx context.Context, userID, id string, req UpdateRequest) (*Child, error) {
	c, err := s.repo.Get(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	if req.Name != nil {
		if c.Name, err = normalizeName(*req.Name); err != nil {
			return nil, err
		}
	}
	if req.BirthDate != nil {
		if c.BirthDate, err = user.ParseBirthDate(*req.BirthDate); err != nil {
			return nil, err
		}
	}
	if req.Gender != nil {
		if !user.IsValidGender(*req.Gender) {
			return nil, user.ErrInvalidGender
		}
		c.Gender = *req.Gender
	}
	if err := s.repo.Update(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *service) Delete(ctx context.Context, userID, id string) error {
	return s.repo.Delete(ctx, userID, id)
}

func (s *service) ListSkillLevels(ctx context.Context, userID, childID string) ([]*SkillLevel, error) {
	if _, err := s.repo.Get(ctx, userID, childID); err != nil {
		return nil, err
	}
	return s.repo.ListSkillLevels(ctx, childID)
}

// SetSkillLevel applies the same rules as an account's own declaration: the
// sport must be active and the level defined and active on its scale.
func (s *service) SetSkillLevel(ctx context.Context, userID, childID, sportID string, level int) (*SkillLevel, error) {
	if _, err := s.repo.Get(ctx, userID, childID); err != nil {
		return nil, err
	}
	sport, err := s.sports.GetByID(ctx, sportID)
	if err != nil {
		return nil, err
	}
	if !sport.IsActive {
		return nil, user.ErrSportInactive
	}
	sl, err := s.levels.GetBySportAndLevel(ctx, sportID, level)
	if errors.Is(err, skilllevel.ErrNotFound) {
		return nil, user.ErrInvalidSkillLevel
	}
	if err != nil {
		return nil, err
	}
	if !sl.IsActive {
		return nil, user.ErrInvalidSkillLevel
	}
	return s.repo.SetSkillLevel(ctx, childID, sportID, level)
}

func (s *service) DeleteSkillLevel(ctx context.Context, userID, childID, sportID string) error {
	if _, err := s.repo.Get(ctx, userID, childID); err != nil {
		return err
	}
	return s.repo.DeleteSkillLevel(ctx, childID, sportID)
}
