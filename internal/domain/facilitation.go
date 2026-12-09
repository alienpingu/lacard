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

// VoteRound holds one dot-voting round. Votes maps member -> card -> count.
type VoteRound struct {
	Active         bool                            `json:"active"`
	VotesPerMember int                             `json:"votes_per_member"`
	Votes          map[uuid.UUID]map[uuid.UUID]int `json:"votes"`
}

// VotesUsed returns the number of votes a member has allocated.
func (r VoteRound) VotesUsed(userID uuid.UUID) int {
	used := 0
	for _, count := range r.Votes[userID] {
		used += count
	}
	return used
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
	Voting    VoteRound              `json:"voting"`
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
	clone.Voting.Votes = make(map[uuid.UUID]map[uuid.UUID]int, len(s.Voting.Votes))
	for user, cards := range s.Voting.Votes {
		clone.Voting.Votes[user] = make(map[uuid.UUID]int, len(cards))
		for card, count := range cards {
			clone.Voting.Votes[user][card] = count
		}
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

// ValidateVotesPerMember checks a requested dot-voting budget.
func ValidateVotesPerMember(votes int) error {
	if votes < 1 {
		return Invalid("votes_per_member", "must be at least 1")
	}
	if votes > MaxVotesPerMember {
		return Invalid("votes_per_member", fmt.Sprintf("must be at most %d", MaxVotesPerMember))
	}
	return nil
}
