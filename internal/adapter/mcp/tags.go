package mcp

import (
	"context"
	"fmt"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/alienpingu/lacard/internal/adapter/apiclient"
)

type tagIDInput struct {
	TagID string `json:"tag_id" jsonschema:"the tag UUID"`
}

type createTagInput struct {
	BoardID string `json:"board_id" jsonschema:"the board UUID"`
	Name    string `json:"name" jsonschema:"tag name, 1-40 characters"`
	Color   string `json:"color" jsonschema:"hex color such as #36b37e"`
}

type updateTagInput struct {
	TagID string  `json:"tag_id" jsonschema:"the tag UUID"`
	Name  *string `json:"name,omitempty" jsonschema:"new tag name"`
	Color *string `json:"color,omitempty" jsonschema:"new hex color"`
}

type setCardTagsInput struct {
	CardID string   `json:"card_id" jsonschema:"the card UUID"`
	TagIDs []string `json:"tag_ids" jsonschema:"replacement tag UUID list; pass an empty list to clear"`
}

func registerTagTools(server *mcpsdk.Server, api *apiclient.Client) {
	addTool(server, &mcpsdk.Tool{
		Name:        "list_tags",
		Title:       "List tags",
		Description: "List a board's tags.",
		Annotations: readOnlyTool("List tags"),
	}, func(ctx context.Context, input boardIDInput) (any, error) {
		if err := requireValue("board_id", input.BoardID); err != nil {
			return nil, err
		}
		tags, err := api.ListTags(ctx, input.BoardID)
		if err != nil {
			return nil, err
		}
		return map[string]any{"items": tags}, nil
	})

	addTool(server, &mcpsdk.Tool{
		Name:        "create_tag",
		Title:       "Create tag",
		Description: "Create a tag on a board.",
		Annotations: additiveTool("Create tag"),
	}, func(ctx context.Context, input createTagInput) (any, error) {
		if err := requireValue("board_id", input.BoardID); err != nil {
			return nil, err
		}
		if err := requireValue("name", input.Name); err != nil {
			return nil, err
		}
		if err := requireValue("color", input.Color); err != nil {
			return nil, err
		}
		return api.CreateTag(ctx, input.BoardID, input.Name, input.Color)
	})

	addTool(server, &mcpsdk.Tool{
		Name:        "update_tag",
		Title:       "Update tag",
		Description: "Change a tag's name and/or color.",
		Annotations: mutatingTool("Update tag"),
	}, func(ctx context.Context, input updateTagInput) (any, error) {
		if err := requireValue("tag_id", input.TagID); err != nil {
			return nil, err
		}
		if input.Name == nil && input.Color == nil {
			return nil, fmt.Errorf("pass name or color")
		}
		if input.Name != nil {
			if err := requireValue("name", *input.Name); err != nil {
				return nil, err
			}
		}
		if input.Color != nil {
			if err := requireValue("color", *input.Color); err != nil {
				return nil, err
			}
		}
		return api.UpdateTag(ctx, input.TagID, input.Name, input.Color)
	})

	addTool(server, &mcpsdk.Tool{
		Name:        "delete_tag",
		Title:       "Delete tag",
		Description: "Delete a tag and remove it from every card.",
		Annotations: mutatingTool("Delete tag"),
	}, func(ctx context.Context, input tagIDInput) (any, error) {
		if err := requireValue("tag_id", input.TagID); err != nil {
			return nil, err
		}
		if err := api.DeleteTag(ctx, input.TagID); err != nil {
			return nil, err
		}
		return map[string]any{"deleted": input.TagID}, nil
	})

	addTool(server, &mcpsdk.Tool{
		Name:        "set_card_tags",
		Title:       "Set card tags",
		Description: "Replace the tag set on a card. Pass an empty list to clear all tags.",
		Annotations: idempotentTool("Set card tags"),
	}, func(ctx context.Context, input setCardTagsInput) (any, error) {
		if err := requireValue("card_id", input.CardID); err != nil {
			return nil, err
		}
		if input.TagIDs == nil {
			return nil, fmt.Errorf("tag_ids is required; pass an empty list to clear")
		}
		if err := api.SetCardTags(ctx, input.CardID, input.TagIDs); err != nil {
			return nil, err
		}
		return map[string]any{"card_id": input.CardID, "tag_ids": input.TagIDs}, nil
	})
}
