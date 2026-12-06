-- +goose Up
CREATE TABLE editor_canvas (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    editor_id UUID NOT NULL REFERENCES editor(id) ON DELETE RESTRICT,
    canvas_type VARCHAR(255),
    is_private BOOLEAN NOT NULL DEFAULT TRUE,
    signed_url TEXT CHECK(LENGTH(signed_url) <= 500),
    properties JSONB,
    settings JSONB,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX editor_canvas_editor_idx ON editor_canvas (editor_id);

-- +goose Down
DROP TABLE IF EXISTS editor_canvas;
