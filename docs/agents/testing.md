# Backend tests

Two kinds of test, split by a build tag.

- **Unit tests** run with no external services. They live in `*_test.go` files without a build tag and run with `make test`.
- **Integration tests** need Postgres (started with testcontainers). Their files end in `_integration_test.go`, start with `//go:build integration`, and run with `make test-integration`.

## File names in a module package

| File | Kind | Covers |
| --- | --- | --- |
| `service_test.go` | unit | service logic against fakes |
| `repository_integration_test.go` | integration | repository against real Postgres |
| `handler_integration_test.go` | integration | the module's HTTP routes, through the fully wired app |
| `main_integration_test.go` | integration | the package's `TestMain`, which starts Postgres |

Repositories get integration tests only. Don't write repository unit tests with fake rows.

HTTP tests go in the module that owns the route. Tests for cross-cutting behaviour (health, migrations, the CLI, middleware that applies to every route) stay in `internal/app`.

Shared HTTP helpers (building the app, signing in, making requests, checking error bodies) are in `internal/testutil/apptest`.

Tests inside `package app` can't import `apptest`, because `apptest` imports `app`. That is why `app/app_test.go` has its own small `assertError`. Don't try to merge the two.
