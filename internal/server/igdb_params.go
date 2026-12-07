package server

import (
	"time"

	"github.com/koenvanzuijlen/outpost/internal/database"
	"github.com/koenvanzuijlen/outpost/internal/database/dbgen"
	"github.com/koenvanzuijlen/outpost/internal/igdb"
)

// upsertGameParamsFromIGDB converts an IGDB game to UpsertGame parameters.
func upsertGameParamsFromIGDB(game igdb.Game, fetchedAt time.Time) dbgen.UpsertGameParams {
	releasedAt := time.Time{}
	if game.FirstReleaseDate != 0 {
		releasedAt = time.Unix(int64(game.FirstReleaseDate), 0).UTC()
	}
	return dbgen.UpsertGameParams{
		IgdbID:       int64(game.ID),
		FetchedAt:    fetchedAt,
		ParentIgdbID: ptrIfNonZero(int64(game.ParentGameID)),
		Title:        game.Name,
		GameType:     int64(game.GameType),
		CoverUrl:     ptrIfNonZero(game.CoverURL()),
		ReleasedAt:   ptrIfNonZero(releasedAt),
		Summary:      ptrIfNonZero(game.Summary),
	}
}

// upsertPlatformParamsFromIGDB converts an IGDB platform to UpsertPlatform parameters.
func upsertPlatformParamsFromIGDB(platform igdb.Platform, fetchedAt time.Time) dbgen.UpsertPlatformParams {
	return dbgen.UpsertPlatformParams{
		IgdbID:    int64(platform.ID),
		FetchedAt: fetchedAt,
		Name:      platform.Name,
	}
}

// platformParamsFromIGDB converts IGDB platforms to UpsertPlatform parameters.
func platformParamsFromIGDB(platforms []igdb.Platform, fetchedAt time.Time) []dbgen.UpsertPlatformParams {
	result := make([]dbgen.UpsertPlatformParams, len(platforms))
	for i, platform := range platforms {
		result[i] = upsertPlatformParamsFromIGDB(platform, fetchedAt)
	}
	return result
}

// catalogItemParams is the type set of the sqlc parameters that upsert a named IGDB item, such as
// dbgen.UpsertGenreParams. sqlc generates one struct per table, and these structs have the same fields.
type catalogItemParams interface {
	~struct {
		IgdbID    int64
		FetchedAt time.Time
		Name      string
	}
}

// namedItemParams converts IGDB items to the upsert parameters P of their table, all with fetchedAt.
func namedItemParams[P catalogItemParams](items []igdb.NamedItem, fetchedAt time.Time) []P {
	result := make([]P, len(items))
	for i, item := range items {
		result[i] = P{
			IgdbID:    int64(item.ID),
			FetchedAt: fetchedAt,
			Name:      item.Name,
		}
	}
	return result
}

// catalogGameFromIGDB converts an IGDB game to the catalog game that a catalog write saves.
func catalogGameFromIGDB(game igdb.Game, fetchedAt time.Time) database.CatalogGame {
	return database.CatalogGame{
		Game:      upsertGameParamsFromIGDB(game, fetchedAt),
		Platforms: platformParamsFromIGDB(game.Platforms, fetchedAt),
		Genres:    namedItemParams[dbgen.UpsertGenreParams](game.Genres, fetchedAt),
	}
}
