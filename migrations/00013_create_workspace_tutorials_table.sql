-- +goose Up

CREATE TABLE workspace_tutorials (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID REFERENCES workspace(id) ON DELETE RESTRICT,
    name VARCHAR(255) NOT NULL,
    description TEXT CHECK(LENGTH(description) <= 1000),
    image_url TEXT CHECK(LENGTH(image_url) <= 500),
    video_url TEXT CHECK(LENGTH(video_url) <= 500),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

CREATE INDEX workspace_tutorials_workspace_idx ON workspace_tutorials (workspace_id);

-- +goose Down
DROP TABLE workspace_tutorials;
