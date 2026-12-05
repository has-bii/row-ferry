-include .env
export

MIGRATIONS_DIR := internal/platform/database/migrations

.PHONY: run test test-integration migrate new-migration generate seed

run:
	go run ./cmd/rowferry

test:
	go test ./...

test-integration:
	@test -n "$(TEST_DATABASE_URL)" || { echo "TEST_DATABASE_URL is required"; exit 1; }
	go test -tags integration -count=1 ./...

migrate:
	@test -n "$(DATABASE_URL)" || { echo "DATABASE_URL is required"; exit 1; }
	go tool goose -dir $(MIGRATIONS_DIR) postgres "$(DATABASE_URL)" up

new-migration:
	@test -n "$(name)" || { echo "usage: make new-migration name=<name>"; exit 1; }
	go tool goose -dir $(MIGRATIONS_DIR) -s create $(name) sql

generate:
	go tool sqlc generate

seed:
	go run ./cmd/seed
