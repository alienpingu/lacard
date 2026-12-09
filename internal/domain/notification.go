package domain

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Notification kinds. Kinds double as preference keys.
const (
	NotificationAssigned          = "assigned"
	NotificationDueToday          = "due_today"
	NotificationOverdue           = "overdue"
	NotificationComment           = "comment"
	NotificationMention           = "mention"
	NotificationBoardAdded        = "board_added"
	NotificationBlockingCompleted = "blocking_completed"
)

// NotificationKinds lists every kind a user can enable or disable.
var NotificationKinds = []string{
	NotificationAssigned,
	NotificationDueToday,
	NotificationOverdue,
	NotificationComment,
	NotificationMention,
	NotificationBoardAdded,
	NotificationBlockingCompleted,
}

// ValidNotificationKind reports whether kind is supported.
func ValidNotificationKind(kind string) bool {
	for _, candidate := range NotificationKinds {
		if candidate == kind {
			return true
		}
	}
	return false
}

// ValidateNotificationKind rejects unknown kinds.
func ValidateNotificationKind(kind string) error {
	if !ValidNotificationKind(kind) {
		return Invalid("kind", fmt.Sprintf("must be one of %v", NotificationKinds))
	}
	return nil
}

// Notification is one in-app event scoped to a recipient.
type Notification struct {
	ID        uuid.UUID      `json:"id"`
	UserID    uuid.UUID      `json:"user_id"`
	Kind      string         `json:"kind"`
	Payload   map[string]any `json:"payload"`
	ReadAt    *time.Time     `json:"read_at,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
}

// NotificationPreference toggles one kind for one user.
type NotificationPreference struct {
	UserID  uuid.UUID `json:"user_id"`
	Kind    string    `json:"kind"`
	Enabled bool      `json:"enabled"`
}
