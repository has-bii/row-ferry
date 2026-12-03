# RowFerry backend

The backend is RowFerry's HTTP API, built with Go and Gin. Its only endpoint is `GET /api/health`, which reports that the API is running. It does not check database connectivity, and the backend does not yet schedule or execute Transfers.

## Local development

Use the Go version declared in [`go.mod`](go.mod). From `backend/`, run:

```sh
go run ./cmd/rowferry
```

The API listens on `127.0.0.1:8080`. From another terminal, check that it is running:

```sh
curl --fail http://127.0.0.1:8080/api/health
```

Expected response: `{"status":"ok"}`.

To run the backend tests from `backend/`:

```sh
go test ./...
```

See the [frontend README](../frontend/README.md) to run the web app against the API.
