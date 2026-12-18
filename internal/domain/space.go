package domain

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

const MaxSpaceNameLength = 100

// Space groups boards that share membership and roles.
type Space struct {
	ID        uuid.UUID
	Name      string
	CreatedBy uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
}

// SpaceAccess is a space plus the caller's role.
type SpaceAccess struct {
	Space Space
	Role  Role
}

// SpaceMember enriches a space membership with user details.
type SpaceMember struct {
	UserID      uuid.UUID
	Email       string
	DisplayName string
	AvatarURL   string
	Role        Role
	JoinedAt    time.Time
}

// NormalizeSpaceName trims surrounding whitespace.
func NormalizeSpaceName(name string) string { return strings.TrimSpace(name) }

// ValidateSpaceName enforces a non-empty bounded name.
func ValidateSpaceName(name string) error {
	if strings.TrimSpace(name) == "" {
		return Invalid("name", "is required")
	}
	if len(name) > MaxSpaceNameLength {
		return Invalid("name", fmt.Sprintf("must be at most %d characters", MaxSpaceNameLength))
	}
	return nil
}
