package app

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

// CreateCustomField adds a board-level custom field definition.
func (s *ContentService) CreateCustomField(ctx context.Context, actor Identity, boardID uuid.UUID, label, fieldType string, required bool, expression string) (domain.BoardCustomField, error) {
	if _, err := s.writer(ctx, actor, boardID); err != nil {
		return domain.BoardCustomField{}, err
	}
	if s.customFields == nil {
		return domain.BoardCustomField{}, domain.Invalid("custom_fields", "custom fields are not available")
	}
	label = domain.NormalizeCustomFieldLabel(label)
	kind := domain.NormalizeCustomFieldType(fieldType)
	if err := domain.ValidateCustomFieldLabel(label); err != nil {
		return domain.BoardCustomField{}, err
	}
	if err := domain.ValidateCustomFieldType(kind); err != nil {
		return domain.BoardCustomField{}, err
	}
	expression = domain.NormalizeCustomFieldExpression(expression)
	if kind == domain.CustomFieldFormula {
		if err := domain.ValidateCustomFieldExpression(expression); err != nil {
			return domain.BoardCustomField{}, err
		}
	} else {
		expression = ""
	}
	existing, err := s.customFields.CustomFieldsByBoard(ctx, boardID)
	if err != nil {
		return domain.BoardCustomField{}, err
	}
	max, err := s.customFields.MaxCustomFieldPosition(ctx, boardID)
	if err != nil {
		return domain.BoardCustomField{}, err
	}
	position, ok := domain.AppendPosition(max)
	if !ok {
		return domain.BoardCustomField{}, fmt.Errorf("custom field position overflow")
	}
	id, err := s.ids.New()
	if err != nil {
		return domain.BoardCustomField{}, fmt.Errorf("generate custom field id: %w", err)
	}
	now := s.clock.Now()
	field := domain.BoardCustomField{
		ID: id, BoardID: boardID, Label: label, Type: kind, Expression: expression, Required: required,
		Position: position, CreatedAt: now, UpdatedAt: now,
	}
	if err := validateFormulaFields(append(existing, field)); err != nil {
		return domain.BoardCustomField{}, err
	}
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if _, err := s.boards.LockBoard(txCtx, boardID); err != nil {
			return err
		}
		if err := s.customFields.CreateCustomField(txCtx, field); err != nil {
			return err
		}
		return s.boards.BumpVersion(txCtx, boardID, now)
	})
	if err != nil {
		return domain.BoardCustomField{}, err
	}
	s.publishAfterCommit(ctx, actor, boardID, EventCustomFieldCreated, map[string]any{"field_id": field.ID.String()})
	return field, nil
}

// UpdateCustomField renames or changes type/required of a custom field.
func (s *ContentService) UpdateCustomField(ctx context.Context, actor Identity, fieldID uuid.UUID, label, fieldType *string, required *bool, expression *string) (domain.BoardCustomField, error) {
	field, err := s.customFields.CustomFieldByID(ctx, fieldID)
	if err != nil {
		return domain.BoardCustomField{}, err
	}
	if _, err := s.writer(ctx, actor, field.BoardID); err != nil {
		return domain.BoardCustomField{}, err
	}
	if label != nil {
		value := domain.NormalizeCustomFieldLabel(*label)
		if err := domain.ValidateCustomFieldLabel(value); err != nil {
			return domain.BoardCustomField{}, err
		}
		field.Label = value
	}
	if fieldType != nil {
		kind := domain.NormalizeCustomFieldType(*fieldType)
		if err := domain.ValidateCustomFieldType(kind); err != nil {
			return domain.BoardCustomField{}, err
		}
		if kind == domain.CustomFieldNumber && field.Type != kind {
			values, err := s.customFields.CardCustomFieldValuesByBoard(ctx, field.BoardID)
			if err != nil {
				return domain.BoardCustomField{}, err
			}
			for _, value := range values {
				if value.FieldID != field.ID {
					continue
				}
				if _, err := domain.NormalizeCustomFieldValue(kind, value.Value); err != nil {
					return domain.BoardCustomField{}, domain.Invalid("field_type", "existing values are not valid numbers for this field")
				}
			}
		}
		field.Type = kind
		if kind != domain.CustomFieldFormula {
			field.Expression = ""
		}
	}
	if expression != nil {
		field.Expression = domain.NormalizeCustomFieldExpression(*expression)
	}
	if field.Type == domain.CustomFieldFormula {
		if err := domain.ValidateCustomFieldExpression(field.Expression); err != nil {
			return domain.BoardCustomField{}, err
		}
	}
	if required != nil {
		field.Required = *required
	}
	fields, err := s.customFields.CustomFieldsByBoard(ctx, field.BoardID)
	if err != nil {
		return domain.BoardCustomField{}, err
	}
	for i := range fields {
		if fields[i].ID == field.ID {
			fields[i] = field
		}
	}
	if err := validateFormulaFields(fields); err != nil {
		return domain.BoardCustomField{}, err
	}
	now := s.clock.Now()
	field.UpdatedAt = now
	var updated domain.BoardCustomField
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if _, err := s.boards.LockBoard(txCtx, field.BoardID); err != nil {
			return err
		}
		var err error
		updated, err = s.customFields.UpdateCustomField(txCtx, field)
		if err != nil {
			return err
		}
		return s.boards.BumpVersion(txCtx, field.BoardID, now)
	})
	if err != nil {
		return domain.BoardCustomField{}, err
	}
	s.publishAfterCommit(ctx, actor, field.BoardID, EventCustomFieldUpdated, map[string]any{"field_id": field.ID.String()})
	return updated, nil
}

// DeleteCustomField removes a definition and all its card values.
func (s *ContentService) DeleteCustomField(ctx context.Context, actor Identity, fieldID uuid.UUID) error {
	field, err := s.customFields.CustomFieldByID(ctx, fieldID)
	if err != nil {
		return err
	}
	if _, err := s.writer(ctx, actor, field.BoardID); err != nil {
		return err
	}
	fields, err := s.customFields.CustomFieldsByBoard(ctx, field.BoardID)
	if err != nil {
		return err
	}
	remaining := make([]domain.BoardCustomField, 0, len(fields))
	for _, item := range fields {
		if item.ID != field.ID {
			remaining = append(remaining, item)
		}
	}
	if err := validateFormulaFields(remaining); err != nil {
		return domain.Invalid("field", fmt.Sprintf("cannot delete field referenced by a formula: %v", err))
	}
	now := s.clock.Now()
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if _, err := s.boards.LockBoard(txCtx, field.BoardID); err != nil {
			return err
		}
		if err := s.customFields.DeleteCustomField(txCtx, field.ID); err != nil {
			return err
		}
		return s.boards.BumpVersion(txCtx, field.BoardID, now)
	})
	if err != nil {
		return err
	}
	s.publishAfterCommit(ctx, actor, field.BoardID, EventCustomFieldDeleted, map[string]any{"field_id": field.ID.String()})
	return nil
}

// SetCardCustomFieldValue sets or clears one card's value for a board field.
func (s *ContentService) SetCardCustomFieldValue(ctx context.Context, actor Identity, cardID, fieldID uuid.UUID, raw string) (string, error) {
	card, err := s.cards.CardByID(ctx, cardID)
	if err != nil {
		return "", err
	}
	if _, err := s.writer(ctx, actor, card.BoardID); err != nil {
		return "", err
	}
	if s.customFields == nil {
		return "", domain.Invalid("custom_fields", "custom fields are not available")
	}
	field, err := s.customFields.CustomFieldByID(ctx, fieldID)
	if err != nil {
		return "", err
	}
	if field.BoardID != card.BoardID {
		return "", domain.Invalid("field_id", "custom field does not belong to this board")
	}
	if field.Type == domain.CustomFieldFormula {
		return "", domain.Invalid("value", "formula fields are calculated")
	}
	now := s.clock.Now()
	var value string
	if len(raw) == 0 || len(domain.NormalizeCustomFieldLabel(raw)) == 0 {
		value = ""
	} else {
		value, err = domain.NormalizeCustomFieldValue(field.Type, raw)
		if err != nil {
			return "", err
		}
	}
	err = s.tx.WithinTx(ctx, func(txCtx context.Context) error {
		if _, err := s.boards.LockBoard(txCtx, card.BoardID); err != nil {
			return err
		}
		var err error
		if value == "" {
			err = s.customFields.DeleteCardCustomFieldValue(txCtx, card.ID, field.ID)
		} else {
			err = s.customFields.SetCardCustomFieldValue(txCtx, domain.CardCustomFieldValue{
				CardID: card.ID, FieldID: field.ID, Value: value, UpdatedAt: now,
			})
		}
		if err != nil {
			return err
		}
		return s.boards.BumpVersion(txCtx, card.BoardID, now)
	})
	if err != nil {
		return "", err
	}
	s.publishAfterCommit(ctx, actor, card.BoardID, EventCardCustomFieldsUpdated, map[string]any{
		"card_id": card.ID.String(), "field_id": field.ID.String(),
	})
	return value, nil
}

func validateFormulaFields(fields []domain.BoardCustomField) error {
	byLabel := make(map[string]domain.BoardCustomField, len(fields))
	for _, field := range fields {
		byLabel[strings.ToLower(field.Label)] = field
	}
	refs := make(map[string][]string)
	for _, field := range fields {
		if field.Type != domain.CustomFieldFormula {
			continue
		}
		if err := domain.ValidateCustomFieldExpression(field.Expression); err != nil {
			return domain.Invalid("expression", fmt.Sprintf("field %q: %v", field.Label, err))
		}
		exprRefs, err := domain.FormulaReferences(field.Expression)
		if err != nil {
			return domain.Invalid("expression", fmt.Sprintf("field %q: %v", field.Label, err))
		}
		self := strings.ToLower(field.Label)
		for _, ref := range exprRefs {
			key := strings.ToLower(ref)
			if key == self {
				return domain.Invalid("expression", fmt.Sprintf("field %q cannot reference itself", field.Label))
			}
			if _, ok := byLabel[key]; !ok {
				return domain.Invalid("expression", fmt.Sprintf("field %q references unknown field %q", field.Label, ref))
			}
		}
		refs[self] = make([]string, 0, len(exprRefs))
		for _, ref := range exprRefs {
			refs[self] = append(refs[self], strings.ToLower(ref))
		}
	}
	state := make(map[string]int)
	var visit func(string) error
	visit = func(label string) error {
		switch state[label] {
		case 1:
			return domain.Invalid("expression", fmt.Sprintf("formula fields contain a cycle involving %q", byLabel[label].Label))
		case 2:
			return nil
		}
		state[label] = 1
		for _, next := range refs[label] {
			if err := visit(next); err != nil {
				return err
			}
		}
		state[label] = 2
		return nil
	}
	for label := range refs {
		if err := visit(label); err != nil {
			return err
		}
	}
	return nil
}

func applyFormulaValues(fields []domain.BoardCustomField, values map[uuid.UUID]map[uuid.UUID]string, cardIDs []uuid.UUID) {
	formulas := make([]domain.BoardCustomField, 0)
	byLabel := make(map[string]domain.BoardCustomField, len(fields))
	for _, field := range fields {
		byLabel[strings.ToLower(field.Label)] = field
		if field.Type == domain.CustomFieldFormula {
			formulas = append(formulas, field)
		}
	}
	if len(formulas) == 0 {
		return
	}
	for _, cardID := range cardIDs {
		cardValues := values[cardID]
		if cardValues == nil {
			cardValues = make(map[uuid.UUID]string)
		}
		memo := make(map[uuid.UUID]float64)
		done := make(map[uuid.UUID]bool)
		failed := make(map[uuid.UUID]bool)
		var evaluate func(domain.BoardCustomField) (float64, bool)
		evaluate = func(field domain.BoardCustomField) (float64, bool) {
			if done[field.ID] {
				return memo[field.ID], true
			}
			if failed[field.ID] || field.Type != domain.CustomFieldFormula {
				return 0, false
			}
			value, ok := domain.EvaluateCustomFieldExpression(field.Expression, func(label string) (float64, bool) {
				ref, exists := byLabel[strings.ToLower(strings.TrimSpace(label))]
				if !exists {
					return 0, false
				}
				if ref.Type == domain.CustomFieldFormula {
					return evaluate(ref)
				}
				raw := strings.TrimSpace(cardValues[ref.ID])
				if raw == "" {
					return 0, false
				}
				number, err := strconv.ParseFloat(raw, 64)
				if err != nil || math.IsNaN(number) || math.IsInf(number, 0) {
					return 0, false
				}
				return number, true
			})
			if !ok {
				failed[field.ID] = true
				return 0, false
			}
			memo[field.ID] = value
			done[field.ID] = true
			return value, true
		}
		for _, field := range formulas {
			if value, ok := evaluate(field); ok {
				cardValues[field.ID] = domain.FormatFormulaValue(value)
			}
		}
		values[cardID] = cardValues
	}
}
