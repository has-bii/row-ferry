# Database columns use quoted camelCase names

RowFerry's own tables name their columns in camelCase (`"passwordHash"`, `"createdAt"`), the same as the API's JSON fields. This keeps one name for each field from the schema through the generated models to the response. Postgres lowercases any identifier that isn't quoted, so every migration and query must put double quotes around these columns. An unquoted `createdAt` fails with "column does not exist".

## Considered Options

- **snake_case columns with camelCase json tags**: this is the Postgres convention and needs no quoting. We rejected it so that the same field doesn't have two spellings across layers.

## Consequences

- Single-word columns (`id`, `email`, `name`, `role`) look the same either way. Only multi-word columns need quotes.
- Renaming a column later means writing a migration and updating every query. Mixing the two styles is worse than either one, so don't switch styles one table at a time.
