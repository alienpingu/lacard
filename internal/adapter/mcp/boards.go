package mcp

import (
	"context"
	"fmt"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/alienpingu/lacard/internal/adapter/apiclient"
)

type noInput struct{}

type boardIDInput struct {
	BoardID string `json:"board_id" jsonschema:"the board UUID"`
}

type createBoardInput struct {
	Name string `json:"name" jsonschema:"board name, 1-100 characters"`
}

type renameBoardInput struct {
	BoardID string `json:"board_id" jsonschema:"the board UUID"`
	Name    string `json:"name" jsonschema:"the new board name, 1-100 characters"`
}

type addMemberInput struct {
	BoardID string `json:"board_id" jsonschema:"the board UUID"`
	Email   string `json:"email" jsonschema:"email of an existing LaCard account"`
}

type removeMemberInput struct {
	BoardID string `json:"board_id" jsonschema:"the board UUID"`
	UserID  string `json:"user_id" jsonschema:"the member's user UUID"`
}

func registerBoardTools(server *mcpsdk.Server, api *apiclient.Client) {
	addTool(server, &mcpsdk.Tool{
		Name:        "list_boards",
		Title:       "List boards",
		Description: "List boards the authenticated account belongs to, with the account's role and the board version.",
		Annotations: readOnlyTool("List boards"),
	}, func(ctx context.Context, _ noInput) (any, error) {
		boards, err := api.ListBoards(ctx)
		if err != nil {
			return nil, err
		}
		return map[string]any{"items": boards}, nil
	})

	addTool(server, &mcpsdk.Tool{
		Name:        "get_board",
		Title:       "Get board",
		Description: "Return a board snapshot: board metadata, members, columns, the card tree with checklists and tags, and board tags.",
		Annotations: readOnlyTool("Get board"),
	}, func(ctx context.Context, input boardIDInput) (any, error) {
		if err := requireValue("board_id", input.BoardID); err != nil {
			return nil, err
		}
		return api.Snapshot(ctx, input.BoardID, 0)
	})

	addTool(server, &mcpsdk.Tool{
		Name:        "create_board",
		Title:       "Create board",
		Description: "Create a board. The authenticated account becomes the owner.",
		Annotations: additiveTool("Create board"),
	}, func(ctx context.Context, input createBoardInput) (any, error) {
		if err := requireValue("name", input.Name); err != nil {
			return nil, err
		}
		return api.CreateBoard(ctx, input.Name)
	})

	addTool(server, &mcpsdk.Tool{
		Name:        "rename_board",
		Title:       "Rename board",
		Description: "Rename a board. Only the owner may do this.",
		Annotations: mutatingTool("Rename board"),
	}, func(ctx context.Context, input renameBoardInput) (any, error) {
		if err := requireValue("board_id", input.BoardID); err != nil {
			return nil, err
		}
		if err := requireValue("name", input.Name); err != nil {
			return nil, err
		}
		return api.RenameBoard(ctx, input.BoardID, input.Name)
	})

	addTool(server, &mcpsdk.Tool{
		Name:        "delete_board",
		Title:       "Delete board",
		Description: "Delete a board and everything inside it (columns, cards, checklists, tags, membership). Only the owner may do this.",
		Annotations: mutatingTool("Delete board"),
	}, func(ctx context.Context, input boardIDInput) (any, error) {
		if err := requireValue("board_id", input.BoardID); err != nil {
			return nil, err
		}
		if err := api.DeleteBoard(ctx, input.BoardID); err != nil {
			return nil, err
		}
		return map[string]any{"deleted": input.BoardID}, nil
	})

	addTool(server, &mcpsdk.Tool{
		Name:        "add_board_member",
		Title:       "Add board member",
		Description: "Add an existing LaCard account to a board by email. Only the owner may do this.",
		Annotations: additiveTool("Add board member"),
	}, func(ctx context.Context, input addMemberInput) (any, error) {
		if err := requireValue("board_id", input.BoardID); err != nil {
			return nil, err
		}
		if err := requireValue("email", input.Email); err != nil {
			return nil, err
		}
		return api.AddMember(ctx, input.BoardID, input.Email)
	})

	addTool(server, &mcpsdk.Tool{
		Name:        "remove_board_member",
		Title:       "Remove board member",
		Description: "Remove a member from a board. Owners cannot remove themselves.",
		Annotations: mutatingTool("Remove board member"),
	}, func(ctx context.Context, input removeMemberInput) (any, error) {
		if err := requireValue("board_id", input.BoardID); err != nil {
			return nil, err
		}
		if err := requireValue("user_id", input.UserID); err != nil {
			return nil, err
		}
		if err := api.RemoveMember(ctx, input.BoardID, input.UserID); err != nil {
			return nil, err
		}
		return map[string]any{"removed": input.UserID}, nil
	})
}

func requireValue(name, value string) error {
	if value == "" {
		return fmt.Errorf("%s is required", name)
	}
	return nil
}
