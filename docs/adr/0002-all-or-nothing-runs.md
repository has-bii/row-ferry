# Runs are all-or-nothing in a single destination transaction

Each **Run** is a full sync. It reads the source table through the **Transfer's** source **Connection** and writes every record, applying the **Column Mappings** and **Write Mode**, inside a single transaction on the destination **Connection**. If any step fails, the transaction rolls back, so a failed Run leaves the destination untouched. We rejected batched or incremental commits because partial writes leave the destination in a state that is hard to reason about and hard to recover from.

## Consequences

- A Run writes all of its records or none of them, so retrying a failed Run is safe.
- Large tables mean long-lived destination transactions, which put lock and resource pressure on the destination database.
- Incremental sync is not supported. Every Run reprocesses the whole source table.
