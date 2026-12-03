package database

import (
	"slices"
	"testing"
	"time"

	"github.com/koenvanzuijlen/outpost/internal/database/dbgen"
)

func TestSaveGame(t *testing.T) {
	ctx := t.Context()
	store := newTestStore(t)

	platforms := []dbgen.UpsertPlatformParams{newPlatformParams(6, "PC"), newPlatformParams(48, "PS4")}
	if err := store.SaveGame(ctx, newGameParams(100, "Test Game"), platforms); err != nil {
		t.Fatalf("SaveGame() failed: %v", err)
	}

	details := getGame(t, store, 100)
	if details.Game.Title != "Test Game" {
		t.Errorf("Title = %q, want %q", details.Game.Title, "Test Game")
	}
	if details.UserGame != nil {
		t.Errorf("UserGame = %v, want nil", *details.UserGame)
	}
	assertPlatformIDs(t, details.Platforms, 6, 48)
}

func TestSaveGameReplacesPlatforms(t *testing.T) {
	ctx := t.Context()
	store := newTestStore(t)

	first := []dbgen.UpsertPlatformParams{newPlatformParams(6, "PC"), newPlatformParams(48, "PS4")}
	if err := store.SaveGame(ctx, newGameParams(100, "Test Game"), first); err != nil {
		t.Fatalf("SaveGame() first failed: %v", err)
	}
	second := []dbgen.UpsertPlatformParams{newPlatformParams(130, "Switch")}
	if err := store.SaveGame(ctx, newGameParams(100, "Test Game"), second); err != nil {
		t.Fatalf("SaveGame() second failed: %v", err)
	}

	details := getGame(t, store, 100)
	assertPlatformIDs(t, details.Platforms, 130)
}

func TestSaveGameKeepsDLCsFetchedAt(t *testing.T) {
	ctx := t.Context()
	store := newTestStore(t)

	if err := store.SaveGame(ctx, newGameParams(100, "Test Game"), nil); err != nil {
		t.Fatalf("SaveGame() first failed: %v", err)
	}
	fetchedAt := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := store.SaveDLCs(ctx, 100, nil, fetchedAt); err != nil {
		t.Fatalf("SaveDLCs() failed: %v", err)
	}
	if err := store.SaveGame(ctx, newGameParams(100, "Test Game"), nil); err != nil {
		t.Fatalf("SaveGame() second failed: %v", err)
	}

	details := getGame(t, store, 100)
	if details.Game.DlcsFetchedAt == nil {
		t.Fatal("DlcsFetchedAt = nil, want still set")
	}
	if !details.Game.DlcsFetchedAt.Equal(fetchedAt) {
		t.Errorf("DlcsFetchedAt = %v, want %v", *details.Game.DlcsFetchedAt, fetchedAt)
	}
}

func TestListCatalogIGDBIDs(t *testing.T) {
	tests := []struct {
		name  string
		setup func(t *testing.T, store *Store)
		want  []int64
	}{
		{"empty", func(*testing.T, *Store) {}, nil},
		{"sorted", func(t *testing.T, store *Store) {
			for _, id := range []int64{300, 100} {
				if err := store.SaveGame(t.Context(), newGameParams(id, "Test Game"), nil); err != nil {
					t.Fatalf("SaveGame() failed: %v", err)
				}
			}
			addOwnedGame(t, store, 200)
		}, []int64{100, 200, 300}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := newTestStore(t)
			tt.setup(t, store)

			got, err := store.ListCatalogIGDBIDs(t.Context())
			if err != nil {
				t.Fatalf("ListCatalogIGDBIDs() failed: %v", err)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("ListCatalogIGDBIDs() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAddSavesPlatforms(t *testing.T) {
	platforms := []dbgen.UpsertPlatformParams{newPlatformParams(6, "PC"), newPlatformParams(48, "PS4")}
	tests := []struct {
		name string
		add  func(t *testing.T, store *Store, now time.Time) error
	}{
		{"library", func(t *testing.T, store *Store, now time.Time) error {
			return store.AddToLibrary(t.Context(), newGameParams(100, "Test Game"), platforms, nil, 1, now)
		}},
		{"wishlist", func(t *testing.T, store *Store, now time.Time) error {
			return store.AddToWishlist(t.Context(), newGameParams(100, "Test Game"), platforms, 1, now)
		}},
		{"list", func(t *testing.T, store *Store, now time.Time) error {
			list, err := store.CreateGameList(t.Context(), 1, GameListDetails{Name: "RPGs"})
			if err != nil {
				t.Fatalf("CreateGameList() failed: %v", err)
			}
			return store.AddToGameList(t.Context(), 1, list.ID, newGameParams(100, "Test Game"), platforms, now)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := newTestStore(t)

			if err := tt.add(t, store, time.Now().UTC()); err != nil {
				t.Fatalf("add to %s failed: %v", tt.name, err)
			}

			assertPlatformIDs(t, getGame(t, store, 100).Platforms, 6, 48)
		})
	}
}
