-- name: ListSeriesForGame :many
SELECT
  s.*
FROM
  series s
  JOIN game_series gs ON gs.series_id = s.id
WHERE
  gs.game_id = ?
ORDER BY
  s.name;

-- name: UpsertSeries :one
INSERT INTO
  series (igdb_id, fetched_at, name)
VALUES
  (?, ?, ?)
ON CONFLICT (igdb_id) DO UPDATE
SET
  fetched_at = excluded.fetched_at,
  name = excluded.name
RETURNING
  *;

-- name: CreateGameSeries :exec
INSERT INTO
  game_series (game_id, series_id)
VALUES
  (?, ?)
ON CONFLICT (game_id, series_id) DO NOTHING;

-- name: DeleteGameSeries :exec
DELETE FROM game_series
WHERE
  game_id = ?;
