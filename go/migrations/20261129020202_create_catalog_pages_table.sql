-- +goose Up
CREATE TABLE IF NOT EXISTS catalog_pages(
    id serial PRIMARY KEY,
    url VARCHAR (255),
    is_parsed BOOLEAN DEFAULT false,
    created_at timestamp NOT NULL,
    updated_at timestamp,
    deleted_at timestamp DEFAULT NULL
);

-- +goose Down
DROP TABLE catalog_pages;