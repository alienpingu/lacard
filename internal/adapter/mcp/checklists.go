package mcp

import (
	"context"
	"fmt"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/alienpingu/lacard/internal/adapter/apiclient"
)

type createChecklistInput struct {
	CardID string `json:"card_id" jsonschema:"the card UUID"`
	Text   string `json:"text" jsonschema:"checklist item text, 1-500 characters"`
}

type checklistItemInput struct {
	ItemID string `json:"item_id" jsonschema:"the checklist item UUID"`
}

type updateChecklistInput struct {
	ItemID string  `json:"item_id" jsonschema:"the checklist item UUID"`
	Text   *string `json:"text,omitempty" jsonschema:"new item text"`
	Done   *bool   `json:"done,omitempty" jsonschema:"mark complete (true) or incomplete (false)"`
}

func registerChecklistTools(server *mcpsdk.Server, api *apiclient.Client) {
	addTool(server, &mcpsdk.Tool{
		Name:        "list_checklist",
		Title:       "List checklist",
		Description: "List a card's checklist items in order.",
		Annotations: readOnlyTool("List checklist"),
	}, func(ctx context.Context, input cardIDInput) (any, error) {
		if err := requireValue("card_id", input.CardID); err != nil {
			return nil, err
		}
		items, err := api.ListChecklist(ctx, input.CardID)
		if err != nil {
			return nil, err
		}
		return map[string]any{"items": items}, nil
	})

	addTool(server, &mcpsdk.Tool{
		Name:        "add_checklist_item",
		Title:       "Add checklist item",
		Description: "Append an item to a card's checklist.",
		Annotations: additiveTool("Add checklist item"),
	}, func(ctx context.Context, input createChecklistInput) (any, error) {
		if err := requireValue("card_id", input.CardID); err != nil {
			return nil, err
		}
		if err := requireValue("text", input.Text); err != nil {
			return nil, err
		}
		return api.AddChecklistItem(ctx, input.CardID, input.Text)
	})

	addTool(server, &mcpsdk.Tool{
		Name:        "update_checklist_item",
		Title:       "Update checklist item",
		Description: "Change checklist item text and/or completion.",
		Annotations: mutatingTool("Update checklist item"),
	}, func(ctx context.Context, input updateChecklistInput) (any, error) {
		if err := requireValue("item_id", input.ItemID); err != nil {
			return nil, err
		}
		if input.Text == nil && input.Done == nil {
			return nil, fmt.Errorf("pass text or done")
		}
		if input.Text != nil {
			if err := requireValue("text", *input.Text); err != nil {
				return nil, err
			}
		}
		return api.UpdateChecklistItem(ctx, input.ItemID, input.Text, input.Done)
	})

	addTool(server, &mcpsdk.Tool{
		Name:        "delete_checklist_item",
		Title:       "Delete checklist item",
		Description: "Delete a checklist item from a card.",
		Annotations: mutatingTool("Delete checklist item"),
	}, func(ctx context.Context, input checklistItemInput) (any, error) {
		if err := requireValue("item_id", input.ItemID); err != nil {
			return nil, err
		}
		if err := api.DeleteChecklistItem(ctx, input.ItemID); err != nil {
			return nil, err
		}
		return map[string]any{"deleted": input.ItemID}, nil
	})
}
