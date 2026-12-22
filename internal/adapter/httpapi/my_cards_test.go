package httpapi_test

import (
	"net/http"
	"testing"
)

func TestMyCardsIncludesSubCardsAndSpaceBoards(t *testing.T) {
	server := newTestServer(t)
	ownerID := createTestAccount(t, server, "owner-mc@example.com", "Owner", false)
	bobID := createTestAccount(t, server, "bob-mc@example.com", "Bob", false)
	owner := loginAs(t, server.URL, "owner-mc@example.com")
	bob := loginAs(t, server.URL, "bob-mc@example.com")

	resp, data := doJSON(t, owner, http.MethodPost, server.URL+"/api/v1/spaces", map[string]string{"name": "MC Space"}, nil)
	requireStatus(t, resp, http.StatusCreated)
	space := decode[struct {
		ID string `json:"id"`
	}](t, data)
	resp, _ = doJSON(t, owner, http.MethodPost, server.URL+"/api/v1/spaces/"+space.ID+"/members", map[string]string{
		"email": "bob-mc@example.com",
	}, nil)
	requireStatus(t, resp, http.StatusCreated)
	resp, data = doJSON(t, owner, http.MethodPost, server.URL+"/api/v1/boards", map[string]string{
		"name": "Space board", "space_id": space.ID,
	}, nil)
	requireStatus(t, resp, http.StatusCreated)
	board := decode[boardResponse](t, data)
	col := createColumn(t, owner, server, board.ID, "Todo")
	parent := createCard(t, owner, server, board.ID, map[string]any{
		"title": "Assigned parent", "column_id": col.ID, "assignee_id": bobID, "estimate": 3,
	})
	child := createCard(t, owner, server, board.ID, map[string]any{
		"title": "Assigned child", "parent_id": parent.ID, "assignee_id": bobID, "estimate": 2,
	})
	_ = ownerID

	resp, data = doJSON(t, bob, http.MethodGet, server.URL+"/api/v1/me/cards?limit=100", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	mine := decode[cardListResponse](t, data)
	if len(mine.Items) != 2 {
		t.Fatalf("my cards = %d, want 2: %+v", len(mine.Items), mine.Items)
	}
	foundParent, foundChild := false, false
	for _, item := range mine.Items {
		if item.ID == parent.ID {
			foundParent = true
		}
		if item.ID == child.ID {
			foundChild = true
		}
	}
	if !foundParent || !foundChild {
		t.Fatalf("my cards missing parent/child: %+v", mine.Items)
	}

	resp, data = doJSON(t, bob, http.MethodGet, server.URL+"/api/v1/me/cards?q=child&limit=100", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	filtered := decode[cardListResponse](t, data)
	if len(filtered.Items) != 1 || filtered.Items[0].ID != child.ID {
		t.Fatalf("filtered sub-card = %+v", filtered.Items)
	}
}
