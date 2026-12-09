# Testing

Test at the HTTP seam. Each test calls `renderApp(url)` (the real router, `AppProvider`, and query client) and serves backend responses with MSW through `server.use(...)`, using the `envelope`, `errorEnvelope`, and `apiUrl` helpers from `@/test/server`. Assert only what a User sees: the URL (`router.state.location.pathname`), rendered text, and alerts. Envelope unwrapping and `ApiError` construction are covered through these flows.

## Where tests live

- A feature's tests live in `frontend/src/features/<name>/tests/`. Deleting a feature deletes its tests.
- Every test belongs to the code it covers: the session guard lives in `auth`, the sidebar, User menu and dashboard in `dashboard`. A page with no feature yet is tested in the feature that links to it until it gets its own.
- Shared primitives and `lib` modules are the one exception to testing at the HTTP seam: test them in isolation in a file next to the source (`components/primitives/menu.test.tsx`, `lib/env.test.ts`), rendering the component directly rather than through a page.
- `frontend/src/test` holds only shared infrastructure (`server.ts`, `render-app.tsx`, `setup.ts`, `devtools-stub.tsx`), never tests.
- Shared infrastructure is imported as `@/test/...`; a feature's own helpers are imported relatively (`./fixtures`).

## Files

- One test file per user flow (`list`, `create`, `edit`, `delete`, `set-password`), named after the flow with no feature prefix. Never split by component or layer.
- `describe("<feature>: <flow>")`, for example `describe("users: create")`. Test titles use glossary terms: User, Role, Session.

## Fixtures

- Each feature has `tests/fixtures.ts` with data builders that take overrides (`makeUser({ role: "admin" })`) and the feature's MSW handlers (`usersServer(initialList)`, a stateful handler that counts list fetches).
- Anything more than one feature needs, such as the signed-in Admin and `meReturnsUser`, lives in `@/test/server`.
- Helpers specific to one dialog (`fillForm`, `openDialog`) stay in that flow's file.

## Timing

- `renderApp` shows a route's pending component immediately (`defaultPendingMs: 0`, `defaultPendingMinMs: 0`). Wait for the loaded page before acting on it: query for something only the loaded page has (an enabled button, a row), and re-query inside `waitFor` rather than holding an element that the pending component may have rendered.
- `renderApp` sets the query client's `retryDelay: 0`, so queries still retry as in production but without waiting. An error view appears only after the retries fail; wait for it with `findBy...` rather than asserting immediately.
- To test a request in flight, use `inFlight(method, url)` from the feature's `fixtures.ts` and end the test with `await request.arrived()`. A test that ends before its request is sent leaks that request into the next test's handlers.
