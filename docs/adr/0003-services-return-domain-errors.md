# Services return domain errors; handlers map them to HTTP

Services return sentinel errors (`user.ErrEmailTaken`) and `*ValidationError`, not `*apperr.Error`. Each module's handler maps them to `apperr` values in one `toAppErr` function. Services are called by more than HTTP: the scheduler starts **Runs** without any request, so an HTTP status or user-facing title has no meaning there.

## Considered Options

- **Services return `*apperr.Error`**: less code, since handlers just forward the error. Rejected because it ties every Service to `httpx` and puts HTTP copy into code the scheduler also runs.

## Consequences

- Every new sentinel needs a case in its module's `toAppErr`. A missing case surfaces as a generic 500, which handler tests catch.
