package httpapi_test

import (
	"net/http"
	"strings"
	"testing"
)

func TestProfileAvatarURLFlow(t *testing.T) {
	server := newTestServer(t)
	createTestAccount(t, server, "avatar@example.com", "Alice", false)
	client := loginAs(t, server.URL, "avatar@example.com")

	avatar := "https://images.example.com/alice.png"
	resp, data := doJSON(t, client, http.MethodPatch, server.URL+"/api/v1/auth/me", map[string]string{
		"avatar_url": avatar,
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	profile := decode[struct {
		User struct {
			AvatarURL string `json:"avatar_url"`
		} `json:"user"`
	}](t, data)
	if profile.User.AvatarURL != avatar {
		t.Fatalf("profile avatar_url = %q, want %q", profile.User.AvatarURL, avatar)
	}

	resp, data = doJSON(t, client, http.MethodGet, server.URL+"/api/v1/auth/me", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	me := decode[struct {
		User struct {
			AvatarURL string `json:"avatar_url"`
		} `json:"user"`
	}](t, data)
	if me.User.AvatarURL != avatar {
		t.Fatalf("me avatar_url = %q", me.User.AvatarURL)
	}

	for _, invalid := range []string{"ftp://example.com/a.png", "not-a-url", "https://example.com/" + strings.Repeat("a", 2100)} {
		resp, _ = doJSON(t, client, http.MethodPatch, server.URL+"/api/v1/auth/me", map[string]string{
			"avatar_url": invalid,
		}, nil)
		requireStatus(t, resp, http.StatusUnprocessableEntity)
	}

	boardID := createBoard(t, client, server, "Avatar board")
	column := createColumn(t, client, server, boardID, "Todo")
	card := createCard(t, client, server, boardID, map[string]any{
		"title": "Avatar card", "column_id": column.ID, "estimate": 2,
	})
	comment := createComment(t, client, server, card.ID, "hello")
	if comment.AuthorAvatarURL != avatar {
		t.Fatalf("comment author avatar = %q", comment.AuthorAvatarURL)
	}
	comments := listComments(t, client, server, card.ID)
	if len(comments) != 1 || comments[0].AuthorAvatarURL != avatar {
		t.Fatalf("listed comments = %+v", comments)
	}

	resp, data = doJSON(t, client, http.MethodPost, server.URL+"/api/v1/boards/"+boardID+"/chat", map[string]string{
		"body": "chat hello",
	}, nil)
	requireStatus(t, resp, http.StatusCreated)
	message := decode[struct {
		AuthorAvatarURL string `json:"author_avatar_url"`
	}](t, data)
	if message.AuthorAvatarURL != avatar {
		t.Fatalf("chat author avatar = %q", message.AuthorAvatarURL)
	}

	resp, data = doJSON(t, client, http.MethodGet, server.URL+"/api/v1/boards/"+boardID+"/snapshot", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	snapshot := decode[struct {
		Members []struct {
			AvatarURL string `json:"avatar_url"`
		} `json:"members"`
	}](t, data)
	if len(snapshot.Members) != 1 || snapshot.Members[0].AvatarURL != avatar {
		t.Fatalf("snapshot members = %+v", snapshot.Members)
	}

	resp, data = doJSON(t, client, http.MethodPatch, server.URL+"/api/v1/auth/me", map[string]string{
		"avatar_url": "",
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	cleared := decode[struct {
		User struct {
			AvatarURL string `json:"avatar_url"`
		} `json:"user"`
	}](t, data)
	if cleared.User.AvatarURL != "" {
		t.Fatalf("cleared avatar = %q", cleared.User.AvatarURL)
	}
}
