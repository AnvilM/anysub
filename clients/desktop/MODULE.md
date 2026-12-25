---
component: desktop
id: DSK
status: active
covers: [clients/desktop/**]
---
# desktop

## Purpose
The desktop application: a Wails v3 window and tray over the use cases, with a Svelte frontend.

## Boundaries
- Owns: window, tray, dialogs, the proxy session, the running latency test, the screens, starter files, rights for TUN, build assets.
- Does not own: generation, use cases, file formats.

## Interfaces
- Screens and behavior: [spec 12.4](../../docs/spec.md#124-desktop-ui-wails-v3).
- Preferences: [spec 4.5](../../docs/spec.md#45-desktopyaml).
- Flags: `--config-dir`; `--wait-pid`, set by the restart as administrator.
- Between Go and the frontend: the services and events of `service/`. Bindings are generated into `frontend/bindings`.

## Dependencies
- Imports: `app`, `core`, `adapters`, `wiring`; Wails v3.
- Frontend: Svelte, Vite, `@wailsio/runtime`.
- Imported by: none.

## Invariants
- DSK-1: the client contains no generation logic; it goes through `app`.
- DSK-2: at most one proxy session exists, and it is stopped when the application exits.
- DSK-3: secrets never reach logs, errors, events or browser storage.
- DSK-4: mutating operations are serialized.
- DSK-5: the application never runs as root on Linux (ADR-0013).

## Failure behavior
- Operation that can warn and fail at once -> result with `warnings` and `error`, not a rejected call.
- Saving a source fails to download -> the dialog stays open, nothing changes.
- Invalid scenario or template -> not saved, the error is shown under the editor.
- Invalid `settings.yaml` -> operations that wire `app` fail; preferences stay readable.
- Engine not found -> Start and Test are disabled, Settings shows "Not found".
- Config has TUN and the process is not elevated (Windows) -> the start fails before the running session is stopped, a restart is offered.
- The core exits by itself -> state `failed`; with TUN on Linux and macOS the hint about rights is appended.
- The core does not stop within 10 s -> the error is kept in the state, the session stays `running`.
- A second latency test while one runs -> error.
- A termination signal or quit -> the test is cancelled and the session stopped.

## Code map
- `main.go`: flags, application, window, signals, events, embedded assets.
- `tray.go`: tray icon and menu.
- `service/base.go`: shared state, the mutation mutex, events.
- `service/dto.go`: types sent to the frontend.
- `service/sources.go`, `service/builds.go`, `service/scenarios.go`, `service/settings.go`: bound data services.
- `service/starters.go`: starter scenarios and templates.
- `service/session.go`: the proxy session, its state and logs.
- `service/test.go`: the latency test.
- `platform/`: elevation, waiting for a process, hints for TUN.
- `frontend/src/App.svelte`: sidebar, current screen, dialogs, theme.
- `frontend/src/lib/`: state (`store.svelte.ts`), bindings (`api.ts`, `types.ts`), components, snippets.
- `frontend/src/screens/`: one file per screen, form and drawer.
- `Taskfile.yml`, `build/`: build and packaging for Windows, Linux and macOS; icons.

## Topics
- none
