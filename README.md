# anysub

anysub turns proxy subscriptions (`vless://`, `ss://`) plus a scenario into a sing-box config, an Xray config or a list of links, runs them and measures latency.

Only `core` is implemented and there is no working command yet. See [docs/project.md](docs/project.md) for the plan and the status.

## Versions

| Component | Version | Used for |
|---|---|---|
| Go | 1.27 | all modules |
| sing-box | 1.14.11 | export formats, desktop engine, `libbox` on Android |
| Xray | 26.12.22 | export formats, desktop engine |

[docs/spec.md](docs/spec.md#9-export) describes the config formats of exactly these versions. How to change a version: [spec section 15](docs/spec.md#15-instructions-for-the-implementer).

## Documentation

- [docs/spec.md](docs/spec.md): what the program does.
- [docs/project.md](docs/project.md): steps, milestones, status.
- [AGENTS.md](AGENTS.md): rules for agents working in the repository.

## License

[MIT](LICENSE). The Android application includes `libbox` and is distributed under GPLv3.
