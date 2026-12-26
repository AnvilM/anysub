---
component: desktop
id: DSK
status: active
covers: [clients/desktop/**]
---
# desktop

## Purpose
The desktop application: a Wails v3 window with a Vue frontend over the use cases (ADR-0014).

## Boundaries
- Owns: the desktop user interface, the proxy session and the latency test it starts, the tray, platform handling of TUN rights, build assets.
- Does not own: generation, use cases, file formats.

## Interfaces
- Behavior: [spec 12.4](../../docs/spec.md#124-desktop-ui-wails-v3).
- The scenario editor works on client scenarios: [spec 4.6](../../docs/spec.md#46-client-scenario).
- Services bound to the frontend: sources, builds, scenarios, settings, preferences (the language of the interface among them), session, latency, system.
- Events: `session`, `test:result`, `test:done`.
- Flags: `--config-dir`; `--wait-pid` is used by the restart as administrator.
- Rules of frontend work: [frontend/AGENTS.md](frontend/AGENTS.md).
- Design: [frontend/design-system.md](frontend/design-system.md).

## Dependencies
- Imports: `app`, `core`, `adapters`, `wiring`, Wails v3.
- Frontend: Vue, Vue Router, TanStack Vue Query, VueUse, vue-i18n, Lucide, Geist fonts, Vite, `@wailsio/runtime`.
- Imported by: none.

## Invariants
- DSK-1: the client contains no generation logic; it goes through `app`.
- DSK-2: at most one proxy session exists, and it is stopped when the application exits.
- DSK-3: secrets never reach logs, errors, events or browser storage.
- DSK-4: mutating operations are serialized.
- DSK-5: the application never runs as root on Linux (ADR-0013).

## Failure behavior
- The application cannot start -> the error is logged and the process exits.
- Invalid `settings.yaml` -> every use case returns the error until the file is corrected.
- Settings are saved while a session or a test runs -> error.
- A start while another session runs -> error naming the running build.
- The proxy core exits by itself -> event `session` with its error; on Linux with TUN also the `setcap` command.
- The restart as administrator is refused -> error, the application keeps running.

## Code map
- `doc.go`: package description.
- `main.go`: flags, application, window, signals, embedded assets.
- `shell.go`: the tray.
- `holder.go`: the shared use cases, the mutation lock, the DNS cache, shutdown.
- `sources.go`, `builds.go`, `scenarios.go`, `settings.go`, `preferences.go`, `system.go`: services.
- `session.go`: the proxy session and the start flow.
- `latency.go`: the latency test.
- `dto.go`, `scenariodto.go`: types of the frontend and their conversion.
- `platform_windows.go`, `platform_linux.go`, `platform_darwin.go`: rights for TUN, the console on Windows.
- `frontend/src/app/`: entry, providers, root component, router, global styles.
- `frontend/src/pages/`: one screen each.
- `frontend/src/widgets/`: the sidebar with the theme and language controls, the list page.
- `frontend/src/features/appearance/`: the choice of theme and language, shared by the sidebar and the settings.
- `frontend/src/shared/api/`: the calls into Go, their types and events.
- `frontend/src/shared/i18n/`: the languages, the catalogs and the texts of problems.
- `frontend/src/shared/`: `ui` components, `icons`, `theme`, `lib` helpers.
- `frontend/AGENTS.md`, `frontend/design-system.md`: rules for UI work.
- `Taskfile.yml`, `build/`: build and packaging. `build/appicon.png` is a placeholder; the platform icons are generated from it.

## Topics
- `docs/implementation-notes.md`: rules of the scenario editor and limits.
