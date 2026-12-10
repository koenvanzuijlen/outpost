package database

import (
	"maps"
	"testing"

	"github.com/koenvanzuijlen/outpost/internal/database/dbgen"
)

func TestGameIDsWithGenre(t *testing.T) {
	ctx := t.Context()
	store := newTestStore(t)

	rpg := newGenreParams(12, "Role-playing (RPG)")
	games := []CatalogGame{
		{Game: newGameParams(100, "Game A"), Genres: []dbgen.UpsertGenreParams{newGenreParams(31, "Adventure"), rpg}},
		{Game: newGameParams(101, "Game B"), Genres: []dbgen.UpsertGenreParams{rpg}},
	}
	for _, game := range games {
		if err := store.SaveGame(ctx, game); err != nil {
			t.Fatalf("SaveGame() failed: %v", err)
		}
	}
	gameA := getGame(t, store, 100).Game.ID
	gameB := getGame(t, store, 101).Game.ID

	tests := []struct {
		name        string
		genreIGDBID int64
		want        map[int64]bool
	}{
		{"two games", 12, map[int64]bool{gameA: true, gameB: true}},
		{"one game", 31, map[int64]bool{gameA: true}},
		{"unknown genre", 99, map[int64]bool{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := store.GameIDsWithGenre(ctx, tt.genreIGDBID)
			if err != nil {
				t.Fatalf("GameIDsWithGenre(%d) error = %v", tt.genreIGDBID, err)
			}
			if !maps.Equal(got, tt.want) {
				t.Errorf("GameIDsWithGenre(%d) = %v, want %v", tt.genreIGDBID, got, tt.want)
			}
		})
	}
}
