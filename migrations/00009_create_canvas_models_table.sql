-- +goose Up
CREATE TABLE canvas_models (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    editor_canvas_id UUID NOT NULL REFERENCES editor_canvas(id) ON DELETE RESTRICT,
    name VARCHAR(255),
    image_url TEXT CHECK(LENGTH(image_url) <= 500),
    description TEXT CHECK(LENGTH(description) <= 500),
    model_type VARCHAR(255) NOT NULL,
    sort_order INT NOT NULL DEFAULT 0,
    settings JSONB,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- +goose Down
DROP TABLE IF EXISTS canvas_models;
