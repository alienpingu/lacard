package httpapi

import (
	"time"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/app"
	"github.com/alienpingu/lacard/internal/domain"
)

type columnDTO struct {
	ID        string    `json:"id"`
	BoardID   string    `json:"board_id"`
	Title     string    `json:"title"`
	Position  int64     `json:"position"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func newColumnDTO(column domain.Column) columnDTO {
	return columnDTO{
		ID:        column.ID.String(),
		BoardID:   column.BoardID.String(),
		Title:     column.Title,
		Position:  column.Position,
		CreatedAt: column.CreatedAt.UTC(),
		UpdatedAt: column.UpdatedAt.UTC(),
	}
}

type columnViewDTO struct {
	ID          string    `json:"id"`
	BoardID     string    `json:"board_id"`
	Title       string    `json:"title"`
	Position    int64     `json:"position"`
	PointsCap   *float64  `json:"points_cap,omitempty"`
	PointsUsage float64   `json:"points_usage,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Cards       []cardDTO `json:"cards"`
}

func newColumnViewDTO(view app.ColumnView) columnViewDTO {
	column := newColumnDTO(view.Column)
	dto := columnViewDTO{
		ID:          column.ID,
		BoardID:     column.BoardID,
		Title:       column.Title,
		Position:    column.Position,
		PointsCap:   view.PointsCap,
		PointsUsage: view.PointsUsage,
		CreatedAt:   column.CreatedAt,
		UpdatedAt:   column.UpdatedAt,
		Cards:       make([]cardDTO, 0, len(view.Cards)),
	}
	for _, card := range view.Cards {
		dto.Cards = append(dto.Cards, newCardViewDTO(card))
	}
	return dto
}

type tagDTO struct {
	ID        string    `json:"id"`
	BoardID   string    `json:"board_id"`
	Name      string    `json:"name"`
	Color     string    `json:"color"`
	CreatedAt time.Time `json:"created_at"`
}

func newTagDTO(tag domain.Tag) tagDTO {
	return tagDTO{
		ID:        tag.ID.String(),
		BoardID:   tag.BoardID.String(),
		Name:      tag.Name,
		Color:     tag.Color,
		CreatedAt: tag.CreatedAt.UTC(),
	}
}

type checklistItemDTO struct {
	ID        string    `json:"id"`
	CardID    string    `json:"card_id"`
	Text      string    `json:"text"`
	Done      bool      `json:"done"`
	Position  int64     `json:"position"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func newChecklistItemDTO(item domain.ChecklistItem) checklistItemDTO {
	return checklistItemDTO{
		ID:        item.ID.String(),
		CardID:    item.CardID.String(),
		Text:      item.Text,
		Done:      item.Done,
		Position:  item.Position,
		CreatedAt: item.CreatedAt.UTC(),
		UpdatedAt: item.UpdatedAt.UTC(),
	}
}

type commentDTO struct {
	ID              string    `json:"id"`
	BoardID         string    `json:"board_id"`
	CardID          string    `json:"card_id"`
	AuthorID        string    `json:"author_id"`
	AuthorName      string    `json:"author_name"`
	AuthorEmail     string    `json:"author_email"`
	AuthorAvatarURL string    `json:"author_avatar_url,omitempty"`
	Body            string    `json:"body"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func newCommentDTO(comment domain.Comment) commentDTO {
	return commentDTO{
		ID:              comment.ID.String(),
		BoardID:         comment.BoardID.String(),
		CardID:          comment.CardID.String(),
		AuthorID:        comment.AuthorID.String(),
		AuthorName:      comment.AuthorName,
		AuthorEmail:     comment.AuthorEmail,
		AuthorAvatarURL: comment.AuthorAvatarURL,
		Body:            comment.Body,
		CreatedAt:       comment.CreatedAt.UTC(),
		UpdatedAt:       comment.UpdatedAt.UTC(),
	}
}

type cardDTO struct {
	ID                 string             `json:"id"`
	BoardID            string             `json:"board_id"`
	ColumnID           *string            `json:"column_id,omitempty"`
	ParentID           *string            `json:"parent_id,omitempty"`
	Title              string             `json:"title"`
	Description        string             `json:"description"`
	Position           int64              `json:"position"`
	StartAt            *time.Time         `json:"start_at,omitempty"`
	DueAt              *time.Time         `json:"due_at,omitempty"`
	Estimate           *float64           `json:"estimate,omitempty"`
	DescendantEstimate float64            `json:"descendant_estimate"`
	DescendantCount    int                `json:"descendant_count"`
	CommentCount       int                `json:"comment_count"`
	BlockedByCardID    *string            `json:"blocked_by_card_id,omitempty"`
	Blocked            bool               `json:"blocked"`
	ArchivedAt         *time.Time         `json:"archived_at,omitempty"`
	Done               bool               `json:"done"`
	AssigneeID         *string            `json:"assignee_id,omitempty"`
	AssigneeIDs        []string           `json:"assignee_ids,omitempty"`
	CreatedBy          string             `json:"created_by"`
	CreatedAt          time.Time          `json:"created_at"`
	UpdatedAt          time.Time          `json:"updated_at"`
	Tags               []tagDTO           `json:"tags,omitempty"`
	Checklist          []checklistItemDTO `json:"checklist,omitempty"`
	Comments           []commentDTO       `json:"comments,omitempty"`
	Children           []cardDTO          `json:"children,omitempty"`
	CustomFieldValues  map[string]string  `json:"custom_field_values,omitempty"`
}

func newCardDTO(card domain.Card) cardDTO {
	dto := cardDTO{
		ID:          card.ID.String(),
		BoardID:     card.BoardID.String(),
		Title:       card.Title,
		Description: card.Description,
		Position:    card.Position,
		Blocked:     card.Blocked,
		Done:        card.Done,
		CreatedBy:   card.CreatedBy.String(),
		CreatedAt:   card.CreatedAt.UTC(),
		UpdatedAt:   card.UpdatedAt.UTC(),
	}
	if card.ColumnID != nil {
		value := card.ColumnID.String()
		dto.ColumnID = &value
	}
	if card.ParentID != nil {
		value := card.ParentID.String()
		dto.ParentID = &value
	}
	if card.AssigneeID != nil {
		value := card.AssigneeID.String()
		dto.AssigneeID = &value
		dto.AssigneeIDs = []string{value}
	}
	if card.StartAt != nil {
		value := card.StartAt.UTC()
		dto.StartAt = &value
	}
	if card.DueAt != nil {
		value := card.DueAt.UTC()
		dto.DueAt = &value
	}
	if card.Estimate != nil {
		value := *card.Estimate
		dto.Estimate = &value
	}
	if card.BlockedByCardID != nil {
		value := card.BlockedByCardID.String()
		dto.BlockedByCardID = &value
	}
	if card.ArchivedAt != nil {
		value := card.ArchivedAt.UTC()
		dto.ArchivedAt = &value
	}
	return dto
}

func newCardViewDTO(view *app.CardView) cardDTO {
	dto := newCardDTO(view.Card)
	dto.DescendantEstimate = view.DescendantEstimate
	dto.DescendantCount = view.DescendantCount
	dto.CommentCount = view.CommentCount
	if len(view.AssigneeIDs) > 0 {
		dto.AssigneeIDs = make([]string, 0, len(view.AssigneeIDs))
		for _, id := range view.AssigneeIDs {
			dto.AssigneeIDs = append(dto.AssigneeIDs, id.String())
		}
	}
	dto.Tags = make([]tagDTO, 0, len(view.Tags))
	for _, tag := range view.Tags {
		dto.Tags = append(dto.Tags, newTagDTO(tag))
	}
	dto.Checklist = make([]checklistItemDTO, 0, len(view.Checklist))
	for _, item := range view.Checklist {
		dto.Checklist = append(dto.Checklist, newChecklistItemDTO(item))
	}
	dto.Comments = make([]commentDTO, 0, len(view.Comments))
	for _, comment := range view.Comments {
		dto.Comments = append(dto.Comments, newCommentDTO(comment))
	}
	dto.Children = make([]cardDTO, 0, len(view.Children))
	for _, child := range view.Children {
		dto.Children = append(dto.Children, newCardViewDTO(child))
	}
	if len(view.FieldValues) > 0 {
		dto.CustomFieldValues = make(map[string]string, len(view.FieldValues))
		for fieldID, value := range view.FieldValues {
			dto.CustomFieldValues[fieldID.String()] = value
		}
	}
	return dto
}

type snapshotDTO struct {
	Board                 boardDTO         `json:"board"`
	Members               []memberDTO      `json:"members"`
	Columns               []columnViewDTO  `json:"columns"`
	Tags                  []tagDTO         `json:"tags"`
	CardCount             int              `json:"card_count"`
	Truncated             bool             `json:"truncated"`
	PointsCap             *float64         `json:"points_cap,omitempty"`
	PointsCapMode         string           `json:"points_cap_mode,omitempty"`
	PointsResetEvery      *int             `json:"points_reset_every,omitempty"`
	PointsResetUnit       string           `json:"points_reset_unit,omitempty"`
	PointsResetAt         *time.Time       `json:"points_reset_at,omitempty"`
	PointsPeriodStartedAt *time.Time       `json:"points_period_started_at,omitempty"`
	PointsUsage           float64          `json:"points_usage,omitempty"`
	CustomFields          []customFieldDTO `json:"custom_fields"`
	ArchivedCards         []cardDTO        `json:"archived_cards"`
}

func newSnapshotDTO(snapshot app.BoardSnapshot) snapshotDTO {
	dto := snapshotDTO{
		Board:            newBoardDTO(snapshot.Board, snapshot.Role),
		Members:          make([]memberDTO, 0, len(snapshot.Members)),
		Columns:          make([]columnViewDTO, 0, len(snapshot.Columns)),
		Tags:             make([]tagDTO, 0, len(snapshot.Tags)),
		CardCount:        snapshot.CardCount,
		Truncated:        snapshot.Truncated,
		PointsCap:        snapshot.PointsSettings.PointsCap,
		PointsCapMode:    snapshot.PointsSettings.PointsCapMode,
		PointsResetEvery: snapshot.PointsSettings.ResetEvery,
		PointsResetUnit:  snapshot.PointsSettings.ResetUnit,
		PointsUsage:      snapshot.PointsUsage,
	}
	if snapshot.PointsSettings.ResetAt != nil {
		value := snapshot.PointsSettings.ResetAt.UTC()
		dto.PointsResetAt = &value
	}
	if snapshot.PointsSettings.PeriodStartedAt != nil {
		value := snapshot.PointsSettings.PeriodStartedAt.UTC()
		dto.PointsPeriodStartedAt = &value
	}
	dto.CustomFields = make([]customFieldDTO, 0, len(snapshot.CustomFields))
	for _, field := range snapshot.CustomFields {
		dto.CustomFields = append(dto.CustomFields, newCustomFieldDTO(field))
	}
	dto.ArchivedCards = make([]cardDTO, 0, len(snapshot.ArchivedCards))
	for _, card := range snapshot.ArchivedCards {
		dto.ArchivedCards = append(dto.ArchivedCards, newCardViewDTO(card))
	}
	for _, member := range snapshot.Members {
		dto.Members = append(dto.Members, newMemberDTO(member))
	}
	for _, column := range snapshot.Columns {
		dto.Columns = append(dto.Columns, newColumnViewDTO(column))
	}
	for _, tag := range snapshot.Tags {
		dto.Tags = append(dto.Tags, newTagDTO(tag))
	}
	return dto
}

func parseOptionalUUID(raw *string) (*uuid.UUID, error) {
	if raw == nil || *raw == "" {
		return nil, nil
	}
	value, err := uuid.Parse(*raw)
	if err != nil {
		return nil, errInvalidUUID
	}
	return &value, nil
}

func parseQueryUUID(raw string) (*uuid.UUID, error) {
	if raw == "" {
		return nil, nil
	}
	value, err := uuid.Parse(raw)
	if err != nil {
		return nil, errInvalidUUID
	}
	return &value, nil
}

func parseUUIDList(raw []string) ([]uuid.UUID, error) {
	ids := make([]uuid.UUID, 0, len(raw))
	for _, item := range raw {
		value, err := uuid.Parse(item)
		if err != nil {
			return nil, errInvalidUUID
		}
		ids = append(ids, value)
	}
	return ids, nil
}
