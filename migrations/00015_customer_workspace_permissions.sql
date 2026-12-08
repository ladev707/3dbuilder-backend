-- Customer-gate permissions for the storefront GraphQL API.
--
-- Each name matches a @hasPermission(permission: "...", gate: "customer") in
-- internal/graph/schema/storefront.graphqls. Permissions are copied into the
-- access token at login, so existing customers must log in again (or
-- refresh) to receive them.

-- +goose Up
INSERT INTO permissions (gate, name, description) VALUES
    ('customer', 'workspaces.own.read', 'View own workspaces'),
    ('customer', 'workspaces.own.create', 'Create own workspaces'),
    ('customer', 'workspaces.own.update', 'Update own workspaces'),
    ('customer', 'workspaces.own.delete', 'Delete own workspaces')
ON CONFLICT (gate, name) DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id, gate)
SELECT r.id, p.id, r.gate
FROM roles r
JOIN permissions p ON p.gate = r.gate
WHERE r.gate = 'customer'
  AND r.name = 'customer'
  AND p.name IN ('workspaces.own.read', 'workspaces.own.create', 'workspaces.own.update', 'workspaces.own.delete')
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- +goose Down
DELETE FROM permissions
WHERE gate = 'customer'
  AND name IN ('workspaces.own.read', 'workspaces.own.create', 'workspaces.own.update', 'workspaces.own.delete');
