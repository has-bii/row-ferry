# RowFerry backend

The backend is RowFerry's HTTP API, built with Go and Gin, backed by RowFerry's own PostgreSQL. `GET /api/health` returns `{"status":"ok"}` when the database is reachable and `503` with the uniform error body when it is not. The backend does not yet schedule or execute Transfers.

## Local development

Use the Go version declared in [`go.mod`](go.mod). Docker is needed for the dev database and integration tests. From `backend/`:

```sh
cp .env.example .env          # then set ENCRYPTION_KEY (openssl rand -base64 32)
make db-up                    # start PostgreSQL only (compose.yaml)
make migrate                  # apply database migrations with goose
make run                      # serve on 127.0.0.1:8080
curl --fail http://127.0.0.1:8080/api/health
```

The app itself runs natively; compose runs only PostgreSQL. `make db-down` stops it (data persists in the `pgdata` volume).

## Make targets

| Target | What it does |
| --- | --- |
| `make run` | Run the API (run `make migrate` first) |
| `make test` | Run all tests |
| `make migrate` | Apply pending migrations with the goose CLI |
| `make sqlc` | Generate type-safe queries with sqlc |
| `make generate` | Alias for `make sqlc` |

## Migrations and queries

Migrations are goose SQL files in `internal/platform/database/migrations/`, applied with `make migrate`. The binary never migrates the database itself, so run `make migrate` before `make run` or `rowferry user create`. sqlc (`sqlc.yaml`, pgx/v5 driver) reads them as the schema and generates code from queries in `internal/platform/database/queries/`.

## Tests

`go test ./...` runs everything. Integration tests use `testutil.StartPostgres`, which starts PostgreSQL with testcontainers-go, and `testutil.FreshDatabase`, which applies the migrations to each new database; they skip when Docker is unavailable.

See the [frontend README](../frontend/README.md) to run the web app against the API.
