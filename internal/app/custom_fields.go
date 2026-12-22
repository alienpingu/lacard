package app

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

// CreateCustomField adds a board-level custom field definition.
func (s *ContentService) CreateCustomField(ctx context.Context, actor Identity, boardID uuid.UUID, label, fieldType string, required bool) (domain.BoardCustomField, error) {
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
		ID: id, BoardID: boardID, Label: label, Type: kind, Required: required,
		Position: position, CreatedAt: now, UpdatedAt: now,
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
func (s *ContentService) UpdateCustomField(ctx context.Context, actor Identity, fieldID uuid.UUID, label, fieldType *string, required *bool) (domain.BoardCustomField, error) {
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
	}
	if required != nil {
		field.Required = *required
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
