# Sessions are server-side rows behind an opaque cookie

A signed-in **User** holds a random 32-byte token in a cookie named by `SESSION_COOKIE_NAME` (default `rowferry_session`) (HttpOnly, SameSite=Lax, Secure by config). The `sessions` table stores only the token's SHA-256 hash as its primary key, with `userId`, `createdAt`, and a fixed `expiresAt` 24 hours after sign-in. Every authenticated request looks the hash up and joins `users`, so the **Role** is always current.

## Considered Options

- **Signed JWTs**: no lookup per request. Rejected because the glossary requires Sessions to end on sign-out and User deletion. Revoking a JWT needs a denylist, which brings the lookup back, and the Role in a token goes stale.
- **`Authorization: Bearer` header**: rejected because the client is a browser app. The token would sit in JS-readable storage.
- **Storing the raw token**: rejected because a database leak could then be replayed as live Sessions.

## Consequences

- Each authenticated request costs one indexed query.
- Ending Sessions is a `DELETE`. Deleting a User cascades to their Sessions.
- Cookie auth needs CSRF protection. State-changing requests must be JSON, and their `Origin` must match the configured frontend origin.
- Writes without an `Origin` header pass the Origin check: every current browser sends one on cross-site writes, and non-browser clients carry no ambient cookie. Bodyless writes skip the JSON check.
- Postgres sets `expiresAt` at insert and checks it against its own `now()`, so one clock decides expiry.
- Expired rows stay until the same User signs in again, when they are deleted.
