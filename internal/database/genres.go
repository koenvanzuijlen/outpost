package database

import (
	"context"
	"fmt"
)

// GameIDsWithGenre returns the internal IDs of the catalog games with the genre with the given IGDB ID, as a set. An
// unknown genre gives an empty set.
func (s *Store) GameIDsWithGenre(ctx context.Context, genreIGDBID int64) (map[int64]bool, error) {
	ids, err := s.queries.ListGameIDsByGenreIGDBID(ctx, genreIGDBID)
	if err != nil {
		return nil, fmt.Errorf("list game ids by genre igdb id: %w", err)
	}

	result := make(map[int64]bool, len(ids))
	for _, id := range ids {
		result[id] = true
	}

	return result, nil
}
