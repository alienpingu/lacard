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
	ChatKindDM        = "dm"
)

// ChatMessage is one plain-text message in board chat or a direct conversation.
type ChatMessage struct {
	ID             uuid.UUID  `json:"id"`
	BoardID        *uuid.UUID `json:"board_id,omitempty"`
	ConversationID *uuid.UUID `json:"conversation_id,omitempty"`
	AuthorID       uuid.UUID  `json:"author_id"`
	AuthorName     string     `json:"author_name"`
	AuthorEmail    string     `json:"author_email"`
	Body           string     `json:"body"`
	CreatedAt      time.Time  `json:"created_at"`
}

// DMConversation is a 1:1 conversation with a peer and unread count.
type DMConversation struct {
	ID        uuid.UUID `json:"id"`
	UserA     uuid.UUID `json:"user_a"`
	UserB     uuid.UUID `json:"user_b"`
	PeerID    uuid.UUID `json:"peer_id"`
	PeerName  string    `json:"peer_name"`
	PeerEmail string    `json:"peer_email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Unread    int       `json:"unread"`
}

// Participants returns both participant IDs.
func (c DMConversation) Participants() []uuid.UUID {
	return []uuid.UUID{c.UserA, c.UserB}
}

// Includes reports whether userID is a participant.
func (c DMConversation) Includes(userID uuid.UUID) bool {
	return c.UserA == userID || c.UserB == userID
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
