-- +goose Up
CREATE TABLE IF NOT EXISTS product_images(
    id serial PRIMARY KEY,
	product_id INT NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    title VARCHAR(255),
    url TEXT,
	image_type int,
	created_at timestamp NOT NULL,
    updated_at timestamp NOT NULL,
    deleted_at timestamp DEFAULT NULL
);

-- +goose Down
DROP TABLE product_images;