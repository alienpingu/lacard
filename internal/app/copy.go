package app

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

// CopyBoardCommand describes copying a board into another space or outside
// any space (when TargetSpaceID is nil).
type CopyBoardCommand struct {
	Name          *string
	TargetSpaceID *uuid.UUID
}

// CopyBoard duplicates a board's columns, cards, sub-cards, checklists, tags,
// card-tag links, and templates. Comments, chat, notifications, invites,
// members, and the call link are intentionally not copied. Assignees are kept
// only when they are members of the destination.
func (s *ContentService) CopyBoard(ctx context.Context, actor Identity, boardID uuid.UUID, cmd CopyBoardCommand) (domain.Board, error) {
	if !actor.CanWrite() {
		return domain.Board{}, domain.ErrForbidden
	}
	role, err := s.access.Writer(ctx, actor, boardID)
	if err != nil {
		return domain.Board{}, err
	}
	if !role.CanManage() {
		return domain.Board{}, domain.ErrForbidden
	}
	source, err := s.boards.BoardByID(ctx, boardID)
	if err != nil {
		return domain.Board{}, err
	}

	var name string
	if cmd.Name != nil {
		name = domain.NormalizeBoardName(*cmd.Name)
		if err := domain.ValidateBoardName(name); err != nil {
			return domain.Board{}, err
		}
	} else {
		name = defaultCopyBoardName(source.Name)
	}

	var destSpaceID *uuid.UUID
	var spacePosition int64
	allowedAssignees := map[uuid.UUID]bool{actor.UserID: true}

	if cmd.TargetSpaceID != nil {
		if s.spaces == nil {
			return domain.Board{}, fmt.Errorf("copy board: spaces are not available")
		}
		targetRole, err := s.spaces.SpaceRole(ctx, *cmd.TargetSpaceID, actor.UserID)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return domain.Board{}, domain.ErrForbidden
			}
			return domain.Board{}, err
		}
		if !targetRole.CanManage() {
			return domain.Board{}, domain.ErrForbidden
		}
		destSpaceID = cmd.TargetSpaceID

		existing, err := s.boards.BoardsBySpace(ctx, *cmd.TargetSpaceID)
		if err != nil {
			return domain.Board{}, err
		}
		spacePosition = int64(len(existing)+1) * 1024

		members, err := s.spaces.SpaceMembers(ctx, *cmd.TargetSpaceID)
		if err != nil {
			return domain.Board{}, err
		}
		for _, member := range members {
			allowedAssignees[member.UserID] = true
		}
	}

	destID, err := s.ids.New()
	if err != nil {
		return domain.Board{}, fmt.Errorf("generate board id: %w", err)
	}
	now := s.clock.Now()
	dest := domain.Board{
		ID:            destID,
		Name:          name,
		Version:       0,
		SpaceID:       destSpaceID,
		SpacePosition: spacePosition,
		MeetURL:       "",
		IssueURL:      "",
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if err := s.boards.CreateBoard(txCtx, dest); err != nil {
			return err
		}
		if _, err := s.boards.AddMember(txCtx, domain.Membership{
			BoardID:   dest.ID,
			UserID:    actor.UserID,
			Role:      domain.RoleOwner,
			CreatedAt: now,
		}); err != nil {
			return err
		}

		sourceColumns, err := s.columns.ListColumns(txCtx, boardID)
		if err != nil {
			return err
		}
		columnMap := make(map[uuid.UUID]uuid.UUID, len(sourceColumns))
		for _, column := range sourceColumns {
			newID, err := s.ids.New()
			if err != nil {
				return err
			}
			columnMap[column.ID] = newID
			if err := s.columns.CreateColumn(txCtx, domain.Column{
				ID:        newID,
				BoardID:   dest.ID,
				Title:     column.Title,
				Position:  column.Position,
				CreatedAt: now,
				UpdatedAt: now,
			}); err != nil {
				return err
			}
		}

		sourceTags, err := s.tags.TagsByBoard(txCtx, boardID)
		if err != nil {
			return err
		}
		tagMap := make(map[uuid.UUID]uuid.UUID, len(sourceTags))
		for _, tag := range sourceTags {
			newID, err := s.ids.New()
			if err != nil {
				return err
			}
			tagMap[tag.ID] = newID
			if err := s.tags.CreateTag(txCtx, domain.Tag{
				ID:        newID,
				BoardID:   dest.ID,
				Name:      tag.Name,
				Color:     tag.Color,
				CreatedAt: now,
			}); err != nil {
				return err
			}
		}

		sourceCards, err := s.cards.CardsByBoard(txCtx, boardID, 0)
		if err != nil {
			return err
		}
		assigneesByCard, _ := s.cards.CardAssigneeIDsByBoard(txCtx, boardID)
		cardMap := make(map[uuid.UUID]uuid.UUID, len(sourceCards))
		for _, card := range sourceCards {
			newID, err := s.ids.New()
			if err != nil {
				return err
			}
			cardMap[card.ID] = newID
		}

		byID := make(map[uuid.UUID]domain.Card, len(sourceCards))
		for _, card := range sourceCards {
			byID[card.ID] = card
		}
		depth := func(card domain.Card) int {
			seen := map[uuid.UUID]bool{card.ID: true}
			d := 0
			for card.ParentID != nil {
				parent, ok := byID[*card.ParentID]
				if !ok || seen[parent.ID] {
					break
				}
				seen[parent.ID] = true
				d++
				card = parent
			}
			return d
		}
		ordered := append([]domain.Card(nil), sourceCards...)
		sort.SliceStable(ordered, func(i, j int) bool {
			return depth(ordered[i]) < depth(ordered[j])
		})

		blockers := make(map[uuid.UUID]uuid.UUID)
		for _, card := range ordered {
			var columnID *uuid.UUID
			if card.ColumnID != nil {
				if mapped, ok := columnMap[*card.ColumnID]; ok {
					columnID = &mapped
				}
			}
			var parentID *uuid.UUID
			if card.ParentID != nil {
				if mapped, ok := cardMap[*card.ParentID]; ok {
					parentID = &mapped
				}
			}
			// Blocker links are applied in a second pass: the blocker may be
			// created after the blocked card, and the FK requires it first.
			var blockedBy *uuid.UUID
			if card.BlockedByCardID != nil {
				if mapped, ok := cardMap[*card.BlockedByCardID]; ok {
					blockers[cardMap[card.ID]] = mapped
				}
			}
			var assigneeID *uuid.UUID
			var allowed []uuid.UUID
			sourceAssignees := assigneesByCard[card.ID]
			if len(sourceAssignees) == 0 && card.AssigneeID != nil {
				sourceAssignees = []uuid.UUID{*card.AssigneeID}
			}
			for _, id := range sourceAssignees {
				if allowedAssignees[id] {
					allowed = append(allowed, id)
				}
			}
			if len(allowed) > 0 {
				mapped := allowed[0]
				assigneeID = &mapped
			}
			if err := s.cards.CreateCard(txCtx, domain.Card{
				ID:              cardMap[card.ID],
				BoardID:         dest.ID,
				ColumnID:        columnID,
				ParentID:        parentID,
				Title:           card.Title,
				Description:     card.Description,
				Position:        card.Position,
				StartAt:         card.StartAt,
				DueAt:           card.DueAt,
				Estimate:        card.Estimate,
				BlockedByCardID: blockedBy,
				Done:            card.Done,
				AssigneeID:      assigneeID,
				CreatedBy:       actor.UserID,
				CreatedAt:       now,
				UpdatedAt:       now,
			}); err != nil {
				return err
			}
			if len(allowed) > 0 {
				if err := s.cards.ReplaceCardAssignees(txCtx, cardMap[card.ID], allowed, now); err != nil {
					return err
				}
			}
		}
		if s.customFields != nil {
			sourceFields, err := s.customFields.CustomFieldsByBoard(txCtx, boardID)
			if err != nil {
				return err
			}
			fieldMap := make(map[uuid.UUID]domain.BoardCustomField, len(sourceFields))
			for _, field := range sourceFields {
				newField := field
				newField.ID, err = s.ids.New()
				if err != nil {
					return err
				}
				newField.BoardID = dest.ID
				newField.CreatedAt = now
				newField.UpdatedAt = now
				if err := s.customFields.CreateCustomField(txCtx, newField); err != nil {
					return err
				}
				fieldMap[field.ID] = newField
			}
			sourceValues, err := s.customFields.CardCustomFieldValuesByBoard(txCtx, boardID)
			if err != nil {
				return err
			}
			for _, value := range sourceValues {
				field, ok := fieldMap[value.FieldID]
				if !ok || field.Type == domain.CustomFieldFormula {
					continue
				}
				newCardID, ok := cardMap[value.CardID]
				if !ok {
					continue
				}
				if err := s.customFields.SetCardCustomFieldValue(txCtx, domain.CardCustomFieldValue{
					CardID: newCardID, FieldID: field.ID, Value: value.Value, UpdatedAt: now,
				}); err != nil {
					return err
				}
			}
		}
		for cardID, blockerID := range blockers {
			card, err := s.cards.CardByID(txCtx, cardID)
			if err != nil {
				return err
			}
			mapped := blockerID
			card.BlockedByCardID = &mapped
			card.UpdatedAt = now
			if _, err := s.cards.UpdateCard(txCtx, card); err != nil {
				return err
			}
		}

		sourceChecklist, err := s.checklists.ChecklistByBoard(txCtx, boardID)
		if err != nil {
			return err
		}
		for _, item := range sourceChecklist {
			newCardID, ok := cardMap[item.CardID]
			if !ok {
				continue
			}
			newID, err := s.ids.New()
			if err != nil {
				return err
			}
			if err := s.checklists.CreateChecklistItem(txCtx, domain.ChecklistItem{
				ID:        newID,
				CardID:    newCardID,
				Text:      item.Text,
				Done:      item.Done,
				Position:  item.Position,
				CreatedAt: now,
				UpdatedAt: now,
			}); err != nil {
				return err
			}
		}

		sourceLinks, err := s.cardTags.CardTagsByBoard(txCtx, boardID)
		if err != nil {
			return err
		}
		linksByCard := make(map[uuid.UUID][]uuid.UUID)
		for _, link := range sourceLinks {
			newCardID, ok := cardMap[link.CardID]
			if !ok {
				continue
			}
			newTagID, ok := tagMap[link.TagID]
			if !ok {
				continue
			}
			linksByCard[newCardID] = append(linksByCard[newCardID], newTagID)
		}
		for newCardID, tagIDs := range linksByCard {
			if err := s.cardTags.ReplaceCardTags(txCtx, dest.ID, newCardID, tagIDs); err != nil {
				return err
			}
		}

		sourceTemplates, err := s.templates.ListCardTemplates(txCtx, boardID)
		if err != nil {
			return err
		}
		for _, template := range sourceTemplates {
			newID, err := s.ids.New()
			if err != nil {
				return err
			}
			if err := s.templates.CreateCardTemplate(txCtx, domain.CardTemplate{
				ID:        newID,
				BoardID:   dest.ID,
				Name:      template.Name,
				Payload:   template.Payload,
				CreatedBy: actor.UserID,
				CreatedAt: now,
				UpdatedAt: now,
			}); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return domain.Board{}, err
	}
	return dest, nil
}

func defaultCopyBoardName(source string) string {
	const suffix = " copy"
	runes := []rune(strings.TrimSpace(source))
	max := domain.MaxBoardNameLength - len([]rune(suffix))
	if len(runes) > max {
		runes = runes[:max]
	}
	return string(runes) + suffix
}
