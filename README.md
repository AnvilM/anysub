# configgen

A generator of sing-box / Xray configs from subscriptions: a shared core in Go, a CLI, and later desktop (Wails v3) and Android clients. The name is a working one.

Status: skeleton only, no logic yet. What the program does is in [docs/spec.md](docs/spec.md), the order of work in [docs/project.md](docs/project.md).

## Requirements

- Go 1.27
- Python 3.9+ (documentation checker)
- from the engines milestone on: the `sing-box` and `xray` binaries (versions will be recorded here)

## Checks

```sh
python3 tools/docscheck.py
test -z "$(gofmt -l .)"
go vet ./... ./engines/...
go test ./... ./engines/...
```

## Working with AI

The agent rules are in [AGENTS.md](AGENTS.md) (`CLAUDE.md` includes it). To get started:

```sh
git init && git add -A && git commit -m "Project skeleton"
```

The first task for the agent:

> Read AGENTS.md and start the Core milestone from docs/project.md. Show the plan first and write code after I confirm it.

## License

[MIT](LICENSE). The Android application links `libbox` and is therefore distributed under GPLv3 ([spec section 2](docs/spec.md#2-accepted-decisions)).
