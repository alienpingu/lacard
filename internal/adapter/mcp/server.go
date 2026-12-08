// Package mcp exposes LaCard as a Model Context Protocol server.
package mcp

import (
	"context"
	"encoding/json"
	"fmt"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/alienpingu/lacard/internal/adapter/apiclient"
	"github.com/alienpingu/lacard/internal/platform/buildinfo"
)

const instructions = `LaCard is a minimal Trello-like board server.
Boards contain columns and cards; cards can have sub-cards, tags, due dates, checklist items, and comments.
All IDs are UUIDs from list/search responses. Use get_board or search_cards before mutating.
Membership and owner-only rules are enforced by the API; failures come back as tool errors.`

// New builds an MCP server bound to one API client (and therefore one token).
func New(api *apiclient.Client) *mcpsdk.Server {
	server := mcpsdk.NewServer(&mcpsdk.Implementation{
		Name:        "lacard",
		Title:       "LaCard",
		Description: "Trello-like boards, columns, cards, tags, and checklists.",
		Version:     buildinfo.Version,
	}, &mcpsdk.ServerOptions{Instructions: instructions})

	registerBoardTools(server, api)
	registerColumnTools(server, api)
	registerCardTools(server, api)
	registerTagTools(server, api)
	registerChecklistTools(server, api)
	registerCommentTools(server, api)
	return server
}

type toolHandler[In any] func(context.Context, In) (any, error)

func addTool[In any](server *mcpsdk.Server, tool *mcpsdk.Tool, handler toolHandler[In]) {
	mcpsdk.AddTool(server, tool, func(ctx context.Context, _ *mcpsdk.CallToolRequest, input In) (*mcpsdk.CallToolResult, any, error) {
		result, err := handler(ctx, input)
		if err != nil {
			return nil, nil, err
		}
		content, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return nil, nil, fmt.Errorf("encode tool result: %w", err)
		}
		return &mcpsdk.CallToolResult{
			Content: []mcpsdk.Content{&mcpsdk.TextContent{Text: string(content)}},
		}, nil, nil
	})
}

func toolAnnotations(title string, readOnly, destructive, idempotent bool) *mcpsdk.ToolAnnotations {
	openWorld := false
	return &mcpsdk.ToolAnnotations{
		Title:           title,
		ReadOnlyHint:    readOnly,
		DestructiveHint: &destructive,
		OpenWorldHint:   &openWorld,
		IdempotentHint:  idempotent,
	}
}

func readOnlyTool(title string) *mcpsdk.ToolAnnotations {
	return toolAnnotations(title, true, false, true)
}

func additiveTool(title string) *mcpsdk.ToolAnnotations {
	return toolAnnotations(title, false, false, false)
}

func mutatingTool(title string) *mcpsdk.ToolAnnotations {
	return toolAnnotations(title, false, true, false)
}

func idempotentTool(title string) *mcpsdk.ToolAnnotations {
	return toolAnnotations(title, false, true, true)
}
