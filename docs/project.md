# Project plan

What the program does is in [spec.md](spec.md). This file holds the order of work and its progress.

## Status

- Skeleton only: component documents and package stubs. No logic.
- Current milestone: [Core](#core).

## Milestones

The order is that of [spec section 14](spec.md#14-implementation-order). Every milestone ends with an updated `Status`; the owner checks the result.

### Core

- Scope: model and core API, `vless://` parser, selector, urltest, `use`, sing-box export. Spec sections [3](spec.md#3-architecture), [6](spec.md#6-link-parsing-coreparse), [7](spec.md#7-selection-language-coreselector), [8](spec.md#8-pipeline), [9](spec.md#9-export).

### Full pipeline

- Scope: Shadowsocks, deduplication, compatibility filter, override, detour.

### App and CLI

- Scope: YAML storage, subscription import and update, builds, saved selection, CLI without `run` and `test`. Spec sections [4](spec.md#4-storage), [5](spec.md#5-subscriptions-import-and-update-app--adapters), [10](spec.md#10-errors-warnings-writing), [11](spec.md#11-cli).

### Xray and links

- Scope: Xray and links exporters.

### Engines and latency test

- Scope: validate and run external binaries, `run`, `test`. Spec section [12](spec.md#12-engines-latency-test-clients).

### Android prototype

- Scope: one `.aar` from `facade` and `libbox`, a VLESS run through `VpnService`, a latency measurement.
- If the owner finds that it does not work on a device, stop and discuss.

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

## Open questions

To be settled during the milestone named; report the answer to the owner.

- Core: choose the sing-box version, record it in `README.md`, compare [spec section 9](spec.md#9-export) with its documentation.
- Full pipeline: the Shadowsocks plugin format of that version.
- Xray and links: choose the Xray version, compare the TLS fields with its documentation.
