package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/alienpingu/lacard/internal/domain"
)

const commentProjection = `
	c.id, c.board_id, c.card_id, c.author_id, u.display_name, u.email, COALESCE(u.avatar_url, ''), c.body,
	c.created_at, c.updated_at
`

func scanComment(row pgx.Row) (domain.Comment, error) {
	var comment domain.Comment
	err := row.Scan(
		&comment.ID, &comment.BoardID, &comment.CardID, &comment.AuthorID,
		&comment.AuthorName, &comment.AuthorEmail, &comment.AuthorAvatarURL, &comment.Body,
		&comment.CreatedAt, &comment.UpdatedAt,
	)
	if err != nil {
		return domain.Comment{}, err
	}
	return comment, nil
}

func scanCommentRow(rows pgx.Rows) (domain.Comment, error) {
	var comment domain.Comment
	err := rows.Scan(
		&comment.ID, &comment.BoardID, &comment.CardID, &comment.AuthorID,
		&comment.AuthorName, &comment.AuthorEmail, &comment.AuthorAvatarURL, &comment.Body,
		&comment.CreatedAt, &comment.UpdatedAt,
	)
	if err != nil {
		return domain.Comment{}, err
	}
	return comment, nil
}

// CommentsByCard returns a card's comments in creation order.
func (s *Store) CommentsByCard(ctx context.Context, cardID uuid.UUID) ([]domain.Comment, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT `+commentProjection+`
		FROM card_comments c
		JOIN users u ON u.id = c.author_id
		WHERE c.card_id = $1
		ORDER BY c.created_at, c.id
	`, cardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []domain.Comment
	for rows.Next() {
		comment, err := scanCommentRow(rows)
		if err != nil {
			return nil, err
		}
		comments = append(comments, comment)
	}
	return comments, rows.Err()
}

// CommentByID loads one comment with its author.
func (s *Store) CommentByID(ctx context.Context, id uuid.UUID) (domain.Comment, error) {
	comment, err := scanComment(s.q(ctx).QueryRow(ctx, `
		SELECT `+commentProjection+`
		FROM card_comments c
		JOIN users u ON u.id = c.author_id
		WHERE c.id = $1
	`, id))
	if err != nil {
		return domain.Comment{}, readError(err)
	}
	return comment, nil
}

// CreateComment inserts a comment.
func (s *Store) CreateComment(ctx context.Context, comment domain.Comment) error {
	_, err := s.q(ctx).Exec(ctx, `
		INSERT INTO card_comments (id, board_id, card_id, author_id, body, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, comment.ID, comment.BoardID, comment.CardID, comment.AuthorID, comment.Body,
		comment.CreatedAt, comment.UpdatedAt)
	return writeError(err)
}

// UpdateComment changes a comment body.
func (s *Store) UpdateComment(ctx context.Context, comment domain.Comment) (domain.Comment, error) {
	var updated domain.Comment
	err := s.q(ctx).QueryRow(ctx, `
		UPDATE card_comments
		SET body = $2, updated_at = $3
		WHERE id = $1
		RETURNING id, board_id, card_id, author_id, body, created_at, updated_at
	`, comment.ID, comment.Body, comment.UpdatedAt).Scan(
		&updated.ID, &updated.BoardID, &updated.CardID, &updated.AuthorID,
		&updated.Body, &updated.CreatedAt, &updated.UpdatedAt,
	)
	if err != nil {
		return domain.Comment{}, readError(err)
	}
	return updated, nil
}

// DeleteComment removes a comment.
func (s *Store) DeleteComment(ctx context.Context, id uuid.UUID) error {
	tag, err := s.q(ctx).Exec(ctx, `DELETE FROM card_comments WHERE id = $1`, id)
	if err != nil {
		return writeError(err)
	}
	return requireAffected(tag)
}

// CommentCountsByBoard returns comment counts keyed by card ID.
func (s *Store) CommentCountsByBoard(ctx context.Context, boardID uuid.UUID) (map[uuid.UUID]int, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT card_id, count(*)
		FROM card_comments
		WHERE board_id = $1
		GROUP BY card_id
	`, boardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	counts := make(map[uuid.UUID]int)
	for rows.Next() {
		var cardID uuid.UUID
		var count int
		if err := rows.Scan(&cardID, &count); err != nil {
			return nil, err
		}
		counts[cardID] = count
	}
	return counts, rows.Err()
}
