package domain

import (
	"time"

	"github.com/google/uuid"
)

// BoardInvite is a pending invitation to join a board.
type BoardInvite struct {
	ID         uuid.UUID
	BoardID    uuid.UUID
	Email      string
	Role       Role
	TokenHash  []byte
	CreatedBy  uuid.UUID
	ExpiresAt  time.Time
	AcceptedAt *time.Time
	AcceptedBy *uuid.UUID
	RevokedAt  *time.Time
	CreatedAt  time.Time
}

// Pending reports whether the invite can still be accepted at now.
func (i BoardInvite) Pending(now time.Time) bool {
	return i.AcceptedAt == nil && i.RevokedAt == nil && i.ExpiresAt.After(now)
}
