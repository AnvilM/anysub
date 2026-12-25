---
component: app
id: APP
status: active
covers: [app/**]
---
# app

## Purpose
Use cases shared by all clients, and the ports that adapters and engines implement.

## Boundaries
- Owns: sources, scenarios, templates, builds and settings as use cases, import and update rules, saved selection, writing the result, running the latency requests.
- Does not own: generation (`core`), storage and network details (`adapters`), process handling (`engines`).

## Interfaces
- `App`: the use cases over the ports a client chooses.
- Ports, among them `Engine` and `Session`: [spec 12.1](../docs/spec.md#121-engine).
- Use cases: [spec 4](../docs/spec.md#4-storage), [spec 5](../docs/spec.md#5-subscriptions-import-and-update-app--adapters).

## Dependencies
- Imports: `core`, standard library.
- Imported by: `adapters`, `engines`, `wiring`, `clients/cli`, `clients/desktop`.

## Invariants
- APP-1: imports only the standard library, `core` and `app`.
- APP-2: a build uses stored subscription content and never downloads a subscription.
- APP-3: on any error the result file is unchanged.
- APP-4: a failed source update keeps the previous content.
- APP-5: the saved selection is matched by the pre-resolve address, port and source (ADR-0003).
- APP-6: the two `Build` calls of one build share DNS answers, so both see the same addresses.
- APP-7: tags are searched for a refused outbound in dependency order.
- APP-8: a session started by a test is always stopped.

## Failure behavior
- Config validation fails -> error with the engine output, the file is not replaced.
- No engine for the target -> warning, the config is not validated.
- A source cannot be downloaded or imported when added -> error, nothing is stored.
- Updating all sources -> failures do not stop the others; the error joins them.
- Saved selection not found -> warning, the saved one is kept.
- Ready config next to other sources -> warning, the config source is skipped.
- A URL of `generate` fails -> warning, the source is skipped; none left -> error.
- The selection cannot be saved after the result is written -> error.
- Run or test of `links`, or without an engine for the target -> error before anything is generated or written.
- Run without building and no result file -> error.
- A source cannot be downloaded or stored when edited -> error, the previous settings and content are kept.
- An invalid scenario or template is saved -> error, nothing is stored.
- A scenario that a build uses, or a template that a scenario names, is deleted -> error naming the users.
- A scenario cannot be read while a template is deleted -> error, the template is kept.
- Test: an outbound the core refuses, and each that depends on it -> its own error in its result, the others are measured.
- Test: the probe config is refused without any tested outbound -> error with the output of the core.
- Test: the probe session ends before it is ready -> one more start with new ports, then error.
- Test: a request fails or times out -> the error in the result of that outbound.

## Code map
- `doc.go`: package description.
- `app.go`: `App` and the choice of an engine.
- `ports.go`: storage and download ports.
- `engine.go`: `Engine` and `Session`.
- `model.go`: sources, builds, scenarios, settings and names.
- `format.go`: subscription format detection and import.
- `sources.go`: source use cases.
- `scenarios.go`: scenario and template use cases, preview of an unsaved scenario.
- `builds.go`: adding, updating, listing and removing builds, clearing the selection.
- `settings.go`: settings use cases and the state of the engines.
- `tun.go`: detection of a TUN inbound.
- `build.go`: loading the inputs of a build and generating.
- `default.go`: the default scenario.
- `dnscache.go`: the DNS cache of one build.
- `selection.go`: choice and matching of the selected outbound.
- `output.go`: running a build, validation and writing.
- `generate.go`: `Preview` and `Generate`.
- `run.go`: `StartBuild`.
- `latency.go`: `Test` and the search for refused outbounds.
- `measure.go`: `Measure`, the latency requests.
- `ports_free.go`: free ports and the wait for a session.

## Topics
- none
