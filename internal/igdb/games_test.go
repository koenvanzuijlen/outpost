package igdb

import (
	"errors"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestGameCoverURL(t *testing.T) {
	tests := []struct {
		name         string
		retrievedURL string
		want         string
	}{
		{"empty", "", ""},
		{"filled", "//images.igdb.com/t_thumb/cover.jpg", "https://images.igdb.com/t_cover_big/cover.jpg"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			game := Game{Cover: Cover{URL: tt.retrievedURL}}
			got := game.CoverURL()
			if got != tt.want {
				t.Errorf("CoverURL() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGameReleaseYear(t *testing.T) {
	tests := []struct {
		name         string
		firstRelease int
		want         int
	}{
		{"unknown", 0, 0},
		{"known", 915148800, 1999},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			game := Game{FirstReleaseDate: tt.firstRelease}
			got := game.ReleaseYear()
			if got != tt.want {
				t.Errorf("ReleaseYear() = %v, want %v", got, tt.want)
			}
		})
	}
}

// readSearchFixture returns the IGDB text search response for "witcher".
func readSearchFixture(t *testing.T) []byte {
	t.Helper()
	search, err := os.ReadFile("testdata/games_search.json")
	if err != nil {
		t.Fatalf("os.ReadFile() failed: %v", err)
	}
	return search
}

// gameIDs returns the IGDB IDs of games, in order.
func gameIDs(games []Game) []int {
	ids := make([]int, len(games))
	for i, g := range games {
		ids[i] = g.ID
	}
	return ids
}

func TestSearchGames(t *testing.T) {
	search := readSearchFixture(t)
	var requests int
	var body string
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		requests++
		body = string(b)
		_, _ = w.Write(search)
	})

	games, err := client.SearchGames(t.Context(), "witcher")
	if err != nil {
		t.Fatalf("SearchGames() failed: %v", err)
	}

	if requests != 1 {
		t.Errorf("SearchGames() requests = %v, want %v", requests, 1)
	}
	for _, want := range []string{
		`search "witcher"`, "platforms != null", "game_type = (0,4,8,9,10,11,12)", "limit 500", "total_rating_count",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("SearchGames() request body = %v, want it to contain %q", body, want)
		}
	}
	// IGDB answers 406 for a request with both search and sort.
	if strings.Contains(body, "sort") {
		t.Errorf("SearchGames() request body = %v, want it not to contain %q", body, "sort")
	}

	// Rated games come first, most rated first. Unrated games follow in the order of the text search.
	wantIDs := []int{1942, 80, 9689, 137125, 387351, 194662, 198179, 220277, 187249, 128295}
	if got := gameIDs(games); !slices.Equal(got, wantIDs) {
		t.Errorf("SearchGames() IDs = %v, want %v", got, wantIDs)
	}

	const wantName = "The Witcher 3: Wild Hunt"
	i := slices.IndexFunc(games, func(g Game) bool { return g.Name == wantName })
	if i == -1 {
		t.Fatalf("SearchGames() = %v, want it to contain %q", games, wantName)
	}
	if games[i].Cover.URL == "" {
		t.Errorf("SearchGames() %q cover URL = %v, want it to be non-empty", wantName, games[i].Cover.URL)
	}
}

func TestSearchGamesEscapesQuotes(t *testing.T) {
	search := readSearchFixture(t)
	var body string
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		_, _ = w.Write(search)
	})

	if _, err := client.SearchGames(t.Context(), `say "hi"`); err != nil {
		t.Fatalf("SearchGames() failed: %v", err)
	}

	const want = `say \"hi\"`
	if !strings.Contains(body, want) {
		t.Errorf("SearchGames() request body = %v, want it to contain %q", body, want)
	}
}

func TestSearchGamesQueryError(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	})
	if _, err := client.SearchGames(t.Context(), "witcher"); err == nil {
		t.Error("SearchGames() error = nil, want an error")
	}
}

func TestGameByID(t *testing.T) {
	gameByIDResponseFixture, err := os.ReadFile("testdata/game_by_id.json")
	if err != nil {
		t.Fatalf("os.ReadFile() failed: %v", err)
	}
	var gotBody string
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		_, _ = w.Write(gameByIDResponseFixture)
	})

	game, err := client.GameByID(t.Context(), 1942)
	if err != nil {
		t.Fatalf("GameByID() failed: %v", err)
	}
	if !strings.Contains(gotBody, "where id = 1942") {
		t.Errorf("GameByID() request body = %v, want it to contain %q", gotBody, "where id = 1942")
	}
	if game.Name != "The Witcher 3: Wild Hunt" {
		t.Errorf("GameByID() = %v, want %v", game.Name, "The Witcher 3: Wild Hunt")
	}
	if game.Cover.URL == "" {
		t.Errorf("GameByID() cover URL = %v, want it to be non-empty", game.Cover.URL)
	}
	if !slices.Contains(game.Platforms, Platform{ID: 6, Name: "PC (Microsoft Windows)"}) {
		t.Errorf("GameByID() platforms = %v, want it to contain %v", game.Platforms, Platform{ID: 6, Name: "PC (Microsoft Windows)"})
	}
}

func TestGameByIDEmpty(t *testing.T) {
	emptyResponseFixture, err := os.ReadFile("testdata/empty.json")
	if err != nil {
		t.Fatalf("os.ReadFile() failed: %v", err)
	}
	var gotBody string
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		_, _ = w.Write(emptyResponseFixture)
	})

	_, err = client.GameByID(t.Context(), 1942)
	if !errors.Is(err, ErrGameNotFound) {
		t.Errorf("GameByID() error = %v, want %v", err, ErrGameNotFound)
	}
	if !strings.Contains(gotBody, "where id = 1942") {
		t.Errorf("GameByID() request body = %v, want it to contain %q", gotBody, "where id = 1942")
	}
}

func TestDLCs(t *testing.T) {
	dlcsResponseFixture, err := os.ReadFile("testdata/dlcs.json")
	if err != nil {
		t.Fatalf("os.ReadFile() failed: %v", err)
	}
	var gotBody string
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		_, _ = w.Write(dlcsResponseFixture)
	})

	dlcs, err := client.DLCs(t.Context(), 1942)
	if err != nil {
		t.Fatalf("DLCs() failed: %v", err)
	}
	if !strings.Contains(gotBody, "where parent_game = 1942") {
		t.Errorf("DLCs() request body = %v, want it to contain %q", gotBody, "where parent_game = 1942")
	}
	if !strings.Contains(gotBody, "game_type = (1,2,6)") {
		t.Errorf("DLCs() request body = %v, want it to contain %q", gotBody, "game_type = (1,2,6)")
	}
	if len(dlcs) != 8 {
		t.Fatalf("DLCs() returned %d DLCs, want %d", len(dlcs), 8)
	}
	const wantName = "The Witcher 3: Wild Hunt - Blood and Wine"
	i := slices.IndexFunc(dlcs, func(g Game) bool { return g.Name == wantName })
	if i == -1 {
		t.Fatalf("DLCs() = %v, want it to contain %q", dlcs, wantName)
	}
	if dlcs[i].ParentGameID != 1942 {
		t.Errorf("DLCs() %q ParentGameID = %v, want %v", wantName, dlcs[i].ParentGameID, 1942)
	}
}

func TestDLCsEmpty(t *testing.T) {
	emptyResponseFixture, err := os.ReadFile("testdata/empty.json")
	if err != nil {
		t.Fatalf("os.ReadFile() failed: %v", err)
	}
	client := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(emptyResponseFixture)
	})

	dlcs, err := client.DLCs(t.Context(), 1942)
	if err != nil {
		t.Fatalf("DLCs() failed: %v", err)
	}
	if len(dlcs) != 0 {
		t.Errorf("DLCs() returned %d DLCs, want 0", len(dlcs))
	}
}
