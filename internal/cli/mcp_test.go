package cli

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type staticBearerTransport struct {
	token string
}

func (t staticBearerTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	clone := request.Clone(request.Context())
	clone.Header.Set("Authorization", "Bearer "+t.token)
	return http.DefaultTransport.RoundTrip(clone)
}

func TestMCPHTTPServesAuthenticatedSessions(t *testing.T) {
	apiServer, _ := newFakeAPI(t)
	opts := &globalOptions{url: apiServer.URL}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))

	httpServer := httptest.NewServer(newMCPHTTPHandler(opts, log))
	t.Cleanup(httpServer.Close)

	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "test", Version: "1"}, nil)
	transport := &mcpsdk.StreamableClientTransport{
		Endpoint:             httpServer.URL,
		HTTPClient:           &http.Client{Transport: staticBearerTransport{token: testToken}},
		MaxRetries:           -1,
		DisableStandaloneSSE: true,
	}
	session, err := client.Connect(context.Background(), transport, nil)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() { _ = session.Close() })

	tools, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("list tools: %v", err)
	}
	if len(tools.Tools) == 0 {
		t.Fatal("no tools returned")
	}

	result, err := session.CallTool(context.Background(), &mcpsdk.CallToolParams{
		Name:      "list_boards",
		Arguments: map[string]any{},
	})
	if err != nil {
		t.Fatalf("call list_boards: %v", err)
	}
	if result.IsError {
		t.Fatalf("tool error: %#v", result.Content)
	}
}

func TestMCPHTTPRejectsMissingToken(t *testing.T) {
	apiServer, _ := newFakeAPI(t)
	opts := &globalOptions{url: apiServer.URL}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))

	httpServer := httptest.NewServer(newMCPHTTPHandler(opts, log))
	t.Cleanup(httpServer.Close)

	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "test", Version: "1"}, nil)
	transport := &mcpsdk.StreamableClientTransport{
		Endpoint:             httpServer.URL,
		MaxRetries:           -1,
		DisableStandaloneSSE: true,
	}
	if session, err := client.Connect(context.Background(), transport, nil); err == nil {
		_ = session.Close()
		t.Fatal("connect without a bearer token succeeded")
	}
}

func TestBearerToken(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	if token := bearerToken(request); token != "" {
		t.Fatalf("token = %q, want empty", token)
	}
	request.Header.Set("Authorization", "bearer   lacard_pat_x ")
	if token := bearerToken(request); token != "lacard_pat_x" {
		t.Fatalf("token = %q", token)
	}
	request.Header.Set("Authorization", "Basic abc")
	if token := bearerToken(request); token != "" {
		t.Fatalf("token = %q, want empty", token)
	}
}
