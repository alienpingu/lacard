package domain

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"
)

// Mentions are stored as @[Display Name](user-uuid) so raw text stays portable
// and deleted users still render their last known name.
var mentionPattern = regexp.MustCompile(`@\[([^\]]*)\]\(([0-9a-fA-F-]{36})\)`)

// FormatMention builds a mention token.
func FormatMention(displayName string, userID uuid.UUID) string {
	name := strings.ReplaceAll(strings.TrimSpace(displayName), "]", ")")
	return fmt.Sprintf("@[%s](%s)", name, userID)
}

// ExtractMentions returns the unique user IDs mentioned in text, in order.
func ExtractMentions(text string) []uuid.UUID {
	matches := mentionPattern.FindAllStringSubmatch(text, -1)
	seen := make(map[uuid.UUID]bool, len(matches))
	ids := make([]uuid.UUID, 0, len(matches))
	for _, match := range matches {
		id, err := uuid.Parse(match[2])
		if err != nil || seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
	}
	return ids
}

// RenderMentions replaces mention tokens with @Display Name for plain text.
func RenderMentions(text string) string {
	return mentionPattern.ReplaceAllString(text, "@$1")
}
