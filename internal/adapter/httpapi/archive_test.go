package httpapi_test

import (
	"net/http"
	"testing"
)

func TestCardArchiveFlow(t *testing.T) {
	server := newTestServer(t)
	createTestAccount(t, server, "archive@example.com", "Archive", false)
	client := loginAs(t, server.URL, "archive@example.com")

	boardID := createBoard(t, client, server, "Archive board")
	col := createColumn(t, client, server, boardID, "Todo")
	parent := createCard(t, client, server, boardID, map[string]any{
		"title": "Parent", "column_id": col.ID,
	})
	child := createCard(t, client, server, boardID, map[string]any{
		"title": "Child", "parent_id": parent.ID,
	})
	keep := createCard(t, client, server, boardID, map[string]any{
		"title": "Keep", "column_id": col.ID,
	})

	resp, data := doJSON(t, client, http.MethodPost, server.URL+"/api/v1/cards/"+parent.ID+"/archive", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	archived := decode[struct {
		ID         string  `json:"id"`
		ArchivedAt *string `json:"archived_at"`
	}](t, data)
	if archived.ID != parent.ID || archived.ArchivedAt == nil {
		t.Fatalf("archived card = %+v", archived)
	}

	// Active snapshot omits the archived subtree but exposes it separately.
	resp, data = doJSON(t, client, http.MethodGet, server.URL+"/api/v1/boards/"+boardID+"/snapshot", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	snapshot := decode[struct {
		CardCount int `json:"card_count"`
		Columns   []struct {
			Cards []struct {
				ID       string `json:"id"`
				Children []struct {
					ID string `json:"id"`
				} `json:"children"`
			} `json:"cards"`
		} `json:"columns"`
		ArchivedCards []struct {
			ID       string `json:"id"`
			Children []struct {
				ID string `json:"id"`
			} `json:"children"`
		} `json:"archived_cards"`
	}](t, data)
	if snapshot.CardCount != 1 {
		t.Fatalf("active card count = %d, want 1", snapshot.CardCount)
	}
	if len(snapshot.Columns) != 1 || len(snapshot.Columns[0].Cards) != 1 || snapshot.Columns[0].Cards[0].ID != keep.ID {
		t.Fatalf("active column cards = %+v", snapshot.Columns)
	}
	if len(snapshot.ArchivedCards) != 1 || snapshot.ArchivedCards[0].ID != parent.ID {
		t.Fatalf("archived cards = %+v", snapshot.ArchivedCards)
	}
	if len(snapshot.ArchivedCards[0].Children) != 1 || snapshot.ArchivedCards[0].Children[0].ID != child.ID {
		t.Fatalf("archived children = %+v", snapshot.ArchivedCards[0].Children)
	}

	// Search and card listing exclude archived cards.
	resp, data = doJSON(t, client, http.MethodGet, server.URL+"/api/v1/boards/"+boardID+"/cards?limit=100", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	search := decode[cardListResponse](t, data)
	if len(search.Items) != 1 || search.Items[0].ID != keep.ID {
		t.Fatalf("search cards = %+v", search.Items)
	}

	// Restore parent and child back to the board.
	resp, data = doJSON(t, client, http.MethodPost, server.URL+"/api/v1/cards/"+parent.ID+"/unarchive", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	restored := decode[struct {
		ArchivedAt *string `json:"archived_at"`
	}](t, data)
	if restored.ArchivedAt != nil {
		t.Fatalf("restored archived_at = %v", *restored.ArchivedAt)
	}
	resp, data = doJSON(t, client, http.MethodGet, server.URL+"/api/v1/boards/"+boardID+"/snapshot", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	after := decode[struct {
		CardCount int `json:"card_count"`
		Columns   []struct {
			Cards []struct {
				ID       string `json:"id"`
				Children []struct {
					ID string `json:"id"`
				} `json:"children"`
			} `json:"cards"`
		} `json:"columns"`
		ArchivedCards []struct {
			ID string `json:"id"`
		} `json:"archived_cards"`
	}](t, data)
	if after.CardCount != 3 || len(after.ArchivedCards) != 0 {
		t.Fatalf("after restore count=%d archived=%+v", after.CardCount, after.ArchivedCards)
	}
	foundParent := false
	for _, card := range after.Columns[0].Cards {
		if card.ID == parent.ID && len(card.Children) == 1 && card.Children[0].ID == child.ID {
			foundParent = true
		}
	}
	if !foundParent {
		t.Fatalf("restored tree missing parent/child: %+v", after.Columns[0].Cards)
	}
}
