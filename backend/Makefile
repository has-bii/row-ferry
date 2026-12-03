-include .env
export

.PHONY: run test migrate sqlc db-up db-down

run:
	go run ./cmd/rowferry

test:
	go test ./...

migrate:
	go run ./cmd/rowferry migrate

sqlc:
	go run github.com/sqlc-dev/sqlc/cmd/sqlc@latest generate

db-up:
	docker compose up -d --wait

db-down:
	docker compose down
