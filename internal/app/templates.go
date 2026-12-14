package app

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

// CardTemplateRepository stores reusable card blueprints.
type CardTemplateRepository interface {
	CreateCardTemplate(ctx context.Context, template domain.CardTemplate) error
	ListCardTemplates(ctx context.Context, boardID uuid.UUID) ([]domain.CardTemplate, error)
	CardTemplateByID(ctx context.Context, id uuid.UUID) (domain.CardTemplate, error)
	DeleteCardTemplate(ctx context.Context, id uuid.UUID) error
}

// InstantiateTemplateCommand places a template as a top-level card or a
// sub-card, mirroring the create-card rules.
type InstantiateTemplateCommand struct {
	ColumnID *uuid.UUID
	ParentID *uuid.UUID
}

// SaveCardTemplate snapshots a card and its subtree as a board template.
func (s *ContentService) SaveCardTemplate(ctx context.Context, actor Identity, cardID uuid.UUID, name string) (domain.CardTemplate, error) {
	card, err := s.cards.CardByID(ctx, cardID)
	if err != nil {
		return domain.CardTemplate{}, err
	}
	if _, err := s.access.Writer(ctx, actor, card.BoardID); err != nil {
		return domain.CardTemplate{}, err
	}

	name = domain.NormalizeCardTemplateName(name)
	if err := domain.ValidateCardTemplateName(name); err != nil {
		return domain.CardTemplate{}, err
	}

	node, err := s.loadCloneNode(ctx, card, true)
	if err != nil {
		return domain.CardTemplate{}, err
	}
	tagNames, err := s.tagNames(ctx, card.BoardID)
	if err != nil {
		return domain.CardTemplate{}, err
	}

	id, err := s.ids.New()
	if err != nil {
		return domain.CardTemplate{}, err
	}
	now := s.clock.Now()
	template := domain.CardTemplate{
		ID:        id,
		BoardID:   card.BoardID,
		Name:      name,
		Payload:   templateNode(node, tagNames),
		CreatedBy: actor.UserID,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.templates.CreateCardTemplate(ctx, template); err != nil {
		return domain.CardTemplate{}, err
	}
	return template, nil
}

// ListCardTemplates returns every template on a board.
func (s *ContentService) ListCardTemplates(ctx context.Context, actor Identity, boardID uuid.UUID) ([]domain.CardTemplate, error) {
	if _, err := s.access.Reader(ctx, actor, boardID); err != nil {
		return nil, err
	}
	return s.templates.ListCardTemplates(ctx, boardID)
}

// DeleteCardTemplate removes a template.
func (s *ContentService) DeleteCardTemplate(ctx context.Context, actor Identity, templateID uuid.UUID) error {
	template, err := s.templates.CardTemplateByID(ctx, templateID)
	if err != nil {
		return err
	}
	if _, err := s.access.Writer(ctx, actor, template.BoardID); err != nil {
		return err
	}
	return s.templates.DeleteCardTemplate(ctx, templateID)
}

// InstantiateCardTemplate creates a card tree from a template.
func (s *ContentService) InstantiateCardTemplate(ctx context.Context, actor Identity, templateID uuid.UUID, cmd InstantiateTemplateCommand) (CardView, error) {
	template, err := s.templates.CardTemplateByID(ctx, templateID)
	if err != nil {
		return CardView{}, err
	}
	if _, err := s.access.Writer(ctx, actor, template.BoardID); err != nil {
		return CardView{}, err
	}
	if (cmd.ColumnID == nil) == (cmd.ParentID == nil) {
		return CardView{}, domain.Invalid("target", "provide exactly one of column_id or parent_id")
	}

	tags, err := s.tagNames(ctx, template.BoardID)
	if err != nil {
		return CardView{}, err
	}
	tagIDs := make(map[string]uuid.UUID, len(tags))
	for id, name := range tags {
		tagIDs[strings.ToLower(name)] = id
	}

	card, err := s.instantiateTemplateNode(ctx, actor, template.BoardID, template.Payload, cmd.ColumnID, cmd.ParentID, tagIDs)
	if err != nil {
		return CardView{}, err
	}
	return s.GetCard(ctx, actor, card.ID)
}

func (s *ContentService) instantiateTemplateNode(
	ctx context.Context,
	actor Identity,
	boardID uuid.UUID,
	node domain.CardTemplateNode,
	columnID, parentID *uuid.UUID,
	tagIDs map[string]uuid.UUID,
) (domain.Card, error) {
	ids := make([]uuid.UUID, 0, len(node.TagNames))
	for _, name := range node.TagNames {
		if id, ok := tagIDs[strings.ToLower(name)]; ok {
			ids = append(ids, id)
		}
	}

	view, err := s.CreateCard(ctx, actor, boardID, CreateCardCommand{
		ColumnID:    columnID,
		ParentID:    parentID,
		Title:       node.Title,
		Description: node.Description,
		Estimate:    node.Estimate,
		TagIDs:      ids,
	})
	if err != nil {
		return domain.Card{}, err
	}

	for _, text := range node.Checklist {
		if _, err := s.AddChecklistItem(ctx, actor, view.Card.ID, text); err != nil {
			return domain.Card{}, err
		}
	}

	childParent := view.Card.ID
	for _, child := range node.Children {
		if _, err := s.instantiateTemplateNode(ctx, actor, boardID, child, nil, &childParent, tagIDs); err != nil {
			return domain.Card{}, err
		}
	}
	return view.Card, nil
}

// tagNames maps board tag ids to their names.
func (s *ContentService) tagNames(ctx context.Context, boardID uuid.UUID) (map[uuid.UUID]string, error) {
	tags, err := s.tags.TagsByBoard(ctx, boardID)
	if err != nil {
		return nil, err
	}
	names := make(map[uuid.UUID]string, len(tags))
	for _, tag := range tags {
		names[tag.ID] = tag.Name
	}
	return names, nil
}

func templateNode(node *cloneNode, tagNames map[uuid.UUID]string) domain.CardTemplateNode {
	out := domain.CardTemplateNode{
		Title:       node.source.Title,
		Description: node.source.Description,
		Estimate:    node.source.Estimate,
	}
	for _, id := range node.tagIDs {
		if name, ok := tagNames[id]; ok {
			out.TagNames = append(out.TagNames, name)
		}
	}
	for _, item := range node.checklist {
		out.Checklist = append(out.Checklist, item.Text)
	}
	for _, child := range node.children {
		out.Children = append(out.Children, templateNode(child, tagNames))
	}
	return out
}
