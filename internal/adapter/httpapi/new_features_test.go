package httpapi_test

import (
	"net/http"
	"testing"
)

func addBoardMember(t *testing.T, client *http.Client, serverURL, boardID, email string) {
	t.Helper()
	resp, _ := doJSON(t, client, http.MethodPost, serverURL+"/api/v1/boards/"+boardID+"/members", map[string]string{"email": email}, nil)
	requireStatus(t, resp, http.StatusCreated)
}

func TestMultipleAssigneesFlow(t *testing.T) {
	server := newTestServer(t)
	ownerID := createTestAccount(t, server, "multi-owner@example.com", "Owner", false)
	bobID := createTestAccount(t, server, "multi-bob@example.com", "Bob", false)
	carolID := createTestAccount(t, server, "multi-carol@example.com", "Carol", false)
	owner := loginAs(t, server.URL, "multi-owner@example.com")
	bob := loginAs(t, server.URL, "multi-bob@example.com")
	carol := loginAs(t, server.URL, "multi-carol@example.com")

	boardID := createBoard(t, owner, server, "Assignees board")
	addBoardMember(t, owner, server.URL, boardID, "multi-bob@example.com")
	col := createColumn(t, owner, server, boardID, "Todo")
	card := createCard(t, owner, server, boardID, map[string]any{
		"title": "Shared", "column_id": col.ID, "assignee_id": ownerID,
	})
	resp, data := doJSON(t, owner, http.MethodPut, server.URL+"/api/v1/cards/"+card.ID+"/assignees", map[string]any{
		"user_ids": []string{ownerID, bobID, bobID},
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	updated := decode[cardResponse](t, data)
	if len(updated.AssigneeIDs) != 2 {
		t.Fatalf("assignee_ids = %+v", updated.AssigneeIDs)
	}
	var detail struct {
		AssigneeIDs []string `json:"assignee_ids"`
	}
	resp, data = doJSON(t, owner, http.MethodGet, server.URL+"/api/v1/cards/"+card.ID, nil, nil)
	requireStatus(t, resp, http.StatusOK)
	detail = decode[struct {
		AssigneeIDs []string `json:"assignee_ids"`
	}](t, data)
	if len(detail.AssigneeIDs) != 2 {
		t.Fatalf("detail assignee_ids = %+v", detail.AssigneeIDs)
	}

	// My cards and assignee filter return the card for each assignee, once.
	resp, data = doJSON(t, bob, http.MethodGet, server.URL+"/api/v1/me/cards?limit=100", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	mine := decode[cardListResponse](t, data)
	if len(mine.Items) != 1 || mine.Items[0].ID != card.ID {
		t.Fatalf("bob my cards = %+v", mine.Items)
	}
	resp, data = doJSON(t, owner, http.MethodGet, server.URL+"/api/v1/boards/"+boardID+"/cards?assignee_id="+bobID, nil, nil)
	requireStatus(t, resp, http.StatusOK)
	filtered := decode[cardListResponse](t, data)
	if len(filtered.Items) != 1 {
		t.Fatalf("assignee filter = %+v", filtered.Items)
	}

	// Remove one keeps the other; removing the last leaves unassigned.
	resp, data = doJSON(t, owner, http.MethodPut, server.URL+"/api/v1/cards/"+card.ID+"/assignees", map[string]any{
		"user_ids": []string{bobID},
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	one := decode[cardResponse](t, data)
	if len(one.AssigneeIDs) != 1 || one.AssigneeIDs[0] != bobID {
		t.Fatalf("single assignee = %+v", one.AssigneeIDs)
	}
	resp, _ = doJSON(t, owner, http.MethodPut, server.URL+"/api/v1/cards/"+card.ID+"/assignees", map[string]any{
		"user_ids": []string{},
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	resp, _ = doJSON(t, carol, http.MethodPut, server.URL+"/api/v1/cards/"+card.ID+"/assignees", map[string]any{
		"user_ids": []string{carolID},
	}, nil)
	requireStatus(t, resp, http.StatusForbidden)
	resp, _ = doJSON(t, owner, http.MethodPut, server.URL+"/api/v1/cards/"+card.ID+"/assignees", map[string]any{
		"user_ids": []string{"00000000-0000-0000-0000-000000000000"},
	}, nil)
	requireStatus(t, resp, http.StatusUnprocessableEntity)
	_ = carol
}

func TestFormulaCustomFieldsFlow(t *testing.T) {
	server := newTestServer(t)
	createTestAccount(t, server, "formula@example.com", "Formula", false)
	client := loginAs(t, server.URL, "formula@example.com")
	boardID := createBoard(t, client, server, "Formula board")
	col := createColumn(t, client, server, boardID, "Todo")
	card := createCard(t, client, server, boardID, map[string]any{"title": "Calc", "column_id": col.ID})

	createField := func(label, kind, expr string) string {
		resp, data := doJSON(t, client, http.MethodPost, server.URL+"/api/v1/boards/"+boardID+"/custom-fields", map[string]any{
			"label": label, "field_type": kind, "expression": expr,
		}, nil)
		requireStatus(t, resp, http.StatusCreated)
		return decode[struct {
			ID string `json:"id"`
		}](t, data).ID
	}
	prezzo := createField("Prezzo", "number", "")
	quantita := createField("Quantita", "number", "")
	totale := createField("Totale", "formula", "{Prezzo} * {Quantita}")

	// Invalid references and self references are rejected.
	resp, _ := doJSON(t, client, http.MethodPost, server.URL+"/api/v1/boards/"+boardID+"/custom-fields", map[string]any{
		"label": "Bad", "field_type": "formula", "expression": "{Missing} + 1",
	}, nil)
	requireStatus(t, resp, http.StatusUnprocessableEntity)
	resp, _ = doJSON(t, client, http.MethodPost, server.URL+"/api/v1/boards/"+boardID+"/custom-fields", map[string]any{
		"label": "Self", "field_type": "formula", "expression": "{Self} + 1",
	}, nil)
	requireStatus(t, resp, http.StatusUnprocessableEntity)

	setValue := func(fieldID, value string) {
		resp, _ := doJSON(t, client, http.MethodPut, server.URL+"/api/v1/cards/"+card.ID+"/custom-fields/"+fieldID, map[string]string{"value": value}, nil)
		requireStatus(t, resp, http.StatusOK)
	}
	setValue(prezzo, "12.5")
	setValue(quantita, "4")

	type cardCustom struct {
		CustomFieldValues map[string]string `json:"custom_field_values"`
	}
	getCustom := func() map[string]string {
		resp, data := doJSON(t, client, http.MethodGet, server.URL+"/api/v1/cards/"+card.ID, nil, nil)
		requireStatus(t, resp, http.StatusOK)
		return decode[cardCustom](t, data).CustomFieldValues
	}
	values := getCustom()
	if values[totale] != "50" {
		t.Fatalf("formula value = %q, want 50 (%v)", values[totale], values)
	}
	setValue(quantita, "3")
	values = getCustom()
	if values[totale] != "37.5" {
		t.Fatalf("recomputed formula = %q, want 37.5", values[totale])
	}

	// Division by zero degrades to an empty value instead of failing.
	div := createField("Div", "formula", "{Prezzo} / {Quantita}")
	setValue(quantita, "0")
	values = getCustom()
	if values[div] != "" {
		t.Fatalf("division by zero value = %q, want empty", values[div])
	}
	setValue(quantita, "2")

	// Cycles are rejected on update.
	other := createField("OtherFormula", "formula", "{Totale} + 1")
	resp, _ = doJSON(t, client, http.MethodPatch, server.URL+"/api/v1/custom-fields/"+totale, map[string]any{
		"expression": "{OtherFormula} + 1",
	}, nil)
	requireStatus(t, resp, http.StatusUnprocessableEntity)
	_ = other

	// Formula fields are read-only for card values.
	resp, _ = doJSON(t, client, http.MethodPut, server.URL+"/api/v1/cards/"+card.ID+"/custom-fields/"+totale, map[string]string{"value": "999"}, nil)
	requireStatus(t, resp, http.StatusUnprocessableEntity)

	// Deleting a referenced field is rejected; unreferenced formula can be deleted.
	resp, _ = doJSON(t, client, http.MethodDelete, server.URL+"/api/v1/custom-fields/"+quantita, nil, nil)
	requireStatus(t, resp, http.StatusUnprocessableEntity)
	resp, _ = doJSON(t, client, http.MethodDelete, server.URL+"/api/v1/custom-fields/"+other, nil, nil)
	requireStatus(t, resp, http.StatusNoContent)
}
