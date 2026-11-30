package server

// pageCount returns the number of pages that total items fill when each page holds size items. 0 items give 0 pages.
func pageCount(total, size int) int {
	return (total + size - 1) / size
}

// pageItems returns the items of page (counted from 1) when each page holds size items. A page after the last page
// gives nil.
func pageItems[T any](items []T, page, size int) []T {
	start := (page - 1) * size
	if start >= len(items) {
		return nil
	}
	end := min(start+size, len(items))
	return items[start:end]
}
