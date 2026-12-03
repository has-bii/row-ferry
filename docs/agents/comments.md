# Comments

Code carries its own meaning through names, types, tests, and structure. A comment earns its place only when it records something the code cannot say.

## Keep

- **External why**: a fact about something we cannot change: a third-party API quirk, a Postgres or driver behaviour, a protocol or spec requirement, a browser bug. Link the source when one exists.
- **Doc comments** on exported Go identifiers and exported TS APIs, when they state a contract (units, ownership, error cases) the signature does not.
- **Required directives**: `//go:embed`, `//go:build`, `//go:generate`, `// +build`, sqlc query annotations (`-- name:`), goose markers (`-- +goose`), license headers.
- **Generated files**: leave them alone (sqlc output, `routeTree.gen.ts`, anything headed `Code generated ... DO NOT EDIT`).

## Kill

- **Narration**: restates what the next line does. Delete it, or rename until the code says it.
- **Workaround cover**: explains a hack in our own code (`// HACK`, `// temporary`, `// needed because X is wrong`). Fix the root cause in our code instead.
- **Constraint**: `do not remove`, `do not change`, `IMPORTANT`, `talk to X first`. Encode it as a test, type, runtime check, or lint rule, then delete the comment.
- **Dead code**: commented-out code. Git keeps history.
- **Tickets in code**: `// TODO`, `// FIXME`. Open a GitHub issue and delete the comment.
- **Suppressions**: `//nolint`, `// biome-ignore`, `@ts-ignore`, `@ts-expect-error`, `eslint-disable`. Fix the flagged code. One stays only when the warning is about something we cannot change, and then carries an external-why reason on the same line.
