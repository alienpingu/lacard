package httpapi_test

import (
	"net/http"
	"testing"
)

type moveSnapshot struct {
	Columns []struct {
		ID    string `json:"id"`
		Cards []struct {
			ID       string  `json:"id"`
			ParentID *string `json:"parent_id"`
			Children []struct {
				ID       string  `json:"id"`
				ParentID *string `json:"parent_id"`
				Children []struct {
					ID string `json:"id"`
				} `json:"children"`
			} `json:"children"`
		} `json:"cards"`
	} `json:"columns"`
}

func TestMoveSubCardBetweenParentsAndColumns(t *testing.T) {
	server := newTestServer(t)
	createTestAccount(t, server, "move@example.com", "Mover", false)
	client := loginAs(t, server.URL, "move@example.com")

	boardID := createBoard(t, client, server, "Move board")
	todo := createColumn(t, client, server, boardID, "Todo")
	doing := createColumn(t, client, server, boardID, "Doing")
	otherBoard := createBoard(t, client, server, "Other board")
	otherColumn := createColumn(t, client, server, otherBoard, "Elsewhere")

	p1 := createCard(t, client, server, boardID, map[string]any{"title": "P1", "column_id": todo.ID})
	p2 := createCard(t, client, server, boardID, map[string]any{"title": "P2", "column_id": todo.ID})
	c1 := createCard(t, client, server, boardID, map[string]any{"title": "C1", "parent_id": p1.ID})
	c2 := createCard(t, client, server, boardID, map[string]any{"title": "C2", "parent_id": p2.ID})

	// Reparent C1 under P2.
	resp, data := doJSON(t, client, http.MethodPost, server.URL+"/api/v1/cards/"+c1.ID+"/move", map[string]any{
		"parent_id": p2.ID,
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	moved := decode[cardResponse](t, data)
	if moved.ParentID == nil || *moved.ParentID != p2.ID || moved.ColumnID != nil {
		t.Fatalf("reparented card = %+v", moved)
	}

	// Reorder siblings under P2: C2 before C1.
	resp, _ = doJSON(t, client, http.MethodPost, server.URL+"/api/v1/cards/"+c2.ID+"/move", map[string]any{
		"before_id": c1.ID,
	}, nil)
	requireStatus(t, resp, http.StatusOK)

	// Promote C1 to Doing.
	resp, data = doJSON(t, client, http.MethodPost, server.URL+"/api/v1/cards/"+c1.ID+"/move", map[string]any{
		"column_id": doing.ID,
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	promoted := decode[cardResponse](t, data)
	if promoted.ParentID != nil || promoted.ColumnID == nil || *promoted.ColumnID != doing.ID {
		t.Fatalf("promoted card = %+v", promoted)
	}

	resp, data = doJSON(t, client, http.MethodGet, server.URL+"/api/v1/boards/"+boardID+"/snapshot", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	snap := decode[moveSnapshot](t, data)
	byID := map[string]int{}
	for i, col := range snap.Columns {
		byID[col.ID] = i
	}
	if len(snap.Columns[byID[doing.ID]].Cards) != 1 || snap.Columns[byID[doing.ID]].Cards[0].ID != c1.ID {
		t.Fatalf("doing cards = %+v", snap.Columns[byID[doing.ID]].Cards)
	}
	var p2Children []string
	for _, card := range snap.Columns[byID[todo.ID]].Cards {
		if card.ID == p2.ID {
			for _, child := range card.Children {
				p2Children = append(p2Children, child.ID)
			}
		}
	}
	if len(p2Children) != 1 || p2Children[0] != c2.ID {
		t.Fatalf("p2 children after promote = %v", p2Children)
	}

	// Moving a card under its own descendant is rejected.
	resp, _ = doJSON(t, client, http.MethodPost, server.URL+"/api/v1/cards/"+p2.ID+"/move", map[string]any{
		"parent_id": c2.ID,
	}, nil)
	requireStatus(t, resp, http.StatusUnprocessableEntity)

	// Depth limit: P3 -> C3 (depth 2), then moving P3 under C2 (depth 2) exceeds max depth 3.
	p3 := createCard(t, client, server, boardID, map[string]any{"title": "P3", "column_id": doing.ID})
	c3 := createCard(t, client, server, boardID, map[string]any{"title": "C3", "parent_id": p3.ID})
	_ = c3
	resp, _ = doJSON(t, client, http.MethodPost, server.URL+"/api/v1/cards/"+p3.ID+"/move", map[string]any{
		"parent_id": c2.ID,
	}, nil)
	requireStatus(t, resp, http.StatusUnprocessableEntity)

	// Cross-board destination is rejected.
	resp, _ = doJSON(t, client, http.MethodPost, server.URL+"/api/v1/cards/"+p1.ID+"/move", map[string]any{
		"column_id": otherColumn.ID,
	}, nil)
	requireStatus(t, resp, http.StatusUnprocessableEntity)
	_ = otherBoard

	// Moving a top-level card under another card works too.
	resp, data = doJSON(t, client, http.MethodPost, server.URL+"/api/v1/cards/"+p1.ID+"/move", map[string]any{
		"parent_id": p2.ID,
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	nested := decode[cardResponse](t, data)
	if nested.ParentID == nil || *nested.ParentID != p2.ID {
		t.Fatalf("nested top-level card = %+v", nested)
	}
}
