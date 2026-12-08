# 3D Builder Backend

## 1. Start the API

From the repo root:

```bash
cp .env.example .env
```

In `.env`, set `BOOTSTRAP_PASSWORD` to a password with 8–72 characters, including one uppercase letter, one lowercase letter, one digit, and one special character. `AUTH_JWT_SECRET` must be at least 32 characters. The example file sets that variable twice; the second line is the one that is used.

```bash
docker compose up -d
make migrate-up
make boot
go run ./cmd/api
```

The server listens on `APP_PORT` (default `8080`). Check it with `GET http://localhost:8080/health`. Leave `ENVIRONMENT` as `local`. `ENVIRONMENT=production` turns the Playground and schema introspection off.

`go run ./cmd/bootstrap` creates the first back-office account from `BOOTSTRAP_*` and, unless `BOOTSTRAP_GATE=customer`, a storefront customer. The back-office defaults are gate `user`, role `admin`, email `admin@example.com`. That role has every GraphQL permission (`users.*`, `customers.*`). The customer defaults are email `customer@example.com`, username `customer`, role `customer`, and the same password (`BOOTSTRAP_CUSTOMER_*` overrides them). An email that already exists on that gate is left unchanged.

## 2. Get an access token

GraphQL login is not implemented (it panics), and the GraphQL route itself requires an existing user token. Use REST:

```bash
curl -s -X POST http://localhost:8080/api/v1/auth/user/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"admin@example.com","password":"YOUR_BOOTSTRAP_PASSWORD"}'
```

Copy `tokens.access_token` from the response. It expires in 15 minutes (`AUTH_ACCESS_TOKEN_MINUTES`). A customer token can only call the storefront fields (`viewer`, `myWorkspaces`, and the `*MyWorkspace` mutations); back-office fields return `FORBIDDEN`.

The bootstrapped customer logs in on the customer gate with the same password:

```bash
curl -s -X POST http://localhost:8080/api/v1/auth/customer/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"customer@example.com","password":"YOUR_BOOTSTRAP_PASSWORD"}'
```

## 3. Call GraphQL

Playground: open [http://localhost:8080/api/v1/graphql/playground](http://localhost:8080/api/v1/graphql/playground). The page is public. Under HTTP headers, set:

```json
{
  "Authorization": "Bearer PASTE_ACCESS_TOKEN"
}
```

A first query to confirm the token and `users.read`:

```graphql
query {
  users {
    totalCount
    items { id username email isActive }
  }
}
```

Create a customer (this assigns the customer role, so they can log in on the customer gate):

```graphql
mutation {
  createCustomer(input: {
    username: "ada"
    email: "ada@example.com"
    password: "Password1!"
  }) {
    id
    email
  }
}
```
