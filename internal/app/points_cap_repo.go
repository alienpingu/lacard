package app

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

// PointsCapRepository stores board/column point caps and reset state.
type PointsCapRepository interface {
	BoardPointsSettings(ctx context.Context, boardID uuid.UUID) (domain.BoardPointsSettings, error)
	SaveBoardPointsSettings(ctx context.Context, settings domain.BoardPointsSettings) error
	ColumnPointsCaps(ctx context.Context, boardID uuid.UUID) (map[uuid.UUID]float64, error)
	SetColumnPointsCap(ctx context.Context, boardID, columnID uuid.UUID, cap *float64, updatedAt time.Time) error
}
