package server

import (
	"fmt"
	"testing"
)

func TestHandleSearchResults(t *testing.T) {
	server := newTestServer(t)
	first := loadIGDBGame(t, "games_search.json")
	server.igdbClient = &fakeIGDB{searchResults: loadIGDBGames(t, "games_search.json")}

	w := getPage(t, server, "/search?q=witcher")
	assertBodyContains(t, w, fmt.Sprintf(`href="/games/%d"`, first.ID))
	assertBodyContains(t, w, `value="witcher"`)
}

// TestHandleSearchGameLists checks that each result has the form that adds the game to a list, with the lists of the
// user and the search page as next, and that a user without lists sees no such form.
func TestHandleSearchGameLists(t *testing.T) {
	tests := []struct {
		name     string
		lists    []string
		want     []string
		unwanted []string
	}{
		{
			name:  "with a list",
			lists: []string{"RPGs"},
			want: []string{
				`id="result-194662"`,
				`action="/games/194662/lists"`,
				`<option value="1">RPGs</option>`,
				`name="next" value="/search?q=witcher#result-194662"`,
			},
		},
		{
			name:     "without lists",
			want:     []string{`id="result-194662"`},
			unwanted: []string{`action="/games/194662/lists"`},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newTestServer(t)
			server.igdbClient = &fakeIGDB{searchResults: loadIGDBGames(t, "games_search.json")}
			for _, name := range tt.lists {
				createTestGameList(t, server, name)
			}

			w := getPage(t, server, "/search?q=witcher")
			for _, want := range tt.want {
				assertBodyContains(t, w, want)
			}
			for _, unwanted := range tt.unwanted {
				assertBodyNotContains(t, w, unwanted)
			}
		})
	}
}
