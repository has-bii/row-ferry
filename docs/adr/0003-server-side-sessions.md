# Server-side sessions in Postgres, delivered as HttpOnly cookies

When a **User** signs in, RowFerry stores a session record in its own Postgres database and gives the browser an opaque session ID in an HttpOnly cookie. We rejected JWTs. RowFerry is a single first-party web app with one backend, so stateless tokens bring no scaling benefit. Server-side sessions can be revoked immediately, for example on sign-out or when a User is disabled. An HttpOnly cookie also keeps the credential out of reach of page scripts.

## Consequences

- Every authenticated request looks up its session in Postgres.
- Revoking access means deleting a row, so no token blocklist is needed.
- Cookie-based auth needs CSRF protection on requests that change state, for example SameSite cookies.
