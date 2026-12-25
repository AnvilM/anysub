---
component: core
id: COR
status: skeleton
covers: [core/**]
---
# core

## Purpose
Turns decoded subscriptions, a scenario and templates into a config or links, and derives the latency probe config.

## Boundaries
- Owns: the node model, link parsing, the selection language, the pipeline, exporters, the probe config.
- Does not own: files, network, YAML, processes, printing, anything remembered between calls.

## Interfaces
- `Build(ctx, Request) (Result, error)`: [spec 3.1](../docs/spec.md#31-core-api).
- Probe: [spec 12.2](../docs/spec.md#122-latency-test).
- Formats and compatibility limits: [spec 9](../docs/spec.md#9-export).

## Dependencies
- Imports: the Go standard library only.
- Imported by: every other component.

## Invariants
- COR-1: imports only the standard library and `core`; no file or log packages, no network input or output, no global state.
- COR-2: the pipeline order is parse, dedup, compatibility filter, select and exclude, steps, export.
- COR-3: for one field the last `override` wins; for detour the first rule wins.
- COR-4: `resolve-dns` changes only a `server` that is not an IP and keeps the original address.
- COR-5: `tls-insecure` is never read from a link, including `extra`, and never written to a link (ADR-0002).
- COR-6: an Xray config never contains `allowInsecure` (ADR-0001).
- COR-7: the base template is preserved as is, including unknown fields and empty `{}`.
- COR-8: the probe config is derived from the finished config and covers every outbound (ADR-0004).
- COR-9: an encoded link tag decodes back to the same tag, including `+` and Base64-looking tags.
- COR-10: a node the pinned core is known to reject never reaches the output (ADR-0005, ADR-0007).
- COR-11: types and warning codes shared by the packages are declared in `core/model`; package `core` only aliases them.
- COR-12: an Xray balancer has the `leastPing` strategy unless the scenario sets another (ADR-0006).

## Failure behavior
- Broken or unsupported link -> warning, the line is skipped.
- No nodes, a step matching nothing, unknown property or action -> error.
- DNS failure in `resolve-dns` -> warning, the domain stays.

## Code map
- `model/doc.go`: nodes, protocol settings and the other shared types.
- `parse/doc.go`: subscription lines to nodes.
- `selector/doc.go`: selection language.
- `pipeline/doc.go`: dedup, filters, steps, `use`.
- `export/doc.go`: sing-box, Xray and links exporters.
- `probe/doc.go`: latency probe config.

## Topics
- none
