package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

// CreateCardTemplate inserts a template and its JSON payload.
func (s *Store) CreateCardTemplate(ctx context.Context, template domain.CardTemplate) error {
	payload, err := json.Marshal(template.Payload)
	if err != nil {
		return fmt.Errorf("encode template payload: %w", err)
	}

	_, err = s.q(ctx).Exec(ctx, `
		INSERT INTO card_templates (id, board_id, name, payload, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, template.ID, template.BoardID, template.Name, payload, template.CreatedBy, template.CreatedAt, template.UpdatedAt)
	return writeError(err)
}

// ListCardTemplates returns a board's templates ordered by name.
func (s *Store) ListCardTemplates(ctx context.Context, boardID uuid.UUID) ([]domain.CardTemplate, error) {
	rows, err := s.q(ctx).Query(ctx, `
		SELECT id, board_id, name, payload, created_by, created_at, updated_at
		FROM card_templates
		WHERE board_id = $1
		ORDER BY lower(name), id
	`, boardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var templates []domain.CardTemplate
	for rows.Next() {
		template, err := scanCardTemplate(rows)
		if err != nil {
			return nil, err
		}
		templates = append(templates, template)
	}
	return templates, rows.Err()
}

// CardTemplateByID loads one template.
func (s *Store) CardTemplateByID(ctx context.Context, id uuid.UUID) (domain.CardTemplate, error) {
	row := s.q(ctx).QueryRow(ctx, `
		SELECT id, board_id, name, payload, created_by, created_at, updated_at
		FROM card_templates
		WHERE id = $1
	`, id)
	template, err := scanCardTemplate(row)
	if err != nil {
		return domain.CardTemplate{}, readError(err)
	}
	return template, nil
}

// DeleteCardTemplate removes a template.
func (s *Store) DeleteCardTemplate(ctx context.Context, id uuid.UUID) error {
	_, err := s.q(ctx).Exec(ctx, `DELETE FROM card_templates WHERE id = $1`, id)
	return writeError(err)
}

type cardTemplateRow interface {
	Scan(dest ...any) error
}

func scanCardTemplate(row cardTemplateRow) (domain.CardTemplate, error) {
	var (
		template domain.CardTemplate
		payload  []byte
	)
	if err := row.Scan(
		&template.ID, &template.BoardID, &template.Name, &payload,
		&template.CreatedBy, &template.CreatedAt, &template.UpdatedAt,
	); err != nil {
		return domain.CardTemplate{}, err
	}
	if err := json.Unmarshal(payload, &template.Payload); err != nil {
		return domain.CardTemplate{}, fmt.Errorf("decode template payload: %w", err)
	}
	return template, nil
}
