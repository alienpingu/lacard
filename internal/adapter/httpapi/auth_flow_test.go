package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alienpingu/lacard/internal/adapter/httpapi"
	"github.com/alienpingu/lacard/internal/adapter/postgres"
	"github.com/alienpingu/lacard/internal/app"
	"github.com/alienpingu/lacard/internal/domain"
	"github.com/alienpingu/lacard/internal/platform/clock"
	"github.com/alienpingu/lacard/internal/platform/id"
	"github.com/alienpingu/lacard/internal/platform/password"
	"github.com/alienpingu/lacard/internal/platform/token"
	"github.com/alienpingu/lacard/internal/testsupport"
	"github.com/google/uuid"
)

const testPassword = "correct horse battery staple"

type userResponse struct {
	User struct {
		ID          string    `json:"id"`
		Email       string    `json:"email"`
		DisplayName string    `json:"display_name"`
		CreatedAt   time.Time `json:"created_at"`
	} `json:"user"`
}

type meResponse struct {
	User struct {
		ID      string `json:"id"`
		Email   string `json:"email"`
		IsAdmin bool   `json:"is_admin"`
	} `json:"user"`
	Auth struct {
		Kind   string   `json:"kind"`
		Scopes []string `json:"scopes"`
	} `json:"auth"`
}

type boardResponse struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Role     string  `json:"role"`
	Version  int64   `json:"version"`
	SpaceID  *string `json:"space_id"`
	MeetURL  string  `json:"meet_url"`
	IssueURL string  `json:"issue_url"`
	Members  []struct {
		UserID string `json:"user_id"`
		Email  string `json:"email"`
		Role   string `json:"role"`
	} `json:"members"`
}

type boardListResponse struct {
	Items []boardResponse `json:"items"`
}

type tokenResponse struct {
	Token     string `json:"token"`
	TokenInfo struct {
		ID     string   `json:"id"`
		Prefix string   `json:"prefix"`
		Scopes []string `json:"scopes"`
	} `json:"token_info"`
}

const (
	testConnectionSecret   = "test-realtime-connection-secret"
	testSubscriptionSecret = "test-realtime-subscription-secret"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	return newTestStack(t, nil).Server
}

type testStack struct {
	Server *httptest.Server
	Store  *postgres.Store
	Hasher app.PasswordHasher
}

var testStacks sync.Map

func newTestStack(t *testing.T, publisher app.Publisher) *testStack {
	t.Helper()

	pool := testsupport.Postgres(t)
	store := postgres.NewStore(pool)

	hasher, err := password.New(password.FastParams())
	if err != nil {
		t.Fatalf("create hasher: %v", err)
	}

	auth, err := app.NewAuthService(app.AuthServiceConfig{
		Users:      store,
		Sessions:   store,
		Tokens:     store,
		Tx:         store,
		Hasher:     hasher,
		TokensGen:  token.Generator{},
		IDs:        id.Generator{},
		Clock:      clock.System{},
		SessionTTL: time.Hour,
		TokenTTL:   24 * time.Hour,
	})
	if err != nil {
		t.Fatalf("create auth service: %v", err)
	}

	spaces, err := app.NewSpaceService(app.SpaceServiceConfig{
		Spaces: store, Boards: store, Users: store, Tx: store,
		IDs: id.Generator{}, Clock: clock.System{},
	})
	if err != nil {
		t.Fatalf("create space service: %v", err)
	}

	invites, err := app.NewInviteService(app.InviteServiceConfig{
		Boards: store, Invites: store, Users: store, Sessions: store,
		Hasher: hasher, TokensGen: token.Generator{}, Tx: store,
		IDs: id.Generator{}, Clock: clock.System{}, SessionTTL: time.Hour,
	})
	if err != nil {
		t.Fatalf("create invite service: %v", err)
	}

	boards, err := app.NewBoardService(app.BoardServiceConfig{
		Boards:    store,
		Spaces:    store,
		Users:     store,
		Tx:        store,
		IDs:       id.Generator{},
		Clock:     clock.System{},
		Publisher: publisher,
	})
	if err != nil {
		t.Fatalf("create board service: %v", err)
	}

	content, err := app.NewContentService(app.ContentServiceConfig{
		Boards:       store,
		Columns:      store,
		Cards:        store,
		Checklists:   store,
		Comments:     store,
		Tags:         store,
		CardTags:     store,
		Tx:           store,
		IDs:          id.Generator{},
		Clock:        clock.System{},
		Publisher:    publisher,
		Templates:    store,
		Spaces:       store,
		PointsCaps:   store,
		CustomFields: store,
	})
	if err != nil {
		t.Fatalf("create content service: %v", err)
	}

	realtime, err := app.NewRealtimeService(app.RealtimeServiceConfig{
		Boards:             store,
		Clock:              clock.System{},
		ConnectionSecret:   testConnectionSecret,
		SubscriptionSecret: testSubscriptionSecret,
		Audience:           "lacard",
	})
	if err != nil {
		t.Fatalf("create realtime service: %v", err)
	}

	chat, err := app.NewChatService(app.ChatServiceConfig{
		Boards:    store,
		Spaces:    store,
		Chats:     store,
		IDs:       id.Generator{},
		Clock:     clock.System{},
		Publisher: publisher,
	})
	if err != nil {
		t.Fatalf("create chat service: %v", err)
	}

	publicURL, err := url.Parse("http://example.test")
	if err != nil {
		t.Fatalf("parse public url: %v", err)
	}

	handler := httpapi.NewRouter(httpapi.Deps{
		Logger:       slog.New(slog.NewTextHandler(io.Discard, nil)),
		Auth:         auth,
		Boards:       boards,
		Content:      content,
		Realtime:     realtime,
		Chat:         chat,
		Spaces:       spaces,
		Invites:      invites,
		PublicURL:    publicURL,
		CookieSecure: false,
	})

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	stack := &testStack{Server: server, Store: store, Hasher: hasher}
	testStacks.Store(server.URL, stack)
	t.Cleanup(func() { testStacks.Delete(server.URL) })
	return stack
}

func newClient(t *testing.T) *http.Client {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("create cookie jar: %v", err)
	}
	return &http.Client{Jar: jar, Timeout: 5 * time.Second}
}

func doJSON(t *testing.T, client *http.Client, method, url string, body any, headers map[string]string) (*http.Response, []byte) {
	t.Helper()

	var reader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal request: %v", err)
		}
		reader = bytes.NewReader(payload)
	}

	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	_ = resp.Body.Close()
	return resp, data
}

func decode[T any](t *testing.T, data []byte) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(data, &value); err != nil {
		t.Fatalf("decode response %q: %v", string(data), err)
	}
	return value
}

func requireStatus(t *testing.T, resp *http.Response, want int) {
	t.Helper()
	if resp.StatusCode != want {
		t.Fatalf("status = %d, want %d", resp.StatusCode, want)
	}
}

func TestAuthAndBoardFlow(t *testing.T) {
	server := newTestServer(t)
	alice := newClient(t)
	aliceEmail := "alice@example.com"

	createTestAccount(t, server, aliceEmail, "Alice", false)
	resp, data := doJSON(t, alice, http.MethodPost, server.URL+"/api/v1/auth/login", map[string]string{
		"email": aliceEmail, "password": testPassword,
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	cookies := resp.Cookies()
	if len(cookies) == 0 || cookies[0].Name != "lacard_session" || !cookies[0].HttpOnly {
		t.Fatalf("expected an HttpOnly lacard_session cookie, got %v", cookies)
	}

	resp, data = doJSON(t, alice, http.MethodGet, server.URL+"/api/v1/auth/me", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	me := decode[meResponse](t, data)
	if me.User.Email != aliceEmail || me.Auth.Kind != "session" {
		t.Fatalf("unexpected me response: %+v", me)
	}

	resp, data = doJSON(t, alice, http.MethodPost, server.URL+"/api/v1/boards", map[string]string{
		"name": "Roadmap",
	}, nil)
	requireStatus(t, resp, http.StatusCreated)
	board := decode[boardResponse](t, data)
	if board.Role != "owner" || board.Name != "Roadmap" || board.ID == "" {
		t.Fatalf("unexpected board: %+v", board)
	}

	resp, data = doJSON(t, alice, http.MethodGet, server.URL+"/api/v1/boards", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	boardList := decode[boardListResponse](t, data)
	if len(boardList.Items) != 1 || boardList.Items[0].ID != board.ID {
		t.Fatalf("unexpected board list: %+v", boardList)
	}

	resp, data = doJSON(t, alice, http.MethodPost, server.URL+"/api/v1/auth/tokens", map[string]string{
		"name": "cli",
	}, nil)
	requireStatus(t, resp, http.StatusCreated)
	createdToken := decode[tokenResponse](t, data)
	if !strings.HasPrefix(createdToken.Token, "lacard_pat_") || createdToken.TokenInfo.Prefix == "" {
		t.Fatalf("unexpected token: %+v", createdToken)
	}

	// A bearer client has no cookies and must authenticate independently.
	bearer := newClient(t)
	resp, data = doJSON(t, bearer, http.MethodGet, server.URL+"/api/v1/auth/me", nil, map[string]string{
		"Authorization": "Bearer " + createdToken.Token,
	})
	requireStatus(t, resp, http.StatusOK)
	tokenMe := decode[meResponse](t, data)
	if tokenMe.Auth.Kind != "token" || tokenMe.User.Email != aliceEmail {
		t.Fatalf("unexpected token identity: %+v", tokenMe)
	}

	// Bob is a separate user and must not see Alice's board yet.
	bob := newClient(t)
	bobEmail := "bob@example.com"
	createTestAccount(t, server, bobEmail, "Bob", false)
	resp, _ = doJSON(t, bob, http.MethodPost, server.URL+"/api/v1/auth/login", map[string]string{
		"email": bobEmail, "password": testPassword,
	}, nil)
	requireStatus(t, resp, http.StatusOK)

	resp, _ = doJSON(t, bob, http.MethodGet, server.URL+"/api/v1/boards/"+board.ID, nil, nil)
	requireStatus(t, resp, http.StatusForbidden)

	resp, _ = doJSON(t, alice, http.MethodPost, server.URL+"/api/v1/boards/"+board.ID+"/members", map[string]string{
		"email": bobEmail,
	}, nil)
	requireStatus(t, resp, http.StatusCreated)

	// A new login must immediately list boards shared while Bob was away.
	resp, _ = doJSON(t, bob, http.MethodPost, server.URL+"/api/v1/auth/logout", nil, nil)
	requireStatus(t, resp, http.StatusNoContent)
	resp, _ = doJSON(t, bob, http.MethodPost, server.URL+"/api/v1/auth/login", map[string]string{
		"email":    bobEmail,
		"password": testPassword,
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	resp, data = doJSON(t, bob, http.MethodGet, server.URL+"/api/v1/boards", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	bobBoards := decode[boardListResponse](t, data)
	if len(bobBoards.Items) != 1 || bobBoards.Items[0].ID != board.ID || bobBoards.Items[0].Role != "member" {
		t.Fatalf("shared board missing after login: %+v", bobBoards.Items)
	}

	resp, data = doJSON(t, bob, http.MethodGet, server.URL+"/api/v1/boards/"+board.ID, nil, nil)
	requireStatus(t, resp, http.StatusOK)
	bobView := decode[boardResponse](t, data)
	if bobView.Role != "member" || len(bobView.Members) != 2 {
		t.Fatalf("unexpected member view: %+v", bobView)
	}

	bobID := ""
	for _, member := range bobView.Members {
		if member.Email == bobEmail {
			bobID = member.UserID
		}
	}
	if bobID == "" {
		t.Fatalf("bob is missing from members: %+v", bobView.Members)
	}

	resp, _ = doJSON(t, bob, http.MethodPatch, server.URL+"/api/v1/boards/"+board.ID, map[string]string{"name": "Hijacked"}, nil)
	requireStatus(t, resp, http.StatusForbidden)
	resp, _ = doJSON(t, bob, http.MethodDelete, server.URL+"/api/v1/boards/"+board.ID, nil, nil)
	requireStatus(t, resp, http.StatusForbidden)

	resp, _ = doJSON(t, alice, http.MethodDelete, server.URL+"/api/v1/boards/"+board.ID+"/members/"+bobID, nil, nil)
	requireStatus(t, resp, http.StatusNoContent)

	resp, _ = doJSON(t, bob, http.MethodGet, server.URL+"/api/v1/boards/"+board.ID, nil, nil)
	requireStatus(t, resp, http.StatusForbidden)

	// Revoking the token used by the bearer client takes effect immediately.
	resp, _ = doJSON(t, bearer, http.MethodDelete, server.URL+"/api/v1/auth/tokens/"+createdToken.TokenInfo.ID, nil, map[string]string{
		"Authorization": "Bearer " + createdToken.Token,
	})
	requireStatus(t, resp, http.StatusNoContent)

	resp, _ = doJSON(t, bearer, http.MethodGet, server.URL+"/api/v1/auth/me", nil, map[string]string{
		"Authorization": "Bearer " + createdToken.Token,
	})
	requireStatus(t, resp, http.StatusUnauthorized)

	// Logout clears the cookie, so the session no longer authenticates.
	resp, _ = doJSON(t, alice, http.MethodPost, server.URL+"/api/v1/auth/logout", nil, nil)
	requireStatus(t, resp, http.StatusNoContent)

	resp, _ = doJSON(t, alice, http.MethodGet, server.URL+"/api/v1/auth/me", nil, nil)
	requireStatus(t, resp, http.StatusUnauthorized)
}

func TestPasswordTokenAndWrongPassword(t *testing.T) {
	server := newTestServer(t)

	email := "cli@example.com"
	createTestAccount(t, server, email, "CLI", false)

	resp, _ := doJSON(t, newClient(t), http.MethodPost, server.URL+"/api/v1/auth/token", map[string]string{
		"email":    email,
		"password": "wrong password entirely",
		"name":     "laptop",
	}, nil)
	requireStatus(t, resp, http.StatusUnauthorized)

	resp, data := doJSON(t, newClient(t), http.MethodPost, server.URL+"/api/v1/auth/token", map[string]string{
		"email":    email,
		"password": testPassword,
		"name":     "laptop",
	}, nil)
	requireStatus(t, resp, http.StatusCreated)
	token := decode[tokenResponse](t, data)
	if !strings.HasPrefix(token.Token, "lacard_pat_") {
		t.Fatalf("unexpected token: %+v", token)
	}

	resp, _ = doJSON(t, newClient(t), http.MethodGet, server.URL+"/api/v1/auth/me", nil, map[string]string{
		"Authorization": "Bearer " + token.Token,
	})
	requireStatus(t, resp, http.StatusOK)
}

func TestLoginRateLimit(t *testing.T) {
	server := newTestServer(t)
	client := newClient(t)

	for i := 0; i < 10; i++ {
		resp, _ := doJSON(t, client, http.MethodPost, server.URL+"/api/v1/auth/login", map[string]string{
			"email":    "missing@example.com",
			"password": "wrong-password",
		}, nil)
		requireStatus(t, resp, http.StatusUnauthorized)
	}

	resp, _ := doJSON(t, client, http.MethodPost, server.URL+"/api/v1/auth/login", map[string]string{
		"email":    "missing@example.com",
		"password": "wrong-password",
	}, nil)
	requireStatus(t, resp, http.StatusTooManyRequests)
}

func TestCSRFOriginCheck(t *testing.T) {
	server := newTestServer(t)
	alice := newClient(t)
	createTestAccount(t, server, "csrf@example.com", "CSRF", false)
	resp, _ := doJSON(t, alice, http.MethodPost, server.URL+"/api/v1/auth/login", map[string]string{
		"email": "csrf@example.com", "password": testPassword,
	}, nil)
	requireStatus(t, resp, http.StatusOK)

	// A cookie-authenticated write from a foreign origin is rejected.
	resp, _ = doJSON(t, alice, http.MethodPost, server.URL+"/api/v1/boards", map[string]string{
		"name": "Evil",
	}, map[string]string{"Origin": "https://evil.example"})
	requireStatus(t, resp, http.StatusForbidden)

	// A same-origin write is allowed.
	resp, _ = doJSON(t, alice, http.MethodPost, server.URL+"/api/v1/boards", map[string]string{
		"name": "Legit",
	}, map[string]string{"Origin": "http://example.test"})
	requireStatus(t, resp, http.StatusCreated)

	// The actual request host is also accepted, even when it differs from
	// LACARD_PUBLIC_URL (e.g. 127.0.0.1 during local development).
	resp, _ = doJSON(t, alice, http.MethodPost, server.URL+"/api/v1/boards", map[string]string{
		"name": "Localhost",
	}, map[string]string{"Origin": server.URL})
	requireStatus(t, resp, http.StatusCreated)
}

func TestOpenAPIListsRoutes(t *testing.T) {
	server := newTestServer(t)

	resp, data := doJSON(t, newClient(t), http.MethodGet, server.URL+"/api/openapi.json", nil, nil)
	requireStatus(t, resp, http.StatusOK)

	var spec struct {
		Servers []struct {
			URL string `json:"url"`
		} `json:"servers"`
		Paths map[string]any `json:"paths"`
	}
	if err := json.Unmarshal(data, &spec); err != nil {
		t.Fatalf("decode openapi: %v", err)
	}
	if len(spec.Servers) != 1 || spec.Servers[0].URL != "/api" {
		t.Fatalf("unexpected servers: %+v", spec.Servers)
	}
	for _, path := range []string{
		"/v1/auth/login",
		"/v1/boards",
		"/v1/boards/{boardID}",
		"/v1/boards/{boardID}/snapshot",
		"/v1/boards/{boardID}/cards",
		"/v1/cards/{cardID}",
		"/v1/columns/{columnID}",
	} {
		if _, ok := spec.Paths[path]; !ok {
			t.Errorf("openapi is missing %s", path)
		}
	}
}

func TestResponsesHaveNoSchemaLinks(t *testing.T) {
	server := newTestServer(t)
	client := newClient(t)
	createTestAccount(t, server, "schema@example.com", "Schema", false)
	resp, _ := doJSON(t, client, http.MethodPost, server.URL+"/api/v1/auth/login", map[string]string{
		"email": "schema@example.com", "password": testPassword,
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	resp, data := doJSON(t, client, http.MethodGet, server.URL+"/api/v1/boards", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	if strings.Contains(string(data), "$schema") {
		t.Fatalf("response contains $schema: %s", data)
	}
	if link := resp.Header.Get("Link"); link != "" {
		t.Fatalf("response contains a Link header: %s", link)
	}
}

func createTestAccount(t *testing.T, server *httptest.Server, email, name string, admin bool) string {
	t.Helper()
	value, ok := testStacks.Load(server.URL)
	if !ok {
		t.Fatalf("missing test stack for %s", server.URL)
	}
	stack := value.(*testStack)
	hash, err := stack.Hasher.Hash(testPassword)
	if err != nil {
		t.Fatalf("hash test password: %v", err)
	}
	id := uuid.New()
	now := time.Now().UTC()
	user := domain.User{
		ID: id, Email: email, DisplayName: name, PasswordHash: hash,
		IsAdmin: admin, CreatedAt: now, UpdatedAt: now,
	}
	if err := stack.Store.CreateUser(context.Background(), user); err != nil {
		t.Fatalf("create test account: %v", err)
	}
	return id.String()
}
