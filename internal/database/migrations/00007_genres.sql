-- +goose Up
CREATE TABLE genres (
  id INTEGER PRIMARY KEY,
  igdb_id INTEGER NOT NULL UNIQUE,
  fetched_at datetime NOT NULL,
  name TEXT NOT NULL
);

CREATE TABLE game_genres (
  game_id INTEGER NOT NULL REFERENCES games (id) ON DELETE CASCADE,
  genre_id INTEGER NOT NULL REFERENCES genres (id) ON DELETE RESTRICT,
  PRIMARY KEY (game_id, genre_id)
);

CREATE INDEX idx_game_genres_genre_id ON game_genres (genre_id);

-- +goose Down
DROP TABLE game_genres;

DROP TABLE genres;
