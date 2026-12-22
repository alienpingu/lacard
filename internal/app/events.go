package app

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Realtime event types.
const (
	EventBoardUpdated        = "board.updated"
	EventBoardDeleted        = "board.deleted"
	EventBoardMembersUpdated = "board.members_updated"

	EventColumnCreated = "column.created"
	EventColumnUpdated = "column.updated"
	EventColumnMoved   = "column.moved"
	EventColumnDeleted = "column.deleted"

	EventCardCreated     = "card.created"
	EventCardUpdated     = "card.updated"
	EventCardMoved       = "card.moved"
	EventCardDeleted     = "card.deleted"
	EventCardTagsUpdated = "card.tags_updated"

	EventChecklistCreated = "checklist.created"
	EventChecklistUpdated = "checklist.updated"
	EventChecklistDeleted = "checklist.deleted"

	EventCommentCreated = "comment.created"
	EventCommentUpdated = "comment.updated"
	EventCommentDeleted = "comment.deleted"

	EventTagCreated = "tag.created"
	EventTagUpdated = "tag.updated"
	EventTagDeleted = "tag.deleted"

	EventCustomFieldCreated = "custom_field.created"
	EventCustomFieldUpdated = "custom_field.updated"
	EventCustomFieldDeleted = "custom_field.deleted"

	EventCardCustomFieldsUpdated = "card.custom_fields_updated"

	// Live-session events are ephemeral. They never bump boards.version, so
	// clients handle them before version gating.
	EventCursorMoved = "cursor.moved"

	EventChatMessage         = "chat.message"
	EventSpaceChatMessage    = "space.chat.message"
	EventNotificationCreated = "notification.created"
)

// BoardEvent is the realtime envelope published to board:<id>.
type BoardEvent struct {
	V            int            `json:"v"`
	Type         string         `json:"type"`
	BoardID      uuid.UUID      `json:"board_id"`
	BoardVersion int64          `json:"board_version"`
	ActorID      uuid.UUID      `json:"actor_id"`
	At           time.Time      `json:"at"`
	Data         map[string]any `json:"data,omitempty"`
}

// UserEvent is the realtime envelope published to user:<id>.
type UserEvent struct {
	V       int            `json:"v"`
	Type    string         `json:"type"`
	UserID  uuid.UUID      `json:"user_id"`
	ActorID uuid.UUID      `json:"actor_id"`
	At      time.Time      `json:"at"`
	Data    map[string]any `json:"data,omitempty"`
}

// Publisher fans board and user events out to connected clients.
// Implementations must be best-effort: a publish failure never fails the
// business write.
type Publisher interface {
	PublishBoard(ctx context.Context, event BoardEvent) error
	PublishUser(ctx context.Context, event UserEvent) error
}
