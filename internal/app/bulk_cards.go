package app

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

func columnTopLevelCards(cards []domain.Card, columnID uuid.UUID) []domain.Card {
	var result []domain.Card
	for _, card := range cards {
		if card.ParentID != nil || card.ColumnID == nil || *card.ColumnID != columnID {
			continue
		}
		result = append(result, card)
	}
	return result
}

// MoveAllCards moves every active top-level card in a column (with its
// sub-cards) to another column on the same board, preserving their order.
func (s *ContentService) MoveAllCards(ctx context.Context, actor Identity, columnID, targetColumnID uuid.UUID) (int, error) {
	source, err := s.columns.ColumnByID(ctx, columnID)
	if err != nil {
		return 0, err
	}
	if _, err := s.writer(ctx, actor, source.BoardID); err != nil {
		return 0, err
	}
	if columnID == targetColumnID {
		return 0, domain.Invalid("target_column_id", "choose a different destination column")
	}
	target, err := s.columns.ColumnByID(ctx, targetColumnID)
	if err != nil {
		return 0, err
	}
	if target.BoardID != source.BoardID {
		return 0, domain.Invalid("target_column_id", "column does not belong to this board")
	}

	cards, err := s.cards.CardsByBoard(ctx, source.BoardID, 100000)
	if err != nil {
		return 0, err
	}
	moving := columnTopLevelCards(cards, columnID)
	if len(moving) == 0 {
		return 0, nil
	}
	movingIDs := make(map[uuid.UUID]bool, len(moving))
	for _, card := range moving {
		movingIDs[card.ID] = true
	}
	if err := s.enforcePointsMutation(ctx, source.BoardID, func(current []domain.Card) []domain.Card {
		next := append([]domain.Card(nil), current...)
		for i := range next {
			if movingIDs[next[i].ID] {
				next[i].ColumnID = &target.ID
			}
		}
		return next
	}); err != nil {
		return 0, err
	}

	now := s.clock.Now()
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if _, err := s.boards.LockBoard(txCtx, source.BoardID); err != nil {
			return err
		}
		if _, err := s.columns.LockColumn(txCtx, target.ID); err != nil {
			return err
		}
		max, err := s.cards.MaxCardPosition(txCtx, &target.ID, nil)
		if err != nil {
			return err
		}
		for _, card := range moving {
			position, ok := domain.AppendPosition(max)
			if !ok {
				return fmt.Errorf("card position overflow")
			}
			if err := s.cards.MoveCard(txCtx, card.ID, &target.ID, nil, position, now); err != nil {
				return err
			}
			max = position
		}
		return s.boards.BumpVersion(txCtx, source.BoardID, now)
	})
	if err != nil {
		return 0, err
	}
	s.publishAfterCommit(ctx, actor, source.BoardID, EventCardMoved, map[string]any{
		"column_id":        source.ID.String(),
		"target_column_id": target.ID.String(),
		"count":            len(moving),
	})
	return len(moving), nil
}

// ArchiveAllCards archives every active top-level card in a column and its
// sub-cards. Empty columns are a successful no-op.
func (s *ContentService) ArchiveAllCards(ctx context.Context, actor Identity, columnID uuid.UUID) (int, error) {
	column, err := s.columns.ColumnByID(ctx, columnID)
	if err != nil {
		return 0, err
	}
	if _, err := s.writer(ctx, actor, column.BoardID); err != nil {
		return 0, err
	}
	cards, err := s.cards.CardsByBoard(ctx, column.BoardID, 100000)
	if err != nil {
		return 0, err
	}
	archiving := columnTopLevelCards(cards, columnID)
	if len(archiving) == 0 {
		return 0, nil
	}
	now := s.clock.Now()
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if _, err := s.boards.LockBoard(txCtx, column.BoardID); err != nil {
			return err
		}
		for _, card := range archiving {
			if err := s.cards.ArchiveCard(txCtx, card.ID, now); err != nil {
				return err
			}
		}
		return s.boards.BumpVersion(txCtx, column.BoardID, now)
	})
	if err != nil {
		return 0, err
	}
	s.publishAfterCommit(ctx, actor, column.BoardID, EventCardUpdated, map[string]any{
		"column_id": column.ID.String(),
		"archived":  true,
		"count":     len(archiving),
	})
	return len(archiving), nil
}

// DeleteAllCards removes every active top-level card in a column and its
// sub-cards. Archived cards stay recoverable in the archived list.
func (s *ContentService) DeleteAllCards(ctx context.Context, actor Identity, columnID uuid.UUID) (int, error) {
	column, err := s.columns.ColumnByID(ctx, columnID)
	if err != nil {
		return 0, err
	}
	if _, err := s.writer(ctx, actor, column.BoardID); err != nil {
		return 0, err
	}
	cards, err := s.cards.CardsByBoard(ctx, column.BoardID, 100000)
	if err != nil {
		return 0, err
	}
	deleting := columnTopLevelCards(cards, columnID)
	if len(deleting) == 0 {
		return 0, nil
	}
	now := s.clock.Now()
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if _, err := s.boards.LockBoard(txCtx, column.BoardID); err != nil {
			return err
		}
		for _, card := range deleting {
			if err := s.cards.DeleteCard(txCtx, card.ID); err != nil {
				return err
			}
		}
		return s.boards.BumpVersion(txCtx, column.BoardID, now)
	})
	if err != nil {
		return 0, err
	}
	s.publishAfterCommit(ctx, actor, column.BoardID, EventCardDeleted, map[string]any{
		"column_id": column.ID.String(),
		"count":     len(deleting),
	})
	return len(deleting), nil
}
