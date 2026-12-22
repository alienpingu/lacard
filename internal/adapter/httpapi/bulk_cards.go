package httpapi

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

type moveAllCardsInput struct {
	ColumnID string `path:"columnID" format:"uuid"`
	Body     struct {
		TargetColumnID string `json:"target_column_id" format:"uuid"`
	}
}

type bulkCardsOutput struct {
	Body struct {
		Count int `json:"count"`
	}
}

func registerBulkCardRoutes(api huma.API, deps Deps) {
	huma.Register(api, huma.Operation{
		OperationID: "columns-cards-move-all",
		Method:      http.MethodPost,
		Path:        "/v1/columns/{columnID}/cards/move-all",
		Summary:     "Move all cards in a column",
		Description: "Moves every active top-level card (with its sub-cards) to another column on the same board.",
		Tags:        []string{"Columns"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusConflict, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *moveAllCardsInput) (*bulkCardsOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		columnID, err := parseUUID(in.ColumnID)
		if err != nil {
			return nil, err
		}
		targetID, err := parseUUID(in.Body.TargetColumnID)
		if err != nil {
			return nil, err
		}
		count, err := deps.Content.MoveAllCards(ctx, identity, columnID, targetID)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		out := &bulkCardsOutput{}
		out.Body.Count = count
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "columns-cards-archive-all",
		Method:      http.MethodPost,
		Path:        "/v1/columns/{columnID}/cards/archive-all",
		Summary:     "Archive all cards in a column",
		Description: "Archives every active top-level card and its sub-cards. Cards remain restorable from the archived view.",
		Tags:        []string{"Columns"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusConflict, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *columnPathInput) (*bulkCardsOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		columnID, err := parseUUID(in.ColumnID)
		if err != nil {
			return nil, err
		}
		count, err := deps.Content.ArchiveAllCards(ctx, identity, columnID)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		out := &bulkCardsOutput{}
		out.Body.Count = count
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "columns-cards-delete-all",
		Method:      http.MethodDelete,
		Path:        "/v1/columns/{columnID}/cards",
		Summary:     "Delete all cards in a column",
		Description: "Deletes every active top-level card and its sub-cards. Archived cards stay in the archived view.",
		Tags:        []string{"Columns"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusConflict, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *columnPathInput) (*bulkCardsOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		columnID, err := parseUUID(in.ColumnID)
		if err != nil {
			return nil, err
		}
		count, err := deps.Content.DeleteAllCards(ctx, identity, columnID)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		out := &bulkCardsOutput{}
		out.Body.Count = count
		return out, nil
	})
}
