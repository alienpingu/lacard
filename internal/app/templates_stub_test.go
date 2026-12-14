package app

import (
	"context"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

// cloneTemplates is a no-op template store for the clone fixtures.
type cloneTemplates struct{}

func (cloneTemplates) CreateCardTemplate(context.Context, domain.CardTemplate) error {
	return nil
}

func (cloneTemplates) ListCardTemplates(context.Context, uuid.UUID) ([]domain.CardTemplate, error) {
	return nil, nil
}

func (cloneTemplates) CardTemplateByID(context.Context, uuid.UUID) (domain.CardTemplate, error) {
	return domain.CardTemplate{}, domain.ErrNotFound
}

func (cloneTemplates) DeleteCardTemplate(context.Context, uuid.UUID) error {
	return nil
}
