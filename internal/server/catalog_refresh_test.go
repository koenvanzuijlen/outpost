package server

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/koenvanzuijlen/outpost/internal/database"
	"github.com/koenvanzuijlen/outpost/internal/database/dbgen"
	"github.com/koenvanzuijlen/outpost/internal/igdb"
)

// refreshTime is the time of the refresh in the tests.
var refreshTime = time.Date(2026, 12, 2, 4, 0, 0, 0, time.UTC)

// staleTime is the time of the old catalog data in the tests, before refreshTime.
var staleTime = time.Date(2026, 11, 1, 4, 0, 0, 0, time.UTC)

// addStaleTestGame adds The Witcher 3 (1942) to the library with addTestGame, then overwrites its catalog data with the
// title "Old title", fetched at staleTime, and no platforms. It sets the clock of server to refreshTime and returns the
// fake IGDB client.
func addStaleTestGame(t *testing.T, server *Server) *fakeIGDB {
	t.Helper()
	fake := addTestGame(t, server)
	stale := dbgen.UpsertGameParams{IgdbID: 1942, FetchedAt: staleTime, Title: "Old title", GameType: 0}
	if err := server.store.SaveGame(t.Context(), stale, nil); err != nil {
		t.Fatalf("SaveGame() failed: %v", err)
	}
	server.now = func() time.Time { return refreshTime }
	return fake
}

func TestRefreshCatalogGames(t *testing.T) {
	server := newTestServer(t)
	fake := addStaleTestGame(t, server)
	fake.games = []igdb.Game{loadIGDBGame(t, "game_by_id.json")}

	if err := server.RefreshCatalog(t.Context()); err != nil {
		t.Fatalf("RefreshCatalog() failed: %v", err)
	}

	if len(fake.gamesIDs) != 1 || fake.gamesIDs[0] != 1942 {
		t.Errorf("RefreshCatalog() GamesByIDs IDs = %v, want %v", fake.gamesIDs, []int{1942})
	}
	details := getTestGame(t, server)
	if details.Game.Title != "The Witcher 3: Wild Hunt" {
		t.Errorf("RefreshCatalog() title = %v, want %v", details.Game.Title, "The Witcher 3: Wild Hunt")
	}
	if !details.Game.FetchedAt.Equal(refreshTime) {
		t.Errorf("RefreshCatalog() FetchedAt = %v, want %v", details.Game.FetchedAt, refreshTime)
	}
	if len(details.Platforms) != 7 {
		t.Errorf("RefreshCatalog() platforms = %d, want %d", len(details.Platforms), 7)
	}
}

func TestRefreshCatalogDeletesUnusedGames(t *testing.T) {
	ctx := t.Context()
	server := newTestServer(t)
	fake := addStaleTestGame(t, server)
	viewed := dbgen.UpsertGameParams{IgdbID: 1000, FetchedAt: refreshTime, Title: "Viewed", GameType: 0}
	if err := server.store.SaveGame(ctx, viewed, nil); err != nil {
		t.Fatalf("SaveGame() failed: %v", err)
	}
	fake.games = []igdb.Game{loadIGDBGame(t, "game_by_id.json")}

	if err := server.RefreshCatalog(ctx); err != nil {
		t.Fatalf("RefreshCatalog() failed: %v", err)
	}

	if len(fake.gamesIDs) != 1 || fake.gamesIDs[0] != 1942 {
		t.Errorf("RefreshCatalog() GamesByIDs IDs = %v, want %v", fake.gamesIDs, []int{1942})
	}
	if _, err := server.store.GetGame(ctx, testUserID, 1000); !errors.Is(err, database.ErrGameNotInCatalog) {
		t.Errorf("GetGame(1000) error = %v, want %v", err, database.ErrGameNotInCatalog)
	}
}

func TestRefreshCatalogDLCs(t *testing.T) {
	tests := []struct {
		name        string
		dlcsOfGames []igdb.Game
		wantDLCs    int
	}{
		{"with DLC", loadIGDBGames(t, "dlcs.json"), 8},
		{"without DLC", nil, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newTestServer(t)
			fake := addStaleTestGame(t, server)
			fake.games = []igdb.Game{loadIGDBGame(t, "game_by_id.json")}
			fake.dlcsOfGames = tt.dlcsOfGames

			if err := server.RefreshCatalog(t.Context()); err != nil {
				t.Fatalf("RefreshCatalog() failed: %v", err)
			}

			if len(fake.dlcsOfGamesIDs) != 1 || fake.dlcsOfGamesIDs[0] != 1942 {
				t.Errorf("RefreshCatalog() DLCsOfGames IDs = %v, want %v", fake.dlcsOfGamesIDs, []int{1942})
			}
			details := getTestGame(t, server)
			if len(details.DLCs) != tt.wantDLCs {
				t.Errorf("RefreshCatalog() DLCs = %d, want %d", len(details.DLCs), tt.wantDLCs)
			}
			if details.Game.DlcsFetchedAt == nil {
				t.Fatalf("RefreshCatalog() DlcsFetchedAt = nil, want %v", refreshTime)
			}
			if !details.Game.DlcsFetchedAt.Equal(refreshTime) {
				t.Errorf("RefreshCatalog() DlcsFetchedAt = %v, want %v", *details.Game.DlcsFetchedAt, refreshTime)
			}
		})
	}
}

func TestRefreshCatalogSkipsDLCLists(t *testing.T) {
	server := newTestServer(t)
	fake := addStaleTestGame(t, server)
	fake.games = []igdb.Game{loadIGDBGame(t, "game_by_id.json"), loadIGDBGame(t, "game_by_id_dlc.json")}

	if err := server.RefreshCatalog(t.Context()); err != nil {
		t.Fatalf("RefreshCatalog() failed: %v", err)
	}

	if len(fake.dlcsOfGamesIDs) != 1 || fake.dlcsOfGamesIDs[0] != 1942 {
		t.Errorf("RefreshCatalog() DLCsOfGames IDs = %v, want %v", fake.dlcsOfGamesIDs, []int{1942})
	}
}

func TestRefreshCatalogMissingGame(t *testing.T) {
	server := newTestServer(t)
	fake := addStaleTestGame(t, server)
	fake.games = nil

	if err := server.RefreshCatalog(t.Context()); err != nil {
		t.Fatalf("RefreshCatalog() failed: %v", err)
	}

	if title := getTestGame(t, server).Game.Title; title != "Old title" {
		t.Errorf("RefreshCatalog() title = %v, want %v", title, "Old title")
	}
	if len(fake.dlcsOfGamesIDs) != 0 {
		t.Errorf("RefreshCatalog() DLCsOfGames IDs = %v, want none", fake.dlcsOfGamesIDs)
	}
}

func TestRefreshCatalogErrors(t *testing.T) {
	tests := []struct {
		name           string
		withGame       bool
		gamesErr       error
		dlcsOfGamesErr error
		wantTitle      string
	}{
		{"games fail", false, errors.New("down"), nil, "Old title"},
		{"DLC fail", true, nil, errors.New("down"), "The Witcher 3: Wild Hunt"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newTestServer(t)
			fake := addStaleTestGame(t, server)
			if tt.withGame {
				fake.games = []igdb.Game{loadIGDBGame(t, "game_by_id.json")}
			}
			fake.gamesErr = tt.gamesErr
			fake.dlcsOfGamesErr = tt.dlcsOfGamesErr

			if err := server.RefreshCatalog(t.Context()); err == nil {
				t.Error("RefreshCatalog() error = nil, want an error")
			}

			if title := getTestGame(t, server).Game.Title; title != tt.wantTitle {
				t.Errorf("RefreshCatalog() title = %v, want %v", title, tt.wantTitle)
			}
		})
	}
}

func TestRefreshCatalogEmpty(t *testing.T) {
	server := newTestServer(t)
	fake := &fakeIGDB{}
	server.igdbClient = fake

	if err := server.RefreshCatalog(t.Context()); err != nil {
		t.Fatalf("RefreshCatalog() failed: %v", err)
	}

	if len(fake.gamesIDs) != 0 {
		t.Errorf("RefreshCatalog() GamesByIDs IDs = %v, want none", fake.gamesIDs)
	}
}

func TestRunOnSchedule(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// In the bubble of synctest, the clock starts at 2000-01-01 00:00:00 UTC.
		ctx, cancel := context.WithCancel(t.Context())
		runs := make(chan time.Time, 3)
		done := make(chan error)
		go func() {
			done <- runOnSchedule(ctx, "0 4 * * *", func() time.Time { return time.Now().UTC() }, func(context.Context) {
				runs <- time.Now().UTC()
			})
		}()

		steps := []struct {
			after    time.Duration // the total time since the start
			wantRuns int
			wantLast time.Time
		}{
			{3*time.Hour + 59*time.Minute, 0, time.Time{}},
			{4 * time.Hour, 1, time.Date(2000, 1, 1, 4, 0, 0, 0, time.UTC)},
			{4*time.Hour + time.Minute, 1, time.Date(2000, 1, 1, 4, 0, 0, 0, time.UTC)},
			{28 * time.Hour, 2, time.Date(2000, 1, 2, 4, 0, 0, 0, time.UTC)},
		}
		start := time.Now()
		var got []time.Time
		for _, step := range steps {
			time.Sleep(step.after - time.Since(start))
			synctest.Wait()
		receive:
			for {
				select {
				case run := <-runs:
					got = append(got, run)
				default:
					break receive
				}
			}

			if len(got) != step.wantRuns {
				t.Fatalf("after %v: runOnSchedule() runs = %v, want %d", step.after, got, step.wantRuns)
			}
			if step.wantRuns > 0 && !got[len(got)-1].Equal(step.wantLast) {
				t.Errorf("after %v: runOnSchedule() last run = %v, want %v", step.after, got[len(got)-1], step.wantLast)
			}
		}

		cancel()
		if err := <-done; err != nil {
			t.Errorf("runOnSchedule() = %v, want nil", err)
		}
	})
}

func TestRunOnScheduleInvalid(t *testing.T) {
	var runs int
	err := runOnSchedule(t.Context(), "61 4 * * *", time.Now, func(context.Context) { runs++ })
	if err == nil {
		t.Error("runOnSchedule() error = nil, want an error")
	}
	if runs != 0 {
		t.Errorf("runOnSchedule() runs = %d, want 0", runs)
	}
}
