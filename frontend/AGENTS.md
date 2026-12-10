<!-- intent-skills:start -->
## Skill Loading

Use the repository’s installed Intent. If it is unavailable, report the missing dependency instead of downloading a replacement.
Before editing files for a substantial task:
- Run `bunx --no-install --package @tanstack/intent intent list` from the workspace root to see available local skills.
- If a listed skill matches the task, run `bunx --no-install --package @tanstack/intent intent load <package>#<skill>` before changing files.
- Use the loaded `SKILL.md` guidance while making the change.
- Monorepos: when working across packages, run the skill check from the workspace root and prefer the local skill for the package being changed.
- Multiple matches: prefer the most specific local skill for the package or concern you are changing; load additional skills only when the task spans multiple packages or concerns.
<!-- intent-skills:end -->

## Before you finish

Run these from `frontend/` and fix anything they report:

```sh
bun run check
bun run typecheck
bun run test
bun run build
```

## Layout

- `src/routes/`: TanStack Router file routes. `_authenticated/` holds pages that need a signed-in user.
- `src/features/<feature>/`: feature code, structured as described in `../docs/agents/frontend-features.md`.
- `src/components/primitives/`, `src/components/form/`: shared UI.
- `src/lib/`: API client, errors, env, query client, motion helpers.
- `src/test/`: test setup, MSW server and `renderApp` helper.

`src/routeTree.gen.ts` is generated. Don't edit it. The dev server regenerates it, or you can run `bun run generate-routes`.

All API calls go through `src/lib/api-client.ts`. Its base URL is `VITE_API_URL`, which `src/lib/env.ts` validates.

## Rules

Before working in these areas, read the matching file in `../docs/agents/`:

- Features: `frontend-features.md`
- Tests: `testing.md`
- UI design: `design.md`
- Animation: `motion.md`
- `@ui-sdk/*`: `ui-sdk.md`
- Code comments: `comments.md`
