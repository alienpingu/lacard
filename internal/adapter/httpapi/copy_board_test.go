package httpapi_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/alienpingu/lacard/internal/domain"
)

type copySpaceResponse struct {
	ID      string          `json:"id"`
	Name    string          `json:"name"`
	Role    string          `json:"role"`
	Boards  []boardResponse `json:"boards"`
	Members []struct {
		UserID string `json:"user_id"`
		Email  string `json:"email"`
		Role   string `json:"role"`
	} `json:"members"`
}

func createSpace(t *testing.T, client *http.Client, serverURL, name string) copySpaceResponse {
	t.Helper()
	resp, data := doJSON(t, client, http.MethodPost, serverURL+"/api/v1/spaces", map[string]string{"name": name}, nil)
	requireStatus(t, resp, http.StatusCreated)
	return decode[copySpaceResponse](t, data)
}

func createBoardInSpace(t *testing.T, client *http.Client, serverURL, name, spaceID string) boardResponse {
	t.Helper()
	resp, data := doJSON(t, client, http.MethodPost, serverURL+"/api/v1/boards", map[string]string{
		"name": name, "space_id": spaceID,
	}, nil)
	requireStatus(t, resp, http.StatusCreated)
	return decode[boardResponse](t, data)
}

func addSpaceMember(t *testing.T, client *http.Client, serverURL, spaceID, email string) {
	t.Helper()
	resp, _ := doJSON(t, client, http.MethodPost, serverURL+"/api/v1/spaces/"+spaceID+"/members", map[string]string{
		"email": email,
	}, nil)
	requireStatus(t, resp, http.StatusCreated)
}

func TestCopyBoard(t *testing.T) {
	stack := newTestStack(t, nil)
	server := stack.Server
	alice, aliceID := registerUser(t, server, "alice-copy@example.com", "Alice")
	_, bobID := registerUser(t, server, "bob-copy@example.com", "Bob")
	_, carolID := registerUser(t, server, "carol-copy@example.com", "Carol")

	sourceSpace := createSpace(t, alice, server.URL, "Source space")
	mustAdd := func(spaceID, email string) {
		addSpaceMember(t, alice, server.URL, spaceID, email)
	}
	mustAdd(sourceSpace.ID, "bob-copy@example.com")
	mustAdd(sourceSpace.ID, "carol-copy@example.com")

	destSpace := createSpace(t, alice, server.URL, "Destination space")
	mustAdd(destSpace.ID, "bob-copy@example.com")

	// Seed a standalone destination board so positions are predictable.
	createBoardInSpace(t, alice, server.URL, "Existing dest board", destSpace.ID)

	source := createBoardInSpace(t, alice, server.URL, "Source board", sourceSpace.ID)
	todo := createColumn(t, alice, server, source.ID, "Todo")
	doing := createColumn(t, alice, server, source.ID, "Doing")
	bug := createTag(t, alice, server, source.ID, "bug", "#ff5630")
	ui := createTag(t, alice, server, source.ID, "ui", "#36b37e")
	clock := time.Now().Add(24 * time.Hour).UTC().Truncate(time.Second)
	estimate := 5.0

	// Alpha is created before Beta, then blocked by Beta: the copy must remap
	// the blocker without depending on insertion order.
	alpha := createCard(t, alice, server, source.ID, map[string]any{
		"column_id":   todo.ID,
		"title":       "Alpha",
		"description": "Alpha description",
		"start_at":    clock.Format(time.RFC3339),
		"due_at":      clock.Add(time.Hour).Format(time.RFC3339),
		"estimate":    estimate,
		"assignee_id": bobID,
		"tag_ids":     []string{bug.ID},
	})
	beta := createCard(t, alice, server, source.ID, map[string]any{
		"column_id":   todo.ID,
		"title":       "Beta",
		"assignee_id": carolID,
		"tag_ids":     []string{ui.ID},
	})
	child := createCard(t, alice, server, source.ID, map[string]any{
		"parent_id":   alpha.ID,
		"title":       "Alpha child",
		"assignee_id": aliceID,
		"tag_ids":     []string{ui.ID},
	})
	doneCard := createCard(t, alice, server, source.ID, map[string]any{
		"column_id":   doing.ID,
		"title":       "Done card",
		"assignee_id": bobID,
	})
	resp, _ := doJSON(t, alice, http.MethodPatch, server.URL+"/api/v1/cards/"+doneCard.ID, map[string]any{
		"done": true,
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	// Block alpha by beta (beta is created after alpha).
	resp, _ = doJSON(t, alice, http.MethodPatch, server.URL+"/api/v1/cards/"+alpha.ID, map[string]any{
		"blocked_by_card_id": beta.ID,
	}, nil)
	requireStatus(t, resp, http.StatusOK)

	createChecklistItem(t, alice, server, alpha.ID, "Step one")
	createChecklistItem(t, alice, server, child.ID, "Child step")
	createComment(t, alice, server, alpha.ID, "secret comment")
	if err := stack.Store.CreateBoardMessage(context.Background(), domain.ChatMessage{
		ID:        uuid.New(),
		BoardID:   ptrUUID(uuid.MustParse(source.ID)),
		AuthorID:  uuid.MustParse(aliceID),
		Body:      "secret chat",
		CreatedAt: time.Now().UTC(),
	}); err != nil {
		t.Fatalf("create source chat message: %v", err)
	}
	resp, _ = doJSON(t, alice, http.MethodPatch, server.URL+"/api/v1/boards/"+source.ID, map[string]string{
		"meet_url":  "https://meet.google.com/abc-defg-hij",
		"issue_url": "https://github.com/alienpingu/lacard/issues/new",
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	resp, _ = doJSON(t, alice, http.MethodPost, server.URL+"/api/v1/cards/"+alpha.ID+"/templates", map[string]string{
		"name": "Alpha template",
	}, nil)
	requireStatus(t, resp, http.StatusCreated)

	// Copy into the destination space.
	resp, data := doJSON(t, alice, http.MethodPost, server.URL+"/api/v1/boards/"+source.ID+"/copy", map[string]any{
		"name":            "Copied board",
		"target_space_id": destSpace.ID,
	}, nil)
	requireStatus(t, resp, http.StatusCreated)
	copied := decode[boardResponse](t, data)
	if copied.ID == source.ID || copied.Name != "Copied board" || copied.SpaceID == nil || *copied.SpaceID != destSpace.ID {
		t.Fatalf("copied board = %+v", copied)
	}
	if copied.Role != "owner" {
		t.Fatalf("copied board role = %q, want owner", copied.Role)
	}
	resp, data = doJSON(t, alice, http.MethodGet, server.URL+"/api/v1/boards/"+copied.ID, nil, nil)
	requireStatus(t, resp, http.StatusOK)
	copiedDetail := decode[boardResponse](t, data)
	if len(copiedDetail.Members) != 2 || copiedDetail.Members[0].UserID != aliceID || copiedDetail.Members[0].Role != "owner" || copiedDetail.Members[1].UserID != bobID || copiedDetail.Members[1].Role != "member" {
		t.Fatalf("copied board membership = %+v", copiedDetail.Members)
	}
	if copied.MeetURL != "" {
		t.Fatalf("meet_url copied: %q", copied.MeetURL)
	}
	if copied.IssueURL != "" {
		t.Fatalf("issue_url copied: %q", copied.IssueURL)
	}
	if resp, data = doJSON(t, alice, http.MethodGet, server.URL+"/api/v1/spaces/"+destSpace.ID, nil, nil); resp.StatusCode != http.StatusOK {
		t.Fatalf("get dest space status = %d", resp.StatusCode)
	}
	destView := decode[copySpaceResponse](t, data)
	if len(destView.Boards) != 2 || destView.Boards[1].ID != copied.ID {
		t.Fatalf("dest space boards = %+v", destView.Boards)
	}

	cols := listColumns(t, alice, server, copied.ID)
	if len(cols) != 2 || cols[0].Title != "Todo" || cols[1].Title != "Doing" {
		t.Fatalf("copied columns = %+v", cols)
	}
	snapshot := getSnapshot(t, alice, server, copied.ID)
	if snapshot.CardCount != 4 || len(snapshot.Tags) != 2 {
		t.Fatalf("copied snapshot = %+v", snapshot)
	}
	// Locate copied cards by title.
	all := searchCards(t, alice, server, copied.ID, "limit=100")
	if len(all) != 4 {
		t.Fatalf("copied cards = %+v", all)
	}
	byTitle := map[string]cardResponse{}
	for _, c := range all {
		byTitle[c.Title] = c
	}
	gotAlpha := byTitle["Alpha"]
	gotBeta := byTitle["Beta"]
	gotChild := byTitle["Alpha child"]
	gotDone := byTitle["Done card"]
	if gotAlpha.ID == "" || gotBeta.ID == "" || gotChild.ID == "" || gotDone.ID == "" {
		t.Fatalf("missing copied cards: %+v", byTitle)
	}
	if gotAlpha.AssigneeID == nil || *gotAlpha.AssigneeID != bobID {
		t.Fatalf("alpha assignee = %v, want bob (destination member)", gotAlpha.AssigneeID)
	}
	if gotBeta.AssigneeID != nil {
		t.Fatalf("beta assignee = %v, want nil (not destination member)", *gotBeta.AssigneeID)
	}
	if gotChild.ParentID == nil || *gotChild.ParentID != gotAlpha.ID {
		t.Fatalf("child parent = %v, want %s", gotChild.ParentID, gotAlpha.ID)
	}
	if gotAlpha.BlockedByCardID == nil || *gotAlpha.BlockedByCardID != gotBeta.ID {
		t.Fatalf("alpha blocker = %v, want %s", gotAlpha.BlockedByCardID, gotBeta.ID)
	}
	if gotChild.AssigneeID == nil || *gotChild.AssigneeID != aliceID {
		t.Fatalf("child assignee = %v, want alice (copier/destination owner)", gotChild.AssigneeID)
	}
	if gotAlpha.Done || gotAlpha.Title == "" || gotAlpha.Description != "Alpha description" || gotAlpha.Estimate == nil || *gotAlpha.Estimate != 5 {
		t.Fatalf("alpha fields = %+v", gotAlpha)
	}
	if gotAlpha.StartAt == nil || gotAlpha.DueAt == nil || gotAlpha.StartAt.Unix() != clock.Unix() || gotAlpha.DueAt.Unix() != clock.Add(time.Hour).Unix() {
		t.Fatalf("alpha dates = %v / %v", gotAlpha.StartAt, gotAlpha.DueAt)
	}
	if gotDone.ColumnID == nil || *gotDone.ColumnID != cols[1].ID || !gotDone.Done {
		t.Fatalf("done card = %+v", gotDone)
	}
	alphaDetail := getCard(t, alice, server, gotAlpha.ID)
	childDetail := getCard(t, alice, server, gotChild.ID)
	if len(alphaDetail.Tags) != 1 || alphaDetail.Tags[0].Name != "bug" || alphaDetail.Tags[0].BoardID != copied.ID || len(alphaDetail.Checklist) != 1 || alphaDetail.Checklist[0].Text != "Step one" {
		t.Fatalf("alpha tags/checklist = %+v / %+v", alphaDetail.Tags, alphaDetail.Checklist)
	}
	if len(childDetail.Tags) != 1 || childDetail.Tags[0].Name != "ui" || len(childDetail.Checklist) != 1 || childDetail.Checklist[0].Text != "Child step" {
		t.Fatalf("child tags/checklist = %+v / %+v", childDetail.Tags, childDetail.Checklist)
	}
	if len(alphaDetail.Comments) != 0 {
		t.Fatalf("comments copied: %+v", alphaDetail.Comments)
	}
	chat, err := stack.Store.BoardMessages(context.Background(), uuid.MustParse(copied.ID), nil, 100)
	if err != nil {
		t.Fatalf("list copied chat: %v", err)
	}
	if len(chat) != 0 {
		t.Fatalf("chat copied: %+v", chat)
	}
	sourceChat, err := stack.Store.BoardMessages(context.Background(), uuid.MustParse(source.ID), nil, 100)
	if err != nil || len(sourceChat) != 1 {
		t.Fatalf("source chat = %+v, err = %v", sourceChat, err)
	}
	resp, data = doJSON(t, alice, http.MethodGet, server.URL+"/api/v1/boards/"+copied.ID+"/templates", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	templates := decode[struct {
		Items []struct {
			Name string `json:"name"`
		} `json:"items"`
	}](t, data)
	if len(templates.Items) != 1 || templates.Items[0].Name != "Alpha template" {
		t.Fatalf("copied templates = %+v", templates.Items)
	}

	// Copy without a target space: outside any space, only the copier keeps assignments.
	resp, data = doJSON(t, alice, http.MethodPost, server.URL+"/api/v1/boards/"+source.ID+"/copy", map[string]any{}, nil)
	requireStatus(t, resp, http.StatusCreated)
	standalone := decode[boardResponse](t, data)
	if standalone.SpaceID != nil || standalone.Name != "Source board copy" {
		t.Fatalf("standalone copy = %+v", standalone)
	}
	standaloneCards := searchCards(t, alice, server, standalone.ID, "limit=100")
	for _, card := range standaloneCards {
		if card.AssigneeID != nil && *card.AssigneeID != aliceID {
			t.Fatalf("standalone copy kept non-copier assignee %v on %q", *card.AssigneeID, card.Title)
		}
	}

	// Source permission checks: plain member and non-member denied; space admin allowed.
	bob := loginAs(t, server.URL, "bob-copy@example.com")
	carol := loginAs(t, server.URL, "carol-copy@example.com")
	resp, _ = doJSON(t, bob, http.MethodPost, server.URL+"/api/v1/boards/"+source.ID+"/copy", map[string]any{}, nil)
	requireStatus(t, resp, http.StatusForbidden)
	resp, _ = doJSON(t, carol, http.MethodPost, server.URL+"/api/v1/boards/"+source.ID+"/copy", map[string]any{}, nil)
	requireStatus(t, resp, http.StatusForbidden)

	// Destination permission checks: a board owner who is only a member of the
	// target space cannot copy into it.
	bobBoard := createBoard(t, bob, server, "Bob board")
	resp, _ = doJSON(t, bob, http.MethodPost, server.URL+"/api/v1/boards/"+bobBoard+"/copy", map[string]string{
		"target_space_id": destSpace.ID,
	}, nil)
	requireStatus(t, resp, http.StatusForbidden)

	// Missing target space is forbidden (not found is not leaked).
	resp, _ = doJSON(t, alice, http.MethodPost, server.URL+"/api/v1/boards/"+source.ID+"/copy", map[string]string{
		"target_space_id": uuid.NewString(),
	}, nil)
	requireStatus(t, resp, http.StatusForbidden)
	// Missing source board is forbidden (existence is not revealed).
	resp, _ = doJSON(t, alice, http.MethodPost, server.URL+"/api/v1/boards/"+uuid.NewString()+"/copy", map[string]any{}, nil)
	requireStatus(t, resp, http.StatusForbidden)
	// Invalid name is rejected.
	resp, _ = doJSON(t, alice, http.MethodPost, server.URL+"/api/v1/boards/"+source.ID+"/copy", map[string]string{
		"name": "   ",
	}, nil)
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("blank copy name status = %d, want 422", resp.StatusCode)
	}

	// Promote Bob to admin in both source and destination spaces; admin can
	// manage source boards and copy into the destination space.
	for _, spaceID := range []string{sourceSpace.ID, destSpace.ID} {
		resp, _ = doJSON(t, alice, http.MethodPatch, server.URL+"/api/v1/spaces/"+spaceID+"/members/"+bobID, map[string]string{
			"role": "admin",
		}, nil)
		requireStatus(t, resp, http.StatusOK)
	}
	resp, data = doJSON(t, bob, http.MethodPost, server.URL+"/api/v1/boards/"+source.ID+"/copy", map[string]string{
		"name":            "Admin copy",
		"target_space_id": destSpace.ID,
	}, nil)
	requireStatus(t, resp, http.StatusCreated)
	adminCopy := decode[boardResponse](t, data)
	if adminCopy.SpaceID == nil || *adminCopy.SpaceID != destSpace.ID {
		t.Fatalf("admin copy = %+v", adminCopy)
	}
}

func ptrUUID(id uuid.UUID) *uuid.UUID { return &id }
