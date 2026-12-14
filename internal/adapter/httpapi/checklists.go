package httpapi

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

type checklistCardInput struct {
	CardID string `path:"cardID" format:"uuid"`
}

type checklistItemPathInput struct {
	ItemID string `path:"itemID" format:"uuid"`
}

type checklistListOutput struct {
	Body struct {
		Items []checklistItemDTO `json:"items"`
	}
}

type checklistItemOutput struct {
	Body checklistItemDTO
}

type createChecklistInput struct {
	CardID string `path:"cardID" format:"uuid"`
	Body   struct {
		Text string `json:"text" minLength:"1" maxLength:"500"`
	}
}

type updateChecklistInput struct {
	ItemID string `path:"itemID" format:"uuid"`
	Body   struct {
		Text *string `json:"text,omitempty" minLength:"1" maxLength:"500"`
		Done *bool   `json:"done,omitempty"`
	}
}

func registerChecklistRoutes(api huma.API, deps Deps) {
	huma.Register(api, huma.Operation{
		OperationID: "checklist-list",
		Method:      http.MethodGet,
		Path:        "/v1/cards/{cardID}/checklist",
		Summary:     "List checklist items",
		Tags:        []string{"Checklists"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *checklistCardInput) (*checklistListOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		cardID, err := parseUUID(in.CardID)
		if err != nil {
			return nil, err
		}

		items, err := deps.Content.ListChecklist(ctx, identity, cardID)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		out := &checklistListOutput{}
		out.Body.Items = make([]checklistItemDTO, 0, len(items))
		for _, item := range items {
			out.Body.Items = append(out.Body.Items, newChecklistItemDTO(item))
		}
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "checklist-create",
		Method:        http.MethodPost,
		Path:          "/v1/cards/{cardID}/checklist",
		Summary:       "Add a checklist item",
		Tags:          []string{"Checklists"},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *createChecklistInput) (*checklistItemOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		cardID, err := parseUUID(in.CardID)
		if err != nil {
			return nil, err
		}

		item, err := deps.Content.AddChecklistItem(ctx, identity, cardID, in.Body.Text)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &checklistItemOutput{Body: newChecklistItemDTO(item)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "checklist-update",
		Method:      http.MethodPatch,
		Path:        "/v1/checklist/{itemID}",
		Summary:     "Update a checklist item",
		Tags:        []string{"Checklists"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *updateChecklistInput) (*checklistItemOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		itemID, err := parseUUID(in.ItemID)
		if err != nil {
			return nil, err
		}

		item, err := deps.Content.UpdateChecklistItem(ctx, identity, itemID, in.Body.Text, in.Body.Done)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &checklistItemOutput{Body: newChecklistItemDTO(item)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "checklist-delete",
		Method:        http.MethodDelete,
		Path:          "/v1/checklist/{itemID}",
		Summary:       "Delete a checklist item",
		Tags:          []string{"Checklists"},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *checklistItemPathInput) (*emptyOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		itemID, err := parseUUID(in.ItemID)
		if err != nil {
			return nil, err
		}
		if err := deps.Content.DeleteChecklistItem(ctx, identity, itemID); err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &emptyOutput{}, nil
	})
}
