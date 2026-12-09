package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

type notifRepo struct {
	NotificationRepository
	byUser      map[uuid.UUID][]domain.Notification
	preferences map[uuid.UUID]map[string]bool
	read        map[uuid.UUID]bool
}

func (r *notifRepo) CreateNotification(_ context.Context, notification domain.Notification) error {
	if r.byUser == nil {
		r.byUser = make(map[uuid.UUID][]domain.Notification)
	}
	r.byUser[notification.UserID] = append([]domain.Notification{notification}, r.byUser[notification.UserID]...)
	return nil
}

func (r *notifRepo) NotificationsByUser(_ context.Context, userID uuid.UUID, _, _ int) ([]domain.Notification, error) {
	return r.byUser[userID], nil
}

func (r *notifRepo) UnreadNotificationCount(_ context.Context, userID uuid.UUID) (int, error) {
	count := 0
	for _, notification := range r.byUser[userID] {
		if notification.ReadAt == nil {
			count++
		}
	}
	return count, nil
}

func (r *notifRepo) NotificationPreferences(_ context.Context, userID uuid.UUID) (map[string]bool, error) {
	return r.preferences[userID], nil
}

func (r *notifRepo) SetNotificationPreference(_ context.Context, userID uuid.UUID, kind string, enabled bool, _ time.Time) error {
	if r.preferences == nil {
		r.preferences = make(map[uuid.UUID]map[string]bool)
	}
	if r.preferences[userID] == nil {
		r.preferences[userID] = make(map[string]bool)
	}
	r.preferences[userID][kind] = enabled
	return nil
}

func (r *notifRepo) MarkNotificationRead(_ context.Context, userID, id uuid.UUID, at time.Time) error {
	for index, notification := range r.byUser[userID] {
		if notification.ID == id {
			readAt := at
			r.byUser[userID][index].ReadAt = &readAt
			return nil
		}
	}
	return domain.ErrNotFound
}

func (r *notifRepo) MarkAllNotificationsRead(_ context.Context, userID uuid.UUID, at time.Time) error {
	for index := range r.byUser[userID] {
		if r.byUser[userID][index].ReadAt == nil {
			readAt := at
			r.byUser[userID][index].ReadAt = &readAt
		}
	}
	return nil
}

func newNotificationFixture(t *testing.T) (*NotificationService, *notifRepo, *chatPublisher) {
	t.Helper()
	repo := &notifRepo{}
	publisher := &chatPublisher{}
	service, err := NewNotificationService(NotificationServiceConfig{
		Notifications: repo,
		IDs:           uuidGenerator{},
		Clock:         chatClock(time.Unix(1_800_000_000, 0)),
		Publisher:     publisher,
	})
	if err != nil {
		t.Fatalf("new notification service: %v", err)
	}
	return service, repo, publisher
}

func TestNotificationMentionsDedupeAndExcludeActor(t *testing.T) {
	service, repo, publisher := newNotificationFixture(t)
	actorID := uuid.New()
	recipient := uuid.New()
	actor := Identity{UserID: actorID, DisplayName: "Alice", Kind: domain.AuthKindSession}
	boardID, cardID := uuid.New(), uuid.New()
	if err := service.NotifyMentions(context.Background(), actor, boardID, cardID, "comment", []uuid.UUID{recipient, recipient, actorID}); err != nil {
		t.Fatalf("notify: %v", err)
	}
	if len(repo.byUser[recipient]) != 1 {
		t.Fatalf("recipient notifications = %d", len(repo.byUser[recipient]))
	}
	if len(repo.byUser[actorID]) != 0 {
		t.Fatal("actor received their own mention")
	}
	if len(publisher.userEvents) != 1 || publisher.userEvents[0].UserID != recipient {
		t.Fatalf("user events = %#v", publisher.userEvents)
	}
}

func TestNotificationPreferenceDisablesKind(t *testing.T) {
	service, repo, _ := newNotificationFixture(t)
	actor := Identity{UserID: uuid.New(), Kind: domain.AuthKindSession}
	recipient := uuid.New()
	repo.preferences = map[uuid.UUID]map[string]bool{recipient: {domain.NotificationMention: false}}
	if err := service.NotifyMentions(context.Background(), actor, uuid.New(), uuid.New(), "comment", []uuid.UUID{recipient}); err != nil {
		t.Fatalf("notify: %v", err)
	}
	if len(repo.byUser[recipient]) != 0 {
		t.Fatal("disabled kind created a notification")
	}
}

func TestNotificationMarkReadScoped(t *testing.T) {
	service, repo, _ := newNotificationFixture(t)
	actor := Identity{UserID: uuid.New(), Kind: domain.AuthKindSession}
	target := uuid.New()
	repo.byUser = map[uuid.UUID][]domain.Notification{
		actor.UserID: {{ID: uuid.New(), UserID: actor.UserID, Kind: domain.NotificationAssigned}},
	}
	if err := service.MarkRead(context.Background(), actor, target); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("cross-user mark read error = %v", err)
	}
}
