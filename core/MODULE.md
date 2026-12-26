---
component: core
id: COR
status: active
covers: [core/**]
---
# core

## Purpose
Turns decoded subscriptions, a scenario and templates into a config or links, and derives the latency probe config.

## Boundaries
- Owns: the node model, link parsing, the selection language, the pipeline, exporters, the probe config.
- Does not own: files, network, YAML, processes, printing, anything remembered between calls.

## Interfaces
- `Build(ctx, Request) (Result, error)` and `Check(Scenario) error`: [spec 3.1](../docs/spec.md#31-core-api).
- `Nodes(ctx, Request, expressions) (NodeList, error)`: the available nodes of a request, [spec 3.1](../docs/spec.md#31-core-api).
- Probe (`core/probe`): the tags to test, the probe config and the exclusion of outbounds: [spec 12.2](../docs/spec.md#122-latency-test).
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
- COR-13: an inbound or routing rule is added only when `use` selects an existing outbound (ADR-0009).
- COR-14: `Nodes` gives the same tags as `Build` for the same request.

## Failure behavior
- Broken or unsupported link -> warning, the line is skipped.
- Duplicate node or node the target refuses -> warning, the node is dropped.
- `Build` returns the warnings also together with an error; output and nodes are then empty.
- Xray member tag that is a prefix of a tag outside its group -> warning.
- `use` or a group that conflicts with an inbound or `observatory` of the base template -> error.
- Invalid template, `resolve-dns` without a resolver, cancelled context -> error.
- urltest or detour step with `links` -> warning, the step is skipped.
- No nodes, a step matching nothing, unknown property or action -> error.
- `use` names no outbound -> warning, no inbound or rule is added.
- DNS failure in `resolve-dns` -> warning, the domain stays.
- `Nodes`: a wrong expression or an unknown target -> error; no nodes is not an error.
- Probe: a repeated tag, a balancer without a tag or a part of the config with a wrong JSON type -> error.
- Probe: a reference to a missing outbound -> ignored, the proxy core judges it.

## Code map
- `build.go`: `Build`, the order of the whole generation.
- `nodes.go`: `Nodes`.
- `types.go`: aliases of the public types.
- `model/node.go`: nodes and protocol settings.
- `model/request.go`: request, result and resolver.
- `model/scenario.go`: scenario and templates.
- `model/warning.go`: warnings and warning codes.
- `parse/parse.go`: subscription lines to nodes.
- `parse/uri.go`: splitting of links and queries.
- `parse/tag.go`: tag decoding and default tags.
- `parse/vless.go`: `vless` links.
- `parse/shadowsocks.go`: `ss` links.
- `selector/lexer.go`: tokens of an expression.
- `selector/parser.go`: `Compile`.
- `selector/properties.go`: the property registry.
- `selector/eval.go`: evaluation of a compiled expression.
- `selector/glob.go`: glob matching.
- `selector/suggest.go`: suggestions for unknown properties.
- `selector/errors.go`: expression errors with a position.
- `pipeline/compile.go`: scenario validation and compilation.
- `pipeline/pipeline.go`: `Run`, the order of the stages.
- `pipeline/dedup.go`: duplicate nodes.
- `pipeline/tags.go`: unique tags.
- `pipeline/compat.go`: the compatibility filter.
- `pipeline/compat_values.go`: checks of single values.
- `pipeline/filter.go`: `select` and `exclude`.
- `pipeline/steps.go`: the steps.
- `pipeline/urltest.go`: urltest groups.
- `pipeline/detour.go`: `detour` steps.
- `pipeline/override.go`: `override` steps.
- `pipeline/resolve.go`: `resolve-dns`.
- `pipeline/use.go`: the outbound named by `use`.
- `export/template.go`: decoding of the templates.
- `export/merge.go`: deep merge.
- `export/singbox.go`: groups and the assembly of a sing-box config.
- `export/singbox_node.go`: sing-box outbounds of nodes.
- `export/singbox_use.go`: the inbound and rule of `use`.
- `export/xray.go`: balancers, the observatory and the assembly of an Xray config.
- `export/xray_node.go`: Xray outbounds of nodes.
- `export/xray_use.go`: the inbound and rule of `use` for Xray.
- `export/links.go`: the list of links.
- `probe/doc.go`: package description.
- `probe/config.go`: the entries of a finished config and their dependencies.
- `probe/tags.go`: the tags to test, in dependency and in config order.
- `probe/build.go`: the probe config.
- `probe/prune.go`: exclusion of outbounds with their dependents.
- `internal/jsonobj/jsonobj.go`: decoding and encoding of JSON configs.

## Topics
- none
