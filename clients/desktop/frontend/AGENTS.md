# Desktop frontend: agent guide

The repository rules in [AGENTS.md](../../../AGENTS.md) apply and override this file. Read [MODULE.md](../MODULE.md) before changing anything.

## Scope
The interface of the desktop client over the use cases of `app`. Behavior is in [spec 12.4](../../../docs/spec.md#124-desktop-ui-wails-v3). Screens and features that the spec or the owner did not ask for are not added.

## Design
[design-system.md](design-system.md) is the single authority for all design and UI work. The whole design MUST follow it completely. It is the written form of the owner's mockup, which wins on any disagreement: then the document is fixed.
- Read it before any UI change; when code and the document disagree, the document wins.
- Global CSS is only `src/app/styles/{tokens,base}.css`: copies of the "Ready-made code" section. Change the document first, then the copies.
- Styles of a component or a page are written in its `<style scoped>`, never in a global file. They use tokens only.
- Before finishing, go through "Definition of Done" by reading the code; the owner checks the result.

## Stack
Vue 3 (`<script setup>`, TypeScript), Vite, Vue Router, TanStack Vue Query, VueUse, Lucide, `vue-i18n`, `@wailsio/runtime`.
Use an existing library before writing your own solution. Components of `shared/ui` come before new ones.

## Architecture
Feature-Sliced Design, laid out as in the "Architecture" section of the design system. A layer imports only from the layers below it; slices of one layer do not import each other; a slice or a `shared` segment is imported through its `index.ts`. Layers are not created empty.

## Wails
- Go is reached only through generated bindings (`frontend/bindings`, not committed, never edited). Only `shared/api` and the `api/` segment of a slice import them; the rest of the code takes what these export.
- A service is a Go type in `clients/desktop`, registered in `Options.Services`; it calls `app` and holds no logic of its own.
- Calls to Go are Vue Query queries and mutations. Long work (a running core, a latency test) reports through Wails events.
- No `fetch` or other network requests from the webview, and no remote assets: everything is bundled.
- No `localStorage` or other browser storage for data or preferences: `desktop.yaml` holds preferences.
- Use the Wails runtime for the clipboard, dialogs and opening links, not the browser APIs.
- Secrets are shown only where the user asked for them and never reach logs, errors or events.
- Routes use hash history: the assets are embedded.

## Language
Code is in English. The interface is in Russian and English; user-visible strings are only in the catalogs of `src/shared/i18n/locales`.
