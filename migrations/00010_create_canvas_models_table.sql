-- +goose Up
CREATE TABLE canvas_models (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    editor_canvas_id UUID NOT NULL REFERENCES editor_canvas(id) ON DELETE RESTRICT,
    catalog_id INT REFERENCES catalog(id) ON DELETE RESTRICT,
    name VARCHAR(255),
    image_url TEXT CHECK(LENGTH(image_url) <= 500),
    description TEXT CHECK(LENGTH(description) <= 500),
    model_type VARCHAR(255) NOT NULL,
    models_position INT DEFAULT 0,
    file_path TEXT CHECK(LENGTH(file_path) <= 500),
    sort_order INT NOT NULL DEFAULT 0,
    settings JSONB,
    dimensions JSONB,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX canvas_models_editor_canvas_idx ON canvas_models (editor_canvas_id);
CREATE INDEX canvas_models_catalog_idx ON canvas_models (catalog_id);

-- +goose Down
DROP TABLE IF EXISTS canvas_models;
