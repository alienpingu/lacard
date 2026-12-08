package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/app"
	"github.com/alienpingu/lacard/internal/domain"
)

// CreateColumn inserts a column.
func (s *Store) CreateColumn(ctx context.Context, column domain.Column) error {
	_, err := s.q(ctx).Exec(ctx, `
		INSERT INTO columns (id, board_id, title, position, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, column.ID, column.BoardID, column.Title, column.Position, column.CreatedAt, column.UpdatedAt)
	return writeError(err)
}

// ColumnByID loads one column.
func (s *Store) ColumnByID(ctx context.Context, id uuid.UUID) (domain.Column, error) {
	var column domain.Column
	err := s.q(ctx).QueryRow(ctx, `
		SELECT id, board_id, title, position, created_at, updated_at
		FROM columns WHERE id = $1
	`, id).Scan(&column.ID, &column.BoardID, &column.Title, &column.Position, &column.CreatedAt, &column.UpdatedAt)
	if err != nil {
		return domain.Column{}, readError(err)
	}
	return column, nil
}

// LockColumn loads a column with a row lock.
func (s *Store) LockColumn(ctx context.Context, id uuid.UUID) (domain.Column, error) {
	var column domain.Column
	err := s.q(ctx).QueryRow(ctx, `
		SELECT id, board_id, title, position, created_at, updated_at
		FROM columns WHERE id = $1
		FOR UPDATE
	`, id).Scan(&column.ID, &column.BoardID, &column.Title, &column.Position, &column.CreatedAt, &column.UpdatedAt)
	if err != nil {
		return domain.Column{}, readError(err)
	}
	return column, nil
}

// ListColumns returns a board's columns in order.
func (s *Store) ListColumns(ctx context.Context, boardID uuid.UUID) ([]domain.Column, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT id, board_id, title, position, created_at, updated_at
		FROM columns
		WHERE board_id = $1
		ORDER BY position, id
	`, boardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var columns []domain.Column
	for rows.Next() {
		var column domain.Column
		if err := rows.Scan(&column.ID, &column.BoardID, &column.Title, &column.Position, &column.CreatedAt, &column.UpdatedAt); err != nil {
			return nil, err
		}
		columns = append(columns, column)
	}
	return columns, rows.Err()
}

// UpdateColumn changes a column title.
func (s *Store) UpdateColumn(ctx context.Context, id uuid.UUID, title string, updatedAt time.Time) (domain.Column, error) {
	var column domain.Column
	err := s.q(ctx).QueryRow(ctx, `
		UPDATE columns SET title = $2, updated_at = $3
		WHERE id = $1
		RETURNING id, board_id, title, position, created_at, updated_at
	`, id, title, updatedAt).Scan(
		&column.ID, &column.BoardID, &column.Title, &column.Position, &column.CreatedAt, &column.UpdatedAt,
	)
	if err != nil {
		return domain.Column{}, readError(err)
	}
	return column, nil
}

// MoveColumn sets a column position.
func (s *Store) MoveColumn(ctx context.Context, id uuid.UUID, position int64, updatedAt time.Time) error {
	tag, err := s.q(ctx).Exec(ctx, `
		UPDATE columns SET position = $2, updated_at = $3 WHERE id = $1
	`, id, position, updatedAt)
	if err != nil {
		return writeError(err)
	}
	return requireAffected(tag)
}

// DeleteColumn removes a column. The service checks that it is empty first.
func (s *Store) DeleteColumn(ctx context.Context, id uuid.UUID) error {
	tag, err := s.q(ctx).Exec(ctx, `DELETE FROM columns WHERE id = $1`, id)
	if err != nil {
		return writeError(err)
	}
	return requireAffected(tag)
}

// CountColumnCards counts cards directly in a column.
func (s *Store) CountColumnCards(ctx context.Context, id uuid.UUID) (int, error) {
	var count int
	err := s.q(ctx).QueryRow(ctx, `SELECT count(*) FROM cards WHERE column_id = $1`, id).Scan(&count)
	return count, err
}

// ColumnPositions returns sibling columns ordered by position.
func (s *Store) ColumnPositions(ctx context.Context, boardID, excludeID uuid.UUID) ([]app.Positioned, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT id, position FROM columns
		WHERE board_id = $1 AND id <> $2
		ORDER BY position, id
	`, boardID, excludeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var siblings []app.Positioned
	for rows.Next() {
		var sibling app.Positioned
		if err := rows.Scan(&sibling.ID, &sibling.Position); err != nil {
			return nil, err
		}
		siblings = append(siblings, sibling)
	}
	return siblings, rows.Err()
}

// UpdateColumnPositions applies a rebalance batch.
func (s *Store) UpdateColumnPositions(ctx context.Context, updates []app.PositionUpdate, updatedAt time.Time) error {
	for _, update := range updates {
		if _, err := s.q(ctx).Exec(ctx, `
			UPDATE columns SET position = $2, updated_at = $3 WHERE id = $1
		`, update.ID, update.Position, updatedAt); err != nil {
			return writeError(err)
		}
	}
	return nil
}

// MaxColumnPosition returns the last position, or 0 when empty.
func (s *Store) MaxColumnPosition(ctx context.Context, boardID uuid.UUID) (int64, error) {
	var position int64
	err := s.q(ctx).QueryRow(ctx, `
		SELECT COALESCE(MAX(position), 0) FROM columns WHERE board_id = $1
	`, boardID).Scan(&position)
	return position, err
}
