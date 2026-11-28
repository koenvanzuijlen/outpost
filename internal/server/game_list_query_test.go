package server

import (
	"net/url"
	"slices"
	"testing"
	"time"

	"github.com/koenvanzuijlen/outpost/internal/database/dbgen"
)

// TestGameListSortDefaultOrder checks the order of each list sort when the URL has no order.
func TestGameListSortDefaultOrder(t *testing.T) {
	tests := []struct {
		sort gameListSort
		want sortOrder
	}{
		{sort: "added", want: "desc"},
		{sort: "title", want: "asc"},
		{sort: "released", want: "asc"},
	}

	for _, tt := range tests {
		if got := tt.sort.DefaultOrder(); got != tt.want {
			t.Errorf("gameListSort(%q).DefaultOrder() = %q, want %q", tt.sort, got, tt.want)
		}
	}
}

// TestParseGameListQuery checks the defaults of the list page query and that unknown values are rejected.
func TestParseGameListQuery(t *testing.T) {
	tests := []struct {
		query     string
		wantOK    bool
		wantSort  gameListSort
		wantOrder sortOrder
	}{
		{query: "", wantOK: true, wantSort: "added", wantOrder: "desc"},
		{query: "sort=title", wantOK: true, wantSort: "title", wantOrder: "asc"},
		{query: "sort=released&order=desc", wantOK: true, wantSort: "released", wantOrder: "desc"},
		{query: "sort=bogus", wantOK: false},
		{query: "order=bogus", wantOK: false},
	}

	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			values, err := url.ParseQuery(tt.query)
			if err != nil {
				t.Fatalf("url.ParseQuery(%q) failed: %v", tt.query, err)
			}

			got, ok := parseGameListQuery(5, values)
			if ok != tt.wantOK {
				t.Fatalf("parseGameListQuery(%q) ok = %v, want %v", tt.query, ok, tt.wantOK)
			}
			if !ok {
				return
			}
			want := gameListQuery{ListID: 5, Sort: tt.wantSort, Order: tt.wantOrder}
			if got != want {
				t.Errorf("parseGameListQuery(%q) = %+v, want %+v", tt.query, got, want)
			}
		})
	}
}

// TestGameListQueryURL checks the URL of a list page query and the URL that reverses its order.
func TestGameListQueryURL(t *testing.T) {
	added := gameListQuery{ListID: 5, Sort: gameListSortAdded, Order: sortOrderDesc}
	if got, want := added.URL(), "/lists/5?order=desc&sort=added"; got != want {
		t.Errorf("URL() = %q, want %q", got, want)
	}

	title := gameListQuery{ListID: 5, Sort: gameListSortTitle, Order: sortOrderAsc}
	if got, want := title.OrderToggleURL(), "/lists/5?order=desc&sort=title"; got != want {
		t.Errorf("OrderToggleURL() = %q, want %q", got, want)
	}
	if title.Order != sortOrderAsc {
		t.Errorf("OrderToggleURL() changed Order to %q, want %q", title.Order, sortOrderAsc)
	}
}

// TestSortGameList checks each sort in both orders. Games without a release date are last in both orders.
func TestSortGameList(t *testing.T) {
	t1 := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	t2 := t1.Add(time.Hour)
	t3 := t1.Add(2 * time.Hour)
	entry := func(igdbID int64, title string, releasedAt *time.Time, addedAt time.Time) dbgen.ListGameListEntriesRow {
		return dbgen.ListGameListEntriesRow{
			Game:    dbgen.Game{IgdbID: igdbID, Title: title, ReleasedAt: releasedAt},
			AddedAt: addedAt,
		}
	}
	entries := []dbgen.ListGameListEntriesRow{
		entry(1, "Alpha", new(time.Date(2015, 1, 1, 0, 0, 0, 0, time.UTC)), t2),
		entry(2, "Beta", nil, t1),
		entry(3, "Gamma", new(time.Date(2010, 1, 1, 0, 0, 0, 0, time.UTC)), t3),
	}

	tests := []struct {
		sort  gameListSort
		order sortOrder
		want  []int64
	}{
		{sort: gameListSortAdded, order: sortOrderDesc, want: []int64{3, 1, 2}},
		{sort: gameListSortAdded, order: sortOrderAsc, want: []int64{2, 1, 3}},
		{sort: gameListSortTitle, order: sortOrderAsc, want: []int64{1, 2, 3}},
		{sort: gameListSortTitle, order: sortOrderDesc, want: []int64{3, 2, 1}},
		{sort: gameListSortReleased, order: sortOrderAsc, want: []int64{3, 1, 2}},
		{sort: gameListSortReleased, order: sortOrderDesc, want: []int64{1, 3, 2}},
	}

	for _, tt := range tests {
		t.Run(string(tt.sort)+" "+string(tt.order), func(t *testing.T) {
			sorted := sortGameList(slices.Clone(entries), tt.sort, tt.order)
			got := []int64{}
			for _, e := range sorted {
				got = append(got, e.Game.IgdbID)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("sortGameList(%s, %s) = %v, want %v", tt.sort, tt.order, got, tt.want)
			}
		})
	}
}
