package app

import (
	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

// Identity is the authenticated caller.
type Identity struct {
	UserID      uuid.UUID
	Email       string
	DisplayName string
	AvatarURL   string
	Kind        domain.AuthKind
	Scopes      []string
	IsAdmin     bool
	// SessionID is set only for browser session authentication; logout uses it.
	SessionID *uuid.UUID
}

// CanRead reports whether the caller may read data.
func (i Identity) CanRead() bool {
	return i.Kind == domain.AuthKindSession || i.hasScope(domain.ScopeRead) || i.hasScope(domain.ScopeWrite)
}

// CanWrite reports whether the caller may mutate data.
func (i Identity) CanWrite() bool {
	return i.Kind == domain.AuthKindSession || i.hasScope(domain.ScopeWrite)
}

func (i Identity) hasScope(scope string) bool {
	for _, s := range i.Scopes {
		if s == scope {
			return true
		}
	}
	return false
}
