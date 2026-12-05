# HTTP responses

The wire format and why it looks this way: `docs/adr/0001-api-response-envelope.md`.

## Rules

- Handlers write every response through `internal/platform/httpx/response`: `OK`, `Created`, `NoContent`, `Error`. Direct `c.JSON` calls bypass the envelope.
- Services return domain sentinels and `*ValidationError`, never `*apperr.Error` (`docs/adr/0003-services-return-domain-errors.md`). Each module's `toAppErr` in `handler.go` maps them to `*apperr.Error` from `internal/platform/httpx/apperr`. Any other error reaching `response.Error` is logged and shown as a generic 500, so its text never leaks.
- `title` and `message` are user-facing copy for the specific case: `title` is a short heading ("Project not found"), `message` tells the User what happened or what to do next. English only.
- `code` is snake_case and stable once released: the frontend branches on it. New failure, new code.
- Invalid input goes through `apperr.Validation(map[field]message)`, keyed by the JSON field name.
- Response tests assert status, `Content-Type`, and the exact JSON body.
