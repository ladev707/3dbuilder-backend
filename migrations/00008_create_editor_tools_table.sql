-- +goose Up
CREATE TABLE editor_tools (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    editor_id UUID NOT NULL REFERENCES editor(id) ON DELETE RESTRICT,
    name VARCHAR(255),
    tool_type VARCHAR(255),
    tools_position INT NOT NULL,
    properties JSONB,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    icon VARCHAR(255),
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX editor_tools_editor_idx ON editor_tools (editor_id);
CREATE UNIQUE INDEX editor_tools_position_unique ON editor_tools (editor_id, tools_position) WHERE deleted_at IS NULL;

-- +goose Down
DROP TABLE IF EXISTS editor_tools;
