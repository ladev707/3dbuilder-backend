-- Permissions for the GraphQL workspace CRUD API.
--
-- Each name matches a @hasPermission(permission: "...") in
-- internal/graph/schema/workspace.graphqls. Permissions are copied into the
-- access token at login, so existing admins must log in again (or refresh)
-- to receive them.

-- +goose Up
INSERT INTO permissions (gate, name, description) VALUES
    ('user', 'workspaces.read', 'View workspaces'),
    ('user', 'workspaces.create', 'Create workspaces'),
    ('user', 'workspaces.update', 'Update workspaces'),
    ('user', 'workspaces.delete', 'Delete workspaces')
ON CONFLICT (gate, name) DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id, gate)
SELECT r.id, p.id, r.gate
FROM roles r
JOIN permissions p ON p.gate = r.gate
WHERE r.gate = 'user'
  AND r.name = 'admin'
  AND p.name IN ('workspaces.read', 'workspaces.create', 'workspaces.update', 'workspaces.delete')
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- +goose Down
DELETE FROM permissions
WHERE gate = 'user'
  AND name IN ('workspaces.read', 'workspaces.create', 'workspaces.update', 'workspaces.delete');
