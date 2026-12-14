package httpapi

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
)

type createColumnInput struct {
	BoardID string `path:"boardID" format:"uuid"`
	Body    struct {
		Title string `json:"title" minLength:"1" maxLength:"100"`
	}
}

type columnPathInput struct {
	ColumnID string `path:"columnID" format:"uuid"`
}

type columnOutput struct {
	Body columnDTO
}

type columnListOutput struct {
	Body struct {
		Items []columnDTO `json:"items"`
	}
}

type updateColumnInput struct {
	ColumnID string `path:"columnID" format:"uuid"`
	Body     struct {
		Title string `json:"title" minLength:"1" maxLength:"100"`
	}
}

type moveColumnInput struct {
	ColumnID string `path:"columnID" format:"uuid"`
	Body     struct {
		BeforeID *string `json:"before_id,omitempty" format:"uuid"`
		AfterID  *string `json:"after_id,omitempty" format:"uuid"`
	}
}

func registerColumnRoutes(api huma.API, deps Deps) {
	huma.Register(api, huma.Operation{
		OperationID:   "columns-create",
		Method:        http.MethodPost,
		Path:          "/v1/boards/{boardID}/columns",
		Summary:       "Create a column",
		Description:   "Appends a column to the board. Any member may edit board content.",
		Tags:          []string{"Columns"},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *createColumnInput) (*columnOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		boardID, err := parseUUID(in.BoardID)
		if err != nil {
			return nil, err
		}

		column, err := deps.Content.CreateColumn(ctx, identity, boardID, in.Body.Title)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &columnOutput{Body: newColumnDTO(column)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "columns-list",
		Method:      http.MethodGet,
		Path:        "/v1/boards/{boardID}/columns",
		Summary:     "List columns",
		Tags:        []string{"Columns"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden},
	}, func(ctx context.Context, in *boardPathInput) (*columnListOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		boardID, err := parseUUID(in.BoardID)
		if err != nil {
			return nil, err
		}

		columns, err := deps.Content.ListColumns(ctx, identity, boardID)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		out := &columnListOutput{}
		out.Body.Items = make([]columnDTO, 0, len(columns))
		for _, column := range columns {
			out.Body.Items = append(out.Body.Items, newColumnDTO(column))
		}
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "columns-update",
		Method:      http.MethodPatch,
		Path:        "/v1/columns/{columnID}",
		Summary:     "Rename a column",
		Tags:        []string{"Columns"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *updateColumnInput) (*columnOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		columnID, err := parseUUID(in.ColumnID)
		if err != nil {
			return nil, err
		}

		column, err := deps.Content.RenameColumn(ctx, identity, columnID, in.Body.Title)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &columnOutput{Body: newColumnDTO(column)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "columns-move",
		Method:      http.MethodPost,
		Path:        "/v1/columns/{columnID}/move",
		Summary:     "Move a column",
		Description: "Places the column before or after a sibling; with neither, it is appended.",
		Tags:        []string{"Columns"},
		Errors:      []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *moveColumnInput) (*columnOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		columnID, err := parseUUID(in.ColumnID)
		if err != nil {
			return nil, err
		}
		beforeID, err := parseOptionalUUID(in.Body.BeforeID)
		if err != nil {
			return nil, err
		}
		afterID, err := parseOptionalUUID(in.Body.AfterID)
		if err != nil {
			return nil, err
		}

		column, err := deps.Content.MoveColumn(ctx, identity, columnID, beforeID, afterID)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &columnOutput{Body: newColumnDTO(column)}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID:   "columns-delete",
		Method:        http.MethodDelete,
		Path:          "/v1/columns/{columnID}",
		Summary:       "Delete a column",
		Description:   "Only empty columns can be deleted.",
		Tags:          []string{"Columns"},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusConflict},
	}, func(ctx context.Context, in *columnPathInput) (*emptyOutput, error) {
		identity, err := requireIdentity(ctx)
		if err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		columnID, err := parseUUID(in.ColumnID)
		if err != nil {
			return nil, err
		}
		if err := deps.Content.DeleteColumn(ctx, identity, columnID); err != nil {
			return nil, apiError(ctx, deps.Logger, err)
		}
		return &emptyOutput{}, nil
	})
}
