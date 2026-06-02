-- +goose Up
CREATE TABLE shpors (
    id          SERIAL PRIMARY KEY,
    title       TEXT NOT NULL,
    description TEXT
);

-- +goose Down
DROP TABLE IF EXISTS shpors;
