-- name: ListGameModesForGame :many
SELECT
  gm.*
FROM
  game_modes gm
  JOIN game_game_modes ggm ON ggm.game_mode_id = gm.id
WHERE
  ggm.game_id = ?
ORDER BY
  gm.name;

-- name: UpsertGameMode :one
INSERT INTO
  game_modes (igdb_id, fetched_at, name)
VALUES
  (?, ?, ?)
ON CONFLICT (igdb_id) DO UPDATE
SET
  fetched_at = excluded.fetched_at,
  name = excluded.name
RETURNING
  *;

-- name: CreateGameGameMode :exec
INSERT INTO
  game_game_modes (game_id, game_mode_id)
VALUES
  (?, ?)
ON CONFLICT (game_id, game_mode_id) DO NOTHING;

-- name: DeleteGameGameModes :exec
DELETE FROM game_game_modes
WHERE
  game_id = ?;
