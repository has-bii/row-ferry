# One binary with an in-process scheduler and Postgres locks

RowFerry runs as one Go binary. The same process serves the HTTP API and runs a cron scheduler (robfig/cron, evaluated in the configured `TIMEZONE`) that starts **Runs** for **Transfers** that are not paused. **Runs** are coordinated through Postgres locks in RowFerry's own database. For example, a Run is skipped while the **Transfer's** previous Run is still in progress. We rejected a separate worker process, Redis, and a message queue. Expected load is modest and Postgres is already required, so the extra infrastructure would add deployment and operating cost without a clear benefit.

## Consequences

- There is one deployable artifact and one backing service (PostgreSQL).
- One process limits scheduling throughput. Running several instances later would depend on the Postgres locks to stop two instances from starting the same Run.
- Missed schedules are not caught up, for example when the process was down.
