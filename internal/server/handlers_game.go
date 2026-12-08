package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/koenvanzuijlen/outpost/internal/database"
	"github.com/koenvanzuijlen/outpost/internal/database/dbgen"
	"github.com/koenvanzuijlen/outpost/internal/igdb"
)

// maxNotesLength defines the maximum allowed length for game notes.
const maxNotesLength = 10_000

// outcomeOption is a playthrough outcome as offered on the game page.
type outcomeOption struct {
	Value string
	Label string
}

// outcomeOptions returns all playthrough outcomes in display order with their labels, for the outcome buttons.
func outcomeOptions() []outcomeOption {
	options := make([]outcomeOption, 0, len(database.PlaythroughOutcomes))
	for _, outcome := range database.PlaythroughOutcomes {
		options = append(options, outcomeOption{
			Value: string(outcome),
			Label: outcomeLabel(string(outcome)),
		})
	}
	return options
}

// splitGameLists splits the lists of the user into the lists that hold the game and the other lists. Both keep the
// order of rows.
func splitGameLists(rows []dbgen.ListGameListsForGameRow) (withGame, withoutGame []dbgen.GameList) {
	for _, row := range rows {
		if row.HasGame {
			withGame = append(withGame, row.GameList)
		} else {
			withoutGame = append(withoutGame, row.GameList)
		}
	}
	return withGame, withoutGame
}

// gameFact is one row of the fact list on the game page: a term, such as "Genres", and its values.
type gameFact struct {
	Term   string
	Values []string
}

// itemNames returns the name of each item, in the order of items.
func itemNames[T any](items []T, name func(T) string) []string {
	result := make([]string, 0, len(items))
	for _, item := range items {
		result = append(result, name(item))
	}
	return result
}

// gameFacts returns the rows of the fact list on the game page, in display order: the genres, themes, game modes,
// developers, publishers, series and franchises. A row without values is left out. The release dates are not a fact
// row; see releaseGroups.
func gameFacts(details database.GameOverview) []gameFact {
	facts := []gameFact{}
	add := func(term string, values []string) {
		if len(values) > 0 {
			facts = append(facts, gameFact{
				Term:   term,
				Values: values,
			})
		}
	}
	add("Genres", itemNames(details.Genres, func(g dbgen.Genre) string { return g.Name }))
	add("Themes", itemNames(details.Themes, func(t dbgen.Theme) string { return t.Name }))
	add("Game modes", itemNames(details.GameModes, func(gm dbgen.GameMode) string { return gm.Name }))
	add("Developers", itemNames(details.Developers, func(c dbgen.Company) string { return c.Name }))
	add("Publishers", itemNames(details.Publishers, func(c dbgen.Company) string { return c.Name }))
	add("Series", itemNames(details.Series, func(s dbgen.Series) string { return s.Name }))
	add("Franchises", itemNames(details.Franchises, func(f dbgen.Franchise) string { return f.Name }))
	return facts
}

// gamePage represents the data needed to render the game detail page.
type gamePage struct {
	Details             database.GameOverview
	UpdatedAt           time.Time // the last update of the game from IGDB, in the time zone of the user
	Facts               []gameFact
	ReleaseGroups       []releaseGroup // the release dates per platform in the fact list, see releaseGroups
	CopyPlatformOptions []dbgen.Platform
	Statuses            []database.GameStatus
	CurrentStatus       database.GameStatus
	CurrentRating       int64
	OutcomeOptions      []outcomeOption
	MaxNotesLength      int64
	CanAddToLibrary     bool             // the game is a standalone game outside the library: not added yet, or on the wishlist
	CanAddToWishlist    bool             // the game is a standalone game outside the library and wishlist
	CanAddDLC           bool             // the game is a DLC outside the library, and its base game is in the library
	GameLists           []dbgen.GameList // the lists of the user that hold the game, by name
	GameListOptions     []dbgen.GameList // the other lists of the user, for the add form, by name
}

// fetchGame fetches a game from IGDB, caches it in the catalog with its platforms, and returns it. Only the IGDB call
// is limited to 3 seconds, because it blocks the page. Errors wrap the IGDB error, so callers can check for
// igdb.ErrGameNotFound.
func (server *Server) fetchGame(ctx context.Context, igdbID int64) (igdb.Game, error) {
	now := server.now().UTC()

	igdbCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	game, err := server.igdbClient.GameByID(igdbCtx, int(igdbID))
	if err != nil {
		return igdb.Game{}, fmt.Errorf("fetch from igdb: %w", err)
	}

	err = server.store.SaveGame(ctx, catalogGameFromIGDB(game, now))
	if err != nil {
		return igdb.Game{}, fmt.Errorf("save game: %w", err)
	}
	return game, nil
}

// handleGame renders the game page of any game: from the library, the wishlist, or only the catalog. It shows the
// cached game; the scheduled refresh keeps it current. A game that isn't in the catalog is fetched from IGDB and cached
// first: 404 if IGDB doesn't know it, 500 if IGDB fails. On the first view of a base game it fetches and caches its
// DLC; if that fails, the error is logged and the page renders without DLC. It also lists the lists of the user for the
// section "Your lists". It reads path value igdbID.
func (server *Server) handleGame(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := currentUser(r).ID

	igdbID, ok := pathID(r, "igdbID")
	if !ok {
		server.renderError(w, r, http.StatusBadRequest, "Invalid IGDB ID")
		return
	}

	details, err := server.store.GetGame(ctx, userID, igdbID)
	switch {
	case err == nil:
		// Game found in the catalog, proceed.
	case errors.Is(err, database.ErrGameNotInCatalog):
		_, fetchErr := server.fetchGame(ctx, igdbID)
		if errors.Is(fetchErr, igdb.ErrGameNotFound) {
			server.renderError(w, r, http.StatusNotFound, "Game not found")
			return
		}
		if fetchErr != nil {
			server.logger.Error("failed to fetch game", "igdb_id", igdbID, "error", fetchErr)
			server.renderServerError(w, r)
			return
		}
		details, err = server.store.GetGame(ctx, userID, igdbID)
		if err != nil {
			server.logger.Error("failed to get game", "error", err)
			server.renderServerError(w, r)
			return
		}
	default:
		server.logger.Error("failed to get game", "error", err)
		server.renderServerError(w, r)
		return
	}

	if details.Game.DlcsFetchedAt == nil && !igdb.GameType(details.Game.GameType).DLC() {
		err := server.fetchDLCs(ctx, igdbID)
		if err != nil {
			server.logger.Warn("failed to fetch DLCs", "igdb_id", igdbID, "error", err)
		} else {
			details, err = server.store.GetGame(ctx, userID, igdbID)
			if err != nil {
				server.logger.Error("failed to get game", "error", err)
				server.renderServerError(w, r)
				return
			}
		}
	}

	gameListRows, err := server.store.ListGameListsForGame(ctx, userID, details.Game.ID)
	if err != nil {
		server.logger.Error("failed to list lists of game", "error", err)
		server.renderServerError(w, r)
		return
	}
	gameLists, gameListOptions := splitGameLists(gameListRows)

	var copyPlatformOptions []dbgen.Platform
	for _, platform := range details.Platforms {
		if !slices.ContainsFunc(details.OwnedPlatforms, func(p dbgen.Platform) bool {
			return p.IgdbID == platform.IgdbID
		}) {
			copyPlatformOptions = append(copyPlatformOptions, platform)
		}
	}

	pageData := gamePage{
		Details:             details,
		UpdatedAt:           details.Game.FetchedAt.In(userLocation(currentUser(r))),
		Facts:               gameFacts(details),
		ReleaseGroups:       releaseGroups(details.PlatformReleases),
		CopyPlatformOptions: copyPlatformOptions,
		Statuses:            database.GameStatuses,
		OutcomeOptions:      outcomeOptions(),
		MaxNotesLength:      maxNotesLength,
		CanAddToLibrary: igdb.GameType(details.Game.GameType).Standalone() &&
			(details.UserGame == nil || details.UserGame.Wishlisted),
		CanAddToWishlist: igdb.GameType(details.Game.GameType).Standalone() &&
			details.UserGame == nil,
		CanAddDLC: details.UserGame == nil &&
			igdb.GameType(details.Game.GameType).DLC() &&
			details.Parent != nil &&
			details.ParentInLibrary,
		GameLists:       gameLists,
		GameListOptions: gameListOptions,
	}
	if details.UserGame != nil {
		pageData.CurrentStatus = database.GameStatus(derefOrZero(details.UserGame.Status))
		pageData.CurrentRating = derefOrZero(details.UserGame.Rating)
	}

	server.renderComponent(w, r, http.StatusOK, gameView(pageData))
}

// handleRefreshGame fetches a game from IGDB and caches it with its platforms, and for a base game also its DLC list.
// It reads path value igdbID, and redirects to the game page. It answers 404 if IGDB doesn't know the game.
func (server *Server) handleRefreshGame(w http.ResponseWriter, r *http.Request) {
	igdbID, ok := pathID(r, "igdbID")
	if !ok {
		server.renderError(w, r, http.StatusBadRequest, "Invalid IGDB ID")
		return
	}

	game, err := server.fetchGame(r.Context(), igdbID)
	if err != nil {
		if errors.Is(err, igdb.ErrGameNotFound) {
			server.renderError(w, r, http.StatusNotFound, "Game not found")
		} else {
			server.logger.Error("failed to refresh game", "igdb_id", igdbID, "error", err)
			server.renderServerError(w, r)
		}
		return
	}

	if !game.GameType.DLC() {
		err = server.fetchDLCs(r.Context(), igdbID)
		if err != nil {
			server.logger.Error("failed to refresh DLCs", "igdb_id", igdbID, "error", err)
			server.renderServerError(w, r)
			return
		}
	}

	http.Redirect(w, r, gameURL(igdbID), http.StatusSeeOther)
}

// handleUpdateGameDetails updates the status, rating and notes of a library game. It reads path value igdbID and form
// values status, rating (optional) and notes (optional), and redirects to the game page.
func (server *Server) handleUpdateGameDetails(w http.ResponseWriter, r *http.Request) {
	igdbID, ok := pathID(r, "igdbID")
	if !ok {
		server.renderError(w, r, http.StatusBadRequest, "Invalid IGDB ID")
		return
	}

	status := database.GameStatus(r.PostFormValue("status"))
	if !status.Valid() {
		server.renderError(w, r, http.StatusBadRequest, "Invalid game status")
		return
	}

	rating, ok := formOptionalPositiveInt(r, "rating")
	if !ok || (rating != nil && *rating > 10) {
		server.renderError(w, r, http.StatusBadRequest, "Invalid rating")
		return
	}

	notes := strings.TrimSpace(r.PostFormValue("notes"))
	if utf8.RuneCountInString(notes) > maxNotesLength {
		server.renderError(w, r, http.StatusBadRequest, "Notes too long")
		return
	}

	err := server.store.UpdateGameDetails(r.Context(), currentUser(r).ID, igdbID, database.GameDetails{
		Status: status,
		Rating: rating,
		Notes:  ptrIfNonZero(notes),
	})
	if err != nil {
		if errors.Is(err, database.ErrUserGameNotFound) {
			server.renderError(w, r, http.StatusNotFound, "Game not in library")
		} else if errors.Is(err, database.ErrInvalidGameStatus) {
			server.renderError(w, r, http.StatusBadRequest, "Invalid game status")
		} else {
			server.logger.Error("failed to update library game", "error", err)
			server.renderServerError(w, r)
		}
		return
	}

	http.Redirect(w, r, "/games/"+strconv.FormatInt(igdbID, 10), http.StatusSeeOther)
}
