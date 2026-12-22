package httpapi_test

import (
	"io"
	"net/http"
	"testing"
)

type boardExportResponse struct {
	Version    int    `json:"version"`
	ExportedAt string `json:"exported_at"`
	Board      struct {
		Name string `json:"name"`
	} `json:"board"`
	Columns []struct {
		Title    string `json:"title"`
		Position int64  `json:"position"`
	} `json:"columns"`
	Tags         []struct{ Name, Color string } `json:"tags"`
	CustomFields []struct {
		Label, FieldType string
		Required         bool
		Position         int64
	} `json:"custom_fields"`
	Cards []struct {
		ID            string   `json:"id"`
		ParentID      string   `json:"parent_id"`
		Column        string   `json:"column"`
		Title         string   `json:"title"`
		Description   string   `json:"description"`
		Position      int64    `json:"position"`
		StartAt       *string  `json:"start_at"`
		DueAt         *string  `json:"due_at"`
		Estimate      *float64 `json:"estimate"`
		Done          bool     `json:"done"`
		BlockedByCard string   `json:"blocked_by_card_id"`
		AssigneeEmail string   `json:"assignee_email"`
		Tags          []string `json:"tags"`
		Checklist     []struct {
			Text string
			Done bool
		} `json:"checklist"`
		CustomFields map[string]string `json:"custom_fields"`
	} `json:"cards"`
}

type snapshotImportResponse struct {
	Columns []struct {
		ID    string         `json:"id"`
		Title string         `json:"title"`
		Cards []cardResponse `json:"cards"`
	} `json:"columns"`
	CustomFields []struct {
		ID        string `json:"id"`
		Label     string `json:"label"`
		FieldType string `json:"field_type"`
	} `json:"custom_fields"`
}

func TestBoardExportImportRoundTrip(t *testing.T) {
	server := newTestServer(t)
	ownerID := createTestAccount(t, server, "export@example.com", "Exporter", false)
	client := loginAs(t, server.URL, "export@example.com")

	sourceID := createBoard(t, client, server, "Export Source")
	todo := createColumn(t, client, server, sourceID, "Todo")
	doing := createColumn(t, client, server, sourceID, "Doing")

	resp, data := doJSON(t, client, http.MethodPost, server.URL+"/api/v1/boards/"+sourceID+"/tags", map[string]string{
		"name": "urgent", "color": "#ff5630",
	}, nil)
	requireStatus(t, resp, http.StatusCreated)
	tagID := decode[struct {
		ID string `json:"id"`
	}](t, data).ID

	resp, data = doJSON(t, client, http.MethodPost, server.URL+"/api/v1/boards/"+sourceID+"/custom-fields", map[string]any{
		"label": "Customer", "field_type": "text",
	}, nil)
	requireStatus(t, resp, http.StatusCreated)
	fieldID := decode[struct {
		ID string `json:"id"`
	}](t, data).ID

	parent := createCard(t, client, server, sourceID, map[string]any{
		"title": "Parent card", "column_id": todo.ID, "description": "Details, with comma",
		"start_at": "2026-12-20T09:00:00Z", "due_at": "2026-12-24T17:30:00Z",
		"estimate": 5.5, "assignee_id": ownerID, "tag_ids": []string{tagID},
	})
	child := createCard(t, client, server, sourceID, map[string]any{
		"title": "Child card", "parent_id": parent.ID, "estimate": 2,
	})
	blocked := createCard(t, client, server, sourceID, map[string]any{
		"title": "Blocked card", "column_id": doing.ID, "blocked_by_card_id": parent.ID,
	})
	resp, _ = doJSON(t, client, http.MethodPatch, server.URL+"/api/v1/cards/"+blocked.ID, map[string]any{"done": true}, nil)
	requireStatus(t, resp, http.StatusOK)
	createChecklistItem(t, client, server, parent.ID, "First step")
	resp, _ = doJSON(t, client, http.MethodPut, server.URL+"/api/v1/cards/"+parent.ID+"/custom-fields/"+fieldID, map[string]string{
		"value": "Acme",
	}, nil)
	requireStatus(t, resp, http.StatusOK)

	// Export JSON.
	req, err := http.NewRequest(http.MethodGet, server.URL+"/api/v1/boards/"+sourceID+"/export?format=json", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	requireStatus(t, resp, http.StatusOK)
	jsonExport := doReadAll(t, resp)
	if disposition := resp.Header.Get("Content-Disposition"); disposition == "" {
		t.Fatal("missing Content-Disposition on JSON export")
	}
	exported := decodeBoardExport(t, jsonExport)
	if exported.Version != 1 || len(exported.Cards) != 3 || len(exported.Columns) != 2 ||
		len(exported.Tags) != 1 || len(exported.CustomFields) != 1 {
		t.Fatalf("unexpected JSON export: %+v", exported)
	}

	// Import into a board that already has a matching "Todo" column.
	destID := createBoard(t, client, server, "Import Destination")
	createColumn(t, client, server, destID, "Todo")
	doImport(t, client, server.URL, destID, "json", string(jsonExport), http.StatusOK)

	resp, data = doJSON(t, client, http.MethodGet, server.URL+"/api/v1/boards/"+destID+"/snapshot", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	imported := decode[snapshotImportResponse](t, data)
	titles := map[string]bool{}
	for _, col := range imported.Columns {
		titles[col.Title] = true
	}
	if !titles["Todo"] || !titles["Doing"] || len(imported.Columns) != 2 {
		t.Fatalf("imported columns = %+v", imported.Columns)
	}
	if len(imported.CustomFields) != 1 || imported.CustomFields[0].Label != "Customer" {
		t.Fatalf("imported custom fields = %+v", imported.CustomFields)
	}
	var importedParent, importedChild, importedBlocked *cardResponse
	for i := range imported.Columns {
		for j := range imported.Columns[i].Cards {
			card := &imported.Columns[i].Cards[j]
			switch card.Title {
			case "Parent card":
				importedParent = card
			case "Blocked card":
				importedBlocked = card
			}
			if len(card.Children) > 0 {
				importedChild = &card.Children[0]
			}
		}
	}
	if importedParent == nil || importedChild == nil || importedBlocked == nil {
		t.Fatalf("imported cards missing: columns=%+v", imported.Columns)
	}
	if importedParent.Description != "Details, with comma" || importedParent.Estimate == nil || *importedParent.Estimate != 5.5 ||
		importedParent.StartAt == nil || importedParent.DueAt == nil || importedParent.AssigneeID == nil ||
		*importedParent.AssigneeID != ownerID {
		t.Fatalf("imported parent fields = %+v", importedParent)
	}
	if len(importedParent.Tags) != 1 || importedParent.Tags[0].Name != "urgent" || importedParent.Tags[0].Color != "#ff5630" {
		t.Fatalf("imported tags = %+v", importedParent.Tags)
	}
	if len(importedParent.Checklist) != 1 || importedParent.Checklist[0].Text != "First step" {
		t.Fatalf("imported checklist = %+v", importedParent.Checklist)
	}
	if len(importedParent.Children) != 1 {
		t.Fatalf("imported parent children = %+v", importedParent.Children)
	}
	if importedChild.ID == child.ID {
		t.Fatalf("child id was not regenerated")
	}
	if importedChild.Title != "Child card" || importedChild.Estimate == nil || *importedChild.Estimate != 2 || importedChild.ParentID == nil || *importedChild.ParentID != importedParent.ID {
		t.Fatalf("imported child = %+v", importedChild)
	}
	if importedBlocked.Done != true || importedBlocked.BlockedByCardID == nil || *importedBlocked.BlockedByCardID != importedParent.ID {
		t.Fatalf("imported blocked card = %+v", importedBlocked)
	}

	// Export CSV and import into a fresh board.
	req, err = http.NewRequest(http.MethodGet, server.URL+"/api/v1/boards/"+sourceID+"/export?format=csv", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	requireStatus(t, resp, http.StatusOK)
	csvExport := doReadAll(t, resp)
	if disposition := resp.Header.Get("Content-Disposition"); disposition == "" {
		t.Fatal("missing Content-Disposition on CSV export")
	}
	csvBoardID := createBoard(t, client, server, "CSV Destination")
	doImport(t, client, server.URL, csvBoardID, "csv", string(csvExport), http.StatusOK)
	resp, data = doJSON(t, client, http.MethodGet, server.URL+"/api/v1/boards/"+csvBoardID+"/snapshot", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	csvImported := decode[snapshotImportResponse](t, data)
	if len(csvImported.Columns) != 2 || len(csvImported.CustomFields) != 1 {
		t.Fatalf("csv imported snapshot = %+v", csvImported)
	}
	cardCount := 0
	for _, col := range csvImported.Columns {
		for _, card := range col.Cards {
			cardCount++
			cardCount += len(card.Children)
			if card.Title == "Parent card" && (len(card.Tags) != 1 || len(card.Checklist) != 1) {
				t.Fatalf("csv parent tags/checklist = %+v", card)
			}
		}
	}
	if cardCount != 3 {
		t.Fatalf("csv imported card count = %d, want 3", cardCount)
	}

	// Invalid files are rejected with no partial writes.
	invalidBoard := createBoard(t, client, server, "Invalid Import")
	invalid := `{"version":1,"columns":[{"title":"Todo","position":1024}],"cards":[{"id":"a","title":"Bad","column":"Todo","parent_id":"missing"}]}`
	doImport(t, client, server.URL, invalidBoard, "json", invalid, http.StatusUnprocessableEntity)
	doImport(t, client, server.URL, invalidBoard, "csv", "record_type,id\ncard,1\n", http.StatusUnprocessableEntity)
	resp, data = doJSON(t, client, http.MethodGet, server.URL+"/api/v1/boards/"+invalidBoard+"/snapshot", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	invalidSnap := decode[struct {
		CardCount int `json:"card_count"`
		Columns   []struct {
			Title string `json:"title"`
		} `json:"columns"`
	}](t, data)
	if invalidSnap.CardCount != 0 || len(invalidSnap.Columns) != 0 {
		t.Fatalf("invalid import partially wrote data: %+v", invalidSnap)
	}

	// Non-members cannot export or import.
	createTestAccount(t, server, "outsider@example.com", "Outsider", false)
	outsider := loginAs(t, server.URL, "outsider@example.com")
	resp, _ = doJSON(t, outsider, http.MethodGet, server.URL+"/api/v1/boards/"+sourceID+"/export?format=json", nil, nil)
	requireStatus(t, resp, http.StatusForbidden)
	doImport(t, outsider, server.URL, sourceID, "json", string(jsonExport), http.StatusForbidden)
}

func decodeBoardExport(t *testing.T, data []byte) boardExportResponse {
	t.Helper()
	return decode[boardExportResponse](t, data)
}

func doReadAll(t *testing.T, resp *http.Response) []byte {
	t.Helper()
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read export body: %v", err)
	}
	return data
}

func doImport(t *testing.T, client *http.Client, serverURL, boardID, format, data string, wantStatus int) {
	t.Helper()
	resp, _ := doJSON(t, client, http.MethodPost, serverURL+"/api/v1/boards/"+boardID+"/import", map[string]string{
		"format": format,
		"data":   data,
	}, nil)
	requireStatus(t, resp, wantStatus)
}
