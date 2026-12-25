---
component: cli
id: CLI
status: skeleton
covers: [clients/cli/**]
---
# cli

## Purpose
The `anysub` command.

## Boundaries
- Owns: arguments, output, exit codes, choice of adapters and engines.
- Does not own: any generation logic.

## Interfaces
- Commands: [spec 11](../../docs/spec.md#11-cli).

## Dependencies
- Imports: `app`, `core`, `adapters`, `engines` (a separate module, ADR-0008).
- Imported by: none.

## Invariants
- CLI-1: the result goes to stdout, warnings and errors to stderr.
- CLI-2: exit code 0 on success, also with warnings, and 1 on error.

## Failure behavior
- Any command before its milestone -> "not implemented", exit code 1.

## Code map
- `main.go`: entry point.

## Topics
- none
