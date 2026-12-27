package postgres

import (
	"context"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

// CustomFieldsByBoard returns a board's custom field definitions in display order.
func (s *Store) CustomFieldsByBoard(ctx context.Context, boardID uuid.UUID) ([]domain.BoardCustomField, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT id, board_id, label, field_type, expression, required, position, created_at, updated_at
		FROM board_custom_fields
		WHERE board_id = $1
		ORDER BY position, created_at, id
	`, boardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var fields []domain.BoardCustomField
	for rows.Next() {
		var (
			field     domain.BoardCustomField
			fieldType string
		)
		if err := rows.Scan(
			&field.ID, &field.BoardID, &field.Label, &fieldType, &field.Expression, &field.Required,
			&field.Position, &field.CreatedAt, &field.UpdatedAt,
		); err != nil {
			return nil, err
		}
		field.Type = domain.CustomFieldType(fieldType)
		fields = append(fields, field)
	}
	return fields, rows.Err()
}

// CustomFieldByID loads one custom field definition.
func (s *Store) CustomFieldByID(ctx context.Context, id uuid.UUID) (domain.BoardCustomField, error) {
	var (
		field     domain.BoardCustomField
		fieldType string
	)
	err := s.q(ctx).QueryRow(ctx, `
		SELECT id, board_id, label, field_type, expression, required, position, created_at, updated_at
		FROM board_custom_fields WHERE id = $1
	`, id).Scan(
		&field.ID, &field.BoardID, &field.Label, &fieldType, &field.Expression, &field.Required,
		&field.Position, &field.CreatedAt, &field.UpdatedAt,
	)
	if err != nil {
		return domain.BoardCustomField{}, readError(err)
	}
	field.Type = domain.CustomFieldType(fieldType)
	return field, nil
}

// CreateCustomField inserts a custom field definition.
func (s *Store) CreateCustomField(ctx context.Context, field domain.BoardCustomField) error {
	_, err := s.q(ctx).Exec(ctx, `
		INSERT INTO board_custom_fields
			(id, board_id, label, field_type, expression, required, position, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, field.ID, field.BoardID, field.Label, string(field.Type), field.Expression, field.Required,
		field.Position, field.CreatedAt, field.UpdatedAt)
	return writeError(err)
}

// UpdateCustomField updates a custom field definition.
func (s *Store) UpdateCustomField(ctx context.Context, field domain.BoardCustomField) (domain.BoardCustomField, error) {
	var (
		updated   domain.BoardCustomField
		fieldType string
	)
	err := s.q(ctx).QueryRow(ctx, `
		UPDATE board_custom_fields
		SET label = $2, field_type = $3, expression = $4, required = $5, position = $6, updated_at = $7
		WHERE id = $1
		RETURNING id, board_id, label, field_type, expression, required, position, created_at, updated_at
	`, field.ID, field.Label, string(field.Type), field.Expression, field.Required, field.Position, field.UpdatedAt).Scan(
		&updated.ID, &updated.BoardID, &updated.Label, &fieldType, &updated.Expression, &updated.Required,
		&updated.Position, &updated.CreatedAt, &updated.UpdatedAt,
	)
	if err != nil {
		return domain.BoardCustomField{}, readError(err)
	}
	updated.Type = domain.CustomFieldType(fieldType)
	return updated, nil
}

// DeleteCustomField removes a custom field definition and its values.
func (s *Store) DeleteCustomField(ctx context.Context, id uuid.UUID) error {
	tag, err := s.q(ctx).Exec(ctx, `DELETE FROM board_custom_fields WHERE id = $1`, id)
	if err != nil {
		return writeError(err)
	}
	return requireAffected(tag)
}

// MaxCustomFieldPosition returns the largest custom field position on a board.
func (s *Store) MaxCustomFieldPosition(ctx context.Context, boardID uuid.UUID) (int64, error) {
	var position int64
	err := s.q(ctx).QueryRow(ctx, `
		SELECT COALESCE(MAX(position), 0) FROM board_custom_fields WHERE board_id = $1
	`, boardID).Scan(&position)
	return position, err
}

// CardCustomFieldValuesByBoard returns all custom field values for cards on a board.
func (s *Store) CardCustomFieldValuesByBoard(ctx context.Context, boardID uuid.UUID) ([]domain.CardCustomFieldValue, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT v.card_id, v.field_id, v.value, v.updated_at
		FROM card_custom_field_values v
		JOIN cards c ON c.id = v.card_id
		JOIN board_custom_fields f ON f.id = v.field_id
		WHERE c.board_id = $1 AND f.board_id = $1
		ORDER BY v.card_id, v.field_id
	`, boardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var values []domain.CardCustomFieldValue
	for rows.Next() {
		var value domain.CardCustomFieldValue
		if err := rows.Scan(&value.CardID, &value.FieldID, &value.Value, &value.UpdatedAt); err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	return values, rows.Err()
}

// CardCustomFieldValuesByCard returns all custom field values for one card.
func (s *Store) CardCustomFieldValuesByCard(ctx context.Context, cardID uuid.UUID) ([]domain.CardCustomFieldValue, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT v.card_id, v.field_id, v.value, v.updated_at
		FROM card_custom_field_values v
		JOIN board_custom_fields f ON f.id = v.field_id
		JOIN cards c ON c.id = v.card_id AND c.board_id = f.board_id
		WHERE v.card_id = $1
		ORDER BY v.field_id
	`, cardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var values []domain.CardCustomFieldValue
	for rows.Next() {
		var value domain.CardCustomFieldValue
		if err := rows.Scan(&value.CardID, &value.FieldID, &value.Value, &value.UpdatedAt); err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	return values, rows.Err()
}

// SetCardCustomFieldValue upserts one card value.
func (s *Store) SetCardCustomFieldValue(ctx context.Context, value domain.CardCustomFieldValue) error {
	_, err := s.q(ctx).Exec(ctx, `
		INSERT INTO card_custom_field_values (card_id, field_id, value, updated_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (card_id, field_id) DO UPDATE SET
			value = EXCLUDED.value,
			updated_at = EXCLUDED.updated_at
	`, value.CardID, value.FieldID, value.Value, value.UpdatedAt)
	return writeError(err)
}

// DeleteCardCustomFieldValue clears one card value.
func (s *Store) DeleteCardCustomFieldValue(ctx context.Context, cardID, fieldID uuid.UUID) error {
	_, err := s.q(ctx).Exec(ctx, `
		DELETE FROM card_custom_field_values WHERE card_id = $1 AND field_id = $2
	`, cardID, fieldID)
	return writeError(err)
}
