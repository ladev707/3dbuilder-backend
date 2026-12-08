# Learning note: .PHONY marks targets that are command names, not files.
# Without it, a file named "routes" in this folder would stop `make routes`
# from running.
.PHONY: debug routes graphql migrate-up migrate-down migrate-status migrate-create boot local-login

# Boot creates user admin@example.com (role admin) and customer customer@example.com (role customer).
boot:
	go run ./cmd/bootstrap

# Usage: make local-login password=YourBootstrapPassword
local-login:
	@test -n "$(password)" || (echo "usage: make local-login password=YourBootstrapPassword" && exit 1)
	curl -s -X POST http://localhost:8080/api/v1/auth/user/login \
		-H 'Content-Type: application/json' \
		-d '{"email":"admin@example.com","password":"$(password)"}'

debug:
	dlv debug --headless --listen=:2345 --api-version=2 --accept-multiclient --log ./cmd/api

routes:
	go run ./cmd/console routes:show

# Regenerates internal/graph/generated after editing internal/graph/schema/*.graphqls.
graphql:
	go tool gqlgen generate

migrate-up:
	go run ./cmd/migrator up

migrate-down:
	go run ./cmd/migrator down

migrate-status:
	go run ./cmd/migrator status

# Usage: make migrate-create name=add_products
migrate-create:
	@test -n "$(name)" || (echo "usage: make migrate-create name=create_users_table" && exit 1)
	goose -dir migrations -s create $(name) sql
