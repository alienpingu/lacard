package domain

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

const (
	MaxFacilitationTimerSeconds = 24 * 60 * 60
	MaxVotesPerMember           = 100
)

// FacilitationTimer is the shared countdown for a board session.
type FacilitationTimer struct {
	Running         bool       `json:"running"`
	DurationSeconds int        `json:"duration_seconds"`
	EndsAt          *time.Time `json:"ends_at,omitempty"`
}

// RemainingSeconds reports the seconds left at now, or the paused duration.
func (t FacilitationTimer) RemainingSeconds(now time.Time) int {
	if t.Running {
		if t.EndsAt == nil {
			return 0
		}
		remaining := int(t.EndsAt.Sub(now).Seconds())
		if remaining < 0 {
			return 0
		}
		return remaining
	}
	return t.DurationSeconds
}

// FacilitationSpotlight points every client at one card or column.
type FacilitationSpotlight struct {
	CardID   *uuid.UUID `json:"card_id,omitempty"`
	ColumnID *uuid.UUID `json:"column_id,omitempty"`
}

// FacilitationState is the live facilitation state of one board.
type FacilitationState struct {
	BoardID   uuid.UUID              `json:"board_id"`
	Timer     FacilitationTimer      `json:"timer"`
	Locked    bool                   `json:"locked"`
	Private   bool                   `json:"private"`
	Spotlight *FacilitationSpotlight `json:"spotlight,omitempty"`
	UpdatedAt time.Time              `json:"updated_at"`
}

// Clone returns a deep copy so the in-memory store never leaks maps.
func (s FacilitationState) Clone() FacilitationState {
	clone := s
	if s.Timer.EndsAt != nil {
		endsAt := *s.Timer.EndsAt
		clone.Timer.EndsAt = &endsAt
	}
	if s.Spotlight != nil {
		spotlight := *s.Spotlight
		if s.Spotlight.CardID != nil {
			value := *s.Spotlight.CardID
			spotlight.CardID = &value
		}
		if s.Spotlight.ColumnID != nil {
			value := *s.Spotlight.ColumnID
			spotlight.ColumnID = &value
		}
		clone.Spotlight = &spotlight
	}
	return clone
}

// ValidateFacilitationTimer checks a requested countdown duration.
func ValidateFacilitationTimer(seconds int) error {
	if seconds < 1 {
		return Invalid("duration_seconds", "must be at least 1")
	}
	if seconds > MaxFacilitationTimerSeconds {
		return Invalid("duration_seconds", fmt.Sprintf("must be at most %d", MaxFacilitationTimerSeconds))
	}
	return nil
}
