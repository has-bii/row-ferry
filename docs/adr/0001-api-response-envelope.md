# API responses use a data/error envelope with user-facing error copy

Every JSON response is wrapped: successes as `{"data": ...}`, failures as `{"error": {status, code, title, message, details?}}`. The frontend shows `title` and `message` directly as an alert's heading and body, so they are written per case in plain English ("Project not found"), not taken from the HTTP status. `code` is the stable identifier the frontend branches on; `status` always equals the HTTP status.

## Considered Options

- **RFC 9457 problem details**: its `title` is the generic summary of the status ("Not Found"), which can't serve as an alert heading. We kept the familiar shape but gave `title` the user-facing meaning, so do not "fix" it to `http.StatusText`.
- **Bare resource bodies**: simpler to read, but leave no room for pagination `meta` and make success and error bodies indistinguishable by shape.
