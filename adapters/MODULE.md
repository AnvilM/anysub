---
component: adapters
id: ADP
status: skeleton
covers: [adapters/**]
---
# adapters

## Purpose
Implementations of the `app` ports: YAML storage, HTTP download, DNS resolving.

## Boundaries
- Owns: file formats on disk, download rules, DoH.
- Does not own: when to download or write; `app` decides.

## Interfaces
- Storage: [spec 4](../docs/spec.md#4-storage).
- DNS over HTTPS request format: [spec 4.4](../docs/spec.md#44-settingsyaml).
- Download: [spec 5](../docs/spec.md#5-subscriptions-import-and-update-app--adapters).

## Dependencies
- Imports: `app`, `core`. A YAML library is the first expected third-party dependency.
- Imported by: clients.

## Invariants
- ADP-1: unknown YAML fields are an error.
- ADP-2: files are created with mode `0600` and replaced atomically.
- ADP-3: a redirect to another origin drops credentials, `X-HWID` and source headers.
- ADP-4: the downloaded and the decompressed size are bounded.

## Failure behavior
- HTTP error, timeout or oversized answer -> the import fails and nothing is stored.

## Code map
- `storeyaml/doc.go`: YAML files of the config directory.
- `httpfetch/doc.go`: subscription download.
- `dns/doc.go`: resolver.

## Topics
- none
