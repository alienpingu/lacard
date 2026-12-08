package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

const testToken = "lacard_pat_cli_token"

func newFakeAPI(t *testing.T) (*httptest.Server, *int) {
	t.Helper()
	deleteCalls := 0
	mux := http.NewServeMux()

	requireAuth := func(w http.ResponseWriter, r *http.Request) bool {
		if r.Header.Get("Authorization") != "Bearer "+testToken {
			w.WriteHeader(http.StatusUnauthorized)
			return false
		}
		return true
	}

	mux.HandleFunc("POST /api/v1/auth/token", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body.Email != "alice@example.com" || body.Password != "secret" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"title":"Unauthorized","detail":"invalid credentials"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{
			"token":"` + testToken + `",
			"token_info":{"id":"t1","prefix":"lacard_pat_cli...","scopes":["read","write"],"created_at":"2026-01-01T00:00:00Z"},
			"user":{"id":"u1","email":"alice@example.com","display_name":"Alice","created_at":"2026-01-01T00:00:00Z"}
		}`))
	})

	mux.HandleFunc("GET /api/v1/auth/me", func(w http.ResponseWriter, r *http.Request) {
		if !requireAuth(w, r) {
			return
		}
		_, _ = w.Write([]byte(`{
			"user":{"id":"u1","email":"alice@example.com","display_name":"Alice","created_at":"2026-01-01T00:00:00Z"},
			"auth":{"kind":"token","scopes":["read","write"]}
		}`))
	})

	mux.HandleFunc("GET /api/v1/boards", func(w http.ResponseWriter, r *http.Request) {
		if !requireAuth(w, r) {
			return
		}
		_, _ = w.Write([]byte(`{"items":[{"id":"b1","name":"Roadmap","role":"owner","version":2}]}`))
	})

	mux.HandleFunc("GET /api/v1/cards/c1/comments", func(w http.ResponseWriter, r *http.Request) {
		if !requireAuth(w, r) {
			return
		}
		_, _ = w.Write([]byte(`{"items":[{"id":"cm1","board_id":"b1","card_id":"c1","author_id":"u1","author_name":"Alice","author_email":"alice@example.com","body":"hello","created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z"}]}`))
	})

	mux.HandleFunc("POST /api/v1/cards/c1/comments", func(w http.ResponseWriter, r *http.Request) {
		if !requireAuth(w, r) {
			return
		}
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

	mux.HandleFunc("DELETE /api/v1/boards/b1", func(w http.ResponseWriter, r *http.Request) {
		if !requireAuth(w, r) {
			return
		}
		deleteCalls++
		w.WriteHeader(http.StatusNoContent)
	})

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server, &deleteCalls
}

func runCLI(t *testing.T, args []string, stdin string) (string, error) {
	t.Helper()
	root := newRootCmd()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	if stdin != "" {
		root.SetIn(strings.NewReader(stdin))
	}
	root.SetArgs(args)
	err := root.Execute()
	return out.String(), err
}

func TestLoginStoresTokenAndStatusWorks(t *testing.T) {
	server, _ := newFakeAPI(t)
	config := filepath.Join(t.TempDir(), "config.json")

	output, err := runCLI(t, []string{
		"--config", config, "--url", server.URL,
		"auth", "login", "--email", "alice@example.com", "--password-stdin",
	}, "secret\n")
	if err != nil {
		t.Fatalf("login: %v\n%s", err, output)
	}
	if !strings.Contains(output, "Logged in as Alice") {
		t.Fatalf("login output = %q", output)
	}
	stored, err := loadConfig(config)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if stored.Token != testToken || stored.URL != server.URL {
		t.Fatalf("stored config = %#v", stored)
	}

	output, err = runCLI(t, []string{"--config", config, "auth", "status"}, "")
	if err != nil {
		t.Fatalf("status: %v\n%s", err, output)
	}
	if !strings.Contains(output, "alice@example.com") || !strings.Contains(output, "token (read, write)") {
		t.Fatalf("status output = %q", output)
	}
}

func TestBoardsListJSONAndDeleteGuard(t *testing.T) {
	server, deleteCalls := newFakeAPI(t)
	config := filepath.Join(t.TempDir(), "config.json")
	if err := saveConfig(config, storedConfig{URL: server.URL, Token: testToken}); err != nil {
		t.Fatalf("save config: %v", err)
	}

	output, err := runCLI(t, []string{"--config", config, "--json", "boards", "list"}, "")
	if err != nil {
		t.Fatalf("boards list: %v\n%s", err, output)
	}
	var listed struct {
		Items []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"items"`
	}
	if err := json.Unmarshal([]byte(output), &listed); err != nil {
		t.Fatalf("decode output %q: %v", output, err)
	}
	if len(listed.Items) != 1 || listed.Items[0].ID != "b1" || listed.Items[0].Name != "Roadmap" {
		t.Fatalf("boards = %#v", listed.Items)
	}

	if _, err := runCLI(t, []string{"--config", config, "boards", "delete", "b1"}, ""); err == nil {
		t.Fatal("delete without --yes succeeded")
	}
	if *deleteCalls != 0 {
		t.Fatalf("delete calls = %d, want 0", *deleteCalls)
	}

	output, err = runCLI(t, []string{"--config", config, "boards", "delete", "b1", "--yes"}, "")
	if err != nil {
		t.Fatalf("delete with --yes: %v\n%s", err, output)
	}
	if *deleteCalls != 1 {
		t.Fatalf("delete calls = %d, want 1", *deleteCalls)
	}
}

func TestCommentsListAndAdd(t *testing.T) {
	server, _ := newFakeAPI(t)
	config := filepath.Join(t.TempDir(), "config.json")
	if err := saveConfig(config, storedConfig{URL: server.URL, Token: testToken}); err != nil {
		t.Fatalf("save config: %v", err)
	}

	output, err := runCLI(t, []string{"--config", config, "comments", "list", "c1"}, "")
	if err != nil {
		t.Fatalf("comments list: %v\n%s", err, output)
	}
	if !strings.Contains(output, "hello") || !strings.Contains(output, "Alice") {
		t.Fatalf("comments output = %q", output)
	}

	output, err = runCLI(t, []string{"--config", config, "comments", "add", "c1", "new comment"}, "")
	if err != nil {
		t.Fatalf("comments add: %v\n%s", err, output)
	}
	if !strings.Contains(output, "Added comment cm2") {
		t.Fatalf("comments add output = %q", output)
	}
}

func TestStatusWithoutTokenFails(t *testing.T) {
	server, _ := newFakeAPI(t)
	config := filepath.Join(t.TempDir(), "missing.json")
	_, err := runCLI(t, []string{"--config", config, "--url", server.URL, "auth", "status"}, "")
	if err == nil || !strings.Contains(err.Error(), "not logged in") {
		t.Fatalf("error = %v", err)
	}
}
