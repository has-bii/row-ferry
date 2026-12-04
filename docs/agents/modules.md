# Modules

Each domain area is one flat Go package under `backend/internal/module/<name>`. The `user` module is the reference implementation.

## Files

- `<name>.go`: domain types, sentinel errors, `*ValidationError`, and the `Store` and `Service` interfaces.
- `store.go`: database access through sqlc. Translates driver errors into sentinels. No business rules.
- `service.go`: business rules. Returns domain values and sentinels; never imports `httpx`.
- `dto.go`: request and response types, `Validate()` on each request, and domain-to-response mappers.
- `handler.go`: HTTP handlers, `toAppErr`, and `RegisterRoutes`.

## Layer rules

- **Handler**: parse the request, call the request's `Validate()` for shape (required fields, formats, enums), call the Service, and write through `response` (see `http-responses.md`). Every request goes through the Service, even plain reads.
- **Service**: decides business rules that need domain knowledge (uniqueness, policies, invariants). Rule failures with field-level messages return `*ValidationError`; others return sentinels. ADR 0003 explains why the Service stays free of HTTP.
- **Store**: one method per database operation. Returns `ErrNotFound`-style sentinels, never `pgx` errors.
- **DTOs**: domain types carry no JSON tags. Everything on the wire goes through a response type, so new domain fields stay private until exposed on purpose.

## Error mapping

Each module has one `toAppErr(err error) error` in `handler.go`. It maps every sentinel to an `*apperr.Error`, maps `*ValidationError` to `apperr.Validation`, and passes anything else through unchanged so `response.Error` reports it as a 500.

## Auth

Auth middleware lives in `internal/platform/httpx/middleware`: `RequireAuth(Authenticator)` stores a `Principal` on the request context, `RequireAdmin()` rejects non-Admins, `PrincipalFrom(c)` reads it. `RegisterRoutes(r, auth Authenticator)` applies the guards each route needs; modules never import `auth`.

## Tests

- Store: integration tests against a real database (`//go:build integration`, `dbtest.New`).
- Service: unit tests over a fake `Store`.
- Handler: `httptest` over a fake `Service`, asserting status, `Content-Type`, and the exact JSON body.
