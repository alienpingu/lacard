package mcp

import (
	"context"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/alienpingu/lacard/internal/adapter/apiclient"
)

type createCommentInput struct {
	CardID string `json:"card_id" jsonschema:"the card UUID"`
	Body   string `json:"body" jsonschema:"comment body, 1-10000 characters"`
}

type updateCommentInput struct {
	CommentID string `json:"comment_id" jsonschema:"the comment UUID"`
	Body      string `json:"body" jsonschema:"new comment body"`
}

type commentPathInput struct {
	CommentID string `json:"comment_id" jsonschema:"the comment UUID"`
}

func registerCommentTools(server *mcpsdk.Server, api *apiclient.Client) {
	addTool(server, &mcpsdk.Tool{
		Name:        "list_comments",
		Title:       "List comments",
		Description: "List a card's comments in creation order.",
		Annotations: readOnlyTool("List comments"),
	}, func(ctx context.Context, input cardIDInput) (any, error) {
		if err := requireValue("card_id", input.CardID); err != nil {
			return nil, err
		}
		comments, err := api.ListComments(ctx, input.CardID)
		if err != nil {
			return nil, err
		}
		return map[string]any{"items": comments}, nil
	})

	addTool(server, &mcpsdk.Tool{
		Name:        "add_comment",
		Title:       "Add comment",
		Description: "Append a plain-text comment to a card.",
		Annotations: additiveTool("Add comment"),
	}, func(ctx context.Context, input createCommentInput) (any, error) {
		if err := requireValue("card_id", input.CardID); err != nil {
			return nil, err
		}
		if err := requireValue("body", input.Body); err != nil {
			return nil, err
		}
		return api.AddComment(ctx, input.CardID, input.Body)
	})

	addTool(server, &mcpsdk.Tool{
		Name:        "update_comment",
		Title:       "Update comment",
		Description: "Edit a comment body. The author and board owner may edit.",
		Annotations: mutatingTool("Update comment"),
	}, func(ctx context.Context, input updateCommentInput) (any, error) {
		if err := requireValue("comment_id", input.CommentID); err != nil {
			return nil, err
		}
		if err := requireValue("body", input.Body); err != nil {
			return nil, err
		}
		return api.UpdateComment(ctx, input.CommentID, input.Body)
	})

	addTool(server, &mcpsdk.Tool{
		Name:        "delete_comment",
		Title:       "Delete comment",
		Description: "Delete a comment. The author and board owner may delete.",
		Annotations: mutatingTool("Delete comment"),
	}, func(ctx context.Context, input commentPathInput) (any, error) {
		if err := requireValue("comment_id", input.CommentID); err != nil {
			return nil, err
		}
		if err := api.DeleteComment(ctx, input.CommentID); err != nil {
			return nil, err
		}
		return map[string]any{"deleted": input.CommentID}, nil
	})
}
