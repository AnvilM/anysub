---
component: desktop
id: DSK
status: skeleton
covers: [clients/desktop/**]
---
# desktop

## Purpose
The desktop application: a Wails v3 window with a Vue frontend over the use cases. Only the base exists: the window, the design system and the shared components. There are no screens, services or routes (ADR-0014).

## Boundaries
- Owns: the desktop user interface, the proxy session and the latency test it starts, build assets.
- Does not own: generation, use cases, file formats.

## Interfaces
- Behavior to implement: [spec 12.4](../../docs/spec.md#124-desktop-ui-wails-v3).
- Rules of frontend work: [frontend/AGENTS.md](frontend/AGENTS.md).
- Design: [frontend/design-system.md](frontend/design-system.md).

## Dependencies
- Imports: Wails v3. Planned: `app`, `core`, `adapters`, `wiring`.
- Frontend: Vue, Vue Router, TanStack Vue Query, VueUse, Lucide, Geist fonts, Vite, `@wailsio/runtime`.
- Imported by: none.

## Invariants
- DSK-1: the client contains no generation logic; it goes through `app`.
- DSK-2: at most one proxy session exists, and it is stopped when the application exits.
- DSK-3: secrets never reach logs, errors, events or browser storage.
- DSK-4: mutating operations are serialized.
- DSK-5: the application never runs as root on Linux (ADR-0013).

## Failure behavior
- The application cannot start -> the error is logged and the process exits.

## Code map
- `doc.go`: package description.
- `main.go`: application, window, embedded assets.
- `frontend/src/app/`: entry, providers, root component, router without routes, global styles.
- `frontend/src/shared/`: `ui` components, `icons`, `theme`, `lib` helpers.
- `frontend/AGENTS.md`, `frontend/design-system.md`: rules for UI work.
- `Taskfile.yml`, `build/`: build and packaging. `build/appicon.png` is a placeholder; the platform icons are generated from it.

## Topics
- none
