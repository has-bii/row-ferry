# RowFerry

RowFerry is a database integration app for moving records between tables on a schedule and transforming column values along the way. The first planned integration is PostgreSQL to PostgreSQL, with upsert and append write modes. The current scaffold does not connect to databases or run transfers.

## Run the backend

From `backend/`, with the Go version declared in `backend/go.mod`:

```sh
go run .
```

In another terminal, check the Gin API:

```sh
curl --fail http://127.0.0.1:8080/api/health
```

Expected response: `{"status":"ok"}`. This checks that the API is running, not that a database is reachable. From `backend/`, run `go test ./...` to test the API.

## Run the frontend

With the backend running, use Bun from `frontend/`:

```sh
bun install --frozen-lockfile
bun run dev
```

Open http://localhost:3000 to see the API health status. The frontend uses file-based TanStack Router, Biome, and Tailwind CSS v4. See [the frontend README](frontend/README.md) for checks and build instructions.
