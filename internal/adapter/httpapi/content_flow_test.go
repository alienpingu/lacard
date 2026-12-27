package httpapi_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"
)

type columnResponse struct {
	ID       string `json:"id"`
	BoardID  string `json:"board_id"`
	Title    string `json:"title"`
	Position int64  `json:"position"`
}

type columnListResponse struct {
	Items []columnResponse `json:"items"`
}

type tagResponse struct {
	ID      string `json:"id"`
	BoardID string `json:"board_id"`
	Name    string `json:"name"`
	Color   string `json:"color"`
}

type checklistResponse struct {
	ID       string `json:"id"`
	CardID   string `json:"card_id"`
	Text     string `json:"text"`
	Done     bool   `json:"done"`
	Position int64  `json:"position"`
}

type commentResponse struct {
	ID              string    `json:"id"`
	BoardID         string    `json:"board_id"`
	CardID          string    `json:"card_id"`
	AuthorID        string    `json:"author_id"`
	AuthorName      string    `json:"author_name"`
	AuthorEmail     string    `json:"author_email"`
	AuthorAvatarURL string    `json:"author_avatar_url"`
	Body            string    `json:"body"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type commentListResponse struct {
	Items []commentResponse `json:"items"`
}

type cardResponse struct {
	ID                 string              `json:"id"`
	BoardID            string              `json:"board_id"`
	ColumnID           *string             `json:"column_id"`
	ParentID           *string             `json:"parent_id"`
	Title              string              `json:"title"`
	Description        string              `json:"description"`
	Position           int64               `json:"position"`
	StartAt            *time.Time          `json:"start_at"`
	DueAt              *time.Time          `json:"due_at"`
	Estimate           *float64            `json:"estimate"`
	DescendantEstimate float64             `json:"descendant_estimate"`
	DescendantCount    int                 `json:"descendant_count"`
	CommentCount       int                 `json:"comment_count"`
	BlockedByCardID    *string             `json:"blocked_by_card_id"`
	Blocked            bool                `json:"blocked"`
	Done               bool                `json:"done"`
	AssigneeID         *string             `json:"assignee_id"`
	AssigneeIDs        []string            `json:"assignee_ids"`
	Tags               []tagResponse       `json:"tags"`
	Checklist          []checklistResponse `json:"checklist"`
	Comments           []commentResponse   `json:"comments"`
	Children           []cardResponse      `json:"children"`
}

type cardListResponse struct {
	Items []cardResponse `json:"items"`
}

type snapshotColumnResponse struct {
	ID    string         `json:"id"`
	Title string         `json:"title"`
	Cards []cardResponse `json:"cards"`
}

type snapshotMemberResponse struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
}

type snapshotResponse struct {
	Board struct {
		ID      string `json:"id"`
		Name    string `json:"name"`
		Role    string `json:"role"`
		Version int64  `json:"version"`
	} `json:"board"`
	Members   []snapshotMemberResponse `json:"members"`
	Columns   []snapshotColumnResponse `json:"columns"`
	Tags      []tagResponse            `json:"tags"`
	CardCount int                      `json:"card_count"`
	Truncated bool                     `json:"truncated"`
}

func registerUser(t *testing.T, server *httptest.Server, email, name string) (*http.Client, string) {
	t.Helper()
	id := createTestAccount(t, server, email, name, false)
	client := newClient(t)
	resp, _ := doJSON(t, client, http.MethodPost, server.URL+"/api/v1/auth/login", map[string]string{
		"email": email, "password": testPassword,
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	return client, id
}

func createBoard(t *testing.T, client *http.Client, server *httptest.Server, name string) string {
	t.Helper()
	resp, data := doJSON(t, client, http.MethodPost, server.URL+"/api/v1/boards", map[string]string{
		"name": name,
	}, nil)
	requireStatus(t, resp, http.StatusCreated)
	return decode[boardResponse](t, data).ID
}

func createColumn(t *testing.T, client *http.Client, server *httptest.Server, boardID, title string) columnResponse {
	t.Helper()
	resp, data := doJSON(t, client, http.MethodPost, server.URL+"/api/v1/boards/"+boardID+"/columns", map[string]string{
		"title": title,
	}, nil)
	requireStatus(t, resp, http.StatusCreated)
	return decode[columnResponse](t, data)
}

func listColumns(t *testing.T, client *http.Client, server *httptest.Server, boardID string) []columnResponse {
	t.Helper()
	resp, data := doJSON(t, client, http.MethodGet, server.URL+"/api/v1/boards/"+boardID+"/columns", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	return decode[columnListResponse](t, data).Items
}

func createTag(t *testing.T, client *http.Client, server *httptest.Server, boardID, name, color string) tagResponse {
	t.Helper()
	resp, data := doJSON(t, client, http.MethodPost, server.URL+"/api/v1/boards/"+boardID+"/tags", map[string]string{
		"name":  name,
		"color": color,
	}, nil)
	requireStatus(t, resp, http.StatusCreated)
	return decode[tagResponse](t, data)
}

func createCard(t *testing.T, client *http.Client, server *httptest.Server, boardID string, body map[string]any) cardResponse {
	t.Helper()
	resp, data := doJSON(t, client, http.MethodPost, server.URL+"/api/v1/boards/"+boardID+"/cards", body, nil)
	requireStatus(t, resp, http.StatusCreated)
	return decode[cardResponse](t, data)
}

func createChecklistItem(t *testing.T, client *http.Client, server *httptest.Server, cardID, text string) checklistResponse {
	t.Helper()
	resp, data := doJSON(t, client, http.MethodPost, server.URL+"/api/v1/cards/"+cardID+"/checklist", map[string]string{
		"text": text,
	}, nil)
	requireStatus(t, resp, http.StatusCreated)
	return decode[checklistResponse](t, data)
}

func createComment(t *testing.T, client *http.Client, server *httptest.Server, cardID, body string) commentResponse {
	t.Helper()
	resp, data := doJSON(t, client, http.MethodPost, server.URL+"/api/v1/cards/"+cardID+"/comments", map[string]string{
		"body": body,
	}, nil)
	requireStatus(t, resp, http.StatusCreated)
	return decode[commentResponse](t, data)
}

func listComments(t *testing.T, client *http.Client, server *httptest.Server, cardID string) []commentResponse {
	t.Helper()
	resp, data := doJSON(t, client, http.MethodGet, server.URL+"/api/v1/cards/"+cardID+"/comments", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	return decode[commentListResponse](t, data).Items
}

func getCard(t *testing.T, client *http.Client, server *httptest.Server, cardID string) cardResponse {
	t.Helper()
	resp, data := doJSON(t, client, http.MethodGet, server.URL+"/api/v1/cards/"+cardID, nil, nil)
	requireStatus(t, resp, http.StatusOK)
	return decode[cardResponse](t, data)
}

func getSnapshot(t *testing.T, client *http.Client, server *httptest.Server, boardID string) snapshotResponse {
	t.Helper()
	resp, data := doJSON(t, client, http.MethodGet, server.URL+"/api/v1/boards/"+boardID+"/snapshot", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	return decode[snapshotResponse](t, data)
}

func searchCards(t *testing.T, client *http.Client, server *httptest.Server, boardID, query string) []cardResponse {
	t.Helper()
	url := server.URL + "/api/v1/boards/" + boardID + "/cards"
	if query != "" {
		url += "?" + query
	}
	resp, data := doJSON(t, client, http.MethodGet, url, nil, nil)
	requireStatus(t, resp, http.StatusOK)
	return decode[cardListResponse](t, data).Items
}

func moveCard(t *testing.T, client *http.Client, server *httptest.Server, cardID string, body map[string]any) cardResponse {
	t.Helper()
	resp, data := doJSON(t, client, http.MethodPost, server.URL+"/api/v1/cards/"+cardID+"/move", body, nil)
	requireStatus(t, resp, http.StatusOK)
	return decode[cardResponse](t, data)
}

func findCard(cards []cardResponse, id string) *cardResponse {
	for i := range cards {
		if cards[i].ID == id {
			return &cards[i]
		}
	}
	return nil
}

func findSnapshotColumn(snapshot snapshotResponse, id string) *snapshotColumnResponse {
	for i := range snapshot.Columns {
		if snapshot.Columns[i].ID == id {
			return &snapshot.Columns[i]
		}
	}
	return nil
}

func cardTitles(cards []cardResponse) []string {
	titles := make([]string, 0, len(cards))
	for _, card := range cards {
		titles = append(titles, card.Title)
	}
	return titles
}

func TestContentLifecycle(t *testing.T) {
	server := newTestServer(t)
	alice, aliceID := registerUser(t, server, "alice-content@example.com", "Alice")

	boardID := createBoard(t, alice, server, "Content")
	todo := createColumn(t, alice, server, boardID, "Todo")
	doing := createColumn(t, alice, server, boardID, "Doing")
	bug := createTag(t, alice, server, boardID, "bug", "#ff5630")
	ui := createTag(t, alice, server, boardID, "ui", "#36b37e")

	due := time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)
	parent := createCard(t, alice, server, boardID, map[string]any{
		"column_id":   todo.ID,
		"title":       "Parent",
		"description": "parent description",
		"due_at":      due,
		"assignee_id": aliceID,
		"tag_ids":     []string{bug.ID},
	})
	child := createCard(t, alice, server, boardID, map[string]any{
		"parent_id": parent.ID,
		"title":     "Child",
		"tag_ids":   []string{ui.ID},
	})
	item := createChecklistItem(t, alice, server, child.ID, "Step one")

	snapshot := getSnapshot(t, alice, server, boardID)
	if snapshot.Board.Role != "owner" || snapshot.CardCount != 2 || len(snapshot.Members) != 1 {
		t.Fatalf("unexpected snapshot metadata: %+v", snapshot)
	}
	if snapshot.Board.Version == 0 {
		t.Fatal("board version was not bumped")
	}

	resp, data := doJSON(t, alice, http.MethodGet, server.URL+"/api/v1/boards/"+boardID+"/snapshot?max_cards=1", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	truncated := decode[snapshotResponse](t, data)
	if !truncated.Truncated || truncated.CardCount != 2 {
		t.Fatalf("unexpected truncated snapshot: %+v", truncated)
	}

	resp, data = doJSON(t, alice, http.MethodPatch, server.URL+"/api/v1/columns/"+todo.ID, map[string]string{
		"title": "Backlog",
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	if renamed := decode[columnResponse](t, data); renamed.Title != "Backlog" {
		t.Fatalf("column was not renamed: %+v", renamed)
	}

	resp, _ = doJSON(t, alice, http.MethodPost, server.URL+"/api/v1/boards/"+boardID+"/tags", map[string]string{
		"name":  "bug",
		"color": "#000000",
	}, nil)
	requireStatus(t, resp, http.StatusConflict)
	if len(snapshot.Columns) != 2 || len(snapshot.Tags) != 2 {
		t.Fatalf("unexpected snapshot collections: %+v", snapshot)
	}
	todoView := findSnapshotColumn(snapshot, todo.ID)
	if todoView == nil || len(todoView.Cards) != 1 {
		t.Fatalf("unexpected todo column: %+v", todoView)
	}
	root := todoView.Cards[0]
	if root.ID != parent.ID || len(root.Children) != 1 || root.Children[0].ID != child.ID {
		t.Fatalf("unexpected card tree: %+v", root)
	}
	if len(root.Tags) != 1 || root.Tags[0].Name != "bug" {
		t.Fatalf("parent tags = %+v", root.Tags)
	}
	if len(root.Children[0].Tags) != 1 || len(root.Children[0].Checklist) != 1 {
		t.Fatalf("child details = %+v", root.Children[0])
	}

	parentDetail := getCard(t, alice, server, parent.ID)
	if len(parentDetail.Children) != 1 || len(parentDetail.Tags) != 1 || len(parentDetail.Checklist) != 0 {
		t.Fatalf("unexpected parent detail: %+v", parentDetail)
	}
	childDetail := getCard(t, alice, server, child.ID)
	if len(childDetail.Tags) != 1 || len(childDetail.Checklist) != 1 {
		t.Fatalf("unexpected child detail: %+v", childDetail)
	}

	byAssignee := searchCards(t, alice, server, boardID, "assignee_id="+aliceID)
	if findCard(byAssignee, parent.ID) == nil {
		t.Fatalf("assignee search did not return parent: %+v", byAssignee)
	}

	resp, data = doJSON(t, alice, http.MethodPatch, server.URL+"/api/v1/cards/"+parent.ID, map[string]any{
		"title":          "Parent edited",
		"done":           true,
		"clear_due_at":   true,
		"clear_assignee": true,
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	updated := decode[cardResponse](t, data)
	if updated.Title != "Parent edited" || !updated.Done || updated.DueAt != nil || updated.AssigneeID != nil {
		t.Fatalf("unexpected updated card: %+v", updated)
	}

	moved := moveCard(t, alice, server, parent.ID, map[string]any{"column_id": doing.ID})
	if moved.ColumnID == nil || *moved.ColumnID != doing.ID {
		t.Fatalf("card was not moved: %+v", moved)
	}

	resp, data = doJSON(t, alice, http.MethodPost, server.URL+"/api/v1/cards/"+child.ID+"/move", map[string]any{
		"column_id": todo.ID,
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	if promoted := decode[cardResponse](t, data); promoted.ParentID != nil || promoted.ColumnID == nil || *promoted.ColumnID != todo.ID {
		t.Fatalf("sub-card was not promoted: %+v", promoted)
	}
	resp, data = doJSON(t, alice, http.MethodPost, server.URL+"/api/v1/cards/"+child.ID+"/move", map[string]any{
		"parent_id": parent.ID,
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	if reparented := decode[cardResponse](t, data); reparented.ParentID == nil || *reparented.ParentID != parent.ID {
		t.Fatalf("sub-card was not reparented: %+v", reparented)
	}

	resp, data = doJSON(t, alice, http.MethodPatch, server.URL+"/api/v1/checklist/"+item.ID, map[string]any{
		"done": true,
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	if updatedItem := decode[checklistResponse](t, data); !updatedItem.Done {
		t.Fatalf("checklist item was not completed: %+v", updatedItem)
	}

	resp, _ = doJSON(t, alice, http.MethodDelete, server.URL+"/api/v1/columns/"+doing.ID, nil, nil)
	requireStatus(t, resp, http.StatusConflict)

	empty := createColumn(t, alice, server, boardID, "Empty")
	resp, _ = doJSON(t, alice, http.MethodDelete, server.URL+"/api/v1/columns/"+empty.ID, nil, nil)
	requireStatus(t, resp, http.StatusNoContent)

	resp, _ = doJSON(t, alice, http.MethodDelete, server.URL+"/api/v1/tags/"+ui.ID, nil, nil)
	requireStatus(t, resp, http.StatusNoContent)
	if after := getCard(t, alice, server, child.ID); len(after.Tags) != 0 {
		t.Fatalf("tag links were not cascaded: %+v", after.Tags)
	}

	resp, _ = doJSON(t, alice, http.MethodDelete, server.URL+"/api/v1/cards/"+parent.ID, nil, nil)
	requireStatus(t, resp, http.StatusNoContent)
	resp, _ = doJSON(t, alice, http.MethodGet, server.URL+"/api/v1/cards/"+child.ID, nil, nil)
	requireStatus(t, resp, http.StatusNotFound)

	snapshot = getSnapshot(t, alice, server, boardID)
	if snapshot.CardCount != 0 {
		t.Fatalf("card count after delete = %d", snapshot.CardCount)
	}

	resp, _ = doJSON(t, alice, http.MethodDelete, server.URL+"/api/v1/tags/"+bug.ID, nil, nil)
	requireStatus(t, resp, http.StatusNoContent)
}

func TestCardAndColumnOrdering(t *testing.T) {
	server := newTestServer(t)
	alice, _ := registerUser(t, server, "alice-order@example.com", "Alice")

	boardID := createBoard(t, alice, server, "Ordering")
	todo := createColumn(t, alice, server, boardID, "Todo")
	doing := createColumn(t, alice, server, boardID, "Doing")

	ids := make([]string, 0, 12)
	for i := 1; i <= 12; i++ {
		card := createCard(t, alice, server, boardID, map[string]any{
			"column_id": todo.ID,
			"title":     fmt.Sprintf("R%02d", i),
		})
		ids = append(ids, card.ID)
	}

	first := ids[0]
	for i := 1; i < len(ids); i++ {
		moveCard(t, alice, server, ids[i], map[string]any{"before_id": first})
		first = ids[i]
	}

	ordered := searchCards(t, alice, server, boardID, "column_id="+todo.ID+"&limit=100")
	want := []string{"R12", "R11", "R10", "R09", "R08", "R07", "R06", "R05", "R04", "R03", "R02", "R01"}
	if got := cardTitles(ordered); !slices.Equal(got, want) {
		t.Fatalf("card order = %v, want %v", got, want)
	}

	moveCard(t, alice, server, ids[5], map[string]any{})
	ordered = searchCards(t, alice, server, boardID, "column_id="+todo.ID+"&limit=100")
	if last := ordered[len(ordered)-1]; last.Title != "R06" {
		t.Fatalf("last card = %q, want R06", last.Title)
	}

	third := createColumn(t, alice, server, boardID, "Third")
	resp, _ := doJSON(t, alice, http.MethodPost, server.URL+"/api/v1/columns/"+third.ID+"/move", map[string]any{
		"before_id": todo.ID,
	}, nil)
	requireStatus(t, resp, http.StatusOK)

	columns := listColumns(t, alice, server, boardID)
	gotColumns := make([]string, 0, len(columns))
	for _, column := range columns {
		gotColumns = append(gotColumns, column.Title)
	}
	if wantColumns := []string{third.Title, todo.Title, doing.Title}; !slices.Equal(gotColumns, wantColumns) {
		t.Fatalf("column order = %v, want %v", gotColumns, wantColumns)
	}
}

func TestCardSearchDueAndAccess(t *testing.T) {
	server := newTestServer(t)
	alice, aliceID := registerUser(t, server, "alice-search@example.com", "Alice")

	boardID := createBoard(t, alice, server, "Search")
	todo := createColumn(t, alice, server, boardID, "Todo")
	bug := createTag(t, alice, server, boardID, "bug", "#ff5630")

	now := time.Now().UTC()
	overdue := createCard(t, alice, server, boardID, map[string]any{
		"column_id":   todo.ID,
		"title":       "Overdue",
		"due_at":      now.Add(-2 * time.Hour).Format(time.RFC3339),
		"assignee_id": aliceID,
		"tag_ids":     []string{bug.ID},
	})
	todayDue := time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, time.UTC)
	today := createCard(t, alice, server, boardID, map[string]any{
		"column_id":   todo.ID,
		"title":       "Today",
		"due_at":      todayDue.Format(time.RFC3339),
		"assignee_id": aliceID,
	})
	future := createCard(t, alice, server, boardID, map[string]any{
		"column_id": todo.ID,
		"title":     "Future",
		"due_at":    now.Add(48 * time.Hour).Format(time.RFC3339),
	})
	noDue := createCard(t, alice, server, boardID, map[string]any{
		"column_id": todo.ID,
		"title":     "No due",
	})

	assertHas := func(cards []cardResponse, id, label string) {
		t.Helper()
		if findCard(cards, id) == nil {
			t.Fatalf("%s did not contain %s", label, id)
		}
	}
	assertNotHas := func(cards []cardResponse, id, label string) {
		t.Helper()
		if findCard(cards, id) != nil {
			t.Fatalf("%s unexpectedly contained %s", label, id)
		}
	}

	overdueCards := searchCards(t, alice, server, boardID, "due=overdue&tz=UTC")
	assertHas(overdueCards, overdue.ID, "due=overdue")
	assertNotHas(overdueCards, future.ID, "due=overdue")
	assertNotHas(overdueCards, noDue.ID, "due=overdue")

	todayCards := searchCards(t, alice, server, boardID, "due=today&tz=UTC")
	assertHas(todayCards, today.ID, "due=today")
	assertNotHas(todayCards, future.ID, "due=today")
	assertNotHas(todayCards, noDue.ID, "due=today")

	weekCards := searchCards(t, alice, server, boardID, "due=week&tz=UTC")
	assertHas(weekCards, overdue.ID, "due=week")
	assertHas(weekCards, today.ID, "due=week")
	assertHas(weekCards, future.ID, "due=week")
	assertNotHas(weekCards, noDue.ID, "due=week")

	noneCards := searchCards(t, alice, server, boardID, "due=none")
	assertHas(noneCards, noDue.ID, "due=none")
	assertNotHas(noneCards, overdue.ID, "due=none")

	queryCards := searchCards(t, alice, server, boardID, "q=Overdue")
	assertHas(queryCards, overdue.ID, "q=Overdue")
	assertNotHas(queryCards, today.ID, "q=Overdue")

	tagCards := searchCards(t, alice, server, boardID, "tag_id="+bug.ID)
	assertHas(tagCards, overdue.ID, "tag filter")
	assertNotHas(tagCards, today.ID, "tag filter")

	assigneeCards := searchCards(t, alice, server, boardID, "assignee_id="+aliceID)
	assertHas(assigneeCards, overdue.ID, "assignee filter")
	assertHas(assigneeCards, today.ID, "assignee filter")
	assertNotHas(assigneeCards, future.ID, "assignee filter")

	resp, data := doJSON(t, alice, http.MethodGet, server.URL+"/api/v1/me/cards", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	mine := decode[cardListResponse](t, data)
	assertHas(mine.Items, overdue.ID, "me/cards")
	assertHas(mine.Items, today.ID, "me/cards")
	assertNotHas(mine.Items, future.ID, "me/cards")

	resp, _ = doJSON(t, alice, http.MethodPatch, server.URL+"/api/v1/cards/"+today.ID, map[string]any{
		"done": true,
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	todayCards = searchCards(t, alice, server, boardID, "due=today&tz=UTC")
	assertNotHas(todayCards, today.ID, "due=today after completion")

	doneCards := searchCards(t, alice, server, boardID, "done=true")
	assertHas(doneCards, today.ID, "done=true")

	resp, data = doJSON(t, alice, http.MethodPost, server.URL+"/api/v1/auth/tokens", map[string]any{
		"name":   "read-only",
		"scopes": []string{"read"},
	}, nil)
	requireStatus(t, resp, http.StatusCreated)
	readOnly := decode[tokenResponse](t, data)

	bearer := newClient(t)
	authHeader := map[string]string{"Authorization": "Bearer " + readOnly.Token}
	resp, _ = doJSON(t, bearer, http.MethodGet, server.URL+"/api/v1/boards/"+boardID+"/snapshot", nil, authHeader)
	requireStatus(t, resp, http.StatusOK)
	resp, _ = doJSON(t, bearer, http.MethodPost, server.URL+"/api/v1/boards/"+boardID+"/cards", map[string]any{
		"column_id": todo.ID,
		"title":     "Denied",
	}, authHeader)
	requireStatus(t, resp, http.StatusForbidden)

	bob, _ := registerUser(t, server, "bob-search@example.com", "Bob")
	resp, _ = doJSON(t, alice, http.MethodPost, server.URL+"/api/v1/boards/"+boardID+"/members", map[string]string{
		"email": "bob-search@example.com",
	}, nil)
	requireStatus(t, resp, http.StatusCreated)

	resp, _ = doJSON(t, bob, http.MethodPost, server.URL+"/api/v1/boards/"+boardID+"/cards", map[string]any{
		"column_id": todo.ID,
		"title":     "Bob card",
	}, nil)
	requireStatus(t, resp, http.StatusCreated)

	carol, _ := registerUser(t, server, "carol-search@example.com", "Carol")
	resp, _ = doJSON(t, carol, http.MethodGet, server.URL+"/api/v1/boards/"+boardID+"/snapshot", nil, nil)
	requireStatus(t, resp, http.StatusForbidden)
	resp, _ = doJSON(t, carol, http.MethodPost, server.URL+"/api/v1/boards/"+boardID+"/cards", map[string]any{
		"column_id": todo.ID,
		"title":     "Carol card",
	}, nil)
	requireStatus(t, resp, http.StatusForbidden)
}

func TestCardPlanningFields(t *testing.T) {
	server := newTestServer(t)
	alice, _ := registerUser(t, server, "alice-planning@example.com", "Alice")

	boardID := createBoard(t, alice, server, "Planning")
	todo := createColumn(t, alice, server, boardID, "Todo")

	now := time.Now().UTC()
	start := now.Add(-2 * time.Hour).Format(time.RFC3339)
	due := now.Add(2 * time.Hour).Format(time.RFC3339)

	blocker := createCard(t, alice, server, boardID, map[string]any{
		"column_id": todo.ID,
		"title":     "Blocker",
	})
	blocked := createCard(t, alice, server, boardID, map[string]any{
		"column_id":          todo.ID,
		"title":              "Blocked",
		"start_at":           start,
		"due_at":             due,
		"estimate":           3.5,
		"blocked_by_card_id": blocker.ID,
	})
	if blocked.StartAt == nil || blocked.DueAt == nil {
		t.Fatalf("planning dates were not returned: %+v", blocked)
	}
	if blocked.Estimate == nil || *blocked.Estimate != 3.5 {
		t.Fatalf("estimate = %v, want 3.5", blocked.Estimate)
	}
	if blocked.BlockedByCardID == nil || *blocked.BlockedByCardID != blocker.ID || !blocked.Blocked {
		t.Fatalf("unexpected blocking state: %+v", blocked)
	}

	snapshot := getSnapshot(t, alice, server, boardID)
	todoView := findSnapshotColumn(snapshot, todo.ID)
	if todoView == nil {
		t.Fatal("snapshot is missing the todo column")
	}
	snapshotBlocked := findCard(todoView.Cards, blocked.ID)
	if snapshotBlocked == nil || !snapshotBlocked.Blocked {
		t.Fatalf("snapshot did not mark the card blocked: %+v", snapshotBlocked)
	}

	searched := searchCards(t, alice, server, boardID, "q=Blocked")
	found := findCard(searched, blocked.ID)
	if found == nil || !found.Blocked {
		t.Fatalf("search did not mark the card blocked: %+v", found)
	}

	resp, _ := doJSON(t, alice, http.MethodPatch, server.URL+"/api/v1/cards/"+blocker.ID, map[string]any{
		"done": true,
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	if after := getCard(t, alice, server, blocked.ID); after.Blocked {
		t.Fatalf("card stayed blocked after the blocker completed: %+v", after)
	}

	resp, data := doJSON(t, alice, http.MethodPatch, server.URL+"/api/v1/cards/"+blocked.ID, map[string]any{
		"clear_start_at":   true,
		"clear_estimate":   true,
		"clear_blocked_by": true,
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	cleared := decode[cardResponse](t, data)
	if cleared.StartAt != nil || cleared.Estimate != nil || cleared.BlockedByCardID != nil || cleared.Blocked {
		t.Fatalf("planning fields were not cleared: %+v", cleared)
	}

	resp, _ = doJSON(t, alice, http.MethodPost, server.URL+"/api/v1/boards/"+boardID+"/cards", map[string]any{
		"column_id": todo.ID,
		"title":     "Bad schedule",
		"start_at":  now.Add(2 * time.Hour).Format(time.RFC3339),
		"due_at":    now.Add(-2 * time.Hour).Format(time.RFC3339),
	}, nil)
	requireStatus(t, resp, http.StatusUnprocessableEntity)

	resp, _ = doJSON(t, alice, http.MethodPost, server.URL+"/api/v1/boards/"+boardID+"/cards", map[string]any{
		"column_id": todo.ID,
		"title":     "Negative estimate",
		"estimate":  -1,
	}, nil)
	requireStatus(t, resp, http.StatusUnprocessableEntity)

	resp, _ = doJSON(t, alice, http.MethodPatch, server.URL+"/api/v1/cards/"+blocked.ID, map[string]any{
		"blocked_by_card_id": blocked.ID,
	}, nil)
	requireStatus(t, resp, http.StatusUnprocessableEntity)

	otherBoard := createBoard(t, alice, server, "Other")
	otherColumn := createColumn(t, alice, server, otherBoard, "Todo")
	otherCard := createCard(t, alice, server, otherBoard, map[string]any{
		"column_id": otherColumn.ID,
		"title":     "Other card",
	})
	resp, _ = doJSON(t, alice, http.MethodPatch, server.URL+"/api/v1/cards/"+blocked.ID, map[string]any{
		"blocked_by_card_id": otherCard.ID,
	}, nil)
	requireStatus(t, resp, http.StatusUnprocessableEntity)

	a := createCard(t, alice, server, boardID, map[string]any{
		"column_id": todo.ID,
		"title":     "Cycle A",
	})
	b := createCard(t, alice, server, boardID, map[string]any{
		"column_id":          todo.ID,
		"title":              "Cycle B",
		"blocked_by_card_id": a.ID,
	})
	resp, _ = doJSON(t, alice, http.MethodPatch, server.URL+"/api/v1/cards/"+a.ID, map[string]any{
		"blocked_by_card_id": b.ID,
	}, nil)
	requireStatus(t, resp, http.StatusUnprocessableEntity)

	blocker3 := createCard(t, alice, server, boardID, map[string]any{
		"column_id": todo.ID,
		"title":     "Temporary blocker",
	})
	blocked3 := createCard(t, alice, server, boardID, map[string]any{
		"column_id":          todo.ID,
		"title":              "Orphaned blocked card",
		"blocked_by_card_id": blocker3.ID,
	})
	resp, _ = doJSON(t, alice, http.MethodDelete, server.URL+"/api/v1/cards/"+blocker3.ID, nil, nil)
	requireStatus(t, resp, http.StatusNoContent)
	afterDelete := getCard(t, alice, server, blocked3.ID)
	if afterDelete.BlockedByCardID != nil || afterDelete.Blocked {
		t.Fatalf("deleting the blocker did not clear the link: %+v", afterDelete)
	}
}

func TestCommentsAndDescendantRollups(t *testing.T) {
	server := newTestServer(t)
	alice, _ := registerUser(t, server, "alice-comments@example.com", "Alice")
	bob, _ := registerUser(t, server, "bob-comments@example.com", "Bob")
	carol, _ := registerUser(t, server, "carol-comments@example.com", "Carol")

	boardID := createBoard(t, alice, server, "Comments")
	resp, _ := doJSON(t, alice, http.MethodPost, server.URL+"/api/v1/boards/"+boardID+"/members", map[string]string{
		"email": "bob-comments@example.com",
	}, nil)
	requireStatus(t, resp, http.StatusCreated)

	todo := createColumn(t, alice, server, boardID, "Todo")
	parent := createCard(t, alice, server, boardID, map[string]any{
		"column_id": todo.ID,
		"title":     "Parent",
		"estimate":  8,
	})
	childA := createCard(t, alice, server, boardID, map[string]any{
		"parent_id": parent.ID,
		"title":     "Child A",
		"estimate":  4,
	})
	childB := createCard(t, alice, server, boardID, map[string]any{
		"parent_id": parent.ID,
		"title":     "Child B",
		"estimate":  4,
	})
	createCard(t, alice, server, boardID, map[string]any{
		"parent_id": childA.ID,
		"title":     "Grandchild",
		"estimate":  2,
	})

	first := createComment(t, alice, server, parent.ID, "First comment")
	second := createComment(t, bob, server, parent.ID, "Bob's comment")

	listed := listComments(t, alice, server, parent.ID)
	if len(listed) != 2 || listed[0].ID != first.ID || listed[1].ID != second.ID {
		t.Fatalf("unexpected comment order: %+v", listed)
	}
	if listed[1].AuthorName != "Bob" {
		t.Fatalf("comment author = %q, want Bob", listed[1].AuthorName)
	}

	card := getCard(t, alice, server, parent.ID)
	if card.CommentCount != 2 || len(card.Comments) != 2 {
		t.Fatalf("card comments = %d/%d, want 2/2", card.CommentCount, len(card.Comments))
	}
	if card.DescendantEstimate != 10 || card.DescendantCount != 3 {
		t.Fatalf("rollup = %v/%d, want 10/3", card.DescendantEstimate, card.DescendantCount)
	}

	snapshot := getSnapshot(t, alice, server, boardID)
	todoView := findSnapshotColumn(snapshot, todo.ID)
	if todoView == nil {
		t.Fatal("snapshot is missing the todo column")
	}
	snapshotParent := findCard(todoView.Cards, parent.ID)
	if snapshotParent == nil {
		t.Fatal("snapshot is missing the parent card")
	}
	if snapshotParent.CommentCount != 2 || snapshotParent.DescendantEstimate != 10 ||
		snapshotParent.DescendantCount != 3 {
		t.Fatalf("snapshot parent = %+v", snapshotParent)
	}
	snapshotChildA := findCard(snapshotParent.Children, childA.ID)
	if snapshotChildA == nil || snapshotChildA.DescendantEstimate != 2 ||
		snapshotChildA.DescendantCount != 1 {
		t.Fatalf("snapshot child A = %+v", snapshotChildA)
	}
	if snapshotChild := findCard(snapshotParent.Children, childB.ID); snapshotChild == nil {
		t.Fatal("snapshot is missing child B")
	}

	// The author may edit their own comment.
	resp, data := doJSON(t, bob, http.MethodPatch, server.URL+"/api/v1/comments/"+second.ID, map[string]string{
		"body": "Edited by Bob",
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	if updated := decode[commentResponse](t, data); updated.Body != "Edited by Bob" {
		t.Fatalf("comment body = %q, want the edited body", updated.Body)
	}

	// A different member cannot edit someone else's comment.
	resp, _ = doJSON(t, bob, http.MethodPatch, server.URL+"/api/v1/comments/"+first.ID, map[string]string{
		"body": "Hijacked",
	}, nil)
	requireStatus(t, resp, http.StatusForbidden)

	// The board owner may moderate any comment.
	resp, _ = doJSON(t, alice, http.MethodPatch, server.URL+"/api/v1/comments/"+second.ID, map[string]string{
		"body": "Moderated by the owner",
	}, nil)
	requireStatus(t, resp, http.StatusOK)

	// Non-members cannot read comments.
	resp, _ = doJSON(t, carol, http.MethodGet, server.URL+"/api/v1/cards/"+parent.ID+"/comments", nil, nil)
	requireStatus(t, resp, http.StatusForbidden)

	// Deleting a card removes its comments.
	createComment(t, alice, server, childB.ID, "Comment on a doomed card")
	resp, _ = doJSON(t, alice, http.MethodDelete, server.URL+"/api/v1/cards/"+childB.ID, nil, nil)
	requireStatus(t, resp, http.StatusNoContent)
	resp, _ = doJSON(t, alice, http.MethodGet, server.URL+"/api/v1/cards/"+childB.ID+"/comments", nil, nil)
	requireStatus(t, resp, http.StatusNotFound)

	resp, _ = doJSON(t, alice, http.MethodDelete, server.URL+"/api/v1/comments/"+first.ID, nil, nil)
	requireStatus(t, resp, http.StatusNoContent)
	if comments := listComments(t, alice, server, parent.ID); len(comments) != 1 {
		t.Fatalf("comments after delete = %+v, want one", comments)
	}
}
