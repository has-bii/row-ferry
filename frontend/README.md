# RowFerry frontend

The frontend is RowFerry's React web app. It has a sign-in page and, once you're signed in, pages for managing users, connections and projects. See `src/routes/` for the full list of pages.

It uses Vite, React, TanStack Router and Query, Tailwind CSS v4 and Biome.

## Local development

Start the [backend](../backend/README.md) first. With Bun installed, run these commands from `frontend/`:

```sh
cp .env.example .env
bun install --frozen-lockfile
bun run dev
```

Open <http://localhost:3000>. The app sends API requests to `VITE_API_URL`, which must be a full URL (for example `http://localhost:8080/api`). The app throws an error on startup if `VITE_API_URL` is missing or isn't a valid URL.

## Scripts

| Command | What it does |
| --- | --- |
| `bun run dev` | Starts the dev server on port 3000 |
| `bun run check` | Formats and lints with Biome, fixing what it can |
| `bun run typecheck` | Type-checks with `tsc` |
| `bun run test` | Runs the Vitest suite once |
| `bun run build` | Builds the production bundle into `dist/` |
| `bun run preview` | Serves the built bundle locally |
| `bun run generate-routes` | Regenerates `src/routeTree.gen.ts` without starting the dev server |

## Deployment

`VITE_API_URL` is baked into the bundle at build time, so set it to the production API URL before running `bun run build`. Then serve `dist/` as a single-page app, sending unknown paths to `index.html`.
