package database

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/koenvanzuijlen/outpost/internal/database/dbgen"
)

// ErrAlreadyAdded is returned when wishlisting a game that is already in the library or on the wishlist.
var ErrAlreadyAdded = errors.New("game is already in the library or wishlist")

// ListWishlist returns the user's wishlist, sorted by release date with unreleased games last.
func (s *Store) ListWishlist(ctx context.Context, userID int64) ([]dbgen.ListWishlistedUserGamesRow, error) {
	return s.queries.ListWishlistedUserGames(ctx, userID)
}

// AddToWishlist adds a game to the user's wishlist, and caches the game in the catalog with its release platforms,
// which replace the stored ones. If the game is already in the library or on the wishlist, it returns ErrAlreadyAdded.
func (s *Store) AddToWishlist(
	ctx context.Context,
	game dbgen.UpsertGameParams,
	platforms []dbgen.UpsertPlatformParams,
	userID int64,
	addedAt time.Time,
) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	q := dbgen.New(tx)

	storedGame, err := saveGameWithPlatforms(ctx, q, game, platforms)
	if err != nil {
		return fmt.Errorf("save game: %w", err)
	}

	insertedRows, err := q.CreateWishlistedUserGame(ctx, dbgen.CreateWishlistedUserGameParams{
		UserID:  userID,
		GameID:  storedGame.ID,
		AddedAt: addedAt,
	})
	if err != nil {
		return fmt.Errorf("create wishlisted user game: %w", err)
	}
	if insertedRows == 0 {
		return ErrAlreadyAdded
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}
