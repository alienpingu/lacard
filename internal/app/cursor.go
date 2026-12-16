package app

import (
	"context"
	"fmt"
	"math"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

// CursorServiceConfig wires live cursor broadcasting.
type CursorServiceConfig struct {
	Boards    BoardRepository
	Clock     Clock
	Publisher Publisher
	Privacy   BoardPrivacy
}

// CursorService broadcasts ephemeral, normalized cursor positions to board
// members. Nothing is persisted.
type CursorService struct {
	boards    BoardRepository
	clock     Clock
	publisher Publisher
	privacy   BoardPrivacy
	access    Access
}

// NewCursorService validates dependencies.
func NewCursorService(cfg CursorServiceConfig) (*CursorService, error) {
	if cfg.Boards == nil || cfg.Clock == nil {
		return nil, fmt.Errorf("cursor service: boards and clock are required")
	}
	return &CursorService{
		boards:    cfg.Boards,
		clock:     cfg.Clock,
		publisher: cfg.Publisher,
		privacy:   cfg.Privacy,
		access:    NewAccess(cfg.Boards),
	}, nil
}

// Publish validates board membership and broadcasts one cursor move. In
// private mode the event is accepted but not delivered.
func (s *CursorService) Publish(ctx context.Context, actor Identity, boardID uuid.UUID, x, y float64) error {
	if _, err := s.access.Reader(ctx, actor, boardID); err != nil {
		return err
	}
	if math.IsNaN(x) || math.IsNaN(y) || math.IsInf(x, 0) || math.IsInf(y, 0) {
		return domain.Invalid("position", "must be finite coordinates")
	}
	if s.privacy != nil && s.privacy.Private(ctx, boardID) {
		return nil
	}
	board, err := s.boards.BoardByID(ctx, boardID)
	if err != nil {
		return err
	}
	if s.publisher != nil {
		_ = s.publisher.PublishBoard(ctx, BoardEvent{
			V:            1,
			Type:         EventCursorMoved,
			BoardID:      boardID,
			BoardVersion: board.Version,
			ActorID:      actor.UserID,
			At:           s.clock.Now(),
			Data: map[string]any{
				"board_id":     boardID.String(),
				"user_id":      actor.UserID.String(),
				"display_name": actor.DisplayName,
				"x":            clampUnit(x),
				"y":            clampUnit(y),
				"ts":           s.clock.Now().UnixMilli(),
			},
		})
	}
	return nil
}

func clampUnit(value float64) float64 {
	if value < 0 {
		return 0
	}
	if value > 1 {
		return 1
	}
	return value
}
