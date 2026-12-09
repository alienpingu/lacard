package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

// BoardMessages loads a page of board chat messages, newest first.
func (s *Store) BoardMessages(ctx context.Context, boardID uuid.UUID, beforeID *uuid.UUID, limit int) ([]domain.ChatMessage, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT m.id, m.board_id, m.author_id, u.display_name, u.email, m.body, m.created_at
		FROM chat_messages m
		JOIN users u ON u.id = m.author_id
		WHERE m.board_id = $1
		  AND ($2::uuid IS NULL OR (m.created_at, m.id) < (
		      SELECT created_at, id FROM chat_messages WHERE id = $2
		  ))
		ORDER BY m.created_at DESC, m.id DESC
		LIMIT $3
	`, boardID, beforeID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []domain.ChatMessage
	for rows.Next() {
		var message domain.ChatMessage
		var messageBoardID uuid.UUID
		if err := rows.Scan(&message.ID, &messageBoardID, &message.AuthorID, &message.AuthorName,
			&message.AuthorEmail, &message.Body, &message.CreatedAt); err != nil {
			return nil, err
		}
		message.BoardID = &messageBoardID
		messages = append(messages, message)
	}
	return messages, rows.Err()
}

// CreateBoardMessage inserts a board chat message.
func (s *Store) CreateBoardMessage(ctx context.Context, message domain.ChatMessage) error {
	_, err := s.q(ctx).Exec(ctx, `
		INSERT INTO chat_messages (id, board_id, author_id, body, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`, message.ID, message.BoardID, message.AuthorID, message.Body, message.CreatedAt)
	return writeError(err)
}

// Conversation loads one direct conversation by ID.
func (s *Store) Conversation(ctx context.Context, id uuid.UUID) (domain.DMConversation, error) {
	var conversation domain.DMConversation
	err := s.q(ctx).QueryRow(ctx, `
		SELECT id, user_a, user_b, created_at, updated_at
		FROM dm_conversations
		WHERE id = $1
	`, id).Scan(&conversation.ID, &conversation.UserA, &conversation.UserB,
		&conversation.CreatedAt, &conversation.UpdatedAt)
	if err != nil {
		return domain.DMConversation{}, readError(err)
	}
	return conversation, nil
}

// ConversationBetween loads the conversation between two users, if it exists.
func (s *Store) ConversationBetween(ctx context.Context, userA, userB uuid.UUID) (domain.DMConversation, error) {
	var conversation domain.DMConversation
	err := s.q(ctx).QueryRow(ctx, `
		SELECT id, user_a, user_b, created_at, updated_at
		FROM dm_conversations
		WHERE user_a = LEAST($1::uuid, $2::uuid) AND user_b = GREATEST($1::uuid, $2::uuid)
	`, userA, userB).Scan(&conversation.ID, &conversation.UserA, &conversation.UserB,
		&conversation.CreatedAt, &conversation.UpdatedAt)
	if err != nil {
		return domain.DMConversation{}, readError(err)
	}
	return conversation, nil
}

// CreateConversation inserts a direct conversation.
func (s *Store) CreateConversation(ctx context.Context, conversation domain.DMConversation) error {
	_, err := s.q(ctx).Exec(ctx, `
		INSERT INTO dm_conversations (id, user_a, user_b, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
	`, conversation.ID, conversation.UserA, conversation.UserB, conversation.CreatedAt, conversation.UpdatedAt)
	return writeError(err)
}

// ConversationsForUser lists direct conversations with peer details and unread counts.
func (s *Store) ConversationsForUser(ctx context.Context, userID uuid.UUID) ([]domain.DMConversation, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT c.id, c.user_a, c.user_b, c.created_at, c.updated_at,
		       CASE WHEN c.user_a = $1 THEN c.user_b ELSE c.user_a END AS peer_id,
		       u.display_name, u.email,
		       COALESCE((
		           SELECT count(*) FROM dm_messages m
		           WHERE m.conversation_id = c.id AND m.author_id <> $1
		             AND m.created_at > COALESCE(r.last_read_at, to_timestamp(0))
		       ), 0)
		FROM dm_conversations c
		JOIN users u ON u.id = CASE WHEN c.user_a = $1 THEN c.user_b ELSE c.user_a END
		LEFT JOIN chat_reads r ON r.user_id = $1 AND r.conversation_kind = 'dm' AND r.conversation_id = c.id
		WHERE c.user_a = $1 OR c.user_b = $1
		ORDER BY c.updated_at DESC, c.id
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var conversations []domain.DMConversation
	for rows.Next() {
		var conversation domain.DMConversation
		if err := rows.Scan(&conversation.ID, &conversation.UserA, &conversation.UserB,
			&conversation.CreatedAt, &conversation.UpdatedAt, &conversation.PeerID,
			&conversation.PeerName, &conversation.PeerEmail, &conversation.Unread); err != nil {
			return nil, err
		}
		conversations = append(conversations, conversation)
	}
	return conversations, rows.Err()
}

// DMMessages loads a page of direct messages, newest first.
func (s *Store) DMMessages(ctx context.Context, conversationID uuid.UUID, beforeID *uuid.UUID, limit int) ([]domain.ChatMessage, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT m.id, m.conversation_id, m.author_id, u.display_name, u.email, m.body, m.created_at
		FROM dm_messages m
		JOIN users u ON u.id = m.author_id
		WHERE m.conversation_id = $1
		  AND ($2::uuid IS NULL OR (m.created_at, m.id) < (
		      SELECT created_at, id FROM dm_messages WHERE id = $2
		  ))
		ORDER BY m.created_at DESC, m.id DESC
		LIMIT $3
	`, conversationID, beforeID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []domain.ChatMessage
	for rows.Next() {
		var message domain.ChatMessage
		var conversation uuid.UUID
		if err := rows.Scan(&message.ID, &conversation, &message.AuthorID, &message.AuthorName,
			&message.AuthorEmail, &message.Body, &message.CreatedAt); err != nil {
			return nil, err
		}
		message.ConversationID = &conversation
		messages = append(messages, message)
	}
	return messages, rows.Err()
}

// CreateDMMessage inserts a direct message and touches the conversation.
func (s *Store) CreateDMMessage(ctx context.Context, message domain.ChatMessage) error {
	if _, err := s.q(ctx).Exec(ctx, `
		INSERT INTO dm_messages (id, conversation_id, author_id, body, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`, message.ID, message.ConversationID, message.AuthorID, message.Body, message.CreatedAt); err != nil {
		return writeError(err)
	}
	_, err := s.q(ctx).Exec(ctx, `
		UPDATE dm_conversations SET updated_at = $2 WHERE id = $1
	`, message.ConversationID, message.CreatedAt)
	return writeError(err)
}

// MarkRead advances a user's read cursor for a conversation.
func (s *Store) MarkRead(ctx context.Context, userID uuid.UUID, kind string, conversationID uuid.UUID, at time.Time) error {
	_, err := s.q(ctx).Exec(ctx, `
		INSERT INTO chat_reads (user_id, conversation_kind, conversation_id, last_read_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id, conversation_kind, conversation_id)
		DO UPDATE SET last_read_at = GREATEST(chat_reads.last_read_at, EXCLUDED.last_read_at)
	`, userID, kind, conversationID, at)
	return writeError(err)
}

// LastRead returns the read cursor, or the zero time when none exists.
func (s *Store) LastRead(ctx context.Context, userID uuid.UUID, kind string, conversationID uuid.UUID) (time.Time, error) {
	var at time.Time
	err := s.q(ctx).QueryRow(ctx, `
		SELECT last_read_at FROM chat_reads
		WHERE user_id = $1 AND conversation_kind = $2 AND conversation_id = $3
	`, userID, kind, conversationID).Scan(&at)
	if err != nil {
		if errors.Is(readError(err), domain.ErrNotFound) {
			return time.Time{}, nil
		}
		return time.Time{}, err
	}
	return at, nil
}

// CountUnread counts messages after a cursor that the user did not send.
func (s *Store) CountUnread(ctx context.Context, userID uuid.UUID, kind string, conversationID uuid.UUID, since time.Time) (int, error) {
	var count int
	var err error
	switch kind {
	case domain.ChatKindBoard:
		err = s.q(ctx).QueryRow(ctx, `
			SELECT count(*) FROM chat_messages
			WHERE board_id = $1 AND author_id <> $2 AND created_at > $3
		`, conversationID, userID, since).Scan(&count)
	case domain.ChatKindDM:
		err = s.q(ctx).QueryRow(ctx, `
			SELECT count(*) FROM dm_messages
			WHERE conversation_id = $1 AND author_id <> $2 AND created_at > $3
		`, conversationID, userID, since).Scan(&count)
	default:
		return 0, domain.Invalid("conversation_kind", "must be board or dm")
	}
	return count, err
}
