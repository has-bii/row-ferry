# RowFerry — Style Reference
> midnight precision instrument

**Theme:** dark only

RowFerry is a quiet, near-black tool for moving data between Connections. Surfaces step up in small increments from a `#09090a` canvas, type is crisp at weights 400–590, borders are hairline-thin, and colour is rare: one indigo `primary` for the single main action per view, plus status colours. Components are compact (6px and 12px radii, 8–12px paddings) so the product data stays the only visual texture.

The FigCraft `Tokens` collection is the source of truth; this file describes it. Token names follow shadcn roles. Utilities read them as `bg-<name>`, `text-<name>`, `border-<name>`.

## Colors

### Surfaces

| Token | Value | Role |
|-------|-------|------|
| `background` | `#09090a` | Page canvas |
| `card` | `#0f1011` | Cards, nav containers |
| `popover` | `#161718` | Dialogs, select popups, menus, nested panels |
| `muted` | `#161718` | Disabled input, select and checkbox fill |
| `accent` | `#23252a` | Hover fill of menu and list rows (not a brand colour) |
| `input` | `#23252a` | Input and select borders |
| `border` | `#23252a` | Hairline borders, dividers |
| `border-strong` | `#383b3f` | Higher-contrast separators |
| `ring` | `#5e69d1` | Focus ring (aliases `primary`) |

### Text

| Token | Value | Role |
|-------|-------|------|
| `foreground-strong` | `#ffffff` | Headings, max emphasis |
| `foreground` | `#d0d6e0` | Body text, labels |
| `muted-foreground` | `#8a8f98` | Descriptions, secondary metadata, placeholders |
| `subtle-foreground` | `#62666d` | Tertiary text, inactive icons |

`card-foreground` and `popover-foreground` alias `foreground`.

### Actions

| Token | Value | Role |
|-------|-------|------|
| `primary` | `#5e69d1` | The single primary action per view |
| `primary-foreground` | `#ffffff` | Text on `primary` |
| `primary-hover` | `#6e78dc` | `primary` on hover |
| `secondary` | `#161718` | Filled grey button |
| `secondary-foreground` | `#ffffff` | Text on `secondary` |
| `secondary-hover` | `#23252a` | `secondary` on hover |
| `destructive` | `#eb5757` | Destructive actions, errors |
| `destructive-foreground` | `#08090a` | Text on `destructive` |
| `destructive-hover` | `#ef6b6b` | `destructive` on hover |

Hovers get lighter on a dark canvas, so `primary`, `secondary` and `destructive` hovers are explicit tokens rather than opacity.

### Status

| Token | Value |
|-------|-------|
| `success` | `#27a644` |
| `warning` | `#f2994a` |
| `info` | `#02b8cc` |
| `destructive` | `#eb5757` |

Each has a `-subtle` wash at 12% alpha for alert and badge backgrounds.

## Typography

- **Sans:** Inter (variable), features `cv01`, `ss03`, `zero`. Weights 400, 510 (`font-medium`), 590 (`font-semibold`). Never 700+.
- **Mono:** JetBrains Mono, for IDs, column paths and technical metadata only.

| Token | Size | Use |
|-------|------|-----|
| `text-xs` | 12px | Badges, field hints |
| `text-sm` | 13px | Labels, buttons, dense UI |
| `text-base` | 14px | Body |
| `text-lg` | 16px | Section headings |
| `text-xl` | 20px | Page and card titles |
| `text-2xl` | 24px | Page headings |

## Spacing and shape

- **Base unit:** 4px (`spacing`). Compact density; element gap 8px, card padding 16–24px.
- **Radius:** `radius-sm` 4px (badges, checkboxes), `radius-md` 6px (buttons, inputs), `radius-lg` 12px (cards, dialogs), `radius-full` (pills, status dots).

## Elevation

Elevation comes from the surface ladder (`background` → `card` → `popover` → `accent`) and hairline `border`s, not shadows.

## Components

- **Button / Primary:** `primary` fill, `primary-foreground` label, `primary-hover`, radius 6px, 13px weight 510. One per view.
- **Button / Secondary:** `secondary` fill, no border, `secondary-foreground` label, `secondary-hover`.
- **Button / Ghost:** transparent, `foreground` label, `accent` on hover.
- **Button / Destructive:** `destructive` fill, `destructive-foreground` label, `destructive-hover`.
- **Button sizes:** `default` 32px tall, 10px side padding, 6px gap, 16px icon; `lg` 36px; `sm` 28px, 4px gap, 14px icon; `xs` 24px, 8px side padding, 4px gap, 12px icon, 12px text. Square icon-only buttons: `icon` 32px, `icon-lg` 36px, `icon-sm` 28px, `icon-xs` 24px with a 12px icon.
- **Button icons:** mark a leading icon `data-icon="inline-start"` and a trailing one `data-icon="inline-end"`, e.g. `<Icon icon={IconPlus} data-icon="inline-start" />`. The side padding next to that icon shrinks by 2px, so the icon side reads as balanced with the text side. The button sizes its icons, so don't pass `size` to an icon inside a button.
- **Card:** `card` fill, 1px `border`, radius 12px.
- **Dialog:** `popover` surface, 1px `border`, radius 12px, padding 24px.
- **Input / Select:** `background` fill, 1px `input` border, `muted` fill when disabled, radius 6px, `muted-foreground` placeholder, `destructive` border when invalid.
- **Logo:** pixel ferry mark plus "RowFerry" wordmark in `foreground-strong`, weight 590.

## Do

- Use `primary` only for the single main action per view.
- Use `foreground-strong` for headings, `foreground` for body, `muted-foreground` for descriptions.
- Separate surfaces with the surface ladder and hairline borders.
- Bind every colour, radius and text size to a token.

## Don't

- Don't use `primary` for decoration, links in body copy or secondary buttons.
- Don't use chromatic colours for body text; text stays on the grey scale. Exceptions: `destructive` for error messages and `primary` for selected-state indicators.
- Don't add gradients, glows or drop shadows to separate cards.
- Don't use radii above 12px on cards or panels.
- Don't use mono for headings or prose.
