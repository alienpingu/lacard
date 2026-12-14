package domain

import (
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
)

// PushSubscription is one browser/device web-push endpoint.
type PushSubscription struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Endpoint  string
	P256DH    string
	Auth      string
	UserAgent string
	CreatedAt time.Time
}

// ValidatePushSubscription checks the endpoint and keys delivered by the
// browser before they reach the network.
func ValidatePushSubscription(endpoint, p256dh, auth string) error {
	endpoint = strings.TrimSpace(endpoint)
	if endpoint == "" {
		return Invalid("endpoint", "is required")
	}
	parsed, err := url.Parse(endpoint)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
		return Invalid("endpoint", "must be an absolute http(s) URL")
	}
	if len(endpoint) > 2000 {
		return Invalid("endpoint", "is too long")
	}
	if strings.TrimSpace(p256dh) == "" || strings.TrimSpace(auth) == "" {
		return Invalid("keys", "p256dh and auth are required")
	}
	return nil
}
