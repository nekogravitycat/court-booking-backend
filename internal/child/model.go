// Package child manages the children a user registers in order to enroll them in courses.
package child

import (
	"net/http"
	"time"

	"github.com/nekogravitycat/court-booking-backend/internal/pkg/apperror"
)

var (
	ErrNotFound         = apperror.New(http.StatusNotFound, "child not found")
	ErrInvalidName      = apperror.New(http.StatusBadRequest, "name must contain 1-50 characters")
	ErrLimitReached     = apperror.New(http.StatusConflict, "you can register at most 10 children")
	ErrHasEnrollments   = apperror.New(http.StatusConflict, "this child still has an active course enrollment; cancel it first")
	ErrSkillLevelNotSet = apperror.New(http.StatusNotFound, "skill level not set for this sport")
)

const (
	// MaxPerUser caps the active children of one account.
	MaxPerUser = 10
	// MaxNameLength is the maximum length of a child's name, in characters.
	MaxNameLength = 50
)

// Child is a guardian's child. Removal is a soft delete, so enrollment history keeps its attendee.
type Child struct {
	ID        string
	UserID    string // The guardian
	Name      string
	BirthDate time.Time // Calendar date (UTC midnight)
	Gender    string    // One of the user.Gender* constants
	CreatedAt time.Time
	UpdatedAt time.Time
}

// SkillLevel is the guardian's declaration of a child's level in one sport.
type SkillLevel struct {
	SportID    string
	SportName  string
	SkillLevel int
	Label      string
	IsActive   bool
	UpdatedAt  time.Time
}
