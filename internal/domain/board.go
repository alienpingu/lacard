package domain

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	MaxBoardNameLength = 100
	MaxMeetURLLength   = 500
	MaxIssueURLLength  = 500
)

// Role is a board membership role.
type Role string

const (
	RoleOwner  Role = "owner"
	RoleAdmin  Role = "admin"
	RoleMember Role = "member"
)

// Valid reports whether r is a known role.
func (r Role) Valid() bool {
	return r == RoleOwner || r == RoleAdmin || r == RoleMember
}

// CanManage reports whether the role may manage boards, cards, or members.
func (r Role) CanManage() bool {
	return r == RoleOwner || r == RoleAdmin
}

// Board is a collection of columns and cards.
type Board struct {
	ID            uuid.UUID
	Name          string
	Version       int64
	SpaceID       *uuid.UUID
	SpacePosition int64
	MeetURL       string
	IssueURL      string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// Membership links a user to a board with a role.
type Membership struct {
	BoardID   uuid.UUID
	UserID    uuid.UUID
	Role      Role
	CreatedAt time.Time
}

// BoardAccess is a board plus the requesting user's role.
type BoardAccess struct {
	Board Board
	Role  Role
}

// Member is a board member enriched with user details.
type Member struct {
	UserID      uuid.UUID
	Email       string
	DisplayName string
	AvatarURL   string
	Role        Role
	JoinedAt    time.Time
}

// NormalizeBoardName trims surrounding whitespace.
func NormalizeBoardName(name string) string {
	return strings.TrimSpace(name)
}

// ValidateBoardName enforces a non-empty, reasonable-length board name.
func ValidateBoardName(name string) error {
	if strings.TrimSpace(name) == "" {
		return Invalid("name", "is required")
	}
	if len(name) > MaxBoardNameLength {
		return Invalid("name", fmt.Sprintf("must be at most %d characters", MaxBoardNameLength))
	}
	return nil
}

// NormalizeMeetURL trims a call link and treats blank as no link.
func NormalizeMeetURL(raw string) string { return strings.TrimSpace(raw) }

// ValidateMeetURL accepts an optional absolute http(s) URL.
func ValidateMeetURL(raw string) error {
	return validateBoardLinkURL("meet_url", raw, MaxMeetURLLength)
}

// NormalizeIssueURL trims an issue link and treats blank as no link.
func NormalizeIssueURL(raw string) string { return strings.TrimSpace(raw) }

// ValidateIssueURL accepts an optional absolute http(s) URL.
func ValidateIssueURL(raw string) error {
	return validateBoardLinkURL("issue_url", raw, MaxIssueURLLength)
}

func validateBoardLinkURL(field, raw string, maxLength int) error {
	if raw == "" {
		return nil
	}
	if len(raw) > maxLength {
		return Invalid(field, fmt.Sprintf("must be at most %d characters", maxLength))
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return Invalid(field, "must be an http or https URL")
	}
	return nil
}
