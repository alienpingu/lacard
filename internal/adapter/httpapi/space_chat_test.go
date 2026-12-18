package httpapi_test

import (
	"net/http"
	"testing"
)

func TestSpaceChatIsolationUnreadAndRealtime(t *testing.T) {
	publisher := &fakePublisher{}
	stack := newTestStack(t, publisher)
	server := stack.Server

	alice, _ := registerUser(t, server, "alice@spacechat.test", "Alice")
	bob, _ := registerUser(t, server, "bob@spacechat.test", "Bob")
	stranger, _ := registerUser(t, server, "stranger@spacechat.test", "Stranger")

	resp, data := doJSON(t, alice, http.MethodPost, server.URL+"/api/v1/spaces", map[string]string{"name": "Chat space"}, nil)
	requireStatus(t, resp, http.StatusCreated)
	space := decode[struct {
		ID string `json:"id"`
	}](t, data)

	resp, _ = doJSON(t, alice, http.MethodPost, server.URL+"/api/v1/spaces/"+space.ID+"/members", map[string]string{
		"email": "bob@spacechat.test",
	}, nil)
	requireStatus(t, resp, http.StatusCreated)

	boardID := createBoard(t, alice, server, "Chat board")

	resp, data = doJSON(t, alice, http.MethodPost, server.URL+"/api/v1/spaces/"+space.ID+"/chat", map[string]string{
		"body": "hello space",
	}, nil)
	requireStatus(t, resp, http.StatusCreated)
	message := decode[struct {
		ID      string  `json:"id"`
		SpaceID *string `json:"space_id"`
		BoardID *string `json:"board_id"`
		Body    string  `json:"body"`
	}](t, data)
	if message.SpaceID == nil || *message.SpaceID != space.ID || message.BoardID != nil || message.Body != "hello space" {
		t.Fatalf("space message = %+v", message)
	}

	resp, data = doJSON(t, bob, http.MethodGet, server.URL+"/api/v1/spaces/"+space.ID+"/chat?limit=50", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	page := decode[struct {
		Messages []struct {
			ID      string `json:"id"`
			SpaceID string `json:"space_id"`
			Body    string `json:"body"`
		} `json:"messages"`
		Unread int `json:"unread"`
	}](t, data)
	if len(page.Messages) != 1 || page.Messages[0].Body != "hello space" || page.Messages[0].SpaceID != space.ID {
		t.Fatalf("space page = %+v", page)
	}
	if page.Unread != 1 {
		t.Fatalf("unread = %d, want 1", page.Unread)
	}

	resp, _ = doJSON(t, bob, http.MethodPost, server.URL+"/api/v1/spaces/"+space.ID+"/chat/read", nil, nil)
	requireStatus(t, resp, http.StatusNoContent)
	resp, data = doJSON(t, bob, http.MethodGet, server.URL+"/api/v1/spaces/"+space.ID+"/chat?limit=50", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	afterRead := decode[struct {
		Unread int `json:"unread"`
	}](t, data)
	if afterRead.Unread != 0 {
		t.Fatalf("unread after read = %d", afterRead.Unread)
	}

	// Board chat stays separate from space chat.
	resp, _ = doJSON(t, alice, http.MethodPost, server.URL+"/api/v1/boards/"+boardID+"/chat", map[string]string{
		"body": "board only",
	}, nil)
	requireStatus(t, resp, http.StatusCreated)
	resp, data = doJSON(t, bob, http.MethodGet, server.URL+"/api/v1/spaces/"+space.ID+"/chat?limit=50", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	spaceAgain := decode[struct {
		Messages []struct {
			Body string `json:"body"`
		} `json:"messages"`
	}](t, data)
	if len(spaceAgain.Messages) != 1 || spaceAgain.Messages[0].Body != "hello space" {
		t.Fatalf("space chat mixed with board chat: %+v", spaceAgain.Messages)
	}

	// Non-members cannot read or post.
	resp, _ = doJSON(t, stranger, http.MethodGet, server.URL+"/api/v1/spaces/"+space.ID+"/chat", nil, nil)
	requireStatus(t, resp, http.StatusForbidden)
	resp, _ = doJSON(t, stranger, http.MethodPost, server.URL+"/api/v1/spaces/"+space.ID+"/chat", map[string]string{
		"body": "intrusion",
	}, nil)
	requireStatus(t, resp, http.StatusForbidden)

	// Realtime: a space chat message is pushed to space members' user channels.
	foundAlice := false
	for _, event := range publisher.userEvents {
		if event.Type == "space.chat.message" {
			foundAlice = true
		}
	}
	if !foundAlice {
		t.Fatalf("no space chat user events published: %#v", publisher.userEvents)
	}
}
