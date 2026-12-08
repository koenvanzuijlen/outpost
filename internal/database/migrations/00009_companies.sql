-- +goose Up
CREATE TABLE companies (
  id INTEGER PRIMARY KEY,
  igdb_id INTEGER NOT NULL UNIQUE,
  fetched_at datetime NOT NULL,
  name TEXT NOT NULL
);

CREATE TABLE game_companies (
  game_id INTEGER NOT NULL REFERENCES games (id) ON DELETE CASCADE,
  company_id INTEGER NOT NULL REFERENCES companies (id) ON DELETE RESTRICT,
  developer boolean NOT NULL,
  publisher boolean NOT NULL,
  PRIMARY KEY (game_id, company_id),
  CHECK (
    developer
    OR publisher
  )
);

CREATE INDEX idx_game_companies_company_id ON game_companies (company_id);

-- +goose Down
DROP TABLE game_companies;

DROP TABLE companies;
