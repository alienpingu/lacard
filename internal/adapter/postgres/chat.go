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
		SELECT m.id, m.board_id, m.author_id, u.display_name, u.email, COALESCE(u.avatar_url, ''), m.body, m.created_at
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
			&message.AuthorEmail, &message.AuthorAvatarURL, &message.Body, &message.CreatedAt); err != nil {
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

// SpaceMessages loads a page of space chat messages, newest first.
func (s *Store) SpaceMessages(ctx context.Context, spaceID uuid.UUID, beforeID *uuid.UUID, limit int) ([]domain.ChatMessage, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT m.id, m.space_id, m.author_id, u.display_name, u.email, COALESCE(u.avatar_url, ''), m.body, m.created_at
		FROM space_chat_messages m
		JOIN users u ON u.id = m.author_id
		WHERE m.space_id = $1
		  AND ($2::uuid IS NULL OR (m.created_at, m.id) < (
		      SELECT created_at, id FROM space_chat_messages WHERE id = $2
		  ))
		ORDER BY m.created_at DESC, m.id DESC
		LIMIT $3
	`, spaceID, beforeID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []domain.ChatMessage
	for rows.Next() {
		var message domain.ChatMessage
		var messageSpaceID uuid.UUID
		if err := rows.Scan(&message.ID, &messageSpaceID, &message.AuthorID, &message.AuthorName,
			&message.AuthorEmail, &message.AuthorAvatarURL, &message.Body, &message.CreatedAt); err != nil {
			return nil, err
		}
		message.SpaceID = &messageSpaceID
		messages = append(messages, message)
	}
	return messages, rows.Err()
}

// CreateSpaceMessage inserts a space chat message.
func (s *Store) CreateSpaceMessage(ctx context.Context, message domain.ChatMessage) error {
	_, err := s.q(ctx).Exec(ctx, `
		INSERT INTO space_chat_messages (id, space_id, author_id, body, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`, message.ID, message.SpaceID, message.AuthorID, message.Body, message.CreatedAt)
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
	case domain.ChatKindSpace:
		err = s.q(ctx).QueryRow(ctx, `
			SELECT count(*) FROM space_chat_messages
			WHERE space_id = $1 AND author_id <> $2 AND created_at > $3
		`, conversationID, userID, since).Scan(&count)
	default:
		return 0, domain.Invalid("conversation_kind", "must be board or space")
	}
	return count, err
}
