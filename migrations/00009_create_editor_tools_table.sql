-- +goose Up
CREATE TABLE editor_tools (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    editor_id UUID REFERENCES editor(id) ON DELETE RESTRICT,
    catalog_id INT REFERENCES catalog(id) ON DELETE RESTRICT,
    name VARCHAR(255),
    tool_type VARCHAR(255),
    tools_position INT DEFAULT 0,
    file_path TEXT CHECK(LENGTH(file_path) <= 500),
    properties JSONB,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    icon VARCHAR(255),
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX editor_tools_editor_idx ON editor_tools (editor_id);
CREATE INDEX editor_tools_catalog_idx ON editor_tools (catalog_id);

-- +goose Down
DROP TABLE IF EXISTS editor_tools;
