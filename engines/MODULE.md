---
component: engines
id: ENG
status: active
covers: [engines/**]
---
# engines

## Purpose
Validate and run configs with external `sing-box` and `xray` binaries on desktop.

## Boundaries
- Owns: temporary config files, child processes and the redaction of their output.
- Does not own: what is in a config.

## Interfaces
- `app.Engine` and `app.Session`: [spec 12.1](../docs/spec.md#121-engine).

## Dependencies
- Imports: `app`, `core`, the Go standard library; Windows APIs through `syscall`. Separate Go module (ADR-0008); sing-box and Xray packages are never imported.
- Imported by: `wiring`.

## Invariants
- ENG-1: a temporary config has mode `0600` and is removed.
- ENG-2: a child process is stopped when the client exits.
- ENG-3: output of a proxy core is redacted (ADR-0011).

## Failure behavior
- Binary not found -> the engine is unavailable; generation still works.
- The process exits by itself -> reported through `Session.Done`, with the last lines of its output if it failed.
- Validation fails -> error with the output of the core; its last line comes first.
- The config is not valid JSON -> error, nothing is run: its output could not be redacted.
- The process does not exit when asked -> it is killed.
- Linux kills the child of a client that dies, Windows closes its job. Other Unix systems have neither: a client killed with `SIGKILL` leaves the child running.
- A client that is killed leaves the temporary config behind.

## Code map
- `execsingbox/engine.go`: the sing-box engine.
- `execxray/engine.go`: the Xray engine.
- `internal/proc/runner.go`: one-shot commands and the start of a process.
- `internal/proc/session.go`: a running core.
- `internal/proc/redact.go`: secrets of a config.
- `internal/proc/output.go`: bounded output and log lines.
- `internal/proc/tempconfig.go`: the temporary config.
- `internal/proc/process_linux.go`: process control on Linux.
- `internal/proc/process_unix.go`: process control on other Unix systems.
- `internal/proc/process_windows.go`: process control, hidden child windows and the job object on Windows.

## Topics
- none
