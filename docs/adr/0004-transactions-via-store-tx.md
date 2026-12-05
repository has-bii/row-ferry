# Transactions run through a Store.Tx callback

A Service sometimes needs several Store calls to succeed or fail together. For example, deleting or demoting an Admin locks every Admin, checks that another one remains, then writes. For this, each module's `Store` exposes `Tx(ctx, fn func(Store) error) error`. The Service decides which calls belong together; the Store begins, commits, and rolls back. This keeps `pgx` out of Services, so fakes stay trivial (`Tx` just calls `fn(fake)`), and the transaction boundary is visible in the code that needs it. Pattern from <https://rednafi.com/shards/2026/03/transactions-with-repository-pattern/>.

## Considered Options

- **Transaction carried in `context.Context`**: Stores pick up an optional `pgx.Tx` from the context. Rejected because Services would have to start transactions themselves, which brings database types back into them, and whether a call is transactional becomes invisible.
- **One conditional SQL statement per rule**: for example, a `DELETE … WHERE` clause that also counts Admins. Rejected because the rule moves into SQL and away from the Service tests.

## Consequences

- `Tx` only works on a Store built over a pool. Calling it on the Store passed to `fn` returns an error; nested transactions are not supported.
- Transactions use Postgres's default isolation, READ COMMITTED, so a check-then-write rule must lock the rows it reads (`SELECT … FOR UPDATE`).
