package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/alienpingu/lacard/internal/app"
	"github.com/alienpingu/lacard/internal/domain"
)

type saveCardTemplateInput struct {
	CardID string `path:"cardID" format:"uuid"`
	Body   struct {
		Name string `json:"name" minLength:"1" maxLength:"80" doc:"Template name"`
	}
}

type templatePathInput struct {
	TemplateID string `path:"templateID" format:"uuid"`
}

type instantiateTemplateInput struct {
	TemplateID string `path:"templateID" format:"uuid"`
	Body       struct {
		ColumnID string `json:"column_id,omitempty" format:"uuid" doc:"Destination column for a top-level card"`
		ParentID string `json:"parent_id,omitempty" format:"uuid" doc:"Destination parent for a sub-card"`
	}
}

type templateNodeDTO struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Estimate    *float64          `json:"estimate,omitempty"`
	TagNames    []string          `json:"tag_names,omitempty"`
	Checklist   []string          `json:"checklist,omitempty"`
	Children    []templateNodeDTO `json:"children,omitempty"`
}

type cardTemplateDTO struct {
	ID        string          `json:"id"`
	BoardID   string          `json:"board_id"`
	Name      string          `json:"name"`
	Payload   templateNodeDTO `json:"payload"`
	CreatedBy string          `json:"created_by"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

type cardTemplateOutput struct {
	Body cardTemplateDTO
}

type cardTemplateListOutput struct {
	Body struct {
		Items []cardTemplateDTO `json:"items"`
	}
}

func newCardTemplateDTO(template domain.CardTemplate) cardTemplateDTO {
	return cardTemplateDTO{
		ID:        template.ID.String(),
		BoardID:   template.BoardID.String(),
		Name:      template.Name,
		Payload:   newTemplateNodeDTO(template.Payload),
		CreatedBy: template.CreatedBy.String(),
		CreatedAt: template.CreatedAt.UTC(),
		UpdatedAt: template.UpdatedAt.UTC(),
	}
}

func newTemplateNodeDTO(node domain.CardTemplateNode) templateNodeDTO {
	out := templateNodeDTO{
		Title:       node.Title,
		Description: node.Description,
		Estimate:    node.Estimate,
		TagNames:    node.TagNames,
		Checklist:   node.Checklist,
	}
	for _, child := range node.Children {
		out.Children = append(out.Children, newTemplateNodeDTO(child))
	}
	return out
}

func registerCardTemplateRoutes(api huma.API, deps Deps) {
	huma.Register(api, huma.Operation{
		OperationID:   "card-templates-save",
		Method:        http.MethodPost,
		Path:          "/v1/cards/{cardID}/templates",
		Summary:       "Save a card as a template",
		Description:   "Snapshots the card, its checklist, tags, estimate, and sub-cards.",
		Tags:          []string{"Templates"},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *saveCardTemplateInput) (*cardTemplateOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		cardID, err := parseUUID(in.CardID)
		if err != nil {
			return nil, err
		}
		template, err := deps.Content.SaveCardTemplate(ctx, identity, cardID, in.Body.Name)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &cardTemplateOutput{Body: newCardTemplateDTO(template)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "card-templates-list",
		Method:      http.MethodGet,
		Path:        "/v1/boards/{boardID}/templates",
		Summary:     "List card templates",
		Tags:        []string{"Templates"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *boardPathInput) (*cardTemplateListOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		boardID, err := parseUUID(in.BoardID)
		if err != nil {
			return nil, err
		}
		templates, err := deps.Content.ListCardTemplates(ctx, identity, boardID)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		out := &cardTemplateListOutput{}
		out.Body.Items = make([]cardTemplateDTO, 0, len(templates))
		for _, template := range templates {
			out.Body.Items = append(out.Body.Items, newCardTemplateDTO(template))
		}
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "card-templates-delete",
		Method:        http.MethodDelete,
		Path:          "/v1/templates/{templateID}",
		Summary:       "Delete a card template",
		Tags:          []string{"Templates"},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *templatePathInput) (*emptyOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		templateID, err := parseUUID(in.TemplateID)
		if err != nil {
			return nil, err
		}
		if err := deps.Content.DeleteCardTemplate(ctx, identity, templateID); err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &emptyOutput{}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "card-templates-instantiate",
		Method:        http.MethodPost,
		Path:          "/v1/templates/{templateID}/cards",
		Summary:       "Create a card from a template",
		Description:   "Creates the template card tree in a column or under a parent card.",
		Tags:          []string{"Templates"},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *instantiateTemplateInput) (*cardOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		templateID, err := parseUUID(in.TemplateID)
		if err != nil {
			return nil, err
		}
		columnID, err := parseQueryUUID(in.Body.ColumnID)
		if err != nil {
			return nil, err
		}
		parentID, err := parseQueryUUID(in.Body.ParentID)
		if err != nil {
			return nil, err
		}
		view, err := deps.Content.InstantiateCardTemplate(ctx, identity, templateID, app.InstantiateTemplateCommand{
			ColumnID: columnID,
			ParentID: parentID,
		})
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &cardOutput{Body: newCardViewDTO(&view)}, nil
	})
}
