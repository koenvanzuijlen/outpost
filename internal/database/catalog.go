package database

import (
	"context"
	"fmt"

	"github.com/koenvanzuijlen/outpost/internal/database/dbgen"
)

// CatalogGame is a game as the catalog caches it: the game and the platforms it is released on. Every catalog write
// takes a CatalogGame, so a new kind of game data is one more field.
type CatalogGame struct {
	Game      dbgen.UpsertGameParams
	Platforms []dbgen.UpsertPlatformParams
}

// SaveGame caches game in the catalog, in one transaction. Its catalog data replaces the stored data; the cached DLC
// list (dlcs_fetched_at) is kept.
func (s *Store) SaveGame(
	ctx context.Context,
	game CatalogGame,
) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	q := dbgen.New(tx)

	_, err = saveCatalogGame(ctx, q, game)
	if err != nil {
		return fmt.Errorf("save catalog game: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}

// saveCatalogGame upserts game.Game, replaces its platforms in game_platforms with game.Platforms, and returns the
// stored game. It runs on q, so callers can use it inside a transaction.
func saveCatalogGame(
	ctx context.Context,
	q *dbgen.Queries,
	game CatalogGame,
) (dbgen.Game, error) {
	storedGame, err := q.UpsertGame(ctx, game.Game)
	if err != nil {
		return dbgen.Game{}, fmt.Errorf("upsert game: %w", err)
	}
	err = saveGamePlatforms(ctx, q, storedGame.ID, game.Platforms)
	if err != nil {
		return dbgen.Game{}, fmt.Errorf("save game platforms: %w", err)
	}
	return storedGame, nil
}

// saveGamePlatforms replaces the platforms of the game with the ID gameID in game_platforms with platforms, and
// upserts each platform.
func saveGamePlatforms(
	ctx context.Context,
	q *dbgen.Queries,
	gameID int64,
	platforms []dbgen.UpsertPlatformParams,
) error {
	err := q.DeleteGamePlatforms(ctx, gameID)
	if err != nil {
		return fmt.Errorf("delete game platform: %w", err)
	}
	for _, platform := range platforms {
		storedPlatform, err := q.UpsertPlatform(ctx, platform)
		if err != nil {
			return fmt.Errorf("upsert platform: %w", err)
		}
		err = q.CreateGamePlatform(ctx, dbgen.CreateGamePlatformParams{
			GameID:     gameID,
			PlatformID: storedPlatform.ID,
		})
		if err != nil {
			return fmt.Errorf("create game platform: %w", err)
		}
	}
	return nil
}

// ListCatalogIGDBIDs returns the IGDB IDs of every game in the catalog, from low to high.
func (s *Store) ListCatalogIGDBIDs(ctx context.Context) ([]int64, error) {
	igdbIDs, err := s.queries.ListGamesIGDBIDs(ctx)
	if err != nil {
		return nil, fmt.Errorf("list games igdb ids: %w", err)
	}
	return igdbIDs, nil
}

// DeleteUnusedGames deletes the games that nobody uses from the catalog, with their platform links, and returns how
// many it deleted. A game stays when a user has it in the library, on the wishlist or in a list, or owns it as DLC.
// The DLC of such a game, its base game and the other DLC of that base game also stay, so their pages stay complete.
func (s *Store) DeleteUnusedGames(ctx context.Context) (int64, error) {
	rows, err := s.queries.DeleteUnusedGames(ctx)
	if err != nil {
		return 0, fmt.Errorf("delete unused games: %w", err)
	}
	return rows, nil
}
