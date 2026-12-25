---
component: cli
id: CLI
status: active
covers: [clients/cli/**]
---
# cli

## Purpose
The `anysub` command.

## Boundaries
- Owns: arguments, output, exit codes, choice of adapters and engines.
- Does not own: any generation or storage logic.

## Interfaces
- Commands: [spec 11](../../docs/spec.md#11-cli).

## Dependencies
- Imports: `app`, `core`, `adapters`, `engines` (a separate module, ADR-0008).
- Imported by: none.

## Invariants
- CLI-1: the result goes to stdout, warnings and errors to stderr.
- CLI-2: exit code 0 on success, also with warnings, and 1 on error.

## Failure behavior
- No binary for an engine -> only `run` and `test` of its target fail; a build warns that the config is not validated.
- `run`: the proxy core exits by itself -> exit code 1; Ctrl+C or a termination signal -> the core is stopped, exit code 0.
- `test`: failed outbounds -> exit code 0.
- Unknown command or wrong arguments -> error that does not repeat argument values.
- Interrupt, termination or hangup signal -> the context is cancelled.

## Code map
- `main.go`: entry point, dispatch and wiring.
- `flags.go`: flag parsing and usage errors.
- `print.go`: usage, warnings and errors.
- `source.go`: source commands.
- `scenario.go`: scenario commands.
- `build.go`: build commands and JSON output.
- `generate.go`: `generate`.
- `nodes.go`: `nodes`.
- `run.go`: `run`.
- `latency.go`: `test`.

## Topics
- none
