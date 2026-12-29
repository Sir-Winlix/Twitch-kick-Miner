-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS steam_identities (
    id         INTEGER PRIMARY KEY CHECK (id = 1),
    steam_id64 TEXT NOT NULL,
    linked_at  INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS steam_games (
    app_id      INTEGER PRIMARY KEY,
    name        TEXT NOT NULL,
    updated_at  INTEGER NOT NULL
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS steam_games;
DROP TABLE IF EXISTS steam_identities;
-- +goose StatementEnd
