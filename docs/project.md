# Project plan

What the program does is in [spec.md](spec.md). This file holds the order of work and its progress.

## Status

- Done: step 1, [Core](#core); step 2, [App, CLI, Xray and links](#app-cli-xray-and-links); step 3, [Engines and latency test](#engines-and-latency-test).
- Implemented, waiting for the owner's check: [step 4a](#step-4a), the client scenario, and step 4, [Desktop UI](#desktop-ui).
- Versions and formats are settled: [README.md](../README.md#versions).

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

Scope: model and core API, `vless://` and `ss://` parsers, selector, deduplication, compatibility filter, urltest, override, detour, `use`, sing-box export. Spec sections [3](spec.md#3-architecture), [6](spec.md#6-link-parsing-coreparse), [7](spec.md#7-selection-language-coreselector), [8](spec.md#8-pipeline), [9](spec.md#9-export).

#### Step 1

Status: done.

- `core`: the generation engine for a sing-box config, with `Build` and the public aliases.

### App, CLI, Xray and links

Scope: Xray and links exporters, ports, YAML storage, HTTP download, DNS over HTTPS, use cases, CLI without `run` and `test`. Spec sections [3](spec.md#3-architecture), [4](spec.md#4-storage), [5](spec.md#5-subscriptions-import-and-update-app--adapters), [8](spec.md#8-pipeline), [9](spec.md#9-export), [10](spec.md#10-errors-warnings-writing), [11](spec.md#11-cli).

#### Step 2

Status: done.

- `core`: Xray export (flat outbounds, stream settings, balancers, observatory, `dialerProxy`, `balancerTag`, the prefix warning), links export, `Check`.
- `app`: ports for storage, download and resolving, `Engine` and `Session`, use cases, built-in default scenario, saved selection with one DNS cache for both `Build` calls.
- `adapters`: strict YAML with atomic writes and mode `0600`, subscription download, DNS over HTTPS.
- `cli`: the commands of spec section 11 except `run` and `test`.
- Owner check:
  - real links parse; broken and unsupported lines warn without secrets;
  - selection expressions with precedence, quotes and negation select the expected nodes;
  - both sing-box outputs of [spec section 13](spec.md#13-worked-example) match and pass `sing-box check`;
  - both Xray outputs of spec section 13 match and pass `xray run -test`;
  - a detour chain, a `2022-blake3` link and a plugin link work; refused nodes do not block a build;
  - exported links parse back to the same nodes;
  - two runs give the same bytes;
  - add a real subscription and build; break its URL and update: the old content stays;
  - the saved selection survives a subscription update;
  - file modes are `0600`; no secret appears in any message.

### Engines and latency test

Scope: validate and run external binaries, `run`, `test`. Spec section [12](spec.md#12-engines-latency-test-clients).

#### Step 3

Status: done.

- `engines`: version, validate, start and stop for both cores; temporary config with mode `0600`.
- Root `go.mod`: require and replace `anysub/engines` ([ADR-0008](decisions/ADR-0008.md)).
- Signals and child processes are handled for Windows and for Unix.
- `app`: `validate` in builds; CLI: `run`.
- `core/probe`: tag list and probe config.
- `app`: free ports, at most 10 requests at once, search for a refused outbound by halves.
- CLI: `test` with `--url`, `--timeout`, `--json`.
- Owner check:
  - a valid build passes `sing-box check` and `xray run -test` through `build run`; a broken template fails the build and keeps the old file;
  - without a binary the build succeeds with `not-validated`;
  - `run` starts both cores; `--no-build` starts the existing file;
  - after Ctrl+C, and after closing the terminal, no process and no temporary file remains on each desktop system;
  - `test` measures every node, group and template outbound of both targets;
  - one deliberately broken node gets its own error, its dependents too, and the others are measured;
  - no UUID, password or key appears in logs or errors.

### Client scenario

Scope: spec section [4.6](spec.md#46-client-scenario) and `core.Nodes` of section [3.1](spec.md#31-core-api).

#### Step 4a

Status: implemented, waiting for the owner's check.

- `core`: `Name`, `Occurrence`, `Security`, `Transport` of nodes; `Nodes`; three warning codes.
- `app`: the types, the generator, its place in `loadScenario`, editor use cases.
- `adapters`: storage of client scenarios and the text of a generated scenario.
- `cli`: both kinds in `scenario list` and `scenario check`; the new fields in JSON output.
- Owner check:
  - the ordinary scenarios of [spec section 13](spec.md#13-worked-example) give the bytes shown there;
  - a client scenario builds with sing-box and Xray and passes validation;
  - `all` with an exclusion takes a new node after an update, `only` does not;
  - a renamed node gives `ref-missing`; an empty group gives `group-empty`;
  - a missing `use` or route target fails the build and keeps the old file.

### Desktop UI

Scope: Wails v3 client with a Vue frontend over `app`, with the same YAML files. Spec sections [4.5](spec.md#45-desktopyaml), [12.4](spec.md#124-desktop-ui-wails-v3).

#### Step 4

Status: implemented, waiting for the owner's check.

- A Wails v3 project with a Vue frontend, the design system and shared components.
- Services over `app`, the screens in Russian and English, the DNS cache of `adapters/dns`. Notes: [implementation-notes.md](../clients/desktop/docs/implementation-notes.md).
- Owner check:
  - `go mod tidy` in `clients/desktop`, then `wails3 build`; the CLI still builds;
  - the CLI and the application see the same sources, builds and selection;
  - quitting and a termination signal leave no core process;
  - no secret appears in logs or errors;
  - both themes and both languages in all three layouts.

### Android prototype

Scope: one `.aar` from `facade` and `libbox`, a VLESS run through `VpnService`, a latency measurement.

#### Step 5

- `facade` with gomobile-compatible types only; the Android build module; one `bind` call with `libbox` of the pinned sing-box version.
- A minimal Kotlin application: `VpnService`, `openTun`, `protect`, latency.
- Needs from the owner: a device and a working server.
- If the owner finds that it does not work on a device, stop and discuss.

### Android client

Scope: Kotlin Compose client over `facade`.

#### Step 6

- TUN through `use`; latency of a running VPN through `CommandClient.urlTest`.
- GPLv3, under its own name.

## Planned components

| Component | Path | ID | Milestone |
|---|---|---|---|
| facade | facade | FCD | Android prototype |
| android | clients/android | AND | Android prototype |

## Open questions

To be settled during the milestone named; report the answer to the owner.

- Android prototype: the build method and build tags of `libbox` for the pinned sing-box version.
