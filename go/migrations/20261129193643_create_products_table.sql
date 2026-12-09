-- +goose Up
CREATE TABLE IF NOT EXISTS products(
    id serial PRIMARY KEY,
    url VARCHAR (255),
	catalog_page_id INT NOT NULL REFERENCES catalog_pages(id) ON DELETE CASCADE,
	title VARCHAR (255),
	original_text TEXT DEFAULT NULL,
	translate_text TEXT DEFAULT NULL,
	is_translated BOOLEAN DEFAULT false,
	created_at timestamp NOT NULL,
    updated_at timestamp NOT NULL,
    deleted_at timestamp DEFAULT NULL
);

-- +goose Down
DROP TABLE products;