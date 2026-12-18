package app

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

const (
	defaultNotificationPageSize = 25
	maxNotificationPageSize     = 100
)

// NotificationServiceConfig wires the in-app notification center.
type NotificationServiceConfig struct {
	Notifications NotificationRepository
	IDs           IDGenerator
	Clock         Clock
	Publisher     Publisher
	// Push is optional; when set, notifications are also delivered to the
	// user's registered browser endpoints.
	Push Pusher
}

// NotificationService creates, lists, and reads per-recipient notifications.
type NotificationService struct {
	notifications NotificationRepository
	ids           IDGenerator
	clock         Clock
	publisher     Publisher
	push          Pusher
}

// NewNotificationService validates dependencies.
func NewNotificationService(cfg NotificationServiceConfig) (*NotificationService, error) {
	if cfg.Notifications == nil || cfg.IDs == nil || cfg.Clock == nil {
		return nil, fmt.Errorf("notification service: notifications, ids, and clock are required")
	}
	return &NotificationService{
		notifications: cfg.Notifications,
		ids:           cfg.IDs,
		clock:         cfg.Clock,
		publisher:     cfg.Publisher,
		push:          cfg.Push,
	}, nil
}

// NotificationPage is one page of notifications plus the unread total.
type NotificationPage struct {
	Items  []domain.Notification
	Unread int
	Total  int
}

// List returns the caller's notifications, newest first.
func (s *NotificationService) List(ctx context.Context, actor Identity, limit, offset int) (NotificationPage, error) {
	if !actor.CanRead() {
		return NotificationPage{}, domain.ErrForbidden
	}
	limit = normalizeNotificationLimit(limit)
	if offset < 0 {
		offset = 0
	}
	items, err := s.notifications.NotificationsByUser(ctx, actor.UserID, limit, offset)
	if err != nil {
		return NotificationPage{}, err
	}
	unread, err := s.notifications.UnreadNotificationCount(ctx, actor.UserID)
	if err != nil {
		return NotificationPage{}, err
	}
	return NotificationPage{Items: items, Unread: unread, Total: offset + len(items)}, nil
}

// MarkRead marks one of the caller's notifications read.
func (s *NotificationService) MarkRead(ctx context.Context, actor Identity, id uuid.UUID) error {
	if !actor.CanWrite() {
		return domain.ErrForbidden
	}
	return s.notifications.MarkNotificationRead(ctx, actor.UserID, id, s.clock.Now())
}

// MarkAllRead clears all unread notifications for the caller.
func (s *NotificationService) MarkAllRead(ctx context.Context, actor Identity) error {
	if !actor.CanWrite() {
		return domain.ErrForbidden
	}
	return s.notifications.MarkAllNotificationsRead(ctx, actor.UserID, s.clock.Now())
}

// Preferences returns every kind with its effective default.
func (s *NotificationService) Preferences(ctx context.Context, actor Identity) ([]domain.NotificationPreference, error) {
	stored, err := s.notifications.NotificationPreferences(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}
	preferences := make([]domain.NotificationPreference, 0, len(domain.NotificationKinds))
	for _, kind := range domain.NotificationKinds {
		enabled := domain.DefaultNotificationEnabled(kind)
		if value, ok := stored[kind]; ok {
			enabled = value
		}
		preferences = append(preferences, domain.NotificationPreference{
			UserID: actor.UserID, Kind: kind, Enabled: enabled,
		})
	}
	return preferences, nil
}

// SetPreference toggles one notification kind for the caller.
func (s *NotificationService) SetPreference(ctx context.Context, actor Identity, kind string, enabled bool) error {
	if err := domain.ValidateNotificationKind(kind); err != nil {
		return err
	}
	return s.notifications.SetNotificationPreference(ctx, actor.UserID, kind, enabled, s.clock.Now())
}

// NotifyMentions implements MentionNotifier.
func (s *NotificationService) NotifyMentions(ctx context.Context, actor Identity, boardID, cardID uuid.UUID, source string, userIDs []uuid.UUID) error {
	s.notify(ctx, actor, userIDs, domain.NotificationMention, map[string]any{
		"board_id":   boardID.String(),
		"card_id":    cardID.String(),
		"source":     source,
		"actor_id":   actor.UserID.String(),
		"actor_name": actor.DisplayName,
	})
	return nil
}

// NotifyAssigned tells a new assignee about a card.
func (s *NotificationService) NotifyAssigned(ctx context.Context, actor Identity, boardID, cardID, assigneeID uuid.UUID, cardTitle string) {
	s.notify(ctx, actor, []uuid.UUID{assigneeID}, domain.NotificationAssigned, map[string]any{
		"board_id":   boardID.String(),
		"card_id":    cardID.String(),
		"card_title": cardTitle,
		"actor_id":   actor.UserID.String(),
		"actor_name": actor.DisplayName,
	})
}

// NotifyComment tells a card's creator and assignee about a new comment.
func (s *NotificationService) NotifyComment(ctx context.Context, actor Identity, boardID, cardID uuid.UUID, recipients []uuid.UUID, commentID uuid.UUID, body string) {
	s.notify(ctx, actor, recipients, domain.NotificationComment, map[string]any{
		"board_id":   boardID.String(),
		"card_id":    cardID.String(),
		"comment_id": commentID.String(),
		"body":       body,
		"actor_id":   actor.UserID.String(),
		"actor_name": actor.DisplayName,
	})
}

// NotifyBoardAdded tells a user they were added to a board.
func (s *NotificationService) NotifyBoardAdded(ctx context.Context, actor Identity, boardID, userID uuid.UUID, boardName string) {
	s.notify(ctx, actor, []uuid.UUID{userID}, domain.NotificationBoardAdded, map[string]any{
		"board_id":   boardID.String(),
		"board_name": boardName,
		"actor_id":   actor.UserID.String(),
		"actor_name": actor.DisplayName,
	})
}

// NotifyBlockingCompleted tells owners of blocked cards that a blocker finished.
func (s *NotificationService) NotifyBlockingCompleted(ctx context.Context, actor Identity, boardID, completedCardID uuid.UUID, recipients []uuid.UUID, completedTitle string) {
	s.notify(ctx, actor, recipients, domain.NotificationBlockingCompleted, map[string]any{
		"board_id":   boardID.String(),
		"card_id":    completedCardID.String(),
		"card_title": completedTitle,
		"actor_id":   actor.UserID.String(),
		"actor_name": actor.DisplayName,
	})
}

// NotifyDue tells an assignee a card is due today or overdue.
func (s *NotificationService) NotifyDue(ctx context.Context, actor Identity, boardID, cardID, assigneeID uuid.UUID, cardTitle string, overdue bool) {
	kind := domain.NotificationDueToday
	if overdue {
		kind = domain.NotificationOverdue
	}
	s.notify(ctx, actor, []uuid.UUID{assigneeID}, kind, map[string]any{
		"board_id":   boardID.String(),
		"card_id":    cardID.String(),
		"card_title": cardTitle,
		"actor_id":   actor.UserID.String(),
		"actor_name": actor.DisplayName,
	})
}

func (s *NotificationService) notify(ctx context.Context, actor Identity, recipients []uuid.UUID, kind string, payload map[string]any) {
	seen := make(map[uuid.UUID]bool, len(recipients))
	for _, userID := range recipients {
		if userID == actor.UserID || seen[userID] {
			continue
		}
		seen[userID] = true
		s.notifyOne(ctx, actor, userID, kind, payload)
	}
}

func (s *NotificationService) notifyOne(ctx context.Context, actor Identity, userID uuid.UUID, kind string, payload map[string]any) {
	if userID == actor.UserID {
		return
	}
	preferences, err := s.notifications.NotificationPreferences(ctx, userID)
	if err != nil {
		return
	}
	enabled := domain.DefaultNotificationEnabled(kind)
	if value, ok := preferences[kind]; ok {
		enabled = value
	}
	if !enabled {
		return
	}
	id, err := s.ids.New()
	if err != nil {
		return
	}
	notification := domain.Notification{
		ID:        id,
		UserID:    userID,
		Kind:      kind,
		Payload:   payload,
		CreatedAt: s.clock.Now(),
	}
	if err := s.notifications.CreateNotification(ctx, notification); err != nil {
		return
	}
	unread, _ := s.notifications.UnreadNotificationCount(ctx, userID)
	if s.push != nil {
		pushCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		go func(userID uuid.UUID, notification domain.Notification) {
			defer cancel()
			_ = s.push.PushNotification(pushCtx, userID, notification)
		}(userID, notification)
	}
	if s.publisher != nil {
		_ = s.publisher.PublishUser(ctx, UserEvent{
			V:       1,
			Type:    EventNotificationCreated,
			UserID:  userID,
			ActorID: actor.UserID,
			At:      s.clock.Now(),
			Data: map[string]any{
				"notification": notification,
				"unread":       unread,
			},
		})
	}
}

func chatPreview(body string) string {
	text := strings.TrimSpace(domain.RenderMentions(body))
	runes := []rune(text)
	if len(runes) > 140 {
		return string(runes[:140]) + "…"
	}
	return text
}

// NotifyBoardChat sends chat notifications to board members. Chat notifications
// are opt-in; explicitly mentioned members use the mention preference instead.
func (s *NotificationService) NotifyBoardChat(ctx context.Context, actor Identity, boardID uuid.UUID, boardName string, recipients, mentions []uuid.UUID, body string) {
	payload := map[string]any{
		"board_id":   boardID.String(),
		"board_name": boardName,
		"chat":       "board",
		"source":     "board_chat",
		"body":       chatPreview(body),
		"actor_id":   actor.UserID.String(),
		"actor_name": actor.DisplayName,
	}
	s.notifyChat(ctx, actor, recipients, mentions, domain.NotificationBoardChat, payload)
}

// NotifySpaceChat sends chat notifications to space members. Chat notifications
// are opt-in; explicitly mentioned members use the mention preference instead.
func (s *NotificationService) NotifySpaceChat(ctx context.Context, actor Identity, spaceID uuid.UUID, spaceName string, recipients, mentions []uuid.UUID, body string) {
	payload := map[string]any{
		"space_id":   spaceID.String(),
		"space_name": spaceName,
		"chat":       "space",
		"source":     "space_chat",
		"body":       chatPreview(body),
		"actor_id":   actor.UserID.String(),
		"actor_name": actor.DisplayName,
	}
	s.notifyChat(ctx, actor, recipients, mentions, domain.NotificationSpaceChat, payload)
}

func (s *NotificationService) notifyChat(ctx context.Context, actor Identity, recipients, mentions []uuid.UUID, kind string, payload map[string]any) {
	mentioned := make(map[uuid.UUID]bool, len(mentions))
	for _, userID := range mentions {
		mentioned[userID] = true
	}
	seen := make(map[uuid.UUID]bool, len(recipients))
	for _, userID := range recipients {
		if userID == actor.UserID || seen[userID] {
			continue
		}
		seen[userID] = true
		notificationKind := kind
		if mentioned[userID] {
			notificationKind = domain.NotificationMention
		}
		s.notifyOne(ctx, actor, userID, notificationKind, payload)
	}
}

func normalizeNotificationLimit(limit int) int {
	if limit <= 0 {
		return defaultNotificationPageSize
	}
	if limit > maxNotificationPageSize {
		return maxNotificationPageSize
	}
	return limit
}

// CardNotifications receives card lifecycle events. ContentService depends on
// this narrow surface; the notification service implements it.
type CardNotifications interface {
	NotifyAssigned(ctx context.Context, actor Identity, boardID, cardID, assigneeID uuid.UUID, cardTitle string)
	NotifyComment(ctx context.Context, actor Identity, boardID, cardID uuid.UUID, recipients []uuid.UUID, commentID uuid.UUID, body string)
	NotifyBlockingCompleted(ctx context.Context, actor Identity, boardID, completedCardID uuid.UUID, recipients []uuid.UUID, completedTitle string)
	NotifyDue(ctx context.Context, actor Identity, boardID, cardID, assigneeID uuid.UUID, cardTitle string, overdue bool)
}

// BoardNotifications receives board-membership events.
type BoardNotifications interface {
	NotifyBoardAdded(ctx context.Context, actor Identity, boardID, userID uuid.UUID, boardName string)
}

// ChatNotifications receives board and space chat messages.
type ChatNotifications interface {
	NotifyBoardChat(ctx context.Context, actor Identity, boardID uuid.UUID, boardName string, recipients, mentions []uuid.UUID, body string)
	NotifySpaceChat(ctx context.Context, actor Identity, spaceID uuid.UUID, spaceName string, recipients, mentions []uuid.UUID, body string)
}
