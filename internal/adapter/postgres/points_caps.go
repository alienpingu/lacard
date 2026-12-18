package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

// BoardPointsSettings returns the board's cap settings or defaults when unset.
func (s *Store) BoardPointsSettings(ctx context.Context, boardID uuid.UUID) (domain.BoardPointsSettings, error) {
	settings := domain.BoardPointsSettings{
		BoardID:       boardID,
		PointsCapMode: domain.PointsCapModeWarn,
	}
	err := s.q(ctx).QueryRow(ctx, `
		SELECT points_cap, COALESCE(points_cap_mode, 'warn'), reset_every, COALESCE(reset_unit, ''), reset_at, period_started_at, updated_at
		FROM board_points_settings WHERE board_id = $1
	`, boardID).Scan(
		&settings.PointsCap, &settings.PointsCapMode, &settings.ResetEvery, &settings.ResetUnit,
		&settings.ResetAt, &settings.PeriodStartedAt, &settings.UpdatedAt,
	)
	if err != nil {
		if errors.Is(readError(err), domain.ErrNotFound) {
			return settings, nil
		}
		return domain.BoardPointsSettings{}, err
	}
	return settings, nil
}

// SaveBoardPointsSettings upserts cap settings.
func (s *Store) SaveBoardPointsSettings(ctx context.Context, settings domain.BoardPointsSettings) error {
	var resetUnit *string
	if settings.ResetUnit != "" {
		value := settings.ResetUnit
		resetUnit = &value
	}
	_, err := s.q(ctx).Exec(ctx, `
		INSERT INTO board_points_settings
			(board_id, points_cap, points_cap_mode, reset_every, reset_unit, reset_at, period_started_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (board_id) DO UPDATE SET
			points_cap = EXCLUDED.points_cap,
			points_cap_mode = EXCLUDED.points_cap_mode,
			reset_every = EXCLUDED.reset_every,
			reset_unit = EXCLUDED.reset_unit,
			reset_at = EXCLUDED.reset_at,
			period_started_at = EXCLUDED.period_started_at,
			updated_at = EXCLUDED.updated_at
	`, settings.BoardID, settings.PointsCap, settings.PointsCapMode, settings.ResetEvery,
		resetUnit, settings.ResetAt, settings.PeriodStartedAt, settings.UpdatedAt)
	return writeError(err)
}

// ColumnPointsCaps returns explicit column caps for a board.
func (s *Store) ColumnPointsCaps(ctx context.Context, boardID uuid.UUID) (map[uuid.UUID]float64, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT column_id, points_cap FROM column_points_caps WHERE board_id = $1
	`, boardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	caps := make(map[uuid.UUID]float64)
	for rows.Next() {
		var columnID uuid.UUID
		var cap float64
		if err := rows.Scan(&columnID, &cap); err != nil {
			return nil, err
		}
		caps[columnID] = cap
	}
	return caps, rows.Err()
}

// SetColumnPointsCap upserts or clears one column cap.
func (s *Store) SetColumnPointsCap(ctx context.Context, boardID, columnID uuid.UUID, cap *float64, updatedAt time.Time) error {
	if cap == nil {
		_, err := s.q(ctx).Exec(ctx, `DELETE FROM column_points_caps WHERE column_id = $1 AND board_id = $2`, columnID, boardID)
		return writeError(err)
	}
	_, err := s.q(ctx).Exec(ctx, `
		INSERT INTO column_points_caps (column_id, board_id, points_cap, updated_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (column_id) DO UPDATE SET points_cap = EXCLUDED.points_cap, updated_at = EXCLUDED.updated_at
	`, columnID, boardID, *cap, updatedAt)
	return writeError(err)
}
