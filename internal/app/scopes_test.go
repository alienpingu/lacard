package app

import (
	"slices"
	"testing"

	"github.com/alienpingu/lacard/internal/domain"
)

func TestNormalizeScopes(t *testing.T) {
	scopes, err := normalizeScopes(nil)
	if err != nil {
		t.Fatalf("normalizeScopes(nil) error = %v", err)
	}
	if !slices.Equal(scopes, []string{"read", "write"}) {
		t.Fatalf("default scopes = %v", scopes)
	}

	scopes, err = normalizeScopes([]string{"write", "read", "write"})
	if err != nil {
		t.Fatalf("normalizeScopes() error = %v", err)
	}
	if !slices.Equal(scopes, []string{"read", "write"}) {
		t.Fatalf("deduplicated scopes = %v", scopes)
	}

	if _, err := normalizeScopes([]string{"admin"}); err == nil {
		t.Fatal("expected an error for an unknown scope")
	}
}

func TestIdentityScopes(t *testing.T) {
	session := Identity{Kind: domain.AuthKindSession}
	if !session.CanRead() || !session.CanWrite() {
		t.Fatal("sessions should be able to read and write")
	}

	readOnly := Identity{Kind: domain.AuthKindToken, Scopes: []string{"read"}}
	if !readOnly.CanRead() || readOnly.CanWrite() {
		t.Fatal("read-only tokens should read but not write")
	}

	writer := Identity{Kind: domain.AuthKindToken, Scopes: []string{"write"}}
	if !writer.CanRead() || !writer.CanWrite() {
		t.Fatal("write tokens should read and write")
	}
}
