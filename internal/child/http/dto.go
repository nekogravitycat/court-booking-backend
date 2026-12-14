package http

import (
	"time"

	"github.com/nekogravitycat/court-booking-backend/internal/child"
	"github.com/nekogravitycat/court-booking-backend/internal/user"
)

// CreateChildRequest is the body of POST /me/children.
type CreateChildRequest struct {
	Name      string `json:"name" binding:"required"`
	BirthDate string `json:"birth_date" binding:"required"`
	Gender    string `json:"gender" binding:"required,oneof=male female other"`
}

// UpdateChildRequest is the body of PATCH /me/children/{id}.
type UpdateChildRequest struct {
	Name      *string `json:"name"`
	BirthDate *string `json:"birth_date"`
	Gender    *string `json:"gender" binding:"omitempty,oneof=male female other"`
}

type ChildURI struct {
	ID string `uri:"id" binding:"required,uuid"`
}

type ChildSportURI struct {
	ID      string `uri:"id" binding:"required,uuid"`
	SportID string `uri:"sport_id" binding:"required,uuid"`
}

type SetSkillLevelBody struct {
	SkillLevel int `json:"skill_level" binding:"required,min=1,max=100"`
}

type ChildResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	BirthDate string    `json:"birth_date"`
	Age       int       `json:"age"`
	Gender    string    `json:"gender"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func NewChildResponse(c *child.Child) ChildResponse {
	return ChildResponse{
		ID: c.ID, Name: c.Name, BirthDate: c.BirthDate.Format("2006-01-02"), Age: user.AgeOn(c.BirthDate, time.Now()),
		Gender: c.Gender, CreatedAt: c.CreatedAt.UTC(), UpdatedAt: c.UpdatedAt.UTC(),
	}
}

type SkillLevelResponse struct {
	SportID    string    `json:"sport_id"`
	SportName  string    `json:"sport_name"`
	SkillLevel int       `json:"skill_level"`
	Label      string    `json:"label"`
	IsActive   bool      `json:"is_active"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func NewSkillLevelResponse(l *child.SkillLevel) SkillLevelResponse {
	return SkillLevelResponse{
		SportID: l.SportID, SportName: l.SportName, SkillLevel: l.SkillLevel, Label: l.Label,
		IsActive: l.IsActive, UpdatedAt: l.UpdatedAt.UTC(),
	}
}
