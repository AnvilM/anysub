# sing-box / Xray config generator: implementation specification

This document is self-contained: no access to other projects or conversations is needed. The working name `configgen` may be replaced.

The mark **[new]** denotes a decision that the prototype (the author's PHP utility) did not have, or one that deliberately changes its behavior.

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
clients/cli/        Go → app
clients/desktop/    Wails → app
clients/android/    Kotlin → facade; also holds the Go build module (facade + libbox)
```

Dependency rules:

- `core` imports nothing else from the project and no external libraries; `app` imports only `core`. Enforced by an automated check.
- `adapters` and `engines` implement the interfaces of `app`. A client chooses at startup which ones to connect.
- `engines`, `clients/desktop` and the Android module are separate Go modules (one `go.work`), so that their dependencies do not reach the core and the CLI.
- Clients contain no generation logic.

**`core` reads no files, does no networking, does not print, does not prompt and holds no global state.** An adapter parses YAML; the core receives ready structures.

### 3.1. Core API

```go
func Build(ctx context.Context, req Request) (Result, error)

type Request struct {
    Inputs    []Input    // in the order set by the build
    Scenario  Scenario
    Templates Templates  // JSON already read
    Resolver  Resolver   // needed only for resolve-dns
    Use       string     // selected tag (section 8.5); empty = not set [new]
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
    Nodes    []NodeInfo  // all resulting outbounds [new]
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
    OriginServer string // address from the subscription, before resolve-dns; empty for urltest [new]
}
```

A client does not know in advance which outbounds will result: it learns that from `Result.Nodes`. After choosing one of them it repeats the request with `Use`. The core remembers nothing between calls.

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

```
configgen/
  sources.yaml
  builds.yaml
  settings.yaml
  subscriptions/   stored content of the sources
  scenarios/<name>.yaml
  templates/...
```

### 4.1. sources.yaml

```yaml
work:
  url: https://a.example/sub
home:
  url: https://b.example/sub
  user_agent: configgen/0.1
  hwid: ""          # if not empty, sent in the X-HWID header
  headers: {}
```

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

For Xray, `templates` takes `balancer` and `observatory` instead of `urltest`. A missing or empty `where` means all nodes. A step has exactly one action, an `override` exactly one key. Unknown YAML fields are an error **[new]**. Paths are relative to the configuration directory.

All scenario fields:

| Field | Required | Default | Meaning |
|---|---|---|---|
| `target` | yes | none | `sing-box`, `xray` or `links` |
| `templates.base` | for `sing-box` and `xray` | none | path to the user's full config (section 9.5) |
| `templates.outbound` | no | `{}` | common fields of every node |
| `templates.urltest` | no, `sing-box` only | `{}` | common fields of groups |
| `templates.balancer`, `templates.observatory` | no, `xray` only | `{}` | common fields of balancer and observatory |
| `select` | no | all nodes | list of expressions (section 7) |
| `exclude` | no | nothing | list of expressions |
| `steps` | no | empty | list of steps (section 8) |
| `use` | no | section 8.5 | `{ tag: … }` |
| `placeholder` | no | `proxy` | placeholder tag in the base template (section 8.5) |

### 4.3. builds.yaml

```yaml
laptop:
  sources: [work, home]
  scenario: streaming
  output: ./laptop.json
  validate: true    # default value
```

The relation is many-to-many: one source may be part of several builds, one scenario may be used by several builds.

`app` keeps the user's selection next to the build, not in the scenario: one scenario may be part of several builds. Together with the tag it stores server, port and source (for a group only the tag). The server here is the **original address from the subscription** (`NodeInfo.OriginServer`), not `server` after `resolve-dns`: the IP of a domain may differ from build to build, and comparing by IP would lose the selection. If after a subscription update the server, port and source do not match the node under this tag, `app` looks for a node by original address, port and source; if there is no unambiguous match, the selection is not passed and a warning is issued.

To do this check, `app` first calls `Build` without `Use`, finds the needed tag in `Result.Nodes` and calls `Build` again with `Use`.

A subscription can be used without a scenario of its own: `app` substitutes a built-in default scenario (`target: sing-box`, no filters or steps, standard template). For the core it is no different from an ordinary one.

### 4.4. settings.yaml

The file and each of its fields are optional. Default values:

```yaml
http:
  timeout: 10s
  user_agent: configgen/0.1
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

The `user_agent` of a source takes precedence over the common one.

## 5. Subscriptions: import and update (app + adapters)

The content of a subscription is stored locally, and a build works only with the stored copy. **A build never goes to the network for subscriptions.**

- `source add`: download, check and save the source together with its content. On failure nothing is saved.
- `source update [name | --all]`: replace the content only after a successful import. On failure the old content stays unchanged and an error is printed. With `--all` the other sources are still updated; exit code 1.
- `source remove`: delete the source and its content. If it is used in a build, refuse (without `--force`).
- Successful import: a response was received, the format is recognized and it contains at least one parsable node (or it is a valid JSON config).
- Content is written atomically; the time of the last successful update is stored per source.
- `generate --url` downloads without saving. If no URL succeeded, it is an error.

Download rules:

- Up to 10 redirects (301, 302, 303, 307, 308), HTTP(S) only. When the origin changes, do not forward `Authorization`, `Cookie`, `Proxy-Authorization`, nor `X-HWID` and the source headers **[new: the last two]**.
- Decompress gzip both when the header says so and when it was not requested. Limit the size of the decompressed response to 10 MB; exceeding it is an import error **[new]**.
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

### 6.1. Tag

Taken from the fragment (`#...`). Decoding order:

1. If the string looks like standard Base64 (length divisible by 4, alphabet `A-Za-z0-9+/`, up to two `=`, re-encoding gives the same string, more than 85% of the decoded bytes are printable ASCII, tab, CR or LF), decode it.
2. Otherwise, if it has `%XX`, URL-decode it (`+` becomes a space).
3. Otherwise leave it as is.

An empty tag is replaced with `<type>-<server>:<port>` **[new]**.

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
| `type` | absent, `tcp`, `raw`: no transport; `ws`; `xhttp`; anything else: the node is skipped |
| `path` | required for `ws`, optional for `xhttp` |
| `host` | ws, xhttp |
| `mode` | xhttp |
| `extra` | xhttp, a JSON object; invalid JSON: the node is skipped |

All other parameters are ignored. In particular, `allowInsecure` and `insecure` in links are **deliberately not read**: certificate verification can be disabled only by the scenario rule `override: { tls-insecure: true }` (section 8.1). A subscription cannot disable verification by itself.

### 6.3. Shadowsocks

`ss://USERINFO@HOST:PORT?plugin=...#tag`

USERINFO is supported in two forms:

- plain `method:password` with percent-encoding (usual for `2022-*`). Split at the first `:`, then decode both parts **[new: the prototype loses these]**;
- Base64 of `method:password`: standard and URL-safe alphabets, with and without padding **[new: URL-safe]**.

Methods: `2022-blake3-aes-128-gcm`, `2022-blake3-aes-256-gcm`, `2022-blake3-chacha20-poly1305`, `none`, `aes-128-gcm`, `aes-192-gcm`, `aes-256-gcm`, `chacha20-ietf-poly1305`, `xchacha20-ietf-poly1305`, `aes-128-ctr`, `aes-192-ctr`, `aes-256-ctr`, `aes-128-cfb`, `aes-192-cfb`, `aes-256-cfb`, `rc4-md5`, `chacha20-ietf`, `xchacha20`.

`plugin`: `name;options`. The name is only `obfs-local` or `v2ray-plugin`.

Go pitfall: `url.ParseQuery` rejects an unescaped `;`, so `plugin` must be parsed from the raw query string. Links in real subscriptions are not always strictly valid, so `url.Parse` may need a wrapper.

### 6.4. Duplicates and tags

Performed across all sources in build order.

- Nodes that are equal in everything except tag and source count as one. The first stays (and therefore its `source`).
- Different nodes with the same tag get `tag #2`, `tag #3` and so on.
- **[new]** Tags of nodes and urltests must not coincide with tags of outbounds in the base template. A node gets a suffix; for a urltest it is an error.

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
- Syntax errors show the position. For an unknown property suggest a similar name.

| Property | Values | Note |
|---|---|---|
| `type` | `vless`, `shadowsocks` (`ss`), `urltest` | values are case-insensitive; a glob does not expand aliases |
| `tag` | string | |
| `source` | source name | **[new]** a urltest has no value |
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
2. Drop the nodes that `target` does not support (section 9), with a warning. An expression cannot bring them back.
3. `select` and `!exclude`. An empty result is an error.
4. `steps` in the order written. Each step sees the result of all previous ones.
5. Export.

A rule whose `where` matched no node is an error.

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
- `xray`: **not supported** **[new]**. `allowInsecure` is never exported. If a node has the value `true`, a warning with the node's tag is issued, "tls-insecure is not supported by Xray"; the node stays in the config with ordinary certificate verification. For `false` there is no warning. Xray has no direct equivalent: `pinnedPeerCertSha256` requires a certificate fingerprint known in advance, and `verifyPeerCertByName` changes the name that is verified but does not disable verification. Certificate fingerprints are not part of the first version.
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
- Resolves only the selected nodes, in parallel, A first, then AAAA. On failure the domain stays and a warning is issued.
- If a replaced node has the `ws` or `xhttp` transport and an empty `host`, the Host header may end up holding the IP (behind a CDN this usually does not work). The replacement is still done and a warning is issued **[new]**.
- Later steps see the new `server`. The original address is kept in `OriginServer` and used only for the saved selection (section 4.3).

### 8.2. urltest

Creates a new node of type `urltest` from the nodes of the current set that match `where`.

- Tag: from the step, otherwise from the `tag` field of the urltest template (for Xray of the balancer template), otherwise `urltest`. A repeated tag or a clash with a node tag is an error.
- sing-box: a group may include groups created **earlier**; an empty `where` captures them too. A group cannot include itself.
- Xray: nesting is impossible, a urltest never becomes a member.
- Later overrides do not change a group. The order of groups in the config matches the order of steps.
- **[new]** The optional field `params` (an object) is applied on top of the template of this group: `urltest: { tag: fast, params: { interval: 1m } }`.

### 8.3. detour

`detour: { via: <tag> }` assigns an intermediate outbound to the selected nodes.

- The target must exist in the set at the moment of the step. A urltest can be used after it is created, and only in sing-box.
- Only vless and shadowsocks get a detour. A node cannot be its own detour.
- **The first rule wins**: a node that already has a detour is skipped (not an error).
- Cycles are not checked separately: the proxy core does that at the config validation step (section 10).

### 8.4. target: links

Only `select`, `exclude` and `override` apply; urltest and detour steps are skipped with a warning. The proxy core support filter is not applied; templates are not needed. The results of `tls-insecure` and `tls-verify-name-from-sni` are not written to links: the link format (section 9.4) has no such parameters.

### 8.5. use: the selected outbound **[new]**

Selection is a generation rule, not a separate mode of operation.

```yaml
use: { tag: NL-1 }   # in the scenario, optional
```

- `Request.Use` overrides `use` of the scenario.
- Applied after all steps. Any resulting node or urltest may be named.
- If not set: the first urltest, or, if there are none, the first node.
- If the tag does not exist: the default is taken and a warning is issued.
- The config contains all outbounds regardless of the selection. No new outbounds are added for the selection.
- Does not apply to `links`; a given `use` produces a warning.

**How the selection gets into the config.** In the base template a placeholder is written instead of the tag of the selected outbound, `proxy` by default (the name is changed by the scenario field `placeholder: proxy`). It is an ordinary routing rule of the user, for example `tun → proxy`. The core replaces the placeholder with the selected tag.

- sing-box: `outbound` in `route.rules` (including nested logical rules), `route.final`, `detour` in the template (including those of DNS servers), `download_detour` of rule-sets. Check the full list of references in the documentation of the chosen version.
- Xray: `outboundTag` in `routing.rules`. If a urltest is selected, the `outboundTag` field is replaced with `balancerTag`. `dialerProxy` holding the placeholder while a urltest is selected is an error.
- Only these references are replaced, not every `proxy` string in the template.
- If the template has no placeholder, issue a warning: the selection has no effect.
- A node tag equal to the placeholder gets a suffix; a urltest or a template outbound with that tag is an error.

## 9. Export

Empty and absent fields of a node are not exported. `false` values are exported.

### 9.1. Compatibility

| Condition | sing-box | Xray |
|---|---|---|
| `flow` is set and is not `xtls-rprx-vision` | not supported | passed as is |
| `flow=xtls-rprx-vision` without tls/reality | not supported | not supported |
| transport `xhttp` | not supported | supported |

Reality for both proxy cores: `pbk` is base64url of exactly 32 bytes without padding; `sid` is empty or hex of even length up to 16 characters.

sing-box fingerprints (case-insensitive): `chrome`, `firefox`, `edge`, `safari`, `360`, `qq`, `ios`, `android`, `random`, `randomized`. For reality a missing or unknown fingerprint is replaced with `chrome`; for tls the `utls` block is not exported. In Xray `fp` is passed as is; for reality the default is `chrome`.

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

`alpn` and `insecure` belong to ordinary TLS, `reality` only to reality. `insecure` appears only after `override: tls-insecure`.

Shadowsocks: `{ "type": "shadowsocks", "tag", "server", "server_port", "method", "password", "detour", "plugin", "plugin_opts" }`.

urltest: the object of the urltest template, plus `params`, plus `"type": "urltest"` and `"tag"`; member tags are appended to `outbounds` after those the template had.

### 9.3. Xray

VLESS:

```json
{ "tag": "…", "protocol": "vless",
  "settings": { "vnext": [ { "address": "…", "port": 443,
      "users": [ { "id": "…", "flow": "…", "encryption": "none" } ] } ] },
  "streamSettings": {
    "security": "reality",
    "realitySettings": { "serverName": "…", "fingerprint": "chrome",
                         "publicKey": "…", "shortId": "…", "spiderX": "…" },
    "network": "xhttp",
    "xhttpSettings": { "mode": "…", "host": "…", "path": "…", "extra": {} },
    "sockopt": { "dialerProxy": "detour-tag" } } }
```

For TLS: `"security": "tls"`, `"tlsSettings": { "serverName", "fingerprint", "alpn", "verifyPeerCertByName" }`. For ws: `"network": "ws"`, `"wsSettings": { "path", "headers": { "Host" } }`. The output has no `allowInsecure` field (section 8.1).

Shadowsocks: `{ "tag", "protocol": "shadowsocks", "settings": { "servers": [ { "address", "port", "method", "password", "plugin", "pluginOpts" } ] }, "streamSettings": { "sockopt": { "dialerProxy" } } }`.

A urltest does not become an outbound but:

- a balancer in `routing.balancers[]`: the balancer template plus `params`, `tag` and `selector` (selectors of the template, then member tags);
- one common `observatory`: the observatory template, with the template selectors and the members of all groups, without repeats, in `subjectSelector`.

**Important:** Xray matches `selector` and `subjectSelector` by tag **prefix**. A member `NL` also captures `NL #2`. **[new]** If a member tag is a prefix of the tag of a node outside the group, issue a warning.

### 9.4. links

- `vless://UUID@host:port?...#tag`, parameters `security`, `sni`, `pbk`, `sid`, `spx`, `fp`, `alpn`, `flow`, `type`, `path`, `host`, `mode`, `extra`.
- `ss://base64(method:password)@host:port?plugin=...#tag`.

Values and the tag are percent-encoded, IPv6 is in square brackets.

Tag encoding rules **[new]**, required by the decoding order of section 6.1:

- a space is encoded as `%20`, `%` as `%25`, **`+` always as `%2B`** (otherwise the parser turns it into a space). The standard `url.PathEscape` leaves `+` as is, so it is not enough on its own;
- if after encoding the tag still passes the Base64 check of section 6.1, the first character is encoded as `%XX` (for example `T` as `%54`). Then the parser does not take the tag for Base64.

Parsing the result must give the same node. Exceptions, which the link format does not have: `insecure`, the certificate verification name, `source`, `detour`, the original address before `resolve-dns`.

### 9.5. Templates and merging

- `base`: the user's full config. Nodes are appended to the end of `outbounds`; everything else is preserved unchanged, including unknown fields and empty `{}`.
- `outbound`: common fields of every ordinary node (not urltest). **[new]** The merge is deep: objects are merged recursively, node values take precedence, arrays are replaced.
- A missing optional template equals `{}`. A specified but unreadable or invalid one is an error **[new]**.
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
| Tag of `use` not found; `use` set for `links`; no placeholder in the template | 8.5 |
| A member tag prefix captures a node outside the group (Xray) | 9.3 |
| The saved selection could not be matched to a node | 4.3 |
| A ready config written without the scenario, or a source skipped | 5 |
| Config not validated: no engine for `target` | 10 |

On any error the result file does not change. Write atomically: a temporary file in the same directory, then rename.

Config validation (`validate`, enabled by default): before replacing the file, `app` calls `Engine.Validate` for the needed `target`. On desktop this is `sing-box check -c <tmp>` or `xray run -test -c <tmp>`, on Android `checkConfig` of libbox. If validation fails, it is an error carrying the output of the proxy core. If there is no engine for `target`, it is the warning "config not validated". Rules that sing-box or Xray already check are not duplicated in the utility **[new]**.

## 11. CLI

```
configgen source add|list|remove|update
configgen scenario list|check <name>
configgen build add|list|remove
configgen build run <name> [--use TAG] [--dry-run] [--json]
configgen generate --url URL ... --scenario NAME [--dry-run]   # without saving
configgen nodes <build>                                        # preview the nodes
configgen run <build> [--no-build]                             # build and run, Ctrl+C stops
configgen test <build> [--url URL] [--timeout 5s] [--json]     # latency of all outbounds
```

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

Desktop engines run an external binary, create the temporary config with mode `0600` and delete it, and terminate the child process when the client exits. `app` does not require an engine to be written in Go.

A client declares its capabilities (the set of engines). They limit running and testing, but not generation: an Xray scenario cannot be run on Android, and the UI hides these actions. For `target: links` running and testing are unavailable.

### 12.2. Latency test

**Every outbound of the resulting config** is tested: nodes, urltest groups and outbounds of the base template (`direct` and others). An outbound that cannot carry a request (for example `block`) gets an error as its result; this is normal.

The input of the test is the finished config (`Result.Output`) and `target`, so exactly what will be run is checked, including templates and detour. `core/probe` does not use `Result.Nodes`.

1. `core/probe` reads the config and returns the list of tags to test:
   - all elements of `outbounds`;
   - for Xray also all `routing.balancers` (this is how Xray represents urltest groups).
2. `app` picks a free port for each tag.
3. `core/probe` builds the probe config from the same config:
   - **kept**: `outbounds` (and in sing-box `endpoints`) unchanged, `log` settings, DNS servers, routing settings that are not rules (for example `route.final`, `route.default_domain_resolver`), in Xray `routing.balancers`, `observatory`, `burstObservatory`;
   - **replaced**: all inbounds, with one local inbound on `127.0.0.1` per tag (sing-box `mixed`, Xray `http`) tagged `probe-0`, `probe-1` and so on;
   - **replaced**: all routing rules, with one per inbound. sing-box: `{ "inbound": "probe-0", "outbound": "<tag>" }`. Xray: `{ "type": "field", "inboundTag": ["probe-0"], "outboundTag": "<tag>" }`; for a balancer `balancerTag` is used instead of `outboundTag`;
   - **removed**: everything that may occupy ports or download data: `experimental`, `route.rule_set`, `dns.rules`, in Xray `api`, `stats`, `metrics`.
4. The client runs the probe config with its engine.
5. Common code in `app` makes an HTTP request through each port (by default `https://www.gstatic.com/generate_204`, timeout 5 s, no more than 10 at once) and measures the whole time, including connection setup.
6. The result for each tag: latency or error. The session is always stopped.

For a group the latency is measured through the member selected at the moment of the request. Right after start a group may not have finished its own measurements yet.

One bad outbound must not break the whole test. If the probe config fails validation, `app` splits the set of tags in half until it finds the culprit. Together with an excluded outbound, everything that references it (detour, group members) is removed from the config; a group left without members is removed too. The culprit and its dependents get an error as their result. If the config fails validation even without the tested outbounds, the test ends with the error of the proxy core.

### 12.3. facade

A wrapper over `app` for non-Go clients. Only simple gomobile-compatible types: strings, numbers, `[]byte`, `error`, callback interfaces. Structures are passed as JSON with an `apiVersion` field.

Operations: setting the data directory; CRUD of sources, scenarios and builds; import and update of subscriptions; build; node preview; list of tags to test, preparing the probe config and measuring over a list of ports. Android provides config validation through a callback interface. API changes are guarded by contract tests.

### 12.4. Desktop UI (Wails v3)

Screens and UI behavior are designed later. The UI uses the same `app` and the same YAML files as the CLI.

Managing the system proxy and TUN with administrator rights is a separate later stage.

### 12.5. Android

- UI in Kotlin, generation and storage through `facade`, data in the private directory of the application.
- `facade` and `libbox` are built **into one** `.aar` by a single bind call: two independently built Go runtimes cannot be loaded into one process. Take the build method and the set of build tags from the sing-box repository.
- `VpnService`: the proxy core calls `openTun()`, Kotlin creates the interface through `VpnService.Builder` and hands over the descriptor; outgoing sockets of the core are excluded through `protect(fd)`. Start: `CommandServer.startOrReloadService`.
- Separate templates for Android, with a TUN inbound.
- Latency test: without a running VPN the probe config runs without TUN. With a running VPN, take the latency of the outbounds of the running config through `CommandClient.urlTest`. Verify with the prototype; if this way cannot measure every outbound, tell the author.
- The code of the official client is under GPLv3 and forbids using its name.

## 13. Acceptance test example

Source `demo` (UUID and keys are fake):

```
vless://11111111-1111-1111-1111-111111111111@nl.example.com:443?security=reality&sni=www.example.org&pbk=AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA&sid=0123abcd&flow=xtls-rprx-vision&type=tcp#NL-1
ss://YWVzLTI1Ni1nY206c2VjcmV0@de.example.com:8388#DE-1
```

`templates/singbox/base.json`:

```json
{ "inbounds": [ { "type": "mixed", "tag": "mixed-in", "listen": "127.0.0.1", "listen_port": 2080 } ],
  "outbounds": [ { "type": "direct", "tag": "direct" } ],
  "route": { "rules": [ { "inbound": "mixed-in", "outbound": "proxy" } ], "final": "direct" } }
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

Expected rule in `route.rules`: `{ "inbound": "mixed-in", "outbound": "auto" }`. With `Use: "DE-1"` it has `"outbound": "DE-1"`, the rest of the config is the same.

## 14. Implementation order

Every stage ends with passing tests.

1. `core`: model, vless parser, selector, urltest, `use`, sing-box export. Passes the example of section 13.
2. Shadowsocks, deduplication, compatibility, override and detour.
3. `app` and `adapters`: storage, subscription import, builds; CLI.
4. Xray and links export.
5. `engines`: validation and running; latency test in the CLI.
6. Android prototype: one `.aar` from `facade` and `libbox`, running VLESS through `VpnService`, latency measurement. If it does not work, stop and discuss with the author.
7. Desktop UI on Wails v3.
8. Android client.

Tests: table tests for parsers and expressions, golden files for export, fuzz for parsers and selector, a local HTTP server for downloading. Check separately: order of steps, "last override" and "first detour", preservation of `{}` from the template, the file staying unchanged on error, the old subscription being kept on a failed update. Check on the chosen versions whether `sing-box check` and `xray run -test` catch a detour cycle and a reference to a missing outbound; if not, tell the author before adding a check of our own.

Mandatory tests for the accepted decisions:

- the list of test tags contains nodes, groups and template outbounds; the probe config passes validation by the proxy core for sing-box and Xray (including a balancer);
- `resolve-dns` does not touch a node with an IP in `server` and does not change `sni` or `host`;
- the saved selection survives a change of the domain's IP;
- `allowInsecure=1` in a link does not affect the node; an Xray config has no `allowInsecure` and there is a warning;
- link round-trip for tags with `+`, `%`, a space and tags that look like Base64.

## 15. Instructions for the implementer

- The config formats of sing-box and Xray change between releases. Before writing exporters choose specific versions, check against their official documentation, record the versions in README and verify golden files with their binaries. Where they differ from section 9, follow the documentation of the proxy core and tell the author. Check the Shadowsocks plugin format and the TLS fields of Xray with particular care. According to available information, `allowInsecure` has been removed from Xray since v26.2.6 (the official documentation still lists it as deprecated), so the utility does not export it. Also check that a probe inbound with `balancerTag` works together with the kept `observatory`.
- Do not link sing-box or Xray packages anywhere except the Android module (section 12.5).
- Pin the sing-box version for desktop and the libbox version for Android and update them together.
- Do not add features beyond this document without approval.

Not part of the first version: other protocols (trojan, vmess, hysteria2), the grpc, http, quic and httpupgrade transports, iOS, running and testing through Xray on Android, system proxy and TUN management on desktop.
