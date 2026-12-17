package httpapi_test

import (
	"net/http"
	"testing"
)

func TestSpaceAdminRole(t *testing.T) {
	server := newTestServer(t)

	ownerID := createTestAccount(t, server, "owner@example.com", "Owner", false)
	bobID := createTestAccount(t, server, "bob@example.com", "Bob", false)
	carolID := createTestAccount(t, server, "carol@example.com", "Carol", false)
	owner := loginAs(t, server.URL, "owner@example.com")
	bob := loginAs(t, server.URL, "bob@example.com")
	carol := loginAs(t, server.URL, "carol@example.com")

	resp, data := doJSON(t, owner, http.MethodPost, server.URL+"/api/v1/spaces", map[string]string{"name": "Studio"}, nil)
	requireStatus(t, resp, http.StatusCreated)
	space := decode[struct {
		ID string `json:"id"`
	}](t, data)

	for _, email := range []string{"bob@example.com", "carol@example.com"} {
		resp, _ = doJSON(t, owner, http.MethodPost, server.URL+"/api/v1/spaces/"+space.ID+"/members", map[string]string{
			"email": email,
		}, nil)
		requireStatus(t, resp, http.StatusCreated)
	}

	// A plain member cannot create boards in the space or promote anyone.
	resp, _ = doJSON(t, bob, http.MethodPost, server.URL+"/api/v1/boards", map[string]string{
		"name": "Nope", "space_id": space.ID,
	}, nil)
	requireStatus(t, resp, http.StatusForbidden)

	resp, _ = doJSON(t, bob, http.MethodPatch, server.URL+"/api/v1/spaces/"+space.ID+"/members/"+bobID, map[string]string{
		"role": "admin",
	}, nil)
	requireStatus(t, resp, http.StatusForbidden)

	// Owner promotes Bob to space admin.
	resp, data = doJSON(t, owner, http.MethodPatch, server.URL+"/api/v1/spaces/"+space.ID+"/members/"+bobID, map[string]string{
		"role": "admin",
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	promoted := decode[struct {
		UserID string `json:"user_id"`
		Role   string `json:"role"`
	}](t, data)
	if promoted.UserID != bobID || promoted.Role != "admin" {
		t.Fatalf("promoted member = %+v", promoted)
	}

	// Owner-created board in the space: Bob as admin sees the owner role and can manage it.
	resp, data = doJSON(t, owner, http.MethodPost, server.URL+"/api/v1/boards", map[string]string{
		"name": "Roadmap", "space_id": space.ID,
	}, nil)
	requireStatus(t, resp, http.StatusCreated)
	spaceBoard := decode[boardResponse](t, data)

	resp, data = doJSON(t, bob, http.MethodGet, server.URL+"/api/v1/boards", nil, nil)
	requireStatus(t, resp, http.StatusOK)
	bobBoards := decode[boardListResponse](t, data)
	if len(bobBoards.Items) != 1 || bobBoards.Items[0].ID != spaceBoard.ID || bobBoards.Items[0].Role != "owner" {
		t.Fatalf("bob boards as space admin = %+v", bobBoards.Items)
	}

	resp, _ = doJSON(t, bob, http.MethodPatch, server.URL+"/api/v1/boards/"+spaceBoard.ID, map[string]string{
		"name": "Roadmap 2026",
	}, nil)
	requireStatus(t, resp, http.StatusOK)

	// Admin creates a board inside the space.
	resp, data = doJSON(t, bob, http.MethodPost, server.URL+"/api/v1/boards", map[string]string{
		"name": "Bob board", "space_id": space.ID,
	}, nil)
	requireStatus(t, resp, http.StatusCreated)
	bobBoard := decode[boardResponse](t, data)
	if bobBoard.SpaceID == nil || *bobBoard.SpaceID != space.ID {
		t.Fatalf("admin board space_id = %v", bobBoard.SpaceID)
	}

	// Admin can still create a standalone board in the default area.
	resp, _ = doJSON(t, bob, http.MethodPost, server.URL+"/api/v1/boards", map[string]string{
		"name": "Standalone",
	}, nil)
	requireStatus(t, resp, http.StatusCreated)

	// Admin cannot delete the space, manage membership, or change the owner.
	resp, _ = doJSON(t, bob, http.MethodDelete, server.URL+"/api/v1/spaces/"+space.ID, nil, nil)
	requireStatus(t, resp, http.StatusForbidden)
	resp, _ = doJSON(t, bob, http.MethodDelete, server.URL+"/api/v1/spaces/"+space.ID+"/members/"+ownerID, nil, nil)
	requireStatus(t, resp, http.StatusForbidden)
	resp, _ = doJSON(t, bob, http.MethodPatch, server.URL+"/api/v1/spaces/"+space.ID+"/members/"+carolID, map[string]string{
		"role": "admin",
	}, nil)
	requireStatus(t, resp, http.StatusForbidden)

	// Owner cannot change their own owner role.
	resp, _ = doJSON(t, owner, http.MethodPatch, server.URL+"/api/v1/spaces/"+space.ID+"/members/"+ownerID, map[string]string{
		"role": "admin",
	}, nil)
	requireStatus(t, resp, http.StatusUnprocessableEntity)

	// Invalid roles are rejected; member stays without management rights.
	resp, _ = doJSON(t, owner, http.MethodPatch, server.URL+"/api/v1/spaces/"+space.ID+"/members/"+carolID, map[string]string{
		"role": "owner",
	}, nil)
	requireStatus(t, resp, http.StatusUnprocessableEntity)

	resp, _ = doJSON(t, carol, http.MethodPost, server.URL+"/api/v1/boards", map[string]string{
		"name": "Carol board", "space_id": space.ID,
	}, nil)
	requireStatus(t, resp, http.StatusForbidden)

	// Demoting Bob removes management rights again.
	resp, _ = doJSON(t, owner, http.MethodPatch, server.URL+"/api/v1/spaces/"+space.ID+"/members/"+bobID, map[string]string{
		"role": "member",
	}, nil)
	requireStatus(t, resp, http.StatusOK)
	resp, _ = doJSON(t, bob, http.MethodPost, server.URL+"/api/v1/boards", map[string]string{
		"name": "Demoted board", "space_id": space.ID,
	}, nil)
	requireStatus(t, resp, http.StatusForbidden)
}
