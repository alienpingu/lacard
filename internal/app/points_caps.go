package app

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

// BoardPointsSettingsCommand sets owner-managed board caps.
type BoardPointsSettingsCommand struct {
	PointsCap     *float64
	PointsCapMode string
	ResetEvery    *int
	ResetUnit     string
}

type capUsage struct {
	Board   float64
	Columns map[uuid.UUID]float64
}

func (s *ContentService) pointsSettings(ctx context.Context, boardID uuid.UUID, now time.Time) (domain.BoardPointsSettings, error) {
	settings := domain.BoardPointsSettings{BoardID: boardID, PointsCapMode: domain.PointsCapModeWarn}
	if s.pointsCaps == nil {
		return settings, nil
	}
	settings, err := s.pointsCaps.BoardPointsSettings(ctx, boardID)
	if err != nil {
		return domain.BoardPointsSettings{}, err
	}
	if strings.TrimSpace(settings.PointsCapMode) == "" {
		settings.PointsCapMode = domain.PointsCapModeWarn
	}
	if settings.ResetEvery != nil && settings.ResetUnit != "" && settings.ResetAt != nil && !now.Before(*settings.ResetAt) {
		boundary := *settings.ResetAt
		next := domain.AdvancePointsReset(boundary, *settings.ResetEvery, settings.ResetUnit)
		for !next.After(now) {
			boundary = next
			next = domain.AdvancePointsReset(boundary, *settings.ResetEvery, settings.ResetUnit)
		}
		settings.PeriodStartedAt = &boundary
		settings.ResetAt = &next
		settings.UpdatedAt = now
		if err := s.pointsCaps.SaveBoardPointsSettings(ctx, settings); err != nil {
			return domain.BoardPointsSettings{}, err
		}
	}
	return settings, nil
}

// SetBoardPointsSettings updates owner-managed board cap and reset settings.
func (s *ContentService) SetBoardPointsSettings(ctx context.Context, actor Identity, boardID uuid.UUID, cmd BoardPointsSettingsCommand) (domain.BoardPointsSettings, error) {
	if _, err := s.access.Owner(ctx, actor, boardID); err != nil {
		return domain.BoardPointsSettings{}, err
	}
	if s.pointsCaps == nil {
		return domain.BoardPointsSettings{}, domain.Invalid("points_cap", "point caps are not available")
	}
	mode := strings.TrimSpace(cmd.PointsCapMode)
	if mode == "" {
		mode = domain.PointsCapModeWarn
	}
	unit := strings.TrimSpace(cmd.ResetUnit)
	if cmd.ResetEvery == nil {
		unit = ""
	}
	if err := domain.ValidatePointsCap(cmd.PointsCap); err != nil {
		return domain.BoardPointsSettings{}, err
	}
	if err := domain.ValidatePointsCapMode(mode); err != nil {
		return domain.BoardPointsSettings{}, err
	}
	if err := domain.ValidatePointsReset(cmd.ResetEvery, unit); err != nil {
		return domain.BoardPointsSettings{}, err
	}
	now := s.clock.Now()
	settings := domain.BoardPointsSettings{
		BoardID:       boardID,
		PointsCap:     cmd.PointsCap,
		PointsCapMode: mode,
		ResetEvery:    cmd.ResetEvery,
		ResetUnit:     unit,
		UpdatedAt:     now,
	}
	if cmd.ResetEvery != nil {
		next := domain.AdvancePointsReset(now, *cmd.ResetEvery, unit)
		settings.ResetAt = &next
	}
	err := s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if _, err := s.boards.LockBoard(txCtx, boardID); err != nil {
			return err
		}
		if err := s.pointsCaps.SaveBoardPointsSettings(txCtx, settings); err != nil {
			return err
		}
		return s.boards.BumpVersion(txCtx, boardID, now)
	})
	if err != nil {
		return domain.BoardPointsSettings{}, err
	}
	s.publishAfterCommit(ctx, actor, boardID, EventBoardUpdated, map[string]any{"points_cap": settings.PointsCap})
	return settings, nil
}

// SetColumnPointsCap updates or clears one column's point cap (owner only).
func (s *ContentService) SetColumnPointsCap(ctx context.Context, actor Identity, columnID uuid.UUID, pointsCap *float64) (*float64, error) {
	column, err := s.columns.ColumnByID(ctx, columnID)
	if err != nil {
		return nil, err
	}
	if _, err := s.access.Owner(ctx, actor, column.BoardID); err != nil {
		return nil, err
	}
	if s.pointsCaps == nil {
		return nil, domain.Invalid("points_cap", "point caps are not available")
	}
	if err := domain.ValidatePointsCap(pointsCap); err != nil {
		return nil, err
	}
	now := s.clock.Now()
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if _, err := s.boards.LockBoard(txCtx, column.BoardID); err != nil {
			return err
		}
		if err := s.pointsCaps.SetColumnPointsCap(txCtx, column.BoardID, column.ID, pointsCap, now); err != nil {
			return err
		}
		return s.boards.BumpVersion(txCtx, column.BoardID, now)
	})
	if err != nil {
		return nil, err
	}
	s.publishAfterCommit(ctx, actor, column.BoardID, EventColumnUpdated, map[string]any{
		"column_id":  column.ID.String(),
		"points_cap": pointsCap,
	})
	return pointsCap, nil
}

func computeCapUsage(columns []domain.Column, cards []domain.Card, settings domain.BoardPointsSettings) capUsage {
	usage := capUsage{Columns: make(map[uuid.UUID]float64)}
	columnTitles := make(map[uuid.UUID]string, len(columns))
	doneColumns := make(map[uuid.UUID]bool, len(columns))
	for _, column := range columns {
		columnTitles[column.ID] = column.Title
		if strings.EqualFold(strings.TrimSpace(column.Title), "done") {
			doneColumns[column.ID] = true
		}
	}
	byID := make(map[uuid.UUID]domain.Card, len(cards))
	for _, card := range cards {
		byID[card.ID] = card
	}
	for _, card := range cards {
		if card.Done || card.Estimate == nil || *card.Estimate <= 0 {
			continue
		}
		if settings.PeriodStartedAt != nil && card.CreatedAt.Before(*settings.PeriodStartedAt) {
			continue
		}
		columnID := card.ColumnID
		root := card
		for root.ParentID != nil {
			parent, ok := byID[*root.ParentID]
			if !ok {
				root = domain.Card{}
				break
			}
			root = parent
		}
		if root.ID != uuid.Nil {
			columnID = root.ColumnID
		}
		if columnID == nil || doneColumns[*columnID] {
			continue
		}
		usage.Board += *card.Estimate
		usage.Columns[*columnID] += *card.Estimate
	}
	return usage
}

func (s *ContentService) enforcePointsMutation(ctx context.Context, boardID uuid.UUID, mutate func([]domain.Card) []domain.Card) error {
	if s.pointsCaps == nil {
		return nil
	}
	now := s.clock.Now()
	settings, err := s.pointsSettings(ctx, boardID, now)
	if err != nil {
		return err
	}
	if settings.PointsCapMode != domain.PointsCapModeBlock {
		return nil
	}
	columns, err := s.columns.ListColumns(ctx, boardID)
	if err != nil {
		return err
	}
	cards, err := s.cards.CardsByBoard(ctx, boardID, 100000)
	if err != nil {
		return err
	}
	oldUsage := computeCapUsage(columns, cards, settings)
	newUsage := computeCapUsage(columns, mutate(cards), settings)
	if settings.PointsCap != nil && newUsage.Board > *settings.PointsCap && newUsage.Board > oldUsage.Board {
		return domain.Invalid("points_cap", fmt.Sprintf("board point cap of %s points exceeded", formatPoints(*settings.PointsCap)))
	}
	caps, err := s.pointsCaps.ColumnPointsCaps(ctx, boardID)
	if err != nil {
		return err
	}
	for columnID, cap := range caps {
		if newUsage.Columns[columnID] > cap && newUsage.Columns[columnID] > oldUsage.Columns[columnID] {
			title := ""
			for _, column := range columns {
				if column.ID == columnID {
					title = column.Title
					break
				}
			}
			return domain.Invalid("column_points_cap", fmt.Sprintf("column %q point cap of %s points exceeded", title, formatPoints(cap)))
		}
	}
	return nil
}

func formatPoints(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}
