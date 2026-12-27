package app

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

// ContentServiceConfig wires the board-content use cases.
type ContentServiceConfig struct {
	Boards     BoardRepository
	Columns    ColumnRepository
	Cards      CardRepository
	Checklists ChecklistRepository
	Comments   CommentRepository
	Tags       TagRepository
	CardTags   CardTagRepository
	Tx         TxManager
	IDs        IDGenerator
	Clock      Clock
	Publisher  Publisher
	// Mentions receives @mention events; nil uses a no-op notifier.
	Mentions MentionNotifier
	// Notifications receives assignment, comment, due, and blocking events.
	Notifications CardNotifications
	// Templates stores reusable card blueprints.
	Templates CardTemplateRepository
	// Spaces stores spaces; required for copying boards between spaces.
	Spaces SpaceRepository
	// PointsCaps stores owner-managed board/column point caps; nil disables caps.
	PointsCaps PointsCapRepository
	// CustomFields stores board-level custom fields and card values.
	CustomFields CustomFieldRepository
}

// ContentService implements columns, cards, checklists, tags, and snapshots.
type ContentService struct {
	boards        BoardRepository
	columns       ColumnRepository
	cards         CardRepository
	checklists    ChecklistRepository
	comments      CommentRepository
	tags          TagRepository
	cardTags      CardTagRepository
	tx            TxManager
	ids           IDGenerator
	clock         Clock
	access        Access
	publisher     Publisher
	mentions      MentionNotifier
	notifications CardNotifications
	templates     CardTemplateRepository
	spaces        SpaceRepository
	pointsCaps    PointsCapRepository
	customFields  CustomFieldRepository
}

// NewContentService validates dependencies.
func NewContentService(cfg ContentServiceConfig) (*ContentService, error) {
	if cfg.Boards == nil || cfg.Columns == nil || cfg.Cards == nil || cfg.Checklists == nil ||
		cfg.Comments == nil || cfg.Tags == nil || cfg.CardTags == nil || cfg.Templates == nil ||
		cfg.Tx == nil || cfg.IDs == nil || cfg.Clock == nil {
		return nil, fmt.Errorf("content service: all dependencies are required")
	}
	service := &ContentService{
		boards:        cfg.Boards,
		columns:       cfg.Columns,
		cards:         cfg.Cards,
		checklists:    cfg.Checklists,
		comments:      cfg.Comments,
		tags:          cfg.Tags,
		cardTags:      cfg.CardTags,
		tx:            cfg.Tx,
		ids:           cfg.IDs,
		clock:         cfg.Clock,
		access:        NewAccess(cfg.Boards),
		publisher:     cfg.Publisher,
		mentions:      cfg.Mentions,
		notifications: cfg.Notifications,
		templates:     cfg.Templates,
		spaces:        cfg.Spaces,
		pointsCaps:    cfg.PointsCaps,
		customFields:  cfg.CustomFields,
	}
	if service.mentions == nil {
		service.mentions = NoopMentionNotifier{}
	}
	return service, nil
}

// writer authorizes a board mutation.
func (s *ContentService) writer(ctx context.Context, actor Identity, boardID uuid.UUID) (domain.Role, error) {
	return s.access.Writer(ctx, actor, boardID)
}

func (s *ContentService) publishAfterCommit(ctx context.Context, actor Identity, boardID uuid.UUID, eventType string, data map[string]any) {
	if s.publisher == nil {
		return
	}
	board, err := s.boards.BoardByID(ctx, boardID)
	if err != nil {
		return
	}
	_ = s.publisher.PublishBoard(ctx, BoardEvent{
		V:            1,
		Type:         eventType,
		BoardID:      boardID,
		BoardVersion: board.Version,
		ActorID:      actor.UserID,
		At:           s.clock.Now(),
		Data:         data,
	})
}

// CreateCardCommand describes a new card or sub-card.
type CreateCardCommand struct {
	ColumnID        *uuid.UUID
	ParentID        *uuid.UUID
	Title           string
	Description     string
	StartAt         *time.Time
	DueAt           *time.Time
	Estimate        *float64
	BlockedByCardID *uuid.UUID
	AssigneeID      *uuid.UUID
	TagIDs          []uuid.UUID
}

// UpdateCardCommand applies partial updates. Clear flags distinguish "leave
// unchanged" from "set to null".
type UpdateCardCommand struct {
	Title           *string
	Description     *string
	StartAt         *time.Time
	ClearStartAt    bool
	DueAt           *time.Time
	ClearDueAt      bool
	Estimate        *float64
	ClearEstimate   bool
	BlockedByCardID *uuid.UUID
	ClearBlockedBy  bool
	AssigneeID      *uuid.UUID
	ClearAssignee   bool
	Done            *bool
}

// MoveCardCommand reorders a card and can change its column or parent.
type MoveCardCommand struct {
	ColumnID *uuid.UUID
	ParentID *uuid.UUID
	BeforeID *uuid.UUID
	AfterID  *uuid.UUID
}

// CardView is a card with its tags, checklist, comments, and nested children.
type CardView struct {
	Card      domain.Card
	Tags      []domain.Tag
	Checklist []domain.ChecklistItem
	Comments  []domain.Comment
	Children  []*CardView
	// FieldValues maps custom field IDs to this card's stored values.
	FieldValues map[uuid.UUID]string
	AssigneeIDs []uuid.UUID

	// Derived subtree summaries used by the UI and API consumers.
	CommentCount       int
	DescendantEstimate float64
	DescendantCount    int
}

// ColumnView is a column with its top-level cards.
type ColumnView struct {
	Column      domain.Column
	Cards       []*CardView
	PointsCap   *float64
	PointsUsage float64
}

// BoardSnapshot is the complete board payload used by the UI, CLI, and MCP.
type BoardSnapshot struct {
	Board          domain.Board
	Role           domain.Role
	Members        []domain.Member
	Columns        []ColumnView
	Tags           []domain.Tag
	CardCount      int
	Truncated      bool
	PointsSettings domain.BoardPointsSettings
	PointsUsage    float64
	CustomFields   []domain.BoardCustomField
	ArchivedCards  []*CardView
}

func (s *ContentService) notifyDue(ctx context.Context, actor Identity, card domain.Card, now time.Time) {
	if s.notifications == nil || card.DueAt == nil || card.Done || card.AssigneeID == nil {
		return
	}
	due := card.DueAt.UTC()
	day := now.UTC()
	overdue := due.Before(day)
	sameDay := due.Year() == day.Year() && due.YearDay() == day.YearDay()
	if overdue || sameDay {
		s.notifications.NotifyDue(ctx, actor, card.BoardID, card.ID, *card.AssigneeID, card.Title, overdue)
	}
}

func (s *ContentService) validateMentions(ctx context.Context, boardID uuid.UUID, text string) error {
	for _, userID := range domain.ExtractMentions(text) {
		if _, err := s.boards.Role(ctx, boardID, userID); err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return domain.Invalid("mentions", "must reference board members")
			}
			return err
		}
	}
	return nil
}

func (s *ContentService) notifyMentions(ctx context.Context, actor Identity, boardID, cardID uuid.UUID, source, text string, userIDs []uuid.UUID) {
	if len(userIDs) == 0 {
		return
	}
	_ = s.mentions.NotifyMentions(ctx, actor, boardID, cardID, source, userIDs)
}

// CreateColumn appends a column to a board.
func (s *ContentService) CreateColumn(ctx context.Context, actor Identity, boardID uuid.UUID, title string) (domain.Column, error) {
	if _, err := s.writer(ctx, actor, boardID); err != nil {
		return domain.Column{}, err
	}

	title = domain.NormalizeColumnTitle(title)
	if err := domain.ValidateColumnTitle(title); err != nil {
		return domain.Column{}, err
	}

	id, err := s.ids.New()
	if err != nil {
		return domain.Column{}, fmt.Errorf("generate column id: %w", err)
	}

	now := s.clock.Now()
	column := domain.Column{ID: id, BoardID: boardID, Title: title, CreatedAt: now, UpdatedAt: now}

	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if _, err := s.boards.LockBoard(txCtx, boardID); err != nil {
			return err
		}
		max, err := s.columns.MaxColumnPosition(txCtx, boardID)
		if err != nil {
			return err
		}
		position, ok := domain.AppendPosition(max)
		if !ok {
			return fmt.Errorf("column position overflow")
		}
		column.Position = position
		if err := s.columns.CreateColumn(txCtx, column); err != nil {
			return err
		}
		return s.boards.BumpVersion(txCtx, boardID, now)
	})
	if err != nil {
		return domain.Column{}, err
	}
	s.publishAfterCommit(ctx, actor, boardID, EventColumnCreated, map[string]any{
		"column_id": column.ID.String(),
	})
	return column, nil
}

// ListColumns returns a board's columns.
func (s *ContentService) ListColumns(ctx context.Context, actor Identity, boardID uuid.UUID) ([]domain.Column, error) {
	if _, err := s.access.Reader(ctx, actor, boardID); err != nil {
		return nil, err
	}
	return s.columns.ListColumns(ctx, boardID)
}

// RenameColumn changes a column title.
func (s *ContentService) RenameColumn(ctx context.Context, actor Identity, columnID uuid.UUID, title string) (domain.Column, error) {
	column, err := s.columns.ColumnByID(ctx, columnID)
	if err != nil {
		return domain.Column{}, err
	}
	if _, err := s.writer(ctx, actor, column.BoardID); err != nil {
		return domain.Column{}, err
	}

	title = domain.NormalizeColumnTitle(title)
	if err := domain.ValidateColumnTitle(title); err != nil {
		return domain.Column{}, err
	}

	now := s.clock.Now()
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		updated, err := s.columns.UpdateColumn(txCtx, columnID, title, now)
		if err != nil {
			return err
		}
		column = updated
		return s.boards.BumpVersion(txCtx, column.BoardID, now)
	})
	if err != nil {
		return domain.Column{}, err
	}
	s.publishAfterCommit(ctx, actor, column.BoardID, EventColumnUpdated, map[string]any{
		"column_id": column.ID.String(),
	})
	return column, nil
}

// MoveColumn reorders a column within its board.
func (s *ContentService) MoveColumn(ctx context.Context, actor Identity, columnID uuid.UUID, beforeID, afterID *uuid.UUID) (domain.Column, error) {
	column, err := s.columns.ColumnByID(ctx, columnID)
	if err != nil {
		return domain.Column{}, err
	}
	if _, err := s.writer(ctx, actor, column.BoardID); err != nil {
		return domain.Column{}, err
	}

	now := s.clock.Now()
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if _, err := s.boards.LockBoard(txCtx, column.BoardID); err != nil {
			return err
		}
		siblings, err := s.columns.ColumnPositions(txCtx, column.BoardID, column.ID)
		if err != nil {
			return err
		}
		index, err := insertionIndex(siblings, beforeID, afterID)
		if err != nil {
			return err
		}

		if position, ok := targetPosition(siblings, index); ok {
			if err := s.columns.MoveColumn(txCtx, column.ID, position, now); err != nil {
				return err
			}
		} else {
			updates := rebalancedOrder(siblings, column.ID, index)
			if err := s.columns.UpdateColumnPositions(txCtx, updates, now); err != nil {
				return err
			}
		}

		if err := s.boards.BumpVersion(txCtx, column.BoardID, now); err != nil {
			return err
		}
		column, err = s.columns.ColumnByID(txCtx, column.ID)
		return err
	})
	if err != nil {
		return domain.Column{}, err
	}
	s.publishAfterCommit(ctx, actor, column.BoardID, EventColumnMoved, map[string]any{
		"column_id": column.ID.String(),
	})
	return column, nil
}

// DeleteColumn removes an empty column.
func (s *ContentService) DeleteColumn(ctx context.Context, actor Identity, columnID uuid.UUID) error {
	column, err := s.columns.ColumnByID(ctx, columnID)
	if err != nil {
		return err
	}
	if _, err := s.writer(ctx, actor, column.BoardID); err != nil {
		return err
	}

	now := s.clock.Now()
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if _, err := s.columns.LockColumn(txCtx, column.ID); err != nil {
			return err
		}
		count, err := s.columns.CountColumnCards(txCtx, column.ID)
		if err != nil {
			return err
		}
		if count > 0 {
			return fmt.Errorf("%w: column is not empty", domain.ErrConflict)
		}
		if err := s.columns.DeleteColumn(txCtx, column.ID); err != nil {
			return err
		}
		return s.boards.BumpVersion(txCtx, column.BoardID, now)
	})
	if err != nil {
		return err
	}
	s.publishAfterCommit(ctx, actor, column.BoardID, EventColumnDeleted, map[string]any{
		"column_id": column.ID.String(),
	})
	return nil
}

// CreateCard creates a top-level card or a sub-card.
func (s *ContentService) CreateCard(ctx context.Context, actor Identity, boardID uuid.UUID, cmd CreateCardCommand) (CardView, error) {
	if _, err := s.writer(ctx, actor, boardID); err != nil {
		return CardView{}, err
	}

	title := domain.NormalizeCardTitle(cmd.Title)
	if err := domain.ValidateCardTitle(title); err != nil {
		return CardView{}, err
	}
	if err := domain.ValidateCardDescription(cmd.Description); err != nil {
		return CardView{}, err
	}
	if err := s.validateMentions(ctx, boardID, cmd.Description); err != nil {
		return CardView{}, err
	}
	if err := domain.ValidateCardSchedule(cmd.StartAt, cmd.DueAt); err != nil {
		return CardView{}, err
	}
	if err := domain.ValidateCardEstimate(cmd.Estimate); err != nil {
		return CardView{}, err
	}
	if (cmd.ColumnID == nil) == (cmd.ParentID == nil) {
		return CardView{}, domain.Invalid("column_id", "provide exactly one of column_id or parent_id")
	}

	var (
		column  *domain.Column
		parent  *domain.Card
		blocker *domain.Card
	)
	if cmd.ColumnID != nil {
		col, err := s.columns.ColumnByID(ctx, *cmd.ColumnID)
		if err != nil {
			return CardView{}, err
		}
		if col.BoardID != boardID {
			return CardView{}, domain.Invalid("column_id", "column does not belong to this board")
		}
		column = &col
	} else {
		card, err := s.cards.CardByID(ctx, *cmd.ParentID)
		if err != nil {
			return CardView{}, err
		}
		if card.BoardID != boardID {
			return CardView{}, domain.Invalid("parent_id", "parent does not belong to this board")
		}
		depth, err := s.cards.CardDepth(ctx, card.ID)
		if err != nil {
			return CardView{}, err
		}
		if depth+1 > domain.MaxCardDepth {
			return CardView{}, domain.Invalid("parent_id", fmt.Sprintf("sub-cards can be nested at most %d levels", domain.MaxCardDepth))
		}
		parent = &card
	}

	if cmd.BlockedByCardID != nil {
		card, err := s.cards.CardByID(ctx, *cmd.BlockedByCardID)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return CardView{}, domain.Invalid("blocked_by_card_id", "blocker not found")
			}
			return CardView{}, err
		}
		if card.BoardID != boardID {
			return CardView{}, domain.Invalid("blocked_by_card_id", "blocker does not belong to this board")
		}
		blocker = &card
	}

	if cmd.AssigneeID != nil {
		if err := s.validateAssignee(ctx, boardID, *cmd.AssigneeID); err != nil {
			return CardView{}, err
		}
	}

	selectedTags, tagIDs, err := s.selectTags(ctx, boardID, cmd.TagIDs)
	if err != nil {
		return CardView{}, err
	}

	id, err := s.ids.New()
	if err != nil {
		return CardView{}, fmt.Errorf("generate card id: %w", err)
	}

	now := s.clock.Now()
	card := domain.Card{
		ID:              id,
		BoardID:         boardID,
		ColumnID:        cmd.ColumnID,
		ParentID:        cmd.ParentID,
		Title:           title,
		Description:     cmd.Description,
		StartAt:         utcPtr(cmd.StartAt),
		DueAt:           utcPtr(cmd.DueAt),
		Estimate:        cmd.Estimate,
		BlockedByCardID: cmd.BlockedByCardID,
		Done:            false,
		AssigneeID:      cmd.AssigneeID,
		CreatedBy:       actor.UserID,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if blocker != nil {
		card.Blocked = !blocker.Done
	}

	if err := s.enforcePointsMutation(ctx, boardID, func(cards []domain.Card) []domain.Card {
		next := append([]domain.Card(nil), cards...)
		return append(next, card)
	}); err != nil {
		return CardView{}, err
	}

	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if parent != nil {
			if _, err := s.cards.LockCard(txCtx, parent.ID); err != nil {
				return err
			}
		} else {
			if _, err := s.columns.LockColumn(txCtx, column.ID); err != nil {
				return err
			}
		}

		max, err := s.cards.MaxCardPosition(txCtx, cmd.ColumnID, cmd.ParentID)
		if err != nil {
			return err
		}
		position, ok := domain.AppendPosition(max)
		if !ok {
			return fmt.Errorf("card position overflow")
		}
		card.Position = position

		if err := s.cards.CreateCard(txCtx, card); err != nil {
			return err
		}
		if len(tagIDs) > 0 {
			if err := s.cardTags.ReplaceCardTags(txCtx, boardID, card.ID, tagIDs); err != nil {
				return err
			}
		}
		if cmd.AssigneeID != nil {
			if err := s.cards.ReplaceCardAssignees(txCtx, card.ID, []uuid.UUID{*cmd.AssigneeID}, now); err != nil {
				return err
			}
		}
		return s.boards.BumpVersion(txCtx, boardID, now)
	})
	if err != nil {
		return CardView{}, err
	}

	data := map[string]any{"card_id": card.ID.String()}
	if cmd.ColumnID != nil {
		data["column_id"] = cmd.ColumnID.String()
	}
	if cmd.ParentID != nil {
		data["parent_id"] = cmd.ParentID.String()
	}
	s.publishAfterCommit(ctx, actor, boardID, EventCardCreated, data)
	s.notifyMentions(ctx, actor, boardID, card.ID, "card_description", cmd.Description, domain.ExtractMentions(cmd.Description))
	s.notifyDue(ctx, actor, card, s.clock.Now())

	view := CardView{Card: card, Tags: selectedTags}
	if cmd.AssigneeID != nil {
		view.AssigneeIDs = []uuid.UUID{*cmd.AssigneeID}
	}
	return view, nil
}

// UpdateCard applies partial edits.
func (s *ContentService) UpdateCard(ctx context.Context, actor Identity, cardID uuid.UUID, cmd UpdateCardCommand) (domain.Card, error) {
	card, err := s.cards.CardByID(ctx, cardID)
	if err != nil {
		return domain.Card{}, err
	}
	if _, err := s.writer(ctx, actor, card.BoardID); err != nil {
		return domain.Card{}, err
	}
	original := card
	previousAssignee := card.AssigneeID
	previousDue := card.DueAt
	wasDone := card.Done

	if cmd.Title != nil {
		title := domain.NormalizeCardTitle(*cmd.Title)
		if err := domain.ValidateCardTitle(title); err != nil {
			return domain.Card{}, err
		}
		card.Title = title
	}
	if cmd.Description != nil {
		if err := domain.ValidateCardDescription(*cmd.Description); err != nil {
			return domain.Card{}, err
		}
		if err := s.validateMentions(ctx, card.BoardID, *cmd.Description); err != nil {
			return domain.Card{}, err
		}
		card.Description = *cmd.Description
	}

	if cmd.ClearStartAt && cmd.StartAt != nil {
		return domain.Card{}, domain.Invalid("start_at", "use start_at or clear_start_at, not both")
	}
	if cmd.ClearStartAt {
		card.StartAt = nil
	} else if cmd.StartAt != nil {
		card.StartAt = utcPtr(cmd.StartAt)
	}

	if cmd.ClearDueAt && cmd.DueAt != nil {
		return domain.Card{}, domain.Invalid("due_at", "use due_at or clear_due_at, not both")
	}
	if cmd.ClearDueAt {
		card.DueAt = nil
	} else if cmd.DueAt != nil {
		card.DueAt = utcPtr(cmd.DueAt)
	}

	if cmd.ClearEstimate && cmd.Estimate != nil {
		return domain.Card{}, domain.Invalid("estimate", "use estimate or clear_estimate, not both")
	}
	if cmd.ClearEstimate {
		card.Estimate = nil
	} else if cmd.Estimate != nil {
		card.Estimate = cmd.Estimate
	}

	if cmd.ClearBlockedBy && cmd.BlockedByCardID != nil {
		return domain.Card{}, domain.Invalid("blocked_by_card_id", "use blocked_by_card_id or clear_blocked_by, not both")
	}
	if cmd.ClearBlockedBy {
		card.BlockedByCardID = nil
	} else if cmd.BlockedByCardID != nil {
		if *cmd.BlockedByCardID == cardID {
			return domain.Card{}, domain.Invalid("blocked_by_card_id", "a card cannot block itself")
		}
		blocker, err := s.cards.CardByID(ctx, *cmd.BlockedByCardID)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return domain.Card{}, domain.Invalid("blocked_by_card_id", "blocker not found")
			}
			return domain.Card{}, err
		}
		if blocker.BoardID != card.BoardID {
			return domain.Card{}, domain.Invalid("blocked_by_card_id", "blocker does not belong to this board")
		}
		cycle, err := s.cards.BlockingChainContains(ctx, *cmd.BlockedByCardID, cardID)
		if err != nil {
			return domain.Card{}, err
		}
		if cycle {
			return domain.Card{}, domain.Invalid("blocked_by_card_id", "would create a blocking cycle")
		}
		card.BlockedByCardID = cmd.BlockedByCardID
	}

	if err := domain.ValidateCardSchedule(card.StartAt, card.DueAt); err != nil {
		return domain.Card{}, err
	}
	if err := domain.ValidateCardEstimate(card.Estimate); err != nil {
		return domain.Card{}, err
	}

	if cmd.ClearAssignee && cmd.AssigneeID != nil {
		return domain.Card{}, domain.Invalid("assignee_id", "use assignee_id or clear_assignee, not both")
	}
	if cmd.ClearAssignee {
		card.AssigneeID = nil
	} else if cmd.AssigneeID != nil {
		if err := s.validateAssignee(ctx, card.BoardID, *cmd.AssigneeID); err != nil {
			return domain.Card{}, err
		}
		card.AssigneeID = cmd.AssigneeID
	}

	if cmd.Done != nil {
		card.Done = *cmd.Done
	}
	card.UpdatedAt = s.clock.Now()

	if err := s.enforcePointsMutation(ctx, card.BoardID, func(cards []domain.Card) []domain.Card {
		next := append([]domain.Card(nil), cards...)
		for i := range next {
			if next[i].ID == original.ID {
				next[i] = card
			}
		}
		return next
	}); err != nil {
		return domain.Card{}, err
	}

	var updated domain.Card
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		var err error
		updated, err = s.cards.UpdateCard(txCtx, card)
		if err != nil {
			return err
		}
		if cmd.AssigneeID != nil || cmd.ClearAssignee {
			var assignees []uuid.UUID
			if updated.AssigneeID != nil {
				assignees = []uuid.UUID{*updated.AssigneeID}
			}
			if err := s.cards.ReplaceCardAssignees(txCtx, card.ID, assignees, card.UpdatedAt); err != nil {
				return err
			}
		}
		return s.boards.BumpVersion(txCtx, card.BoardID, card.UpdatedAt)
	})
	if err != nil {
		return domain.Card{}, err
	}
	s.publishAfterCommit(ctx, actor, card.BoardID, EventCardUpdated, map[string]any{
		"card_id": card.ID.String(),
	})
	if cmd.Description != nil {
		s.notifyMentions(ctx, actor, card.BoardID, card.ID, "card_description", *cmd.Description, domain.ExtractMentions(*cmd.Description))
	}
	if s.notifications != nil {
		if updated.AssigneeID != nil && (previousAssignee == nil || *previousAssignee != *updated.AssigneeID) {
			s.notifications.NotifyAssigned(ctx, actor, card.BoardID, card.ID, *updated.AssigneeID, updated.Title)
		}
		if cmd.DueAt != nil && updated.DueAt != nil && !updated.Done && (previousDue == nil || !previousDue.Equal(*updated.DueAt)) {
			s.notifyDue(ctx, actor, updated, s.clock.Now())
		}
		if updated.Done && !wasDone {
			blocked, err := s.cards.CardsBlockedBy(ctx, card.ID)
			if err == nil {
				recipients := make([]uuid.UUID, 0, len(blocked)*2)
				for _, blockedCard := range blocked {
					if blockedCard.AssigneeID != nil {
						recipients = append(recipients, *blockedCard.AssigneeID)
					}
					recipients = append(recipients, blockedCard.CreatedBy)
				}
				s.notifications.NotifyBlockingCompleted(ctx, actor, card.BoardID, card.ID, recipients, updated.Title)
			}
		}
	}
	return updated, nil
}

// MoveCard reorders a card, optionally moving a top-level card to another column.
func (s *ContentService) MoveCard(ctx context.Context, actor Identity, cardID uuid.UUID, cmd MoveCardCommand) (domain.Card, error) {
	card, err := s.cards.CardByID(ctx, cardID)
	if err != nil {
		return domain.Card{}, err
	}
	if _, err := s.writer(ctx, actor, card.BoardID); err != nil {
		return domain.Card{}, err
	}
	if cmd.ColumnID != nil && cmd.ParentID != nil {
		return domain.Card{}, domain.Invalid("parent_id", "use column_id or parent_id, not both")
	}

	now := s.clock.Now()
	projected := card
	switch {
	case cmd.ParentID != nil:
		if *cmd.ParentID == card.ID {
			return domain.Card{}, domain.Invalid("parent_id", "a card cannot be its own parent")
		}
		target, err := s.cards.CardByID(ctx, *cmd.ParentID)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return domain.Card{}, domain.Invalid("parent_id", "destination card not found")
			}
			return domain.Card{}, err
		}
		if target.BoardID != card.BoardID {
			return domain.Card{}, domain.Invalid("parent_id", "destination card does not belong to this board")
		}
		boardCards, err := s.cards.CardsByBoard(ctx, card.BoardID, 0)
		if err != nil {
			return domain.Card{}, err
		}
		if err := validateCardReparent(boardCards, card.ID, target.ID); err != nil {
			return domain.Card{}, err
		}
		projected.ParentID = &target.ID
		projected.ColumnID = nil
	case cmd.ColumnID != nil:
		column, err := s.columns.ColumnByID(ctx, *cmd.ColumnID)
		if err != nil {
			return domain.Card{}, err
		}
		if column.BoardID != card.BoardID {
			return domain.Card{}, domain.Invalid("column_id", "column does not belong to this board")
		}
		projected.ParentID = nil
		projected.ColumnID = &column.ID
	}
	if err := s.enforcePointsMutation(ctx, card.BoardID, func(cards []domain.Card) []domain.Card {
		next := append([]domain.Card(nil), cards...)
		for i := range next {
			if next[i].ID == card.ID {
				next[i] = projected
			}
		}
		return next
	}); err != nil {
		return domain.Card{}, err
	}
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		destinationColumn := projected.ColumnID
		destinationParent := projected.ParentID
		if destinationParent != nil {
			if _, err := s.cards.LockCard(txCtx, *destinationParent); err != nil {
				return err
			}
		} else if destinationColumn != nil {
			if _, err := s.columns.LockColumn(txCtx, *destinationColumn); err != nil {
				return err
			}
		} else {
			return fmt.Errorf("card has no destination container")
		}

		siblings, err := s.cards.CardPositions(txCtx, destinationColumn, destinationParent, card.ID)
		if err != nil {
			return err
		}
		index, err := insertionIndex(siblings, cmd.BeforeID, cmd.AfterID)
		if err != nil {
			return err
		}
		if position, ok := targetPosition(siblings, index); ok {
			if err := s.cards.MoveCard(txCtx, card.ID, destinationColumn, destinationParent, position, now); err != nil {
				return err
			}
		} else {
			updates := rebalancedOrder(siblings, card.ID, index)
			movingPosition, rest := splitMoving(updates, card.ID)
			if err := s.cards.UpdateCardPositions(txCtx, rest, now); err != nil {
				return err
			}
			if err := s.cards.MoveCard(txCtx, card.ID, destinationColumn, destinationParent, movingPosition, now); err != nil {
				return err
			}
		}

		if err := s.boards.BumpVersion(txCtx, card.BoardID, now); err != nil {
			return err
		}
		card, err = s.cards.CardByID(txCtx, card.ID)
		return err
	})
	if err != nil {
		return domain.Card{}, err
	}
	s.publishAfterCommit(ctx, actor, card.BoardID, EventCardMoved, map[string]any{
		"card_id": card.ID.String(),
	})
	return card, nil
}

// validateCardReparent rejects cycles and subtrees that would exceed the
// maximum nesting depth when moving movingID below targetParentID.
func validateCardReparent(cards []domain.Card, movingID, targetParentID uuid.UUID) error {
	parentByID := make(map[uuid.UUID]*uuid.UUID, len(cards))
	childrenByID := make(map[uuid.UUID][]uuid.UUID, len(cards))
	for _, card := range cards {
		parentByID[card.ID] = card.ParentID
		if card.ParentID != nil {
			childrenByID[*card.ParentID] = append(childrenByID[*card.ParentID], card.ID)
		}
	}
	depth := 0
	current := &targetParentID
	seen := map[uuid.UUID]bool{}
	for current != nil {
		if *current == movingID {
			return domain.Invalid("parent_id", "a card cannot be moved under one of its sub-cards")
		}
		if seen[*current] {
			break
		}
		seen[*current] = true
		depth++
		parent, ok := parentByID[*current]
		if !ok {
			break
		}
		current = parent
	}
	height := 0
	var walk func(id uuid.UUID, level int)
	walk = func(id uuid.UUID, level int) {
		if level > height {
			height = level
		}
		for _, child := range childrenByID[id] {
			walk(child, level+1)
		}
	}
	walk(movingID, 0)
	if depth+1+height > domain.MaxCardDepth {
		return domain.Invalid("parent_id", fmt.Sprintf("sub-cards can be nested at most %d levels", domain.MaxCardDepth))
	}
	return nil
}

// DeleteCard removes a card and its subtree.
func (s *ContentService) DeleteCard(ctx context.Context, actor Identity, cardID uuid.UUID) error {
	card, err := s.cards.CardByID(ctx, cardID)
	if err != nil {
		return err
	}
	if _, err := s.writer(ctx, actor, card.BoardID); err != nil {
		return err
	}

	now := s.clock.Now()
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if err := s.cards.DeleteCard(txCtx, card.ID); err != nil {
			return err
		}
		return s.boards.BumpVersion(txCtx, card.BoardID, now)
	})
	if err != nil {
		return err
	}
	s.publishAfterCommit(ctx, actor, card.BoardID, EventCardDeleted, map[string]any{
		"card_id": card.ID.String(),
	})
	return nil
}

// GetCard returns a card with direct children, checklist, and tags.
func (s *ContentService) GetCard(ctx context.Context, actor Identity, cardID uuid.UUID) (CardView, error) {
	card, err := s.cards.CardByID(ctx, cardID)
	if err != nil {
		return CardView{}, err
	}
	if _, err := s.access.Reader(ctx, actor, card.BoardID); err != nil {
		return CardView{}, err
	}

	children, err := s.cards.ChildCards(ctx, card.ID)
	if err != nil {
		return CardView{}, err
	}
	checklist, err := s.checklists.ChecklistByCard(ctx, card.ID)
	if err != nil {
		return CardView{}, err
	}
	comments, err := s.comments.CommentsByCard(ctx, card.ID)
	if err != nil {
		return CardView{}, err
	}
	descendantEstimate, descendantCount, err := s.cards.CardDescendantSummary(ctx, card.ID)
	if err != nil {
		return CardView{}, err
	}
	tagIDs, err := s.cardTags.CardTagIDs(ctx, card.ID)
	if err != nil {
		return CardView{}, err
	}
	boardTags, err := s.tags.TagsByBoard(ctx, card.BoardID)
	if err != nil {
		return CardView{}, err
	}
	assigneeIDs, err := s.cards.CardAssigneeIDs(ctx, card.ID)
	if err != nil {
		return CardView{}, err
	}
	var fieldValues []domain.CardCustomFieldValue
	var customFields []domain.BoardCustomField
	if s.customFields != nil {
		fieldValues, err = s.customFields.CardCustomFieldValuesByCard(ctx, card.ID)
		if err != nil {
			return CardView{}, err
		}
		customFields, err = s.customFields.CustomFieldsByBoard(ctx, card.BoardID)
		if err != nil {
			return CardView{}, err
		}
	}

	view := CardView{
		Card:               card,
		Checklist:          checklist,
		Comments:           comments,
		CommentCount:       len(comments),
		DescendantEstimate: descendantEstimate,
		DescendantCount:    descendantCount,
		FieldValues:        make(map[uuid.UUID]string, len(fieldValues)),
		AssigneeIDs:        assigneeIDs,
	}
	for _, value := range fieldValues {
		view.FieldValues[value.FieldID] = value.Value
	}
	if len(customFields) > 0 {
		valuesByCard := map[uuid.UUID]map[uuid.UUID]string{card.ID: view.FieldValues}
		applyFormulaValues(customFields, valuesByCard, []uuid.UUID{card.ID})
		view.FieldValues = valuesByCard[card.ID]
	}
	tagSet := make(map[uuid.UUID]bool, len(tagIDs))
	for _, id := range tagIDs {
		tagSet[id] = true
	}
	for _, tag := range boardTags {
		if tagSet[tag.ID] {
			view.Tags = append(view.Tags, tag)
		}
	}
	for _, child := range children {
		view.Children = append(view.Children, &CardView{Card: child})
	}
	return view, nil
}

// SearchCards returns cards visible to the caller.
func (s *ContentService) SearchCards(ctx context.Context, actor Identity, filter CardFilter) ([]domain.Card, error) {
	if !actor.CanRead() {
		return nil, domain.ErrForbidden
	}
	if filter.BoardID != nil {
		if _, err := s.access.Reader(ctx, actor, *filter.BoardID); err != nil {
			return nil, err
		}
	}

	if filter.Limit <= 0 {
		filter.Limit = 100
	}
	if filter.Limit > 500 {
		filter.Limit = 500
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}

	now := s.clock.Now()
	overdue, noDue, from, to, err := dueBounds(filter.Due, filter.TZ, now)
	if err != nil {
		return nil, err
	}
	filter.Overdue = overdue
	filter.OverdueAt = now
	filter.NoDue = noDue
	filter.DueFrom = from
	filter.DueTo = to
	if filter.Due == "overdue" || filter.Due == "today" || filter.Due == "week" {
		if filter.Done == nil {
			done := false
			filter.Done = &done
		}
	}

	return s.cards.SearchCards(ctx, actor.UserID, filter)
}

// Snapshot returns the full board tree.
func (s *ContentService) Snapshot(ctx context.Context, actor Identity, boardID uuid.UUID, maxCards int) (BoardSnapshot, error) {
	role, err := s.access.Reader(ctx, actor, boardID)
	if err != nil {
		return BoardSnapshot{}, err
	}
	if maxCards <= 0 {
		maxCards = 1000
	}
	if maxCards > 5000 {
		maxCards = 5000
	}

	board, err := s.boards.BoardByID(ctx, boardID)
	if err != nil {
		return BoardSnapshot{}, err
	}
	members, err := s.boards.Members(ctx, boardID)
	if err != nil {
		return BoardSnapshot{}, err
	}
	columns, err := s.columns.ListColumns(ctx, boardID)
	if err != nil {
		return BoardSnapshot{}, err
	}
	cards, err := s.cards.CardsByBoard(ctx, boardID, maxCards)
	if err != nil {
		return BoardSnapshot{}, err
	}
	archivedCards, err := s.cards.ArchivedCardsByBoard(ctx, boardID)
	if err != nil {
		return BoardSnapshot{}, err
	}
	count, err := s.cards.CountCards(ctx, boardID)
	if err != nil {
		return BoardSnapshot{}, err
	}
	assigneeIDs, err := s.cards.CardAssigneeIDsByBoard(ctx, boardID)
	if err != nil {
		return BoardSnapshot{}, err
	}
	checklist, err := s.checklists.ChecklistByBoard(ctx, boardID)
	if err != nil {
		return BoardSnapshot{}, err
	}
	commentCounts, err := s.comments.CommentCountsByBoard(ctx, boardID)
	if err != nil {
		return BoardSnapshot{}, err
	}
	tags, err := s.tags.TagsByBoard(ctx, boardID)
	if err != nil {
		return BoardSnapshot{}, err
	}
	links, err := s.cardTags.CardTagsByBoard(ctx, boardID)
	if err != nil {
		return BoardSnapshot{}, err
	}
	var customFields []domain.BoardCustomField
	var fieldValues []domain.CardCustomFieldValue
	if s.customFields != nil {
		customFields, err = s.customFields.CustomFieldsByBoard(ctx, boardID)
		if err != nil {
			return BoardSnapshot{}, err
		}
		fieldValues, err = s.customFields.CardCustomFieldValuesByBoard(ctx, boardID)
		if err != nil {
			return BoardSnapshot{}, err
		}
		if len(customFields) > 0 {
			valuesByCard := make(map[uuid.UUID]map[uuid.UUID]string)
			for _, value := range fieldValues {
				if valuesByCard[value.CardID] == nil {
					valuesByCard[value.CardID] = make(map[uuid.UUID]string)
				}
				valuesByCard[value.CardID][value.FieldID] = value.Value
			}
			cardIDs := make([]uuid.UUID, 0, len(cards)+len(archivedCards))
			for _, card := range cards {
				cardIDs = append(cardIDs, card.ID)
			}
			for _, card := range archivedCards {
				cardIDs = append(cardIDs, card.ID)
			}
			applyFormulaValues(customFields, valuesByCard, cardIDs)
			fieldValues = fieldValues[:0]
			now := s.clock.Now()
			for cardID, values := range valuesByCard {
				for fieldID, value := range values {
					fieldValues = append(fieldValues, domain.CardCustomFieldValue{
						CardID: cardID, FieldID: fieldID, Value: value, UpdatedAt: now,
					})
				}
			}
		}
	}
	snapshot := assembleSnapshot(board, role, members, columns, cards, archivedCards, checklist, commentCounts, tags, links, fieldValues, assigneeIDs, count, maxCards)
	snapshot.CustomFields = customFields
	if s.pointsCaps != nil {
		now := s.clock.Now()
		settings, err := s.pointsSettings(ctx, boardID, now)
		if err != nil {
			return BoardSnapshot{}, err
		}
		caps, err := s.pointsCaps.ColumnPointsCaps(ctx, boardID)
		if err != nil {
			return BoardSnapshot{}, err
		}
		usage := computeCapUsage(columns, cards, settings)
		snapshot.PointsSettings = settings
		snapshot.PointsUsage = usage.Board
		for i := range snapshot.Columns {
			columnID := snapshot.Columns[i].Column.ID
			if cap, ok := caps[columnID]; ok {
				value := cap
				snapshot.Columns[i].PointsCap = &value
			}
			snapshot.Columns[i].PointsUsage = usage.Columns[columnID]
		}
	} else {
		snapshot.PointsSettings = domain.BoardPointsSettings{BoardID: boardID, PointsCapMode: domain.PointsCapModeWarn}
	}
	return snapshot, nil
}

// ListChecklist returns a card's checklist.
func (s *ContentService) ListChecklist(ctx context.Context, actor Identity, cardID uuid.UUID) ([]domain.ChecklistItem, error) {
	card, err := s.cards.CardByID(ctx, cardID)
	if err != nil {
		return nil, err
	}
	if _, err := s.access.Reader(ctx, actor, card.BoardID); err != nil {
		return nil, err
	}
	return s.checklists.ChecklistByCard(ctx, cardID)
}

// AddChecklistItem appends an item to a card.
func (s *ContentService) AddChecklistItem(ctx context.Context, actor Identity, cardID uuid.UUID, text string) (domain.ChecklistItem, error) {
	card, err := s.cards.CardByID(ctx, cardID)
	if err != nil {
		return domain.ChecklistItem{}, err
	}
	if _, err := s.writer(ctx, actor, card.BoardID); err != nil {
		return domain.ChecklistItem{}, err
	}

	text = domain.NormalizeChecklistText(text)
	if err := domain.ValidateChecklistText(text); err != nil {
		return domain.ChecklistItem{}, err
	}

	id, err := s.ids.New()
	if err != nil {
		return domain.ChecklistItem{}, fmt.Errorf("generate checklist id: %w", err)
	}
	now := s.clock.Now()
	item := domain.ChecklistItem{ID: id, CardID: cardID, Text: text, CreatedAt: now, UpdatedAt: now}

	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if _, err := s.cards.LockCard(txCtx, cardID); err != nil {
			return err
		}
		max, err := s.checklists.MaxChecklistPosition(txCtx, cardID)
		if err != nil {
			return err
		}
		position, ok := domain.AppendPosition(max)
		if !ok {
			return fmt.Errorf("checklist position overflow")
		}
		item.Position = position
		if err := s.checklists.CreateChecklistItem(txCtx, item); err != nil {
			return err
		}
		return s.boards.BumpVersion(txCtx, card.BoardID, now)
	})
	if err != nil {
		return domain.ChecklistItem{}, err
	}
	s.publishAfterCommit(ctx, actor, card.BoardID, EventChecklistCreated, map[string]any{
		"card_id": card.ID.String(),
		"item_id": item.ID.String(),
	})
	return item, nil
}

// UpdateChecklistItem changes text and/or done state.
func (s *ContentService) UpdateChecklistItem(ctx context.Context, actor Identity, itemID uuid.UUID, text *string, done *bool) (domain.ChecklistItem, error) {
	item, err := s.checklists.ChecklistItemByID(ctx, itemID)
	if err != nil {
		return domain.ChecklistItem{}, err
	}
	card, err := s.cards.CardByID(ctx, item.CardID)
	if err != nil {
		return domain.ChecklistItem{}, err
	}
	if _, err := s.writer(ctx, actor, card.BoardID); err != nil {
		return domain.ChecklistItem{}, err
	}

	if text != nil {
		normalized := domain.NormalizeChecklistText(*text)
		if err := domain.ValidateChecklistText(normalized); err != nil {
			return domain.ChecklistItem{}, err
		}
		item.Text = normalized
	}
	if done != nil {
		item.Done = *done
	}
	item.UpdatedAt = s.clock.Now()

	var updated domain.ChecklistItem
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		var err error
		updated, err = s.checklists.UpdateChecklistItem(txCtx, item)
		if err != nil {
			return err
		}
		return s.boards.BumpVersion(txCtx, card.BoardID, item.UpdatedAt)
	})
	if err != nil {
		return domain.ChecklistItem{}, err
	}
	s.publishAfterCommit(ctx, actor, card.BoardID, EventChecklistUpdated, map[string]any{
		"card_id": card.ID.String(),
		"item_id": item.ID.String(),
	})
	return updated, nil
}

// DeleteChecklistItem removes an item.
func (s *ContentService) DeleteChecklistItem(ctx context.Context, actor Identity, itemID uuid.UUID) error {
	item, err := s.checklists.ChecklistItemByID(ctx, itemID)
	if err != nil {
		return err
	}
	card, err := s.cards.CardByID(ctx, item.CardID)
	if err != nil {
		return err
	}
	if _, err := s.writer(ctx, actor, card.BoardID); err != nil {
		return err
	}

	now := s.clock.Now()
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if err := s.checklists.DeleteChecklistItem(txCtx, item.ID); err != nil {
			return err
		}
		return s.boards.BumpVersion(txCtx, card.BoardID, now)
	})
	if err != nil {
		return err
	}
	s.publishAfterCommit(ctx, actor, card.BoardID, EventChecklistDeleted, map[string]any{
		"card_id": card.ID.String(),
		"item_id": item.ID.String(),
	})
	return nil
}

// ListComments returns a card's comments in creation order.
func (s *ContentService) ListComments(ctx context.Context, actor Identity, cardID uuid.UUID) ([]domain.Comment, error) {
	card, err := s.cards.CardByID(ctx, cardID)
	if err != nil {
		return nil, err
	}
	if _, err := s.access.Reader(ctx, actor, card.BoardID); err != nil {
		return nil, err
	}
	return s.comments.CommentsByCard(ctx, cardID)
}

// AddComment appends a plain-text comment to a card.
func (s *ContentService) AddComment(ctx context.Context, actor Identity, cardID uuid.UUID, body string) (domain.Comment, error) {
	card, err := s.cards.CardByID(ctx, cardID)
	if err != nil {
		return domain.Comment{}, err
	}
	if _, err := s.writer(ctx, actor, card.BoardID); err != nil {
		return domain.Comment{}, err
	}

	body = domain.NormalizeCommentBody(body)
	if err := domain.ValidateCommentBody(body); err != nil {
		return domain.Comment{}, err
	}
	if err := s.validateMentions(ctx, card.BoardID, body); err != nil {
		return domain.Comment{}, err
	}

	id, err := s.ids.New()
	if err != nil {
		return domain.Comment{}, fmt.Errorf("generate comment id: %w", err)
	}
	now := s.clock.Now()
	comment := domain.Comment{
		ID:              id,
		BoardID:         card.BoardID,
		CardID:          card.ID,
		AuthorID:        actor.UserID,
		AuthorName:      actor.DisplayName,
		AuthorEmail:     actor.Email,
		AuthorAvatarURL: actor.AvatarURL,
		Body:            body,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if err := s.comments.CreateComment(txCtx, comment); err != nil {
			return err
		}
		return s.boards.BumpVersion(txCtx, card.BoardID, now)
	})
	if err != nil {
		return domain.Comment{}, err
	}
	s.publishAfterCommit(ctx, actor, card.BoardID, EventCommentCreated, map[string]any{
		"card_id":    card.ID.String(),
		"comment_id": comment.ID.String(),
	})
	s.notifyMentions(ctx, actor, card.BoardID, card.ID, "comment", body, domain.ExtractMentions(body))
	if s.notifications != nil {
		recipients := []uuid.UUID{card.CreatedBy}
		if card.AssigneeID != nil {
			recipients = append(recipients, *card.AssigneeID)
		}
		s.notifications.NotifyComment(ctx, actor, card.BoardID, card.ID, recipients, comment.ID, body)
	}
	return comment, nil
}

// UpdateComment changes a comment body. The author and board owners may edit.
func (s *ContentService) UpdateComment(ctx context.Context, actor Identity, commentID uuid.UUID, body string) (domain.Comment, error) {
	comment, err := s.comments.CommentByID(ctx, commentID)
	if err != nil {
		return domain.Comment{}, err
	}
	card, err := s.cards.CardByID(ctx, comment.CardID)
	if err != nil {
		return domain.Comment{}, err
	}
	role, err := s.writer(ctx, actor, card.BoardID)
	if err != nil {
		return domain.Comment{}, err
	}
	if comment.AuthorID != actor.UserID && !role.CanManage() {
		return domain.Comment{}, domain.ErrForbidden
	}

	body = domain.NormalizeCommentBody(body)
	if err := domain.ValidateCommentBody(body); err != nil {
		return domain.Comment{}, err
	}
	if err := s.validateMentions(ctx, card.BoardID, body); err != nil {
		return domain.Comment{}, err
	}
	comment.Body = body
	comment.UpdatedAt = s.clock.Now()

	var updated domain.Comment
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		updated, err = s.comments.UpdateComment(txCtx, comment)
		if err != nil {
			return err
		}
		updated.AuthorName = comment.AuthorName
		updated.AuthorEmail = comment.AuthorEmail
		updated.AuthorAvatarURL = comment.AuthorAvatarURL
		return s.boards.BumpVersion(txCtx, card.BoardID, comment.UpdatedAt)
	})
	if err != nil {
		return domain.Comment{}, err
	}
	s.publishAfterCommit(ctx, actor, card.BoardID, EventCommentUpdated, map[string]any{
		"card_id":    card.ID.String(),
		"comment_id": comment.ID.String(),
	})
	s.notifyMentions(ctx, actor, card.BoardID, card.ID, "comment", body, domain.ExtractMentions(body))
	return updated, nil
}

// DeleteComment removes a comment. The author and board owners may delete.
func (s *ContentService) DeleteComment(ctx context.Context, actor Identity, commentID uuid.UUID) error {
	comment, err := s.comments.CommentByID(ctx, commentID)
	if err != nil {
		return err
	}
	card, err := s.cards.CardByID(ctx, comment.CardID)
	if err != nil {
		return err
	}
	role, err := s.writer(ctx, actor, card.BoardID)
	if err != nil {
		return err
	}
	if comment.AuthorID != actor.UserID && !role.CanManage() {
		return domain.ErrForbidden
	}

	now := s.clock.Now()
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if err := s.comments.DeleteComment(txCtx, comment.ID); err != nil {
			return err
		}
		return s.boards.BumpVersion(txCtx, card.BoardID, now)
	})
	if err != nil {
		return err
	}
	s.publishAfterCommit(ctx, actor, card.BoardID, EventCommentDeleted, map[string]any{
		"card_id":    card.ID.String(),
		"comment_id": comment.ID.String(),
	})
	return nil
}

// ListTags returns a board's tags.
func (s *ContentService) ListTags(ctx context.Context, actor Identity, boardID uuid.UUID) ([]domain.Tag, error) {
	if _, err := s.access.Reader(ctx, actor, boardID); err != nil {
		return nil, err
	}
	return s.tags.TagsByBoard(ctx, boardID)
}

// CreateTag adds a tag to a board.
func (s *ContentService) CreateTag(ctx context.Context, actor Identity, boardID uuid.UUID, name, color string) (domain.Tag, error) {
	if _, err := s.writer(ctx, actor, boardID); err != nil {
		return domain.Tag{}, err
	}

	name = domain.NormalizeTagName(name)
	if err := domain.ValidateTagName(name); err != nil {
		return domain.Tag{}, err
	}
	if err := domain.ValidateTagColor(color); err != nil {
		return domain.Tag{}, err
	}

	id, err := s.ids.New()
	if err != nil {
		return domain.Tag{}, fmt.Errorf("generate tag id: %w", err)
	}
	now := s.clock.Now()
	tag := domain.Tag{ID: id, BoardID: boardID, Name: name, Color: strings.ToLower(color), CreatedAt: now}

	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if err := s.tags.CreateTag(txCtx, tag); err != nil {
			return err
		}
		return s.boards.BumpVersion(txCtx, boardID, now)
	})
	if err != nil {
		return domain.Tag{}, err
	}
	s.publishAfterCommit(ctx, actor, boardID, EventTagCreated, map[string]any{
		"tag_id": tag.ID.String(),
	})
	return tag, nil
}

// UpdateTag changes a tag name and/or color.
func (s *ContentService) UpdateTag(ctx context.Context, actor Identity, tagID uuid.UUID, name, color *string) (domain.Tag, error) {
	tag, err := s.tags.TagByID(ctx, tagID)
	if err != nil {
		return domain.Tag{}, err
	}
	if _, err := s.writer(ctx, actor, tag.BoardID); err != nil {
		return domain.Tag{}, err
	}

	if name != nil {
		normalized := domain.NormalizeTagName(*name)
		if err := domain.ValidateTagName(normalized); err != nil {
			return domain.Tag{}, err
		}
		tag.Name = normalized
	}
	if color != nil {
		if err := domain.ValidateTagColor(*color); err != nil {
			return domain.Tag{}, err
		}
		tag.Color = strings.ToLower(*color)
	}

	now := s.clock.Now()
	var updated domain.Tag
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		var err error
		updated, err = s.tags.UpdateTag(txCtx, tag.ID, tag.Name, tag.Color)
		if err != nil {
			return err
		}
		return s.boards.BumpVersion(txCtx, tag.BoardID, now)
	})
	if err != nil {
		return domain.Tag{}, err
	}
	s.publishAfterCommit(ctx, actor, tag.BoardID, EventTagUpdated, map[string]any{
		"tag_id": tag.ID.String(),
	})
	return updated, nil
}

// DeleteTag removes a tag and its card links.
func (s *ContentService) DeleteTag(ctx context.Context, actor Identity, tagID uuid.UUID) error {
	tag, err := s.tags.TagByID(ctx, tagID)
	if err != nil {
		return err
	}
	if _, err := s.writer(ctx, actor, tag.BoardID); err != nil {
		return err
	}

	now := s.clock.Now()
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if err := s.tags.DeleteTag(txCtx, tag.ID); err != nil {
			return err
		}
		return s.boards.BumpVersion(txCtx, tag.BoardID, now)
	})
	if err != nil {
		return err
	}
	s.publishAfterCommit(ctx, actor, tag.BoardID, EventTagDeleted, map[string]any{
		"tag_id": tag.ID.String(),
	})
	return nil
}

// SetCardTags replaces all tags on a card.
func (s *ContentService) SetCardTags(ctx context.Context, actor Identity, cardID uuid.UUID, tagIDs []uuid.UUID) error {
	card, err := s.cards.CardByID(ctx, cardID)
	if err != nil {
		return err
	}
	if _, err := s.writer(ctx, actor, card.BoardID); err != nil {
		return err
	}

	_, selected, err := s.selectTags(ctx, card.BoardID, tagIDs)
	if err != nil {
		return err
	}

	now := s.clock.Now()
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if err := s.cardTags.ReplaceCardTags(txCtx, card.BoardID, card.ID, selected); err != nil {
			return err
		}
		return s.boards.BumpVersion(txCtx, card.BoardID, now)
	})
	if err != nil {
		return err
	}
	s.publishAfterCommit(ctx, actor, card.BoardID, EventCardTagsUpdated, map[string]any{
		"card_id": card.ID.String(),
	})
	return nil
}

func (s *ContentService) validateAssignee(ctx context.Context, boardID, userID uuid.UUID) error {
	if _, err := s.boards.Role(ctx, boardID, userID); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.Invalid("assignee_id", "must be a board member")
		}
		return err
	}
	return nil
}

// selectTags returns tags in board order and the deduplicated requested IDs.
func (s *ContentService) selectTags(ctx context.Context, boardID uuid.UUID, requested []uuid.UUID) ([]domain.Tag, []uuid.UUID, error) {
	all, err := s.tags.TagsByBoard(ctx, boardID)
	if err != nil {
		return nil, nil, err
	}

	wanted := make(map[uuid.UUID]bool, len(requested))
	for _, id := range requested {
		wanted[id] = true
	}

	selected := make([]domain.Tag, 0, len(wanted))
	ids := make([]uuid.UUID, 0, len(wanted))
	for _, tag := range all {
		if wanted[tag.ID] {
			selected = append(selected, tag)
			ids = append(ids, tag.ID)
		}
	}
	if len(selected) != len(wanted) {
		return nil, nil, domain.Invalid("tag_ids", "contains a tag that does not belong to this board")
	}
	return selected, ids, nil
}

func utcPtr(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	utc := value.UTC()
	return &utc
}

func dueBounds(due, tz string, now time.Time) (bool, bool, *time.Time, *time.Time, error) {
	switch due {
	case "":
		return false, false, nil, nil, nil
	case "none":
		return false, true, nil, nil, nil
	case "overdue":
		return true, false, nil, nil, nil
	case "today":
		if tz == "" {
			tz = "UTC"
		}
		location, err := time.LoadLocation(tz)
		if err != nil {
			return false, false, nil, nil, domain.Invalid("tz", "must be a valid IANA timezone")
		}
		local := now.In(location)
		start := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, location)
		end := start.AddDate(0, 0, 1)
		from, to := start.UTC(), end.UTC()
		return false, false, &from, &to, nil
	case "week":
		to := now.AddDate(0, 0, 7)
		return false, false, nil, &to, nil
	default:
		return false, false, nil, nil, domain.Invalid("due", "must be overdue, today, week or none")
	}
}

// rollupSubtree fills descendant summaries for a card view. It returns the
// summed estimate and count of every descendant.
func rollupSubtree(view *CardView) (float64, int) {
	var estimate float64
	count := 0
	for _, child := range view.Children {
		childEstimate, childCount := rollupSubtree(child)
		if child.Card.Estimate != nil {
			estimate += *child.Card.Estimate
		}
		estimate += childEstimate
		count += 1 + childCount
	}
	view.DescendantEstimate = estimate
	view.DescendantCount = count
	return estimate, count
}

func assembleSnapshot(
	board domain.Board,
	role domain.Role,
	members []domain.Member,
	columns []domain.Column,
	cards []domain.Card,
	archivedCards []domain.Card,
	checklist []domain.ChecklistItem,
	commentCounts map[uuid.UUID]int,
	tags []domain.Tag,
	links []domain.CardTag,
	fieldValues []domain.CardCustomFieldValue,
	assigneeIDs map[uuid.UUID][]uuid.UUID,
	count int,
	limit int,
) BoardSnapshot {
	allCards := make([]domain.Card, 0, len(cards)+len(archivedCards))
	allCards = append(allCards, cards...)
	allCards = append(allCards, archivedCards...)
	views := make(map[uuid.UUID]*CardView, len(allCards))
	for i := range allCards {
		views[allCards[i].ID] = &CardView{
			Card:         allCards[i],
			CommentCount: commentCounts[allCards[i].ID],
			AssigneeIDs:  assigneeIDs[allCards[i].ID],
		}
	}

	tagByID := make(map[uuid.UUID]domain.Tag, len(tags))
	for _, tag := range tags {
		tagByID[tag.ID] = tag
	}
	for _, link := range links {
		view, ok := views[link.CardID]
		if !ok {
			continue
		}
		if tag, ok := tagByID[link.TagID]; ok {
			view.Tags = append(view.Tags, tag)
		}
	}
	for _, view := range views {
		sort.Slice(view.Tags, func(i, j int) bool {
			return strings.ToLower(view.Tags[i].Name) < strings.ToLower(view.Tags[j].Name)
		})
	}

	for _, value := range fieldValues {
		if view, ok := views[value.CardID]; ok {
			if view.FieldValues == nil {
				view.FieldValues = make(map[uuid.UUID]string)
			}
			view.FieldValues[value.FieldID] = value.Value
		}
	}

	for _, item := range checklist {
		if view, ok := views[item.CardID]; ok {
			view.Checklist = append(view.Checklist, item)
		}
	}

	for i := range allCards {
		card := allCards[i]
		view := views[card.ID]
		if card.ParentID != nil {
			if parent, ok := views[*card.ParentID]; ok {
				// Archived and active trees stay separate even when only a
				// sub-card was archived or restored.
				if (card.ArchivedAt == nil) == (parent.Card.ArchivedAt == nil) {
					parent.Children = append(parent.Children, view)
				}
			}
		}
	}
	for _, view := range views {
		sort.Slice(view.Children, func(i, j int) bool {
			if view.Children[i].Card.Position != view.Children[j].Card.Position {
				return view.Children[i].Card.Position < view.Children[j].Card.Position
			}
			return view.Children[i].Card.ID.String() < view.Children[j].Card.ID.String()
		})
	}
	for _, view := range views {
		rollupSubtree(view)
	}

	columnIndex := make(map[uuid.UUID]int, len(columns))
	columnViews := make([]ColumnView, len(columns))
	for i, column := range columns {
		columnIndex[column.ID] = i
		columnViews[i] = ColumnView{Column: column}
	}
	for i := range cards {
		card := cards[i]
		if card.ParentID != nil || card.ColumnID == nil {
			continue
		}
		index, ok := columnIndex[*card.ColumnID]
		if !ok {
			continue
		}
		columnViews[index].Cards = append(columnViews[index].Cards, views[card.ID])
	}
	for i := range columnViews {
		sort.Slice(columnViews[i].Cards, func(a, b int) bool {
			left := columnViews[i].Cards[a].Card
			right := columnViews[i].Cards[b].Card
			if left.Position != right.Position {
				return left.Position < right.Position
			}
			return left.ID.String() < right.ID.String()
		})
	}

	archivedViews := make([]*CardView, 0, len(archivedCards))
	for i := range archivedCards {
		card := archivedCards[i]
		view := views[card.ID]
		if card.ParentID != nil {
			if parent, ok := views[*card.ParentID]; ok && parent.Card.ArchivedAt != nil {
				continue
			}
		}
		archivedViews = append(archivedViews, view)
	}
	sort.Slice(archivedViews, func(i, j int) bool {
		left := archivedViews[i].Card
		right := archivedViews[j].Card
		if left.ColumnID != nil && right.ColumnID != nil && *left.ColumnID != *right.ColumnID {
			return left.ColumnID.String() < right.ColumnID.String()
		}
		if left.Position != right.Position {
			return left.Position < right.Position
		}
		return left.ID.String() < right.ID.String()
	})

	return BoardSnapshot{
		Board:         board,
		Role:          role,
		Members:       members,
		Columns:       columnViews,
		Tags:          tags,
		CardCount:     count,
		Truncated:     count > limit,
		ArchivedCards: archivedViews,
	}
}
