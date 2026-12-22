package app

import (
	"context"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

// ArchiveCard hides a card and its descendant subtree from normal views.
func (s *ContentService) ArchiveCard(ctx context.Context, actor Identity, cardID uuid.UUID) (domain.Card, error) {
	card, err := s.cards.CardByID(ctx, cardID)
	if err != nil {
		return domain.Card{}, err
	}
	if _, err := s.writer(ctx, actor, card.BoardID); err != nil {
		return domain.Card{}, err
	}
	if card.ArchivedAt != nil {
		return card, nil
	}
	now := s.clock.Now()
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if _, err := s.boards.LockBoard(txCtx, card.BoardID); err != nil {
			return err
		}
		if err := s.cards.ArchiveCard(txCtx, card.ID, now); err != nil {
			return err
		}
		return s.boards.BumpVersion(txCtx, card.BoardID, now)
	})
	if err != nil {
		return domain.Card{}, err
	}
	card.ArchivedAt = &now
	card.UpdatedAt = now
	s.publishAfterCommit(ctx, actor, card.BoardID, EventCardUpdated, map[string]any{
		"card_id": card.ID.String(), "archived": true,
	})
	return card, nil
}

// UnarchiveCard restores an archived card and its subtree to normal views.
func (s *ContentService) UnarchiveCard(ctx context.Context, actor Identity, cardID uuid.UUID) (domain.Card, error) {
	card, err := s.cards.CardByID(ctx, cardID)
	if err != nil {
		return domain.Card{}, err
	}
	if _, err := s.writer(ctx, actor, card.BoardID); err != nil {
		return domain.Card{}, err
	}
	if card.ArchivedAt == nil {
		return card, nil
	}
	now := s.clock.Now()
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if _, err := s.boards.LockBoard(txCtx, card.BoardID); err != nil {
			return err
		}
		if err := s.cards.UnarchiveCard(txCtx, card.ID, now); err != nil {
			return err
		}
		return s.boards.BumpVersion(txCtx, card.BoardID, now)
	})
	if err != nil {
		return domain.Card{}, err
	}
	card.ArchivedAt = nil
	card.UpdatedAt = now
	s.publishAfterCommit(ctx, actor, card.BoardID, EventCardUpdated, map[string]any{
		"card_id": card.ID.String(), "archived": false,
	})
	return card, nil
}
