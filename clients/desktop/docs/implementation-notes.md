---
covers: [clients/desktop/**, app/**]
---
# Desktop client: notes

Read before changing services or screens. Behavior is in [spec 12.4](../../../docs/spec.md#124-desktop-ui-wails-v3) and [spec 4.6](../../../docs/spec.md#46-client-scenario).

## Scenario editor

- Adding to a group a node that is not in `include` also adds it to `include`. Removing a node from a group does not remove it from `include`.
- A group without settings and without `urltest` is kept: it is part of the client scenario.
- An entry that matches nothing is kept and shown, with an action to remove it.
- Problems and warnings are localized by their code. A warning of a build or a test carries no group and no outbound reference, so `ref-missing` and `group-empty` are shown there as the English message.
- The Xray strategies offered are `leastPing`, `random` and `roundRobin`. `leastLoad` is left out: it is believed to need `burstObservatory`, which the core does not create.

## Limits

- The YAML files have no lock. DSK-4 serializes the changes of the application only, so a CLI command that writes at the same time can lose changes.
- `app` does not store a failed source update: the list of sources shows the failures of the current run of the page.
