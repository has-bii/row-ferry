# Motion

Follow the `emil:animate` skill for every new animation: decide whether it should animate at all before choosing how.

## CSS or Motion

- **CSS** (Tailwind `transition-*`, `data-starting-style`/`data-ending-style`) for simple state changes: hover, press, focus, open/close of a primitive that already exposes those data attributes.
- **Motion** (`import { motion, AnimatePresence } from "motion/react"`) only for what CSS handles badly: exit animations of conditionally rendered elements, layout and shared-element moves, springs, gestures, and choreographed sequences such as staggers.

Don't migrate existing CSS animations in `components/primitives` to Motion unless they need something CSS can't do. See `docs/adr/0007-motion-for-complex-animation.md`.

## Values

Easing and duration live in `frontend/src/lib/motion.ts` (`easeOut`, `duration.fast`, `duration.base`). Use them in Motion transitions instead of typing raw values. CSS reads the same curve as `--ease-out` (`ease-out` utility) in `styles.css`; keep the two in sync when either changes. Motion values are not FigCraft variables.

## Reduced motion

`AppProvider` wraps the app in `<MotionConfig reducedMotion="user">`, so Motion drops transform and layout animation when the OS asks. CSS animations that move or scale need a `motion-reduce:` variant, as `dialog-styles.ts` does.
