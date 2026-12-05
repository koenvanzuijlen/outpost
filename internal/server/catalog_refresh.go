package server

import (
	"context"
	"fmt"
	"time"

	"github.com/adhocore/gronx"
	"github.com/koenvanzuijlen/outpost/internal/database"
)

// RefreshCatalog deletes the unused games from the catalog, then refreshes every other game from IGDB, with its
// platforms, and the DLC list of every base game. A game that IGDB doesn't return keeps its cached data. The first
// error stops the refresh; the games saved before it keep their new data. Returns an error if the unused games can't
// be deleted, the catalog can't be read, an IGDB request fails or a game can't be saved.
func (server *Server) RefreshCatalog(ctx context.Context) error {
	started := time.Now()
	fetchedAt := server.now().UTC()

	deleted, err := server.store.DeleteUnusedGames(ctx)
	if err != nil {
		return fmt.Errorf("delete unused games: %w", err)
	}

	catalogIDs, err := server.store.ListCatalogIGDBIDs(ctx)
	if err != nil {
		return fmt.Errorf("list catalog: %w", err)
	}
	igdbIDs := make([]int, len(catalogIDs))
	for i, id := range catalogIDs {
		igdbIDs[i] = int(id)
	}

	games, err := server.igdbClient.GamesByIDs(ctx, igdbIDs)
	if err != nil {
		return fmt.Errorf("fetch games: %w", err)
	}

	var parentIDs []int
	for _, game := range games {
		err := server.store.SaveGame(
			ctx,
			upsertGameParamsFromIGDB(game, fetchedAt),
			platformParamsFromIGDB(game.Platforms, fetchedAt),
		)
		if err != nil {
			return fmt.Errorf("save game %d: %w", game.ID, err)
		}

		if !game.GameType.DLC() {
			parentIDs = append(parentIDs, game.ID)
		}
	}

	dlcs, err := server.igdbClient.DLCsOfGames(ctx, parentIDs)
	if err != nil {
		return fmt.Errorf("fetch DLCs: %w", err)
	}

	dlcsByParent := make(map[int][]database.DLC, len(parentIDs))
	for _, dlc := range dlcs {
		dlcsByParent[dlc.ParentGameID] = append(dlcsByParent[dlc.ParentGameID], dlcFromIGDB(dlc, fetchedAt))
	}

	for _, parentID := range parentIDs {
		err := server.store.SaveDLCs(ctx, int64(parentID), dlcsByParent[parentID], fetchedAt)
		if err != nil {
			return fmt.Errorf("save DLCs of %d: %w", parentID, err)
		}
	}

	server.logger.Info(
		"Refreshed game data",
		"deleted",
		deleted,
		"games",
		len(games),
		"missing",
		len(catalogIDs)-len(games),
		"dlc_lists",
		len(parentIDs),
		"dlcs",
		len(dlcs),
		"duration",
		time.Since(started),
	)

	return nil
}

// RunCatalogRefresh runs RefreshCatalog at each time of the cron expression schedule, until ctx ends. It logs the error
// of a failed run; a run that stops because ctx ended is not an error. schedule must be valid for gronx.IsValid.
func (server *Server) RunCatalogRefresh(ctx context.Context, schedule string) {
	server.logger.Info("Scheduled game data refresh", "schedule", schedule)
	err := runOnSchedule(ctx, schedule, server.now, func(ctx context.Context) {
		err := server.RefreshCatalog(ctx)
		if err != nil && ctx.Err() == nil {
			server.logger.Error("failed to refresh game data", "error", err)
		}
	})
	if err != nil {
		server.logger.Error("stopped game data refresh", "error", err)
	}
}

// runOnSchedule calls job at each time of the cron expression schedule, until ctx ends. It computes the next time from
// now, in the location of the time that now returns, and starts the wait again after job returns, so two calls never
// overlap. Returns nil when ctx ends, or an error if gronx can't compute the next time.
func runOnSchedule(ctx context.Context, schedule string, now func() time.Time, job func(context.Context)) error {
	for {
		next, err := gronx.NextTickAfter(schedule, now(), false)
		if err != nil {
			return fmt.Errorf("next time of %q: %w", schedule, err)
		}
		timer := time.NewTimer(next.Sub(now()))
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil
		case <-timer.C:
			job(ctx)
		}
	}
}
