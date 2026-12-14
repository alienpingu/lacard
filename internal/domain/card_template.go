package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

// MaxCardTemplateNameLength bounds template names.
const MaxCardTemplateNameLength = 80

// CardTemplateNode is one card inside a saved template. The tree mirrors a
// card and its sub-cards at save time.
type CardTemplateNode struct {
	Title       string             `json:"title"`
	Description string             `json:"description"`
	Estimate    *float64           `json:"estimate,omitempty"`
	TagNames    []string           `json:"tag_names,omitempty"`
	Checklist   []string           `json:"checklist,omitempty"`
	Children    []CardTemplateNode `json:"children,omitempty"`
}

// CardTemplate is a reusable card blueprint scoped to one board.
type CardTemplate struct {
	ID        uuid.UUID
	BoardID   uuid.UUID
	Name      string
	Payload   CardTemplateNode
	CreatedBy uuid.UUID
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NormalizeCardTemplateName trims surrounding whitespace.
func NormalizeCardTemplateName(name string) string {
	return strings.TrimSpace(name)
}

// ValidateCardTemplateName checks a template name.
func ValidateCardTemplateName(name string) error {
	if name == "" {
		return Invalid("name", "is required")
	}
	if len([]rune(name)) > MaxCardTemplateNameLength {
		return Invalid("name", "must be at most 80 characters")
	}
	return nil
}
