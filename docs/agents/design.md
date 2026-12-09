# Design

The UI is designed in FigCraft before it is built. The design file is `design/rowferry.figcraft`; open it with the FigCraft MCP `open_file` tool and save with `save_file`.

## Pages

- **Foundations**: the `Tokens` variable collection (colours, spacing, radius, font, text sizes) and any specimen frames.
- **Components**: one FigCraft component per React component.
- **Screens**: one top-level frame per route.

## Icons

Tabler is the only icon set. Don't hand-draw SVG icons or add another icon library. The brand logo (`Logo` in `frontend/src/components/logo.tsx`, `Logo/Mark` and `Logo/Lockup` on the **Brand** page) is not an icon and is exempt.

- **Code**: render icons through `Icon` (`frontend/src/components/primitives/icon.tsx`), e.g. `<Icon icon={IconCheck} />`. It defaults to `size` 16 and `aria-hidden`; override `size` only when the design calls for it, pass `aria-hidden={false}` with a label when the icon is the only label, and don't size icons with Tailwind classes. Don't pass `stroke`: Tabler's default of 2 on its 24-unit grid renders a 1.33px line at 16px.
- **Variant**: outline by default. Use the filled variant (`IconStarFilled`) only to show an active state.
- **FigCraft**: icons live on the **Icons** page as components named after their React import (`IconCheck`). Import a Tabler SVG as a component when a design first needs it; don't bulk-import the set. Icon components are 16×16 with a 1.33px stroke, matching code.

## Tokens

The app is dark-only. The `Tokens` collection has one mode, `Dark`; don't add modes or `dark:` utilities. `design/design.md` is the style reference (near-black surfaces, one indigo `primary`, hairline borders, Inter at weights 400/510/590). Tokens use shadcn role names, not palette names. Layering: page canvas `background`, cards `card`, dialogs, select popups, menus and nested panels `popover`; `muted` is the disabled fill of form controls and `input` their border. `ring` aliases `primary`. Text: headings `foreground-strong`, body `foreground`, secondary `muted-foreground`, tertiary `subtle-foreground`; every text colour except `foreground` and `foreground-strong` ends in `-foreground`. `primary` is for the single primary action per view; `secondary` is the filled grey button; `accent` is the hover fill of menu and list rows, not a brand colour. Each fill has a `-foreground` pair for its text, and buttons (`primary`, `secondary`, `destructive`) have explicit `-hover` tokens. Hovers get lighter, except `destructive-hover`, which gets darker so white text keeps at least 4.5:1 contrast. FigCraft variables are the source of truth. Never hand-edit `frontend/src/tokens.css`; regenerate it after changing a variable:

```
run_command variable.export {"format": "tailwind", "path": "<repo>/frontend/src/tokens.css"}
```

`styles.css` imports `tokens.css`, which imports Tailwind. `styles.css` also sets the web-only font stacks, the Inter features (`cv01`, `ss03`, `zero`) and maps `font-medium`/`font-semibold` to 510/590. Variable names map to CSS custom properties by slash: `color/card` becomes `--color-card` (utility `bg-card`). Use the prefixes Tailwind v4 reads: `color/`, `radius/`, `text/`, `font/`, and `spacing` for the base unit. Bind fills, radii, and text sizes to variables instead of typing raw values.

## Naming

- Components are named after their React component; variants use slash groups. `Button/Primary` is `<Button variant="primary">`.
- Screen frames are named after their TanStack route path, e.g. `/projects/$projectId`.
- Screen copy uses `GLOSSARY.md` terms (Project, Connection, Transfer, ...). Flag a missing term rather than inventing one.

## Workflow

1. New screens and components are designed in FigCraft first, then built in `frontend/`; `inspect.code` with `language: "tailwind"` gives a starting point. While designing, apply the `emil:emil-design-eng` skill to decide every interactive state (hover, press, focus, disabled, loading, empty) and draw them as variants.
   While building, the main agent runs `emil:animate` for any motion, following `docs/agents/motion.md`, and `emil:break-ui` on each new screen before it is called done. Run `emil:fix-layout-shift` when content loads asynchronously and `emil:mobile-native` when a screen targets touch.
2. After building a new screen or component, spawn one review subagent per screen or component, in parallel, that runs the `emil:emil-design-eng` skill. Give each subagent its file and its FigCraft frame name. The subagents only report; the main agent applies the fixes. Design visual suggestions (states, colours, spacing) in FigCraft before coding them. Interaction-only polish (timing, easing) may go straight to code.
3. Small fixes may go straight to code and skip the review. If a fix changes a token, change the variable and regenerate `tokens.css` in the same change.
4. Before calling a screen done, compare a FigCraft `screenshot` of its frame against the running app (`bun run dev` in `frontend/`).
5. Save the design file and commit it in the same PR as the code it describes.
