package domain

import (
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	MaxColumnTitleLength     = 100
	MaxCardTitleLength       = 200
	MaxCardDescriptionLength = 20000
	MaxChecklistTextLength   = 500
	MaxCommentBodyLength     = 10000
	MaxTagNameLength         = 40
	MaxCardDepth             = 3
	MaxCardEstimate          = 1_000_000
)

// Column is a list within a board.
type Column struct {
	ID        uuid.UUID
	BoardID   uuid.UUID
	Title     string
	Position  int64
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Card is a board card. Top-level cards have a ColumnID; sub-cards have a
// ParentID and inherit their root card's column.
type Card struct {
	ID          uuid.UUID
	BoardID     uuid.UUID
	ColumnID    *uuid.UUID
	ParentID    *uuid.UUID
	Title       string
	Description string
	Position    int64
	StartAt     *time.Time
	DueAt       *time.Time
	Estimate    *float64
	// BlockedByCardID links this card to one card on the same board. Blocked is
	// derived from that card's completion state and is never stored.
	BlockedByCardID *uuid.UUID
	Blocked         bool
	Done            bool
	AssigneeID      *uuid.UUID
	CreatedBy       uuid.UUID
	ArchivedAt      *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// IsSubCard reports whether the card is nested under another card.
func (c Card) IsSubCard() bool {
	return c.ParentID != nil
}

// ChecklistItem is a lightweight item on a card.
type ChecklistItem struct {
	ID        uuid.UUID
	CardID    uuid.UUID
	Text      string
	Done      bool
	Position  int64
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Comment is a plain-text message attached to a card. AuthorName and
// AuthorEmail are projections joined from users for read responses.
type Comment struct {
	ID              uuid.UUID
	BoardID         uuid.UUID
	CardID          uuid.UUID
	AuthorID        uuid.UUID
	AuthorName      string
	AuthorEmail     string
	AuthorAvatarURL string
	Body            string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// Tag is a board-scoped tag.
type Tag struct {
	ID        uuid.UUID
	BoardID   uuid.UUID
	Name      string
	Color     string
	CreatedAt time.Time
}

// CardTag links a card to a tag.
type CardTag struct {
	CardID uuid.UUID
	TagID  uuid.UUID
}

func NormalizeColumnTitle(title string) string {
	return strings.TrimSpace(title)
}

func ValidateColumnTitle(title string) error {
	if strings.TrimSpace(title) == "" {
		return Invalid("title", "is required")
	}
	if len(title) > MaxColumnTitleLength {
		return Invalid("title", fmt.Sprintf("must be at most %d characters", MaxColumnTitleLength))
	}
	return nil
}

func NormalizeCardTitle(title string) string {
	return strings.TrimSpace(title)
}

func ValidateCardTitle(title string) error {
	if strings.TrimSpace(title) == "" {
		return Invalid("title", "is required")
	}
	if len(title) > MaxCardTitleLength {
		return Invalid("title", fmt.Sprintf("must be at most %d characters", MaxCardTitleLength))
	}
	return nil
}

func ValidateCardDescription(description string) error {
	if len(description) > MaxCardDescriptionLength {
		return Invalid("description", fmt.Sprintf("must be at most %d characters", MaxCardDescriptionLength))
	}
	return nil
}

// ValidateCardSchedule ensures a start date does not fall after its deadline.
func ValidateCardSchedule(startAt, dueAt *time.Time) error {
	if startAt != nil && dueAt != nil && startAt.After(*dueAt) {
		return Invalid("start_at", "must be before or equal to due_at")
	}
	return nil
}

// ValidateCardEstimate ensures the numeric estimate is a finite, non-negative
// number within the supported range.
func ValidateCardEstimate(estimate *float64) error {
	if estimate == nil {
		return nil
	}
	if math.IsNaN(*estimate) || math.IsInf(*estimate, 0) {
		return Invalid("estimate", "must be a finite number")
	}
	if *estimate < 0 {
		return Invalid("estimate", "must be zero or greater")
	}
	if *estimate > MaxCardEstimate {
		return Invalid("estimate", fmt.Sprintf("must be at most %d", MaxCardEstimate))
	}
	return nil
}

func NormalizeChecklistText(text string) string {
	return strings.TrimSpace(text)
}

func ValidateChecklistText(text string) error {
	if strings.TrimSpace(text) == "" {
		return Invalid("text", "is required")
	}
	if len(text) > MaxChecklistTextLength {
		return Invalid("text", fmt.Sprintf("must be at most %d characters", MaxChecklistTextLength))
	}
	return nil
}

func NormalizeCommentBody(body string) string {
	return strings.TrimSpace(body)
}

func ValidateCommentBody(body string) error {
	if strings.TrimSpace(body) == "" {
		return Invalid("body", "is required")
	}
	if len(body) > MaxCommentBodyLength {
		return Invalid("body", fmt.Sprintf("must be at most %d characters", MaxCommentBodyLength))
	}
	return nil
}

func NormalizeTagName(name string) string {
	return strings.TrimSpace(name)
}

func ValidateTagName(name string) error {
	if strings.TrimSpace(name) == "" {
		return Invalid("name", "is required")
	}
	if len(name) > MaxTagNameLength {
		return Invalid("name", fmt.Sprintf("must be at most %d characters", MaxTagNameLength))
	}
	return nil
}

var tagColorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func ValidateTagColor(color string) error {
	if !tagColorPattern.MatchString(color) {
		return Invalid("color", "must be a hex color like #36b37e")
	}
	return nil
}
