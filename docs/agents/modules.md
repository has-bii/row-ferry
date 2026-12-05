# Modules

Each domain area is one flat Go package under `backend/internal/module/<name>`. The `user` module is the reference implementation.

## Files

- `<name>.go`: domain types, sentinel errors, `*ValidationError`, and the `Store` and `Service` interfaces.
- `store.go`: database access through sqlc. Translates driver errors into sentinels. No business rules.
- `service.go`: business rules. Returns domain values and sentinels; never imports `httpx`.
- `dto.go`: request and response types, `Validate()` on each request, and domain-to-response mappers.
- `handler.go`: HTTP handlers, `toAppErr`, and `RegisterRoutes`.

Wire each module's Store, Service, and Handler in `app.Build` (`backend/internal/app/wire.go`).

## Layer rules

- **Handler**: parse the request, call the request's `Validate()` for input rules (required fields, formats, lengths, enums), call the Service, and write through `response` (see `http-responses.md`). Every request goes through the Service, even plain reads, except in routes-only modules (see below).
- **Service**: decides business rules that need domain knowledge (uniqueness, policies, invariants). Rule failures with field-level messages return `*ValidationError`; others return sentinels. ADR 0003 explains why the Service stays free of HTTP.
- **Store**: one method per database operation. Returns `ErrNotFound`-style sentinels, never `pgx` errors.
- **DTOs**: domain types carry no JSON tags. Everything on the wire goes through a response type, so new domain fields stay private until exposed on purpose.

## Transactions

When a Service needs several Store calls to succeed or fail together, it wraps them in `Store.Tx(ctx, func(tx Store) error)` and uses only `tx` inside the callback. ADR 0004 explains why.

- The Service decides which calls belong together. The Store begins, commits on a nil return, and rolls back otherwise.
- `store.Tx` checks that its connection is a `*pgxpool.Pool`. Calling `Tx` on the Store passed to the callback returns an error.
- A rule that reads rows and then writes based on them must lock those rows first with a `... FOR UPDATE` Store method; READ COMMITTED does not protect it otherwise. In the `user` module, `LockAdmins` guards the last-Admin rule.
- Use `Tx` only when the Service needs it. A single write needs no transaction.

A module with no routes of its own, like `session`, has only `<name>.go` and `store.go`; its callers use its Store directly.

A routes-only module has routes but no domain logic. Like `health`, it has only `<name>.go` and `handler.go`; its handler calls its dependency directly.

## Error mapping

Each module has one `toAppErr(err error) error` in `handler.go`. It maps every sentinel to an `*apperr.Error`, maps `*ValidationError` to `apperr.Validation`, and passes anything else through unchanged so `response.Error` reports it as a 500.

## Auth

Auth middleware lives in `internal/platform/httpx/middleware`: `app.New` mounts `LoadPrincipal(cookieName, lookup)` on `/api`, which stores the `Principal` behind the Session cookie when there is one. `RequireAuth()` rejects requests without a Principal, `RequireAdmin()` rejects non-Admins, `PrincipalFrom(c)` reads it. `RegisterRoutes(r)` applies the guards each route needs; modules never import `auth`. The real `LookupFunc` is built in `app.Build` from `session.Store.GetHolder` (ADR 0005). Handler tests mount `LoadPrincipal` with a fake `LookupFunc` and send its cookie. `middleware.CSRF` guards every write, so write tests must send JSON bodies.

## Tests

- Store: integration tests against a real database (`//go:build integration`, `dbtest.New`). Cover `Tx` commit, rollback, and nesting, plus any lock a rule relies on.
- Service: unit tests over a fake `Store`. The fake's `Tx` calls `fn(fake)`. It records whether it is inside `Tx` when the guarantee matters.
- Handler: `httptest` over a fake `Service` (or a fake of the dependency in a routes-only module), asserting status, `Content-Type`, and the exact JSON body.
