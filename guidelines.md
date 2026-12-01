# 3D Builder backend — current state

Snapshot of this repository. The running product is an identity API: two login gates, JWT sessions, role-based permissions, and account CRUD. There is no 3D builder domain yet (no projects, models, scenes, files, or orders).

Status labels used below:

- **Complete** — wired end to end (schema or route, service, repository, migration) and usable.
- **Partial** — code exists, but a piece is stubbed, unreachable, or inconsistent with the rest.
- **Not started** — empty package, print-only command, or no code at all.

## Snapshot

| Area | Status | Notes |
| --- | --- | --- |
| HTTP server, config, graceful shutdown | Complete | `cmd/api`, `internal/api`, `internal/config` |
| Postgres + Goose migrations | Complete | Five migrations, embedded in the binary |
| Local database (Docker) | Partial | Postgres only. API is not containerized. Healthcheck is commented out |
| Auth: login, refresh, logout, me | Complete | REST, both gates. Refresh tokens are rotated and stored hashed |
| RBAC (roles, permissions, assignments) | Complete | REST under `/api/v1/rbac/:gate`, user gate, `roles.manage` |
| Bootstrap first account | Complete | `cmd/bootstrap` |
| User CRUD | Partial | Real implementation is GraphQL. REST `/api/v1/users` returns fake data. New users get no role |
| Customer CRUD | Complete | GraphQL only, for back-office users. Create assigns the `customer` role |
| GraphQL platform | Partial | Playground, `@hasPermission`, error codes, complexity limit. `login` and `me` panic |
| Customer self-service | Partial | Login and `GET /auth/customer/me` work. `profile.update` is seeded and unused |
| Background worker | Not started | `cmd/worker` prints `Worker starts` and exits |
| 3D builder features | Not started | No module beyond user, customer, and auth |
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
4. `go run ./cmd/bootstrap` creates the first account from `BOOTSTRAP_*`. Default gate is `user`, default role is `admin`. For a customer account set `BOOTSTRAP_GATE=customer` (default role `customer`).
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
| GraphQL | Allowed | Rejected with 403 |

Login returns `{ tokens, principal }`. `tokens` has `access_token`, `refresh_token`, `token_type` (`Bearer`), `expires_in`, `expires_at`. Send `Authorization: Bearer <access_token>` on protected routes.

Access tokens carry `gate`, `roles`, and `permissions`. Permission checks read the token, not the database, so a role change applies only after the next login or refresh. Access tokens stay valid until they expire even after logout or session revoke. Default lifetimes: access 15 minutes (`AUTH_ACCESS_TOKEN_MINUTES`), refresh 720 hours (`AUTH_REFRESH_TOKEN_HOURS`).

Inactive accounts cannot log in (403). Unknown email and wrong password both return 401 `invalid credentials`.

## Permissions seeded by migrations

User gate:

| Permission | Granted to `admin` by default | Used by |
| --- | --- | --- |
| `users.read` | yes | GraphQL `users`, `user`, `me` |
| `users.create` | yes | GraphQL `createUser`; REST `POST /users` (stub) |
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

The `member` user role is inserted with **no** permissions. Only `admin` (user gate) and `customer` (customer gate) receive the seeded grants.

## What is complete

### Platform

- API process loads `.env`, connects a pgx pool, serves Gin, and shuts down on interrupt (10s timeout).
- `GET /health` returns `200` without auth.
- Config fails fast when `DB_URL` is missing or `AUTH_JWT_SECRET` is shorter than 32 characters.
- Migrations `00001`–`00005`: `users`, `customers`, RBAC tables, `auth_sessions`, CRUD permissions. Soft-delete unique indexes allow a username or email to be reused after delete.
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

### GraphQL (user gate only)

`POST` and `GET /api/v1/graphql`. Playground (non-production): `GET /api/v1/graphql/playground`. The playground page is public; queries still need a user access token (set it in the Playground headers).

Implemented operations, each guarded by `@hasPermission`:

- `users(filter, limit, offset)`, `user(id)` — list is newest first, default limit 20, max 100. Search matches username or email, case-insensitive. Missing `user` returns null.
- `createUser`, `updateUser`, `deleteUser` — partial updates; password change or deactivation revokes that user's sessions. You cannot deactivate or delete your own account. Delete is a soft delete.
- `customers`, `customer`, `createCustomer`, `updateCustomer`, `deleteCustomer` — same rules. `createCustomer` assigns the `customer` role in the same transaction, so the new account can log in.

Client-facing GraphQL errors use `extensions.code`: `BAD_USER_INPUT`, `NOT_FOUND`, `CONFLICT`, `UNAUTHENTICATED`, `FORBIDDEN`. Anything else is logged and returned as `internal server error`. Query complexity is capped at 200.

### Customer accounts

Repository, service, and GraphQL CRUD are in place. Soft delete revokes customer sessions. A missing default `customer` role fails the create (the migration must be applied).

## What is not complete

### GraphQL stubs that panic

In `internal/graph/resolver/user.resolvers.go`:

- `login` — panics `not implemented`. The schema takes `username` and `password` and returns `{ user, token }`. The real login is REST and uses **email**, and it is the one that issues tokens. The GraphQL route also sits behind `Authenticate` and `RequireGate(user)`, so an anonymous client cannot call this mutation even after it is implemented.
- `me` — panics `not implemented`. `GET /api/v1/auth/user/me` is the working equivalent. The GraphQL field also requires `users.read`, so a user without that permission could not call it.

### REST user routes are placeholders

`internal/api/v1/users.go` does not call the user service:

- `GET /api/v1/users` returns `{ "users": [] }`
- `POST /api/v1/users` returns `{ "status": "created" }` and writes nothing
- `getUser` exists and is not registered

Use GraphQL for real user CRUD.

### Users created in GraphQL have no role

`createUser` inserts the row and stops. Unlike customers, it does not assign `admin` or `member`. The account can log in and will have an empty `roles` and `permissions` list until someone assigns a role through `/rbac/user/...`. Bootstrap is the path that both creates the account and assigns a role.

### Customer self-service

- `profile.update` is seeded and granted, and no route or mutation uses it. Customers cannot change their own username, email, or password.
- `internal/modules/customer/handlers` is an empty `Handler` type. Customer HTTP lives in the auth module (`/me` only).
- `internal/modules/customer/middleware` and `internal/modules/user/middleware` are empty packages.

### Worker and product domain

- `cmd/worker` is a stub.
- `scripts/` is empty.
- No modules for projects, 3D assets, uploads, builds, quotes, or orders.
- `UserConfig` and `CustomerConfig` in `internal/config` are unused types.

### Tests and delivery

- `internal/api/routes_test.go` checks route sorting and that a few paths are registered. It does not call handlers.
- `password_action_test.go` hashes the string `password` and checks the hash is non-empty. It does not cover validation rules.
- No tests for services, repositories, auth, or GraphQL.
- No CI config, no Dockerfile for the API, no README.
- Docker Compose healthcheck for Postgres is commented out, so nothing waits until the database accepts connections.

## Inconsistencies

- **Two login shapes.** REST login is email + password and returns an access token and a refresh token. GraphQL `login` is declared as username + password and a single `token`, and it is unimplemented. Keep REST as the login API unless the GraphQL mutation is redesigned to match (and moved off the authenticated route group).
- **`User.deletedAt` is always null.** The GraphQL `User` type and the Go struct include `deletedAt`, but queries select only non-deleted rows and do not scan `deleted_at`. Deleted users are omitted entirely.
- **Permission changes lag.** They are copied into the access token at login. Documented in migration `00005`. Callers must log in again or refresh.
- **Logout does not kill the access token.** Only the refresh session is revoked. The access token works until `AUTH_ACCESS_TOKEN_MINUTES`.
- **`RequireGate` prints `RequireGate` on every request** that builds the middleware (`internal/modules/auth/middleware/auth_middleware.go`). That is debug output, not a feature.
- **`.env.example` sets `AUTH_JWT_SECRET` twice.** The second line overrides the first when the file is parsed by tools that use the last value. `APP_KEY` is unused.
- **`member` has no permissions**, so assigning it does not grant access to GraphQL or RBAC.

## Suggested order of work

1. Remove or hide the panicking GraphQL `login` and `me` fields, or implement `me` against the user service and drop `login` from the authenticated schema.
2. Assign a default role in `createUser` (or require a role in the input) so new back-office accounts are usable.
3. Delete the stub REST user handlers, or point them at `userservice`.
4. Add customer self-update for `profile.update` if storefront accounts should edit themselves.
5. Add service-level tests for auth, user, and customer rules before new product modules.
6. Start the 3D builder domain only after the account flows above behave the same way on every route.
