-- name: ListDevelopersForGame :many
SELECT
  c.*
FROM
  companies c
  JOIN game_companies gc ON gc.company_id = c.id
WHERE
  gc.game_id = ?
  AND gc.developer = true
ORDER BY
  c.name;

-- name: ListPublishersForGame :many
SELECT
  c.*
FROM
  companies c
  JOIN game_companies gc ON gc.company_id = c.id
WHERE
  gc.game_id = ?
  AND gc.publisher = true
ORDER BY
  c.name;

-- name: UpsertCompany :one
INSERT INTO
  companies (igdb_id, fetched_at, name)
VALUES
  (?, ?, ?)
ON CONFLICT (igdb_id) DO UPDATE
SET
  fetched_at = excluded.fetched_at,
  name = excluded.name
RETURNING
  *;

-- name: CreateGameCompany :exec
INSERT INTO
  game_companies (game_id, company_id, developer, publisher)
VALUES
  (?, ?, ?, ?);

-- name: DeleteGameCompanies :exec
DELETE FROM game_companies
WHERE
  game_id = ?;
