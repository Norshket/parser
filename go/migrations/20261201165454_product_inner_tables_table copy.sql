-- +goose Up
CREATE TABLE IF NOT EXISTS product_inner_tables(
    id serial PRIMARY KEY,
	product_id INT NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    title VARCHAR(255),
    value TEXT,
    translate_value TEXT DEFAULT NULL,
	table_type int,
    is_translated BOOLEAN DEFAULT false,
    created_at timestamp NOT NULL,
    updated_at timestamp NOT NULL,
    deleted_at timestamp DEFAULT NULL
);

-- +goose Down
DROP TABLE product_inner_tables;