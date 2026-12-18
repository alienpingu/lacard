package domain

import (
	"fmt"
	"net/mail"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	MinPasswordLength    = 12
	MaxPasswordLength    = 200
	MaxEmailLength       = 320
	MaxDisplayNameLength = 80
	MaxAvatarURLLength   = 2048
)

// User is an account. PasswordHash is a PHC-encoded Argon2id hash.
type User struct {
	ID           uuid.UUID
	Email        string
	DisplayName  string
	AvatarURL    string
	PasswordHash string
	IsAdmin      bool
	DisabledAt   *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// Active reports whether the account may sign in and use the API.
func (u User) Active() bool { return u.DisabledAt == nil }

// NormalizeEmail lowercases and trims an email before validation and storage.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// ValidateEmail rejects empty, oversized, or syntactically invalid addresses.
func ValidateEmail(email string) error {
	if email == "" {
		return Invalid("email", "is required")
	}
	if len(email) > MaxEmailLength {
		return Invalid("email", fmt.Sprintf("must be at most %d characters", MaxEmailLength))
	}
	at := strings.LastIndex(email, "@")
	if at <= 0 || at == len(email)-1 || strings.ContainsAny(email, " \t\r\n") {
		return Invalid("email", "must be a valid email address")
	}
	if !strings.Contains(email[at+1:], ".") {
		return Invalid("email", "must be a valid email address")
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return Invalid("email", "must be a valid email address")
	}
	return nil
}

// ValidatePassword enforces the minimum account password policy.
func ValidatePassword(password string) error {
	if len(password) < MinPasswordLength {
		return Invalid("password", fmt.Sprintf("must be at least %d characters", MinPasswordLength))
	}
	if len(password) > MaxPasswordLength {
		return Invalid("password", fmt.Sprintf("must be at most %d characters", MaxPasswordLength))
	}
	if strings.TrimSpace(password) == "" {
		return Invalid("password", "must not be blank")
	}
	return nil
}

// NormalizeDisplayName trims surrounding whitespace.
func NormalizeDisplayName(name string) string {
	return strings.TrimSpace(name)
}

// ValidateDisplayName enforces a non-empty, reasonable-length name.
func ValidateDisplayName(name string) error {
	if strings.TrimSpace(name) == "" {
		return Invalid("display_name", "is required")
	}
	if len(name) > MaxDisplayNameLength {
		return Invalid("display_name", fmt.Sprintf("must be at most %d characters", MaxDisplayNameLength))
	}
	return nil
}

// NormalizeAvatarURL trims surrounding whitespace; blank clears the image.
func NormalizeAvatarURL(raw string) string { return strings.TrimSpace(raw) }

// ValidateAvatarURL accepts blank (clear) or an absolute http(s) image URL.
func ValidateAvatarURL(raw string) error {
	if raw == "" {
		return nil
	}
	if len(raw) > MaxAvatarURLLength {
		return Invalid("avatar_url", fmt.Sprintf("must be at most %d characters", MaxAvatarURLLength))
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return Invalid("avatar_url", "must be an http or https URL")
	}
	return nil
}
