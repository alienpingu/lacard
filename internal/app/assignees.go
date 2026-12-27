package app

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

// SetCardAssignees replaces a card's assignees with the provided board members.
// The first id is mirrored into cards.assignee_id for backwards compatibility.
func (s *ContentService) SetCardAssignees(ctx context.Context, actor Identity, cardID uuid.UUID, userIDs []uuid.UUID) (CardView, error) {
	card, err := s.cards.CardByID(ctx, cardID)
	if err != nil {
		return CardView{}, err
	}
	if _, err := s.writer(ctx, actor, card.BoardID); err != nil {
		return CardView{}, err
	}
	seen := make(map[uuid.UUID]bool, len(userIDs))
	unique := make([]uuid.UUID, 0, len(userIDs))
	for _, userID := range userIDs {
		if seen[userID] {
			continue
		}
		seen[userID] = true
		if err := s.validateAssignee(ctx, card.BoardID, userID); err != nil {
			return CardView{}, err
		}
		unique = append(unique, userID)
	}
	now := s.clock.Now()
	card.UpdatedAt = now
	if len(unique) > 0 {
		primary := unique[0]
		card.AssigneeID = &primary
	} else {
		card.AssigneeID = nil
	}
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if _, err := s.boards.LockBoard(txCtx, card.BoardID); err != nil {
			return err
		}
		if _, err := s.cards.UpdateCard(txCtx, card); err != nil {
			return err
		}
		if err := s.cards.ReplaceCardAssignees(txCtx, card.ID, unique, now); err != nil {
			return err
		}
		return s.boards.BumpVersion(txCtx, card.BoardID, now)
	})
	if err != nil {
		return CardView{}, fmt.Errorf("set card assignees: %w", err)
	}
	s.publishAfterCommit(ctx, actor, card.BoardID, EventCardUpdated, map[string]any{
		"card_id": card.ID.String(),
	})
	return s.GetCard(ctx, actor, card.ID)
}
