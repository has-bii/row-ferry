# RowFerry frontend

The frontend is RowFerry's React web app. The home page calls `/api/health` and displays the backend's status. The app does not yet provide a UI for configuring or monitoring Transfers.

Vite runs the development server and builds the app. Routes are defined in `src/routes/` using TanStack Router. Tailwind CSS v4 provides styling, and Biome checks formatting and lint rules.

## Local development

Start the [backend](../backend/README.md) first. With Bun installed, run these commands from `frontend/`:

```sh
bun install --frozen-lockfile
bun run dev
```

Open <http://localhost:3000>. Vite proxies `/api` requests to `http://127.0.0.1:8080` during development.

## Checks and build

```sh
bun run check
bun run typecheck
bun run build
```

The build does not include the Vite development proxy. When deploying, serve `/api` on the same origin as the frontend and forward those requests to the backend.
