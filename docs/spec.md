# sing-box / Xray config generator: implementation specification

This document is self-contained: no access to other projects or conversations is needed.

## 1. Task

The utility takes subscriptions (URLs that return `vless://` and `ss://` links), applies the rules of a "scenario" to the nodes and produces a sing-box config, an Xray config or a list of links.

Requirements:

- Platforms: Windows, Linux, macOS (CLI and UI with all functionality) and Android (partial: sing-box only). iOS is not supported.
- Clients may be entirely different and share one independent core.
- The UI and CLI not only generate configs but also run them and measure the latency of all outbounds.
- Maximum configuration flexibility: filters, field changes, urltest groups, detour, custom templates.
- Subscriptions and scenarios are stored separately and combine freely.

### 1.1. Terms

| Term | Meaning |
|---|---|
| Source | a named subscription: URL, download settings and a stored copy of the content |
| Node | one proxy server from a subscription (VLESS or Shadowsocks) |
| urltest group | an outbound that picks the member with the lowest latency by itself. In Xray it corresponds to a balancer and an observatory |
| Outbound | any element of the `outbounds` array of the resulting config: a node, a urltest group or an outbound of the base template (for example `direct`) |
| Scenario | the rules that turn nodes into a config: target, templates, filters, steps |
| Client scenario | a higher level description (groups, per-node settings) from which `app` generates a scenario before every build (section 4.6) |
| Build | the pair "list of sources + scenario" and the path of the result |
| `target` | what is produced: a `sing-box` config, an `xray` config or a `links` list |
| detour | an intermediate outbound through which a node connects |
| `server`, `port` | address (domain or IP) and port of the node's server |
| `sni` | server name sent in the TLS handshake |
| `host` | Host header of the ws or xhttp transport |

## 2. Accepted decisions

- Language: Go (current stable version).
- Desktop UI: Wails v3. Android: Kotlin (Compose), as in the official client SagerNet/sing-box-for-android.
- `core` and `app` **do not link** sing-box or Xray packages. Model, parsers and exporters are our own. On desktop the proxy cores run as external binaries.
- The only exception: the Android build module includes `libbox` (from `experimental/libbox` of the sing-box repository). Therefore the Android application is distributed under GPLv3.
- On Android only sing-box is run and tested. Xray configs and links can be generated there. XHTTP nodes are dropped from sing-box configs.
- Storage: YAML files. No database is needed.
- A scenario has exactly one `target`: `sing-box`, `xray` or `links`.
- Scenarios contain no URLs. Conditions, loops and scenario inheritance are not needed.

## 3. Architecture

```
core/               generation; Go standard library only
  model/ parse/ selector/ pipeline/ export/ probe/
app/                use cases and interfaces (ports); imports only core
adapters/           store-yaml, http, dns
engines/            exec-singbox, exec-xray (desktop)
facade/             stable API for non-Go clients
clients/internal/wiring/   ports and engines shared by the Go clients
clients/cli/        Go → app
clients/desktop/    Wails → app; separate Go module
clients/android/    Kotlin → facade; also holds the Go build module (facade + libbox)
```

Dependency rules:

- `core` imports nothing else from the project and no external libraries; `app` imports only `core`.
- `adapters` and `engines` implement the interfaces of `app`. A client chooses at startup which ones to connect.
- `engines`, `clients/desktop` and the Android module are separate Go modules (one `go.work`), so that their dependencies stay out of `core`, `app` and `adapters`. The CLI links `engines`; see [ADR-0008](decisions/ADR-0008.md).
- `core` may use `net/netip` and `net/url`, which only parse values. It does no network input or output.
- Types shared by the `core` packages (request, result, scenario, templates, node, warning and the warning codes) are declared in `core/model`. The root package `core` exposes the public ones as type aliases and constants, because `core` imports its subpackages and they cannot import it back.
- Clients contain no generation logic.

**`core` reads no files, does no networking, does not print, does not prompt and holds no global state.** An adapter parses YAML; the core receives ready structures.

### 3.1. Core API

```go
func Build(ctx context.Context, req Request) (Result, error)
func Check(s Scenario) error // validates a scenario and compiles its expressions
func Nodes(ctx context.Context, req Request, expressions []string) (NodeList, error) // section 3.1

type NodeList struct {
    Nodes       []NodeInfo // what a build of this target could use, in output order
    Matches     [][]string // for each expression, the tags it matches, in node order
    Unsupported []NodeInfo // dropped by the compatibility filter (section 9.1)
    Warnings    []Warning
}

type Request struct {
    Inputs    []Input    // in the order set by the build
    Scenario  Scenario
    Templates Templates  // JSON already read
    Resolver  Resolver   // needed only for resolve-dns
    Use       string     // selected tag (section 8.5); empty = not set
}
type Input struct {
    Source string        // source name
    Data   []byte        // decoded subscription text (see section 5)
}
type Resolver interface {
    Resolve(ctx context.Context, host string) (netip.Addr, error)
}
type Result struct {
    Output   []byte
    Nodes    []NodeInfo  // all resulting outbounds
    Warnings []Warning   // code, message, source, tag
}
type NodeInfo struct {
    Tag      string
    Type     Protocol  // including urltest
    Server   string    // empty for urltest
    Port     uint16
    Source   string
    Members  []string  // urltest only
    Selected bool
    OriginServer string // address from the subscription, before resolve-dns; empty for urltest
    Name       string   // tag as parsed, before any " #n" suffix; empty for urltest
    Occurrence int      // 1-based number among the nodes of the same source with this Name
    Security   string   // "tls", "reality" or empty
    Transport  string   // "ws", "xhttp" or empty
}
```

`Build` returns the collected `Result.Warnings` also together with an error; `Output` and `Nodes` are then empty. A cancelled context is an error. `Result.Nodes` is in output order. Each template is empty (meaning `{}`) or one JSON object; anything else is an error.

A client does not know in advance which outbounds will result: it learns that from `Result.Nodes`. After choosing one of them it repeats the request with `Use`. The core remembers nothing between calls.

`Nodes` answers what is available without building a config. It runs parsing, deduplication, unique tags (with the outbound tags of the base template of `req.Templates` reserved) and the compatibility filter of `req.Scenario.Target`, exactly as `Build` does, so the tags are those of a build of the same request. `select`, `exclude`, `steps` and `use` of the request are ignored and no resolver is called. Each expression is a selection expression (section 7); a wrong one is an error, one that matches nothing is not. Unlike `Build`, an empty result is not an error.

`Name` and `Occurrence` are set while parsing, per source, before deduplication. Deduplication ignores them. They identify a node independently of the other sources of a build.

`Result.Nodes` describes nodes and urltest groups and holds no secrets (UUIDs, passwords). The latency test does not use it: the test works with the finished config `Result.Output` (section 12.2).

### 3.2. Model

```go
type Node struct {
    Tag, Server string
    Port        uint16
    Source      string
    Protocol    Protocol   // VLESS | Shadowsocks | URLTest
    TLS         *TLS       // none | tls | reality
    Transport   *Transport // nil = tcp; ws | xhttp
    Detour      *Node
    OriginServer string      // value of Server after parsing; override does not change it
}
```

Protocol settings are kept in separate structures. Extension: a new protocol = structure + parser + exporters; a new action = a new step; a new expression property = a registry entry.

## 4. Storage

The configuration directory comes from `os.UserConfigDir()` and is overridden by the `--config-dir` flag.

Names of sources, scenarios and builds match `^[A-Za-z0-9_-][A-Za-z0-9._-]*$` and have at most 64 characters.

```
anysub/
  sources.yaml
  builds.yaml
  settings.yaml
  desktop.yaml     preferences of the desktop client
  subscriptions/   stored content of the sources
  scenarios/<name>.yaml
  client-scenarios/<name>.yaml
  templates/...
```

### 4.1. sources.yaml

```yaml
work:
  url: https://a.example/sub
home:
  url: https://b.example/sub
  user_agent: anysub/0.1
  hwid: ""          # if not empty, sent in the X-HWID header
  headers: {}
```

Each source also has `updated`, the time of its last successful import (RFC 3339, UTC). The content of a source is stored decoded in `subscriptions/<name>`.

### 4.2. Scenario

```yaml
target: sing-box
templates:
  base: templates/singbox/base.json
  outbound: templates/singbox/outbound.json   # optional
  urltest: templates/singbox/urltest.json     # optional
select: ["type=vless,ss"]        # several lines are combined with AND
exclude: ["tag~*test*"]          # several lines are combined with OR
steps:
  - override: { tls-sni: cdn.example.com }
    where: "source=home & security=tls"
  - urltest: { tag: fast }
    where: "tag~NL-*"
  - detour: { via: fast }
    where: "source=work"
```

A template that does not belong to `target` is an error. `links` reads no templates.

For Xray, `templates` takes `balancer` and `observatory` instead of `urltest`. A missing or empty `where` means all nodes. A step has exactly one action, an `override` exactly one key. Unknown YAML fields are an error. Paths are relative to the configuration directory.

All scenario fields:

| Field | Required | Default | Meaning |
|---|---|---|---|
| `target` | yes | none | `sing-box`, `xray` or `links` |
| `templates.base` | no | `{}` | path to the user's full config (section 9.5) |
| `templates.outbound` | no | `{}` | common fields of every node |
| `templates.urltest` | no, `sing-box` only | `{}` | common fields of groups |
| `templates.balancer`, `templates.observatory` | no, `xray` only | `{}` | common fields of balancer and observatory |
| `select` | no | all nodes | list of expressions (section 7) |
| `exclude` | no | nothing | list of expressions |
| `steps` | no | empty | list of steps (section 8) |
| `use` | no | not set | `{ tag: … }` (section 8.5) |

### 4.3. builds.yaml

```yaml
laptop:
  sources: [work, home]
  scenario: streaming
  output: ./laptop.json
  validate: true    # default value
```

The relation is many-to-many: one source may be part of several builds, one scenario may be used by several builds.

`scenario` is optional; without it the build uses the built-in default scenario. It names a scenario or a client scenario (section 4.6). `build add` stores `output` as an absolute path resolved against the current directory. A relative `output` written by hand is resolved against the configuration directory.

`app` keeps the user's selection next to the build, not in the scenario: one scenario may be part of several builds. Together with the tag it stores server, port and source (for a group only the tag), as `selected: {tag, server, port, source}` in `builds.yaml`. The tag given with `--use` takes priority over the saved selection, and the saved selection over `use` of the scenario. The server here is the **original address from the subscription** (`NodeInfo.OriginServer`), not `server` after `resolve-dns`: the IP of a domain may differ from build to build, and comparing by IP would lose the selection. If after a subscription update the server, port and source do not match the node under this tag, `app` looks for a node by original address, port and source; if there is no unambiguous match, the selection is not passed and a warning is issued.

To do this check, `app` first calls `Build` without `Use`, finds the needed tag in `Result.Nodes` and calls `Build` again with `Use`.

A subscription can be used without a scenario of its own: `app` substitutes a built-in default scenario (`target: sing-box`, no templates, filters or steps). For the core it is no different from an ordinary one.

### 4.4. settings.yaml

The file and each of its fields are optional. Default values:

```yaml
http:
  timeout: 10s
  user_agent: anysub/0.1
  follow_redirects: true
  gzip: true
dns:
  timeout: 10s
  doh:
    - https://8.8.8.8/resolve
    - https://1.1.1.1/dns-query
engines:
  sing-box: sing-box   # path to the binary; looked up in PATH by default
  xray: xray
```

An engine path that is relative and contains a path separator is resolved against the configuration directory; a bare name is looked up in `PATH`.

The `user_agent` of a source takes precedence over the common one.

Each `dns.doh` entry is a JSON API endpoint. It is queried with `GET <endpoint>?name=<host>&type=A` (or `AAAA`) and the header `Accept: application/dns-json`. The endpoints are tried in order until one answers.

### 4.5. desktop.yaml

Written by the desktop client only. The file and each of its fields are optional.

| Field | Default | Meaning |
|---|---|---|
| `theme` | `system` | `system`, `light` or `dark` |
| `language` | not set | `ru` or `en`; not set means the device language: `ru`, else `en` |
| `build` | not set | the build chosen last |
| `close_to_tray` | `false` | keep running in the tray when the window is closed |
| `test_url` | not set | URL of the latency test; not set means the default of section 12.2 |
| `test_timeout` | `5s` | time limit of one latency request |
| `tun_confirmed` | `false` | the notice about TUN was accepted |

### 4.6. Client scenario

A client scenario is a second, higher level form of a scenario. It is meant for clients with a visual editor (desktop, Android). `app` turns it into an ordinary scenario **before every build, in memory**. The core, the scenario format and the pipeline do not change. Client scenarios are a configuration system of their own, separate from ordinary scenarios; the scenario editor of the desktop UI edits client scenarios only. Reasons: [ADR-0015](decisions/ADR-0015.md), [ADR-0016](decisions/ADR-0016.md).

```
client scenario + current content of the sources -> app (generator) -> scenario -> core.Build -> output
```

#### 4.6.1. Storage and names

- File: `client-scenarios/<name>.yaml`, read strictly like every YAML file, written atomically with mode `0600` (it may hold a UUID and a password).
- Scenarios and client scenarios share one namespace. A name used by both is an error on every use of that name. Saving one kind under a name of the other kind is refused.
- `builds.yaml` does not distinguish the kinds: `scenario: <name>`.
- The generated scenario is **never stored** and never edited. A client may show it as text. Turning it into an ordinary scenario is an explicit copy under another name; the copy is a snapshot with fixed tags and is not linked to the client scenario.
- Every client, the CLI included, can build, run and test a build that uses a client scenario, because `app` does the generation. Editing is a matter of the client; the CLI does not edit them.

#### 4.6.2. Format

```yaml
target: sing-box                       # required: sing-box | xray | links
templates: { base: templates/singbox/base.json }   # as in section 4.2

include:                               # which nodes go into the config
  sources:
    main:   { mode: all, except: [ { name: NL-test } ] }
    backup: { mode: only, pick: [ { name: DE-1 }, { name: DE, n: 2 } ] }
  other_sources: none                  # none (default) | all

groups:                                # order = priority of settings
  - name: entry                        # required, unique
    members:
      sources:
        main: { mode: all }
      other_sources: none
      filter: { type: vless, security: reality, name_contains: [NL, DE] }
      groups: []                       # names of nested groups
    urltest: { params: { interval: 1m } }   # present = a urltest group
  - name: exit
    members:
      sources: { backup: { mode: all } }
    route: { group: entry }            # or { node: { source: main, name: NL-1 } } or direct
    sni: cdn.example.com

nodes:                                 # settings of single nodes
  - ref: { source: main, name: NL-1 }
    insecure: false

use: { group: entry }                  # or { node: { source, name, n } }
```

**Source set** (`include`, `groups[].members`): `sources` maps a source name to a mode. `mode: all` takes every node of the source except those in `except`; nodes added by a later update are taken. `mode: only` takes exactly those in `pick`; new nodes are not taken. A source that is not listed follows `other_sources`: `none` takes nothing from it, `all` takes all of its nodes, including those of a source added to the build later. `mode: none` takes nothing from the source, also when `other_sources` is `all`. `except` is only valid with `all`, `pick` only with `only`.

**Node reference**: `{ source, name, n }`; inside `except` and `pick` the source is given by the key and is omitted. `name` is `NodeInfo.Name`, `n` is `NodeInfo.Occurrence` (default 1). A reference is matched by these three only. Address, port and credentials are never used. Consequences, which are accepted: a renamed node is a new node; if several nodes of one source have the same name and the provider reorders them, their references move with the order.

**`filter`** (only in `members`) narrows the sources taken with `mode: all` and those taken through `other_sources: all`; picked nodes are not filtered. An absent `filter` takes everything. Either the simple fields, combined with AND: `type` (`vless` | `shadowsocks`), `security` (`tls` | `reality`), `name_contains` (list; any of them is a substring of the tag, case-sensitive, no wildcards) - or `expr`, one selection expression of section 7. `expr` together with a simple field is an error, and so is an `expr` that is present and empty.

**Settings** of a group or a node, all optional:

| Key | Value | Becomes | Targets |
|---|---|---|---|
| `verify_name` | bool | `tls-verify-name-from-sni` | xray |
| `uuid` | string | `vless-uuid` | all |
| `pass` | string | `ss-pass` | all |
| `sni` | string | `tls-sni` | all |
| `insecure` | bool | `tls-insecure` | sing-box |
| `resolve_dns` | bool | `resolve-dns` | all |
| `route` | `direct`, `{group}` or `{node}` | `detour` | sing-box, xray |

`urltest` and `members.groups` belong to groups only. An absent key means "no opinion". `false` and `route: direct` mean "explicitly off": they produce no step, and stop a lower group from setting the key.

A key, a `urltest`, `members.groups` or `use` that the target does not have is kept in the file and ignored, with two exceptions: `route` to a group with `target: xray` is an error, and `route` and `use` are ignored for `links` only.

#### 4.6.3. Validation on save

No subscription content is needed. Errors: unknown field or value; empty or repeated group name; a reference to a group that does not exist; `route: {group}` or `use: {group}` naming a group without `urltest`; `members.groups` naming a group without `urltest`, set on a group without `urltest`, or forming a cycle; an invalid `expr`; a template of another target.

#### 4.6.4. Generation

Input: the client scenario, the sources of the build in their order, the templates. The available nodes are those of `core.Nodes` for the target.

1. **Included** = available nodes taken by `include`. An absent `include` is `other_sources: none`. No included node is an error.
2. **Members** of a group = (nodes taken by its source set after the filter) that are also included. A node taken by the group but not included is not a member and is not reported. A node may be in several groups. Nodes in no group go into the config unchanged.
3. **Value of a setting** for a node: the value in `nodes`; else the value of the first group in file order that contains the node and has the key; else none.
4. `select` = one expression `tag=...` listing the included nodes.
5. One `override` step per (key, distinct value), with `where: tag=...` listing the nodes that have it. Order of keys: `verify_name`, `uuid`, `pass`, `sni`, `insecure`, `resolve_dns`; values of one key in the order of their first node. `false` values produce no step.
6. One `urltest` step per group with `urltest` and at least one member or non-empty nested group, nested and route-target groups first, otherwise in file order. `tag` is the group name, `params` is `urltest.params`, `where` lists the members and the nested group tags. With `xray` there are no nested groups; with `links` there are no urltest steps.
7. One `detour` step per distinct route target, `where` listing the nodes routed through it. A node is never routed through itself: it is left out of that list, which is not a loop. A loop through two or more nodes is an error.
8. `use` names the tag of the group or node.

Steps whose node list is empty are not written. All tags are written quoted (section 7), lists keep node order, so the same input gives the same scenario. The request `Use` and the saved selection work as in section 4.3.

#### 4.6.5. What no longer matches

A subscription may rename, remove or replace nodes. The generator looks only at the current content and keeps the file unchanged, so a node that comes back under its name is taken again.

| Situation | Reaction |
|---|---|
| A name in `except` matches nothing | warning `ref-missing`: the exclusion has no effect |
| A name in `pick` or in `nodes` matches nothing | warning `ref-missing`, the entry is skipped |
| A referenced node is unsupported by the target | the warning of the compatibility filter; treated as missing |
| A source named in the client scenario is not in the build | warning `source-not-in-build` |
| A group has no members | warning `group-empty`; its urltest and settings are skipped; it is omitted from a parent group |
| `route` of an included node points to a missing node or an empty group | **error** |
| `use` points to a missing node or an empty group | **error**, never a config without the TUN inbound |
| Routes form a loop | **error** |
| A group name equals the tag of a node or of a base template outbound | **error** |

Errors name the group or the node and never a secret. A ready config as the content of a source is handled as in section 5: the client scenario is not applied.

## 5. Subscriptions: import and update (app + adapters)

The content of a subscription is stored locally, and a build works only with the stored copy. **A build never goes to the network for subscriptions.**

- `source add`: download, check and save the source together with its content. On failure nothing is saved.
- `source update [name | --all]`: replace the content only after a successful import. On failure the old content stays unchanged and an error is printed. With `--all` the other sources are still updated; exit code 1.
- `source remove`: delete the source and its content. If it is used in a build, refuse (without `--force`).
- Successful import: a response was received, the format is recognized and it contains at least one parsable node (or it is a valid JSON config).
- Content is written atomically; the time of the last successful update is stored per source.
- `generate --url` downloads without saving. If no URL succeeded, it is an error. These inputs have no source name, so they are named `url1`, `url2` and so on by the position of the `--url` argument; a failed download does not shift the names of the others. The names are what the `source` property and `NodeInfo.Source` show.

Download rules:

- Up to 10 redirects (301, 302, 303, 307, 308), HTTP(S) only. When the origin changes, do not forward `Authorization`, `Cookie`, `Proxy-Authorization`, nor `X-HWID` and the source headers.
- Decompress gzip both when the header says so and when it was not requested. Limit the size of the decompressed response to 10 MB; exceeding it is an import error.
- Format detection after `TrimSpace`:
  1. If it is not JSON and has a line starting with `^[a-z][a-z0-9+.-]*://` (case-insensitive), it is a link list.
  2. Otherwise, if it is Base64, decode it.
  3. Otherwise, if it is URL-encoded, decode it.
  4. In a link list drop everything before the first link, and the `\r` characters.
  5. Valid JSON is a ready config; text with `://` is a link list; anything else is an unsupported format.
- A ready config is not merged with anything. If the build has exactly one source and it returned a config, write it as is and warn that the scenario was not applied. Otherwise skip the source with a warning.
- Subscription URLs, UUIDs and passwords are secrets: do not write them to the ordinary log; create files with mode `0600`.

## 6. Link parsing (core/parse)

One line = one node. A broken or unsupported line produces a warning and is skipped. Zero nodes across all sources is an error.

- Lines are split at `\n` and trimmed; empty lines are ignored silently. The schemes `vless` and `ss` are compared case-insensitively; any other scheme gives a warning.
- The fragment is everything after the first `#`. User info ends at the last `@` of the part before the query. A `/` between the port and `?` or `#` is allowed.
- An IPv6 host must be in brackets and is stored without them.
- The query is split at `&` only and decoded with query unescaping (`+` is a space). Of a repeated parameter the first one counts. A bad escape skips the line.
- Parameter values such as `security` and `type` are case-sensitive. `fp` is stored in lower case.
- The warning of a skipped line is `line <n>: <reason>`. The reason names the parameter, never its value. The warning carries the tag only if user info, host and port were parsed.

### 6.1. Tag

Taken from the fragment (`#...`). Decoding order:

1. If the string looks like standard Base64 (length divisible by 4, alphabet `A-Za-z0-9+/`, up to two `=`, re-encoding gives the same string, more than 85% of the decoded bytes are printable ASCII, tab, CR or LF), decode it.
2. Otherwise, if it has `%XX`, URL-decode it (`+` becomes a space).
3. Otherwise leave it as is.

If percent-decoding fails, the tag stays as it is. An empty tag is replaced with `<type>-<server>:<port>`; an IPv6 server is written in brackets.

### 6.2. VLESS

`vless://UUID@HOST:PORT?parameters#tag`. UUID, host and port (1–65535) are required.

| Parameter | Meaning |
|---|---|
| `security` | absent or `none`: no TLS; `tls`; `reality`; anything else: the node is skipped |
| `sni` | required for `tls` and `reality` |
| `pbk` | required for `reality` |
| `sid`, `spx` | reality, optional |
| `fp` | uTLS fingerprint |
| `alpn` | comma-separated list (tls); drop empty and repeated elements and those not matching `^[A-Za-z0-9][A-Za-z0-9._/-]*$` |
| `flow` | optional |
| `encryption` | absent, empty or `none`; anything else (VLESS Encryption): the node is skipped |
| `headerType` | absent, empty or `none`; anything else (HTTP header obfuscation): the node is skipped |
| `type` | absent, `tcp`, `raw`: no transport; `ws`; `xhttp`; anything else: the node is skipped |
| `path` | required for `ws`, optional for `xhttp` |
| `host` | ws, xhttp |
| `mode` | xhttp |
| `extra` | xhttp, a JSON object; anything that is not a JSON object: the node is skipped. Every key named `allowInsecure`, at any depth and in any letter case, is removed |

All other parameters are ignored. In particular, `allowInsecure` and `insecure` in links are **deliberately not read**: certificate verification can be disabled only by the scenario rule `override: { tls-insecure: true }` (section 8.1). A subscription cannot disable verification by itself. This also holds for the settings nested inside `extra`.

A node with `encryption` or `headerType` set as above is skipped, not exported without them: without the parameter the node could not connect.

### 6.3. Shadowsocks

`ss://USERINFO@HOST:PORT?plugin=...#tag`

USERINFO is supported in two forms:

- plain `method:password` with percent-encoding (usual for `2022-*`). Split at the first `:`, then decode both parts;
- Base64 of `method:password`: standard and URL-safe alphabets, with and without padding.

Methods: `2022-blake3-aes-128-gcm`, `2022-blake3-aes-256-gcm`, `2022-blake3-chacha20-poly1305`, `none`, `aes-128-gcm`, `aes-192-gcm`, `aes-256-gcm`, `chacha20-ietf-poly1305`, `xchacha20-ietf-poly1305`, `aes-128-ctr`, `aes-192-ctr`, `aes-256-ctr`, `aes-128-cfb`, `aes-192-cfb`, `aes-256-cfb`, `rc4-md5`, `chacha20-ietf`, `xchacha20`.

USERINFO that contains `:` is the plain form. An unknown method and an empty password (except with the method `none`) skip the line.

`plugin`: `name;options`, split at the first `;`. The name is only `obfs-local` or `v2ray-plugin`; any other one skips the line.

Go pitfall: `url.ParseQuery` rejects an unescaped `;`, so `plugin` must be parsed from the raw query string. Links in real subscriptions are not always strictly valid, so `url.Parse` may need a wrapper.

### 6.4. Duplicates and tags

Performed across all sources in build order.

- Nodes that are equal in everything except tag and source count as one. The first stays (and therefore its `source`). Every parsed field is compared; `server` as written, `extra` by its canonical JSON.
- Different nodes with the same tag get `tag #2`, `tag #3` and so on.
- Tags of nodes and urltests must not coincide with tags of outbounds in the base template. A node gets a suffix; for a urltest it is an error.
- Suffixes are given in node order: the first of ` #2`, ` #3` and so on that neither an earlier node nor the base template has.

## 7. Selection language (core/selector)

```
or    := and ('|' and)*
and   := unary ('&' unary)*
unary := '!' unary | '(' or ')' | cond
cond  := property op value (',' value)*
op    := '=' | '!=' | '~' | '!~'
```

- Precedence: `!`, then `&`, then `|`.
- `a=x,y`: equals x or y. `a!=x,y`: equals neither.
- `~`: glob over the whole string, `*` any sequence, `?` one character, case-sensitive.
- An unquoted value ends at a space or `, & | ( ) ' "`. In quotes `'…'` or `"…"` only the escapes `\'`, `\"`, `\\` are allowed. A value cannot be empty.
- Property name: `[A-Za-z_][A-Za-z0-9_]*`, case-insensitive.
- If a node has no value for a property, `=` and `~` give false, while `!=` and `!~` give true.
- Spaces and tabs separate tokens. Syntax errors show the position, counted in characters from 1. For an unknown property suggest a name within an edit distance of 2.
- A `port` value that is not an integer from 1 to 65535 is an error.
- Values of `type` and `security` are case-insensitive; all others are case-sensitive. `ss` stands for `shadowsocks` only with `=` and `!=`.
- A urltest has values for `type` and `tag` only.

| Property | Values | Note |
|---|---|---|
| `type` | `vless`, `shadowsocks` (`ss`), `urltest` | values are case-insensitive; a glob does not expand aliases |
| `tag` | string | |
| `source` | source name | a urltest has no value |
| `server` | domain or IP | |
| `port` | 1–65535 | only `=` and `!=` |
| `security` | `tls`, `reality` | case-insensitive |
| `sni` | string | |
| `fingerprint` | string | |
| `transport` | `http`, `ws`, `quic`, `grpc`, `httpupgrade`, `xhttp` | a node without a transport has no value |
| `flow` | string | |
| `method` | Shadowsocks method | |
| `plugin` | `obfs-local`, `v2ray-plugin` | |

## 8. Pipeline

The order is strictly:

1. Parsing, deduplication, unique tags.
2. Drop the nodes that `target` does not support (section 9.1), with a warning. An expression cannot bring them back.
3. `select` and `!exclude`. An empty result is an error.
4. `steps` in the order written. Each step sees the result of all previous ones.
5. Export.

A rule whose `where` matched no node is an error. A rule that matches only nodes its action does not apply to is not.

A scenario is checked and all its expressions are compiled before parsing: a step has exactly one action, an `override` exactly one key with a non-empty string or, for `tls-verify-name-from-sni` and `resolve-dns`, `true`; `detour.via` is not empty; an empty string in `select` or `exclude` is an error, an empty `where` means all nodes. An unknown target is an error.

`select` lines are combined with AND, `exclude` lines with OR. A line that matches nothing is not an error by itself.

The compatibility filter runs once, before the steps. A value set by `override` is not checked again: an invalid UUID, password or SNI is reported by config validation (section 10).

### 8.1. override

| Action | Value in YAML | Effect | Applies to | Exported to |
|---|---|---|---|---|
| `vless-uuid` | non-empty string | replace the UUID | vless | all targets |
| `ss-pass` | non-empty string | replace the password | shadowsocks | all targets |
| `tls-sni` | non-empty string | replace the SNI | `tls` only, not reality | all targets |
| `tls-insecure` | `true` or `false` | `true` disables certificate verification | `tls` only | `sing-box` only |
| `tls-verify-name-from-sni` | `true` | verify the certificate by the name from the SNI | `tls` only | `xray` only |
| `resolve-dns` | `true` | replace the domain in `server` with an IP | nodes whose `server` is not an IP | all targets |

Common rules:

- Nodes of an unsuitable type and urltests are skipped; this is not an error.
- For one field **the last rule wins**.

**`tls-insecure`.**

- `sing-box`: exported as `tls.insecure`.
- `xray`: **not supported**. `allowInsecure` is never exported. If a node has the value `true`, a warning with the node's tag is issued, "tls-insecure is not supported by Xray"; the node stays in the config with ordinary certificate verification. For `false` there is no warning. Xray has no direct equivalent: `pinnedPeerCertSha256` requires a certificate fingerprint known in advance, and `verifyPeerCertByName` changes the name that is verified but does not disable verification. Certificate fingerprints are not part of the first version.
- `links`: not written to the link; no warning.

**`tls-verify-name-from-sni`.** Remembers the SNI the node had **at the moment of the step** as the name for certificate verification. Exported only to Xray (`verifyPeerCertByName`); not exported to `sing-box` or `links`, without a warning. To send a new SNI in the connection while verifying the certificate by the original name, the step must come **before** `tls-sni`:

```yaml
steps:
  - override: { tls-verify-name-from-sni: true }
  - override: { tls-sni: cdn.example.com }
```

This works only if the server presents a certificate for the original name.

**`resolve-dns`.**

- Changes only the `server` field of VLESS and Shadowsocks nodes. If `server` is already an IP (v4 or v6), the node is not touched and DNS is not queried.
- `sni`, the transport `host` and other fields do not change.
- A request with this step and no `Resolver` is an error.
- Resolves only the selected nodes, each unique host once, at most 16 at a time, A first, then AAAA. On failure the domain stays and a warning is issued.
- If a replaced node has the `ws` or `xhttp` transport and an empty `host`, the Host header may end up holding the IP (behind a CDN this usually does not work). The replacement is still done and a warning is issued.
- Later steps see the new `server`. The original address is kept in `OriginServer` and used only for the saved selection (section 4.3).

### 8.2. urltest

Creates a new node of type `urltest` from the nodes of the current set that match `where`.

- Tag: from the step, otherwise from the `tag` field of the urltest template (for Xray of the balancer template), otherwise `urltest`. A repeated tag or a clash with a node tag is an error.
- A step that would get no members is an error. The tag must also differ from the outbound tags of the base template.
- sing-box: a group may include groups created **earlier**; an empty `where` captures them too. A group cannot include itself.
- Xray: nesting is impossible, a urltest never becomes a member.
- Later overrides do not change a group. The order of groups in the config matches the order of steps.
- The optional field `params` (an object) is applied on top of the template of this group: `urltest: { tag: fast, params: { interval: 1m } }`.

### 8.3. detour

`detour: { via: <tag> }` assigns an intermediate outbound to the selected nodes.

- The target must exist in the set at the moment of the step; an outbound of the base template cannot be named. A urltest can be used after it is created, and only in sing-box: with `xray` it is an error.
- Only vless and shadowsocks get a detour. A node cannot be its own detour.
- **The first rule wins**: a node that already has a detour is skipped (not an error).
- Cycles are not checked separately: the proxy core does that at the config validation step (section 10).

### 8.4. target: links

Only `select`, `exclude` and `override` apply; urltest and detour steps are skipped with a warning; their `where` is not evaluated. The proxy core support filter is not applied; templates are not needed. The results of `tls-insecure` and `tls-verify-name-from-sni` are not written to links: the link format (section 9.4) has no such parameters.

### 8.5. use: the selected outbound

`use` is the only thing that makes the core add something the templates and steps did not ask for: a TUN inbound and a routing rule that sends its traffic to the selected outbound.

```yaml
use: { tag: NL-1 }   # in the scenario, optional
```

- `Request.Use` overrides `use` of the scenario. How a client chooses `Request.Use`: [section 4.3](#43-buildsyaml).
- Applied after all steps. Any resulting node or urltest may be named.
- If not set, nothing is added and no outbound is selected. There is no default selection.
- If the tag does not exist, a warning is issued and nothing is added. An outbound of the base template cannot be named: its tag counts as not found.
- The config contains all outbounds regardless of the selection. No new outbounds are added for the selection.
- Does not apply to `links`; a given `use` produces a warning.

What is added is the same with and without a base template. The inbound is appended to `inbounds`, the rule to the end of the routing rules, so the rules of the template take precedence. Missing objects and arrays are created; the rest of the template is unchanged. No DNS settings are added. An inbound of the template already tagged `anysub-tun` is an error.

sing-box:

```json
{ "inbounds": [ { "type": "tun", "tag": "anysub-tun",
                  "address": ["172.19.0.1/30", "fdfe:dcba:9876::1/126"], "auto_route": true } ],
  "route": { "rules": [ { "inbound": "anysub-tun", "outbound": "<tag>" } ],
             "auto_detect_interface": true } }
```

`route.auto_detect_interface` is set to `true` even if the template says otherwise: without it the traffic of the core can loop back into the TUN.

Xray:

```json
{ "inbounds": [ { "protocol": "tun", "tag": "anysub-tun",
                  "settings": { "gateway": ["172.19.0.1/30", "fdfe:dcba:9876::1/126"],
                                "autoSystemRoutingTable": ["0.0.0.0/0", "::/0"],
                                "autoOutboundsInterface": "auto" } } ],
  "routing": { "rules": [ { "type": "field", "inboundTag": ["anysub-tun"], "outboundTag": "<tag>" } ] } }
```

If a urltest is selected, the Xray rule has `balancerTag` instead of `outboundTag`.

Running a config with a TUN inbound on desktop needs administrator rights.

## 9. Export

Empty and absent fields of a node are not exported. `false` values are exported.

The output is indented with two spaces, has sorted keys, unescaped HTML characters and one trailing newline. A part of the base template (`outbounds`, `inbounds`, `route`, `route.rules`) of a wrong JSON type is an error when it has to be read or changed.

### 9.1. Compatibility

The formats and limits of section 9 are those of the proxy core versions pinned in [README.md](../README.md). One node that a proxy core refuses makes it reject the whole config, so such nodes are dropped before export, each with a warning ([ADR-0007](decisions/ADR-0007.md)).

| Condition | sing-box | Xray |
|---|---|---|
| `flow` is set to a value other than `xtls-rprx-vision` or `xtls-rprx-vision-udp443` | not supported | not supported |
| `flow=xtls-rprx-vision-udp443` | not supported | supported |
| `flow` is set and the node has no `tls` or `reality` | not supported | not supported |
| `flow` is set and the node has a `ws` or `xhttp` transport | not supported | not supported |
| transport `xhttp` | not supported | supported |
| `xhttp` with a `mode` other than absent, `auto`, `packet-up`, `stream-up`, `stream-one` | not supported | not supported |
| `reality` with the `ws` transport | supported | not supported |
| VLESS without `tls` and `reality` to a server that is not private | supported | not supported |
| VLESS UUID that is neither a UUID nor a string of 1 to 30 bytes | supported | not supported |
| Shadowsocks method `none`, `aes-192-gcm` or any `ctr`, `cfb`, `rc4-md5`, `chacha20-ietf`, `xchacha20` method | supported | not supported |
| Shadowsocks `plugin` | see below | not supported ([ADR-0005](decisions/ADR-0005.md)) |
| Shadowsocks 2022 password of the wrong form | not supported | not supported |

"UUID" means 32 hex digits or the 8-4-4-4-12 hyphenated form, in any letter case. Plugin options are split at `;`, each at the first `=`; the last value of a key counts. `links` has no compatibility filter.

**Private server** (Xray): an IP that is loopback, private or link-local; a domain without a dot; or a domain equal to or under `lan`, `localdomain`, `example`, `invalid`, `localhost`, `test`, `local`, `home.arpa` or `internal`.

**Shadowsocks 2022 password**: standard Base64 with padding of a key of 16 bytes (`2022-blake3-aes-128-gcm`) or 32 bytes (the other two methods). The two AES methods also accept several such keys joined by `:`; `2022-blake3-chacha20-poly1305` accepts one.

**Shadowsocks plugin in sing-box**: `obfs-local` with `obfs` absent, `http` or `tls`; `v2ray-plugin` with `mode` absent, `websocket` or `quic`. Other modes are not supported.

**Reality** (both proxy cores): `pbk` is base64url of exactly 32 bytes without padding; `sid` is empty or hex of even length up to 16 characters.

**Fingerprints** are matched without regard to case and written in lower case.

- sing-box accepts `chrome`, `firefox`, `edge`, `safari`, `360`, `qq`, `ios`, `android`, `random`, `randomized`.
- Xray accepts the same and `randomizednoalpn`.
- For `reality` a missing or unaccepted fingerprint is replaced with `chrome`, without a warning.
- For `tls` sing-box gets no `utls` block when the fingerprint is missing or unaccepted. Xray gets `fingerprint` only when it is accepted.

### 9.2. sing-box

VLESS:

```json
{ "type": "vless", "tag": "…", "server": "…", "server_port": 443, "uuid": "…", "flow": "…",
  "detour": "…",
  "tls": { "enabled": true, "server_name": "…", "alpn": ["h2"], "insecure": false,
           "utls": { "enabled": true, "fingerprint": "chrome" },
           "reality": { "enabled": true, "public_key": "…", "short_id": "…" } },
  "transport": { "type": "ws", "path": "/…", "headers": { "Host": "…" } } }
```

`alpn` and `insecure` belong to ordinary TLS, `reality` only to reality. `insecure` appears only after `override: tls-insecure`. Reality requires the `utls` block. `spx` has no sing-box field and is not exported.

The example shows all fields at once and is not a valid node: compatibility (section 9.1) does not allow `flow` together with a transport, and a node has either ordinary TLS or reality.

Shadowsocks: `{ "type": "shadowsocks", "tag", "server", "server_port", "method", "password", "detour", "plugin", "plugin_opts" }`.

urltest: the object of the urltest template, plus `params`, plus `"type": "urltest"` and `"tag"`; member tags are appended to `outbounds` after those the template had. `params` is merged onto the template by the rules of `templates.outbound` (section 9.5). A group template whose `outbounds` is not an array of strings, or whose `tag` is not a string, is an error.

### 9.3. Xray

Outbound settings are flat: the server and the credentials are directly in `settings`. The pinned Xray rejects the nested `vnext` and `servers` lists.

VLESS with `xhttp` over reality:

```json
{ "tag": "…", "protocol": "vless",
  "settings": { "address": "…", "port": 443, "id": "…", "encryption": "none", "flow": "…" },
  "streamSettings": {
    "method": "xhttp",
    "security": "reality",
    "realitySettings": { "serverName": "…", "fingerprint": "chrome",
                         "password": "…", "shortId": "…", "spiderX": "/…" },
    "xhttpSettings": { "mode": "…", "host": "…", "path": "…", "extra": {} },
    "sockopt": { "dialerProxy": "detour-tag" } } }
```

As in section 9.2, `flow` never appears together with a transport.

- `encryption` is always `none`.
- `method` is `websocket` or `xhttp`; without a transport it is omitted.
- `security` is `tls` or `reality`; without TLS it is omitted.
- `password` holds the `pbk` of the node.
- `spiderX` is omitted when the node's `spx` does not start with `/`.
- For TLS: `"security": "tls"`, `"tlsSettings": { "serverName", "fingerprint", "alpn", "verifyPeerCertByName" }`.
- For ws: `"wsSettings": { "path", "host" }`. The Host header goes into `host`, not into `headers`.
- The output has no `allowInsecure` field (section 8.1).
- `streamSettings` is omitted when it would be empty.

Shadowsocks:

```json
{ "tag": "…", "protocol": "shadowsocks",
  "settings": { "address": "…", "port": 8388, "method": "…", "password": "…" },
  "streamSettings": { "sockopt": { "dialerProxy": "detour-tag" } } }
```

Xray has no Shadowsocks plugins and silently ignores a `plugin` field, so nodes with a plugin are dropped (section 9.1).

A urltest does not become an outbound but:

- a balancer in `routing.balancers[]`: the balancer template plus `params`, `tag` and `selector` (selectors of the template, then member tags). If neither the template nor `params` sets `strategy`, it is `{ "type": "leastPing" }` ([ADR-0006](decisions/ADR-0006.md));
- one common `observatory`: the observatory template, with the template selectors and the members of all groups, without repeats, in `subjectSelector`. `leastPing` does not work without it.

The balancers are appended to those of the base template. A base template that already has `observatory` while the scenario creates a urltest is an error.

**Important:** Xray matches `selector` and `subjectSelector` by tag **prefix**. A member `NL` also captures `NL #2`. If a member tag is a prefix of the tag of a node outside the group, issue a warning.

### 9.4. links

- `vless://UUID@host:port?...#tag`, parameters `security`, `sni`, `pbk`, `sid`, `spx`, `fp`, `alpn`, `flow`, `type`, `path`, `host`, `mode`, `extra`.
- `ss://base64(method:password)@host:port?plugin=...#tag`.

Values and the tag are percent-encoded, IPv6 is in square brackets. Absent fields are omitted. The Shadowsocks user info is URL-safe Base64 without padding.

Tag encoding rules, required by the decoding order of section 6.1:

- a space is encoded as `%20`, `%` as `%25`, **`+` always as `%2B`** (otherwise the parser turns it into a space). The standard `url.PathEscape` leaves `+` as is, so it is not enough on its own;
- if after encoding the tag still passes the Base64 check of section 6.1, the first character is encoded as `%XX` (for example `T` as `%54`). Then the parser does not take the tag for Base64.

Parsing the result must give the same node. Exceptions, which the link format does not have: `insecure`, the certificate verification name, `source`, `detour`, the original address before `resolve-dns`.

### 9.5. Templates and merging

- `base`: the user's full config, optional; a missing one equals `{}`. Nodes are appended to the end of `outbounds`; everything else is preserved unchanged, including unknown fields and empty `{}`. The only additions beyond nodes and groups are those of section 8.5.
- `outbound`: common fields of every ordinary node (not urltest). The merge is deep: objects are merged recursively, node values take precedence, arrays are replaced.
- The base template is responsible for DNS. A sing-box template with two or more DNS servers must set `route.default_domain_resolver` (or `domain_resolver` in `templates.outbound`), otherwise nodes whose `server` is a domain do not pass validation. With one DNS server or none, neither is needed.
- A missing optional template equals `{}`. A specified but unreadable or invalid one is an error.
- Decode JSON with `UseNumber`. Key order need not be preserved.

## 10. Errors, warnings, writing

| Situation | Reaction |
|---|---|
| YAML or expression syntax, unknown property or action | error |
| Missing source, scenario, template, detour target | error |
| A rule matched no nodes, nothing left after filters | error |
| Broken link, unsupported node, duplicate, DNS failure | warning |

Full list of warnings:

| Situation | Section |
|---|---|
| Broken link or node unsupported at parsing | 6 |
| Duplicate node found | 6.4 |
| Node not supported by the chosen `target` | 9.1 |
| DNS failure in `resolve-dns` | 8.1 |
| `resolve-dns` on ws/xhttp with an empty `host` | 8.1 |
| `tls-insecure: true` with `target: xray` | 8.1 |
| urltest or detour step with `target: links` | 8.4 |
| Tag of `use` not found; `use` set for `links` | 8.5 |
| A member tag prefix captures a node outside the group (Xray) | 9.3 |
| The saved selection could not be matched to a node | 4.3 |
| A ready config written without the scenario, or a source skipped | 5 |
| A reference of a client scenario matches nothing (`ref-missing`) | 4.6.5 |
| A group of a client scenario has no members (`group-empty`) | 4.6.5 |
| A client scenario names a source that the build lacks (`source-not-in-build`) | 4.6.5 |
| Config not validated: no engine for `target` | 10 |

On any error the result file does not change. Write atomically: a temporary file in the same directory, then rename. Result files have mode `0600`.

Config validation (`validate`, enabled by default): before replacing the file, `app` calls `Engine.Validate` for the needed `target`. On desktop this is `sing-box check -c <tmp>` or `xray run -test -c <tmp>`, on Android `checkConfig` of libbox. If validation fails, it is an error carrying the output of the proxy core. All output of a proxy core, in errors and in logs, is redacted: each secret value of the config the core runs is replaced with `***`. If there is no engine for `target`, it is the warning "config not validated". Rules that sing-box or Xray already check are not duplicated in the utility. `links` is never validated and gets no such warning.

## 11. CLI

```
anysub [--config-dir DIR] <command>
anysub source add NAME URL [--user-agent UA] [--hwid ID] [--header "K: V"]...
anysub source list
anysub source remove NAME [--force]
anysub source update (NAME | --all)
anysub scenario list
anysub scenario check NAME
anysub build add NAME --source S [--source S]... [--scenario N] --output PATH [--no-validate]
anysub build list
anysub build remove NAME
anysub build run NAME [--use TAG] [--dry-run] [--json]
anysub generate --url URL [--url URL]... [--scenario N] [--output PATH] [--dry-run]
anysub nodes BUILD                                         # preview the nodes
anysub run BUILD [--no-build]                              # build and run, Ctrl+C stops
anysub test BUILD [--url URL] [--timeout 5s] [--json]      # latency of all outbounds
```

`scenario list` lists scenarios and client scenarios together; `scenario check` checks either kind (for a client scenario, section 4.6.3). `generate --scenario` accepts either kind; its sources are `url1`, `url2`, so a client scenario is useful there only with `other_sources: all`.

`generate` does not save the subscriptions. It writes to stdout; `--output PATH` writes a file instead. `--dry-run` ignores `--output`, prints to stdout and does not validate. A dry run never writes files and never saves a selection. `source list` never prints URLs, HWID or header values.

`run` without `--no-build` does what `build run` does and starts the written config; with `--no-build` it starts the output file of the build as it is. The logs of the proxy core go to stderr. Ctrl+C ends `run` with exit code 0; a proxy core that exits by itself ends it with exit code 1. Outbounds that fail do not change the exit code of `test`: it is 0 if the test itself finished.

The result goes to stdout, warnings to stderr. Exit code 0 on success (including with warnings), 1 on error.

## 12. Engines, latency test, clients

### 12.1. Engine

```go
type Engine interface {
    Target() Target          // sing-box | xray
    Version(ctx context.Context) (string, error)
    Validate(ctx context.Context, config []byte) error
    Start(ctx context.Context, config []byte) (Session, error)
}
type Session interface {
    Stop(ctx context.Context) error
    Done() <-chan error      // the process ended by itself or with an error
    Logs() <-chan string
}
```

Desktop engines run an external binary, create the temporary config with mode `0600` and delete it, and terminate the child process when the client exits. The working directory of the proxy core is the configuration directory if it exists, otherwise the current directory. `Start` returns when the process has started, and its `ctx` does not limit the life of the session. `Stop` asks the process to exit and kills it after 5 s. The output of the proxy core is redacted (section 10). `app` does not require an engine to be written in Go.

A client declares its capabilities (the set of engines). They limit running and testing, but not generation: an Xray scenario cannot be run on Android, and the UI hides these actions. For `target: links` running and testing are unavailable.

### 12.2. Latency test

**Every outbound of the resulting config** is tested: nodes, urltest groups and outbounds of the base template (`direct` and others). An outbound that cannot carry a request (for example `block`) gets an error as its result; this is normal.

The input of the test is the finished config (`Result.Output`) and `target`, so exactly what will be run is checked, including templates and detour. `core/probe` does not use `Result.Nodes`. `test` generates the config in memory with the saved selection; it writes nothing and does not validate the full config.

1. `core/probe` reads the config and returns the list of tags to test:
   - all elements of `outbounds`;
   - for Xray also all `routing.balancers` (this is how Xray represents urltest groups).

   An outbound without a tag is tested under the name `untagged-<index>`, set in the probe config only. A repeated tag, or a balancer tag equal to an outbound tag, is an error. sing-box `endpoints` take part in dependencies but are not tested.
2. `app` picks a free port for each tag.
3. `core/probe` builds the probe config from the same config:
   - **kept**: `outbounds` (and in sing-box `endpoints`) unchanged, `log` settings, DNS servers, routing settings that are not rules (for example `route.final`, `route.default_domain_resolver`), in Xray `routing.balancers`, `observatory`, `burstObservatory`;
   - **replaced**: all inbounds, with one local inbound on `127.0.0.1` per tag (sing-box `mixed`, Xray `http`) tagged `probe-0`, `probe-1` and so on;
   - **replaced**: all routing rules, with one per inbound. sing-box: `{ "inbound": "probe-0", "outbound": "<tag>" }`. Xray: `{ "type": "field", "inboundTag": ["probe-0"], "outboundTag": "<tag>" }`; for a balancer `balancerTag` is used instead of `outboundTag`;
   - **removed**: everything that may occupy ports or download data: `experimental`, `services`, `ntp`, `http_clients`, `route.default_http_client`, `route.rule_set`, `dns.rules`, in Xray `api`, `stats`, `metrics`;
   - top-level keys not listed as replaced or removed are kept.
4. The client runs the probe config with its engine. If the session ends before its ports accept connections, new ports are picked and it is started once more.
5. Common code in `app` makes an HTTP request through each port (by default `https://www.gstatic.com/generate_204`, timeout 5 s, no more than 10 at once) and measures the whole time, including connection setup. A measurement succeeds on an HTTP status 200-299; redirects are not followed and environment proxies are ignored.
6. The result for each tag: latency or error. The session is always stopped.

For a group the latency is measured through the member selected at the moment of the request. Right after start a group may not have finished its own measurements yet.

One bad outbound must not break the whole test. If the probe config fails validation, `app` splits the set of tags in half until it finds the culprit. Together with an excluded outbound, every outbound that depends on it (detour, `dialerProxy`, Xray `proxySettings.tag`, group members) is removed from the config; a group left without members is removed too. The culprit and its dependents get an error as their result. Other references to a removed tag are changed in the probe config only: `route.final` is deleted; a DNS server whose `detour` names the tag loses the `detour`; `default` of a group and `fallbackTag` of a balancer are deleted. The dependents are found by `core/probe` itself, because Xray accepts a `dialerProxy` that names a missing outbound. If the config fails validation even without the tested outbounds, the test ends with the error of the proxy core.

### 12.3. facade

A wrapper over `app` for non-Go clients. Only simple gomobile-compatible types: strings, numbers, `[]byte`, `error`, callback interfaces. Structures are passed as JSON with an `apiVersion` field.

Operations: setting the data directory; CRUD of sources, scenarios, client scenarios and builds; generation of the scenario of a client scenario; import and update of subscriptions; build; node preview; list of tags to test, preparing the probe config and measuring over a list of ports. Android provides config validation through a callback interface. 

### 12.4. Desktop UI (Wails v3)

The UI uses the same `app` and the same YAML files as the CLI; `--config-dir` overrides the directory. Only one instance of the application runs. The screens come from the owner's design.

- The scenario editor edits **client scenarios** (section 4.6). Ordinary scenarios are shown and edited as text. A client never generates a scenario itself.
- Names of sources, scenarios and builds cannot be changed after creation.
- The interface is in Russian or English; the user chooses. The theme `system` follows the device.
- Before starting a build, if the warnings contain `use-not-found` or `selection-lost` and the config has no TUN inbound, the client says that traffic will not go through the proxy and asks whether to start.
- Editing a source keeps the settings the screen does not show (`user_agent`, `hwid`, `headers`).

- At most one proxy session and one latency test exist at a time. No proxy core outlives the application.
- TUN needs rights. Windows: the application offers to restart itself as administrator. Linux: it never runs as root; after a failed start it shows the `setcap` command for the binary. macOS: it explains that TUN needs a start with administrator rights from a terminal.
- The successful DNS answers of `resolve-dns` are kept until the application exits or the user asks to resolve again, so that a preview, a start and a latency test use the same addresses.

Managing the system proxy is a separate later stage. The TUN inbound comes from `use` (section 8.5) or from the user's template.

### 12.5. Android

- UI in Kotlin, generation and storage through `facade`, data in the private directory of the application.
- `facade` and `libbox` are built **into one** `.aar` by a single bind call: two independently built Go runtimes cannot be loaded into one process. Take the build method and the set of build tags from the sing-box repository.
- `VpnService`: the proxy core calls `openTun()`, Kotlin creates the interface through `VpnService.Builder` and hands over the descriptor; outgoing sockets of the core are excluded through `protect(fd)`. Start: `CommandServer.startOrReloadService`.
- The TUN inbound comes from `use` (section 8.5); templates used together with `use` need none of their own.
- Latency test: without a running VPN the probe config runs without TUN. With a running VPN, take the latency of the outbounds of the running config through `CommandClient.urlTest`. If this way cannot measure every outbound, tell the author.
- The code of the official client is under GPLv3 and forbids using its name.

## 13. Worked example

Source `demo` (UUID and keys are fake):

```
vless://11111111-1111-1111-1111-111111111111@nl.example.com:443?security=reality&sni=www.example.org&pbk=AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA&sid=0123abcd&flow=xtls-rprx-vision&type=tcp#NL-1
ss://YWVzLTI1Ni1nY206c2VjcmV0@de.example.com:8388#DE-1
```

`templates/singbox/base.json`:

```json
{ "outbounds": [ { "type": "direct", "tag": "direct" } ] }
```

`templates/singbox/urltest.json`:

```json
{ "url": "https://www.gstatic.com/generate_204", "interval": "3m" }
```

Scenario:

```yaml
target: sing-box
templates: { base: templates/singbox/base.json, urltest: templates/singbox/urltest.json }
steps:
  - urltest: { tag: auto }
```

Expected `outbounds`:

```json
[
  { "type": "direct", "tag": "direct" },
  { "type": "vless", "tag": "NL-1", "server": "nl.example.com", "server_port": 443,
    "uuid": "11111111-1111-1111-1111-111111111111", "flow": "xtls-rprx-vision",
    "tls": { "enabled": true, "server_name": "www.example.org",
             "utls": { "enabled": true, "fingerprint": "chrome" },
             "reality": { "enabled": true,
               "public_key": "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
               "short_id": "0123abcd" } } },
  { "type": "shadowsocks", "tag": "DE-1", "server": "de.example.com", "server_port": 8388,
    "method": "aes-256-gcm", "password": "secret" },
  { "type": "urltest", "tag": "auto", "outbounds": ["NL-1", "DE-1"],
    "url": "https://www.gstatic.com/generate_204", "interval": "3m" }
]
```

With `target: xray`, `templates.base` holding one `freedom` outbound tagged `direct`, and the same urltest step, the outbounds appended after `direct` are:

```json
[
  { "tag": "NL-1", "protocol": "vless",
    "settings": { "address": "nl.example.com", "port": 443,
                  "id": "11111111-1111-1111-1111-111111111111",
                  "encryption": "none", "flow": "xtls-rprx-vision" },
    "streamSettings": { "security": "reality",
      "realitySettings": { "serverName": "www.example.org", "fingerprint": "chrome",
                           "password": "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
                           "shortId": "0123abcd" } } },
  { "tag": "DE-1", "protocol": "shadowsocks",
    "settings": { "address": "de.example.com", "port": 8388,
                  "method": "aes-256-gcm", "password": "secret" } }
]
```

The config also gets `routing.balancers` `[{ "tag": "auto", "selector": ["NL-1", "DE-1"], "strategy": { "type": "leastPing" } }]` and `observatory` `{ "subjectSelector": ["NL-1", "DE-1"] }`.

Without `use` neither config gets an inbound or a routing rule. With `Use: "auto"` both get those of section 8.5: the sing-box rule has `"outbound": "auto"`, the Xray rule has `"balancerTag": "auto"`. With `Use: "DE-1"` the rules name `DE-1` in `outbound` and `outboundTag`, the rest of the config is the same.

Without any template and `use`, the config holds only what comes from the subscription and the steps: `outbounds` and, for Xray with a urltest, its balancer and observatory.

## 14. Implementation order

1. `core`: model, vless and Shadowsocks parsers, selector, deduplication, compatibility, urltest, override, detour, `use`, sing-box export.
2. `app` and `adapters`: storage, subscription import, builds; CLI. Xray and links export.
3. `engines`: validation and running; latency test in the CLI.
4. Desktop UI on Wails v3.
5. Android prototype: one `.aar` from `facade` and `libbox`, running VLESS through `VpnService`, latency measurement. If it does not work, stop and discuss with the author.
6. Android client.

## 15. Instructions for the implementer

- The config formats of sing-box and Xray change between releases. The pinned versions are in [README.md](../README.md). To move to another version, check section 9 against the source and documentation of that version, run the example of section 13 through `sing-box check` and `xray run -test`, and change section 9 and README.md together.
- A proxy core can accept a field it does not know and ignore it. A config that passes validation does not prove that every field has an effect.
- Do not link sing-box or Xray packages anywhere except the Android module (section 12.5).
- Pin the sing-box version for desktop and the libbox version for Android and update them together.
- Do not add features beyond this document without approval.

Not part of the first version: other protocols (trojan, vmess, hysteria2), the grpc, http, quic and httpupgrade transports, VLESS Encryption, certificate fingerprints, iOS, running and testing through Xray on Android, system proxy management on desktop.
