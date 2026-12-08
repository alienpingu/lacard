package domain

import (
	"time"

	"github.com/google/uuid"
)

// AuthKind identifies how a request authenticated.
type AuthKind string

const (
	AuthKindSession AuthKind = "session"
	AuthKindToken   AuthKind = "token"
)

// Scope values for personal access tokens.
const (
	ScopeRead  = "read"
	ScopeWrite = "write"
)

// Session is a browser login session. Only the hash of the raw token is stored.
type Session struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	TokenHash []byte
	ExpiresAt time.Time
	CreatedAt time.Time
}

// APIToken is a personal access token for CLI and MCP clients.
type APIToken struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	Name       string
	TokenHash  []byte
	Prefix     string
	Scopes     []string
	ExpiresAt  *time.Time
	LastUsedAt *time.Time
	CreatedAt  time.Time
}

// HasScope reports whether the token grants scope.
func (t APIToken) HasScope(scope string) bool {
	for _, s := range t.Scopes {
		if s == scope {
			return true
		}
	}
	return false
}

// Expired reports whether the token is past its expiry at now.
func (t APIToken) Expired(now time.Time) bool {
	return t.ExpiresAt != nil && !t.ExpiresAt.After(now)
}
