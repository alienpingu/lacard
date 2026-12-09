package domain

import (
	"time"

	"github.com/google/uuid"
)

// MemberTag is a board-scoped label assignable to board members.
type MemberTag struct {
	ID        uuid.UUID `json:"id"`
	BoardID   uuid.UUID `json:"board_id"`
	Name      string    `json:"name"`
	Color     string    `json:"color"`
	CreatedAt time.Time `json:"created_at"`
}

// MemberTagAssignment links one member tag to one board member.
type MemberTagAssignment struct {
	BoardID   uuid.UUID `json:"board_id"`
	TagID     uuid.UUID `json:"tag_id"`
	UserID    uuid.UUID `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
}
