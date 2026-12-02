# RowFerry frontend

The frontend uses Vite, file-based TanStack Router (`src/routes/`), Tailwind CSS v4, and Biome. Use Bun to install dependencies and run scripts.

```sh
bun install --frozen-lockfile
bun run dev
```

Open http://localhost:3000. Start the Gin API separately with `go run .` from `backend/`. Vite proxies `/api` to `http://127.0.0.1:8080`; the home route calls `/api/health` and shows the result.

```sh
bun run check
bun run typecheck
bun run build
```

For deployed builds, serve `/api` on the same origin as the frontend and forward it to Gin. The Vite development proxy is not part of the built assets.
