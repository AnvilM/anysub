---
component: wiring
id: WIR
status: active
covers: [clients/internal/wiring/**]
---
# wiring

## Purpose
The ports and engines of the Go clients, wired to the use cases.

## Boundaries
- Owns: choice of adapters and engines, the default configuration directory.
- Does not own: use cases, flags, output.

## Interfaces
- `Dir` and `Open`: [spec 4](../../../docs/spec.md#4-storage).

## Dependencies
- Imports: `app`, `adapters`, `engines`.
- Imported by: `clients/cli`, `clients/desktop`.

## Invariants
- none

## Failure behavior
- No user configuration directory and no override -> error.
- Invalid `settings.yaml` -> error, nothing is wired.
- A binary of an engine is not found -> the engine is left out.

## Code map
- `doc.go`: package description.
- `wiring.go`: `Dir` and `Open`.

## Topics
- none
