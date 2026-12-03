-include .env
export

SQLC_VERSION := v1.30.0
GOOSE_VERSION := v3.30.2

.PHONY: run test migrate sqlc generate db-up db-down

run:
	go run ./cmd/rowferry

test:
	go test ./...

migrate:
	go run github.com/pressly/goose/v3/cmd/goose@$(GOOSE_VERSION) -dir internal/platform/database/migrations postgres "$(DATABASE_URL)" up

sqlc:
	go run github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION) generate

generate: sqlc

db-up:
	docker compose up -d --wait

db-down:
	docker compose down
