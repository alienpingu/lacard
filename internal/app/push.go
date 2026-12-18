package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

// PushSubscriptionRepository stores per-device web-push endpoints.
type PushSubscriptionRepository interface {
	UpsertPushSubscription(ctx context.Context, sub domain.PushSubscription) error
	DeletePushSubscription(ctx context.Context, userID uuid.UUID, endpoint string) error
	PushSubscriptionsByUser(ctx context.Context, userID uuid.UUID) ([]domain.PushSubscription, error)
}

// Pusher delivers a notification to a user's devices. A nil Pusher disables
// push delivery without touching the in-app notification center.
type Pusher interface {
	PushNotification(ctx context.Context, userID uuid.UUID, notification domain.Notification) error
}

// PushServiceConfig wires web-push delivery. Without VAPID keys the service is
// disabled: subscriptions are rejected and PublicKey returns an empty string.
type PushServiceConfig struct {
	Subscriptions PushSubscriptionRepository
	IDs           IDGenerator
	Clock         Clock
	PublicKey     string
	PrivateKey    string
	Subject       string
}

// PushService manages browser push subscriptions and VAPID delivery.
type PushService struct {
	subs      PushSubscriptionRepository
	ids       IDGenerator
	clock     Clock
	publicKey string
	private   string
	subject   string
}

// NewPushService validates dependencies.
func NewPushService(cfg PushServiceConfig) (*PushService, error) {
	if cfg.Subscriptions == nil || cfg.IDs == nil || cfg.Clock == nil {
		return nil, fmt.Errorf("push service: subscriptions, ids, and clock are required")
	}
	return &PushService{
		subs:      cfg.Subscriptions,
		ids:       cfg.IDs,
		clock:     cfg.Clock,
		publicKey: strings.TrimSpace(cfg.PublicKey),
		private:   strings.TrimSpace(cfg.PrivateKey),
		subject:   strings.TrimSpace(cfg.Subject),
	}, nil
}

// Enabled reports whether VAPID keys are configured.
func (s *PushService) Enabled() bool {
	return s.publicKey != "" && s.private != ""
}

// PublicKey returns the VAPID application server key.
func (s *PushService) PublicKey() string {
	return s.publicKey
}

// Subscribe stores or refreshes one browser endpoint for the caller.
func (s *PushService) Subscribe(ctx context.Context, actor Identity, subscription domain.PushSubscription) error {
	if !s.Enabled() {
		return domain.Invalid("push", "push notifications are not configured on this server")
	}
	if !actor.CanWrite() {
		return domain.ErrForbidden
	}
	if err := domain.ValidatePushSubscription(subscription.Endpoint, subscription.P256DH, subscription.Auth); err != nil {
		return err
	}

	id, err := s.ids.New()
	if err != nil {
		return err
	}
	subscription.ID = id
	subscription.UserID = actor.UserID
	subscription.Endpoint = strings.TrimSpace(subscription.Endpoint)
	subscription.CreatedAt = s.clock.Now()
	return s.subs.UpsertPushSubscription(ctx, subscription)
}

// Unsubscribe forgets one endpoint owned by the caller.
func (s *PushService) Unsubscribe(ctx context.Context, actor Identity, endpoint string) error {
	if !actor.CanWrite() {
		return domain.ErrForbidden
	}
	endpoint = strings.TrimSpace(endpoint)
	if endpoint == "" {
		return domain.Invalid("endpoint", "is required")
	}
	return s.subs.DeletePushSubscription(ctx, actor.UserID, endpoint)
}

// PushNotification delivers one notification to every registered device.
// Expired endpoints (404/410) are pruned.
func (s *PushService) PushNotification(ctx context.Context, userID uuid.UUID, notification domain.Notification) error {
	if !s.Enabled() {
		return nil
	}
	subs, err := s.subs.PushSubscriptionsByUser(ctx, userID)
	if err != nil {
		return err
	}

	payload, err := json.Marshal(pushPayload(notification))
	if err != nil {
		return err
	}

	for _, sub := range subs {
		response, err := webpush.SendNotification(payload, &webpush.Subscription{
			Endpoint: sub.Endpoint,
			Keys: webpush.Keys{
				P256dh: sub.P256DH,
				Auth:   sub.Auth,
			},
		}, &webpush.Options{
			Subscriber:      s.subject,
			VAPIDPublicKey:  s.publicKey,
			VAPIDPrivateKey: s.private,
			TTL:             3600,
			Urgency:         webpush.UrgencyHigh,
		})
		if err != nil {
			continue
		}
		if response != nil {
			_ = response.Body.Close()
			if response.StatusCode == http.StatusNotFound || response.StatusCode == http.StatusGone {
				_ = s.subs.DeletePushSubscription(ctx, userID, sub.Endpoint)
			}
		}
	}
	return nil
}

// pushPayload is the JSON consumed by the service worker.
func pushPayload(notification domain.Notification) map[string]any {
	title, body := pushCopy(notification)
	payload := map[string]any{
		"title": title,
		"body":  body,
		"kind":  notification.Kind,
		"tag":   notification.ID.String(),
	}
	if spaceID, ok := notification.Payload["space_id"].(string); ok && spaceID != "" {
		payload["url"] = fmt.Sprintf("/s/%s", spaceID)
	} else if cardID, ok := notification.Payload["card_id"].(string); ok && cardID != "" {
		boardID, _ := notification.Payload["board_id"].(string)
		if boardID != "" {
			payload["url"] = fmt.Sprintf("/b/%s/c/%s", boardID, cardID)
		}
	} else if boardID, ok := notification.Payload["board_id"].(string); ok && boardID != "" {
		payload["url"] = fmt.Sprintf("/b/%s", boardID)
	}
	return payload
}

func pushCopy(notification domain.Notification) (string, string) {
	title := "LaCard"
	if value, ok := notification.Payload["card_title"].(string); ok && value != "" {
		title = value
	} else if value, ok := notification.Payload["board_name"].(string); ok && value != "" {
		title = value
	} else if value, ok := notification.Payload["space_name"].(string); ok && value != "" {
		title = value
	}
	preview, _ := notification.Payload["body"].(string)

	switch notification.Kind {
	case domain.NotificationAssigned:
		return title, "You were assigned to a card"
	case domain.NotificationDueToday:
		return title, "A card is due today"
	case domain.NotificationOverdue:
		return title, "A card is overdue"
	case domain.NotificationComment:
		return title, "New comment on a card"
	case domain.NotificationMention:
		if source, _ := notification.Payload["source"].(string); source == "board_chat" || source == "space_chat" {
			if preview != "" {
				return title, "You were mentioned: " + preview
			}
			return title, "You were mentioned in chat"
		}
		return title, "You were mentioned"
	case domain.NotificationBoardAdded:
		return title, "You were added to a board"
	case domain.NotificationBlockingCompleted:
		return title, "A blocking card is complete"
	case domain.NotificationBoardChat:
		if preview != "" {
			return title, preview
		}
		return title, "New message in board chat"
	case domain.NotificationSpaceChat:
		if preview != "" {
			return title, preview
		}
		return title, "New message in space chat"
	default:
		return title, "You have a new notification"
	}
}
