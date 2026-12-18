package app

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

const (
	connectionTokenTTL   = 15 * time.Minute
	subscriptionTokenTTL = 10 * time.Minute
)

// RealtimeServiceConfig wires Centrifugo connection and subscription tokens.
type RealtimeServiceConfig struct {
	Boards             BoardRepository
	Clock              Clock
	ConnectionSecret   string
	SubscriptionSecret string
	Audience           string
}

// RealtimeService issues short-lived JWTs consumed by Centrifugo.
type RealtimeService struct {
	access             Access
	clock              Clock
	connectionSecret   []byte
	subscriptionSecret []byte
	audience           string
}

// RealtimeToken is a signed token and its expiry.
type RealtimeToken struct {
	Token     string
	ExpiresAt time.Time
}

// NewRealtimeService validates that both signing secrets are configured.
func NewRealtimeService(cfg RealtimeServiceConfig) (*RealtimeService, error) {
	if cfg.Boards == nil || cfg.Clock == nil {
		return nil, fmt.Errorf("realtime service: boards and clock are required")
	}
	if strings.TrimSpace(cfg.ConnectionSecret) == "" || strings.TrimSpace(cfg.SubscriptionSecret) == "" {
		return nil, fmt.Errorf("realtime service: connection and subscription secrets are required")
	}
	audience := cfg.Audience
	if audience == "" {
		audience = "lacard"
	}
	return &RealtimeService{
		access:             NewAccess(cfg.Boards),
		clock:              cfg.Clock,
		connectionSecret:   []byte(cfg.ConnectionSecret),
		subscriptionSecret: []byte(cfg.SubscriptionSecret),
		audience:           audience,
	}, nil
}

// ConnectionToken returns a 15-minute JWT authenticating the user to Centrifugo.
func (s *RealtimeService) ConnectionToken(_ context.Context, actor Identity) (RealtimeToken, error) {
	now := s.clock.Now()
	expiresAt := now.Add(connectionTokenTTL)

	claims := jwt.MapClaims{
		"sub": actor.UserID.String(),
		"iat": now.Unix(),
		"exp": expiresAt.Unix(),
		"aud": s.audience,
		"info": map[string]any{
			"display_name": actor.DisplayName,
			"email":        actor.Email,
			"avatar_url":   actor.AvatarURL,
		},
	}

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.connectionSecret)
	if err != nil {
		return RealtimeToken{}, fmt.Errorf("sign connection token: %w", err)
	}
	return RealtimeToken{Token: token, ExpiresAt: expiresAt}, nil
}

// SubscriptionToken authorizes one channel for 10 minutes.
func (s *RealtimeService) SubscriptionToken(ctx context.Context, actor Identity, channel string) (RealtimeToken, error) {
	if err := s.authorizeChannel(ctx, actor, channel); err != nil {
		return RealtimeToken{}, err
	}

	now := s.clock.Now()
	expiresAt := now.Add(subscriptionTokenTTL)
	claims := jwt.MapClaims{
		"sub":     actor.UserID.String(),
		"channel": channel,
		"iat":     now.Unix(),
		"exp":     expiresAt.Unix(),
	}

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.subscriptionSecret)
	if err != nil {
		return RealtimeToken{}, fmt.Errorf("sign subscription token: %w", err)
	}
	return RealtimeToken{Token: token, ExpiresAt: expiresAt}, nil
}

func (s *RealtimeService) authorizeChannel(ctx context.Context, actor Identity, channel string) error {
	kind, raw, ok := strings.Cut(channel, ":")
	if !ok || strings.TrimSpace(raw) == "" {
		return domain.Invalid("channel", "must be board:<uuid> or user:<uuid>")
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return domain.Invalid("channel", "must contain a valid UUID")
	}

	switch kind {
	case "board":
		if _, err := s.access.Reader(ctx, actor, id); err != nil {
			return err
		}
	case "user":
		if id != actor.UserID {
			return domain.ErrForbidden
		}
	default:
		return domain.Invalid("channel", "unsupported channel")
	}
	return nil
}
