package server

import (
	"context"
	"fmt"
	"time"

	"github.com/koenvanzuijlen/outpost/internal/database"
	"github.com/koenvanzuijlen/outpost/internal/database/dbgen"
	"github.com/koenvanzuijlen/outpost/internal/igdb"
)

// RefreshCatalogItems fetches the full lists of genres, themes, game modes and platforms from IGDB and saves them in
// the catalog. A failed request saves nothing. Returns an error if an IGDB request fails or the items can't be saved.
func (server *Server) RefreshCatalogItems(ctx context.Context) error {
	started := time.Now()
	fetchedAt := server.now().UTC()

	lists := make(map[string][]igdb.NamedItem)
	endpoints := []string{
		igdb.GenresEndpoint,
		igdb.ThemesEndpoint,
		igdb.GameModesEndpoint,
		igdb.PlatformsEndpoint,
	}
	for _, endpoint := range endpoints {
		items, err := server.igdbClient.NamedItems(ctx, endpoint)
		if err != nil {
			return fmt.Errorf("fetch %s: %w", endpoint, err)
		}
		lists[endpoint] = items
	}

	catalogItems := database.CatalogItems{
		Genres:    namedItemParams[dbgen.UpsertGenreParams](lists[igdb.GenresEndpoint], fetchedAt),
		Themes:    namedItemParams[dbgen.UpsertThemeParams](lists[igdb.ThemesEndpoint], fetchedAt),
		GameModes: namedItemParams[dbgen.UpsertGameModeParams](lists[igdb.GameModesEndpoint], fetchedAt),
		Platforms: namedItemParams[dbgen.UpsertPlatformParams](lists[igdb.PlatformsEndpoint], fetchedAt),
	}
	err := server.store.SaveCatalogItems(ctx, catalogItems)
	if err != nil {
		return fmt.Errorf("save catalog items: %w", err)
	}

	server.logger.Info(
		"Refreshed genres, themes, game modes and platforms",
		"genres",
		len(catalogItems.Genres),
		"themes",
		len(catalogItems.Themes),
		"game_modes",
		len(catalogItems.GameModes),
		"platforms",
		len(catalogItems.Platforms),
		"duration",
		time.Since(started),
	)
	return nil
}
