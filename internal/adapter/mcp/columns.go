package mcp

import (
	"context"
	"fmt"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/alienpingu/lacard/internal/adapter/apiclient"
)

type columnIDInput struct {
	ColumnID string `json:"column_id" jsonschema:"the column UUID"`
}

type createColumnInput struct {
	BoardID string `json:"board_id" jsonschema:"the board UUID"`
	Title   string `json:"title" jsonschema:"column title, 1-100 characters"`
}

type updateColumnInput struct {
	ColumnID string  `json:"column_id" jsonschema:"the column UUID"`
	Title    *string `json:"title,omitempty" jsonschema:"new column title"`
	BeforeID *string `json:"before_id,omitempty" jsonschema:"place the column before this column UUID"`
	AfterID  *string `json:"after_id,omitempty" jsonschema:"place the column after this column UUID"`
}

func registerColumnTools(server *mcpsdk.Server, api *apiclient.Client) {
	addTool(server, &mcpsdk.Tool{
		Name:        "list_columns",
		Title:       "List columns",
		Description: "List a board's columns in display order.",
		Annotations: readOnlyTool("List columns"),
	}, func(ctx context.Context, input boardIDInput) (any, error) {
		if err := requireValue("board_id", input.BoardID); err != nil {
			return nil, err
		}
		columns, err := api.ListColumns(ctx, input.BoardID)
		if err != nil {
			return nil, err
		}
		return map[string]any{"items": columns}, nil
	})

	addTool(server, &mcpsdk.Tool{
		Name:        "create_column",
		Title:       "Create column",
		Description: "Append a column to a board.",
		Annotations: additiveTool("Create column"),
	}, func(ctx context.Context, input createColumnInput) (any, error) {
		if err := requireValue("board_id", input.BoardID); err != nil {
			return nil, err
		}
		if err := requireValue("title", input.Title); err != nil {
			return nil, err
		}
		return api.CreateColumn(ctx, input.BoardID, input.Title)
	})

	addTool(server, &mcpsdk.Tool{
		Name:        "update_column",
		Title:       "Update column",
		Description: "Rename a column and/or move it before or after a sibling.",
		Annotations: mutatingTool("Update column"),
	}, func(ctx context.Context, input updateColumnInput) (any, error) {
		if err := requireValue("column_id", input.ColumnID); err != nil {
			return nil, err
		}
		if input.Title == nil && input.BeforeID == nil && input.AfterID == nil {
			return nil, fmt.Errorf("pass title, before_id, or after_id")
		}
		if input.BeforeID != nil && input.AfterID != nil {
			return nil, fmt.Errorf("use only one of before_id or after_id")
		}

		if input.Title != nil {
			if err := requireValue("title", *input.Title); err != nil {
				return nil, err
			}
		}

		if input.BeforeID != nil || input.AfterID != nil {
			column, err := api.MoveColumn(ctx, input.ColumnID, input.BeforeID, input.AfterID)
			if err != nil {
				return nil, err
			}
			if input.Title == nil {
				return column, nil
			}
		}
		return api.RenameColumn(ctx, input.ColumnID, *input.Title)
	})

	addTool(server, &mcpsdk.Tool{
		Name:        "delete_column",
		Title:       "Delete column",
		Description: "Delete an empty column. Columns with cards must be emptied first.",
		Annotations: mutatingTool("Delete column"),
	}, func(ctx context.Context, input columnIDInput) (any, error) {
		if err := requireValue("column_id", input.ColumnID); err != nil {
			return nil, err
		}
		if err := api.DeleteColumn(ctx, input.ColumnID); err != nil {
			return nil, err
		}
		return map[string]any{"deleted": input.ColumnID}, nil
	})
}
