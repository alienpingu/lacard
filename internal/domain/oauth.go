package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

// OAuthAccount links one external provider identity to a local account.
type OAuthAccount struct {
	UserID         uuid.UUID `json:"user_id"`
	Provider       string    `json:"provider"`
	ProviderUserID string    `json:"provider_user_id"`
	Email          string    `json:"email"`
	CreatedAt      time.Time `json:"created_at"`
}

// NormalizeProvider lowercases a provider name.
func NormalizeProvider(provider string) string {
	return strings.ToLower(strings.TrimSpace(provider))
}
