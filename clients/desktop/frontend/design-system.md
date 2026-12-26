---
title: "Clearway Design System"
version: 2.0.0-anysub
status: authoritative
language: en (document, identifiers and code); interface — ru, en
audience: [LLM coding agents, frontend engineers, designers]
platform: "anysub desktop client (Wails v3, system webview)"
stack_assumed: "framework-agnostic: CSS custom properties + plain CSS classes; API examples in TypeScript"
reference: "vercel.com — precision and neutral base, with measured color; density, sizes and corner radii reworked"
themes: [light, dark]
compliance: "WCAG 2.2 AA"
---

# Clearway Design System — v2.0

> **In one line.** A precise, mostly neutral interface in the spirit of Vercel with a few deliberate spots of color, spacious, large and softly rounded: there are few elements on screen, and each one is easy to see and press.

## Contents
0. How to use (AI — read first)
1. Principles
2. Visual language
3. Tokens
4. Motion
5. Interaction and UX
6. Components
7. Patterns and page templates
8. Themes
9. Accessibility
10. Copy and localization
11. Architecture
12. Ready-made code
13. NEVER / ALWAYS
14. Definition of Done
15. Appendices

---

## 0. How to use this document

### 0.1 Conventions
- **MUST / MUST NOT / SHOULD / MAY** — as defined in RFC 2119. Violating a `MUST` is a bug.
- Tokens, components and patterns have stable IDs: `--bg-surface`, `Button`, `PATTERN-list`, `MO-press`. Use them; do not reinvent values.
- **The only source of values is the CSS in §12.** The tables in §3 explain their purpose. In case of a discrepancy, §12 wins.
- If existing code contradicts the document, the document wins.

### 0.2 Priority in conflicts
1. Clarity and accessibility
2. Size and spaciousness (do not shrink elements to "make everything fit")
3. Performance
4. Visual consistency
5. Animation

### 0.3 UI generation order
1. Identify the screen's **one main action**.
2. Choose a pattern (§7). List the blocks and remove everything the task can be done without (§1.3).
3. Assemble from the components in §6. Create a new component only if the existing ones do not fit (§15.3).
4. Use only semantic tokens.
5. Implement the states (§6.0), and for data — loading, empty and error.
6. Go through §14.

### 0.4 Quick reference card

| Topic | Rule |
|---|---|
| Base unit | 4 px; spacing is mostly a multiple of 8 |
| Body text | **17 px** |
| Minimum text | **15 px**, never smaller |
| Control height | sm **44** · md **52** (default) · lg **60** |
| Minimum hit area | **44 × 44 px** |
| Icons | **20 / 24 / 32 px**, stroke 2; nothing below 20 |
| Badge | height **32 px** |
| Radii | buttons and chips — pill · fields **14** · rows **18** · cards **24** · dialogs **32** |
| Page gutter | **20** · **32** from 640 · **48** from 1024 |
| Layouts | ≥ 1024 sidebar · 640–1023 collapsed sidebar · < 640 bottom navigation |
| Languages | `ru`, `en`; strings only in the catalogs |
| Main action | `Button primary` (black or white), **one per screen** |
| Accent | blue: focus, links, selection, progress. Not a decorative background |
| Decorative color | `violet`, `pink`, `teal`: marks categories and content, never actions or statuses. **≤ 2 hues per screen** (§3.1.1) |
| Fonts | `Geist` (everything), `Geist Mono` (code and IDs only) |
| Density | ≤ 3 blocks on the first screen, ≤ 3 actions per group |
| Focus | always visible: fields color their border, other controls get an outline (§3.7) |
| Durations | 70 / 120 / 200 / 320 ms |
| Themes | `data-theme="light\|dark"` on `<html>` |

---

## 1. Principles

### 1.1 Context and assumptions
The interface of the anysub desktop client: proxy subscriptions, builds, running a proxy core and latency tests. Behavior is in [the spec](../../../docs/spec.md); this document covers only the look and the interaction.
- A desktop window: default 1100 × 760, minimum 640 × 480.
- Three layouts: ≥ 1024 (expanded sidebar), 640–1023 (collapsed sidebar), < 640 (bottom navigation; 200% zoom reaches it).
- Two interface languages, Russian (`ru`) and English (`en`).
- Light and dark themes are equal.
- Data comes from Go through Wails bindings: loading and errors are normal states.

### 1.2 Principles in descending order of priority

| # | Principle | In practice |
|---|---|---|
| P1 | **One thing at a time** | A screen has one goal and one main button. |
| P2 | **Large and distinct** | Text, icons and pills are readable without squinting. |
| P3 | **Air instead of lines** | Group with spacing and surfaces, not a grid of borders. |
| P4 | **Soft shape** | Generous rounding, concentric radii. |
| P5 | **Neutral base, measured color** | Accent and status colors carry meaning; decorative hues help recognize content. Neutrals dominate. |
| P6 | **Clear without guessing** | Actions have labels, states have words. |

### 1.3 Reference analysis

| Vercel | Decision in Clearway |
|---|---|
| Black-and-white palette, high contrast | **Keep** as the base, **add** three decorative hues |
| Geist, tight large headings | **Keep** (supports Cyrillic) |
| Thin neutral borders | **Keep**, but fewer |
| Overloaded screens | **Change**: density budget below |
| Small 12–14 px text | **Change**: 17 px body, 15 px minimum |
| Small icons and badges | **Change**: icons ≥ 20, badges 32 |
| Small 6–12 px radii | **Change**: 14 / 24 / 32 and pill |
| Decorative grids, technical look | **Remove** |

### 1.4 Density budget (MUST)
- One `primary` button per screen or dialog.
- No more than **3** visible actions per group; the rest go into a "More" menu.
- No more than **3** content blocks on the first screen.
- Navigation: no more than **5** items.
- List row: a title, one line of description, at most **1** badge and **1** action.
- Table: no more than **5** columns; the rest goes on the detail page.
- Dashboard: no more than **4** metrics in the first row.
- Secondary information is revealed on demand (`Disclosure`, detail page).
- Color budget: ≤ **2** decorative hues per screen (charts: ≤ 3 series), ≤ **1** tinted card per screen, roughly ≤ 10% of the first screen in color.

---

## 2. Visual language
- **Background** is nearly white or nearly black. **Surfaces** (cards) differ by tone and a thin border.
- **Shadows** only on floating elements (menu, dialog, toast).
- **Headings** are large, `font-weight: 600`, with negative tracking. Body text has normal tracking, no ALL CAPS.
- **Buttons** are pills. **Fields** are rounded rectangles. **Cards** have a large radius.
- **Concentricity:** radius of a nested element = parent radius − inner padding (no less than 8 px).
- **Color** comes in small solid shapes: icon tiles, category avatars, chart series. Page, header, navigation, fields and buttons stay neutral.
- **No** gradients, glows, glass or background patterns.

---

## 3. Tokens

### 3.0 Architecture
Two levels: **semantic** (`--bg-surface`, changed by theme) and **scales** (`--space-4`, shared). Components MUST NOT contain raw colors, radii or durations. A component's own dimensions (for example, the width of Switch) are allowed inside its own styles.

### 3.1 Color

| Token | Purpose |
|---|---|
| `--bg-canvas` | page background |
| `--bg-surface` | cards, fields, menus |
| `--bg-subtle` | nested blocks, tracks, skeleton |
| `--bg-hover` | hover and pressed |
| `--text-primary` | headings and body text |
| `--text-secondary` | descriptions, captions |
| `--text-tertiary` | metadata, placeholder |
| `--border-subtle` | decorative card borders, dividers |
| `--border-control` | borders of fields, checkboxes, radios (≥ 3:1) |
| `--accent` / `--on-accent` | focus, links, selection, progress |
| `--action-bg` / `--action-fg` | main button |
| `--danger-bg` / `--danger-fg` | destructive action button |
| `--{success,warning,error,info}-fg` / `-bg` | statuses: text or icon / backdrop |
| `--{violet,pink,teal}-fg` / `-bg` / `-solid` | decorative: text and icons / tinted backdrop / chart series and graphics |

`--border-subtle` is not suitable as the only indicator of an interactive element.

**Contrast has been verified by calculation in both themes:** `--text-*`, `--accent` and `--error-fg` are ≥ 4.5:1 on all four backgrounds; status and button pairs are ≥ 4.5:1; `--border-control` on canvas and surface is ≥ 3:1. Every decorative `-fg` is ≥ 4.5:1 on all four backgrounds and on its own `-bg`; every `-solid` is ≥ 3:1 on the same backgrounds; all `--text-*` and `--accent` are ≥ 4.5:1 on every decorative `-bg`. A new color MUST pass the same thresholds.

#### 3.1.1 Color layers

| Layer | Colors | Answers | Where |
|---|---|---|---|
| Neutral | grays, black, white | structure | everything by default, including `primary` |
| Accent | blue | "can I interact, what is selected" | links, focus, selection, progress |
| Status | green, amber, red, blue | "what state is it in" | status badges, notes, field errors |
| Decorative | violet, pink, teal | "what kind of thing is this" | `IconTile`, `Avatar`, tinted `Card`, charts |

Rules:
- Decorative hues MUST NOT be used for buttons, links, fields, focus, selection or statuses.
- A hue is bound to a category (project type, section, person), not to a position in a list. The same thing has the same color on every screen and in both themes.
- Color is never the only difference: a tile has its own icon, an avatar has initials, a chart series has a text label.
- There are exactly three hues. With more categories, the rest stay neutral.
- If a screen looks fine without a colored element and nothing becomes harder to find, leave it neutral.

### 3.2 Typography

| Class | Size / line-height | Weight | Usage |
|---|---|---|---|
| `.t-display` | clamp 40–72 / 1.05 | 600 | rare: one large figure |
| `.t-h1` | clamp 32–44 / 1.15 | 600 | page title |
| `.t-h2` | 28 / 1.25 | 600 | section |
| `.t-h3` | 22 / 1.3 | 600 | card, dialog |
| `.t-body` | **17** / 1.6 | 400 | body text |
| `.t-label` | **16** / 1.4 | 500 | buttons, labels, navigation |
| `.t-meta` | **15** / 1.5 | 400–500 | metadata, badges, hints |

`.sub`, the sentence under a page title, is body text in `--text-secondary`, at most 68ch; it is not `.t-meta`.

- Weights: only 400, 500, 600.
- Numbers in tables and metrics: `font-variant-numeric: tabular-nums`.
- Paragraph width ≤ 68ch. Only short hero and empty-state content is centered.

### 3.3 Spacing
`--space-1…10` = 4, 8, 12, 16, 24, 32, 48, 64, 96, 128.

| Where | Value |
|---|---|
| icon ↔ label | 8 |
| label ↔ field | 8 |
| between fields | 24 |
| inside a card | 32 |
| between cards | 24 |
| between sections | 48 below 1024, 96 from 1024 |

### 3.4 Sizes

| Element | px |
|---|---|
| controls sm / md / lg | 44 / 52 / 60 |
| badge | 32 |
| checkbox, radio | 24 (hit area is the whole row ≥ 44) |
| switch | 52 × 32 |
| list / table row | ≥ 72 / ≥ 60 |
| icons sm / md / lg | 20 / 24 / 32 |
| status indicator with label | 12 |

### 3.5 Radii

| Token | px | Where |
|---|---|---|
| `--radius-sm` | 10 | checkbox (8), small nested blocks |
| `--radius-md` | 14 | fields, menu items |
| `--radius-lg` | 18 | nested panels, toast |
| `--radius-xl` | 24 | cards, menus |
| `--radius-2xl` | 32 | dialogs |
| `--radius-full` | 999 | buttons, chips, badges, switch, segmented |

### 3.6 Elevation and layers
- `--shadow-float`: menu, toast. `--shadow-modal`: dialogs.
- Z-index: `--z-header` 10, `--z-overlay` 100, `--z-toast` 200.

### 3.7 Borders and focus
Border 1 px. Focus is always visible, and its shape follows the element:

| Element | Focus |
|---|---|
| field (`.input`) | the border itself takes the color, with no gap: 1 px `--accent` border + 1 px `box-shadow`, `outline: 2px solid transparent` (keeps focus visible in forced-colors mode) |
| invalid field | 1 px `--error-fg` border + 1 px shadow; 2 px shadow when focused |
| button inside a field | `outline: 3px solid var(--accent); outline-offset: -6px` |
| everything else | `outline: 3px solid var(--accent); outline-offset: 2px` |

### 3.8 Icons
- Set: **Lucide**, `stroke-width: 2`, one for the whole project.
- Sizes only 20, 24, 32. Color is `currentColor`.
- An icon without a label is allowed only for universally known actions: close, back, menu, search, "more". `aria-label` is required.
- No decorative icons next to every item and heading. An `IconTile` is allowed where the icon and hue identify a category (§6.25).

### 3.9 Grid

| Window width | Shell | Gutter (`--gutter`) |
|---|---|---|
| < 640 | one column, navigation fixed at the bottom | 20 |
| 640–1023 | sidebar 84 (collapsed by default) + content | 32 |
| ≥ 1024 | sidebar 264 + content | 48 |

`.main` is at most `--w-wide` plus two gutters, centered, padded `--space-7` × `--gutter`. `.page` is at most `--w-content`, centered, and is a size container.
- `.cols`: two columns when the **page container** is at least 720 wide, otherwise one.
- Settings grid: one column; two from a 1024 viewport, aligned to the start.

---

## 4. Motion

### 4.1 Rules
- Motion explains where an element came from. No decorative looping animations.

### 4.2 Tokens
`--dur-focus` 70 · `--dur-fast` 120 · `--dur-base` 200 · `--dur-slow` 320. `--ease-out` — enter, `--ease-in` — exit.

### 4.3 Patterns

| ID | What happens |
|---|---|
| `MO-press` | `scale(.97)`, fast |
| `MO-field-focus` | field focus and blur: `border-color` + `box-shadow`, `--dur-focus`, `ease-out` |
| `MO-pop` | menu, dialog: opacity + `scale(.96→1)`, base |
| `MO-sheet` | dialog below 640: `translateY(100%→0)`, slow |
| `MO-toast` | `translateY(12px→0)` + opacity, base |
| `MO-drawer` | grid row `0fr→1fr`, base |
| `MO-turn` | disclosure chevron rotates 180°, base |
| `MO-slide` | switch thumb and shell column change, base |
| `MO-shimmer` | skeleton highlight via `translateX` |

### 4.4 Reduced motion
With `prefers-reduced-motion: reduce`, disable movement, scaling and shimmer; switch instantly or use a short fade.

---

## 5. Interaction and UX

### 5.1 Basic rules
- Press feedback < 100 ms.
- Hover only enhances; everything is available without hover.
- Undo is better than confirmation: after a reversible action, show a toast with "Undo". Use a dialog only for irreversible actions.
- Do not lose entered data on errors or back navigation.

### 5.2 Forms
- One column. The label is always above the field; a placeholder does not replace a label.
- No more than 5 fields per group; split long forms into steps.
- Validate on blur; after an error, validate as the user types.
- Do not disable the submit button because of invalid input: on press, show the errors and move focus to the first one.

### 5.3 Loading
| Wait | What to show |
|---|---|
| < 200 ms | nothing |
| page or list loading | `Skeleton` shaped like the upcoming content |
| action triggered by a button | spinner inside the button, width unchanged |
| > 5 s | progress or an explanation, and the option to cancel |

---

## 6. Components

### 6.0 State matrix (MUST for interactive components)

| State | Rule |
|---|---|
| default | base tokens |
| hover | `--bg-hover`, or `opacity: .88` for filled ones; only `(hover: hover)` |
| focus-visible | focus §3.7 |
| pressed | `MO-press` |
| disabled | `opacity: .45`, `cursor: not-allowed`; the reason is written nearby |
| loading | `aria-busy="true"`, repeated presses are ignored |
| selected | fill **and** a checkmark or indicator, not color alone. `SegmentedControl` is the exception: a surface fill and weight 500 |
| error | color + icon + text, `aria-invalid="true"` |

Components do not set their own outer margins: the parent controls spacing through `gap`.

### 6.1 Button — `.btn`
**Purpose:** an action. For navigation, use `<a class="btn">`.

| Variant | Class | When |
|---|---|---|
| primary | `.btn.btn-primary` | main action, one per screen |
| secondary | `.btn.btn-secondary` | alternative |
| ghost | `.btn.btn-ghost` | cancel, tertiary |
| danger | `.btn.btn-danger` | delete confirmation |

Sizes: `.btn-sm` 44, default 52, `.btn-lg` 60. `.btn-block` — full width.

```ts
interface ButtonProps {
  variant?: 'primary' | 'secondary' | 'ghost' | 'danger'; // default 'secondary'
  size?: 'sm' | 'md' | 'lg';                              // default 'md'
  block?: boolean; loading?: boolean; disabled?: boolean;
  type?: 'button' | 'submit';                             // default 'button'
  href?: string;
}
```
The label is a verb, 1–3 words: "Create project", not "OK".

### 6.2 IconButton — `.btn.btn-icon`
A square 44 or 52 px area, round shape, 24 icon. `aria-label` is required. Combines with `.btn-ghost` or `.btn-secondary`.

### 6.3 Link
`--accent`, always underlined within text.

### 6.4 TextField — `.field`
**Anatomy:** label → input → hint or error. Height 52, text 17 px, radius 14. Focus: §3.7.

A value the user only reads and takes elsewhere is not a field: use [CopyField](#627-copyfield--copy).

The label is only as wide as its text, so a click beside it does not focus the field. Pressing the label of a focused field MUST NOT blur it (cancel `mousedown` on the label).
```html
<div class="field">
  <label for="email">Email</label>
  <input class="input" id="email" type="email" autocomplete="email" aria-describedby="email-msg">
  <p class="field-msg" id="email-msg">We will send you a sign-in link</p>
</div>
```
Error: `aria-invalid="true"`; in `.field-msg.is-error`, a 20 `circle-alert` icon and text saying what to fix. `textarea.input` — at least 128 px.

### 6.5 Select and Combobox
- ≤ 4 options — `SegmentedControl` or radio cards.
- 5–12 — native `<select class="input">`.
- \> 12 — Combobox with search following the WAI-ARIA pattern. Items ≥ 48 px.

### 6.6 Checkbox, Radio — `.choice`
A native 24 px input inside `<label class="choice">`; the whole row is clickable.

### 6.7 Switch — `.switch`
`<input type="checkbox" role="switch">`. For settings applied instantly and for membership inside a draft form that has a "Save". The label describes the "on" state.

### 6.8 SegmentedControl — `.seg`
A pill track on `--bg-subtle` with padding `--space-1`, scrolling sideways when it does not fit. Items are at least `--control-sm` high. The selected item has a `--bg-surface` fill and weight 500, no border and no checkmark. Focus: a 3 px accent outline on the item. Below 440 the items use `--text-meta` and `--space-2` inline padding.
Two modes with one look: radio inputs for a value, buttons with `aria-pressed` for page tabs.

### 6.9 Chip — `.chip`
A filter: `<button aria-pressed>`, height 44; selected — a `check` icon before the label and an inverted fill. No more than 5 in a row.

### 6.10 Badge — `.badge`
A status, not a button. Height **32**, text 15/500. A toned badge has a 20 icon before the word: `check` for success, warning and info, `circle-alert` for error. Variants `.is-success|warning|error|info`. Always contains a word: "Error", not just a red dot. Badges do not take decorative hues, so a colored badge always means a state.

A badge without a variant is neutral and has no icon; it names a state that needs no severity (a disabled key).

### 6.11 Card — `.card`
Radius 24, padding 24/32, `--border-subtle` border, no shadow. A clickable card is `<a class="card card-link">` with no nested buttons. A card inside a card is forbidden; only a `.panel` is allowed inside.

`.card.is-tinted.hue-*` is a highlighted card: tinted background, no border. At most one per screen, for the block that should be noticed first (onboarding, a featured item). Not for forms, errors or warnings.

### 6.12 ListRow and ObjectRow — `.row`
Rows are tinted cards, not divided lines. The list is a column with a `--space-3` gap inside a `.card.list` (padding `--space-3`). A row is on `--bg-subtle`, radius `--radius-lg`, at least 5rem high, padded `--space-3` × `--space-5`; hover `--bg-hover` only with `(hover:hover)`. The whole row is clickable: a press on its padding opens the row's button.
- **ListRow:** `IconTile` · title 17/500 + description 15 · badge · 20 `chevron-right`. Below 640 the badge goes under the text.
- **ObjectRow** (builder): a main button `.open` (title 500, meta `.t-meta`), at most one action button and one `chevron-right`. A dim row (`is-dim`) uses `--text-tertiary` and normal weight.
- **Group row** `.row.grp`: a grip `.handle` (`grab`, `touch-action:none`, at least 1.5rem wide), the main button and a ghost `more-v` icon button that opens the Menu.

### 6.13 Tabs
Page sections are a `SegmentedControl` in button mode (§6.8).

### 6.14 Disclosure — `.more`
Native `<details>/<summary>`; the summary is at least `--control-md` high (`--control-sm` in `.plain`) with a chevron that turns 180° when open. A card disclosure (`details.card.more.plain`) has a heading as its summary title and no divider.

### 6.15 Dialog — `.dialog`
`<dialog>` + `showModal()`. Width ≤ 520, radius 32, centered. A header (`.head`: h3 title and a 44 close button), the content (`.body`) and the action row (`.actions`). One `primary` button.
- **Destructive action:** at the start of the action row, `--error-fg`, `margin-inline-end:auto`.
- **Tall dialog** `.dialog.is-tall`: constant height `min(40rem, 92dvh)`; header and actions never move, the body scrolls with a stable gutter. It is the card of one object. Operations that keep it open sit in the "Technical details" Disclosure as full-width `secondary` buttons with an icon, together with its CopyFields.
- **Bottom sheet below 640:** full width, rounded top corners, `MO-sheet`, bottom padding includes `env(safe-area-inset-bottom)`; a tall dialog is 92dvh.
- **Stacking:** a dialog may open over a dialog in the membership flow of a group (menu → subscription window, menu → "Add subscription"). `Esc` closes the top one only; focus returns to what opened it.

**Scrollbars** are the thin ones of `base.css` everywhere; a component does not restyle them.

### 6.16 Menu — `.gm`
A popup under its row: inline end `--space-4`, top `calc(100% - var(--space-3))`, at least 13rem wide, padding `--space-2`, `--bg-surface`, a `--border-subtle` border, radius `--radius-lg`, `--shadow-float`. Items are ghost small buttons aligned to the start with `role="menuitem"`. `Esc` closes it and returns focus to the opener. WAI-ARIA Menu Button pattern.

### 6.17 Toast and Note
- **Toast** `.toast`: a brief result, 5 s, 8 s with "Undo" (a ghost small button by the text). One at a time, pausing on hover and focus. It is placed inside the topmost open `<dialog>` if there is one, otherwise in `body`, so it shows above a modal. An error toast is tinted `--error-bg`. Do not put errors that require action in a toast.
- **Note** `.note`: a persistent message in the page flow; a 20 `circle-alert` icon and text on a tone (`is-error`, `is-warning`, `is-info`), radius `--radius-lg`. `role="alert"` for errors, `role="note"` otherwise. It may hold one small `secondary` button at the end; below 640 the button takes its own full-width line.

### 6.18 Tooltip
Supplementary explanation only, 15 px text. Important information in a tooltip is forbidden.

### 6.19 Skeleton, Spinner, Progress
`.skeleton` matches the height of the real content. `.spinner` 24 px — only inside buttons and small areas. `<progress>` 12 px high with a label.

### 6.20 EmptyState and ErrorState — `.card.state`
A card with a 32 icon, an h3 title, one sentence and one button, centered. Empty says what to do; "Nothing found" offers "Reset filters"; an error has a `circle-alert` icon and offers "Retry". Loading shows skeletons shaped like the rows.

### 6.21 App shell
- **Grid** `.app`: `264px` and the content; collapsed (from 640) `84px`; the column change takes `--dur-base`. `.main` is focusable (`tabindex="-1"`).
- **Sidebar** `.side`: sticky, full height, `--bg-surface`, a border on the inline end. The top holds the brand and a fold button (`panel-left`, ghost, small, icon-only). Items are 48 high with a 24 icon; the current one has `aria-current`. The foot holds ThemeControl, then LanguageControl.
- **Fold:** collapsed by default from 640 to 1023, expanded from 1024; not stored; crossing 1024 applies the default again. Collapsed items show only icons and keep their names as `title`.
- **Below 640:** the sidebar is fixed to the bottom as a row of the first four items, icon over label, at least 3.5rem high, with the safe area below; the top and the foot are hidden; `.main` reserves `104px` plus the safe area. The Settings page then starts with an "Appearance" card with two segmented controls (theme, language).
- No header bar and no account controls. The window frame belongs to the system.

### 6.22 Table — `.table`
≤ 5 columns, rows ≥ 60, text 16, headers 15/500 without ALL CAPS. Numbers are right-aligned. Below 640 it turns into a `.list`.

### 6.23 Metric
15 label → h1 value with `tabular-nums` → a note in words ("+12% this week"). Bar charts: bars ≤ 44 px wide, `--radius-sm` corners at the top and 4 px at the base. Charts: ≤ 3 series, labels ≥ 15 px. A single series uses `--chart-1`; further series use `--chart-2` and `--chart-3`, each with a text label or a distinct line style. Metric values stay neutral.

### 6.24 Avatar and Divider
Avatar 44 or 64 px, round; without a photo, initials on a decorative tint (`.avatar.hue-*`), neutral if no hue is assigned. Divider 1 px `--border-subtle`, only inside lists and menus.

### 6.25 IconTile — `.tile`
**Purpose:** recognize a category at a glance. Not a button.
**Anatomy:** a 44 px (or 64 px, `.tile-lg`) square, radius 14 (18), a 24 (32) icon in the hue's `-fg` on its `-bg`.
```html
<span class="tile hue-violet" aria-hidden="true"><svg class="icon icon-md">…</svg></span>
```
The category MUST also be readable as text nearby. Without `.hue-*` the tile is neutral. Builds are pink, sources teal, scenarios violet.

### 6.26 ThemeControl
"Change theme" (`sun-moon`), a drawer control. Options: "Light" (`sun`), "Dark" (`moon`), "Device" (`monitor`) — the `theme` values `light`, `dark`, `system`. A choice applies at once and is saved.

**Drawer control** (shared with §6.28):
1. A button `.item`: 24 icon, label, `chevron-down` at the end (`chevron-up` while open), `aria-expanded`, `aria-controls`. Collapsed sidebar: icon only, with `title`.
2. Under it a `.drawer` whose grid row goes `0fr → 1fr`; closed means `inert`.
3. Options are `.item` buttons with `aria-pressed`, an icon and a label, and a `check` at the end when selected (hidden when collapsed; the selected option then has a `--border-control` border). Their focus ring is drawn inside.
4. One button opens the list; it never changes the value by itself. Opening one control closes the other. A click outside, `Esc` and a choice close the drawer; after `Esc` or a choice focus returns to the control's button.
5. A choice does not rebuild the sidebar.

### 6.27 CopyField — `.copy`
**Purpose:** a value the user takes elsewhere: an ID, a username, a key, a secret.
**Anatomy:** a plate on `--bg-subtle`, radius 18 · a column with the caption (`.t-meta`) and the value (`--font-mono`, `--text-meta`, wraps anywhere) · ghost 44 px icon buttons at the end, each with an accessible name and `title`. The last one is Copy (`copy`); the result is a toast.

**Secret variant:** the value starts masked with `•`, one for each character, every time the field appears. An eye button (`eye` / `eye-off`, `aria-pressed`) before Copy reveals and hides it. Copy works in both states and goes through `shared/lib/clipboard` (the Wails clipboard). While masked, the dots are hidden from screen readers and a hidden text says that the value is hidden.

Generated YAML is not a CopyField: it is a preformatted block (`--font-mono`, `--text-meta`, on `--bg-subtle`, scrolling in itself) with a "Copy" button below.

- MUST: such a value is shown in a CopyField. MUST NOT: a read-only or disabled input, plain "ID: 123" text or a `code` element in a detail view or dialog.
- Inside a clickable row, a list row or a checkbox label the value stays plain text (buttons are never nested); the CopyField is in the detail view of that entity.
- An input is only for a value the user types.

---

### 6.28 LanguageControl
"Language" (`languages`), a drawer control (§6.26). Options: Russian and English, each labelled with its own name, each with a code mark (`RU`, `EN`: `.t-label` centered in an icon-wide box). Option names are never translated. A choice switches the whole interface without a reload, sets `<html lang>` and the document title, and is saved.

### 6.29 FactList — `.facts`
A `dl` grid `auto minmax(0,1fr)`, gap `--space-3` × `--space-5`; terms are `--text-tertiary`.

### 6.30 CodeBlock
The generated YAML: a preformatted block on `--bg-subtle`, radius `--radius-lg`, mono `--text-meta`, wrapping anywhere, with a small `secondary` "Copy" button (`copy`) below.

### 6.31 PageColumns — `.cols`
Columns of blocks (`section.card.stack` with an `h2` at `--text-h3` size), §3.9.

---

## 7. Patterns and page templates

### 7.1 Page anatomy
```
.main > .page
  h1[tabindex="-1"]
  .sub            one sentence
  toolbar         chips and actions, search below
  content
```

### 7.2 Templates

| ID | Composition |
|---|---|
| `PATTERN-list` | h1 + `.sub` → toolbar (chips "All" + filters at the start; actions and the primary "Create" with `plus` at the end) → search → `.card.list` of tinted rows, or the "Nothing found" state |
| `PATTERN-builder` | back button (ghost small, `chevron-right` turned 180°) → h1 → `.sub` → tabs → notes → `.cols` of blocks → bottom bar (destructive at the start, `primary` "Save" at the end) |
| `PATTERN-settings` | a `.grid` of cards, one per topic; switches apply at once, forms save with a small block "Save" in the card; "Appearance" card below 640 |
| `PATTERN-detail` | back button → h1 → notes → `.cols` → bar `end` (delete, primary "Save") |
| `PATTERN-error-page` | `.card.state` + "Go to the first page" |

A choice of 4 options or fewer whose translated labels are each shorter than 12 characters is a segmented control with the label as its caption; anything else is a native select.

---

## 8. Themes
- `<html data-theme="light|dark">`. The choice is `theme` of `desktop.yaml` (`system`, `light`, `dark`; [spec 4.5](../../../docs/spec.md#45-desktopyaml)). Browser storage does not hold it.
- To avoid a flash, the script from §12.3 goes in `<head>` before the styles.
- Components do not check the theme; they only use tokens.
- In the dark theme, the main button is white with black text; surfaces are lighter than the background.
- The choice is made with `ThemeControl` (§6.26); below 640, with the "Appearance" card. The label of `system` is "Device".

---

## 9. Accessibility
- Text ≥ 4.5:1; control borders, icons and focus ≥ 3:1.
- Everything is keyboard operable; focus order matches visual order.
- Semantic HTML: `button`, `a`, `label`, `dialog`; one `h1`; heading levels are not skipped.
- A "Skip to content" link is first in the DOM.
- 200% zoom and the minimum window without horizontal page scrolling. Font sizes in `rem`.
- Asynchronous results are announced via `aria-live="polite"`.
- On route change, focus moves to the `h1`.
- `<html lang>` holds the interface language; the document title is `<page title> — anysub` in that language.

---

## 10. Copy and localization
- Russian and English. Short, calm, sentence case. No jargon, exclamation marks or ALL CAPS.
- Every user-visible string, including `aria-label`, `title`, placeholders, toasts and the document title, is a key in the catalogs of `shared/i18n/locales`. The English catalog is the type; the Russian one has exactly the same keys.
- A sentence is one key with named parameters; translated fragments are never concatenated.
- Numbers, dates and relative times use `Intl` with the active locale through `shared/lib/format`.
- Counts: English uses plural forms; Russian uses the label form (a noun, a colon, the number), which needs no inflection.
- Terms are the same everywhere; `outbound` stays Latin in both languages.
- Text from Go that has no code is technical: shown verbatim in English after a localized lead-in, never instead of it. Coded problems and warnings are localized; an unknown code shows the English message.
- The apostrophe is `’`; quotation marks follow the language.
- A button names the result: "Delete build". An error says what happened and what to do.
- Labels are not truncated with an ellipsis; no fixed-width buttons.
- Use logical properties (`margin-inline`, `inset-block-end`).

---

## 11. Architecture
The frontend follows [Feature-Sliced Design](https://feature-sliced.design). A layer imports only from the layers below it.
```
src/
  app/            entry point, router, providers
    styles/       tokens.css  base.css   (global styles only)
  pages/<slice>/  one screen: ui/ model/ api/, public API in index.ts
  widgets/        large blocks reused by several pages
  features/       user actions reused by several pages
  entities/       business entities reused by several pages
  shared/         no business logic
    ui/<name>/    Button, TextField, Dialog …, public API in index.ts
    icons/        Lucide re-exports
    api/          the only place that imports the Wails bindings
    theme/  lib/
    i18n/         vue-i18n instance, language, issue texts, locales/{en,ru}/
```
- Code used by one page stays in that page. It moves to `widgets`, `features` or `entities` when a second page needs it; these layers are not created empty.
- A slice or a `shared` segment is imported only through its `index.ts`.
- Import order: tokens → base, before any component.
- Fonts are self-hosted: the `@fontsource-variable/geist` and `geist-mono` packages; import both packages in the entry point.
- Component props repeat the variant names from §6.
- `shared/i18n` holds every string; the only dependency for it is `vue-i18n`.
- Styles follow §11.1.
### 11.1 Where styles live
| What | Where |
|---|---|
| tokens | `app/styles/tokens.css` |
| reset, typography, default focus, reduced motion, utilities that belong to no component (`.icon`, `.container`, `.stack`) | `app/styles/base.css` |
| everything that concerns one component, including its states, media queries and keyframes | `<style scoped>` of that component |

- MUST NOT: put a component's or a page's styles into a global CSS file.
- A style needed by two components means a shared component in `shared/ui`, not a global class. For example, a link that looks like a button is `Button` with `href`.
- A parent may place a child component (position, grid cell, focus offset) from its own styles.

---

## 12. Ready-made code

### 12.1 `tokens.css`
```css
:root {
  color-scheme: light;
  --bg-canvas:#FAFAFA; --bg-surface:#FFFFFF; --bg-subtle:#F2F2F2; --bg-hover:#EBEBEB;
  --text-primary:#0A0A0A; --text-secondary:#454545; --text-tertiary:#636363;
  --border-subtle:#E4E4E4; --border-control:#858585;
  --accent:#005BD3; --on-accent:#FFFFFF;
  --action-bg:#0A0A0A; --action-fg:#FFFFFF;
  --danger-bg:#B4141E; --danger-fg:#FFFFFF;
  --success-fg:#0F6B32; --success-bg:#E7F6EC;
  --warning-fg:#8A4B00; --warning-bg:#FFF1DB;
  --error-fg:#B4141E;   --error-bg:#FDECEC;
  --info-fg:#0054C2;    --info-bg:#E8F1FF;
  --violet-fg:#6B2FD6; --violet-bg:#F1EAFE; --violet-solid:#8B52F0;
  --pink-fg:#B01A66;   --pink-bg:#FDEAF3;   --pink-solid:#DB2F83;
  --teal-fg:#00695F;   --teal-bg:#E0F5F2;   --teal-solid:#0B8A7D;
  --chart-1:var(--accent); --chart-2:var(--pink-solid); --chart-3:var(--teal-solid);
  --scrim:rgb(0 0 0 / .45);
  --shadow-float:0 8px 24px rgb(0 0 0 / .12);
  --shadow-modal:0 24px 64px rgb(0 0 0 / .22);

  --font-sans:"Geist Variable",system-ui,sans-serif;
  --font-mono:"Geist Mono Variable",ui-monospace,monospace;
  --text-display:clamp(2.5rem,1.5rem + 4vw,4.5rem);
  --text-h1:clamp(2rem,1.6rem + 1.5vw,2.75rem);
  --text-h2:1.75rem; --text-h3:1.375rem;
  --text-body:1.0625rem; --text-label:1rem; --text-meta:.9375rem;

  --space-1:.25rem; --space-2:.5rem; --space-3:.75rem; --space-4:1rem; --space-5:1.5rem;
  --space-6:2rem; --space-7:3rem; --space-8:4rem; --space-9:6rem; --space-10:8rem;

  --control-sm:2.75rem; --control-md:3.25rem; --control-lg:3.75rem;
  --icon-sm:1.25rem; --icon-md:1.5rem; --icon-lg:2rem;

  --radius-sm:10px; --radius-md:14px; --radius-lg:18px;
  --radius-xl:24px; --radius-2xl:32px; --radius-full:999px;

  --w-narrow:640px; --w-content:960px; --w-wide:1200px; --gutter:20px;
  --z-header:10; --z-overlay:100; --z-toast:200;

  --dur-focus:70ms; --dur-fast:120ms; --dur-base:200ms; --dur-slow:320ms;
  --ease-out:cubic-bezier(.16,1,.3,1); --ease-in:cubic-bezier(.7,0,.84,0);
}
:root[data-theme="dark"] {
  color-scheme: dark;
  --bg-canvas:#0A0A0A; --bg-surface:#141414; --bg-subtle:#1F1F1F; --bg-hover:#292929;
  --text-primary:#F5F5F5; --text-secondary:#C4C4C4; --text-tertiary:#A3A3A3;
  --border-subtle:#2E2E2E; --border-control:#737373;
  --accent:#5AA2FF; --on-accent:#06121F;
  --action-bg:#F5F5F5; --action-fg:#0A0A0A;
  --danger-bg:#FF8A8F; --danger-fg:#210405;
  --success-fg:#5FD68A; --success-bg:#0F2A19;
  --warning-fg:#FFC266; --warning-bg:#2E2008;
  --error-fg:#FF8A8F;   --error-bg:#33100F;
  --info-fg:#7DB5FF;    --info-bg:#0C203B;
  --violet-fg:#B99BFF; --violet-bg:#21163A; --violet-solid:#9A72F5;
  --pink-fg:#FF8CC3;   --pink-bg:#351224;   --pink-solid:#EC5A9E;
  --teal-fg:#4FD8C6;   --teal-bg:#082A27;   --teal-solid:#22B5A4;
  --scrim:rgb(0 0 0 / .7);
}
@media (min-width:640px)  { :root { --gutter:32px; } }
@media (min-width:1024px) { :root { --gutter:48px; } }
```

### 12.2 `base.css`
```css
*,*::before,*::after { box-sizing:border-box; }
body { margin:0; background:var(--bg-canvas); color:var(--text-primary);
  font:400 var(--text-body)/1.6 var(--font-sans); -webkit-font-smoothing:antialiased; }
h1,h2,h3,p { margin:0; text-wrap:pretty; }
h1,h2,h3 { font-weight:600; letter-spacing:-.025em; }
h1,.t-h1 { font-size:var(--text-h1); line-height:1.15; }
h2,.t-h2 { font-size:var(--text-h2); line-height:1.25; }
h3,.t-h3 { font-size:var(--text-h3); line-height:1.3; }
.t-display { font-size:var(--text-display); line-height:1.05; font-weight:600; letter-spacing:-.04em; }
.t-body { font-size:var(--text-body); }
.t-label { font-size:var(--text-label); font-weight:500; line-height:1.4; }
.t-meta { font-size:var(--text-meta); line-height:1.5; color:var(--text-tertiary); }
a { color:var(--accent); text-underline-offset:.2em; }
button,input,select,textarea { font:inherit; color:inherit; }
:focus-visible { outline:3px solid var(--accent); outline-offset:2px; }
.icon { inline-size:var(--icon-sm); block-size:var(--icon-sm); flex:none; }
.icon-md { inline-size:var(--icon-md); block-size:var(--icon-md); }
.icon-lg { inline-size:var(--icon-lg); block-size:var(--icon-lg); }
.stack { display:flex; flex-direction:column; gap:var(--space-5); }
:root { --scrollbar-size:.5rem; --scrollbar-thumb:color-mix(in srgb, var(--text-tertiary) 35%, transparent); }
@supports not selector(::-webkit-scrollbar) {
  * { scrollbar-width:thin; scrollbar-color:var(--scrollbar-thumb) transparent; }
}
@media (hover:hover) and (pointer:fine) {
  ::-webkit-scrollbar { inline-size:var(--scrollbar-size); block-size:var(--scrollbar-size); }
  ::-webkit-scrollbar-track,::-webkit-scrollbar-corner { background:transparent; }
  ::-webkit-scrollbar-thumb { border:2px solid transparent; border-radius:var(--radius-full);
    background:var(--scrollbar-thumb) padding-box; }
  ::-webkit-scrollbar-thumb:hover { background-color:var(--text-tertiary); }
}
@media (prefers-reduced-motion:reduce) {
  *,*::before,*::after { animation:none !important; transition-duration:.01ms !important; }
}
html { scrollbar-gutter:stable; }
h1:focus,h1:focus-visible,.main:focus-visible { outline:none; }
[hidden] { display:none !important; }
svg.icon { fill:none; stroke:currentColor; stroke-width:2; stroke-linecap:round; stroke-linejoin:round; }
```

### 12.3 Flash-free theme and language (`<head>`)
The device theme and language are applied until the saved preferences are loaded.
```html
<script>
  document.documentElement.dataset.theme = matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
  document.documentElement.lang = navigator.languages.map((l) => l.slice(0, 2)).find((l) => l === 'ru' || l === 'en') || 'en';
</script>
```

### 12.4 Component styles
Reference CSS. Each block goes into the `<style scoped>` of its component (§11.1); do not collect them in one file. Status and hue classes are declared by each component that uses them.
```css
/* UiButton, SkipLink */
.btn { display:inline-flex; align-items:center; justify-content:center; gap:var(--space-2); min-block-size:var(--control-md); padding:var(--space-2) var(--space-5); border:1px solid transparent; border-radius:var(--radius-full); background:transparent; font-size:var(--text-label); font-weight:500; line-height:1.3; text-decoration:none; color:var(--text-primary); cursor:pointer; transition:transform var(--dur-fast), opacity var(--dur-fast), background-color var(--dur-fast); }
.btn:active { transform:scale(.97); }
.btn-sm { min-block-size:var(--control-sm); padding-inline:var(--space-4); }
.btn-lg { min-block-size:var(--control-lg); padding-inline:var(--space-6); font-size:var(--text-body); }
.btn-block { inline-size:100%; }
.btn-icon { inline-size:var(--control-md); padding:0; }
.btn-icon.btn-sm { inline-size:var(--control-sm); }
.btn-primary { background:var(--action-bg); color:var(--action-fg); }
.btn-secondary { background:var(--bg-surface); border-color:var(--border-control); }
.btn-danger { background:var(--danger-bg); color:var(--danger-fg); }
.btn:disabled,.btn[aria-disabled="true"] { opacity:.45; cursor:not-allowed; transform:none; }
@media (hover:hover) { .btn-primary:not(:disabled):hover,.btn-danger:not(:disabled):hover { opacity:.88; } }
@media (hover:hover) { .btn-secondary:not(:disabled):hover,.btn-ghost:not(:disabled):hover { background:var(--bg-hover); } }
.btn { flex:none; }
.skip { position:absolute; inset-inline-start:var(--space-4); inset-block-start:var(--space-4); z-index:var(--z-header); transform:translateY(-200%); }
.skip:focus-visible { transform:none; }
.btn.del { color:var(--error-fg) }

/* UiCard, StatusState */
.card { padding:var(--space-5); background:var(--bg-surface); border:1px solid var(--border-subtle); border-radius:var(--radius-xl); }
@media (min-width:640px) { .card { padding:var(--space-6); } }
.card.list { padding:var(--space-3); }
.state { display:flex; flex-direction:column; align-items:center; gap:var(--space-4); text-align:center; }

/* UiChip */
.chip { display:inline-flex; align-items:center; gap:var(--space-2); min-block-size:var(--control-sm); padding-inline:var(--space-4); border:1px solid var(--border-control); border-radius:var(--radius-full); background:var(--bg-surface); font-size:var(--text-label); cursor:pointer; }
.chip[aria-pressed="true"] { background:var(--action-bg); color:var(--action-fg); border-color:var(--action-bg); }

/* UiBadge (tone classes are also declared by UiNote and UiToast) */
.badge { display:inline-flex; align-items:center; gap:.375rem; min-block-size:2rem; padding-inline:var(--space-3); border-radius:var(--radius-full); background:var(--bg-subtle); font-size:var(--text-meta); font-weight:500; white-space:nowrap; }
.is-success { background:var(--success-bg); color:var(--success-fg); }
.is-warning { background:var(--warning-bg); color:var(--warning-fg); }
.is-error { background:var(--error-bg); color:var(--error-fg); }
.is-info { background:var(--info-bg); color:var(--info-fg); }

/* IconTile */
.tile { display:inline-grid; place-items:center; flex:none; inline-size:var(--control-sm); block-size:var(--control-sm); border-radius:var(--radius-md); background:var(--bg-subtle); color:var(--text-primary); }
.tile-lg { inline-size:4rem; block-size:4rem; border-radius:var(--radius-lg); }
.hue-violet { background:var(--violet-bg); color:var(--violet-fg); }
.hue-pink { background:var(--pink-bg); color:var(--pink-fg); }
.hue-teal { background:var(--teal-bg); color:var(--teal-fg); }

/* TextField, UiTextarea, UiSelect */
.field { display:flex; flex-direction:column; gap:var(--space-2); }
.field label { align-self:flex-start; font-size:var(--text-label); font-weight:500; }
.input { inline-size:100%; min-block-size:var(--control-md); padding:var(--space-3) var(--space-4); background:var(--bg-surface); border:1px solid var(--border-control); border-radius:var(--radius-md); font-size:var(--text-body); box-shadow:0 0 0 0 transparent; transition:border-color var(--dur-focus) ease-out,box-shadow var(--dur-focus) ease-out; }
.input::placeholder { color:var(--text-tertiary); }
.input:focus,.input:focus-visible { outline:2px solid transparent; outline-offset:0; border-color:var(--accent); box-shadow:0 0 0 1px var(--accent); }
.input[aria-invalid="true"] { border:1px solid var(--error-fg); box-shadow:0 0 0 1px var(--error-fg); }
.input[aria-invalid="true"]:focus { border-color:var(--error-fg); box-shadow:0 0 0 2px var(--error-fg); }
.input-wrap { position:relative; display:flex; }
.input-wrap.has-action .input { padding-inline-end:var(--space-8); }
.input-action { position:absolute; inset-inline-end:0; inset-block:0; display:flex; align-items:center; }
.input-action .btn:focus-visible { outline-offset:-6px; }
select.input { appearance:auto }
textarea.input { min-block-size:8rem; resize:vertical; }
.field-msg { display:flex; gap:var(--space-2); align-items:center; font-size:var(--text-meta); color:var(--text-secondary); }
.field-msg.is-error { color:var(--error-fg); }

/* UiSwitch, UiCheckbox */
.choice { display:flex; align-items:center; justify-content:space-between; gap:var(--space-3); min-block-size:var(--control-sm); cursor:pointer; }
.switch { appearance:none; position:relative; inline-size:52px; block-size:32px; margin:0; flex:none; border-radius:var(--radius-full); background:var(--border-control); cursor:pointer; }
.switch::after { content:""; position:absolute; inset-block-start:4px; inset-inline-start:4px; inline-size:24px; block-size:24px; border-radius:50%; background:var(--bg-surface); transition:transform var(--dur-base) var(--ease-out); }
.switch:checked { background:var(--accent); }
.switch:checked::after { transform:translateX(20px); }
[dir="rtl"] .switch:checked::after { transform:translateX(-20px); }
.sw { display:flex;justify-content:space-between;align-items:center;gap:var(--space-4);min-block-size:var(--control-sm);cursor:pointer }
.sw h2 { min-inline-size:0 }
.choice input:not(.switch) { inline-size:24px; block-size:24px; margin:0; flex:none; accent-color:var(--accent); }

/* UiSegmented */
.seg { display:flex;gap:var(--space-1);padding:var(--space-1);border-radius:var(--radius-full);background:var(--bg-subtle);overflow-x:auto }
.seg label,.seg button { flex:1 0 auto;position:relative;display:flex;justify-content:center;align-items:center;min-block-size:var(--control-sm);padding-inline:var(--space-3);border:0;border-radius:var(--radius-full);background:none;color:inherit;font:inherit;cursor:pointer }
.seg input { position:absolute;opacity:0 }
.seg label:has(:checked),.seg button[aria-pressed=true] { background:var(--bg-surface);font-weight:500 }
.seg label:has(:focus-visible),.seg button:focus-visible { outline:3px solid var(--accent); outline-offset:-3px }
.seg label,.seg button { white-space:nowrap }
@media(max-width:439px) { .seg label,.seg button { font-size:var(--text-meta);padding-inline:var(--space-2) } }

/* UiDisclosure */
.more { border-block-start:1px solid var(--border-subtle); }
.more summary { display:flex; align-items:center; justify-content:space-between; gap:var(--space-3); min-block-size:var(--control-md); cursor:pointer; list-style:none; }
.more summary::-webkit-details-marker { display:none; }
.more.plain { border-block-start:0; }
.more summary h3 { margin:0; }
.more summary .icon { transition:transform var(--dur-base) var(--ease-out); }
.more[open] summary .icon { transform:rotate(180deg); }
.more.plain summary { min-block-size:var(--control-sm) }

/* UiDialog, DialogActions */
.dialog { inline-size:min(520px,100% - 2 * var(--space-4)); max-block-size:92dvh; overflow:auto; margin:auto; padding:var(--space-6); border:1px solid var(--border-subtle); border-radius:var(--radius-2xl); background:var(--bg-surface); color:var(--text-primary); box-shadow:var(--shadow-modal); }
.dialog::backdrop { background:var(--scrim); }
.dialog[open] { animation:pop var(--dur-base) var(--ease-out); }
.dialog .head { display:flex; align-items:center; justify-content:space-between; gap:var(--space-3); margin-block-end:var(--space-4); }
.dialog .head h3 { min-inline-size:0; overflow-wrap:anywhere; }
.dialog.is-tall { block-size:min(40rem,92dvh); overflow:hidden; }
.dialog.is-tall[open] { display:flex; flex-direction:column; }
.is-tall .dialog .head { flex:none; }
.dialog .body { flex:1; min-block-size:0; overflow-y:auto; scrollbar-gutter:stable; margin-inline:calc(-1 * var(--space-1)); padding-inline:var(--space-1); }
.dialog .actions { display:flex; flex:none; flex-wrap:nowrap; justify-content:flex-end; gap:var(--space-2); margin-block-start:var(--space-4); }
@media (max-width:639px) { .dialog { inline-size:100%; max-inline-size:100%; margin:auto 0 0; border-radius:var(--radius-2xl) var(--radius-2xl) 0 0; padding-block-end:calc(var(--space-5) + env(safe-area-inset-bottom)); } }
@media (max-width:639px) { .dialog[open] { animation:sheet var(--dur-slow) var(--ease-out); } }
@media (max-width:639px) { .dialog.is-tall { block-size:92dvh; padding-inline:var(--space-4); } }
@media (max-width:639px) { .dialog .actions { gap:var(--space-1); } }
@media (hover:hover) and (pointer:fine) { .dialog::-webkit-scrollbar-track { margin-block:var(--radius-2xl); } }
@media (hover:hover) and (pointer:fine) { .dialog .body { margin-inline-end:calc(-1 * var(--space-3)); padding-inline-end:calc(var(--space-3) - var(--scrollbar-size)); } }
.dialog .actions .danger { margin-inline-end:auto;color:var(--error-fg) }

/* UiToast */
.toast { position:fixed; z-index:var(--z-toast); inset-inline:var(--space-4); inset-block-end:var(--space-9); inline-size:fit-content; max-inline-size:90vw; margin-inline:auto; display:flex; align-items:center; gap:var(--space-2); padding:var(--space-4) var(--space-5); background:var(--bg-surface); border-radius:var(--radius-lg); box-shadow:var(--shadow-float); animation:toast var(--dur-base) var(--ease-out); }
.toast.is-error { background:var(--error-bg); color:var(--error-fg); }

/* UiNote */
.note { display:flex;gap:var(--space-3);align-items:center;padding:var(--space-4);border-radius:var(--radius-lg) }
.note.is-error { background:var(--error-bg);color:var(--error-fg) }
.note.is-warning { background:var(--warning-bg);color:var(--warning-fg) }
.note.is-info { background:var(--info-bg);color:var(--info-fg) }

/* UiCopyField */
.copy { display:flex; align-items:center; gap:var(--space-3); padding:var(--space-3); padding-inline-start:var(--space-4); background:var(--bg-subtle); border-radius:var(--radius-lg); }
.copy-text { flex:1; min-inline-size:0; display:flex; flex-direction:column; }
.copy-value { font-family:var(--font-mono); font-size:var(--text-meta); line-height:1.6; overflow-wrap:anywhere; }
.hidden-label { position:absolute; inline-size:1px; block-size:1px; overflow:hidden; clip-path:inset(50%); white-space:nowrap; }

/* CodeBlock */
pre { margin:0;padding:var(--space-4);background:var(--bg-subtle);border-radius:var(--radius-lg);font:var(--text-meta)/1.6 var(--font-mono);white-space:pre-wrap;overflow-wrap:anywhere }

/* FactList */
.facts { margin:0;display:grid;grid-template-columns:auto minmax(0,1fr);gap:var(--space-3) var(--space-5) }
.facts dt { color:var(--text-tertiary) }
.facts dd { margin:0;overflow-wrap:anywhere }

/* SearchField */
.search { position:relative; }
.search .hidden-label { position:absolute; inline-size:1px; block-size:1px; overflow:hidden; clip-path:inset(50%); white-space:nowrap; }
.search .icon { position:absolute; inset-inline-start:var(--space-4); inset-block-start:50%; translate:0 -50%; color:var(--text-tertiary); pointer-events:none; }
.search .input { inline-size:100%; min-block-size:var(--control-md); padding:var(--space-3) var(--space-4); padding-inline-start:var(--space-8); background:var(--bg-surface); border:1px solid var(--border-control); border-radius:var(--radius-md); font-size:var(--text-body); box-shadow:0 0 0 0 transparent; transition:border-color var(--dur-focus) ease-out,box-shadow var(--dur-focus) ease-out; }
.search .input::placeholder { color:var(--text-tertiary); }
.search .input:focus,.search .input:focus-visible { outline:2px solid transparent; outline-offset:0; border-color:var(--accent); box-shadow:0 0 0 1px var(--accent); }

/* PageColumns */
.cols { display:grid;gap:var(--space-5);grid-template-columns:minmax(0,1fr) }
.col { display:flex;flex-direction:column;gap:var(--space-5);min-inline-size:0 }
@container (min-width:720px) { .cols { grid-template-columns:repeat(2,minmax(0,1fr));align-items:start } }

/* UiMenu */
.gm { position:absolute;inset-inline-end:var(--space-4);inset-block-start:calc(100% - var(--space-3));z-index:5;display:flex;flex-direction:column;min-inline-size:13rem;padding:var(--space-2);background:var(--bg-surface);border:1px solid var(--border-subtle);border-radius:var(--radius-lg);box-shadow:var(--shadow-float) }
.gm .btn { justify-content:flex-start }

/* App shell */
.app { display:grid; grid-template-columns:264px minmax(0,1fr); min-block-size:100vh; min-block-size:100dvh; transition:grid-template-columns var(--dur-base) var(--ease-out); }
.main { inline-size:100%; max-inline-size:calc(var(--w-wide) + 2 * var(--gutter)); margin-inline:auto; padding:var(--space-7) var(--gutter); display:flex; flex-direction:column; gap:var(--space-6); }
@media (min-width:640px) { .app.is-collapsed { grid-template-columns:84px minmax(0,1fr); } }
@media (max-width:639px) { .app { display:block; } }
@media (max-width:639px) { .main { padding-block-end:calc(104px + env(safe-area-inset-bottom)); } }
.page { display:flex;flex-direction:column;gap:var(--space-6);inline-size:100%;max-inline-size:var(--w-content);margin-inline:auto }
.page { container-type:inline-size }

/* AppSidebar */
.item { display:flex; align-items:center; gap:var(--space-3); min-block-size:3rem; min-inline-size:0; padding:0 .875rem; border:1px solid transparent; border-radius:var(--radius-md); background:none; color:var(--text-secondary); font-size:var(--text-label); font-weight:500; line-height:1.4; text-decoration:none; white-space:nowrap; cursor:pointer; }
@media (hover:hover) { .item:hover { background:var(--bg-hover); } }
.item[aria-current], .item[aria-pressed="true"] { background:var(--bg-subtle); color:var(--text-primary); }
@media (min-width:640px) { .item.is-collapsed { justify-content:center; padding:0; } }
@media (min-width:640px) { .item.is-collapsed .label { display:none; } }
@media (min-width:640px) { .item.is-collapsed[aria-pressed="true"] { border-color:var(--border-control); } }
@media (max-width:639px) { .item { flex:1; flex-direction:column; justify-content:center; gap:.125rem; min-block-size:3.5rem; padding:0; } }
@media (max-width:639px) { .label { font-size:var(--text-meta); } }
.side { position:sticky; inset-block-start:0; block-size:100vh; block-size:100dvh; display:flex; flex-direction:column; gap:var(--space-5); padding:var(--space-4); background:var(--bg-surface); border-inline-end:1px solid var(--border-subtle); overflow:hidden auto; }
.top { display:flex; align-items:center; justify-content:space-between; gap:var(--space-2); }
.menu, .foot { display:flex; flex-direction:column; gap:var(--space-1); }
.foot { margin-block-start:auto; }
@media (min-width:640px) { .side.is-collapsed .top { justify-content:center; } }
@media (min-width:640px) { .side.is-collapsed .side-brand { display:none; } }
@media (max-width:639px) { .side { position:fixed; z-index:var(--z-header); inset:auto 0 0; block-size:auto; padding:var(--space-2) var(--space-2) calc(var(--space-2) + env(safe-area-inset-bottom)); border:0; border-block-start:1px solid var(--border-subtle); } }
@media (max-width:639px) { .top, .foot { display:none; } }
@media (max-width:639px) { .menu { flex-direction:row; } }
@media (max-width:639px) { .menu > :nth-child(n + 5) { display:none; } }
.brand { display:flex;align-items:center;gap:var(--space-3);font-size:var(--text-h3);font-weight:600 }

/* DrawerControl, ThemeControl, LanguageControl */
.theme { display:flex; flex-direction:column; }
.drawer { display:grid; grid-template-rows:0fr; transition:grid-template-rows var(--dur-base) var(--ease-out); }
.drawer.is-open { grid-template-rows:1fr; }
.clip { min-block-size:0; overflow:hidden; }
.options { display:flex; flex-direction:column; gap:var(--space-1); padding-block-start:var(--space-1); }
.option:focus-visible { outline-offset:-3px; }
.chevron, .check { margin-inline-start:auto; }
.theme.is-collapsed .check { display:none; }
.language { display:flex; flex-direction:column; }
.option .code { display:inline-grid; place-items:center; flex:none; font-size:var(--text-meta); }
.language.is-collapsed .check { display:none; }

/* Page markup: header, toolbar, bars, settings grid */
.sub { color:var(--text-secondary);max-inline-size:68ch }
.toolbar,.form { display:flex;flex-direction:column;gap:var(--space-4) }
.bar,.chips { display:flex;flex-wrap:wrap;gap:var(--space-2);align-items:center }
.bar { justify-content:space-between;gap:var(--space-4) }
.grid { display:grid;gap:var(--space-5);grid-template-columns:minmax(0,1fr) }
@media(min-width:1024px) { .grid { grid-template-columns:repeat(2,minmax(0,1fr));align-items:start } }
.grid .card { display:flex;flex-direction:column;gap:var(--space-4) }
.bar .del { color:var(--error-fg) }
.section { display:flex;flex-direction:column;gap:var(--space-4) }
.bar.end { justify-content:flex-end }

/* ListRow, RowButton, ObjectRow (one shared row) */
.list,.rows { display:flex; flex-direction:column; gap:var(--space-3); list-style:none; margin:0; padding:0; }
.row { display:flex; align-items:center; gap:var(--space-3); min-block-size:5rem; padding:var(--space-3) var(--space-5);
  background:var(--bg-subtle); border-radius:var(--radius-lg); cursor:pointer; }
@media (hover:hover) { .row:hover { background:var(--bg-hover); } }
.row-button { display:grid; grid-template-columns:auto minmax(0,1fr) auto auto; flex:1; align-items:center;
  column-gap:var(--space-4); row-gap:var(--space-2); min-inline-size:0; min-block-size:4.25rem; padding:0;
  border:0; background:none; text-align:start; cursor:pointer; }
.row-main { display:block; grid-column:2; min-inline-size:0; line-height:1.4; overflow-wrap:anywhere; }
.row-main span { display:block; line-height:1.4; }
.row-title { font-weight:500; }
.row-state { grid-column:3; }
.chevron { grid-column:4; grid-row:1; color:var(--text-tertiary); }
@media (max-width:639px) {
  .row-button { grid-template-columns:auto minmax(0,1fr) auto; }
  .row-state { grid-column:2; grid-row:2; justify-self:start; }
  .chevron { grid-column:3; }
}
.open { flex:1; min-inline-size:0; display:flex; flex-direction:column; align-items:flex-start; text-align:start;
  min-block-size:var(--control-sm); padding:0; border:0; background:none; cursor:pointer; overflow-wrap:anywhere; }
.row.is-dim .open,.row.is-dim .open .t-meta { color:var(--text-tertiary); }
.row.is-dim .row-title { font-weight:400; }
/* Group row */
.row.grp { position:relative; user-select:none; }
.handle { display:inline-grid; place-items:center; min-inline-size:1.5rem; align-self:stretch;
  color:var(--text-tertiary); cursor:grab; touch-action:none; }
.row.drag { cursor:grabbing; box-shadow:var(--shadow-float); z-index:2; }

/* UiSkeleton, UiSpinner */
.skeleton { position:relative; overflow:hidden; inline-size:100%; block-size:5rem;
  background:var(--bg-subtle); border-radius:var(--radius-lg); }
.skeleton::after { content:""; position:absolute; inset:0; transform:translateX(-100%);
  background:linear-gradient(90deg,transparent,var(--bg-hover),transparent); animation:shimmer 1.4s infinite; }
.spinner { inline-size:24px; block-size:24px; border-radius:50%; border:3px solid currentColor;
  border-inline-end-color:transparent; animation:spin .8s linear infinite; }

/* Keyframes: each goes into the scoped block that uses it */
@keyframes pop { from { opacity:0; transform:scale(.96); } }
@keyframes sheet { from { transform:translateY(100%); } }
@keyframes toast { from { opacity:0; transform:translateY(12px); } }
@keyframes shimmer { to { transform:translateX(100%); } }
@keyframes spin { to { transform:rotate(360deg); } }
```

### 12.5 Reference screen
```html
<main class="main" tabindex="-1">
  <div class="page">
    <h1 tabindex="-1">Builds</h1>
    <p class="sub">A build turns sources and a scenario into a config.</p>
    <div class="toolbar">
      <div class="bar">
        <div class="chips"><button type="button" class="chip" aria-pressed="true">All</button></div>
        <button type="button" class="btn btn-primary">Create build</button>
      </div>
      <div class="search"><input class="input" type="search" aria-label="Search"></div>
    </div>
    <section class="card list">
      <ul class="list">
        <li class="row">
          <button type="button" class="row-button">
            <span class="tile hue-pink" aria-hidden="true"><svg class="icon icon-md"></svg></span>
            <span class="row-main"><span class="row-title">Home</span><span class="t-meta">sing-box, 2 sources</span></span>
            <span class="row-state badge is-success">Running</span>
            <svg class="icon chevron" aria-hidden="true"></svg>
          </button>
        </li>
      </ul>
    </section>
  </div>
</main>
```

---

## 13. NEVER / ALWAYS

### 13.1 NEVER
1. Text smaller than 15 px (including charts, badges, hints, navigation labels).
2. Icons smaller than 20 px; status dots without a label.
3. Hit area smaller than 44 × 44 px.
4. Two `primary` buttons on one screen.
5. Shrinking elements to fit more: remove or move them instead.
6. A card inside a card (tinted rows are not cards), a modal on top of a modal (except the membership flow of §6.15).
7. Sharp corners on buttons, fields, cards and overlays.
8. Raw colors and radii in components.
9. A placeholder instead of a label.
10. Meaning conveyed by color alone.
11. Clickable `div`s.
12. Decorative gradients, grids, glows.
13. Decorative hues on buttons, links, fields or statuses.
14. More than two decorative hues on a screen (charts excepted), or colors assigned by list position.
15. A value to copy in an input, plain text or `code` in a detail view or dialog.
16. A user-visible string outside the catalogs, or a sentence glued from translated pieces.

### 13.2 ALWAYS
1. One clear goal per screen.
2. Both themes, both languages and the three layouts.
3. Loading, empty and error.
4. A label for any non-obvious action.
5. When in doubt, add air and remove an element.
6. The same category, the same hue, everywhere.
7. A value the user takes elsewhere in a CopyField.
8. Below 640, a dialog as a bottom sheet.

---

## 14. Definition of Done
- [ ] Density budget §1.4 is met
- [ ] No text < 15 px, icons < 20 px or hit areas < 44 px
- [ ] Only the system's tokens and components are used
- [ ] Values to copy are shown in a CopyField (§6.27)
- [ ] States from §6.0; loading, empty, error
- [ ] Keyboard, visible focus, screen reader names
- [ ] Light and dark themes
- [ ] Russian and English: the same keys, no hardcoded strings
- [ ] Dialogs are bottom sheets below 640; a toast shows above a dialog
- [ ] Color budget §1.4 and layer rules §3.1.1 are met
- [ ] ≥ 1024, 640–1023, < 640, 640 × 480 and 200% zoom
- [ ] Reduced motion
- [ ] Long names and tags from subscriptions break nothing

---

## 15. Appendices

### 15.1 What to choose

| Task | Component |
|---|---|
| Action | `Button`, `IconButton`, `Menu` |
| Input | `TextField`, `Select`, `Combobox` |
| Value to copy | `CopyField` |
| Selection | `Checkbox`, `Radio`, `Switch`, `SegmentedControl`, `Chip` |
| Status | `Badge` |
| Category, identity | `IconTile`, `Avatar` |
| Grouping | `Card`, `ListRow`, `ObjectRow`, `PageColumns`, `FactList`, `Disclosure` |
| Overlay | `Dialog`, `Menu`, `Tooltip` |
| Message | `Toast` (temporary), `Note` (persistent) |
| Generated text | `CodeBlock` |
| Waiting, emptiness | `Skeleton`, `Spinner`, `Progress`, `EmptyState`, `ErrorState` |
| Data | `Table`, `Metric` |

### 15.2 Summary for AI
```json
{
  "fontPx": { "body": 17, "label": 16, "min": 15 },
  "controlPx": { "sm": 44, "md": 52, "lg": 60, "hitMin": 44 },
  "iconPx": [20, 24, 32],
  "radiusPx": { "sm": 10, "md": 14, "lg": 18, "xl": 24, "2xl": 32, "full": 999 },
  "breakpointsPx": { "md": 640, "lg": 1024 },
  "density": { "primaryPerView": 1, "actionsPerGroup": 3, "blocksFirstScreen": 3, "tableColumns": 5, "huesPerView": 2, "tintedCardsPerView": 1 },
  "decorativeHues": ["violet", "pink", "teal"],
  "durationMs": { "focus": 70, "fast": 120, "base": 200, "slow": 320 }
}
```

### 15.3 Extending the system
1. Check whether an existing component already solves the task.
2. Describe the new one: purpose, anatomy, states, tokens, a11y. Then the code.
3. Add a new token only for a new meaning; add it to both themes and check the contrast.
