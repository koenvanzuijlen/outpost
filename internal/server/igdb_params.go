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

// catalogItemParams is the type set of the sqlc parameters that upsert a named IGDB item, such as
// dbgen.UpsertPlatformParams and dbgen.UpsertGenreParams. sqlc generates one struct per table, and these structs have
// the same fields.
type catalogItemParams interface {
	~struct {
		IgdbID    int64
		FetchedAt time.Time
		Name      string
	}
}

// namedItemParam converts an IGDB item to the upsert parameters P of its table, with fetchedAt.
func namedItemParam[P catalogItemParams](item igdb.NamedItem, fetchedAt time.Time) P {
	return P{
		IgdbID:    int64(item.ID),
		FetchedAt: fetchedAt,
		Name:      item.Name,
	}
}

// namedItemParams converts IGDB items to the upsert parameters P of their table, all with fetchedAt.
func namedItemParams[P catalogItemParams](items []igdb.NamedItem, fetchedAt time.Time) []P {
	result := make([]P, len(items))
	for i, item := range items {
		result[i] = namedItemParam[P](item, fetchedAt)
	}
	return result
}

// catalogGameFromIGDB converts an IGDB game to the catalog game that a catalog write saves.
func catalogGameFromIGDB(game igdb.Game, fetchedAt time.Time) database.CatalogGame {
	return database.CatalogGame{
		Game:      upsertGameParamsFromIGDB(game, fetchedAt),
		Platforms: namedItemParams[dbgen.UpsertPlatformParams](game.Platforms, fetchedAt),
		Genres:    namedItemParams[dbgen.UpsertGenreParams](game.Genres, fetchedAt),
		Themes:    namedItemParams[dbgen.UpsertThemeParams](game.Themes, fetchedAt),
		GameModes: namedItemParams[dbgen.UpsertGameModeParams](game.GameModes, fetchedAt),
	}
}
