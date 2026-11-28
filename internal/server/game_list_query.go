package server

import (
	"cmp"
	"net/url"
	"slices"

	"github.com/koenvanzuijlen/outpost/internal/database/dbgen"
)

// gameListSort is the type for sorting the games of a list.
type gameListSort string

// The possible values for gameListSort.
const (
	gameListSortAdded    gameListSort = "added"
	gameListSortTitle    gameListSort = "title"
	gameListSortReleased gameListSort = "released"
)

// gameListSorts contains all possible list sorts.
var gameListSorts = []gameListSort{
	gameListSortAdded,
	gameListSortTitle,
	gameListSortReleased,
}

// Valid reports whether s is a known list sort.
func (s gameListSort) Valid() bool {
	return slices.Contains(gameListSorts, s)
}

// DefaultOrder returns the order for s when the URL has no order: descending (newest first) for the added date,
// ascending for the title and the release date.
func (s gameListSort) DefaultOrder() sortOrder {
	switch s {
	case gameListSortReleased, gameListSortTitle:
		return sortOrderAsc
	case gameListSortAdded:
		return sortOrderDesc
	default:
		return sortOrderAsc
	}
}

// gameListSortOption is one option of the list sort select, with a value and a label.
type gameListSortOption struct {
	Value gameListSort
	Label string
}

// gameListSortOptions returns all list sort options, in the order of the select.
func gameListSortOptions() []gameListSortOption {
	return []gameListSortOption{
		{Value: gameListSortAdded, Label: "Date added"},
		{Value: gameListSortTitle, Label: "Title"},
		{Value: gameListSortReleased, Label: "Release date"},
	}
}

// gameListQuery holds the list ID and the query values of a list page: the sort and the sort order.
type gameListQuery struct {
	ListID int64
	Sort   gameListSort
	Order  sortOrder
}

// parseGameListQuery returns the query of the list page of listID from values. An empty sort gives
// gameListSortAdded, and an empty order gives the default order of the sort. ok is false for an unknown sort or
// order.
func parseGameListQuery(listID int64, values url.Values) (gameListQuery, bool) {
	sort := gameListSort(values.Get("sort"))
	if sort == "" {
		sort = gameListSortAdded
	}
	if !sort.Valid() {
		return gameListQuery{}, false
	}

	order := sortOrder(values.Get("order"))
	if order == "" {
		order = sort.DefaultOrder()
	}
	if !order.Valid() {
		return gameListQuery{}, false
	}

	return gameListQuery{
		ListID: listID,
		Sort:   sort,
		Order:  order,
	}, true
}

// URL returns the list page URL for q.
func (q gameListQuery) URL() string {
	values := url.Values{}
	values.Set("sort", string(q.Sort))
	values.Set("order", string(q.Order))
	return gameListURL(q.ListID) + "?" + values.Encode()
}

// OrderToggleURL returns the list page URL for q with the order reversed. q is not changed.
func (q gameListQuery) OrderToggleURL() string {
	next := q
	next.Order = q.Order.Reverse()
	return next.URL()
}

// sortGameList sorts entries in place by sort in the given order and returns them. Games without a release date
// are last in both orders. Ties are decided by title, then IGDB ID, both ascending.
func sortGameList(
	entries []dbgen.ListGameListEntriesRow,
	sort gameListSort,
	order sortOrder,
) []dbgen.ListGameListEntriesRow {
	var primarySort func(a, b dbgen.ListGameListEntriesRow) int
	switch sort {
	case gameListSortReleased:
		primarySort = func(a, b dbgen.ListGameListEntriesRow) int {
			return compareDatesNilLast(a.Game.ReleasedAt, b.Game.ReleasedAt, order)
		}
	case gameListSortAdded:
		primarySort = func(a, b dbgen.ListGameListEntriesRow) int {
			return order.Apply(a.AddedAt.Compare(b.AddedAt))
		}
	default:
		primarySort = func(a, b dbgen.ListGameListEntriesRow) int {
			return order.Apply(cmp.Compare(a.Game.Title, b.Game.Title))
		}
	}

	slices.SortFunc(entries, func(a, b dbgen.ListGameListEntriesRow) int {
		return cmp.Or(
			primarySort(a, b),
			cmp.Compare(a.Game.Title, b.Game.Title),
			cmp.Compare(a.Game.IgdbID, b.Game.IgdbID),
		)
	})
	return entries
}
