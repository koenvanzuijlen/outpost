-- +goose Up
CREATE TABLE task_runs (
  task text PRIMARY KEY,
  status text NOT NULL,
  started_at datetime NOT NULL,
  finished_at datetime
);

-- +goose Down
DROP TABLE task_runs;
