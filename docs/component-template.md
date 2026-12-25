# Template of `MODULE.md`

Copy the block below to `<component>/MODULE.md`. Keep the section names and order. Limit: 150 lines.

````markdown
---
component: <name>
id: <ABC>
status: skeleton          # skeleton | active
covers: [<path>/**]
---
# <name>

## Purpose
2-3 lines.

## Boundaries
- Owns: ...
- Does not own: ...

## Interfaces
- What it offers to others, and the spec sections that define it.

## Dependencies
- Imports: ...
- Imported by: ...

## Invariants
- <ABC>-1: one line.

## Failure behavior
- <situation> -> <behavior>.

## Code map
- `<file>.go`: role.

## Topics
- none
````
