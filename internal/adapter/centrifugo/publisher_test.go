package centrifugo_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/adapter/centrifugo"
	"github.com/alienpingu/lacard/internal/app"
)

func TestPublisherSendsCentrifugoRequest(t *testing.T) {
	type request struct {
		Method string `json:"method"`
		Params struct {
			Channel string         `json:"channel"`
			Data    app.BoardEvent `json:"data"`
		} `json:"params"`
	}

	received := make(chan request, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/api" {
			t.Errorf("path = %s, want /api", r.URL.Path)
		}
		if key := r.Header.Get("X-API-Key"); key != "secret" {
			t.Errorf("X-API-Key = %q, want secret", key)
		}
		var body request
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode body: %v", err)
		}
		received <- body
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"result":{}}`)
	}))
	t.Cleanup(server.Close)

	publisher := centrifugo.NewPublisher(server.URL, "secret", slog.New(slog.NewTextHandler(io.Discard, nil)))
	boardID := uuid.New()
	actorID := uuid.New()
	err := publisher.PublishBoard(context.Background(), app.BoardEvent{
		V:            1,
		Type:         app.EventCardCreated,
		BoardID:      boardID,
		BoardVersion: 7,
		ActorID:      actorID,
	})
	if err != nil {
		t.Fatalf("publish: %v", err)
	}

	body := <-received
	if body.Method != "publish" {
		t.Fatalf("method = %q, want publish", body.Method)
	}
	if body.Params.Channel != "board:"+boardID.String() {
		t.Fatalf("channel = %q", body.Params.Channel)
	}
	if body.Params.Data.Type != app.EventCardCreated || body.Params.Data.BoardVersion != 7 {
		t.Fatalf("data = %#v", body.Params.Data)
	}
}

func TestPublisherReportsHTTPErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"error":{"message":"denied"}}`, http.StatusForbidden)
	}))
	t.Cleanup(server.Close)

	publisher := centrifugo.NewPublisher(server.URL, "secret", slog.New(slog.NewTextHandler(io.Discard, nil)))
	err := publisher.PublishBoard(context.Background(), app.BoardEvent{BoardID: uuid.New()})
	if err == nil {
		t.Fatal("expected a publish error")
	}
}
