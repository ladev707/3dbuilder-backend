-- +goose Up

CREATE TABLE workspace (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    customer_id UUID NOT NULL REFERENCES customers(id) ON DELETE RESTRICT,
    name VARCHAR(255) NOT NULL DEFAULT 'Personal Workspace',
    properties JSONB,
    settings JSONB,
    max_workspace_limit INT NOT NULL DEFAULT 10,
    customization JSONB,
    position INT NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

CREATE INDEX workspace_customer_idx ON workspace (customer_id);

-- +goose Down
DROP TABLE workspace;
