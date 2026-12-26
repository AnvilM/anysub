---
component: adapters
id: ADP
status: active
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
- `DesktopPrefs`, outside the `app` ports: [spec 4.5](../docs/spec.md#45-desktopyaml).
- DNS over HTTPS request format: [spec 4.4](../docs/spec.md#44-settingsyaml).
- Client scenario files and the text of a generated scenario: [spec 4.6](../docs/spec.md#46-client-scenario).
- Download: [spec 5](../docs/spec.md#5-subscriptions-import-and-update-app--adapters).

## Dependencies
- Imports: `app`, `core`. `storeyaml` also imports `go.yaml.in/yaml/v3` (ADR-0010).
- Imported by: `wiring`.

## Invariants
- ADP-1: unknown YAML fields are an error.
- ADP-2: files are created with mode `0600` and replaced atomically.
- ADP-3: a redirect to another origin drops credentials, `X-HWID` and source headers.
- ADP-4: the downloaded and the decompressed size are bounded.
- ADP-5: the DNS cache keeps only successful answers and gives one address per host until it is reset.

## Failure behavior
- HTTP error, timeout or oversized answer -> the import fails and nothing is stored.
- Invalid YAML, unknown field or second document -> error naming only the file and line.
- Missing configuration file -> empty list or default settings.
- A value of `desktop.yaml` that the client cannot use -> error.
- No DNS over HTTPS endpoint answers -> error.

## Code map
- `storeyaml/store.go`: the store and strict YAML decoding.
- `storeyaml/templates.go`: template files.
- `storeyaml/client.go`: client scenario files.
- `storeyaml/desktop.go`: preferences of the desktop client.
- `storeyaml/settings.go`: settings and their defaults.
- `storeyaml/sources.go`: the list of sources.
- `storeyaml/builds.go`: the list of builds.
- `storeyaml/scenario.go`: scenario files and their paths.
- `storeyaml/content.go`: stored subscription content.
- `storeyaml/write.go`: atomic writes.
- `httpfetch/fetch.go`: subscription download.
- `dns/doh.go`: DNS over HTTPS resolver.
- `dns/cache.go`: DNS answers kept between builds, for a client that keeps running.

## Topics
- none
