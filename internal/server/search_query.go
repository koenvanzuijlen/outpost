package server

import (
	"net/url"
	"strconv"
)

// searchPageSize is the number of results on one search page.
const searchPageSize = 24

// searchQuery holds the query values of the search page: the search text and the page, counted from 1.
type searchQuery struct {
	Text string
	Page int
}

// parseSearchQuery returns the query of the search page from values. An empty page gives page 1. ok is false for a
// page that isn't a positive integer.
func parseSearchQuery(values url.Values) (searchQuery, bool) {
	text := values.Get("q")
	pageStr := values.Get("page")

	page := 1
	if pageStr != "" {
		var err error
		page, err = strconv.Atoi(pageStr)
		if err != nil || page < 1 {
			return searchQuery{}, false
		}
	}

	return searchQuery{
		Text: text,
		Page: page,
	}, true
}

// searchURL returns the path of a page of the search for text. Page 1 has no page value, so its path is the path that
// the search form sends.
func searchURL(text string, page int) string {
	values := url.Values{"q": {text}}
	if page > 1 {
		values.Set("page", strconv.Itoa(page))
	}
	return "/search?" + values.Encode()
}
