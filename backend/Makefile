-include .env
export

GOOSE_VERSION := v3.30.2

.PHONY: run seed test test-integration migrate

run:
	go run ./cmd/rowferry

seed:
	go run ./cmd/seed

test:
	go test ./...

test-integration:
	go test -tags integration ./...

migrate:
	go run github.com/pressly/goose/v3/cmd/goose@$(GOOSE_VERSION) -dir internal/platform/database/migrations postgres "$(DATABASE_URL)" up
