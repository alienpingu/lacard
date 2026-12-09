package mcp

import (
	"context"
	"fmt"
	"strings"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/alienpingu/lacard/internal/adapter/apiclient"
	"github.com/alienpingu/lacard/internal/platform/duetime"
)

type cardIDInput struct {
	CardID string `json:"card_id" jsonschema:"the card UUID"`
}

type cardQueryInput struct {
	BoardID    string `json:"board_id,omitempty" jsonschema:"the board UUID; required for search_cards"`
	ColumnID   string `json:"column_id,omitempty" jsonschema:"filter by column UUID"`
	ParentID   string `json:"parent_id,omitempty" jsonschema:"filter by parent card UUID (sub-cards)"`
	AssigneeID string `json:"assignee_id,omitempty" jsonschema:"filter by assignee user UUID"`
	TagID      string `json:"tag_id,omitempty" jsonschema:"filter by tag UUID"`
	Query      string `json:"query,omitempty" jsonschema:"text search in title and description"`
	Done       *bool  `json:"done,omitempty" jsonschema:"filter completed (true) or incomplete (false) cards"`
	Due        string `json:"due,omitempty" jsonschema:"due filter: overdue, today, week, or none"`
	Timezone   string `json:"tz,omitempty" jsonschema:"IANA timezone for due=today/week; defaults to the server's local zone"`
	Limit      int    `json:"limit,omitempty" jsonschema:"maximum cards to return"`
	Offset     int    `json:"offset,omitempty" jsonschema:"number of cards to skip"`
}

func (input cardQueryInput) filter() apiclient.CardFilter {
	tz := input.Timezone
	if tz == "" && (input.Due == "today" || input.Due == "week") {
		tz = duetime.DefaultTimezone()
	}
	return apiclient.CardFilter{
		ColumnID:   input.ColumnID,
		ParentID:   input.ParentID,
		AssigneeID: input.AssigneeID,
		TagID:      input.TagID,
		Query:      input.Query,
		Done:       input.Done,
		Due:        input.Due,
		Timezone:   tz,
		Limit:      input.Limit,
		Offset:     input.Offset,
	}
}

type createCardInput struct {
	BoardID         string   `json:"board_id" jsonschema:"the board UUID"`
	ColumnID        string   `json:"column_id,omitempty" jsonschema:"column UUID for a top-level card; use instead of parent_id"`
	ParentID        string   `json:"parent_id,omitempty" jsonschema:"parent card UUID for a sub-card; use instead of column_id"`
	Title           string   `json:"title" jsonschema:"card title, 1-200 characters"`
	Description     string   `json:"description,omitempty" jsonschema:"card description"`
	StartAt         string   `json:"start_at,omitempty" jsonschema:"start date as RFC3339, YYYY-MM-DDTHH:MM, or YYYY-MM-DD (start of day)"`
	DueAt           string   `json:"due_at,omitempty" jsonschema:"due date as RFC3339, YYYY-MM-DDTHH:MM, or YYYY-MM-DD (end of day)"`
	Estimate        *float64 `json:"estimate,omitempty" jsonschema:"estimate in points"`
	BlockedByCardID string   `json:"blocked_by_card_id,omitempty" jsonschema:"blocking card UUID on the same board"`
	AssigneeID      string   `json:"assignee_id,omitempty" jsonschema:"assignee user UUID; must be a board member"`
	TagIDs          []string `json:"tag_ids,omitempty" jsonschema:"tag UUIDs to attach"`
}

type updateCardInput struct {
	CardID          string   `json:"card_id" jsonschema:"the card UUID"`
	Title           *string  `json:"title,omitempty" jsonschema:"new title"`
	Description     *string  `json:"description,omitempty" jsonschema:"new description; empty string clears it"`
	StartAt         *string  `json:"start_at,omitempty" jsonschema:"new start date, or 'none' to clear"`
	ClearStartAt    bool     `json:"clear_start_at,omitempty" jsonschema:"clear the start date"`
	DueAt           *string  `json:"due_at,omitempty" jsonschema:"new due date, or 'none' to clear"`
	ClearDueAt      bool     `json:"clear_due_at,omitempty" jsonschema:"clear the due date"`
	Estimate        *float64 `json:"estimate,omitempty" jsonschema:"new estimate in points"`
	ClearEstimate   bool     `json:"clear_estimate,omitempty" jsonschema:"clear the estimate"`
	BlockedByCardID *string  `json:"blocked_by_card_id,omitempty" jsonschema:"new blocking card UUID, or 'none' to clear"`
	ClearBlockedBy  bool     `json:"clear_blocked_by,omitempty" jsonschema:"clear the blocking card"`
	AssigneeID      *string  `json:"assignee_id,omitempty" jsonschema:"new assignee user UUID"`
	ClearAssignee   bool     `json:"clear_assignee,omitempty" jsonschema:"clear the assignee"`
	Done            *bool    `json:"done,omitempty" jsonschema:"mark the card complete (true) or incomplete (false)"`
}

type cloneCardInput struct {
	CardID          string  `json:"card_id" jsonschema:"the card UUID to duplicate"`
	TargetColumnID  *string `json:"target_column_id,omitempty" jsonschema:"destination column UUID; defaults to the source column"`
	TargetParentID  *string `json:"target_parent_id,omitempty" jsonschema:"destination parent card UUID for a sub-card clone"`
	IncludeChildren *bool   `json:"include_children,omitempty" jsonschema:"clone the whole subtree; defaults to true"`
}

type moveCardInput struct {
	CardID   string  `json:"card_id" jsonschema:"the card UUID"`
	ColumnID *string `json:"column_id,omitempty" jsonschema:"destination column UUID"`
	BeforeID *string `json:"before_id,omitempty" jsonschema:"place before this card UUID"`
	AfterID  *string `json:"after_id,omitempty" jsonschema:"place after this card UUID"`
}

func registerCardTools(server *mcpsdk.Server, api *apiclient.Client) {
	addTool(server, &mcpsdk.Tool{
		Name:        "search_cards",
		Title:       "Search cards",
		Description: "Search cards in a board with text, column, parent, assignee, tag, completion, and due filters.",
		Annotations: readOnlyTool("Search cards"),
	}, func(ctx context.Context, input cardQueryInput) (any, error) {
		if err := requireValue("board_id", input.BoardID); err != nil {
			return nil, err
		}
		cards, err := api.ListCards(ctx, input.BoardID, input.filter())
		if err != nil {
			return nil, err
		}
		return map[string]any{"items": cards}, nil
	})

	addTool(server, &mcpsdk.Tool{
		Name:        "my_cards",
		Title:       "My cards",
		Description: "Cards assigned to the authenticated account, across all boards, with optional text, completion, and due filters.",
		Annotations: readOnlyTool("My cards"),
	}, func(ctx context.Context, input cardQueryInput) (any, error) {
		cards, err := api.MyCards(ctx, input.filter())
		if err != nil {
			return nil, err
		}
		return map[string]any{"items": cards}, nil
	})

	addTool(server, &mcpsdk.Tool{
		Name:        "get_card",
		Title:       "Get card",
		Description: "Return a card with its tags, checklist items, and direct sub-cards.",
		Annotations: readOnlyTool("Get card"),
	}, func(ctx context.Context, input cardIDInput) (any, error) {
		if err := requireValue("card_id", input.CardID); err != nil {
			return nil, err
		}
		return api.GetCard(ctx, input.CardID)
	})

	addTool(server, &mcpsdk.Tool{
		Name:        "create_card",
		Title:       "Create card",
		Description: "Create a top-level card in a column or a sub-card under a parent card. Exactly one of column_id or parent_id is required. Optional start date, points estimate, and one blocking card from the same board.",
		Annotations: additiveTool("Create card"),
	}, func(ctx context.Context, input createCardInput) (any, error) {
		if err := requireValue("board_id", input.BoardID); err != nil {
			return nil, err
		}
		if err := requireValue("title", input.Title); err != nil {
			return nil, err
		}
		if (input.ColumnID == "") == (input.ParentID == "") {
			return nil, fmt.Errorf("use exactly one of column_id or parent_id")
		}
		startAt, err := duetime.ParseStart(input.StartAt)
		if err != nil {
			return nil, err
		}
		dueAt, err := duetime.Parse(input.DueAt)
		if err != nil {
			return nil, err
		}
		create := apiclient.CreateCardInput{
			Title:       input.Title,
			Description: input.Description,
			Estimate:    input.Estimate,
			TagIDs:      input.TagIDs,
		}
		if startAt != nil {
			create.StartAt = *startAt
		}
		if dueAt != nil {
			create.DueAt = *dueAt
		}
		if input.ColumnID != "" {
			create.ColumnID = &input.ColumnID
		}
		if input.ParentID != "" {
			create.ParentID = &input.ParentID
		}
		if input.BlockedByCardID != "" {
			create.BlockedByCardID = &input.BlockedByCardID
		}
		if input.AssigneeID != "" {
			create.AssigneeID = &input.AssigneeID
		}
		return api.CreateCard(ctx, input.BoardID, create)
	})

	addTool(server, &mcpsdk.Tool{
		Name:        "update_card",
		Title:       "Update card",
		Description: "Update a card's title, description, start date, due date, estimate, blocking card, assignee, or completion. Use set_card_tags for tags.",
		Annotations: mutatingTool("Update card"),
	}, func(ctx context.Context, input updateCardInput) (any, error) {
		if err := requireValue("card_id", input.CardID); err != nil {
			return nil, err
		}
		if input.StartAt != nil && input.ClearStartAt {
			return nil, fmt.Errorf("use only one of start_at or clear_start_at")
		}
		if input.DueAt != nil && input.ClearDueAt {
			return nil, fmt.Errorf("use only one of due_at or clear_due_at")
		}
		if input.Estimate != nil && input.ClearEstimate {
			return nil, fmt.Errorf("use only one of estimate or clear_estimate")
		}
		if input.BlockedByCardID != nil && input.ClearBlockedBy {
			return nil, fmt.Errorf("use only one of blocked_by_card_id or clear_blocked_by")
		}
		if input.AssigneeID != nil && input.ClearAssignee {
			return nil, fmt.Errorf("use only one of assignee_id or clear_assignee")
		}

		update := apiclient.UpdateCardInput{
			Title:          input.Title,
			Description:    input.Description,
			ClearStartAt:   input.ClearStartAt,
			ClearDueAt:     input.ClearDueAt,
			Estimate:       input.Estimate,
			ClearEstimate:  input.ClearEstimate,
			ClearBlockedBy: input.ClearBlockedBy,
			AssigneeID:     input.AssigneeID,
			ClearAssignee:  input.ClearAssignee,
			Done:           input.Done,
		}
		changed := input.Title != nil || input.Description != nil || input.StartAt != nil ||
			input.ClearStartAt || input.DueAt != nil || input.ClearDueAt || input.Estimate != nil ||
			input.ClearEstimate || input.BlockedByCardID != nil || input.ClearBlockedBy ||
			input.AssigneeID != nil || input.ClearAssignee || input.Done != nil
		if !changed {
			return nil, fmt.Errorf("nothing to update")
		}
		if input.StartAt != nil {
			startAt, err := duetime.ParseStart(*input.StartAt)
			if err != nil {
				return nil, err
			}
			if startAt == nil {
				update.ClearStartAt = true
			} else {
				update.StartAt = startAt
			}
		}
		if input.DueAt != nil {
			dueAt, err := duetime.Parse(*input.DueAt)
			if err != nil {
				return nil, err
			}
			if dueAt == nil {
				update.ClearDueAt = true
			} else {
				update.DueAt = dueAt
			}
		}
		if input.BlockedByCardID != nil {
			blocker := *input.BlockedByCardID
			if blocker == "" || strings.EqualFold(blocker, "none") {
				update.ClearBlockedBy = true
			} else {
				update.BlockedByCardID = &blocker
			}
		}
		return api.UpdateCard(ctx, input.CardID, update)
	})

	addTool(server, &mcpsdk.Tool{
		Name:        "move_card",
		Title:       "Move card",
		Description: "Move a card to a column and/or before or after a sibling card. Sub-cards inherit their parent's column.",
		Annotations: mutatingTool("Move card"),
	}, func(ctx context.Context, input moveCardInput) (any, error) {
		if err := requireValue("card_id", input.CardID); err != nil {
			return nil, err
		}
		if input.ColumnID == nil && input.BeforeID == nil && input.AfterID == nil {
			return nil, fmt.Errorf("pass column_id, before_id, or after_id")
		}
		if input.BeforeID != nil && input.AfterID != nil {
			return nil, fmt.Errorf("use only one of before_id or after_id")
		}
		return api.MoveCard(ctx, input.CardID, input.ColumnID, input.BeforeID, input.AfterID)
	})

	addTool(server, &mcpsdk.Tool{
		Name:        "clone_card",
		Title:       "Clone card",
		Description: "Duplicate a card and, by default, its entire descendant subtree. Copies description, tags, dates, estimate, assignee, checklist, and completion; comments are not copied.",
		Annotations: additiveTool("Clone card"),
	}, func(ctx context.Context, input cloneCardInput) (any, error) {
		if err := requireValue("card_id", input.CardID); err != nil {
			return nil, err
		}
		if input.TargetColumnID != nil && input.TargetParentID != nil {
			return nil, fmt.Errorf("use only one of target_column_id or target_parent_id")
		}
		return api.CloneCard(ctx, input.CardID, input.TargetColumnID, input.TargetParentID, input.IncludeChildren)
	})

	addTool(server, &mcpsdk.Tool{
		Name:        "delete_card",
		Title:       "Delete card",
		Description: "Delete a card and all of its sub-cards, checklist items, and tag links.",
		Annotations: mutatingTool("Delete card"),
	}, func(ctx context.Context, input cardIDInput) (any, error) {
		if err := requireValue("card_id", input.CardID); err != nil {
			return nil, err
		}
		if err := api.DeleteCard(ctx, input.CardID); err != nil {
			return nil, err
		}
		return map[string]any{"deleted": input.CardID}, nil
	})
}
