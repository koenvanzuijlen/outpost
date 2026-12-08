-- +goose Up
CREATE TABLE series (
  id INTEGER PRIMARY KEY,
  igdb_id INTEGER NOT NULL UNIQUE,
  fetched_at datetime NOT NULL,
  name TEXT NOT NULL
);

CREATE TABLE game_series (
  game_id INTEGER NOT NULL REFERENCES games (id) ON DELETE CASCADE,
  series_id INTEGER NOT NULL REFERENCES series (id) ON DELETE RESTRICT,
  PRIMARY KEY (game_id, series_id)
);

CREATE INDEX idx_game_series_series_id ON game_series (series_id);

CREATE TABLE franchises (
  id INTEGER PRIMARY KEY,
  igdb_id INTEGER NOT NULL UNIQUE,
  fetched_at datetime NOT NULL,
  name TEXT NOT NULL
);

CREATE TABLE game_franchises (
  game_id INTEGER NOT NULL REFERENCES games (id) ON DELETE CASCADE,
  franchise_id INTEGER NOT NULL REFERENCES franchises (id) ON DELETE RESTRICT,
  PRIMARY KEY (game_id, franchise_id)
);

CREATE INDEX idx_game_franchises_franchise_id ON game_franchises (franchise_id);

-- +goose Down
DROP TABLE game_franchises;

DROP TABLE franchises;

DROP TABLE game_series;

DROP TABLE series;
