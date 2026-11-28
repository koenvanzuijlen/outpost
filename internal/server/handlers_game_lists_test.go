package server

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/koenvanzuijlen/outpost/internal/database"
)

// TestHandleGameList checks the status of the list page for valid and invalid requests.
func TestHandleGameList(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		otherUser  bool
		wantStatus int
	}{
		{name: "own list", path: "/lists/1", wantStatus: http.StatusOK},
		{name: "invalid ID", path: "/lists/abc", wantStatus: http.StatusBadRequest},
		{name: "unknown list", path: "/lists/99", wantStatus: http.StatusNotFound},
		{name: "other user", path: "/lists/1", otherUser: true, wantStatus: http.StatusNotFound},
		{name: "invalid sort", path: "/lists/1?sort=bogus", wantStatus: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newTestServer(t)
			if id := createTestGameList(t, server, "RPGs"); id != 1 {
				t.Fatalf("createTestGameList() = %d, want %d", id, 1)
			}
			var cookie *http.Cookie
			if tt.otherUser {
				_, cookie = addSignedInUser(t, server, "anna")
			}

			w := serveWithCookie(t, server, http.MethodGet, tt.path, "", cookie)
			if w.Code != tt.wantStatus {
				t.Errorf("GET %s status = %d, want %d", tt.path, w.Code, tt.wantStatus)
			}
		})
	}
}

// TestHandleGameListShowsGames checks that the list page shows the games, the description and the link that
// reverses the order.
func TestHandleGameListShowsGames(t *testing.T) {
	server := newTestServer(t)
	list, err := server.store.CreateGameList(t.Context(), testUserID, database.GameListDetails{
		Name:        "RPGs",
		Description: new("Long games"),
	})
	if err != nil {
		t.Fatalf("CreateGameList() failed: %v", err)
	}
	addToTestGameList(t, server, list.ID)

	w := getPage(t, server, "/lists/1")
	assertBodyContains(t, w, `href="/games/1942"`)
	assertBodyContains(t, w, `Long games`)
	assertBodyContains(t, w, `href="/lists/1?order=asc&amp;sort=added"`)
}

// TestHandleUpdateGameList checks which edits of a list succeed, and that a failed edit keeps the stored name.
func TestHandleUpdateGameList(t *testing.T) {
	tests := []struct {
		name         string
		path         string
		body         string
		wantStatus   int
		wantLocation string
		wantName     string
	}{
		{
			name:         "rename",
			path:         "/lists/1",
			body:         "name=Role-playing&description=Long",
			wantStatus:   http.StatusSeeOther,
			wantLocation: "/lists/1",
			wantName:     "Role-playing",
		},
		{
			name:         "spaces",
			path:         "/lists/1",
			body:         "name=+RPGs+",
			wantStatus:   http.StatusSeeOther,
			wantLocation: "/lists/1",
			wantName:     "RPGs",
		},
		{name: "empty name", path: "/lists/1", body: "name=", wantStatus: http.StatusBadRequest, wantName: "RPGs"},
		{
			name:       "name too long",
			path:       "/lists/1",
			body:       "name=" + strings.Repeat("a", 101),
			wantStatus: http.StatusBadRequest,
			wantName:   "RPGs",
		},
		{
			name:       "description too long",
			path:       "/lists/1",
			body:       "name=RPGs&description=" + strings.Repeat("a", 1001),
			wantStatus: http.StatusBadRequest,
			wantName:   "RPGs",
		},
		{name: "name taken", path: "/lists/1", body: "name=co-op", wantStatus: http.StatusBadRequest, wantName: "RPGs"},
		{name: "unknown list", path: "/lists/99", body: "name=Mine", wantStatus: http.StatusNotFound, wantName: "RPGs"},
		{name: "invalid ID", path: "/lists/abc", body: "name=Mine", wantStatus: http.StatusBadRequest, wantName: "RPGs"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newTestServer(t)
			createTestGameList(t, server, "RPGs")
			createTestGameList(t, server, "Co-op")

			w := postForm(t, server, tt.path, tt.body)
			if w.Code != tt.wantStatus {
				t.Errorf("POST %s status = %d, want %d", tt.path, w.Code, tt.wantStatus)
			}
			assertLocation(t, w, tt.wantLocation)

			list, err := server.store.GetGameList(t.Context(), testUserID, 1)
			if err != nil {
				t.Fatalf("GetGameList() failed: %v", err)
			}
			if list.Name != tt.wantName {
				t.Errorf("GetGameList() Name = %q, want %q", list.Name, tt.wantName)
			}
		})
	}
}

// TestHandleUpdateGameListNameTaken checks that a name of another list shows the edit form open, with the message and
// the typed name.
func TestHandleUpdateGameListNameTaken(t *testing.T) {
	server := newTestServer(t)
	createTestGameList(t, server, "RPGs")
	createTestGameList(t, server, "Co-op")

	w := postForm(t, server, "/lists/1", "name=co-op")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("POST /lists/1 status = %d, want %d", w.Code, http.StatusBadRequest)
	}
	assertBodyContains(t, w, `You already have a list with this name`)
	assertBodyContains(t, w, `<details class="game-list__edit" name="game-list-actions" open>`)
	assertBodyContains(t, w, `value="co-op"`)
}

// TestHandleDeleteGameList checks that a delete removes the list, that a repeated delete counts as success, and that a
// delete never removes a list of another user.
func TestHandleDeleteGameList(t *testing.T) {
	server := newTestServer(t)
	ctx := t.Context()
	createTestGameList(t, server, "RPGs")
	anna, _ := addSignedInUser(t, server, "anna")
	mine, err := server.store.CreateGameList(ctx, anna.ID, database.GameListDetails{Name: "Mine"})
	if err != nil {
		t.Fatalf("CreateGameList(Mine) failed: %v", err)
	}
	if mine.ID != 2 {
		t.Fatalf("CreateGameList(Mine) ID = %d, want %d", mine.ID, 2)
	}

	for _, step := range []string{"delete", "delete again"} {
		w := postForm(t, server, "/lists/1/delete", "")
		if w.Code != http.StatusSeeOther {
			t.Errorf("%s: status = %d, want %d", step, w.Code, http.StatusSeeOther)
		}
		assertLocation(t, w, "/lists")
	}
	if _, err := server.store.GetGameList(ctx, testUserID, 1); !errors.Is(err, database.ErrGameListNotFound) {
		t.Errorf("GetGameList(1) error = %v, want %v", err, database.ErrGameListNotFound)
	}

	w := postForm(t, server, "/lists/2/delete", "")
	if w.Code != http.StatusSeeOther {
		t.Errorf("delete other user's list: status = %d, want %d", w.Code, http.StatusSeeOther)
	}
	assertLocation(t, w, "/lists")
	if _, err := server.store.GetGameList(ctx, anna.ID, 2); err != nil {
		t.Errorf("GetGameList(2) error = %v, want nil", err)
	}
}
