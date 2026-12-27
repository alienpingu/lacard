package app

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

const (
	BoardExportVersion     = 1
	MaxBoardImportBytes    = 2_000_000
	MaxBoardExportColumns  = 200
	MaxBoardExportCards    = 5000
	MaxBoardExportTags     = 200
	MaxBoardExportFields   = 100
	MaxExportChecklistRows = 500
)

// BoardExport is the portable JSON/CSV representation of a board.
type BoardExport struct {
	Version      int                `json:"version"`
	ExportedAt   time.Time          `json:"exported_at"`
	Board        BoardExportInfo    `json:"board"`
	Columns      []BoardExportCol   `json:"columns"`
	Tags         []BoardExportTag   `json:"tags"`
	CustomFields []BoardExportField `json:"custom_fields"`
	Cards        []BoardExportCard  `json:"cards"`
}

type BoardExportInfo struct {
	Name string `json:"name"`
}

type BoardExportCol struct {
	Title    string `json:"title"`
	Position int64  `json:"position"`
}

type BoardExportTag struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

type BoardExportField struct {
	Label      string `json:"label"`
	FieldType  string `json:"field_type"`
	Expression string `json:"expression,omitempty"`
	Required   bool   `json:"required"`
	Position   int64  `json:"position"`
}

type BoardExportChecklistItem struct {
	Text string `json:"text"`
	Done bool   `json:"done"`
}

type BoardExportCard struct {
	ID            string                     `json:"id"`
	ParentID      string                     `json:"parent_id,omitempty"`
	Column        string                     `json:"column,omitempty"`
	Title         string                     `json:"title"`
	Description   string                     `json:"description,omitempty"`
	Position      int64                      `json:"position"`
	StartAt       *time.Time                 `json:"start_at,omitempty"`
	DueAt         *time.Time                 `json:"due_at,omitempty"`
	Estimate      *float64                   `json:"estimate,omitempty"`
	Done          bool                       `json:"done"`
	BlockedByCard string                     `json:"blocked_by_card_id,omitempty"`
	AssigneeEmail string                     `json:"assignee_email,omitempty"`
	Tags          []string                   `json:"tags,omitempty"`
	Checklist     []BoardExportChecklistItem `json:"checklist,omitempty"`
	CustomFields  map[string]string          `json:"custom_fields,omitempty"`
}

// BoardImportResult reports how many entities an import created.
type BoardImportResult struct {
	Columns      int `json:"columns"`
	Tags         int `json:"tags"`
	CustomFields int `json:"custom_fields"`
	Cards        int `json:"cards"`
}

// ExportBoard builds a JSON-safe export of the active board content.
func (s *ContentService) ExportBoard(ctx context.Context, actor Identity, boardID uuid.UUID) (BoardExport, error) {
	if _, err := s.access.Reader(ctx, actor, boardID); err != nil {
		return BoardExport{}, err
	}
	board, err := s.boards.BoardByID(ctx, boardID)
	if err != nil {
		return BoardExport{}, err
	}
	members, err := s.boards.Members(ctx, boardID)
	if err != nil {
		return BoardExport{}, err
	}
	columns, err := s.columns.ListColumns(ctx, boardID)
	if err != nil {
		return BoardExport{}, err
	}
	cards, err := s.cards.CardsByBoard(ctx, boardID, 0)
	if err != nil {
		return BoardExport{}, err
	}
	tags, err := s.tags.TagsByBoard(ctx, boardID)
	if err != nil {
		return BoardExport{}, err
	}
	links, err := s.cardTags.CardTagsByBoard(ctx, boardID)
	if err != nil {
		return BoardExport{}, err
	}
	checklist, err := s.checklists.ChecklistByBoard(ctx, boardID)
	if err != nil {
		return BoardExport{}, err
	}
	var fields []domain.BoardCustomField
	var fieldValues []domain.CardCustomFieldValue
	if s.customFields != nil {
		fields, err = s.customFields.CustomFieldsByBoard(ctx, boardID)
		if err != nil {
			return BoardExport{}, err
		}
		fieldValues, err = s.customFields.CardCustomFieldValuesByBoard(ctx, boardID)
		if err != nil {
			return BoardExport{}, err
		}
	}

	export := BoardExport{
		Version:    BoardExportVersion,
		ExportedAt: s.clock.Now().UTC(),
		Board:      BoardExportInfo{Name: board.Name},
	}
	columnTitles := make(map[uuid.UUID]string, len(columns))
	for _, column := range columns {
		columnTitles[column.ID] = column.Title
		export.Columns = append(export.Columns, BoardExportCol{Title: column.Title, Position: column.Position})
	}
	tagByID := make(map[uuid.UUID]domain.Tag, len(tags))
	for _, tag := range tags {
		tagByID[tag.ID] = tag
		export.Tags = append(export.Tags, BoardExportTag{Name: tag.Name, Color: tag.Color})
	}
	fieldByID := make(map[uuid.UUID]domain.BoardCustomField, len(fields))
	for _, field := range fields {
		fieldByID[field.ID] = field
		export.CustomFields = append(export.CustomFields, BoardExportField{
			Label: field.Label, FieldType: string(field.Type), Expression: field.Expression, Required: field.Required, Position: field.Position,
		})
	}
	emailByUser := make(map[uuid.UUID]string, len(members))
	for _, member := range members {
		emailByUser[member.UserID] = member.Email
	}
	tagsByCard := make(map[uuid.UUID][]string)
	for _, link := range links {
		if tag, ok := tagByID[link.TagID]; ok {
			tagsByCard[link.CardID] = append(tagsByCard[link.CardID], tag.Name)
		}
	}
	for id := range tagsByCard {
		sort.Strings(tagsByCard[id])
	}
	checklistByCard := make(map[uuid.UUID][]BoardExportChecklistItem)
	for _, item := range checklist {
		checklistByCard[item.CardID] = append(checklistByCard[item.CardID], BoardExportChecklistItem{
			Text: item.Text, Done: item.Done,
		})
	}
	valuesByCard := make(map[uuid.UUID]map[string]string)
	for _, value := range fieldValues {
		if field, ok := fieldByID[value.FieldID]; ok {
			if valuesByCard[value.CardID] == nil {
				valuesByCard[value.CardID] = make(map[string]string)
			}
			valuesByCard[value.CardID][field.Label] = value.Value
		}
	}

	activeIDs := make(map[uuid.UUID]bool, len(cards))
	for _, card := range cards {
		activeIDs[card.ID] = true
	}
	children := make(map[uuid.UUID][]domain.Card)
	roots := make(map[uuid.UUID][]domain.Card)
	for _, card := range cards {
		if card.ParentID != nil {
			children[*card.ParentID] = append(children[*card.ParentID], card)
		} else if card.ColumnID != nil {
			roots[*card.ColumnID] = append(roots[*card.ColumnID], card)
		}
	}
	sortCards := func(list []domain.Card) {
		sort.SliceStable(list, func(i, j int) bool {
			if list[i].Position != list[j].Position {
				return list[i].Position < list[j].Position
			}
			return list[i].ID.String() < list[j].ID.String()
		})
	}
	for id := range children {
		sortCards(children[id])
	}
	for id := range roots {
		sortCards(roots[id])
	}
	var appendCard func(card domain.Card)
	appendCard = func(card domain.Card) {
		item := BoardExportCard{
			ID:           card.ID.String(),
			Title:        card.Title,
			Description:  card.Description,
			Position:     card.Position,
			StartAt:      card.StartAt,
			DueAt:        card.DueAt,
			Estimate:     card.Estimate,
			Done:         card.Done,
			Tags:         tagsByCard[card.ID],
			Checklist:    checklistByCard[card.ID],
			CustomFields: valuesByCard[card.ID],
		}
		if card.ParentID != nil {
			item.ParentID = card.ParentID.String()
		} else if card.ColumnID != nil {
			item.Column = columnTitles[*card.ColumnID]
		}
		if card.BlockedByCardID != nil && activeIDs[*card.BlockedByCardID] {
			item.BlockedByCard = card.BlockedByCardID.String()
		}
		if card.AssigneeID != nil {
			item.AssigneeEmail = emailByUser[*card.AssigneeID]
		}
		export.Cards = append(export.Cards, item)
		for _, child := range children[card.ID] {
			appendCard(child)
		}
	}
	for _, column := range columns {
		for _, card := range roots[column.ID] {
			appendCard(card)
		}
	}
	return export, nil
}

// ExportBoardCSV encodes a board export with a stable flat CSV schema.
func ExportBoardCSV(export BoardExport) ([]byte, error) {
	var builder strings.Builder
	writer := csv.NewWriter(&builder)
	header := []string{
		"record_type", "id", "parent_id", "column", "title", "description", "position",
		"start_at", "due_at", "estimate", "done", "blocked_by_card_id", "assignee_email",
		"tags", "checklist", "custom_fields", "color", "field_type", "required", "expression",
	}
	if err := writer.Write(header); err != nil {
		return nil, err
	}
	for _, column := range export.Columns {
		row := make([]string, len(header))
		row[0] = "column"
		row[3] = column.Title
		row[6] = fmt.Sprint(column.Position)
		if err := writer.Write(row); err != nil {
			return nil, err
		}
	}
	for _, tag := range export.Tags {
		row := make([]string, len(header))
		row[0] = "tag"
		row[4] = tag.Name
		row[16] = tag.Color
		if err := writer.Write(row); err != nil {
			return nil, err
		}
	}
	for _, field := range export.CustomFields {
		row := make([]string, len(header))
		row[0] = "custom_field"
		row[4] = field.Label
		row[6] = fmt.Sprint(field.Position)
		row[17] = field.FieldType
		row[18] = fmt.Sprint(field.Required)
		row[19] = field.Expression
		if err := writer.Write(row); err != nil {
			return nil, err
		}
	}
	for _, card := range export.Cards {
		tags, err := json.Marshal(card.Tags)
		if err != nil {
			return nil, err
		}
		if card.Tags == nil {
			tags = []byte("[]")
		}
		checklist, err := json.Marshal(card.Checklist)
		if err != nil {
			return nil, err
		}
		if card.Checklist == nil {
			checklist = []byte("[]")
		}
		fields, err := json.Marshal(card.CustomFields)
		if err != nil {
			return nil, err
		}
		if card.CustomFields == nil {
			fields = []byte("{}")
		}
		row := make([]string, len(header))
		row[0] = "card"
		row[1] = card.ID
		row[2] = card.ParentID
		row[3] = card.Column
		row[4] = card.Title
		row[5] = card.Description
		row[6] = fmt.Sprint(card.Position)
		if card.StartAt != nil {
			row[7] = card.StartAt.UTC().Format(time.RFC3339Nano)
		}
		if card.DueAt != nil {
			row[8] = card.DueAt.UTC().Format(time.RFC3339Nano)
		}
		if card.Estimate != nil {
			row[9] = fmt.Sprint(*card.Estimate)
		}
		row[10] = fmt.Sprint(card.Done)
		row[11] = card.BlockedByCard
		row[12] = card.AssigneeEmail
		row[13] = string(tags)
		row[14] = string(checklist)
		row[15] = string(fields)
		if err := writer.Write(row); err != nil {
			return nil, err
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, err
	}
	return []byte(builder.String()), nil
}

// ParseBoardCSV decodes the flat CSV export schema back into a BoardExport.
func ParseBoardCSV(data []byte) (BoardExport, error) {
	reader := csv.NewReader(strings.NewReader(strings.TrimPrefix(string(data), "\ufeff")))
	reader.FieldsPerRecord = -1
	records, err := reader.ReadAll()
	if err != nil {
		return BoardExport{}, domain.Invalid("data", fmt.Sprintf("invalid CSV: %v", err))
	}
	if len(records) == 0 {
		return BoardExport{}, domain.Invalid("data", "CSV file is empty")
	}
	header := records[0]
	index := make(map[string]int, len(header))
	for i, name := range header {
		index[strings.TrimSpace(name)] = i
	}
	required := []string{"record_type", "id", "parent_id", "column", "title", "description", "position", "start_at", "due_at", "estimate", "done", "blocked_by_card_id", "assignee_email", "tags", "checklist", "custom_fields", "color", "field_type", "required"}
	for _, name := range required {
		if _, ok := index[name]; !ok {
			return BoardExport{}, domain.Invalid("data", fmt.Sprintf("CSV header is missing column %q", name))
		}
	}
	cell := func(row []string, name string) string {
		i := index[name]
		if i >= len(row) {
			return ""
		}
		return strings.TrimSpace(row[i])
	}
	export := BoardExport{Version: BoardExportVersion, ExportedAt: time.Now().UTC(), Board: BoardExportInfo{Name: "Imported board"}}
	for rowIndex, row := range records[1:] {
		if len(row) == 0 || (len(row) == 1 && strings.TrimSpace(row[0]) == "") {
			continue
		}
		rowNumber := rowIndex + 2
		switch cell(row, "record_type") {
		case "column":
			position, err := parseOptionalInt64(cell(row, "position"), 0)
			if err != nil {
				return BoardExport{}, domain.Invalid("data", fmt.Sprintf("row %d: invalid position", rowNumber))
			}
			export.Columns = append(export.Columns, BoardExportCol{Title: cell(row, "column"), Position: position})
		case "tag":
			export.Tags = append(export.Tags, BoardExportTag{Name: cell(row, "title"), Color: cell(row, "color")})
		case "custom_field":
			position, err := parseOptionalInt64(cell(row, "position"), 0)
			if err != nil {
				return BoardExport{}, domain.Invalid("data", fmt.Sprintf("row %d: invalid position", rowNumber))
			}
			requiredFlag, err := parseOptionalBool(cell(row, "required"), false)
			if err != nil {
				return BoardExport{}, domain.Invalid("data", fmt.Sprintf("row %d: invalid required flag", rowNumber))
			}
			export.CustomFields = append(export.CustomFields, BoardExportField{
				Label: cell(row, "title"), FieldType: cell(row, "field_type"), Expression: cell(row, "expression"), Required: requiredFlag, Position: position,
			})
		case "card":
			position, err := parseOptionalInt64(cell(row, "position"), 0)
			if err != nil {
				return BoardExport{}, domain.Invalid("data", fmt.Sprintf("row %d: invalid position", rowNumber))
			}
			card := BoardExportCard{
				ID: cell(row, "id"), ParentID: cell(row, "parent_id"), Column: cell(row, "column"),
				Title: cell(row, "title"), Description: cell(row, "description"), Position: position,
				BlockedByCard: cell(row, "blocked_by_card_id"), AssigneeEmail: cell(row, "assignee_email"),
			}
			if raw := cell(row, "start_at"); raw != "" {
				parsed, err := time.Parse(time.RFC3339Nano, raw)
				if err != nil {
					return BoardExport{}, domain.Invalid("data", fmt.Sprintf("row %d: invalid start_at", rowNumber))
				}
				card.StartAt = &parsed
			}
			if raw := cell(row, "due_at"); raw != "" {
				parsed, err := time.Parse(time.RFC3339Nano, raw)
				if err != nil {
					return BoardExport{}, domain.Invalid("data", fmt.Sprintf("row %d: invalid due_at", rowNumber))
				}
				card.DueAt = &parsed
			}
			if raw := cell(row, "estimate"); raw != "" {
				parsed, err := parseOptionalFloat(cell(row, "estimate"))
				if err != nil {
					return BoardExport{}, domain.Invalid("data", fmt.Sprintf("row %d: invalid estimate", rowNumber))
				}
				card.Estimate = parsed
			}
			done, err := parseOptionalBool(cell(row, "done"), false)
			if err != nil {
				return BoardExport{}, domain.Invalid("data", fmt.Sprintf("row %d: invalid done flag", rowNumber))
			}
			card.Done = done
			if raw := cell(row, "tags"); raw != "" {
				if err := json.Unmarshal([]byte(raw), &card.Tags); err != nil {
					return BoardExport{}, domain.Invalid("data", fmt.Sprintf("row %d: invalid tags JSON", rowNumber))
				}
			}
			if raw := cell(row, "checklist"); raw != "" {
				if err := json.Unmarshal([]byte(raw), &card.Checklist); err != nil {
					return BoardExport{}, domain.Invalid("data", fmt.Sprintf("row %d: invalid checklist JSON", rowNumber))
				}
			}
			if raw := cell(row, "custom_fields"); raw != "" {
				if err := json.Unmarshal([]byte(raw), &card.CustomFields); err != nil {
					return BoardExport{}, domain.Invalid("data", fmt.Sprintf("row %d: invalid custom_fields JSON", rowNumber))
				}
			}
			export.Cards = append(export.Cards, card)
		default:
			return BoardExport{}, domain.Invalid("data", fmt.Sprintf("row %d: unknown record_type %q", rowNumber, cell(row, "record_type")))
		}
	}
	return export, nil
}

// ParseBoardJSON decodes and validates a board export JSON document.
func ParseBoardJSON(data []byte) (BoardExport, error) {
	var export BoardExport
	decoder := json.NewDecoder(strings.NewReader(string(data)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&export); err != nil {
		return BoardExport{}, domain.Invalid("data", fmt.Sprintf("invalid JSON: %v", err))
	}
	if decoder.More() {
		return BoardExport{}, domain.Invalid("data", "unexpected extra JSON data")
	}
	return export, nil
}

func parseOptionalInt64(raw string, fallback int64) (int64, error) {
	if raw == "" {
		return fallback, nil
	}
	return strconv.ParseInt(raw, 10, 64)
}

func parseOptionalFloat(raw string) (*float64, error) {
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return nil, err
	}
	return &value, nil
}

func parseOptionalBool(raw string, fallback bool) (bool, error) {
	if raw == "" {
		return fallback, nil
	}
	switch strings.ToLower(raw) {
	case "true", "1":
		return true, nil
	case "false", "0":
		return false, nil
	default:
		return false, fmt.Errorf("invalid bool")
	}
}

// ImportBoard validates an export document and creates its columns, tags,
// custom fields, cards, sub-cards, checklists and values atomically.
func (s *ContentService) ImportBoard(ctx context.Context, actor Identity, boardID uuid.UUID, export BoardExport) (BoardImportResult, error) {
	if _, err := s.writer(ctx, actor, boardID); err != nil {
		return BoardImportResult{}, err
	}
	if export.Version != 0 && export.Version != BoardExportVersion {
		return BoardImportResult{}, domain.Invalid("version", fmt.Sprintf("unsupported export version %d", export.Version))
	}
	if len(export.Columns) > MaxBoardExportColumns {
		return BoardImportResult{}, domain.Invalid("columns", fmt.Sprintf("at most %d columns can be imported", MaxBoardExportColumns))
	}
	if len(export.Cards) > MaxBoardExportCards {
		return BoardImportResult{}, domain.Invalid("cards", fmt.Sprintf("at most %d cards can be imported", MaxBoardExportCards))
	}
	if len(export.Tags) > MaxBoardExportTags {
		return BoardImportResult{}, domain.Invalid("tags", fmt.Sprintf("at most %d tags can be imported", MaxBoardExportTags))
	}
	if len(export.CustomFields) > MaxBoardExportFields {
		return BoardImportResult{}, domain.Invalid("custom_fields", fmt.Sprintf("at most %d custom fields can be imported", MaxBoardExportFields))
	}

	existingColumns, err := s.columns.ListColumns(ctx, boardID)
	if err != nil {
		return BoardImportResult{}, err
	}
	existingTags, err := s.tags.TagsByBoard(ctx, boardID)
	if err != nil {
		return BoardImportResult{}, err
	}
	var existingFields []domain.BoardCustomField
	if s.customFields != nil {
		existingFields, err = s.customFields.CustomFieldsByBoard(ctx, boardID)
		if err != nil {
			return BoardImportResult{}, err
		}
	} else if len(export.CustomFields) > 0 || exportHasCardFields(export) {
		return BoardImportResult{}, domain.Invalid("custom_fields", "custom fields are not available")
	}
	members, err := s.boards.Members(ctx, boardID)
	if err != nil {
		return BoardImportResult{}, err
	}
	emailToUser := make(map[string]uuid.UUID, len(members))
	for _, member := range members {
		emailToUser[strings.ToLower(member.Email)] = member.UserID
	}

	now := s.clock.Now()
	columnMap := make(map[string]uuid.UUID, len(existingColumns)+len(export.Columns))
	existingColumnTitles := make(map[string]bool, len(existingColumns))
	for _, column := range existingColumns {
		columnMap[strings.ToLower(column.Title)] = column.ID
		existingColumnTitles[strings.ToLower(column.Title)] = true
	}
	maxColumnPos := int64(0)
	for _, column := range existingColumns {
		if column.Position > maxColumnPos {
			maxColumnPos = column.Position
		}
	}
	var columnsToCreate []domain.Column
	seenColumns := make(map[string]bool)
	for i, item := range export.Columns {
		title := domain.NormalizeColumnTitle(item.Title)
		if err := domain.ValidateColumnTitle(title); err != nil {
			return BoardImportResult{}, domain.Invalid("columns", fmt.Sprintf("column %d: %v", i+1, err))
		}
		key := strings.ToLower(title)
		if seenColumns[key] && !existingColumnTitles[key] {
			return BoardImportResult{}, domain.Invalid("columns", fmt.Sprintf("duplicate column %q", title))
		}
		seenColumns[key] = true
		if _, ok := columnMap[key]; ok {
			continue
		}
		id, err := s.ids.New()
		if err != nil {
			return BoardImportResult{}, fmt.Errorf("generate column id: %w", err)
		}
		position := item.Position
		if position <= 0 {
			position, _ = domain.AppendPosition(maxColumnPos)
		}
		if position > maxColumnPos {
			maxColumnPos = position
		}
		columnMap[key] = id
		columnsToCreate = append(columnsToCreate, domain.Column{
			ID: id, BoardID: boardID, Title: title, Position: position, CreatedAt: now, UpdatedAt: now,
		})
	}

	tagMap := make(map[string]uuid.UUID, len(existingTags)+len(export.Tags))
	existingTagNames := make(map[string]bool, len(existingTags))
	for _, tag := range existingTags {
		tagMap[strings.ToLower(tag.Name)] = tag.ID
		existingTagNames[strings.ToLower(tag.Name)] = true
	}
	var tagsToCreate []domain.Tag
	seenTags := make(map[string]bool)
	for i, item := range export.Tags {
		name := domain.NormalizeTagName(item.Name)
		if err := domain.ValidateTagName(name); err != nil {
			return BoardImportResult{}, domain.Invalid("tags", fmt.Sprintf("tag %d: %v", i+1, err))
		}
		key := strings.ToLower(name)
		if seenTags[key] && !existingTagNames[key] {
			return BoardImportResult{}, domain.Invalid("tags", fmt.Sprintf("duplicate tag %q", name))
		}
		seenTags[key] = true
		if _, ok := tagMap[key]; ok {
			continue
		}
		color := strings.ToLower(strings.TrimSpace(item.Color))
		if color == "" {
			color = "#36b37e"
		}
		if err := domain.ValidateTagColor(color); err != nil {
			return BoardImportResult{}, domain.Invalid("tags", fmt.Sprintf("tag %q: %v", name, err))
		}
		id, err := s.ids.New()
		if err != nil {
			return BoardImportResult{}, fmt.Errorf("generate tag id: %w", err)
		}
		tagMap[key] = id
		tagsToCreate = append(tagsToCreate, domain.Tag{ID: id, BoardID: boardID, Name: name, Color: color, CreatedAt: now})
	}

	fieldMap := make(map[string]uuid.UUID, len(existingFields)+len(export.CustomFields))
	fieldTypes := make(map[string]domain.CustomFieldType, len(existingFields)+len(export.CustomFields))
	existingFieldLabels := make(map[string]bool, len(existingFields))
	for _, field := range existingFields {
		key := strings.ToLower(field.Label)
		fieldMap[key] = field.ID
		fieldTypes[key] = field.Type
		existingFieldLabels[key] = true
	}
	maxFieldPos := int64(0)
	for _, field := range existingFields {
		if field.Position > maxFieldPos {
			maxFieldPos = field.Position
		}
	}
	var fieldsToCreate []domain.BoardCustomField
	seenFields := make(map[string]bool)
	for i, item := range export.CustomFields {
		label := domain.NormalizeCustomFieldLabel(item.Label)
		kind := domain.NormalizeCustomFieldType(item.FieldType)
		expression := domain.NormalizeCustomFieldExpression(item.Expression)
		if err := domain.ValidateCustomFieldLabel(label); err != nil {
			return BoardImportResult{}, domain.Invalid("custom_fields", fmt.Sprintf("custom field %d: %v", i+1, err))
		}
		if err := domain.ValidateCustomFieldType(kind); err != nil {
			return BoardImportResult{}, domain.Invalid("custom_fields", fmt.Sprintf("custom field %q: %v", label, err))
		}
		if kind == domain.CustomFieldFormula {
			if err := domain.ValidateCustomFieldExpression(expression); err != nil {
				return BoardImportResult{}, domain.Invalid("custom_fields", fmt.Sprintf("custom field %q: %v", label, err))
			}
		} else {
			expression = ""
		}
		key := strings.ToLower(label)
		if seenFields[key] && !existingFieldLabels[key] {
			return BoardImportResult{}, domain.Invalid("custom_fields", fmt.Sprintf("duplicate custom field %q", label))
		}
		seenFields[key] = true
		if existingID, ok := fieldMap[key]; ok {
			if fieldTypes[key] != kind {
				return BoardImportResult{}, domain.Invalid("custom_fields", fmt.Sprintf("custom field %q already exists with a different type", label))
			}
			_ = existingID
			continue
		}
		id, err := s.ids.New()
		if err != nil {
			return BoardImportResult{}, fmt.Errorf("generate custom field id: %w", err)
		}
		position := item.Position
		if position <= 0 {
			position, _ = domain.AppendPosition(maxFieldPos)
		}
		if position > maxFieldPos {
			maxFieldPos = position
		}
		fieldMap[key] = id
		fieldTypes[key] = kind
		fieldsToCreate = append(fieldsToCreate, domain.BoardCustomField{
			ID: id, BoardID: boardID, Label: label, Type: kind, Expression: expression, Required: item.Required,
			Position: position, CreatedAt: now, UpdatedAt: now,
		})
	}

	allFields := append([]domain.BoardCustomField(nil), existingFields...)
	allFields = append(allFields, fieldsToCreate...)
	if err := validateFormulaFields(allFields); err != nil {
		return BoardImportResult{}, err
	}

	// Validate all cards and build the dependency map before touching the DB.
	cardByID := make(map[string]BoardExportCard, len(export.Cards))
	cardIDs := make(map[string]bool, len(export.Cards))
	for i, card := range export.Cards {
		if strings.TrimSpace(card.ID) == "" {
			return BoardImportResult{}, domain.Invalid("cards", fmt.Sprintf("card %d: id is required", i+1))
		}
		if cardIDs[card.ID] {
			return BoardImportResult{}, domain.Invalid("cards", fmt.Sprintf("duplicate card id %q", card.ID))
		}
		cardIDs[card.ID] = true
		cardByID[card.ID] = card
	}
	cardDepth := make(map[string]int, len(export.Cards))
	var depthOf func(id string, visiting map[string]bool) (int, error)
	depthOf = func(id string, visiting map[string]bool) (int, error) {
		if depth, ok := cardDepth[id]; ok {
			return depth, nil
		}
		if visiting[id] {
			return 0, domain.Invalid("cards", fmt.Sprintf("card %q has a parent cycle", id))
		}
		visiting[id] = true
		card, ok := cardByID[id]
		if !ok {
			return 0, domain.Invalid("cards", fmt.Sprintf("unknown card id %q", id))
		}
		depth := 1
		if card.ParentID != "" {
			if _, ok := cardByID[card.ParentID]; !ok {
				return 0, domain.Invalid("cards", fmt.Sprintf("card %q references unknown parent %q", id, card.ParentID))
			}
			parentDepth, err := depthOf(card.ParentID, visiting)
			if err != nil {
				return 0, err
			}
			depth = parentDepth + 1
			if depth > domain.MaxCardDepth {
				return 0, domain.Invalid("cards", fmt.Sprintf("card %q exceeds the maximum nesting depth of %d", id, domain.MaxCardDepth))
			}
		}
		delete(visiting, id)
		cardDepth[id] = depth
		return depth, nil
	}
	type preparedCard struct {
		source   BoardExportCard
		id       uuid.UUID
		card     domain.Card
		fieldIDs map[uuid.UUID]string
	}
	prepared := make([]preparedCard, 0, len(export.Cards))
	for _, source := range export.Cards {
		if _, err := depthOf(source.ID, map[string]bool{}); err != nil {
			return BoardImportResult{}, err
		}
		title := domain.NormalizeCardTitle(source.Title)
		if err := domain.ValidateCardTitle(title); err != nil {
			return BoardImportResult{}, domain.Invalid("cards", fmt.Sprintf("card %q: %v", source.ID, err))
		}
		if err := domain.ValidateCardDescription(source.Description); err != nil {
			return BoardImportResult{}, domain.Invalid("cards", fmt.Sprintf("card %q: %v", source.ID, err))
		}
		if err := domain.ValidateCardEstimate(source.Estimate); err != nil {
			return BoardImportResult{}, domain.Invalid("cards", fmt.Sprintf("card %q: %v", source.ID, err))
		}
		if err := domain.ValidateCardSchedule(source.StartAt, source.DueAt); err != nil {
			return BoardImportResult{}, domain.Invalid("cards", fmt.Sprintf("card %q: %v", source.ID, err))
		}
		if source.ParentID == "" {
			if strings.TrimSpace(source.Column) == "" {
				return BoardImportResult{}, domain.Invalid("cards", fmt.Sprintf("card %q: column is required for top-level cards", source.ID))
			}
			if _, ok := columnMap[strings.ToLower(strings.TrimSpace(source.Column))]; !ok {
				return BoardImportResult{}, domain.Invalid("cards", fmt.Sprintf("card %q references unknown column %q", source.ID, source.Column))
			}
		}
		if source.BlockedByCard != "" {
			if _, ok := cardByID[source.BlockedByCard]; !ok {
				return BoardImportResult{}, domain.Invalid("cards", fmt.Sprintf("card %q references unknown blocker %q", source.ID, source.BlockedByCard))
			}
			if source.BlockedByCard == source.ID {
				return BoardImportResult{}, domain.Invalid("cards", fmt.Sprintf("card %q cannot block itself", source.ID))
			}
		}
		for _, tagName := range source.Tags {
			key := strings.ToLower(domain.NormalizeTagName(tagName))
			if _, ok := tagMap[key]; !ok {
				return BoardImportResult{}, domain.Invalid("cards", fmt.Sprintf("card %q references unknown tag %q", source.ID, tagName))
			}
		}
		if len(source.Checklist) > MaxExportChecklistRows {
			return BoardImportResult{}, domain.Invalid("cards", fmt.Sprintf("card %q has too many checklist items", source.ID))
		}
		fieldIDs := make(map[uuid.UUID]string)
		for label, raw := range source.CustomFields {
			key := strings.ToLower(domain.NormalizeCustomFieldLabel(label))
			fieldID, ok := fieldMap[key]
			if !ok {
				return BoardImportResult{}, domain.Invalid("cards", fmt.Sprintf("card %q references unknown custom field %q", source.ID, label))
			}
			if fieldTypes[key] == domain.CustomFieldFormula {
				continue
			}
			value, err := domain.NormalizeCustomFieldValue(fieldTypes[key], raw)
			if err != nil {
				return BoardImportResult{}, domain.Invalid("cards", fmt.Sprintf("card %q custom field %q: %v", source.ID, label, err))
			}
			if value != "" {
				fieldIDs[fieldID] = value
			}
		}
		checklist := make([]domain.ChecklistItem, 0, len(source.Checklist))
		for i, item := range source.Checklist {
			text := domain.NormalizeChecklistText(item.Text)
			if err := domain.ValidateChecklistText(text); err != nil {
				return BoardImportResult{}, domain.Invalid("cards", fmt.Sprintf("card %q checklist %d: %v", source.ID, i+1, err))
			}
			checklist = append(checklist, domain.ChecklistItem{Text: text, Done: item.Done})
		}
		newID, err := s.ids.New()
		if err != nil {
			return BoardImportResult{}, fmt.Errorf("generate card id: %w", err)
		}
		prepared = append(prepared, preparedCard{
			source: source, id: newID,
			card: domain.Card{
				ID: newID, BoardID: boardID, Title: title, Description: source.Description,
				Position: source.Position, StartAt: source.StartAt, DueAt: source.DueAt,
				Estimate: source.Estimate, Done: source.Done, CreatedBy: actor.UserID,
				CreatedAt: now, UpdatedAt: now,
			},
			fieldIDs: fieldIDs,
		})
	}
	// Fill parent/column/assignee/blocker references after all IDs are known.
	newIDBySource := make(map[string]uuid.UUID, len(prepared))
	for _, item := range prepared {
		newIDBySource[item.source.ID] = item.id
	}
	for i := range prepared {
		item := &prepared[i]
		if item.source.ParentID != "" {
			parentID := newIDBySource[item.source.ParentID]
			item.card.ParentID = &parentID
		} else {
			columnID := columnMap[strings.ToLower(strings.TrimSpace(item.source.Column))]
			item.card.ColumnID = &columnID
		}
		if item.source.AssigneeEmail != "" {
			if userID, ok := emailToUser[strings.ToLower(strings.TrimSpace(item.source.AssigneeEmail))]; ok {
				item.card.AssigneeID = &userID
			}
		}
	}
	// Sort prepared cards by depth so parent rows are inserted before children.
	sort.SliceStable(prepared, func(i, j int) bool {
		return cardDepth[prepared[i].source.ID] < cardDepth[prepared[j].source.ID]
	})
	var result BoardImportResult
	result.Columns = len(columnsToCreate)
	result.Tags = len(tagsToCreate)
	result.CustomFields = len(fieldsToCreate)
	result.Cards = len(prepared)

	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if _, err := s.boards.LockBoard(txCtx, boardID); err != nil {
			return err
		}
		for _, column := range columnsToCreate {
			if err := s.columns.CreateColumn(txCtx, column); err != nil {
				return err
			}
		}
		for _, tag := range tagsToCreate {
			if err := s.tags.CreateTag(txCtx, tag); err != nil {
				return err
			}
		}
		for _, field := range fieldsToCreate {
			if err := s.customFields.CreateCustomField(txCtx, field); err != nil {
				return err
			}
		}
		for i := range prepared {
			item := &prepared[i]
			// Insert blocked_by in a second pass below to avoid FK order issues.
			if item.source.BlockedByCard != "" {
				item.card.BlockedByCardID = nil
			}
			if err := s.cards.CreateCard(txCtx, item.card); err != nil {
				return err
			}
			position := int64(0)
			for _, check := range item.source.Checklist {
				next, ok := domain.AppendPosition(position)
				if !ok {
					return fmt.Errorf("checklist position overflow")
				}
				position = next
				itemID, err := s.ids.New()
				if err != nil {
					return err
				}
				if err := s.checklists.CreateChecklistItem(txCtx, domain.ChecklistItem{
					ID: itemID, CardID: item.card.ID, Text: domain.NormalizeChecklistText(check.Text),
					Done: check.Done, Position: position, CreatedAt: now, UpdatedAt: now,
				}); err != nil {
					return err
				}
			}
			tagIDs := make([]uuid.UUID, 0, len(item.source.Tags))
			for _, name := range item.source.Tags {
				tagIDs = append(tagIDs, tagMap[strings.ToLower(domain.NormalizeTagName(name))])
			}
			if err := s.cardTags.ReplaceCardTags(txCtx, boardID, item.card.ID, tagIDs); err != nil {
				return err
			}
			for fieldID, value := range item.fieldIDs {
				if err := s.customFields.SetCardCustomFieldValue(txCtx, domain.CardCustomFieldValue{
					CardID: item.card.ID, FieldID: fieldID, Value: value, UpdatedAt: now,
				}); err != nil {
					return err
				}
			}
		}
		for i := range prepared {
			item := &prepared[i]
			if item.source.BlockedByCard == "" {
				continue
			}
			blockedID := newIDBySource[item.source.BlockedByCard]
			updated, err := s.cards.UpdateCard(txCtx, func() domain.Card {
				card := item.card
				card.BlockedByCardID = &blockedID
				return card
			}())
			if err != nil {
				return err
			}
			_ = updated
		}
		return s.boards.BumpVersion(txCtx, boardID, now)
	})
	if err != nil {
		return BoardImportResult{}, err
	}
	s.publishAfterCommit(ctx, actor, boardID, EventBoardUpdated, map[string]any{
		"imported_cards": result.Cards,
	})
	return result, nil
}

func exportHasCardFields(export BoardExport) bool {
	for _, card := range export.Cards {
		if len(card.CustomFields) > 0 {
			return true
		}
	}
	return false
}
