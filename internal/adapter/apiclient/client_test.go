package apiclient_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alienpingu/lacard/internal/adapter/apiclient"
)

func TestListBoardsSendsAuthorization(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/boards" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer lacard_pat_test" {
			t.Errorf("Authorization = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"items":[{"id":"b1","name":"Board","role":"owner","version":3}]}`))
	}))
	t.Cleanup(server.Close)

	client, err := apiclient.New(apiclient.Config{BaseURL: server.URL, Token: "lacard_pat_test"})
	if err != nil {
		t.Fatalf("new client: %v", err)
	}
	boards, err := client.ListBoards(context.Background())
	if err != nil {
		t.Fatalf("list boards: %v", err)
	}
	if len(boards) != 1 || boards[0].ID != "b1" || boards[0].Version != 3 {
		t.Fatalf("boards = %#v", boards)
	}
}

func TestCardFilterEncodesQuery(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		if query.Get("due") != "today" || query.Get("tz") != "Europe/Rome" || query.Get("done") != "false" {
			t.Errorf("query = %v", query)
		}
		if query.Get("limit") != "25" {
			t.Errorf("limit = %q", query.Get("limit"))
		}
		_, _ = w.Write([]byte(`{"items":[]}`))
	}))
	t.Cleanup(server.Close)

	client, err := apiclient.New(apiclient.Config{BaseURL: server.URL})
	if err != nil {
		t.Fatalf("new client: %v", err)
	}
	done := false
	_, err = client.MyCards(context.Background(), apiclient.CardFilter{
		Due:      "today",
		Timezone: "Europe/Rome",
		Done:     &done,
		Limit:    25,
	})
	if err != nil {
		t.Fatalf("my cards: %v", err)
	}
}

func TestProblemDetailsBecomeAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/problem+json")
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"title":"Forbidden","detail":"not a board member","status":403}`))
	}))
	t.Cleanup(server.Close)

	client, err := apiclient.New(apiclient.Config{BaseURL: server.URL})
	if err != nil {
		t.Fatalf("new client: %v", err)
	}
	_, err = client.GetBoard(context.Background(), "b1")
	var apiErr *apiclient.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %v, want APIError", err)
	}
	if apiErr.Status != http.StatusForbidden || apiErr.Detail != "not a board member" {
		t.Fatalf("api error = %#v", apiErr)
	}
	if err.Error() != "Forbidden: not a board member" {
		t.Fatalf("message = %q", err.Error())
	}
}

func TestDeleteAcceptsNoContent(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/cards/c1" {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)

	client, err := apiclient.New(apiclient.Config{BaseURL: server.URL})
	if err != nil {
		t.Fatalf("new client: %v", err)
	}
	if err := client.DeleteCard(context.Background(), "c1"); err != nil {
		t.Fatalf("delete card: %v", err)
	}
}

func TestNewRejectsInvalidBaseURL(t *testing.T) {
	for _, raw := range []string{"", "localhost:8080", "ftp://example.com"} {
		if _, err := apiclient.New(apiclient.Config{BaseURL: raw}); err == nil {
			t.Fatalf("New(%q) succeeded, want error", raw)
		}
	}
}
