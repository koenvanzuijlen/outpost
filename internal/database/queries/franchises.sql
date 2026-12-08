-- name: ListFranchisesForGame :many
SELECT
  f.*
FROM
  franchises f
  JOIN game_franchises gf ON gf.franchise_id = f.id
WHERE
  gf.game_id = ?
ORDER BY
  f.name;

-- name: UpsertFranchise :one
INSERT INTO
  franchises (igdb_id, fetched_at, name)
VALUES
  (?, ?, ?)
ON CONFLICT (igdb_id) DO UPDATE
SET
  fetched_at = excluded.fetched_at,
  name = excluded.name
RETURNING
  *;

-- name: CreateGameFranchise :exec
INSERT INTO
  game_franchises (game_id, franchise_id)
VALUES
  (?, ?)
ON CONFLICT (game_id, franchise_id) DO NOTHING;

-- name: DeleteGameFranchises :exec
DELETE FROM game_franchises
WHERE
  game_id = ?;
