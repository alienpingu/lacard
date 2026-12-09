package httpapi_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/alienpingu/lacard/internal/app"
)

type realtimeTokenResponse struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
}

// fakePublisher records events published by the service layer.
type fakePublisher struct {
	mu         sync.Mutex
	events     []app.BoardEvent
	userEvents []app.UserEvent
}

func (p *fakePublisher) PublishBoard(_ context.Context, event app.BoardEvent) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.events = append(p.events, event)
	return nil
}

func (p *fakePublisher) PublishUser(_ context.Context, event app.UserEvent) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.userEvents = append(p.userEvents, event)
	return nil
}

func (p *fakePublisher) all() []app.BoardEvent {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]app.BoardEvent(nil), p.events...)
}

func TestRealtimeTokens(t *testing.T) {
	stack := newTestStack(t, nil)
	server := stack.Server

	alice, aliceID := registerUser(t, server, "alice@realtime.test", "Alice")
	bob, bobID := registerUser(t, server, "bob@realtime.test", "Bob")
	boardID := createBoard(t, alice, server, "Realtime board")

	connection := issueConnectionToken(t, alice, server)
	connectionClaims := parseClaims(t, connection, testConnectionSecret)
	if connectionClaims["sub"] != aliceID {
		t.Fatalf("connection sub = %v, want %s", connectionClaims["sub"], aliceID)
	}
	if connectionClaims["aud"] != "lacard" {
		t.Fatalf("connection aud = %v, want lacard", connectionClaims["aud"])
	}
	info, ok := connectionClaims["info"].(map[string]any)
	if !ok || info["display_name"] != "Alice" {
		t.Fatalf("connection info = %#v", connectionClaims["info"])
	}

	boardToken := issueSubscriptionToken(t, alice, server, "board:"+boardID)
	boardClaims := parseClaims(t, boardToken, testSubscriptionSecret)
	if boardClaims["channel"] != "board:"+boardID || boardClaims["sub"] != aliceID {
		t.Fatalf("board claims = %#v", boardClaims)
	}

	// A non-member cannot subscribe to a board channel.
	resp, _ := doJSON(t, bob, http.MethodPost, server.URL+"/api/v1/realtime/subscription-token", map[string]string{
		"channel": "board:" + boardID,
	}, nil)
	requireStatus(t, resp, http.StatusForbidden)

	// Users may only subscribe to their own personal channel.
	issueSubscriptionToken(t, bob, server, "user:"+bobID)
	resp, _ = doJSON(t, bob, http.MethodPost, server.URL+"/api/v1/realtime/subscription-token", map[string]string{
		"channel": "user:" + aliceID,
	}, nil)
	requireStatus(t, resp, http.StatusForbidden)

	// Malformed and unsupported channels are validation errors.
	for _, channel := range []string{"", "board:", "board:not-a-uuid", "team:" + boardID} {
		resp, _ = doJSON(t, alice, http.MethodPost, server.URL+"/api/v1/realtime/subscription-token", map[string]string{
			"channel": channel,
		}, nil)
		requireStatus(t, resp, http.StatusUnprocessableEntity)
	}

	// Tokens require authentication.
	anonymous := newClient(t)
	resp, _ = doJSON(t, anonymous, http.MethodPost, server.URL+"/api/v1/realtime/connection-token", nil, nil)
	requireStatus(t, resp, http.StatusUnauthorized)
}

func TestRealtimePublishesBoardEvents(t *testing.T) {
	publisher := &fakePublisher{}
	stack := newTestStack(t, publisher)
	server := stack.Server

	alice, aliceID := registerUser(t, server, "alice@events.test", "Alice")
	boardID := createBoard(t, alice, server, "Events board")
	column := createColumn(t, alice, server, boardID, "Todo")

	resp, data := doJSON(t, alice, http.MethodPost, server.URL+"/api/v1/boards/"+boardID+"/cards", map[string]string{
		"title":     "First card",
		"column_id": column.ID,
	}, nil)
	requireStatus(t, resp, http.StatusCreated)
	card := decode[cardResponse](t, data)

	resp, data = doJSON(t, alice, http.MethodGet, server.URL+"/api/v1/boards/"+boardID+"/snapshot", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	snapshot := decode[snapshotResponse](t, data)

	events := publisher.all()
	if len(events) != 2 {
		t.Fatalf("published %d events, want 2: %#v", len(events), events)
	}

	columnEvent, cardEvent := events[0], events[1]
	if columnEvent.Type != app.EventColumnCreated || columnEvent.BoardID.String() != boardID {
		t.Fatalf("column event = %#v", columnEvent)
	}
	if columnEvent.ActorID.String() != aliceID || columnEvent.V != 1 {
		t.Fatalf("column event envelope = %#v", columnEvent)
	}
	if columnEvent.BoardVersion >= cardEvent.BoardVersion {
		t.Fatalf("board versions did not increase: %d then %d", columnEvent.BoardVersion, cardEvent.BoardVersion)
	}
	if cardEvent.Type != app.EventCardCreated || cardEvent.BoardID.String() != boardID {
		t.Fatalf("card event = %#v", cardEvent)
	}
	if cardEvent.Data["card_id"] != card.ID || cardEvent.Data["column_id"] != column.ID {
		t.Fatalf("card event data = %#v", cardEvent.Data)
	}
	if cardEvent.BoardVersion != snapshot.Board.Version {
		t.Fatalf("event version %d != snapshot version %d", cardEvent.BoardVersion, snapshot.Board.Version)
	}
}

func issueConnectionToken(t *testing.T, client *http.Client, server *httptest.Server) string {
	t.Helper()
	resp, data := doJSON(t, client, http.MethodPost, server.URL+"/api/v1/realtime/connection-token", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	return decode[realtimeTokenResponse](t, data).Token
}

func issueSubscriptionToken(t *testing.T, client *http.Client, server *httptest.Server, channel string) string {
	t.Helper()
	resp, data := doJSON(t, client, http.MethodPost, server.URL+"/api/v1/realtime/subscription-token", map[string]string{
		"channel": channel,
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	return decode[realtimeTokenResponse](t, data).Token
}

func parseClaims(t *testing.T, raw, secret string) jwt.MapClaims {
	t.Helper()
	claims := jwt.MapClaims{}
	token, err := jwt.ParseWithClaims(raw, claims, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			t.Fatalf("unexpected signing method %v", token.Header["alg"])
		}
		return []byte(secret), nil
	})
	if err != nil {
		t.Fatalf("parse token: %v", err)
	}
	if !token.Valid {
		t.Fatalf("token is not valid")
	}
	return claims
}
