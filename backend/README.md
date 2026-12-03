# RowFerry backend

The backend is RowFerry's HTTP API, built with Go and Gin, backed by RowFerry's own PostgreSQL. `GET /api/health` returns `{"status":"ok"}` when the database is reachable and `503` with the uniform error body when it is not. The backend does not yet schedule or execute Transfers.

## Local development

Use the Go version declared in [`go.mod`](go.mod). Docker is needed for the dev database and integration tests. From `backend/`:

```sh
cp .env.example .env          # then set ENCRYPTION_KEY (openssl rand -base64 32)
docker compose up -d --wait   # start PostgreSQL only (compose.yaml)
make migrate                  # apply database migrations with goose
make run                      # serve on 127.0.0.1:8080
curl --fail http://127.0.0.1:8080/api/health
```

The app itself runs natively; compose runs only PostgreSQL, matching the `DATABASE_URL` in `.env.example`. Any other reachable PostgreSQL works if `DATABASE_URL` points at it. `docker compose down` stops the database; data persists in the `pgdata` volume, and `docker compose down -v` wipes it.

## Make targets

| Target | What it does |
| --- | --- |
| `make run` | Run the API (run `make migrate` first) |
| `make test` | Run unit tests (`go test ./...`) |
| `make test-integration` | Run unit and integration tests (`-tags integration`; needs Docker) |
| `make migrate` | Apply pending migrations with the goose CLI |
| `make seed` | Create the first Admin from the `SEED_USER_*` env vars (run `make migrate` first) |

## Migrations

Migrations are goose SQL files in `internal/platform/database/migrations/`, applied with `make migrate`. The binary never migrates the database itself, so run `make migrate` before `make run` or `make seed`. `make seed` creates the first Admin from `SEED_USER_EMAIL`, `SEED_USER_PASSWORD` and optional `SEED_USER_NAME`; re-running it changes nothing.

## Tests

`make test` runs the unit tests; `make test-integration` also runs the tests behind the `integration` build tag. Integration tests need `TEST_DATABASE_URL` pointing at a PostgreSQL server whose role can create databases; `testutil.FreshDatabase` creates a database per test there, applies the migrations, and drops it when the test ends. Tests fail when `TEST_DATABASE_URL` is unset. `docker compose up -d` creates `rowferry_test` on a new volume (needs Docker Compose v2.23+). If your `pgdata` volume already exists, create it once with `docker compose exec postgres createdb -U rowferry rowferry_test`.

See the [frontend README](../frontend/README.md) to run the web app against the API.
