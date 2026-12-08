// Package token generates opaque session and API tokens and their hashes.
package token

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strings"
)

// Credential kinds returned by Kind.
const (
	KindSession  = "session"
	KindAPIToken = "token"
)

const (
	sessionPrefix  = "lacard_sess_"
	apiTokenPrefix = "lacard_pat_"
	randomBytes    = 32
)

// Generator implements the app TokenGenerator port.
type Generator struct{}

// NewSession returns a raw session token and its SHA-256 hash.
func (Generator) NewSession() (string, []byte, error) {
	raw, err := random(sessionPrefix)
	if err != nil {
		return "", nil, err
	}
	return raw, Hash(raw), nil
}

// NewAPIToken returns a raw token, its SHA-256 hash, and a display prefix.
func (Generator) NewAPIToken() (string, []byte, string, error) {
	raw, err := random(apiTokenPrefix)
	if err != nil {
		return "", nil, "", err
	}
	return raw, Hash(raw), raw[:len(apiTokenPrefix)+8], nil
}

// Kind classifies a raw token by its prefix. Unknown tokens return "".
func (Generator) Kind(raw string) string {
	switch {
	case strings.HasPrefix(raw, sessionPrefix):
		return KindSession
	case strings.HasPrefix(raw, apiTokenPrefix):
		return KindAPIToken
	default:
		return ""
	}
}

// Hash returns the SHA-256 hash stored in the database.
func Hash(raw string) []byte {
	sum := sha256.Sum256([]byte(raw))
	return sum[:]
}

// Hash implements the app TokenGenerator port.
func (Generator) Hash(raw string) []byte {
	return Hash(raw)
}

func random(prefix string) (string, error) {
	buf := make([]byte, randomBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}
	return prefix + base64.RawURLEncoding.EncodeToString(buf), nil
}
