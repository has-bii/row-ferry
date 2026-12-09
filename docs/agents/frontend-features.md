# Frontend features

Each feature is one folder under `frontend/src/features/<name>`. The `auth` feature is the reference implementation.

## Sub-areas

- `api/<name>.api.ts`: fetcher functions plus their request and response types. The only area that imports `@/lib/api-client`.
- `queries/<name>.query.ts`: query-options factories built with `queryOptions` (for example `meQueryOptions`), shared by route guards and components.
- `hooks/<name>.mutation.ts`: mutation hooks (`useSignInMutation`, `useSignOutMutation`). On success they update or clear related queries (`setQueryData` with the factory's `queryKey`, or `queryClient.clear()`) and navigate. Sign out does this in `onSettled`, so a failed logout (for example an already expired Session) still clears the cache and lands on `/sign-in`.
- List resources (like the users list) don't patch their cache: every mutation on them invalidates the list query in `onSettled`, success or error, so the list refetches and matches the server. Single-object caches like the current User keep using `setQueryData`.
- `validations/<name>.schema.ts`: Zod schemas, exporting the schema and its `z.infer` values type.
- `components/<name>.tsx`: the feature's UI, plain kebab-case file names. Components call hooks and queries, never fetchers.

Inside a feature, import siblings relatively (`../api/auth.api`). From outside, import through `@/features/<name>/...`.

## HTTP client and errors

`@/lib/api-client` exposes `apiGet`, `apiPost`, `apiPatch` and `apiDelete`. They resolve to the envelope's inner `data` and reject with an `ApiError` (`@/lib/api-error`) carrying `status`, `code`, `title`, `message`, and optional `details` (field to message). With no response, `status` is `0` and `code` is `network_error`. The base URL comes from `@/lib/env` (`VITE_API_URL`, checked by Zod at startup), and requests send credentials for the Session cookie.

- Narrow with `isApiError(error)`, then branch on `status` or `code`.
- In a form, call the mutation in `validators.onSubmitAsync` and return `{ form: { title, message }, fields: error.details ?? {} }`; render `<form.AlertForm />` for the form-level `Alert` (see `create-user-dialog.tsx`). Outside a form, render an `Alert` from `mutation.error`.
- `createQueryClient` (`@/lib/query-client`) skips query retries on 4xx `ApiError`s and never retries mutations.

## Routes

The router context carries `queryClient`. Guards run in `beforeLoad` with `context.queryClient.query(<factory>())`, so every navigation revalidates the Session instead of trusting a cached User:

- Protected pages live under the pathless `_authenticated` layout, which redirects to `/sign-in` on a 401 from `meQueryOptions` and rethrows anything else.
- `/sign-in` redirects a signed-in User to `/`, treats a 401 as signed out, and rethrows anything else.

Route files compose feature components; data access stays in the feature.

## Tests

Test at the HTTP seam, in `frontend/src/test`. Each test calls `renderApp(url)` (the real router, `AppProvider`, and query client) and serves backend responses with MSW through `server.use(...)`, using the `envelope`, `errorEnvelope`, and `apiUrl` helpers from `server.ts`. Assert only what a User sees: the URL (`router.state.location.pathname`), rendered text, and alerts. Envelope unwrapping and `ApiError` construction are covered through these flows.
