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
- Owns: sources, scenarios and client scenarios, the generator, templates, builds and settings as use cases, import and update rules, saved selection, writing the result, running the latency requests.
- Does not own: generation (`core`), storage and network details (`adapters`), process handling (`engines`).

## Interfaces
- `App`: the use cases over the ports a client chooses.
- Ports, among them `Engine` and `Session`: [spec 12.1](../docs/spec.md#121-engine).
- Client scenario: [spec 4.6](../docs/spec.md#46-client-scenario), ADR-0015, ADR-0016.
- Problems of a client scenario carry stable codes and arguments, so that an interface can localize them.
- Use cases: [spec 4](../docs/spec.md#4-storage), [spec 5](../docs/spec.md#5-subscriptions-import-and-update-app--adapters).

## Dependencies
- Imports: `core`, standard library.
- Imported by: `adapters`, `engines`, `wiring`, `clients/cli`.

## Invariants
- APP-1: imports only the standard library, `core` and `app`.
- APP-2: a build uses stored subscription content and never downloads a subscription.
- APP-3: on any error the result file is unchanged.
- APP-4: a failed source update keeps the previous content.
- APP-5: the saved selection is matched by the pre-resolve address, port and source (ADR-0003).
- APP-6: the two `Build` calls of one build share DNS answers, so both see the same addresses.
- APP-7: tags are searched for a refused outbound in dependency order.
- APP-8: a session started by a test is always stopped.
- APP-9: the scenario generated from a client scenario is never stored (ADR-0015).
- APP-10: an unresolved `use` or route of a client scenario is an error.
- APP-11: the same client scenario and nodes give the same scenario (ADR-0016).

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
- An invalid scenario is saved -> error, nothing is stored.
- A scenario that a build uses is deleted -> error naming the builds.
- A name is used by a scenario and a client scenario -> error on every use.
- A client scenario whose `use` or route has no outbound, or whose routes form a loop -> error, the file is not replaced.
- A name of a client scenario matches nothing, a group is empty, a named source is not in the build -> warning.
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
- `scenarios.go`: use cases of both kinds of scenarios, template checks.
- `builds.go`: adding, updating, listing and removing builds.
- `settings.go`: settings use cases and the state of the engines.
- `tun.go`: detection of a TUN inbound.
- `client.go`: the types of a client scenario and its problems.
- `editor.go`: outbounds for an editor, analysis of a draft, reading and saving a client scenario.
- `clientcheck.go`: validation of a client scenario.
- `clientgen.go`: the generator of a scenario.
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
