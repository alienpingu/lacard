package postgres

import (
	"context"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

// TagsByBoard returns a board's tags by name.
func (s *Store) TagsByBoard(ctx context.Context, boardID uuid.UUID) ([]domain.Tag, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT id, board_id, name, color, created_at
		FROM tags
		WHERE board_id = $1
		ORDER BY lower(name), id
	`, boardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tags []domain.Tag
	for rows.Next() {
		var tag domain.Tag
		if err := rows.Scan(&tag.ID, &tag.BoardID, &tag.Name, &tag.Color, &tag.CreatedAt); err != nil {
			return nil, err
		}
		tags = append(tags, tag)
	}
	return tags, rows.Err()
}

// TagByID loads one tag.
func (s *Store) TagByID(ctx context.Context, id uuid.UUID) (domain.Tag, error) {
	var tag domain.Tag
	err := s.q(ctx).QueryRow(ctx, `
		SELECT id, board_id, name, color, created_at FROM tags WHERE id = $1
	`, id).Scan(&tag.ID, &tag.BoardID, &tag.Name, &tag.Color, &tag.CreatedAt)
	if err != nil {
		return domain.Tag{}, readError(err)
	}
	return tag, nil
}

// CreateTag inserts a tag.
func (s *Store) CreateTag(ctx context.Context, tag domain.Tag) error {
	_, err := s.q(ctx).Exec(ctx, `
		INSERT INTO tags (id, board_id, name, color, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`, tag.ID, tag.BoardID, tag.Name, tag.Color, tag.CreatedAt)
	return writeError(err)
}

// UpdateTag updates a tag name and color.
func (s *Store) UpdateTag(ctx context.Context, id uuid.UUID, name, color string) (domain.Tag, error) {
	var tag domain.Tag
	err := s.q(ctx).QueryRow(ctx, `
		UPDATE tags SET name = $2, color = $3
		WHERE id = $1
		RETURNING id, board_id, name, color, created_at
	`, id, name, color).Scan(&tag.ID, &tag.BoardID, &tag.Name, &tag.Color, &tag.CreatedAt)
	if err != nil {
		return domain.Tag{}, readError(err)
	}
	return tag, nil
}

// DeleteTag removes a tag and its card links.
func (s *Store) DeleteTag(ctx context.Context, id uuid.UUID) error {
	tag, err := s.q(ctx).Exec(ctx, `DELETE FROM tags WHERE id = $1`, id)
	if err != nil {
		return writeError(err)
	}
	return requireAffected(tag)
}

// CardTagsByBoard returns all card/tag links on a board.
func (s *Store) CardTagsByBoard(ctx context.Context, boardID uuid.UUID) ([]domain.CardTag, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT card_id, tag_id FROM card_tags WHERE board_id = $1 ORDER BY card_id, tag_id
	`, boardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var links []domain.CardTag
	for rows.Next() {
		var link domain.CardTag
		if err := rows.Scan(&link.CardID, &link.TagID); err != nil {
			return nil, err
		}
		links = append(links, link)
	}
	return links, rows.Err()
}

// CardTagIDs returns the tag IDs attached to one card.
func (s *Store) CardTagIDs(ctx context.Context, cardID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT tag_id FROM card_tags WHERE card_id = $1 ORDER BY tag_id
	`, cardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// ReplaceCardTags replaces all tags on a card.
func (s *Store) ReplaceCardTags(ctx context.Context, boardID, cardID uuid.UUID, tagIDs []uuid.UUID) error {
	if _, err := s.q(ctx).Exec(ctx, `DELETE FROM card_tags WHERE card_id = $1`, cardID); err != nil {
		return writeError(err)
	}
	for _, tagID := range tagIDs {
		if _, err := s.q(ctx).Exec(ctx, `
			INSERT INTO card_tags (board_id, card_id, tag_id)
			VALUES ($1, $2, $3)
			ON CONFLICT DO NOTHING
		`, boardID, cardID, tagID); err != nil {
			return writeError(err)
		}
	}
	return nil
}
