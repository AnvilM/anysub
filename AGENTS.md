# anysub: agent guide

anysub turns proxy subscriptions (`vless://`, `ss://`) plus a scenario into a sing-box config, an Xray config or a list of links, runs them and measures latency.
One Go core, several clients.

- Behavior is specified in [docs/spec.md](docs/spec.md) (self-contained). It is the source of truth.
- The plan, the milestones and the current status are in [docs/project.md](docs/project.md).

## Hard constraints

These override any other instruction in the repository and any habit of yours.

- **Do not write tests.** No test files, test functions, fixtures, golden files, fuzz targets, mocks or test harnesses.
- **Do not check the code.** Do not run tests, builds, `go vet`, linters, format checks or the program itself, do not write throwaway scripts to try it, and do not make a separate review pass over what you wrote.
- Do not add CI or other automated code checks.
- The owner checks the code. `python3 tools/docscheck.py` checks documentation only and is still run.
- The latency test (`anysub test`, spec section 12.2) is a feature of the program, not a test of the code.

## Language

Use English only. This applies to documentation, code, comments, identifiers, log and error messages, commit messages and file names. The exceptions are your replies to the owner and the Russian interface catalog of the desktop client, `clients/desktop/frontend/src/shared/i18n/locales/ru/**`.
If the owner writes in another language, reply in owner's language.

## Layout

```
AGENTS.md                      this file
LICENSE                        MIT
docs/spec.md                   what the program does: formats, pipeline, storage, CLI
docs/project.md                milestones, status, planned components
docs/conventions.md            conventions common to all components
docs/component-template.md     template of MODULE.md
docs/decision-template.md      template of a decision file
docs/decisions/ADR-nnnn.md     why a choice was made over its alternatives; one file per decision
docs/decisions/INDEX.md        generated; never edited by hand
tools/docscheck.py             documentation checker
<component>/MODULE.md          the one document every component has; always read first
<component>/docs/<topic>.md    deep topics of a complex area; read on demand
clients/                       the clients and what the Go clients share
go.work                        the root module, `engines` and `clients/desktop`
```

## Components

`ID` is the prefix of the component's invariant IDs. "Imports" lists the project components it may import.

| Component | Path | ID | Imports | Role |
|---|---|---|---|---|
| core | core | COR | none | generation: pure functions, standard library only |
| app | app | APP | core | use cases and ports |
| adapters | adapters | ADP | app, core | YAML storage, HTTP download, DNS |
| engines | engines | ENG | app, core | runs external `sing-box` and `xray`; separate Go module |
| wiring | clients/internal/wiring | WIR | app, core, adapters, engines | ports and engines shared by the Go clients |
| cli | clients/cli | CLI | app, core, adapters, engines, wiring | command line client |
| desktop | clients/desktop | DSK | app, core, adapters, engines, wiring | desktop client; separate Go module |

`facade` and `clients/android` are planned ([docs/project.md](docs/project.md#planned-components)); a component enters this table when it is created.

## Commands

```sh
go build -o anysub ./clients/cli                      # command line client
cd clients/desktop && wails3 build                    # desktop client
cd clients/desktop && wails3 generate bindings -ts    # bindings of the frontend
python3 tools/docscheck.py                            # documentation
```

Builds are run by the owner ([Hard constraints](#hard-constraints)).

## Reading order

1. This file, then `Status` in [docs/project.md](docs/project.md#status).
2. The milestone you work on in [docs/project.md](docs/project.md#milestones).
3. `MODULE.md` of each component you touch.
4. The sections of [docs/spec.md](docs/spec.md) that the milestone and `MODULE.md` link to. Do not work from memory of the spec.
5. A topic file, only if the task needs it. Then the code.

`docs/conventions.md` is read when the task touches errors, warnings, secrets, files or processes.

Before changing code run `python3 tools/docscheck.py affected <file...>` and read every `docs/decisions/ADR-nnnn.md` it lists. A change must not contradict an accepted decision.

## Where each fact lives

| Fact | Source of truth |
|---|---|
| Behavior: formats, pipeline, storage, CLI, errors | `docs/spec.md` |
| Types, function signatures, field meaning | Go code and its comments |
| What a component is for, boundaries, invariants, failure behavior | `<component>/MODULE.md` |
| Details of the implementation the spec does not cover | `<component>/docs/<topic>.md` |
| Plan and progress | `docs/project.md` |
| Cross-component conventions | `docs/conventions.md` |
| Why a choice was made, the alternatives rejected | `docs/decisions/ADR-nnnn.md` |

A fact is written in exactly one place. Everything else links to it.
`MODULE.md` links to spec sections and does not retell them; an invariant line is the one allowed short restatement.

## The spec

- Change `docs/spec.md` only when the owner asks for or approves a change of behavior. Edit only the affected lines.
- Do not add features that are not in the spec without the owner's approval.
- If the spec is silent, ambiguous or contradicts the documentation of sing-box or Xray, say so and ask; do not guess silently.

## Documentation rules

- Documentation holds what the code cannot say. It never restates field tables, validation lists or signatures.
- `MODULE.md` (at most 150 lines) follows `docs/component-template.md`. Front matter: `component`, `id`, `status`, `covers`.
- `status: skeleton` while the component has no implementation; set `active` with the first real code.
- Topic files are named after the domain (`link-parsing.md`), one topic, `covers` in front matter, at most 300 lines, listed in `Topics`.
- Headings are named, never numbered (`docs/spec.md` is the exception).
- Invariants are one line each, `<ID>-<n>`, defined only in `Invariants` of the owning `MODULE.md`. IDs are never renumbered or reused.
- The code that enforces an invariant carries a comment `// INV COR-3` at the enforcement point.
- No history and no "was/now" wording: history belongs to git.

## Decisions

A decision records why a choice was made, so that nobody undoes it without knowing the reason.

Write one only when all three hold:
- There was a real alternative that a later reader could reasonably pick.
- The reason is not visible in the code and does not fit in one invariant line.
- Someone who does not know the reason would likely "fix" it and break something.

How to record:
- `python3 tools/docscheck.py decisions new "<title>"`, then fill the file ([format](docs/decision-template.md), at most 30 lines).
- `covers` lists the narrowest files that would break if the decision were undone.
- Cite it in the invariant that depends on it: `(ADR-nnnn)`.
- To change a decision write a new one and mark the old one `status: superseded`, `superseded-by: ADR-nnnn`.
- Never invent a `Why`. If nobody gave it, put a proposal under `Decision proposals` in the final summary and ask.
- A change that contradicts an accepted decision is reported under `Conflicts`; stop or propose a superseding decision.

## Documentation checker

`python3 tools/docscheck.py` (Python 3.9+, no dependencies) checks front matter, section order, line limits, invariant IDs and `INV` comments, links, anchors and decisions.
It does not judge content. `affected` lists the documents whose `covers` match the files. Fix every error before finishing.

## Updating documentation

| Change | Update |
|---|---|
| Behavior approved by the owner | `docs/spec.md` |
| Invariant added, changed or removed | `MODULE.md` and the `// INV` comment |
| New import between components or new third-party dependency | `Dependencies` of `MODULE.md`, the table above |
| Failure behavior | `Failure behavior` of `MODULE.md` |
| File added, removed or changed role | `Code map` of `MODULE.md` |
| Milestone finished or progressed | `Status` in `docs/project.md` |
| A choice that meets the threshold in `Decisions` | a decision file |
| Anything else | nothing |

## Creating a component

1. Create the directory, `MODULE.md` from the template and a `doc.go`.
2. Add the row to `Components`, and remove it from `Planned components`.
3. A component with heavy dependencies gets its own `go.mod` and an entry in `go.work`, and is added to the commands below.

## Code conventions

- Go 1.27, standard library first. A new dependency needs a reason the standard library cannot meet; `core` and `app` take none.
- `context.Context` is passed down; outbound calls and subprocesses have timeouts.
- Errors are wrapped with `%w`.
- Write code in `gofmt` style.

## When to stop and ask the owner

- The spec does not answer a question that changes behavior.
- A change contradicts an accepted decision, or a decision needs a `Why` nobody has given.
- A step needs something only the owner has: a real subscription, a server, a signing key, a device.
- An item of [docs/project.md](docs/project.md#open-questions) blocks the work.

State the question, the options and what it blocks; continue with the parts that do not depend on the answer.

## Finishing a task

Report briefly: what was done, that the code is unchecked, what is left, and `Conflicts` or `Decision proposals` if any.
