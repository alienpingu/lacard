package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

const cloneTitleSuffix = " (copia)"

// CloneCardCommand describes a card duplication.
type CloneCardCommand struct {
	TargetBoardID  *uuid.UUID
	TargetColumnID *uuid.UUID
	TargetParentID *uuid.UUID
	// IncludeChildren defaults to true when nil.
	IncludeChildren *bool
}

type cloneNode struct {
	source      domain.Card
	id          uuid.UUID
	children    []*cloneNode
	checklist   []domain.ChecklistItem
	tagIDs      []uuid.UUID
	assigneeIDs []uuid.UUID
}

// CloneCard duplicates a card and, by default, its entire descendant subtree
// in one transaction. Comments are not copied.
func (s *ContentService) CloneCard(ctx context.Context, actor Identity, cardID uuid.UUID, cmd CloneCardCommand) (CardView, error) {
	source, err := s.cards.CardByID(ctx, cardID)
	if err != nil {
		return CardView{}, err
	}
	if _, err := s.access.Writer(ctx, actor, source.BoardID); err != nil {
		return CardView{}, err
	}
	if cmd.TargetColumnID != nil && cmd.TargetParentID != nil {
		return CardView{}, domain.Invalid("target", "use target_column_id or target_parent_id, not both")
	}
	includeChildren := true
	if cmd.IncludeChildren != nil {
		includeChildren = *cmd.IncludeChildren
	}
	destinationBoardID := source.BoardID
	if cmd.TargetBoardID != nil {
		destinationBoardID = *cmd.TargetBoardID
	}
	crossBoard := destinationBoardID != source.BoardID
	if crossBoard {
		if _, err := s.writer(ctx, actor, destinationBoardID); err != nil {
			return CardView{}, err
		}
		if cmd.TargetColumnID == nil && cmd.TargetParentID == nil {
			return CardView{}, domain.Invalid("target_board_id", "provide target_column_id or target_parent_id for another board")
		}
	}

	destinationColumn := source.ColumnID
	destinationParent := source.ParentID
	if crossBoard {
		destinationColumn = nil
		destinationParent = nil
	}
	if cmd.TargetColumnID != nil {
		column, err := s.columns.ColumnByID(ctx, *cmd.TargetColumnID)
		if err != nil {
			return CardView{}, err
		}
		if column.BoardID != destinationBoardID {
			return CardView{}, domain.Invalid("target_column_id", "must belong to the destination board")
		}
		destinationColumn = &column.ID
		destinationParent = nil
	}
	if cmd.TargetParentID != nil {
		parent, err := s.cards.CardByID(ctx, *cmd.TargetParentID)
		if err != nil {
			return CardView{}, err
		}
		if parent.BoardID != destinationBoardID {
			return CardView{}, domain.Invalid("target_parent_id", "must belong to the destination board")
		}
		if !crossBoard {
			if err := s.ensureNotDescendant(ctx, parent.ID, source.ID); err != nil {
				return CardView{}, err
			}
		}
		depth, err := s.cards.CardDepth(ctx, parent.ID)
		if err != nil {
			return CardView{}, err
		}
		if depth+1 > domain.MaxCardDepth {
			return CardView{}, domain.Invalid("target_parent_id", fmt.Sprintf("sub-cards can be nested at most %d levels", domain.MaxCardDepth))
		}
		destinationParent = &parent.ID
		destinationColumn = nil
	}

	root, err := s.loadCloneNode(ctx, source, includeChildren)
	if err != nil {
		return CardView{}, err
	}
	if err := s.validateCloneDepth(ctx, root, destinationParent); err != nil {
		return CardView{}, err
	}

	ids, err := s.assignCloneIDs(root)
	if err != nil {
		return CardView{}, err
	}
	now := s.clock.Now()
	var tagMap map[uuid.UUID]uuid.UUID
	var newDestTags []domain.Tag
	if crossBoard {
		tagMap, newDestTags, err = s.planCloneTags(ctx, ids, source.BoardID, destinationBoardID, now)
		if err != nil {
			return CardView{}, err
		}
	}

	// Plan positions for the root container.
	rootPosition, clonePositions, rootUpdates, err := s.planCloneRoot(ctx, source, root.id, destinationColumn, destinationParent)
	if err != nil {
		return CardView{}, err
	}
	// Plan positions for every cloned parent's children.
	childUpdates := make(map[uuid.UUID][]PositionUpdate, len(ids))
	if includeChildren {
		for _, node := range ids {
			if len(node.children) == 0 {
				continue
			}
			updates, err := s.planCloneChildren(ctx, node, clonePositions)
			if err != nil {
				return CardView{}, err
			}
			childUpdates[node.id] = updates
		}
	}

	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if destinationParent == nil {
			if destinationColumn != nil {
				if _, err := s.columns.LockColumn(txCtx, *destinationColumn); err != nil {
					return err
				}
			}
		} else {
			if _, err := s.cards.LockCard(txCtx, *destinationParent); err != nil {
				return err
			}
		}

		for _, tag := range newDestTags {
			if err := s.tags.CreateTag(txCtx, tag); err != nil {
				return err
			}
		}
		for _, node := range ids {
			card := node.source
			card.ID = node.id
			card.BoardID = destinationBoardID
			card.Title = node.source.Title
			if node == root {
				card.Title = node.source.Title + cloneTitleSuffix
				card.ColumnID = destinationColumn
				card.ParentID = destinationParent
			} else {
				parent := cloneParent(root, node)
				if parent == nil {
					return fmt.Errorf("clone card: missing clone parent")
				}
				parentID := parent.id
				card.ColumnID = nil
				card.ParentID = &parentID
			}
			card.BlockedByCardID = nil
			var allowedAssignees []uuid.UUID
			sourceAssignees := node.assigneeIDs
			if len(sourceAssignees) == 0 && card.AssigneeID != nil {
				sourceAssignees = []uuid.UUID{*card.AssigneeID}
			}
			for _, assigneeID := range sourceAssignees {
				if crossBoard {
					if _, err := s.boards.Role(txCtx, destinationBoardID, assigneeID); err != nil {
						if errors.Is(err, domain.ErrNotFound) {
							continue
						}
						return err
					}
				}
				allowedAssignees = append(allowedAssignees, assigneeID)
			}
			if len(allowedAssignees) > 0 {
				primary := allowedAssignees[0]
				card.AssigneeID = &primary
			} else {
				card.AssigneeID = nil
			}
			card.CreatedBy = actor.UserID
			card.CreatedAt = now
			card.UpdatedAt = now
			if position, ok := clonePositions[node.id]; ok {
				card.Position = position
			} else if node == root {
				card.Position = rootPosition
			}
			if err := s.cards.CreateCard(txCtx, card); err != nil {
				return err
			}
			if len(allowedAssignees) > 0 {
				if err := s.cards.ReplaceCardAssignees(txCtx, card.ID, allowedAssignees, now); err != nil {
					return err
				}
			}
			if len(node.tagIDs) > 0 {
				tagIDs := node.tagIDs
				if crossBoard {
					tagIDs = make([]uuid.UUID, 0, len(node.tagIDs))
					for _, sourceTagID := range node.tagIDs {
						if mapped, ok := tagMap[sourceTagID]; ok {
							tagIDs = append(tagIDs, mapped)
						}
					}
				}
				if len(tagIDs) > 0 {
					if err := s.cardTags.ReplaceCardTags(txCtx, destinationBoardID, node.id, tagIDs); err != nil {
						return err
					}
				}
			}
			for _, item := range node.checklist {
				id, err := s.ids.New()
				if err != nil {
					return err
				}
				item.ID = id
				item.CardID = node.id
				item.CreatedAt = now
				item.UpdatedAt = now
				if err := s.checklists.CreateChecklistItem(txCtx, item); err != nil {
					return err
				}
			}
		}

		// Remap blockers now that every clone exists.
		for _, node := range ids {
			if node.source.BlockedByCardID == nil {
				continue
			}
			var blockedBy uuid.UUID
			ok := false
			for _, candidate := range ids {
				if candidate.source.ID == *node.source.BlockedByCardID {
					blockedBy, ok = candidate.id, true
					break
				}
			}
			if !ok {
				continue
			}
			card, err := s.cards.CardByID(txCtx, node.id)
			if err != nil {
				return err
			}
			card.BlockedByCardID = &blockedBy
			if _, err := s.cards.UpdateCard(txCtx, card); err != nil {
				return err
			}
		}

		if len(rootUpdates) > 0 {
			if err := s.cards.UpdateCardPositions(txCtx, rootUpdates, now); err != nil {
				return err
			}
		}
		for _, updates := range childUpdates {
			if len(updates) > 0 {
				if err := s.cards.UpdateCardPositions(txCtx, updates, now); err != nil {
					return err
				}
			}
		}
		return s.boards.BumpVersion(txCtx, destinationBoardID, now)
	})
	if err != nil {
		return CardView{}, err
	}

	s.publishAfterCommit(ctx, actor, destinationBoardID, EventCardCreated, map[string]any{
		"card_id":     root.id.String(),
		"cloned_from": source.ID.String(),
	})
	return s.GetCard(ctx, actor, root.id)
}

func (s *ContentService) planCloneTags(ctx context.Context, nodes []*cloneNode, sourceBoardID, destBoardID uuid.UUID, now time.Time) (map[uuid.UUID]uuid.UUID, []domain.Tag, error) {
	used := make(map[uuid.UUID]bool)
	for _, node := range nodes {
		for _, id := range node.tagIDs {
			used[id] = true
		}
	}
	sourceTags, err := s.tags.TagsByBoard(ctx, sourceBoardID)
	if err != nil {
		return nil, nil, err
	}
	destTags, err := s.tags.TagsByBoard(ctx, destBoardID)
	if err != nil {
		return nil, nil, err
	}
	destByName := make(map[string]domain.Tag, len(destTags))
	for _, tag := range destTags {
		destByName[strings.ToLower(tag.Name)] = tag
	}
	tagMap := make(map[uuid.UUID]uuid.UUID, len(used))
	var created []domain.Tag
	for _, tag := range sourceTags {
		if !used[tag.ID] {
			continue
		}
		if existing, ok := destByName[strings.ToLower(tag.Name)]; ok {
			tagMap[tag.ID] = existing.ID
			continue
		}
		id, err := s.ids.New()
		if err != nil {
			return nil, nil, fmt.Errorf("generate tag id: %w", err)
		}
		clone := domain.Tag{ID: id, BoardID: destBoardID, Name: tag.Name, Color: tag.Color, CreatedAt: now}
		created = append(created, clone)
		destByName[strings.ToLower(tag.Name)] = clone
		tagMap[tag.ID] = id
	}
	return tagMap, created, nil
}

func (s *ContentService) loadCloneNode(ctx context.Context, card domain.Card, includeChildren bool) (*cloneNode, error) {
	node := &cloneNode{source: card}
	checklist, err := s.checklists.ChecklistByCard(ctx, card.ID)
	if err != nil {
		return nil, err
	}
	node.checklist = checklist
	tagIDs, err := s.cardTags.CardTagIDs(ctx, card.ID)
	if err != nil {
		return nil, err
	}
	node.tagIDs = tagIDs
	assigneeIDs, err := s.cards.CardAssigneeIDs(ctx, card.ID)
	if err != nil {
		return nil, err
	}
	node.assigneeIDs = assigneeIDs
	if !includeChildren {
		return node, nil
	}
	children, err := s.cards.ChildCards(ctx, card.ID)
	if err != nil {
		return nil, err
	}
	for _, child := range children {
		childNode, err := s.loadCloneNode(ctx, child, true)
		if err != nil {
			return nil, err
		}
		node.children = append(node.children, childNode)
	}
	return node, nil
}

func (s *ContentService) assignCloneIDs(root *cloneNode) ([]*cloneNode, error) {
	ids := make([]*cloneNode, 0, 8)
	var walk func(node *cloneNode) error
	walk = func(node *cloneNode) error {
		id, err := s.ids.New()
		if err != nil {
			return err
		}
		node.id = id
		ids = append(ids, node)
		for _, child := range node.children {
			if err := walk(child); err != nil {
				return err
			}
		}
		return nil
	}
	return ids, walk(root)
}

func (s *ContentService) validateCloneDepth(ctx context.Context, root *cloneNode, destinationParent *uuid.UUID) error {
	depth := 1
	if destinationParent != nil {
		parentDepth, err := s.cards.CardDepth(ctx, *destinationParent)
		if err != nil {
			return err
		}
		depth = parentDepth + 1
	}
	subtree := subtreeDepth(root)
	if depth+subtree-1 > domain.MaxCardDepth {
		return domain.Invalid("target", fmt.Sprintf("sub-cards can be nested at most %d levels", domain.MaxCardDepth))
	}
	return nil
}

func subtreeDepth(node *cloneNode) int {
	max := 0
	for _, child := range node.children {
		if depth := subtreeDepth(child); depth > max {
			max = depth
		}
	}
	return max + 1
}

func (s *ContentService) ensureNotDescendant(ctx context.Context, candidate, ancestor uuid.UUID) error {
	current := candidate
	for range domain.MaxCardDepth + 1 {
		if current == ancestor {
			return domain.Invalid("target_parent_id", "cannot clone a card inside its own subtree")
		}
		card, err := s.cards.CardByID(ctx, current)
		if err != nil {
			return err
		}
		if card.ParentID == nil {
			return nil
		}
		current = *card.ParentID
	}
	return domain.Invalid("target_parent_id", "cannot clone a card inside its own subtree")
}

func cloneParent(root, target *cloneNode) *cloneNode {
	var walk func(node *cloneNode) *cloneNode
	walk = func(node *cloneNode) *cloneNode {
		for _, child := range node.children {
			if child == target {
				return node
			}
			if found := walk(child); found != nil {
				return found
			}
		}
		return nil
	}
	return walk(root)
}

func (s *ContentService) planCloneRoot(ctx context.Context, source domain.Card, cloneID uuid.UUID, column, parent *uuid.UUID) (int64, map[uuid.UUID]int64, []PositionUpdate, error) {
	positions := make(map[uuid.UUID]int64)
	if column != nil {
		siblings, err := s.cards.CardPositions(ctx, column, nil, uuid.Nil)
		if err != nil {
			return 0, nil, nil, err
		}
		if source.ColumnID != nil && *source.ColumnID == *column {
			return s.planInsertion(ctx, siblings, source.ID, cloneID, positions)
		}
		max, err := s.cards.MaxCardPosition(ctx, column, nil)
		if err != nil {
			return 0, nil, nil, err
		}
		position, ok := domain.AppendPosition(max)
		if !ok {
			return 0, nil, nil, fmt.Errorf("card position overflow")
		}
		return position, positions, nil, nil
	}
	siblings, err := s.cards.CardPositions(ctx, nil, parent, uuid.Nil)
	if err != nil {
		return 0, nil, nil, err
	}
	if source.ParentID != nil && *source.ParentID == *parent {
		return s.planInsertion(ctx, siblings, source.ID, cloneID, positions)
	}
	max, err := s.cards.MaxCardPosition(ctx, nil, parent)
	if err != nil {
		return 0, nil, nil, err
	}
	position, ok := domain.AppendPosition(max)
	if !ok {
		return 0, nil, nil, fmt.Errorf("card position overflow")
	}
	return position, positions, nil, nil
}

func (s *ContentService) planInsertion(_ context.Context, siblings []Positioned, afterID, cloneID uuid.UUID, positions map[uuid.UUID]int64) (int64, map[uuid.UUID]int64, []PositionUpdate, error) {
	updates := planCloneOrder(siblings, afterID, []uuid.UUID{cloneID}, positions)
	var clonePosition int64
	for _, update := range updates {
		if update.ID == cloneID {
			clonePosition = update.Position
		}
	}
	return clonePosition, positions, updates, nil
}

func (s *ContentService) planCloneChildren(ctx context.Context, node *cloneNode, positions map[uuid.UUID]int64) ([]PositionUpdate, error) {
	children := node.children
	if len(children) == 0 {
		return nil, nil
	}
	siblings, err := s.cards.CardPositions(ctx, nil, &node.source.ID, uuid.Nil)
	if err != nil {
		return nil, err
	}
	cloneIDsBySource := make(map[uuid.UUID][]uuid.UUID, len(children))
	for _, child := range children {
		cloneIDsBySource[child.source.ID] = append(cloneIDsBySource[child.source.ID], child.id)
	}
	// planCloneOrder handles one after-ID at a time; merge one row at a time.
	updates := make([]PositionUpdate, 0, len(siblings)+len(children))
	order := make([]uuid.UUID, 0, len(siblings)+len(children))
	seen := make(map[uuid.UUID]bool, len(siblings))
	for _, sibling := range siblings {
		seen[sibling.ID] = true
	}
	for _, sibling := range siblings {
		order = append(order, sibling.ID)
		for _, cloneID := range cloneIDsBySource[sibling.ID] {
			order = append(order, cloneID)
		}
	}
	// Clones whose source was filtered out are appended for safety.
	for _, child := range children {
		if !seen[child.source.ID] {
			order = append(order, child.id)
		}
	}
	for index, id := range order {
		position := int64(index+1) * domain.PositionStep
		positions[id] = position
		updates = append(updates, PositionUpdate{ID: id, Position: position})
	}
	return updates, nil
}

// planCloneOrder returns evenly spaced positions with clones inserted after
// one source row.
func planCloneOrder(siblings []Positioned, afterID uuid.UUID, cloneIDs []uuid.UUID, positions map[uuid.UUID]int64) []PositionUpdate {
	order := make([]uuid.UUID, 0, len(siblings)+len(cloneIDs))
	for _, sibling := range siblings {
		order = append(order, sibling.ID)
		if sibling.ID == afterID {
			order = append(order, cloneIDs...)
		}
	}
	if len(order) == len(siblings) {
		order = append(order, cloneIDs...)
	}
	updates := make([]PositionUpdate, len(order))
	for index, id := range order {
		position := int64(index+1) * domain.PositionStep
		positions[id] = position
		updates[index] = PositionUpdate{ID: id, Position: position}
	}
	return updates
}
