# Project plan

What the program does is in [spec.md](spec.md). This file holds the order of work and its progress.

## Status

- Skeleton only: component documents, package stubs, dependency test, acceptance fixtures. No logic.
- Current milestone: [Core](#core).

## Milestones

The order is that of [spec section 14](spec.md#14-implementation-order). Every milestone ends with passing tests and an updated `Status`.

### Core

- Scope: model and core API, `vless://` parser, selector, urltest, `use`, sing-box export. Spec sections [3](spec.md#3-architecture), [6](spec.md#6-link-parsing-coreparse), [7](spec.md#7-selection-language-coreselector), [8](spec.md#8-pipeline), [9](spec.md#9-export).
- Done when: the NL-1 part of the [acceptance example](spec.md#13-acceptance-test-example) passes; the whole example needs Shadowsocks and passes in the next milestone.

### Full pipeline

- Scope: Shadowsocks, deduplication, compatibility filter, override, detour.
- Done when: `testdata/acceptance` passes as a golden test, with and without `use: DE-1`.

### App and CLI

- Scope: YAML storage, subscription import and update, builds, saved selection, CLI without `run` and `test`. Spec sections [4](spec.md#4-storage), [5](spec.md#5-subscriptions-import-and-update-app--adapters), [10](spec.md#10-errors-warnings-writing), [11](spec.md#11-cli).
- Done when: a build from a local test HTTP server writes the file atomically; a failed update keeps the old content.

### Xray and links

- Scope: Xray and links exporters.
- Done when: golden files pass and links round-trip.

### Engines and latency test

- Scope: validate and run external binaries, `run`, `test`. Spec section [12](spec.md#12-engines-latency-test-clients).
- Done when: golden configs pass `sing-box check` and `xray run -test`; the test reports every outbound.

### Android prototype

- Scope: one `.aar` from `facade` and `libbox`, a VLESS run through `VpnService`, a latency measurement.
- Done when: it works on a device. If it does not, stop and discuss with the owner.

### Desktop UI

- Scope: Wails v3 client. Screens are designed with the owner first.

### Android client

- Scope: Kotlin Compose client over `facade`.

## Planned components

| Component | Path | ID | Milestone |
|---|---|---|---|
| facade | facade | FCD | Android prototype |
| desktop | clients/desktop | DSK | Desktop UI |
| android | clients/android | AND | Android prototype |

## Open checks

To be settled during the milestone named; report the result to the owner.

- Core: choose the sing-box version, record it in `README.md`, verify [spec section 9](spec.md#9-export) against its documentation.
- Full pipeline: the Shadowsocks plugin format of that version.
- Xray and links: choose the Xray version, verify TLS fields.
- Engines: whether `sing-box check` and `xray run -test` catch a detour cycle and a missing outbound reference.
- Engines: whether a probe rule with `balancerTag` works with the kept `observatory`.
- Android prototype: whether `CommandClient.urlTest` can measure every outbound of a running config.
