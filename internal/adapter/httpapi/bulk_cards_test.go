package httpapi_test

import (
	"net/http"
	"testing"
)

func TestColumnBulkCardActions(t *testing.T) {
	server := newTestServer(t)
	createTestAccount(t, server, "bulk@example.com", "Bulk", false)
	client := loginAs(t, server.URL, "bulk@example.com")

	boardID := createBoard(t, client, server, "Bulk board")
	todo := createColumn(t, client, server, boardID, "Todo")
	doing := createColumn(t, client, server, boardID, "Doing")
	empty := createColumn(t, client, server, boardID, "Empty")
	a := createCard(t, client, server, boardID, map[string]any{"title": "A", "column_id": todo.ID})
	b := createCard(t, client, server, boardID, map[string]any{"title": "B", "column_id": todo.ID})
	child := createCard(t, client, server, boardID, map[string]any{"title": "Child", "parent_id": a.ID})

	// Empty column bulk actions are successful no-ops.
	resp, data := doJSON(t, client, http.MethodPost, server.URL+"/api/v1/columns/"+empty.ID+"/cards/archive-all", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	if got := decode[struct {
		Count int `json:"count"`
	}](t, data).Count; got != 0 {
		t.Fatalf("empty archive count = %d", got)
	}
	resp, _ = doJSON(t, client, http.MethodPost, server.URL+"/api/v1/columns/"+todo.ID+"/cards/move-all", map[string]string{
		"target_column_id": todo.ID,
	}, nil)
	requireStatus(t, resp, http.StatusUnprocessableEntity)

	// Move all cards + sub-cards to Doing.
	resp, data = doJSON(t, client, http.MethodPost, server.URL+"/api/v1/columns/"+todo.ID+"/cards/move-all", map[string]string{
		"target_column_id": doing.ID,
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	if got := decode[struct {
		Count int `json:"count"`
	}](t, data).Count; got != 2 {
		t.Fatalf("move count = %d, want 2", got)
	}
	resp, data = doJSON(t, client, http.MethodGet, server.URL+"/api/v1/boards/"+boardID+"/snapshot", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	snap := decode[struct {
		Columns []struct {
			ID    string `json:"id"`
			Cards []struct {
				ID       string `json:"id"`
				Children []struct {
					ID string `json:"id"`
				} `json:"children"`
			} `json:"cards"`
		} `json:"columns"`
	}](t, data)
	byID := map[string]int{}
	for i, col := range snap.Columns {
		byID[col.ID] = i
	}
	if len(snap.Columns[byID[todo.ID]].Cards) != 0 {
		t.Fatalf("todo cards = %+v", snap.Columns[byID[todo.ID]].Cards)
	}
	doingCards := snap.Columns[byID[doing.ID]].Cards
	if len(doingCards) != 2 || doingCards[0].ID != a.ID || doingCards[1].ID != b.ID {
		t.Fatalf("doing cards = %+v", doingCards)
	}
	if len(doingCards[0].Children) != 1 || doingCards[0].Children[0].ID != child.ID {
		t.Fatalf("moved child = %+v", doingCards[0].Children)
	}

	// Archive all cards in Doing.
	resp, data = doJSON(t, client, http.MethodPost, server.URL+"/api/v1/columns/"+doing.ID+"/cards/archive-all", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	if got := decode[struct {
		Count int `json:"count"`
	}](t, data).Count; got != 2 {
		t.Fatalf("archive count = %d, want 2", got)
	}
	resp, data = doJSON(t, client, http.MethodGet, server.URL+"/api/v1/boards/"+boardID+"/snapshot", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	afterArchive := decode[struct {
		CardCount     int `json:"card_count"`
		ArchivedCards []struct {
			ID string `json:"id"`
		} `json:"archived_cards"`
	}](t, data)
	if afterArchive.CardCount != 0 || len(afterArchive.ArchivedCards) != 2 {
		t.Fatalf("after archive count=%d archived=%+v", afterArchive.CardCount, afterArchive.ArchivedCards)
	}

	// Restore one archived card, then create cards and delete all.
	resp, _ = doJSON(t, client, http.MethodPost, server.URL+"/api/v1/cards/"+a.ID+"/unarchive", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	createCard(t, client, server, boardID, map[string]any{"title": "C", "column_id": doing.ID})
	resp, data = doJSON(t, client, http.MethodDelete, server.URL+"/api/v1/columns/"+doing.ID+"/cards", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	if got := decode[struct {
		Count int `json:"count"`
	}](t, data).Count; got != 2 {
		t.Fatalf("delete all count = %d, want 2", got)
	}
	resp, data = doJSON(t, client, http.MethodGet, server.URL+"/api/v1/boards/"+boardID+"/snapshot", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	afterDelete := decode[struct {
		CardCount int `json:"card_count"`
	}](t, data)
	if afterDelete.CardCount != 0 {
		t.Fatalf("after delete count = %d", afterDelete.CardCount)
	}
}
