---
component: app
id: APP
status: skeleton
covers: [app/**]
---
# app

## Purpose
Use cases shared by all clients, and the ports that adapters and engines implement.

## Boundaries
- Owns: sources, scenarios and builds as use cases, import and update rules, saved selection, writing the result, running the latency requests.
- Does not own: generation (`core`), storage and network details (`adapters`), process handling (`engines`).

## Interfaces
- Ports, among them `Engine` and `Session`: [spec 12.1](../docs/spec.md#121-engine).
- Use cases: [spec 4](../docs/spec.md#4-storage), [spec 5](../docs/spec.md#5-subscriptions-import-and-update-app--adapters).

## Dependencies
- Imports: `core`, standard library.
- Imported by: `adapters`, `engines`, `clients/cli`.

## Invariants
- APP-1: imports only the standard library, `core` and `app`.
- APP-2: a build uses stored subscription content and never downloads a subscription.
- APP-3: on any error the result file is unchanged.
- APP-4: a failed source update keeps the previous content.
- APP-5: the saved selection is matched by the pre-resolve address, port and source (ADR-0003).
- APP-6: the two `Build` calls of one build share DNS answers, so both see the same addresses.

## Failure behavior
- Config validation fails -> error with the engine output, the file is not replaced.
- No engine for the target -> warning, the config is not validated.

## Code map
- `doc.go`: package description.

## Topics
- none
