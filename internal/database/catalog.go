package database

import (
	"context"
	"fmt"

	"github.com/koenvanzuijlen/outpost/internal/database/dbgen"
)

// SaveGame caches a game in the catalog with the platforms it is released on, in one transaction. The platform list
// replaces the stored one; the cached DLC list (dlcs_fetched_at) is kept.
func (s *Store) SaveGame(
	ctx context.Context,
	game dbgen.UpsertGameParams,
	platforms []dbgen.UpsertPlatformParams,
) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	q := dbgen.New(tx)

	_, err = saveGameWithPlatforms(ctx, q, game, platforms)
	if err != nil {
		return fmt.Errorf("upsert game with platforms: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}

// saveGameWithPlatforms upserts game, replaces its platforms in game_platforms with platforms, and returns the stored
// game. It runs on q, so callers can use it inside a transaction.
func saveGameWithPlatforms(
	ctx context.Context,
	q *dbgen.Queries,
	game dbgen.UpsertGameParams,
	platforms []dbgen.UpsertPlatformParams,
) (dbgen.Game, error) {
	storedGame, err := q.UpsertGame(ctx, game)
	if err != nil {
		return dbgen.Game{}, fmt.Errorf("upsert game: %w", err)
	}
	err = q.DeleteGamePlatforms(ctx, storedGame.ID)
	if err != nil {
		return dbgen.Game{}, fmt.Errorf("delete game platform: %w", err)
	}
	for _, platform := range platforms {
		storedPlatform, err := q.UpsertPlatform(ctx, platform)
		if err != nil {
			return dbgen.Game{}, fmt.Errorf("upsert platform: %w", err)
		}
		err = q.CreateGamePlatform(ctx, dbgen.CreateGamePlatformParams{
			GameID:     storedGame.ID,
			PlatformID: storedPlatform.ID,
		})
		if err != nil {
			return dbgen.Game{}, fmt.Errorf("create game platform: %w", err)
		}
	}
	return storedGame, nil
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
