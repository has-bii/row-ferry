# Frontend features

Each feature is one folder under `frontend/src/features/<name>`. Each rule below names a reference file in `users`. When a reference file and this doc disagree, this doc wins: fix the file.

## Layout

- `api/<verb>-<noun>.ts`: one file per backend operation (`get-users.ts`, `create-user.ts`, `sign-in.ts`). It holds the fetcher, its input Zod schema and `z.infer` type, and either a `get<Noun>QueryOptions` factory or a `use<Verb><Noun>` mutation hook. The only area that imports `@/lib/api-client`.
- `schema/<noun>.schema.ts`: field schemas and helpers shared by several operations (`nameSchema`, `passwordsMatch`, `roleOptions`). Reference: `users/schema/user.schema.ts`.
- `components/<name>.tsx`: the feature's UI, plain kebab-case file names. Components call hooks and query factories, never fetchers.
- `tests/`: see `docs/agents/testing.md`.

Entity types the API returns (`User`, `Role`) live in `@/types/api`, not in a feature.

Inside a feature, import siblings relatively (`../api/get-user`). From outside, import through `@/features/<name>/...`.

## Queries

- Fetchers take one args object (`getUser({ userId })`). References: `users/api/get-users.ts` for a list, `users/api/get-user.ts` for one.
- Query keys are hierarchical from the feature noun: `["users"]` for the list, `["users", userId]` for one. A prefix key covers everything under it. The signed-in User is `["auth", "me"]`, under the `auth` feature.

## Mutations

Reference: `users/api/create-user.ts`.

- The hook takes `{ mutationConfig }?: MutationConfig<typeof fetcher>` (`@/lib/query-client`), spreads it, and wraps the callback it owns so the caller's version still runs.
- The hook owns data effects only. For a list resource, it invalidates the feature's root key in `onSettled`, success or error, so lists and detail queries refetch. Single-object caches use `setQueryData` (`useSignIn` sets the me query). Sign out calls `queryClient.clear()` in `onSettled`.
- The caller owns UI effects through `mutationConfig`: navigation, toasts, closing a dialog. For example, the User menu navigates to `/sign-in` in sign out's `onSettled`, so a failed logout still lands there.

## Forms

Reference: `users/components/create-user-dialog.tsx`.

- Build with `useAppForm` (`@/components/form`), validate with the operation's input schema in `validators.onChange`, and render fields with `form.AppField` plus the prebuilt `TextField`, `PasswordField` and `SelectField`.
- Call the mutation in `validators.onSubmitAsync` and return `toFormError(error)` from `@/lib/api-error` on failure. Render `<form.AlertForm />` for the form-level alert and `<form.SubmitButton />` for submit.

## Dialogs

Reference: `users/components/delete-user-dialog.tsx`. The dialog owns the mutation, ignores close while it is pending, calls `mutation.reset()` on close, and closes itself in `onSuccess`. Without a form, render an `Alert` from `mutation.error`.

## HTTP client and errors

`@/lib/api-client` exposes one function, `api<T>(config)`, which takes an axios request config (`{ method, url, data }`). It resolves to the envelope's inner `data` and rejects with an `ApiError` (`@/lib/api-error`) carrying `status`, `code`, `title`, `message`, and optional `details` (field to message). With no response, `status` is `0` and `code` is `network_error`. The base URL comes from `@/lib/env` (`VITE_API_URL`, checked by Zod at startup), and requests send credentials for the Session cookie.

- Narrow with `isApiError(error)`, then branch on `status` or `code`.
- `createQueryClient` (`@/lib/query-client`) skips query retries on 4xx `ApiError`s and never retries mutations.

## Routes

The router context carries `queryClient`. Guards run in `beforeLoad` with `context.queryClient.query(getMeQueryOptions())`, so every navigation revalidates the Session instead of trusting a cached User:

- Protected pages live under the pathless `_authenticated` layout, which redirects to `/sign-in` on a 401 and rethrows anything else.
- `/sign-in` redirects a signed-in User to `/`, treats a 401 as signed out, and rethrows anything else.

Route files compose feature components; data access stays in the feature.
