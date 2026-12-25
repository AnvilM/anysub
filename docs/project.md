# Project plan

What the program does is in [spec.md](spec.md). This file holds the order of work and its progress.

## Status

- Skeleton only: component documents and package stubs. No logic.
- Versions and formats are settled: [README.md](../README.md#versions).
- Current step: step 1 of [Core](#core).

## How a step is done

1. Read `MODULE.md` of the components touched and the spec sections of the step.
2. Run `python3 tools/docscheck.py affected <file...>` and read the decisions listed.
3. Write the code and the `// INV` comments.
4. Update what [AGENTS.md](../AGENTS.md#updating-documentation) requires and `Status` here.
5. Run `python3 tools/docscheck.py` and hand over. The owner does the check named in the step.

Steps are done in order. A step starts after the owner has checked the previous one.

## Milestones

The order is that of [spec section 14](spec.md#14-implementation-order). Every milestone ends with an updated `Status`; the owner checks the result.

### Core

Scope: model and core API, `vless://` parser, selector, urltest, `use`, sing-box export. Spec sections [3](spec.md#3-architecture), [6](spec.md#6-link-parsing-coreparse), [7](spec.md#7-selection-language-coreselector), [8](spec.md#8-pipeline), [9](spec.md#9-export).

#### Step 1: model and VLESS parser

- `core/model`: nodes, TLS, reality, transports, protocol settings, request, result, scenario, templates, warnings and warning codes.
- `core/parse`: tag decoding, VLESS parameters, removal of `allowInsecure` from `extra`, one warning per skipped line.
- Watch for IPv6 hosts, links that `url.Parse` rejects, and secrets in warning texts.
- Owner check: real links parse; broken and unsupported lines give warnings without secrets.

#### Step 2: selection language

- `core/selector`: lexer, recursive descent parser, evaluator, property registry, error positions, suggestions for unknown properties.
- Write the glob matcher by hand: `path.Match` gives `/` and `[` a meaning the spec does not.
- Owner check: expressions with precedence, quotes and negation select the expected nodes.

#### Step 3: basic pipeline

- `core/pipeline`: unique tags, `select`, `exclude`, the `urltest` step, `use`.
- Errors for an empty result and for a step that matches nothing.
- Output order never depends on map iteration.

#### Step 4: sing-box export and `Build`

- `core/export`: templates, deep merge of `outbound` with `UseNumber`, placeholder references, tag clashes with the base template.
- `core`: `Build` and the public aliases; `Result.Nodes` without secrets.
- Owner check: the VLESS part of [spec section 13](spec.md#13-worked-example) matches and passes `sing-box check`; two runs give the same bytes.

### Full pipeline

Scope: Shadowsocks, deduplication, compatibility filter, override, detour.

#### Step 5

- Both user info forms of `ss://`; `plugin` from the raw query string.
- Deduplication across sources; the whole [compatibility table](spec.md#91-compatibility) for both targets.
- All `override` actions and `detour`.
- `resolve-dns` in parallel through `Resolver`; warnings come out in node order.
- Owner check: the sing-box part of spec section 13; a detour chain; a `2022-blake3` link; a plugin link; a subscription with refused nodes still builds.

### App and CLI

Scope: YAML storage, subscription import and update, builds, saved selection, CLI without `run` and `test`. Spec sections [4](spec.md#4-storage), [5](spec.md#5-subscriptions-import-and-update-app--adapters), [10](spec.md#10-errors-warnings-writing), [11](spec.md#11-cli).

#### Step 6: ports and adapters

- `app`: ports for storage, download and resolving, plus `Engine` and `Session`.
- `adapters/storeyaml`: strict YAML, atomic writes, mode `0600`. Record why the YAML library is needed.
- `adapters/httpfetch`: redirects, header stripping, gzip, size limit, no URL inside errors.
- `adapters/dns`: DNS over HTTPS.

#### Step 7: use cases and CLI

- Format detection, `source add`, `update`, `remove`, ready configs.
- `build`, `generate`, `nodes`, `scenario`, built-in default scenario and template.
- Saved selection with one DNS cache for both `Build` calls.
- `run` and `test` answer "not implemented".
- Owner check: add a real subscription and build; break its URL and update, the old content stays; file modes are `0600`; no secret appears in any message.

### Xray and links

Scope: Xray and links exporters.

#### Step 8

- Xray: flat outbounds, stream settings, balancers, observatory, `dialerProxy`, `balancerTag`, the prefix warning.
- Links: the encoding rules of [spec section 9.4](spec.md#94-links).
- Owner check: the Xray part of spec section 13 passes `xray run -test`; exported links parse back to the same nodes.

### Engines and latency test

Scope: validate and run external binaries, `run`, `test`. Spec section [12](spec.md#12-engines-latency-test-clients).

#### Step 9: engines

- `engines`: version, validate, start and stop for both cores; temporary config with mode `0600`.
- Root `go.mod`: require and replace `anysub/engines` ([ADR-0008](decisions/ADR-0008.md)).
- Signals and child processes are handled for Windows and for Unix.
- `app`: `validate` in builds; CLI: `run`.
- Owner check: after Ctrl+C no process and no temporary file remains on each desktop system.

#### Step 10: latency test

- `core/probe`: tag list and probe config.
- `app`: free ports, at most 10 requests at once, search for a refused outbound by halves.
- CLI: `test` with `--url`, `--timeout`, `--json`.
- Owner check: one deliberately broken node gets its own error and the others are measured.

### Android prototype

Scope: one `.aar` from `facade` and `libbox`, a VLESS run through `VpnService`, a latency measurement.

#### Step 11

- `facade` with gomobile-compatible types only; the Android build module; one `bind` call with `libbox` of the pinned sing-box version.
- A minimal Kotlin application: `VpnService`, `openTun`, `protect`, latency.
- Needs from the owner: a device and a working server.
- If the owner finds that it does not work on a device, stop and discuss. No UI work starts before this check.

### Desktop UI

Scope: Wails v3 client.

#### Step 12

- Screens are designed with the owner first; then the client over `app` with the same YAML files.
- Check the release state of Wails v3 and record the version in README.md.

### Android client

Scope: Kotlin Compose client over `facade`.

#### Step 13

- Templates with a TUN inbound; latency of a running VPN through `CommandClient.urlTest`.
- GPLv3, under its own name.

## Planned components

| Component | Path | ID | Milestone |
|---|---|---|---|
| facade | facade | FCD | Android prototype |
| desktop | clients/desktop | DSK | Desktop UI |
| android | clients/android | AND | Android prototype |

## Open questions

To be settled during the milestone named; report the answer to the owner.

- App and CLI: choose the YAML library.
- Android prototype: the build method and build tags of `libbox` for the pinned sing-box version.
- Desktop UI: the Wails v3 version.
