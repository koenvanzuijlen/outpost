package server

import (
	"fmt"
	"time"

	"github.com/koenvanzuijlen/outpost/internal/database/dbgen"
	"github.com/koenvanzuijlen/outpost/internal/igdb"
)

// releaseGroup is one line of the release dates on the game page: a date label and the platforms that released on
// that date. DateTime is the datetime value of the date, or empty when the label is not a date.
type releaseGroup struct {
	Label       string
	DateTime    string
	EarlyAccess bool
	Platforms   []string
}

// releaseDateLabel returns the release date as text, as precise as format: "19 May 2015", "May 2015", "Q3 2027" or
// "2027". It returns "TBD" for the format TBD, and "Date unknown" when IGDB has no date.
func releaseDateLabel(releasedAt *time.Time, format *string) string {
	f := derefOrZero(format)
	if f == igdb.DateFormatTBD {
		return "TBD"
	}
	if releasedAt == nil {
		return "Date unknown"
	}

	t := releasedAt.UTC()
	quarter, isQuarter := igdb.QuarterOf(f)

	switch {
	case f == igdb.DateFormatMonth:
		return t.Format("January 2006")
	case f == igdb.DateFormatYear:
		return t.Format("2006")
	case isQuarter:
		return fmt.Sprintf("Q%d %d", quarter, t.Year())
	default:
		return t.Format("2 January 2006")
	}
}

// releaseDateTime returns the datetime value of a release date for a <time> element, as precise as format:
// "2015-05-19", "2015-05" or "2015". A quarter gives the year. It returns an empty string for the format TBD and when
// IGDB has no date.
func releaseDateTime(releasedAt *time.Time, format *string) string {
	f := derefOrZero(format)
	if f == igdb.DateFormatTBD || releasedAt == nil {
		return ""
	}

	t := releasedAt.UTC()
	_, isQuarter := igdb.QuarterOf(f)

	switch {
	case f == igdb.DateFormatMonth:
		return t.Format("2006-01")
	case f == igdb.DateFormatYear, isQuarter:
		return t.Format("2006")
	default:
		return t.Format("2006-01-02")
	}
}

// releaseGroups groups the release platforms of a game by release date, in the order of rows: one group per date
// label, with early access releases in their own group. rows are sorted by date, with unknown dates last.
func releaseGroups(rows []dbgen.ListPlatformReleasesForGameRow) []releaseGroup {
	groups := []releaseGroup{}
	index := map[string]int{}
	for _, row := range rows {
		label := releaseDateLabel(row.ReleasedAt, row.ReleaseDateFormat)
		key := label
		if row.EarlyAccess {
			key += "|early"
		}

		if i, ok := index[key]; ok {
			groups[i].Platforms = append(groups[i].Platforms, row.Name)
			continue
		}

		groups = append(groups, releaseGroup{
			Label:       label,
			DateTime:    releaseDateTime(row.ReleasedAt, row.ReleaseDateFormat),
			EarlyAccess: row.EarlyAccess,
			Platforms:   []string{row.Name},
		})
		index[key] = len(groups) - 1

	}
	return groups
}
