-- +goose Up
CREATE TABLE catalog (
    id SERIAL PRIMARY KEY,
    parent_id INT REFERENCES catalog(id),
    name VARCHAR(255) NOT NULL,
    description TEXT  CHECK(LENGTH(description) <= 1000),
    sort_order INT NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    icon VARCHAR(255),
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

CREATE INDEX catalog_parent_sort_idx ON catalog (parent_id, sort_order);

-- +goose Down
DROP TABLE catalog;
