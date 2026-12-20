<!-- faber:plan v6 -->
# Implementation plan — portal diagram palette

> Record · en · `specs/2026-12/14-portal-diagram-palette/plan.md`
> Requirements: `specs/2026-12/14-portal-diagram-palette/requirements.md`
> Execution: [checklist and history](execution.md), separated on 2026-12-17. Earlier line references refer to the plan at `75cf984`.

## 1. Executive Summary and Target State

The theme holds every color of a diagram. Twelve variables name what they color, `--accent` gives the border of a node, and six private mixes derive the fills, the actor border and a softer shade of the text from their hue. The diagram script holds a table from each key of Mermaid to the variable that feeds it, and no color. Before each pass over a page it reads the variables as the browser computes them, turns each one into the hex digits Mermaid reads, and gives Mermaid the palette again when it changed.

```mermaid
flowchart LR
  team["Team sheet<br/>--accent, --diagram-edge"] --> root[":root<br/>as the browser computes it"]
  theme["theme.css<br/>12 variables, 6 mixes"] --> root
  root --> read["mermaid.js<br/>reads before each pass"]
  read -->|"a value that is no color"| fallback["The theme's own declaration,<br/>one warning per variable"]
  fallback --> read
  read --> hex["Probe element,<br/>color(srgb …) as text"]
  hex --> mermaid["Mermaid<br/>themeVariables in hex"]
```

| Variable | Shipped value | What it colors | Mermaid keys |
|---|---|---|---|
| `--accent` (exists) | `#38bdf8` | The border of a node | `nodeBorder`, `primaryBorderColor` |
| `--diagram-node-fill` | `#1e293b` | The fill of a node, and the color Mermaid derives other shapes from | `mainBkg`, `primaryColor` |
| `--diagram-text` | `var(--text-strong)` | The text of a node, the title of a group, an edge label, an actor, a message, a note and a label box | `primaryTextColor`, `secondaryTextColor`, `titleColor`, `actorTextColor`, `signalTextColor`, `noteTextColor`, `labelTextColor` |
| `--diagram-group-fill` | `#0f172a` | The fill of a group (a subgraph) and the box behind its title | `clusterBkg`, `tertiaryColor` |
| `--diagram-group-border` | `#334155` | The border of a group | `clusterBorder` |
| `--diagram-edge` | `#94a3b8` | An edge, its arrowhead and the line of a message | `lineColor`, `signalColor` |
| `--diagram-edge-label-fill` | `var(--code-bg)` | The box behind the label of an edge, the color of the frame | `edgeLabelBackground` |
| `--diagram-lifeline` | `#475569` | The lifeline of an actor | `actorLineColor`, `tertiaryBorderColor` |
| `--diagram-note` | `#9baec7` | The border of a note; its fill is a dark wash of it | `noteBorderColor` |
| `--diagram-loop` | `#64748b` | The line and the box of a loop or an alternative | `labelBoxBorderColor` |
| `--diagram-loop-text` | `#cbd5e1` | The condition of a loop or an alternative | `loopTextColor`, `tertiaryTextColor` |
| `--diagram-activation` | `#a6a1ff` | The border of an activation bar; its fill is a dark wash of it | `activationBorderColor` |
| `--diagram-secondary` | `#818cf8` | The second hue Mermaid derives shapes from; its fill is a dark wash of it | `secondaryBorderColor` |

| Private mix | Declared as | Gives today | Mermaid keys |
|---|---|---|---|
| `--_diagram-soft-text` | `color-mix(in srgb, var(--diagram-text) 85%, #6582ac)` | `#e2e8f0` | `textColor` |
| `--_diagram-actor-fill` | `color-mix(in srgb, var(--accent) 25%, #050918)` | `#123650` | `actorBkg`, `labelBoxBkgColor` |
| `--_diagram-actor-border` | `color-mix(in srgb, var(--accent) 80%, #b5bdc1)` | `#51bded` | `actorBorder` |
| `--_diagram-note-fill` | `color-mix(in srgb, var(--diagram-note) 15%, #0f1e32)` | `#243448` | `noteBkgColor` |
| `--_diagram-activation-fill` | `color-mix(in srgb, var(--diagram-activation) 25%, #09062b)` | `#302d60` | `activationBkgColor` |
| `--_diagram-secondary-fill` | `color-mix(in srgb, var(--diagram-secondary) 16%, #0b052a)` | `#1e1b4b` | `secondaryColor` |

The thirty-two keys of today map onto nineteen sources, one for each of the nineteen distinct colors of today. A site that sets nothing gives Mermaid the same thirty-two values as before.

## 2. Architectural Decisions and Boundaries

### Decisions

#### DEC-04

**Where the palette lives.**

- **Origin** Historical
- **Decided by** Unrecorded
- **Date** Unrecorded

In `theme.css`, beside `--accent`, as ADR 0009 asks: Faber owns the theme, and a team customizes through a sheet of its own. No setting in `window.$docsify` (requirements §4), no change to the starter files, the CLI or `.faber.json`. `internal/templates` stays independent of CLI and execution packages, and `internal/contract` already imports `internal/templates` (allowed by `depguard`).

#### DEC-05

**Twelve names, each for what it colors (FR-03).**

- Affects FR-03
- **Origin** Historical
- **Decided by** Unrecorded
- **Date** Unrecorded

Measured on 2026-12-14: with a distinct color per key, Mermaid 12.4.1 drew a flowchart, a sequence, a state and a class diagram, and each key was traced to the elements it painted (`.work/tmp/palette-spike/map.html`; after the review, also a composite state, an ER diagram, a Gantt, a pie, a journey, a git graph and a mindmap). `primaryColor`, `secondaryColor`, `secondaryBorderColor` and the three `tertiary*` keys paint nothing in those four diagrams once the portal sets the specific keys: they are the seeds Mermaid derives the colors of other diagram kinds from. Each joins the variable whose color it has today. Two defaults name a variable of the theme instead of a color. The text takes `--text-strong`, which it equals today. The box behind an edge label takes `--code-bg`, the background of the frame it sits on: a team that changes the frame no longer leaves dark boxes behind the labels.

#### DEC-06

**Twelve names after the review, on 2026-12-14 (review).**

- **Origin** Historical
- **Decided by** Unrecorded
- **Date** 2026-12-14

The independent review found that `textColor`, which the plan gave to `--diagram-group-text`, colors no group title: a title takes `titleColor`, so `--diagram-text`. Mermaid 12.4.1 paints with `textColor` the text of a class diagram, on the fill of a node, the label of a state transition, on the box of an edge label, and the text of a chart such as a pie, a Gantt or a journey (REV-002). No name says that role, and its text sits on the fills `--diagram-text` sits on, so `textColor` takes a private shade of `--diagram-text`, mixed to give today's `#e2e8f0`, and the public variable is gone before any release named it. The review also found that the box behind the title of a group kept the literal `#0f172a` in a rule of the theme, which now takes `--diagram-group-fill` (REV-001), and suggested reading the color as text rather than as a painted pixel (REV-005), which section 2 now does.

#### DEC-07

**One hue moves its fill (FR-02, FR-03).**

- Affects FR-02, FR-03
- **Origin** Historical
- **Decided by** Unrecorded
- **Date** Unrecorded

The fills that are a dark wash of a hue are not variables of their own: they are `color-mix()` of their hue in private `--_diagram-*` variables, following the theme's rule that one value moves every tint. Each mix was solved so that the shipped hue gives today's color exactly. In Chromium, all five resolved to today's hex digits (`.work/tmp/palette-spike/index.html`). The underscore marks them as the theme's own. The documentation does not list them, and a later release may change them.

#### DEC-08

**Replace canvas readback with computed sRGB values**

- Affects FR-04
- **Origin** Historical
- **Decided by** Unrecorded
- **Date** 2026-12-14

**Initial approach.** The first design painted a pixel on a canvas and read it back with `getImageData`. Its selection date and decision maker were not recorded.

**Review change.** On 2026-12-14 the two methods gave the same hex on 37 values covering defaults, mixes and notations. REV-005 showed why the canvas result was unreliable. Browsers that resist fingerprinting, such as Tor Browser and LibreWolf, can hide or alter it. The review fix switched to the computed text.

**Conversion.** Mermaid's color engine reads hex, `rgb()` and `hsl()`, and no CSS variable. The browser reports a computed `color-mix()` as `color(srgb …)` and an `oklch()` as `oklch(…)`, and the canvas `fillStyle` getter returns the same text. The script therefore sets the value on a probe element as `color-mix(in srgb, <value> 100%, transparent)`, which the browser computes as `color(srgb r g b / a)` whatever the notation, and turns the channels of that text into hex, clamped to sRGB. Measured in Chromium: `hsl(160 64% 52%)` gave `#36d39f`, `rebeccapurple` gave `#663399`, `color-mix(in srgb, #f59e0b 60%, white)` gave `#f9c56d`, `oklch(70% 0.15 200)` gave `#00b9c3`, and `#F59E0B` gave `#f59e0b`. An opaque color reaches Mermaid as `#rrggbb`, a translucent one as `rgba()`. Rejected: handing the text to Mermaid (fails AC-04), parsing every serialization in the script (a parser per color space), and the `fillStyle` getter (returns `color(srgb …)`).

#### DEC-09

**When the palette is read (FR-05).**

- Affects FR-05
- **Origin** Historical
- **Decided by** Unrecorded
- **Date** Unrecorded

At the import of Mermaid, as today, and again before each pass of `hook.doneEach`. When the thirty-two values changed since the last `mermaid.initialize`, the script initializes again with the same configuration and the new values. The full-screen view clones the drawn SVG, so it shows what the page shows. Reading nineteen variables costs well under a millisecond (NFR-04) and adds no request (NFR-02).

#### DEC-10

**A value that is no color (FR-09).**

- Affects FR-09
- **Origin** Historical
- **Decided by** Unrecorded
- **Date** Unrecorded

The script tests the computed text with `CSS.supports('color', …)`. When the test fails, or the text is empty, it takes the value that `theme.css` declares for the same variable, read from the theme's first `:root` rule through `document.styleSheets`, and warns once per page load with `console.warn` naming the variable. The theme is a file of the same origin, shipped beside the script. A private mix is always resolved from the theme's declaration, on a probe that carries the resolved hues as its own custom properties, so an invalid hue does not poison its fill. Rejected: `@property` registration, which falls back natively but leaves the script unable to say which variable was wrong. Also rejected: a second copy of every default in the script, which NFR-01 forbids.

#### DEC-11

**What does not change.**

- **Origin** Historical
- **Decided by** Unrecorded
- **Date** Unrecorded

A `classDef` in the Markdown keeps winning for its nodes (FR-07): Mermaid applies class styles over the theme. The layout, the fonts, the sizes, the frame, the print rules and the dark surfaces of the theme stay as they are.

#### DEC-12

**No ADR.**

- **Origin** Historical
- **Decided by** Unrecorded
- **Date** Unrecorded

The decision that Faber owns the portal files and a team customizes through its own sheet is ADR 0009, and this spec applies it.

## 3. Impact on docs and ADRs

- `docs/project/documentation.md`: the row "Colors, fonts and spacing" loses "A diagram keeps the palette of the portal, which these variables do not reach." A new subsection, "Color the diagrams", lists the twelve variables with what each colors and its shipped value. It says that `--accent` also gives the border of a node, the border and fill of an actor and the fill of a label box. It says which roles sit under text, and that a `classDef` keeps its colors.
- `docs/internals/architecture.md`: two rows of proof, for the test of NFR-01 and for the test of AC-11, beside `TestThemeMixesEveryTintFromItsVariable`.
- `theme.css`: the opening comment of `:root` says that the diagrams take their colors from the variables below it.
- `.agents/skills/faber-docs/SKILL.md`: no change. Its advice on `classDef` stands, and it says nothing about a fixed palette.
- The notes of the release that ships this say that diagrams now follow `--accent`, a change a site that set its accent will see.
- No ADR.

## 4. Execution Strategy and Ordering

Branch `feat/portal-diagram-palette` from `main` at `5074e05` or later, with Mermaid 12.4.1 and ELK as the latest-stable-versions spec left them.

1. M01 moves the colors into the theme and teaches the script to read them, with the static test that keeps a literal out.
2. M02 proves the behavior in a browser on the site that `make test-portal` builds.
3. M03 documents the variables and makes the page and the theme agree by test.
4. M04 compares this repository's drawings with `main`, updates a site from the published release and runs the full gate.

Each milestone ends with `make ci-fast` and, when authorized, one local commit. This repository's copies of `theme.css` and `mermaid.js` come from `bin/faber update` after `make build`, as in the previous spec, so `TestOwnManagedFilesAreTheShippedOnes` and `faber check` keep passing. A browser check runs against `make docs-serve` on a free port (`DOCS_PORT`, never 3000). A mutation is restored from a byte copy and compared with `cmp`.

## 5. Implementation Milestones

### M01: Move every color of a diagram into the theme

#### M01 Tasks

- M01.TASK01: Declare the palette and its private color mixes in the theme.

  In `theme.css`, declare in `:root` the twelve variables and the six private mixes of section 1, with the values given there. Extend the opening comment. The box behind the title of a group takes `--diagram-group-fill`.

- M01.TASK02: Read Mermaid colors from the active theme.

  In `mermaid.js`, replace the literal `themeVariables` colors with a table from each Mermaid key to its variable. Add the reading of section 2: computed value, `CSS.supports`, the theme's declaration as fallback with one warning per variable, the probe, and the channels of its computed `color(srgb …)`. Read at import and again before each pass of `hook.doneEach`, and initialize Mermaid again only when the values changed.

- M01.TASK03: Test that the theme supplies every diagram color.

  Add `TestDiagramsTakeEveryColorFromTheTheme` to `internal/templates/portal_test.go`. It fails, naming the line, when `mermaid.js` writes a color in hex digits of any case, with or without alpha, or as `rgb()`/`hsl()` channels. It fails, naming the role, when a variable the script names is not declared in the theme's `:root`. It fails when the theme declares a public `--diagram-*` variable the script never reads, when a private mix does not mix its hue, when the table leaves out one of the thirty-two keys, and when a rule of the theme that styles what Mermaid draws writes a color as a literal.

- M01.TASK04: Update the managed assets in this repository.

  `make build`, then `bin/faber update` to bring this repository's `docs/assets/faber/` and `.faber.json` in line with the templates.

#### M01 Validations

- M01.VAL01 (AC-08): Verify that a hardcoded diagram color breaks the theme test.

  `scripts/go-test-nonempty.sh TestDiagramsTakeEveryColorFromTheTheme -count=1 -run '^TestDiagramsTakeEveryColorFromTheTheme$' ./internal/templates` passes. Write one color back into the shipped `mermaid.js` as `#94a3b8`, `#94A3B8` and `rgb(148, 163, 184)` in turn: each run fails and names the line.

- M01.VAL02 (AC-09): Catch missing theme variables and hardcoded private mixes.

  Remove the declaration of `--diagram-edge` from the shipped `theme.css`: the test fails and names `--diagram-edge` with the keys it feeds. Write `--_diagram-actor-fill` as the literal `#123650`: the test fails and names the mix. Delete the key `lineColor` from the table, and write the box behind the title of a group as `#0f172a`: each run fails and names it.

#### M01 Closure criteria

- M01.CLOSE01: `make ci-fast` exits 0 after the last edit, `git diff --check` is clean, and the evidence is recorded.

### M02: Prove the palette in a browser

#### M02 Tasks

- M02.TASK01: Create a fixture with custom styles for the portal browser suite.

  In `scripts/test-portal.sh`, give a page of its own a flowchart with a group and a node with `classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc`, a sequence diagram with a note, a loop and an activation, and a class diagram; the guide is the second page with a diagram. On the default site, after drawing, compare the thirty-two `themeVariables` Mermaid holds (`mermaidAPI.getSiteConfig()`) with the table of today's colors written in the script.

- M02.TASK02: Verify that node and actor borders follow the accent.

  On the customized site (`--accent: #f59e0b`), read the flowchart and the sequence diagram. The node border is the amber and the actor border its mix. No element has `rgb(56, 189, 248)` or `rgb(81, 189, 237)`. The `classDef` node has its three colors, and a node without a class has the amber border. Then set `--accent` inline to another color, open the second page and the full-screen view, and read the new color in both.

- M02.TASK03: Exercise custom colors and check diagram text contrast.

  Rewrite the team's sheet and reopen the site through `about:blank` for each case. `--diagram-edge: #22c55e` gives green edges and leaves every other key at its value. `--accent` and `--diagram-node-fill` are written together as `hsl()`, as named colors, as `color-mix()` and as `oklch()`. `--diagram-note: not-a-color` keeps the shipped note colors with every diagram drawn, and the console shows one warning that names `--diagram-note`. With `--diagram-group-fill: #14532d` and `--diagram-text: #fde68a`, the title of a group and its box, a node and a class diagram follow, and every text the page draws keeps 4.5:1 against what it sits on.

- M02.TASK04: Measure actor contrast under both light and dark accents.

  With `--accent` at `#fde68a` and at `#1e3a8a`, compute in the page the contrast of an actor's text against its fill. Both stay at 4.5:1 or more.

#### M02 Validations

- M02.VAL01 (AC-01, AC-05, AC-06): Detect stale colors on navigation and missing accent mixes.

  `make test-portal` exits 0. Then, one at a time, initialize Mermaid only at import, and drop `--accent` from the actor mixes. The first makes the second page keep the earlier color and the run fail. The second makes the run fail on the actor border.

- M02.VAL02 (AC-03, AC-04, AC-07): Verify conversion of CSS colors into values Mermaid understands.

  Hand Mermaid the text of each public variable as written: `hsl()` and the named colors pass, and the run fails at `color-mix()`. Hand it the computed text without reading its channels: the run fails at the default site. Leave a channel unclamped: the run fails at `oklch()`. Remove the fallback: the case `not-a-color` fails. Warn on every pass: the warning appears more than once and the run fails.

- M02.VAL03 (AC-12): Keep diagram loading within the time and request limits.

  The checks of `scripts/test-portal.sh` on the time of the first script keep their limits (NFR-04). The resources the page requests are the same list as on `main`, with no new script (NFR-02).

#### M02 Closure criteria

- M02.CLOSE01: `make ci-fast` and `make test-portal` exit 0 after the last edit, and the evidence is recorded.

### M03: Document the palette

#### M03 Tasks

- M03.TASK01: Explain diagram palette customization in the portal guide.

  In `docs/project/documentation.md`, remove the sentence about the palette and add "Color the diagrams" with the twelve variables, as section 3 says. Add the two rows of proof to `docs/internals/architecture.md`.

- M03.TASK02: Check the documented variable list against the theme.

  Add `TestDocsNameEveryDiagramVariable` to `internal/contract`. It reads the public `--diagram-*` declarations of the shipped `theme.css` through `templates.PortalFiles` and the table of the new subsection, and fails, naming the variable, when one side has a name the other lacks or the table shows a value the theme does not declare.

#### M03 Validations

- M03.VAL01 (AC-11): Detect missing, extra or incorrectly documented variables.

  `make docs-check` exits 0. Delete one row of the table: the test fails and names the variable. Add a row for `--diagram-shadow`: the test fails and names it. Write a wrong value in a row: the test fails and names the variable with both values.

#### M03 Closure criteria

- M03.CLOSE01: `make ci-fast` exits 0 after the last edit, and the evidence is recorded.

### M04: Compare, update and run the full gate

#### M04 Tasks

- M04.TASK01: Capture reference pages from a clean checkout of main.

  Create a baseline worktree of `main` at `../.worktrees/faber/palette-baseline`. Serve it and the branch on two free ports. At 1440 px, capture every page of `docs/` that has a diagram, twice on the baseline, then on the branch.

- M04.TASK02: Exercise the portal upgrade in a temporary repository.

  In `.work/tmp/`, create a Git repository with the published faber 0.4.0. Run `faber init` and `faber docs init`, add a team sheet with `--accent: #f59e0b`, and commit. Then run `faber update` with a build of the branch, `make build VERSION=0.5.0 BIN_DIR=<lab>/bin`.

#### M04 Validations

- M04.VAL01 (AC-02): Compare changed pixels with normal baseline variation.

  Count the differing pixels of each page between the two baseline captures and between the baseline and the branch. The branch differs by no more than the baseline differs from itself. A count, not a sum of differences.

- M04.VAL02 (AC-10): Verify that upgrading preserves the team's customization.

  After the update, `git status` lists files under `docs/assets/faber/` and `.faber.json` alone, `faber check` passes, and the site served by `faber docs serve` draws a node border in the amber with no edit to the team's sheet.

- M04.VAL03 (AC-12): Run the portal, Mermaid, ADR and comparison suites.

  `make test-portal` exits 0. `make test-mermaid`, `make test-adr` and `make test-comparison` exit 0 against `make docs-serve` on a free port.

#### M04 Closure criteria

- M04.CLOSE01: Pass the full checks and remove the temporary checkout.

  `make ci-full` exits 0 on the final revision, the baseline worktree is removed, and an independent review of the whole diff is asked for.

## 6. Final Integrated Validation

### Local

- FINAL01: Verify all twelve criteria against the final revision.
- FINAL02: Recheck documentation and outstanding work for this phase.

### CI

- FINAL03: On the pull request, `Fast CI Gate (PR)` passes on the head that is merged.

### Publication

- FINAL04: After the release, read a diagram on the published site and confirm the notes say that diagrams follow `--accent`.
