-- +goose Up
CREATE TABLE themes (
  id INTEGER PRIMARY KEY,
  igdb_id INTEGER NOT NULL UNIQUE,
  fetched_at datetime NOT NULL,
  name TEXT NOT NULL
);

CREATE TABLE game_themes (
  game_id INTEGER NOT NULL REFERENCES games (id) ON DELETE CASCADE,
  theme_id INTEGER NOT NULL REFERENCES themes (id) ON DELETE RESTRICT,
  PRIMARY KEY (game_id, theme_id)
);

CREATE INDEX idx_game_themes_theme_id ON game_themes (theme_id);

CREATE TABLE game_modes (
  id INTEGER PRIMARY KEY,
  igdb_id INTEGER NOT NULL UNIQUE,
  fetched_at datetime NOT NULL,
  name TEXT NOT NULL
);

CREATE TABLE game_game_modes (
  game_id INTEGER NOT NULL REFERENCES games (id) ON DELETE CASCADE,
  game_mode_id INTEGER NOT NULL REFERENCES game_modes (id) ON DELETE RESTRICT,
  PRIMARY KEY (game_id, game_mode_id)
);

CREATE INDEX idx_game_game_modes_game_mode_id ON game_game_modes (game_mode_id);

-- +goose Down
DROP TABLE game_game_modes;

DROP TABLE game_modes;

DROP TABLE game_themes;

DROP TABLE themes;
