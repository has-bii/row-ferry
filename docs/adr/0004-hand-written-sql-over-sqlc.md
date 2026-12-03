# Hand-written SQL with pgx instead of sqlc

Each module's repository holds its SQL as string constants and runs it with plain `pgx/v5`, scanning rows straight into domain types. We dropped sqlc because its generated row types leaked into services, and its code-generation step added friction to every query change. A repository interface that returns domain types lets services be unit-tested against in-memory fakes. We also chose not to add a query builder or ORM.

## Consequences

- No compile-time check of SQL against the schema. Repository integration tests against real Postgres are the only thing that catches SQL mistakes, so every repository method needs one.
- There is no `make generate` step, `sqlc.yaml`, `queries/` or `dbgen/`.
