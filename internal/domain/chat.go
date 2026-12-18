package domain

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	MaxChatBodyLength = 4000
	ChatKindBoard     = "board"
	ChatKindSpace     = "space"
)

// ChatMessage is one plain-text message in board chat or space chat.
type ChatMessage struct {
	ID              uuid.UUID  `json:"id"`
	BoardID         *uuid.UUID `json:"board_id,omitempty"`
	SpaceID         *uuid.UUID `json:"space_id,omitempty"`
	AuthorID        uuid.UUID  `json:"author_id"`
	AuthorName      string     `json:"author_name"`
	AuthorEmail     string     `json:"author_email"`
	AuthorAvatarURL string     `json:"author_avatar_url,omitempty"`
	Body            string     `json:"body"`
	CreatedAt       time.Time  `json:"created_at"`
}

// NormalizeChatBody trims a message body.
func NormalizeChatBody(body string) string {
	return strings.TrimSpace(body)
}

// ValidateChatBody enforces non-empty, bounded plain-text messages.
func ValidateChatBody(body string) error {
	if strings.TrimSpace(body) == "" {
		return Invalid("body", "is required")
	}
	if len(body) > MaxChatBodyLength {
		return Invalid("body", fmt.Sprintf("must be at most %d characters", MaxChatBodyLength))
	}
	return nil
}
