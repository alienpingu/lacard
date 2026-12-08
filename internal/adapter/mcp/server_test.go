package mcp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/alienpingu/lacard/internal/adapter/apiclient"
	"github.com/alienpingu/lacard/internal/adapter/mcp"
)

type fakeAPI struct {
	mu        sync.Mutex
	cardBody  map[string]any
	cardCalls int
	moveCalls int
	lastAuth  string
}

func newFakeAPI(t *testing.T) (*fakeAPI, *httptest.Server) {
	t.Helper()
	fake := &fakeAPI{}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/boards", func(w http.ResponseWriter, r *http.Request) {
		fake.lastAuth = r.Header.Get("Authorization")
		_, _ = w.Write([]byte(`{"items":[{"id":"b1","name":"Roadmap","role":"owner","version":1}]}`))
	})

	mux.HandleFunc("POST /api/v1/boards/b1/cards", func(w http.ResponseWriter, r *http.Request) {
		fake.mu.Lock()
		defer fake.mu.Unlock()
		fake.cardCalls++
		_ = json.NewDecoder(r.Body).Decode(&fake.cardBody)
		columnID, _ := fake.cardBody["column_id"].(string)
		title, _ := fake.cardBody["title"].(string)
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": "c1", "board_id": "b1", "column_id": columnID,
			"title": title, "description": "", "done": false,
		})
	})

	mux.HandleFunc("PATCH /api/v1/columns/col1", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Title string `json:"title"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		_, _ = w.Write([]byte(`{"id":"col1","board_id":"b1","title":"` + body.Title + `","position":1024}`))
	})

	mux.HandleFunc("POST /api/v1/columns/col1/move", func(w http.ResponseWriter, _ *http.Request) {
		fake.mu.Lock()
		defer fake.mu.Unlock()
		fake.moveCalls++
		_, _ = w.Write([]byte(`{"id":"col1","board_id":"b1","title":"Todo","position":512}`))
	})

	mux.HandleFunc("GET /api/v1/cards/c1/comments", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"items":[{"id":"cm1","board_id":"b1","card_id":"c1","author_id":"u1","author_name":"Alice","author_email":"alice@example.com","body":"hello","created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z"}]}`))
	})

	mux.HandleFunc("POST /api/v1/cards/c1/comments", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Body string `json:"body"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": "cm2", "board_id": "b1", "card_id": "c1", "author_id": "u1",
			"author_name": "Alice", "author_email": "alice@example.com", "body": body.Body,
			"created_at": "2026-01-01T00:00:00Z", "updated_at": "2026-01-01T00:00:00Z",
		})
	})

	mux.HandleFunc("GET /api/v1/cards/forbidden", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/problem+json")
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"title":"Forbidden","detail":"not a board member","status":403}`))
	})

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return fake, server
}

func newSession(t *testing.T, apiURL string) *mcpsdk.ClientSession {
	t.Helper()
	api, err := apiclient.New(apiclient.Config{BaseURL: apiURL, Token: "lacard_pat_test"})
	if err != nil {
		t.Fatalf("new api client: %v", err)
	}
	server := mcp.New(api)

	serverTransport, clientTransport := mcpsdk.NewInMemoryTransports()
	ctx := context.Background()
	serverSession, err := server.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("connect server: %v", err)
	}
	t.Cleanup(func() { _ = serverSession.Close() })

	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "test", Version: "1"}, nil)
	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("connect client: %v", err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session
}

func listTools(t *testing.T, session *mcpsdk.ClientSession) map[string]*mcpsdk.Tool {
	t.Helper()
	result, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("list tools: %v", err)
	}
	tools := make(map[string]*mcpsdk.Tool, len(result.Tools))
	for _, tool := range result.Tools {
		if _, exists := tools[tool.Name]; exists {
			t.Fatalf("duplicate tool %q", tool.Name)
		}
		if tool.Description == "" {
			t.Fatalf("tool %q has no description", tool.Name)
		}
		tools[tool.Name] = tool
	}
	return tools
}

func TestToolAnnotations(t *testing.T) {
	_, server := newFakeAPI(t)
	session := newSession(t, server.URL)
	tools := listTools(t, session)

	if len(tools) < 20 {
		t.Fatalf("only %d tools registered", len(tools))
	}
	for _, name := range []string{
		"list_boards", "get_board", "create_board", "rename_board", "delete_board",
		"add_board_member", "remove_board_member",
		"list_columns", "create_column", "update_column", "delete_column",
		"search_cards", "my_cards", "get_card", "create_card", "update_card", "move_card", "delete_card",
		"list_tags", "create_tag", "update_tag", "delete_tag", "set_card_tags",
		"list_checklist", "add_checklist_item", "update_checklist_item", "delete_checklist_item",
		"list_comments", "add_comment", "update_comment", "delete_comment",
	} {
		if tools[name] == nil {
			t.Fatalf("missing tool %q", name)
		}
	}

	read := tools["list_boards"].Annotations
	if read == nil || !read.ReadOnlyHint || read.DestructiveHint == nil || *read.DestructiveHint {
		t.Fatalf("list_boards annotations = %#v", read)
	}
	create := tools["create_board"].Annotations
	if create == nil || create.ReadOnlyHint || create.DestructiveHint == nil || *create.DestructiveHint {
		t.Fatalf("create_board annotations = %#v", create)
	}
	remove := tools["delete_card"].Annotations
	if remove == nil || remove.ReadOnlyHint || remove.DestructiveHint == nil || !*remove.DestructiveHint {
		t.Fatalf("delete_card annotations = %#v", remove)
	}
	idempotent := tools["set_card_tags"].Annotations
	if idempotent == nil || !idempotent.IdempotentHint {
		t.Fatalf("set_card_tags annotations = %#v", idempotent)
	}
}

func callTool(t *testing.T, session *mcpsdk.ClientSession, name string, args any) *mcpsdk.CallToolResult {
	t.Helper()
	result, err := session.CallTool(context.Background(), &mcpsdk.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("call %s: %v", name, err)
	}
	return result
}

func textOf(t *testing.T, result *mcpsdk.CallToolResult) string {
	t.Helper()
	if len(result.Content) != 1 {
		t.Fatalf("content length = %d", len(result.Content))
	}
	text, ok := result.Content[0].(*mcpsdk.TextContent)
	if !ok {
		t.Fatalf("content = %T, want text", result.Content[0])
	}
	return text.Text
}

func TestListBoardsReturnsJSON(t *testing.T) {
	fake, server := newFakeAPI(t)
	session := newSession(t, server.URL)

	result := callTool(t, session, "list_boards", map[string]any{})
	if result.IsError {
		t.Fatalf("tool error: %s", textOf(t, result))
	}
	var decoded struct {
		Items []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"items"`
	}
	if err := json.Unmarshal([]byte(textOf(t, result)), &decoded); err != nil {
		t.Fatalf("decode result: %v", err)
	}
	if len(decoded.Items) != 1 || decoded.Items[0].ID != "b1" {
		t.Fatalf("items = %#v", decoded.Items)
	}
	if fake.lastAuth != "Bearer lacard_pat_test" {
		t.Fatalf("authorization = %q", fake.lastAuth)
	}
}

func TestCommentsTools(t *testing.T) {
	_, server := newFakeAPI(t)
	session := newSession(t, server.URL)

	result := callTool(t, session, "list_comments", map[string]any{"card_id": "c1"})
	if result.IsError {
		t.Fatalf("list comments: %s", textOf(t, result))
	}
	var listed struct {
		Items []struct {
			Body string `json:"body"`
		} `json:"items"`
	}
	if err := json.Unmarshal([]byte(textOf(t, result)), &listed); err != nil {
		t.Fatalf("decode comments: %v", err)
	}
	if len(listed.Items) != 1 || listed.Items[0].Body != "hello" {
		t.Fatalf("comments = %#v", listed.Items)
	}

	result = callTool(t, session, "add_comment", map[string]any{"card_id": "c1", "body": "new comment"})
	if result.IsError {
		t.Fatalf("add comment: %s", textOf(t, result))
	}
	var added struct {
		Body string `json:"body"`
	}
	if err := json.Unmarshal([]byte(textOf(t, result)), &added); err != nil {
		t.Fatalf("decode added comment: %v", err)
	}
	if added.Body != "new comment" {
		t.Fatalf("added comment body = %q", added.Body)
	}
}

func TestCreateCardParsesDueDate(t *testing.T) {
	fake, server := newFakeAPI(t)
	session := newSession(t, server.URL)

	result := callTool(t, session, "create_card", map[string]any{
		"board_id":  "b1",
		"column_id": "col1",
		"title":     "Ship MCP",
		"due_at":    "2026-12-31",
		"tag_ids":   []string{"t1"},
	})
	if result.IsError {
		t.Fatalf("tool error: %s", textOf(t, result))
	}
	if fake.cardCalls != 1 {
		t.Fatalf("card calls = %d", fake.cardCalls)
	}
	if fake.cardBody["column_id"] != "col1" || fake.cardBody["title"] != "Ship MCP" {
		t.Fatalf("body = %#v", fake.cardBody)
	}
	due, _ := fake.cardBody["due_at"].(string)
	if !strings.HasPrefix(due, "2026-12-31T23:59") {
		t.Fatalf("due_at = %v", fake.cardBody["due_at"])
	}
	if tags, _ := fake.cardBody["tag_ids"].([]any); len(tags) != 1 || tags[0] != "t1" {
		t.Fatalf("tag_ids = %#v", fake.cardBody["tag_ids"])
	}
}

func TestUpdateColumnRenamesWithoutReordering(t *testing.T) {
	fake, server := newFakeAPI(t)
	session := newSession(t, server.URL)

	result := callTool(t, session, "update_column", map[string]any{
		"column_id": "col1",
		"title":     "Doing",
	})
	if result.IsError {
		t.Fatalf("tool error: %s", textOf(t, result))
	}
	if fake.moveCalls != 0 {
		t.Fatalf("rename-only call moved the column %d time(s)", fake.moveCalls)
	}
	if !strings.Contains(textOf(t, result), `"title": "Doing"`) {
		t.Fatalf("result = %s", textOf(t, result))
	}

	result = callTool(t, session, "update_column", map[string]any{
		"column_id": "col1",
		"before_id": "col2",
	})
	if result.IsError {
		t.Fatalf("tool error: %s", textOf(t, result))
	}
	if fake.moveCalls != 1 {
		t.Fatalf("move calls = %d, want 1", fake.moveCalls)
	}
}

func TestCreateCardRequiresColumnOrParent(t *testing.T) {
	_, server := newFakeAPI(t)
	session := newSession(t, server.URL)

	result := callTool(t, session, "create_card", map[string]any{
		"board_id": "b1",
		"title":    "No place",
	})
	if !result.IsError {
		t.Fatal("create_card without a location succeeded")
	}
	if !strings.Contains(textOf(t, result), "exactly one of column_id or parent_id") {
		t.Fatalf("error = %q", textOf(t, result))
	}
}

func TestAPIErrorBecomesToolError(t *testing.T) {
	_, server := newFakeAPI(t)
	session := newSession(t, server.URL)

	result := callTool(t, session, "get_card", map[string]any{"card_id": "forbidden"})
	if !result.IsError {
		t.Fatal("get_card did not report an error")
	}
	text := textOf(t, result)
	if !strings.Contains(text, "Forbidden") || !strings.Contains(text, "not a board member") {
		t.Fatalf("error text = %q", text)
	}
}
