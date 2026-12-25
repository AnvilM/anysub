---
component: engines
id: ENG
status: skeleton
covers: [engines/**]
---
# engines

## Purpose
Validate and run configs with external `sing-box` and `xray` binaries on desktop.

## Boundaries
- Owns: temporary config files and child processes.
- Does not own: what is in a config.

## Interfaces
- `app.Engine` and `app.Session`: [spec 12.1](../docs/spec.md#121-engine).

## Dependencies
- Imports: `app`, `core`. Separate Go module (ADR-0008); sing-box and Xray packages are never imported.
- Imported by: `clients/cli`, desktop clients.

## Invariants
- ENG-1: a temporary config has mode `0600` and is removed.
- ENG-2: a child process is stopped when the client exits.

## Failure behavior
- Binary not found -> the engine is unavailable; generation still works.
- The process exits by itself -> reported through `Session.Done`.

## Code map
- `execsingbox/doc.go`: sing-box.
- `execxray/doc.go`: Xray.

## Topics
- none
