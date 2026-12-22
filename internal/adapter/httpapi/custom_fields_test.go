package httpapi_test

import (
	"net/http"
	"testing"
)

func TestBoardCustomFieldsFlow(t *testing.T) {
	server := newTestServer(t)
	createTestAccount(t, server, "fields@example.com", "Fields", false)
	client := loginAs(t, server.URL, "fields@example.com")

	boardID := createBoard(t, client, server, "Custom fields board")
	col := createColumn(t, client, server, boardID, "Todo")
	first := createCard(t, client, server, boardID, map[string]any{"title": "First", "column_id": col.ID})
	second := createCard(t, client, server, boardID, map[string]any{"title": "Second", "column_id": col.ID})

	resp, data := doJSON(t, client, http.MethodPost, server.URL+"/api/v1/boards/"+boardID+"/custom-fields", map[string]any{
		"label": "Customer", "field_type": "text",
	}, nil)
	requireStatus(t, resp, http.StatusCreated)
	textField := decode[struct {
		ID        string `json:"id"`
		Label     string `json:"label"`
		FieldType string `json:"field_type"`
	}](t, data)
	if textField.Label != "Customer" || textField.FieldType != "text" {
		t.Fatalf("text field = %+v", textField)
	}

	resp, _ = doJSON(t, client, http.MethodPost, server.URL+"/api/v1/boards/"+boardID+"/custom-fields", map[string]any{
		"label": "Budget", "field_type": "number",
	}, nil)
	requireStatus(t, resp, http.StatusCreated)
	resp, data = doJSON(t, client, http.MethodGet, server.URL+"/api/v1/boards/"+boardID+"/snapshot", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	snapWithFields := decode[struct {
		CustomFields []struct {
			ID        string `json:"id"`
			Label     string `json:"label"`
			FieldType string `json:"field_type"`
		} `json:"custom_fields"`
	}](t, data)
	if len(snapWithFields.CustomFields) != 2 {
		t.Fatalf("custom fields = %+v", snapWithFields.CustomFields)
	}
	numberField := snapWithFields.CustomFields[1]

	// Values are per-card.
	resp, _ = doJSON(t, client, http.MethodPut, server.URL+"/api/v1/cards/"+first.ID+"/custom-fields/"+textField.ID, map[string]string{
		"value": "Acme",
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	resp, _ = doJSON(t, client, http.MethodPut, server.URL+"/api/v1/cards/"+first.ID+"/custom-fields/"+numberField.ID, map[string]string{
		"value": "12.5",
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	resp, _ = doJSON(t, client, http.MethodPut, server.URL+"/api/v1/cards/"+second.ID+"/custom-fields/"+numberField.ID, map[string]string{
		"value": "8",
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	resp, _ = doJSON(t, client, http.MethodPut, server.URL+"/api/v1/cards/"+second.ID+"/custom-fields/"+numberField.ID, map[string]string{
		"value": "not-a-number",
	}, nil)
	requireStatus(t, resp, http.StatusUnprocessableEntity)

	// Rename field and verify snapshot card values persist.
	resp, data = doJSON(t, client, http.MethodPatch, server.URL+"/api/v1/custom-fields/"+textField.ID, map[string]any{
		"label": "Account",
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	renamed := decode[struct {
		Label string `json:"label"`
	}](t, data)
	if renamed.Label != "Account" {
		t.Fatalf("renamed label = %q", renamed.Label)
	}

	resp, data = doJSON(t, client, http.MethodGet, server.URL+"/api/v1/boards/"+boardID+"/snapshot", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	snapshot := decode[struct {
		Columns []struct {
			Cards []struct {
				ID                string            `json:"id"`
				CustomFieldValues map[string]string `json:"custom_field_values"`
			} `json:"cards"`
		} `json:"columns"`
	}](t, data)
	if len(snapshot.Columns) != 1 || len(snapshot.Columns[0].Cards) != 2 {
		t.Fatalf("snapshot columns = %+v", snapshot.Columns)
	}
	values := map[string]map[string]string{}
	for _, card := range snapshot.Columns[0].Cards {
		values[card.ID] = card.CustomFieldValues
	}
	if values[first.ID][textField.ID] != "Acme" || values[first.ID][numberField.ID] != "12.5" {
		t.Fatalf("first values = %+v", values[first.ID])
	}
	if values[second.ID][numberField.ID] != "8" || values[second.ID][textField.ID] != "" {
		t.Fatalf("second values = %+v", values[second.ID])
	}

	// Clear value and delete field.
	resp, _ = doJSON(t, client, http.MethodPut, server.URL+"/api/v1/cards/"+first.ID+"/custom-fields/"+textField.ID, map[string]string{
		"value": "",
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	resp, _ = doJSON(t, client, http.MethodDelete, server.URL+"/api/v1/custom-fields/"+numberField.ID, nil, nil)
	requireStatus(t, resp, http.StatusNoContent)
	resp, data = doJSON(t, client, http.MethodGet, server.URL+"/api/v1/boards/"+boardID+"/snapshot", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	after := decode[struct {
		CustomFields []struct {
			ID string `json:"id"`
		} `json:"custom_fields"`
		Columns []struct {
			Cards []struct {
				CustomFieldValues map[string]string `json:"custom_field_values"`
			} `json:"cards"`
		} `json:"columns"`
	}](t, data)
	if len(after.CustomFields) != 1 || after.CustomFields[0].ID != textField.ID {
		t.Fatalf("fields after delete = %+v", after.CustomFields)
	}
	for _, card := range after.Columns[0].Cards {
		if len(card.CustomFieldValues) != 0 {
			t.Fatalf("values after clear/delete = %+v", card.CustomFieldValues)
		}
	}
}
