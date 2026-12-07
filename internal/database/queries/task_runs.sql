-- name: UpsertTaskRun :exec
INSERT INTO
  task_runs (task, status, started_at)
VALUES
  (?, ?, ?)
ON CONFLICT (task) DO UPDATE
SET
  status = excluded.status,
  started_at = excluded.started_at,
  finished_at = NULL;

-- name: FinishTaskRun :execrows
UPDATE task_runs
SET
  status = ?,
  finished_at = ?
WHERE
  task = ?;

-- name: InterruptTaskRuns :exec
UPDATE task_runs
SET
  status = sqlc.arg(interrupted_status)
WHERE
  status = sqlc.arg(running_status);

-- name: ListTaskRuns :many
SELECT
  *
FROM
  task_runs
ORDER BY
  task;
