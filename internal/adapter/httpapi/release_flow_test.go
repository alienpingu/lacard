package httpapi_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func loginAs(t *testing.T, serverURL, email string) *http.Client {
	t.Helper()
	client := newClient(t)
	resp, _ := doJSON(t, client, http.MethodPost, serverURL+"/api/v1/auth/login", map[string]string{
		"email": email, "password": testPassword,
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	return client
}

func TestReleaseFlowAuthInvitesSpacesAndCopy(t *testing.T) {
	server := newTestServer(t)
	createTestAccount(t, server, "admin@example.com", "Admin", true)
	createTestAccount(t, server, "bob@example.com", "Bob", false)
	admin := loginAs(t, server.URL, "admin@example.com")
	bob := loginAs(t, server.URL, "bob@example.com")

	// Public registration is gone.
	resp, _ := doJSON(t, newClient(t), http.MethodPost, server.URL+"/api/v1/auth/register", map[string]string{
		"email": "new@example.com", "password": testPassword, "display_name": "New",
	}, nil)
	if resp.StatusCode < 400 {
		t.Fatalf("public register still works: %d", resp.StatusCode)
	}

	// Admin user management and permission boundary.
	resp, data := doJSON(t, admin, http.MethodPost, server.URL+"/api/v1/admin/users", map[string]string{
		"email": "carol@example.com", "password": testPassword, "display_name": "Carol",
	}, nil)
	requireStatus(t, resp, http.StatusCreated)
	carolUser := decode[struct {
		ID string `json:"id"`
	}](t, data)
	resp, _ = doJSON(t, bob, http.MethodGet, server.URL+"/api/v1/admin/users", nil, nil)
	requireStatus(t, resp, http.StatusForbidden)

	// Update display name and disable/enable.
	resp, _ = doJSON(t, admin, http.MethodPatch, server.URL+"/api/v1/admin/users/"+carolUser.ID, map[string]any{
		"display_name": "Carol C",
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	resp, _ = doJSON(t, admin, http.MethodPatch, server.URL+"/api/v1/admin/users/"+carolUser.ID, map[string]any{
		"disabled": true,
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	resp, _ = doJSON(t, newClient(t), http.MethodPost, server.URL+"/api/v1/auth/login", map[string]string{
		"email": "carol@example.com", "password": testPassword,
	}, nil)
	requireStatus(t, resp, http.StatusUnauthorized)
	resp, _ = doJSON(t, admin, http.MethodPatch, server.URL+"/api/v1/admin/users/"+carolUser.ID, map[string]any{
		"disabled": false,
	}, nil)
	requireStatus(t, resp, http.StatusOK)

	// Board + suggestions + invite link.
	boardID := createBoard(t, admin, server, "Invites")
	resp, data = doJSON(t, admin, http.MethodGet, server.URL+"/api/v1/boards/"+boardID+"/invite-suggestions?q=carol", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	var suggestions struct {
		Items []struct {
			Email string `json:"email"`
		} `json:"items"`
	}
	suggestions = decode[struct {
		Items []struct {
			Email string `json:"email"`
		} `json:"items"`
	}](t, data)
	if len(suggestions.Items) != 1 || suggestions.Items[0].Email != "carol@example.com" {
		t.Fatalf("suggestions = %+v", suggestions)
	}
	resp, data = doJSON(t, admin, http.MethodPost, server.URL+"/api/v1/boards/"+boardID+"/invites", map[string]string{
		"email": "dave@example.com",
	}, nil)
	requireStatus(t, resp, http.StatusCreated)
	var created struct {
		AcceptURL string `json:"accept_url"`
	}
	created = decode[struct {
		AcceptURL string `json:"accept_url"`
	}](t, data)
	if !strings.Contains(created.AcceptURL, "/invite/") {
		t.Fatalf("accept_url = %q", created.AcceptURL)
	}
	parsed, err := url.Parse(created.AcceptURL)
	if err != nil {
		t.Fatalf("parse accept url: %v", err)
	}
	token := parsed.Path[strings.LastIndex(parsed.Path, "/")+1:]
	resp, _ = doJSON(t, newClient(t), http.MethodGet, server.URL+"/api/v1/invites/"+token, nil, nil)
	requireStatus(t, resp, http.StatusOK)
	dave := newClient(t)
	resp, _ = doJSON(t, dave, http.MethodPost, server.URL+"/api/v1/invites/"+token+"/accept", map[string]string{
		"display_name": "Dave", "password": testPassword,
	}, nil)
	requireStatus(t, resp, http.StatusCreated)
	resp, data = doJSON(t, dave, http.MethodGet, server.URL+"/api/v1/boards", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	listed := decode[boardListResponse](t, data)
	if len(listed.Items) != 1 || listed.Items[0].ID != boardID {
		t.Fatalf("dave boards = %+v", listed.Items)
	}
	// Reusing the same token fails.
	resp, _ = doJSON(t, newClient(t), http.MethodPost, server.URL+"/api/v1/invites/"+token+"/accept", map[string]string{
		"display_name": "Dave", "password": testPassword,
	}, nil)
	requireStatus(t, resp, http.StatusConflict)

	// Meet link owner-only and validated.
	resp, data = doJSON(t, admin, http.MethodPatch, server.URL+"/api/v1/boards/"+boardID, map[string]string{
		"meet_url": "https://meet.google.com/abc-defg-hij",
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	if decode[boardResponse](t, data).MeetURL != "https://meet.google.com/abc-defg-hij" {
		t.Fatalf("meet_url not saved")
	}
	resp, _ = doJSON(t, bob, http.MethodPatch, server.URL+"/api/v1/boards/"+boardID, map[string]string{
		"meet_url": "https://meet.google.com/abc",
	}, nil)
	requireStatus(t, resp, http.StatusForbidden)
	resp, _ = doJSON(t, admin, http.MethodPatch, server.URL+"/api/v1/boards/"+boardID, map[string]string{
		"meet_url": "javascript:alert(1)",
	}, nil)
	requireStatus(t, resp, http.StatusUnprocessableEntity)

	// Issue link is board-scoped, owner-only, validated and persists.
	resp, data = doJSON(t, admin, http.MethodPatch, server.URL+"/api/v1/boards/"+boardID, map[string]string{
		"issue_url": "https://github.com/alienpingu/lacard/issues/new",
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	if decode[boardResponse](t, data).IssueURL != "https://github.com/alienpingu/lacard/issues/new" {
		t.Fatalf("issue_url not saved")
	}
	resp, data = doJSON(t, admin, http.MethodGet, server.URL+"/api/v1/boards/"+boardID, nil, nil)
	requireStatus(t, resp, http.StatusOK)
	boardDetail := decode[boardResponse](t, data)
	if boardDetail.IssueURL != "https://github.com/alienpingu/lacard/issues/new" {
		t.Fatalf("issue_url not persisted: %+v", boardDetail)
	}
	if boardDetail.MeetURL != "https://meet.google.com/abc-defg-hij" {
		t.Fatalf("meet_url lost after issue link update: %+v", boardDetail)
	}
	resp, _ = doJSON(t, bob, http.MethodPatch, server.URL+"/api/v1/boards/"+boardID, map[string]string{
		"issue_url": "https://github.com/alienpingu/lacard/issues/new",
	}, nil)
	requireStatus(t, resp, http.StatusForbidden)
	resp, _ = doJSON(t, admin, http.MethodPatch, server.URL+"/api/v1/boards/"+boardID, map[string]string{
		"issue_url": "javascript:alert(1)",
	}, nil)
	requireStatus(t, resp, http.StatusUnprocessableEntity)
	resp, data = doJSON(t, admin, http.MethodPatch, server.URL+"/api/v1/boards/"+boardID, map[string]string{
		"issue_url": "",
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	if decode[boardResponse](t, data).IssueURL != "" {
		t.Fatalf("issue_url not cleared")
	}
	// Another board keeps its own issue link.
	otherBoard := createBoard(t, admin, server, "Other board")
	resp, data = doJSON(t, admin, http.MethodPatch, server.URL+"/api/v1/boards/"+otherBoard, map[string]string{
		"issue_url": "https://example.com/board-issues",
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	otherDetail := decode[boardResponse](t, data)
	if otherDetail.IssueURL != "https://example.com/board-issues" {
		t.Fatalf("board issue_url not saved")
	}
	resp, data = doJSON(t, admin, http.MethodGet, server.URL+"/api/v1/boards/"+boardID, nil, nil)
	requireStatus(t, resp, http.StatusOK)
	if decode[boardResponse](t, data).IssueURL != "" {
		t.Fatalf("first board issue_url changed by another board")
	}

	// Spaces share membership across boards.
	resp, data = doJSON(t, admin, http.MethodPost, server.URL+"/api/v1/spaces", map[string]string{"name": "Studio"}, nil)
	requireStatus(t, resp, http.StatusCreated)
	var space struct {
		ID string `json:"id"`
	}
	space = decode[struct {
		ID string `json:"id"`
	}](t, data)
	resp, data = doJSON(t, admin, http.MethodPost, server.URL+"/api/v1/boards", map[string]string{
		"name": "Spaced board", "space_id": space.ID,
	}, nil)
	requireStatus(t, resp, http.StatusCreated)
	spacedBoard := decode[boardResponse](t, data)
	if spacedBoard.SpaceID == nil || *spacedBoard.SpaceID != space.ID {
		t.Fatalf("space_id missing: %+v", spacedBoard)
	}
	resp, _ = doJSON(t, admin, http.MethodPost, server.URL+"/api/v1/spaces/"+space.ID+"/members", map[string]string{
		"email": "bob@example.com",
	}, nil)
	requireStatus(t, resp, http.StatusCreated)
	resp, data = doJSON(t, bob, http.MethodGet, server.URL+"/api/v1/boards", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	bobBoards := decode[boardListResponse](t, data)
	if len(bobBoards.Items) != 1 || bobBoards.Items[0].ID != spacedBoard.ID || bobBoards.Items[0].Role != "member" {
		t.Fatalf("bob shared space boards = %+v", bobBoards.Items)
	}
	// Bob cannot create boards in a space he does not own.
	resp, _ = doJSON(t, admin, http.MethodPost, server.URL+"/api/v1/spaces", map[string]string{"name": "Owned by admin"}, nil)
	requireStatus(t, resp, http.StatusCreated)
	resp, _ = doJSON(t, bob, http.MethodDelete, server.URL+"/api/v1/spaces/"+space.ID, nil, nil)
	requireStatus(t, resp, http.StatusForbidden)

	// Cross-board copy: tags are mapped, forbidden without destination access.
	sourceBoard := createBoard(t, admin, server, "Source")
	sourceCol := createColumn(t, admin, server, sourceBoard, "Todo")
	tag := createTag(t, admin, server, sourceBoard, "urgent", "#ff5630")
	sourceCard := createCard(t, admin, server, sourceBoard, map[string]any{
		"column_id": sourceCol.ID, "title": "Copy me", "tag_ids": []string{tag.ID},
	})
	destBoard := createBoard(t, admin, server, "Destination")
	destCol := createColumn(t, admin, server, destBoard, "Inbox")
	resp, data = doJSON(t, admin, http.MethodPost, server.URL+"/api/v1/cards/"+sourceCard.ID+"/clone", map[string]string{
		"target_board_id":  destBoard,
		"target_column_id": destCol.ID,
	}, nil)
	requireStatus(t, resp, http.StatusCreated)
	cloned := decode[cardResponse](t, data)
	if cloned.BoardID != destBoard || len(cloned.Tags) != 1 || cloned.Tags[0].BoardID != destBoard {
		t.Fatalf("cross-board clone = %+v", cloned)
	}
	// Bob only belongs to the shared space, not to source or destination.
	resp, _ = doJSON(t, bob, http.MethodPost, server.URL+"/api/v1/cards/"+sourceCard.ID+"/clone", map[string]string{
		"target_board_id":  destBoard,
		"target_column_id": destCol.ID,
	}, nil)
	requireStatus(t, resp, http.StatusForbidden)
}
