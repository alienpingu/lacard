package app

import (
	"context"

	"github.com/google/uuid"
)

// MentionNotifier receives @mention events from card text and comments. The
// implementation is wired in the notifications milestone; until then a no-op
// keeps mentions usable.
type MentionNotifier interface {
	NotifyMentions(ctx context.Context, actor Identity, boardID, cardID uuid.UUID, source string, userIDs []uuid.UUID) error
}

// NoopMentionNotifier discards mention events.
type NoopMentionNotifier struct{}

// NotifyMentions implements MentionNotifier.
func (NoopMentionNotifier) NotifyMentions(context.Context, Identity, uuid.UUID, uuid.UUID, string, []uuid.UUID) error {
	return nil
}
