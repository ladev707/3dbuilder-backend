-- +goose Up
CREATE TABLE canvas_objects (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    editor_canvas_id UUID REFERENCES editor_canvas(id) ON DELETE RESTRICT,
    catalog_id INT REFERENCES catalog(id) ON DELETE RESTRICT,
    name VARCHAR(255),
    object_type VARCHAR(255) NOT NULL,
    file_path TEXT CHECK(LENGTH(file_path) <= 500),
    objects_position INT DEFAULT 0,
    dimensions JSONB,
    settings JSONB,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX canvas_objects_editor_canvas_idx ON canvas_objects (editor_canvas_id);
CREATE INDEX canvas_objects_catalog_idx ON canvas_objects (catalog_id);

-- +goose Down
DROP TABLE IF EXISTS canvas_objects;
