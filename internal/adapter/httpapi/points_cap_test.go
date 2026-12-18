package httpapi_test

import (
	"net/http"
	"testing"
)

func TestBoardAndColumnPointCaps(t *testing.T) {
	server := newTestServer(t)
	createTestAccount(t, server, "caps@example.com", "Caps", false)
	client := loginAs(t, server.URL, "caps@example.com")

	boardID := createBoard(t, client, server, "Caps board")
	todo := createColumn(t, client, server, boardID, "Todo")
	doing := createColumn(t, client, server, boardID, "Doing")
	done := createColumn(t, client, server, boardID, "Done")

	// Owner configures board cap in hard-block mode.
	resp, data := doJSON(t, client, http.MethodPatch, server.URL+"/api/v1/boards/"+boardID+"/points-cap", map[string]any{
		"points_cap":      5,
		"points_cap_mode": "block",
	}, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("set board cap status = %d body=%s", resp.StatusCode, string(data))
	}
	settings := decode[struct {
		PointsCap     *float64 `json:"points_cap"`
		PointsCapMode string   `json:"points_cap_mode"`
	}](t, data)
	if settings.PointsCap == nil || *settings.PointsCap != 5 || settings.PointsCapMode != "block" {
		t.Fatalf("settings = %+v", settings)
	}

	// Invalid caps/modes are rejected.
	resp, _ = doJSON(t, client, http.MethodPatch, server.URL+"/api/v1/boards/"+boardID+"/points-cap", map[string]any{
		"points_cap": -1, "points_cap_mode": "block",
	}, nil)
	requireStatus(t, resp, http.StatusUnprocessableEntity)
	resp, _ = doJSON(t, client, http.MethodPatch, server.URL+"/api/v1/boards/"+boardID+"/points-cap", map[string]any{
		"points_cap": 5, "points_cap_mode": "loud",
	}, nil)
	requireStatus(t, resp, http.StatusUnprocessableEntity)

	resp, data = doJSON(t, client, http.MethodPost, server.URL+"/api/v1/boards/"+boardID+"/cards", map[string]any{
		"title": "First", "column_id": todo.ID, "estimate": 3,
	}, nil)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create first status = %d body=%s", resp.StatusCode, string(data))
	}
	first := decode[cardResponse](t, data)
	// 3 + 3 exceeds board cap 5.
	resp, _ = doJSON(t, client, http.MethodPost, server.URL+"/api/v1/boards/"+boardID+"/cards", map[string]any{
		"title": "Blocked", "column_id": todo.ID, "estimate": 3,
	}, nil)
	requireStatus(t, resp, http.StatusUnprocessableEntity)

	// 3 + 2 fits exactly.
	second := createCard(t, client, server, boardID, map[string]any{
		"title": "Second", "column_id": todo.ID, "estimate": 2,
	})
	// Increasing an estimate beyond board cap is rejected.
	resp, _ = doJSON(t, client, http.MethodPatch, server.URL+"/api/v1/cards/"+first.ID, map[string]any{
		"estimate": 6,
	}, nil)
	requireStatus(t, resp, http.StatusUnprocessableEntity)

	// Moving a card into Done subtracts its points.
	resp, _ = doJSON(t, client, http.MethodPost, server.URL+"/api/v1/cards/"+first.ID+"/move", map[string]any{
		"column_id": done.ID,
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	third := createCard(t, client, server, boardID, map[string]any{
		"title": "Third", "column_id": doing.ID, "estimate": 3,
	})

	// Column cap of 4 on Doing: 3 fits, adding 2 would exceed.
	resp, _ = doJSON(t, client, http.MethodPatch, server.URL+"/api/v1/columns/"+doing.ID+"/points-cap", map[string]any{
		"points_cap": 4,
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	resp, _ = doJSON(t, client, http.MethodPost, server.URL+"/api/v1/boards/"+boardID+"/cards", map[string]any{
		"title": "Column blocked", "column_id": doing.ID, "estimate": 2,
	}, nil)
	requireStatus(t, resp, http.StatusUnprocessableEntity)

	// Marking a card done also subtracts its points.
	resp, _ = doJSON(t, client, http.MethodPatch, server.URL+"/api/v1/cards/"+second.ID, map[string]any{
		"done": true,
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	createCard(t, client, server, boardID, map[string]any{
		"title": "After done", "column_id": todo.ID, "estimate": 2,
	})

	// Warn mode never blocks.
	resp, _ = doJSON(t, client, http.MethodPatch, server.URL+"/api/v1/boards/"+boardID+"/points-cap", map[string]any{
		"points_cap": 1, "points_cap_mode": "warn",
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	createCard(t, client, server, boardID, map[string]any{
		"title": "Warn only", "column_id": todo.ID, "estimate": 10,
	})

	// Snapshot exposes caps, usage and column usage.
	resp, data = doJSON(t, client, http.MethodGet, server.URL+"/api/v1/boards/"+boardID+"/snapshot", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	snapshot := decode[struct {
		PointsCap     *float64 `json:"points_cap"`
		PointsCapMode string   `json:"points_cap_mode"`
		PointsUsage   float64  `json:"points_usage"`
		Columns       []struct {
			ID          string   `json:"id"`
			PointsCap   *float64 `json:"points_cap"`
			PointsUsage float64  `json:"points_usage"`
		} `json:"columns"`
	}](t, data)
	if snapshot.PointsCap == nil || *snapshot.PointsCap != 1 || snapshot.PointsCapMode != "warn" || snapshot.PointsUsage != 15 {
		t.Fatalf("snapshot cap info = %+v", snapshot)
	}
	foundDoing := false
	for _, column := range snapshot.Columns {
		if column.ID == doing.ID {
			foundDoing = true
			if column.PointsCap == nil || *column.PointsCap != 4 || column.PointsUsage != 3 {
				t.Fatalf("doing column = %+v", column)
			}
		}
	}
	if !foundDoing {
		t.Fatal("doing column missing from snapshot")
	}
	_ = third
}
