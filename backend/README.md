# RowFerry backend

The backend is RowFerry's HTTP API, built with Go and Gin, backed by RowFerry's own PostgreSQL. `GET /api/health` returns `{"data":{"status":"ok"}}`; `GET /api/health/database` returns the same when the database answers within 2 seconds, otherwise 503 `database_unavailable`. The backend does not yet schedule or execute Transfers.

## Local development

Use the Go version declared in [`go.mod`](go.mod). Docker is needed for the dev database. From `backend/`:

```sh
cp .env.example .env          # then set ENCRYPTION_KEY (openssl rand -base64 32)
docker compose up -d --wait   # start PostgreSQL only (compose.yaml)
make migrate                  # apply migrations
make run                      # serve on 127.0.0.1:8080
curl --fail http://127.0.0.1:8080/api/health
```

The app itself runs natively; compose runs only PostgreSQL, matching the `DATABASE_URL` in `.env.example`. Any other reachable PostgreSQL works if `DATABASE_URL` points at it. `docker compose down` stops the database; data persists in the `pgdata` volume, and `docker compose down -v` wipes it.

## Make targets

| Target | What it does |
| --- | --- |
| `make run` | Run the API |
| `make test` | Run tests (`go test ./...`) |
| `make test-integration` | Run tests including integration tests against `TEST_DATABASE_URL` |
| `make migrate` | Apply migrations to `DATABASE_URL` (never run at startup) |
| `make new-migration name=<name>` | Create the next sequential empty migration |
| `make generate` | Regenerate sqlc models and queries |

See the [frontend README](../frontend/README.md) to run the web app against the API.
