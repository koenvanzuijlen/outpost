-- +goose Up
ALTER TABLE game_platforms
ADD COLUMN released_at datetime;

ALTER TABLE game_platforms
ADD COLUMN release_date_format TEXT;

ALTER TABLE game_platforms
ADD COLUMN early_access boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE game_platforms
DROP COLUMN early_access;

ALTER TABLE game_platforms
DROP COLUMN release_date_format;

ALTER TABLE game_platforms
DROP COLUMN released_at;
