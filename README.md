# anysub

anysub turns proxy subscriptions (`vless://`, `ss://`) plus a scenario into a sing-box config, an Xray config or a list of links, runs them and measures latency.

The command manages sources, scenarios and builds, generates sing-box configs, Xray configs and lists of links, validates configs, runs them and measures the latency of their outbounds. See [docs/project.md](docs/project.md) for the plan and the status.

## Build

```sh
go build -o anysub ./clients/cli
```

## Desktop client

Prerequisites: Go and Node.js, the `wails3` command of Wails v3.2.0, GTK4 and WebKitGTK 6.0 on Linux, WebView2 on Windows.

```sh
cd clients/desktop
wails3 build
```

The binary is written to `clients/desktop/bin/`.

The application works with the same configuration directory as the command; `--config-dir` selects another one.

- **Sources**: add, edit, update and delete subscriptions.
- **Builds**: create a build, start and stop its proxy core, test the latency of its outbounds.
- **Scenarios**: client scenarios ([spec section 4.6](docs/spec.md#46-client-scenario)) are edited visually, with outbound groups and a preview of the generated YAML; ordinary scenarios are edited as text.
- **Settings**: engine paths, the latency test, network access, closing to the tray. The interface is in Russian or English. The theme (light, dark or as on the device) and the language are chosen in the sidebar, or on the Settings page in a narrow window.

A config with TUN needs rights: on Windows the application offers to restart as administrator; on Linux it never runs as root and shows the `setcap` command for the core.

## Quick start

```sh
anysub source add my https://example.com/subscription
anysub build add home --source my --output config.json
anysub build run home
anysub nodes home
anysub test home
anysub run home
```

Without `--scenario` a build produces a sing-box config. Scenarios, templates and settings are files of the configuration directory: [spec section 4](docs/spec.md#4-storage). All commands: [spec section 11](docs/spec.md#11-cli).

## Engines

Validation, `run` and `test` use the external `sing-box` and `xray` binaries of the [pinned versions](#versions). They are looked up in `PATH`. Other paths are set in `settings.yaml` of the configuration directory ([spec section 4.4](docs/spec.md#44-settingsyaml)):

```yaml
engines:
  sing-box: /opt/sing-box/sing-box
  xray: ./bin/xray   # relative to the configuration directory
```

Without the binary of a target a build succeeds with a warning that the config is not validated; `run` and `test` fail.

## Versions

| Component | Version | Used for |
|---|---|---|
| Go | 1.27 | all modules |
| sing-box | 1.14.11 | export formats, desktop engine, `libbox` on Android |
| Xray | 26.12.22 | export formats, desktop engine |
| Wails | 3.2.0 | desktop client |

[docs/spec.md](docs/spec.md#9-export) describes the config formats of exactly these versions. How to change a version: [spec section 15](docs/spec.md#15-instructions-for-the-implementer).

## Documentation

- [docs/spec.md](docs/spec.md): what the program does.
- [docs/project.md](docs/project.md): steps, milestones, status.
- [AGENTS.md](AGENTS.md): rules for agents working in the repository.

## License

[MIT](LICENSE). The Android application includes `libbox` and is distributed under GPLv3.
