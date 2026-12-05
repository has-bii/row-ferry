# Motion for complex animation, CSS for the rest

The frontend uses the `motion` library (`motion/react`) for exit animations, layout and shared-element moves, springs, gestures and sequences, and plain CSS for simple state transitions. CSS alone can't animate an element out after React unmounts it, measure layout changes, or follow a finger, and hand-rolling those is more code than the dependency. CSS stays for hover, press and primitive open/close because it is cheaper and runs off the main thread.

## Considered Options

- **CSS only**: rejected; exits, layout and gestures would each need custom code.
- **Motion for everything**: rejected; adds main-thread work and churn in primitives that already animate well with CSS.
