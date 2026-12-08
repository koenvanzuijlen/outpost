-- name: ListThemesForGame :many
SELECT
  t.*
FROM
  themes t
  JOIN game_themes gt ON gt.theme_id = t.id
WHERE
  gt.game_id = ?
ORDER BY
  t.name;

-- name: UpsertTheme :one
INSERT INTO
  themes (igdb_id, fetched_at, name)
VALUES
  (?, ?, ?)
ON CONFLICT (igdb_id) DO UPDATE
SET
  fetched_at = excluded.fetched_at,
  name = excluded.name
RETURNING
  *;

-- name: CreateGameTheme :exec
INSERT INTO
  game_themes (game_id, theme_id)
VALUES
  (?, ?)
ON CONFLICT (game_id, theme_id) DO NOTHING;

-- name: DeleteGameThemes :exec
DELETE FROM game_themes
WHERE
  game_id = ?;
