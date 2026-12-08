package postgres

import (
	"context"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

// ChecklistByCard returns a card's checklist in order.
func (s *Store) ChecklistByCard(ctx context.Context, cardID uuid.UUID) ([]domain.ChecklistItem, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT id, card_id, text, done, position, created_at, updated_at
		FROM checklist_items
		WHERE card_id = $1
		ORDER BY position, id
	`, cardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []domain.ChecklistItem
	for rows.Next() {
		var item domain.ChecklistItem
		if err := rows.Scan(&item.ID, &item.CardID, &item.Text, &item.Done, &item.Position, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// ChecklistByBoard returns every checklist item on a board.
func (s *Store) ChecklistByBoard(ctx context.Context, boardID uuid.UUID) ([]domain.ChecklistItem, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT ci.id, ci.card_id, ci.text, ci.done, ci.position, ci.created_at, ci.updated_at
		FROM checklist_items ci
		JOIN cards c ON c.id = ci.card_id
		WHERE c.board_id = $1
		ORDER BY ci.card_id, ci.position, ci.id
	`, boardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []domain.ChecklistItem
	for rows.Next() {
		var item domain.ChecklistItem
		if err := rows.Scan(&item.ID, &item.CardID, &item.Text, &item.Done, &item.Position, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// CreateChecklistItem inserts an item.
func (s *Store) CreateChecklistItem(ctx context.Context, item domain.ChecklistItem) error {
	_, err := s.q(ctx).Exec(ctx, `
		INSERT INTO checklist_items (id, card_id, text, done, position, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, item.ID, item.CardID, item.Text, item.Done, item.Position, item.CreatedAt, item.UpdatedAt)
	return writeError(err)
}

// ChecklistItemByID loads one item.
func (s *Store) ChecklistItemByID(ctx context.Context, id uuid.UUID) (domain.ChecklistItem, error) {
	var item domain.ChecklistItem
	err := s.q(ctx).QueryRow(ctx, `
		SELECT id, card_id, text, done, position, created_at, updated_at
		FROM checklist_items WHERE id = $1
	`, id).Scan(&item.ID, &item.CardID, &item.Text, &item.Done, &item.Position, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		return domain.ChecklistItem{}, readError(err)
	}
	return item, nil
}

// UpdateChecklistItem updates text and done state.
func (s *Store) UpdateChecklistItem(ctx context.Context, item domain.ChecklistItem) (domain.ChecklistItem, error) {
	var updated domain.ChecklistItem
	err := s.q(ctx).QueryRow(ctx, `
		UPDATE checklist_items SET text = $2, done = $3, updated_at = $4
		WHERE id = $1
		RETURNING id, card_id, text, done, position, created_at, updated_at
	`, item.ID, item.Text, item.Done, item.UpdatedAt).Scan(
		&updated.ID, &updated.CardID, &updated.Text, &updated.Done, &updated.Position,
		&updated.CreatedAt, &updated.UpdatedAt,
	)
	if err != nil {
		return domain.ChecklistItem{}, readError(err)
	}
	return updated, nil
}

// DeleteChecklistItem removes an item.
func (s *Store) DeleteChecklistItem(ctx context.Context, id uuid.UUID) error {
	tag, err := s.q(ctx).Exec(ctx, `DELETE FROM checklist_items WHERE id = $1`, id)
	if err != nil {
		return writeError(err)
	}
	return requireAffected(tag)
}

// MaxChecklistPosition returns the last position on a card, or 0.
func (s *Store) MaxChecklistPosition(ctx context.Context, cardID uuid.UUID) (int64, error) {
	var position int64
	err := s.q(ctx).QueryRow(ctx, `
		SELECT COALESCE(MAX(position), 0) FROM checklist_items WHERE card_id = $1
	`, cardID).Scan(&position)
	return position, err
}
