-- +goose Up
CREATE TABLE canvas_objects (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    editor_canvas_id UUID NOT NULL REFERENCES editor_canvas(id) ON DELETE RESTRICT,
    name VARCHAR(255),
    object_type VARCHAR(255) NOT NULL,
    dimensions JSONB,
    settings JSONB,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- +goose Down
DROP TABLE IF EXISTS canvas_objects;
