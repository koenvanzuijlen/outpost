package server

import (
	"net/http"
	"net/url"

	"github.com/koenvanzuijlen/outpost/internal/database/dbgen"
	"github.com/koenvanzuijlen/outpost/internal/igdb"
)

// searchState is the state of the search page: no query yet, no results, results, or a failed search.
type searchState string

// The possible values for searchState.
const (
	searchStateInitial   searchState = "initial"
	searchStateNoResults searchState = "no_results"
	searchStateResults   searchState = "results"
	searchStateError     searchState = "error"
)

// searchPage is the data for searchView: the state of the search, the query, the results or the error message, the
// lists of the user for the add forms, and ReturnURL, the URL of the page with the query, which the add forms send
// as next.
type searchPage struct {
	State     searchState
	Query     string
	Results   []igdb.Game
	Error     string
	GameLists []dbgen.GameList
	ReturnURL string
}

// handleSearch renders the search page. It reads the optional query value q and searches IGDB when it is set. With
// results, it also loads the lists of the user for the add forms.
func (server *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	var games []igdb.Game
	var errorMessage string
	state := searchStateInitial

	if query != "" {
		var err error
		games, err = server.igdbClient.SearchGames(r.Context(), query)
		if err != nil {
			server.logger.Error("game search failed", "error", err)
			errorMessage = "Game search failed"
			state = searchStateError
		} else if len(games) > 0 {
			state = searchStateResults
		} else {
			state = searchStateNoResults
		}
	}

	var gameLists []dbgen.GameList
	if state == searchStateResults {
		var err error
		gameLists, err = server.store.ListGameListsWithoutGames(r.Context(), currentUser(r).ID)
		if err != nil {
			server.logger.Error("failed to list lists", "error", err)
			server.renderServerError(w, r)
			return
		}
	}

	server.renderComponent(w, r, http.StatusOK, searchView(searchPage{
		State:     state,
		Query:     query,
		Results:   games,
		Error:     errorMessage,
		GameLists: gameLists,
		ReturnURL: "/search?" + url.Values{"q": {query}}.Encode(),
	}))
}
