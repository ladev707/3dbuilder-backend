# 3D Builder backend — current state

Snapshot of this repository. The running product is an identity API: two login gates, JWT sessions, role-based permissions, and account CRUD. The first 3D builder schema (editor, canvas, tools) exists as migrations `00006`–`00008` only — the migrations apply and roll back cleanly, but no application code uses them yet (see [Editor, Canvas, and tools](#editor-canvas-and-tools)). There are still no projects, models, scenes, files, or orders.

Status labels used below:

- **Complete** — wired end to end (schema or route, service, repository, migration) and usable.
- **Partial** — code exists, but a piece is stubbed, unreachable, or inconsistent with the rest.
- **Not started** — empty package, print-only command, or no code at all.

## Snapshot

| Area | Status | Notes |
| --- | --- | --- |
| HTTP server, config, graceful shutdown | Complete | `cmd/api`, `internal/api`, `internal/config` |
| Postgres + Goose migrations | Complete | Eight migration files, embedded in the binary. `00006`–`00008` verified up, down, and up again against a test database |
| Local database (Docker) | Partial | Postgres only. API is not containerized. Healthcheck is commented out |
| Auth: login, refresh, logout, me | Complete | REST, both gates. Refresh tokens are rotated and stored hashed |
| RBAC (roles, permissions, assignments) | Complete | REST under `/api/v1/rbac/:gate`, user gate, `roles.manage` |
| Bootstrap first account | Complete | `cmd/bootstrap` |
| User CRUD | Complete | GraphQL only. `createUser` assigns the `member` role, which has no permissions |
| Customer CRUD | Complete | GraphQL only, for back-office users. Create assigns the `customer` role |
| GraphQL platform | Complete | Playground, `@hasPermission`, error codes, complexity limit. `me` is implemented. Login is REST only |
| Customer self-service | Partial | Login, `GET /auth/customer/me`, and GraphQL `viewer` plus own-workspace CRUD work. `profile.update` is seeded and unused |
| Background worker | Not started | `cmd/worker` prints `Worker starts` and exits |
| 3D builder features | Partial | Editor/canvas/tools schema in migrations `00006`–`00008` only. No module, route, GraphQL type, or permission yet |
| Tests | Partial | Route listing and a password-hash smoke test. No service, repository, or HTTP tests |
| CI, README, API container | Not started | |

## Stack

- Go module `github.com/ladev707/3dbuilder-backend` (Go 1.26)
- HTTP: Gin
- GraphQL: gqlgen (`make graphql` regenerates `internal/graph/generated`)
- Database: Postgres via pgx. Migrations: Goose (`cmd/migrator`)
- Auth: HS256 JWT (`golang-jwt`), bcrypt passwords, refresh sessions in `auth_sessions`
- Logging: `slog` JSON (`pkg/logger`, `LOG_LEVEL`)
- Live reload config: `.air.toml` (builds `cmd/api` only)

Layout: `cmd/` is process entrypoints, `internal/modules/<name>/{models,repository,service,handlers,middleware,actions}` is the domain, `internal/graph` is the GraphQL adapter, `internal/api` mounts routes.

## Running locally

1. Copy `.env.example` to `.env`. `DB_URL` is required. `AUTH_JWT_SECRET` must be at least 32 characters.
2. `docker compose up -d` starts Postgres 18 on port 5432. Database name, user, and password come from `DB_NAME`, `DB_USER`, `DB_PASSWORD`.
3. `make migrate-up` applies `migrations/`.
4. `go run ./cmd/bootstrap` creates the first back-office account from `BOOTSTRAP_*` (default gate `user`, role `admin`) and a customer (`customer@example.com`, username `customer`, role `customer`, same password) unless `BOOTSTRAP_GATE=customer`. `BOOTSTRAP_CUSTOMER_*` overrides the customer. An email that already exists on that gate is skipped.
5. `go run ./cmd/api` listens on `APP_PORT` (default `8080`).
6. `make routes` lists registered routes without a database.

`ENVIRONMENT=production` turns off the GraphQL Playground and schema introspection. Any other value (default `local`) leaves them on.

Other Make targets: `migrate-down`, `migrate-status`, `migrate-create name=...`, `debug` (Delve on `:2345`).

## Two gates

Every account is either a **user** (back office, table `users`) or a **customer** (storefront, table `customers`). Gates do not share tokens.

| | User gate | Customer gate |
| --- | --- | --- |
| Login | `POST /api/v1/auth/user/login` | `POST /api/v1/auth/customer/login` |
| Body | `{ "email", "password" }` | same |
| Refresh | `POST /api/v1/auth/user/refresh` | `POST /api/v1/auth/customer/refresh` |
| Logout | `POST /api/v1/auth/user/logout` (access token required) | same under `/auth/customer` |
| Current account | `GET /api/v1/auth/user/me` | `GET /api/v1/auth/customer/me` (needs `profile.read`) |
| GraphQL | Back-office fields | Storefront fields only (`storefront.graphqls`) |

Login returns `{ tokens, principal }`. `tokens` has `access_token`, `refresh_token`, `token_type` (`Bearer`), `expires_in`, `expires_at`. Send `Authorization: Bearer <access_token>` on protected routes.

Access tokens carry `gate`, `roles`, and `permissions`. Permission checks read the token, not the database, so a role change applies only after the next login or refresh. Access tokens stay valid until they expire even after logout or session revoke. Default lifetimes: access 15 minutes (`AUTH_ACCESS_TOKEN_MINUTES`), refresh 720 hours (`AUTH_REFRESH_TOKEN_HOURS`).

Inactive accounts cannot log in (403). Unknown email and wrong password both return 401 `invalid credentials`.

## Permissions seeded by migrations

User gate:

| Permission | Granted to `admin` by default | Used by |
| --- | --- | --- |
| `users.read` | yes | GraphQL `users`, `user`, `me` |
| `users.create` | yes | GraphQL `createUser` |
| `users.update` | yes | GraphQL `updateUser` |
| `users.delete` | yes | GraphQL `deleteUser` |
| `customers.read` | yes | GraphQL `customers`, `customer` |
| `customers.create` | yes | GraphQL `createCustomer` |
| `customers.update` | yes | GraphQL `updateCustomer` |
| `customers.delete` | yes | GraphQL `deleteCustomer` |
| `roles.manage` | yes | All `/api/v1/rbac/:gate` routes |

Customer gate:

| Permission | Granted to `customer` by default | Used by |
| --- | --- | --- |
| `profile.read` | yes | `GET /api/v1/auth/customer/me` |
| `profile.update` | yes | nothing yet |
| `workspaces.own.read` | yes | GraphQL `myWorkspaces`, `myWorkspace` |
| `workspaces.own.create` | yes | GraphQL `createMyWorkspace` |
| `workspaces.own.update` | yes | GraphQL `updateMyWorkspace` |
| `workspaces.own.delete` | yes | GraphQL `deleteMyWorkspace` |

The `member` user role is inserted with **no** permissions. Only `admin` (user gate) and `customer` (customer gate) receive the seeded grants.

## What is complete

### Platform

- API process loads `.env`, connects a pgx pool, serves Gin, and shuts down on interrupt (10s timeout).
- `GET /health` returns `200` without auth.
- Config fails fast when `DB_URL` is missing or `AUTH_JWT_SECRET` is shorter than 32 characters.
- Migrations `00001`–`00005`: `users`, `customers`, RBAC tables, `auth_sessions`, CRUD permissions. Soft-delete unique indexes allow a username or email to be reused after delete. Migrations `00006`–`00008` (editor, canvas, tools) apply and roll back cleanly — see [Editor, Canvas, and tools](#editor-canvas-and-tools).
- `cmd/console routes:show` prints method, path, and handler.

### Authentication and sessions

- Login checks bcrypt, rejects inactive accounts, loads roles and permissions, issues an access token plus a refresh token.
- Refresh tokens are stored as SHA-256 hashes. Refresh rotates the session in one transaction (old row revoked, new row inserted). Reuse of a revoked refresh token fails.
- Logout revokes that session.
- `GET /me` reloads the principal from the database (roles and permissions are fresh; the access token is not).
- Password rules for account creation (GraphQL and bootstrap): 8–72 bytes, at least one uppercase letter, one lowercase letter, one digit, one special character. Username 3–80 characters. Email must be a bare address, stored lowercased.
- REST login accepts any password of 8–128 characters. It does not re-check the complexity rules.

### RBAC HTTP API

All of these require a **user** access token with `roles.manage`. `:gate` is `user` or `customer`.

- `GET /api/v1/rbac/:gate/roles`
- `POST /api/v1/rbac/:gate/roles` — body `{ "name", "description" }`
- `GET /api/v1/rbac/:gate/permissions`
- `PUT` and `DELETE /api/v1/rbac/:gate/roles/:role_id/permissions/:permission_id`
- `PUT` and `DELETE /api/v1/rbac/:gate/principals/:principal_id/roles/:role_id`

Assigning a role or permission from the wrong gate returns 400. There is no endpoint to create or delete permissions; those come from migrations.

### GraphQL (both gates)

`POST` and `GET /api/v1/graphql`. Playground (non-production): `GET /api/v1/graphql/playground`. The playground page is public; queries still need an access token (set it in the Playground headers).

The route accepts tokens from either gate. `@hasPermission(permission, gate)` checks both the token's gate (default `"user"`) and the permission, because permission names are only unique within a gate. A token from the wrong gate gets `FORBIDDEN` on that field.

Storefront operations (`storefront.graphqls`, customer gate), always scoped to the caller:

- `viewer` — the signed-in customer. Requires `profile.read`.
- `myWorkspaces(search, limit, offset)`, `myWorkspace(id)` — active workspaces owned by the caller.
- `createMyWorkspace`, `updateMyWorkspace`, `deleteMyWorkspace` — the owner comes from the token. Another customer's workspace returns `NOT_FOUND`.

Back-office operations (user gate):

- `users(filter, limit, offset)`, `user(id)`, `me` — list is newest first, default limit 20, max 100. Search matches username or email, case-insensitive. Missing `user` returns null. `me` loads the signed-in user and requires `users.read`.
- `createUser`, `updateUser`, `deleteUser` — `createUser` assigns the `member` role. Partial updates; password change or deactivation revokes that user's sessions. You cannot deactivate or delete your own account. Delete is a soft delete.
- `customers`, `customer`, `createCustomer`, `updateCustomer`, `deleteCustomer` — same rules. `createCustomer` assigns the `customer` role in the same transaction, so the new account can log in.

Client-facing GraphQL errors use `extensions.code`: `BAD_USER_INPUT`, `NOT_FOUND`, `CONFLICT`, `UNAUTHENTICATED`, `FORBIDDEN`. Anything else is logged and returned as `internal server error`. Query complexity is capped at 200.

### Customer accounts

Repository, service, and GraphQL CRUD are in place. Soft delete revokes customer sessions. A missing default `customer` role fails the create (the migration must be applied).

## What is not complete

### New users have the `member` role only

`createUser` assigns `member` in the same transaction as the insert. That role is seeded with no permissions, so the account can log in and then cannot call GraphQL until an admin assigns a role through `/rbac/user/...`. Bootstrap is the path that creates an account and assigns `admin`.

### Customer self-service

- `profile.update` is seeded and granted, and no route or mutation uses it. Customers cannot change their own username, email, or password.
- `internal/modules/customer/handlers` is an empty `Handler` type. Customer HTTP lives in the auth module (`/me` only).
- `internal/modules/customer/middleware` and `internal/modules/user/middleware` are empty packages.

### Worker and product domain

- `cmd/worker` is a stub.
- `scripts/` is empty.
- No modules for projects, 3D assets, uploads, builds, quotes, or orders. The editor/canvas/tools tables from `00006`–`00008` likewise have no module yet.
- `UserConfig` and `CustomerConfig` in `internal/config` are unused types.

### Tests and delivery

- `internal/api/routes_test.go` checks route sorting and that a few paths are registered. It does not call handlers.
- `password_action_test.go` hashes the string `password` and checks the hash is non-empty. It does not cover validation rules.
- No tests for services, repositories, auth, or GraphQL.
- No CI config, no Dockerfile for the API, no README.
- Docker Compose healthcheck for Postgres is commented out, so nothing waits until the database accepts connections.

## Inconsistencies

- **Login is REST only.** `POST /api/v1/auth/{user|customer}/login` takes email and password and returns an access token and a refresh token. GraphQL does not issue tokens. `me` reads the signed-in user and still requires `users.read`.
- **`User.deletedAt` is always null.** The GraphQL `User` type and the Go struct include `deletedAt`, but queries select only non-deleted rows and do not scan `deleted_at`. Deleted users are omitted entirely.
- **Permission changes lag.** They are copied into the access token at login. Documented in migration `00005`. Callers must log in again or refresh.
- **Logout does not kill the access token.** Only the refresh session is revoked. The access token works until `AUTH_ACCESS_TOKEN_MINUTES`.
- **`RequireGate` prints `RequireGate` on every request** that builds the middleware (`internal/modules/auth/middleware/auth_middleware.go`). That is debug output, not a feature.
- **`.env.example` sets `AUTH_JWT_SECRET` twice.** The second line overrides the first when the file is parsed by tools that use the last value. `APP_KEY` is unused.
- **`member` has no permissions**, so assigning it does not grant access to GraphQL or RBAC.

## Editor, Canvas, and tools

**Partial — schema only.** Migrations `00006`–`00008` add the first 3D builder tables and apply, roll back, and re-apply cleanly (verified with Goose against a test database). There is still no Go code behind them: no `internal/modules/editor` (or canvas/tools) package, model, repository, service, or handler, no REST route, no GraphQL type or operation, and no seeded permission. Nothing can create or read an editor through the API.

| Migration | Table | Schema |
| --- | --- | --- |
| `00006_create_editor_table.sql` | `editor` | `id` UUID PK, default `gen_random_uuid()`. `user_id` UUID NOT NULL, FK to `users(id)` `ON DELETE CASCADE`, indexed by `editor_user_idx` — an editor is owned by a back-office user; customers cannot own one. `editor_type` VARCHAR(255), nullable. `settings` JSONB, nullable. `created_at`/`updated_at` TIMESTAMPTZ NOT NULL, default `NOW()`; `deleted_at` TIMESTAMPTZ, nullable (soft delete) |
| `00007_create_editor_canvas_table.sql` | `editor_canvas` | `id` UUID PK, default `gen_random_uuid()`. `editor_id` UUID NOT NULL, FK to `editor(id)` `ON DELETE CASCADE`, indexed by `editor_canvas_editor_idx`. `canvas_type` VARCHAR(255), nullable. `settings` JSONB, nullable. `is_private` BOOLEAN NOT NULL, default `TRUE`. `signed_url` TEXT, nullable (widened from VARCHAR(255); real signed URLs exceed 255 characters). Same timestamps and soft delete as `editor` |
| `00008_create_editor_tools_table.sql` | `editor_tools` | `id` UUID PK, default `gen_random_uuid()`. `editor_id` UUID NOT NULL, FK to `editor(id)` `ON DELETE CASCADE`, indexed by `editor_tools_editor_idx`. `name` and `tool_type` VARCHAR(255), both nullable. `tools_position` INT NOT NULL, with partial unique index `editor_tools_position_unique` on `(editor_id, tools_position) WHERE deleted_at IS NULL`. `properties` JSONB, nullable. Same timestamps and soft delete as `editor` |

Relationships:

- One user can have many editors, and one editor can have many canvases and many tools. Deleting a user cascades to its editors, and deleting an editor cascades to its canvases and tools (matching the `ON DELETE CASCADE` convention in `00003`).
- Tool ordering is enforced per editor for live rows: `tools_position` cannot be NULL or duplicated within an editor, but a soft-deleted tool frees its position for reuse.
- All three tables now have `created_at`/`updated_at`/`deleted_at`.

Still outstanding (application code, not schema): `signed_url` is just a stored column — no code generates, signs, expires, or refreshes it, and nothing reads `is_private`. Both wait on the editor module.

## Suggested order of work

1. Add customer self-update for `profile.update` if storefront accounts should edit themselves.
2. Add service-level tests for auth, user, and customer rules before new product modules.
3. Build the editor module (model, repository, service, route or GraphQL, and a seeded permission) on top of migrations `00006`–`00008`, including generating/expiring `signed_url` and enforcing `is_private`.
4. Start the rest of the 3D builder domain only after the account flows above behave the same way on every route.
