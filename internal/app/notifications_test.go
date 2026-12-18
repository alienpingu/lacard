package app

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

type notifPusher struct {
	mu     sync.Mutex
	users  []uuid.UUID
	notifs []domain.Notification
}

func (p *notifPusher) PushNotification(_ context.Context, userID uuid.UUID, notification domain.Notification) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.users = append(p.users, userID)
	p.notifs = append(p.notifs, notification)
	return nil
}

func (p *notifPusher) snapshot() ([]uuid.UUID, []domain.Notification) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]uuid.UUID(nil), p.users...), append([]domain.Notification(nil), p.notifs...)
}

func waitForPushCount(t *testing.T, p *notifPusher, want int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		users, _ := p.snapshot()
		if len(users) >= want {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	users, _ := p.snapshot()
	t.Fatalf("push count = %d, want %d", len(users), want)
}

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

func TestNotificationChatOptInDefaultsMentionsAndPush(t *testing.T) {
	service, repo, publisher := newNotificationFixture(t)
	pusher := &notifPusher{}
	service.push = pusher
	actorID, bobID, carolID, boardID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	actor := Identity{UserID: actorID, DisplayName: "Alice", Kind: domain.AuthKindSession}
	body := "hello " + domain.FormatMention("Bob", bobID)

	service.NotifyBoardChat(context.Background(), actor, boardID, "Roadmap", []uuid.UUID{actorID, bobID, carolID}, []uuid.UUID{bobID}, body)

	if len(repo.byUser[actorID]) != 0 {
		t.Fatal("author received their own chat notification")
	}
	if len(repo.byUser[bobID]) != 1 || repo.byUser[bobID][0].Kind != domain.NotificationMention {
		t.Fatalf("mentioned notifications = %+v", repo.byUser[bobID])
	}
	if len(repo.byUser[carolID]) != 0 {
		t.Fatal("opt-in board chat notification was sent by default")
	}
	if len(publisher.userEvents) != 1 || publisher.userEvents[0].UserID != bobID {
		t.Fatalf("user events = %+v", publisher.userEvents)
	}
	waitForPushCount(t, pusher, 1)

	// Opt in Carol to board chat and verify preference persistence.
	if err := service.SetPreference(context.Background(), actor, domain.NotificationBoardChat, true); err != nil {
		t.Fatalf("set preference: %v", err)
	}
	repo.preferences = map[uuid.UUID]map[string]bool{
		carolID: {domain.NotificationBoardChat: true},
	}
	service.NotifyBoardChat(context.Background(), actor, boardID, "Roadmap", []uuid.UUID{actorID, bobID, carolID}, nil, "second message")

	if len(repo.byUser[carolID]) != 1 || repo.byUser[carolID][0].Kind != domain.NotificationBoardChat {
		t.Fatalf("opted-in chat notifications = %+v", repo.byUser[carolID])
	}
	if repo.byUser[carolID][0].Payload["body"] != "second message" {
		t.Fatalf("payload = %+v", repo.byUser[carolID][0].Payload)
	}
	waitForPushCount(t, pusher, 2)
}

func TestNotificationSpaceChatAndPreferenceDefaults(t *testing.T) {
	service, repo, _ := newNotificationFixture(t)
	actorID, bobID, spaceID := uuid.New(), uuid.New(), uuid.New()
	actor := Identity{UserID: actorID, DisplayName: "Alice", Kind: domain.AuthKindSession}

	preferences, err := service.Preferences(context.Background(), actor)
	if err != nil {
		t.Fatalf("preferences: %v", err)
	}
	defaults := map[string]bool{}
	for _, preference := range preferences {
		defaults[preference.Kind] = preference.Enabled
	}
	if defaults[domain.NotificationBoardChat] || defaults[domain.NotificationSpaceChat] {
		t.Fatalf("chat kinds should default opt-in off: %+v", defaults)
	}
	if !defaults[domain.NotificationAssigned] {
		t.Fatalf("existing kinds should stay on by default: %+v", defaults)
	}

	repo.preferences = map[uuid.UUID]map[string]bool{
		bobID: {domain.NotificationSpaceChat: true},
	}
	service.NotifySpaceChat(context.Background(), actor, spaceID, "Studio", []uuid.UUID{actorID, bobID}, nil, "space hello")
	if len(repo.byUser[bobID]) != 1 || repo.byUser[bobID][0].Kind != domain.NotificationSpaceChat {
		t.Fatalf("space chat notifications = %+v", repo.byUser[bobID])
	}
	// Explicit opt-out still wins.
	repo.preferences[bobID][domain.NotificationSpaceChat] = false
	service.NotifySpaceChat(context.Background(), actor, spaceID, "Studio", []uuid.UUID{bobID}, nil, "hidden")
	if len(repo.byUser[bobID]) != 1 {
		t.Fatalf("opt-out notification was created: %+v", repo.byUser[bobID])
	}
}

func TestPushPayloadChatDeepLinksAndCopy(t *testing.T) {
	board := domain.Notification{ID: uuid.New(), Kind: domain.NotificationBoardChat, Payload: map[string]any{
		"board_id": "b1", "board_name": "Roadmap", "body": "ship it",
	}}
	payload := pushPayload(board)
	if payload["url"] != "/b/b1" || payload["title"] != "Roadmap" || payload["body"] != "ship it" {
		t.Fatalf("board payload = %+v", payload)
	}

	space := domain.Notification{ID: uuid.New(), Kind: domain.NotificationSpaceChat, Payload: map[string]any{
		"space_id": "s1", "space_name": "Studio", "body": "hello space",
	}}
	payload = pushPayload(space)
	if payload["url"] != "/s/s1" || payload["title"] != "Studio" || payload["body"] != "hello space" {
		t.Fatalf("space payload = %+v", payload)
	}

	mention := domain.Notification{ID: uuid.New(), Kind: domain.NotificationMention, Payload: map[string]any{
		"space_id": "s1", "space_name": "Studio", "source": "space_chat", "body": "hi @Bob",
	}}
	payload = pushPayload(mention)
	if payload["url"] != "/s/s1" || payload["body"] != "You were mentioned: hi @Bob" {
		t.Fatalf("mention payload = %+v", payload)
	}
}
