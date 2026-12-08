package app

import (
	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

// Positioned is an ordered row loaded from a container.
type Positioned struct {
	ID       uuid.UUID
	Position int64
}

// PositionUpdate is one row in a rebalance batch.
type PositionUpdate struct {
	ID       uuid.UUID
	Position int64
}

// insertionIndex resolves a before/after pair into an index in siblings.
func insertionIndex(siblings []Positioned, beforeID, afterID *uuid.UUID) (int, error) {
	if beforeID != nil && afterID != nil {
		return 0, domain.Invalid("before_id", "use before_id or after_id, not both")
	}

	if beforeID != nil {
		for i, sibling := range siblings {
			if sibling.ID == *beforeID {
				return i, nil
			}
		}
		return 0, domain.Invalid("before_id", "target is not in the same list")
	}

	if afterID != nil {
		for i, sibling := range siblings {
			if sibling.ID == *afterID {
				return i + 1, nil
			}
		}
		return 0, domain.Invalid("after_id", "target is not in the same list")
	}

	return len(siblings), nil
}

// targetPosition computes a position for inserting at index, or reports that a
// rebalance is needed.
func targetPosition(siblings []Positioned, index int) (int64, bool) {
	var prev, next *int64
	if index > 0 {
		value := siblings[index-1].Position
		prev = &value
	}
	if index < len(siblings) {
		value := siblings[index].Position
		next = &value
	}

	switch {
	case prev == nil && next == nil:
		return domain.PositionStep, true
	case prev == nil:
		return domain.BetweenPositions(0, *next)
	case next == nil:
		return domain.AppendPosition(*prev)
	default:
		return domain.BetweenPositions(*prev, *next)
	}
}

// rebalancedOrder returns the full ordered list with movingID inserted at index
// and evenly spaced positions.
func rebalancedOrder(siblings []Positioned, movingID uuid.UUID, index int) []PositionUpdate {
	ids := make([]uuid.UUID, 0, len(siblings)+1)
	for i, sibling := range siblings {
		if i == index {
			ids = append(ids, movingID)
		}
		ids = append(ids, sibling.ID)
	}
	if index >= len(siblings) {
		ids = append(ids, movingID)
	}

	updates := make([]PositionUpdate, len(ids))
	for i, id := range ids {
		updates[i] = PositionUpdate{ID: id, Position: int64(i+1) * domain.PositionStep}
	}
	return updates
}

// splitMoving removes the moving row from a batch and returns its position.
func splitMoving(updates []PositionUpdate, movingID uuid.UUID) (int64, []PositionUpdate) {
	var position int64
	rest := make([]PositionUpdate, 0, len(updates)-1)
	for _, update := range updates {
		if update.ID == movingID {
			position = update.Position
			continue
		}
		rest = append(rest, update)
	}
	return position, rest
}
