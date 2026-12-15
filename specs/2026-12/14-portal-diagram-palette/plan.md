<!-- faber:plan v1 -->
# Implementation plan — portal diagram palette

> Draft · en · `specs/2026-12/14-portal-diagram-palette/plan.md`
> Requirements: `specs/2026-12/14-portal-diagram-palette/requirements.md`

## 1. Executive Summary and Target State

The theme holds every color of a diagram. Thirteen variables name what they color, `--accent` gives the border of a node, and five private mixes derive the fills and the actor border from their hue. The diagram script holds a table from each key of Mermaid to the variable that feeds it, and no color. Before each pass over a page it reads the variables as the browser computes them, turns each one into the hex digits Mermaid reads, and gives Mermaid the palette again when it changed.

```mermaid
flowchart LR
  team["Team sheet<br/>--accent, --diagram-edge"] --> root[":root<br/>as the browser computes it"]
  theme["theme.css<br/>13 variables, 5 mixes"] --> root
  root --> read["mermaid.js<br/>reads before each pass"]
  read -->|"a value that is no color"| fallback["The theme's own declaration,<br/>one warning per variable"]
  fallback --> read
  read --> hex["Probe element,<br/>one pixel of a canvas"]
  hex --> mermaid["Mermaid<br/>themeVariables in hex"]
```

| Variable | Shipped value | What it colors | Mermaid keys |
|---|---|---|---|
| `--accent` (exists) | `#38bdf8` | The border of a node | `nodeBorder`, `primaryBorderColor` |
| `--diagram-node-fill` | `#1e293b` | The fill of a node, and the color Mermaid derives other shapes from | `mainBkg`, `primaryColor` |
| `--diagram-text` | `var(--text-strong)` | The text of a node, an edge label, an actor, a message, a note, a label box and a title | `primaryTextColor`, `secondaryTextColor`, `titleColor`, `actorTextColor`, `signalTextColor`, `noteTextColor`, `labelTextColor` |
| `--diagram-group-fill` | `#0f172a` | The fill of a group (a subgraph) | `clusterBkg`, `tertiaryColor` |
| `--diagram-group-border` | `#334155` | The border of a group | `clusterBorder` |
| `--diagram-group-text` | `#e2e8f0` | The title of a group and text drawn on the background | `textColor` |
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
| `--_diagram-actor-fill` | `color-mix(in srgb, var(--accent) 25%, #050918)` | `#123650` | `actorBkg`, `labelBoxBkgColor` |
| `--_diagram-actor-border` | `color-mix(in srgb, var(--accent) 80%, #b5bdc1)` | `#51bded` | `actorBorder` |
| `--_diagram-note-fill` | `color-mix(in srgb, var(--diagram-note) 15%, #0f1e32)` | `#243448` | `noteBkgColor` |
| `--_diagram-activation-fill` | `color-mix(in srgb, var(--diagram-activation) 25%, #09062b)` | `#302d60` | `activationBkgColor` |
| `--_diagram-secondary-fill` | `color-mix(in srgb, var(--diagram-secondary) 16%, #0b052a)` | `#1e1b4b` | `secondaryColor` |

The thirty-two keys of today map onto nineteen sources, one for each of the nineteen distinct colors of today. A site that sets nothing gives Mermaid the same thirty-two values as before.

## 2. Architectural Decisions and Boundaries

**Where the palette lives.** In `theme.css`, beside `--accent`, as ADR 0009 asks: Faber owns the theme, and a team customizes through a sheet of its own. No setting in `window.$docsify` (requirements §4), no change to the starter files, the CLI or `.faber.json`. `internal/templates` stays independent of CLI and execution packages, and `internal/contract` already imports `internal/templates` (allowed by `depguard`).

**Thirteen names, each for what it colors (FR-03).** Measured on 2026-12-14: with a distinct color per key, Mermaid 12.4.1 drew a flowchart, a sequence, a state and a class diagram, and each key was traced to the elements it painted (`.work/tmp/palette-spike/map.html`). `primaryColor`, `secondaryColor`, `secondaryBorderColor` and the three `tertiary*` keys paint nothing in those four diagrams once the portal sets the specific keys: they are the seeds Mermaid derives the colors of other diagram kinds from. Each joins the variable whose color it has today. Two defaults name a variable of the theme instead of a color. The text takes `--text-strong`, which it equals today. The box behind an edge label takes `--code-bg`, the background of the frame it sits on: a team that changes the frame no longer leaves dark boxes behind the labels.

**One hue moves its fill (FR-02, FR-03).** The fills that are a dark wash of a hue are not variables of their own: they are `color-mix()` of their hue in private `--_diagram-*` variables, following the theme's rule that one value moves every tint. Each mix was solved so that the shipped hue gives today's color exactly. In Chromium, all five resolved to today's hex digits (`.work/tmp/palette-spike/index.html`). The underscore marks them as the theme's own. The documentation does not list them, and a later release may change them.

**From a variable to a color Mermaid reads (FR-04).** Mermaid's color engine reads hex, `rgb()` and `hsl()`, and no CSS variable. The browser reports a computed `color-mix()` as `color(srgb …)` and an `oklch()` as `oklch(…)`, and the canvas `fillStyle` getter returns the same text. The script therefore sets the value on a probe element, paints one pixel of a canvas with the computed color and reads it back with `getImageData`. Measured in Chromium: `hsl(160 64% 52%)` gave `#36d39f`, `rebeccapurple` gave `#663399`, `color-mix(in srgb, #f59e0b 60%, white)` gave `#f9c56d`, `oklch(70% 0.15 200)` gave `#00b9c3`, and `#F59E0B` gave `#f59e0b`. An opaque color reaches Mermaid as `#rrggbb`, a translucent one as `rgba()`. Rejected: handing the text to Mermaid (fails AC-04), parsing every serialization in the script (a parser per color space), and the `fillStyle` getter (returns `color(srgb …)`).

**When the palette is read (FR-05).** At the import of Mermaid, as today, and again before each pass of `hook.doneEach`. When the thirty-two values changed since the last `mermaid.initialize`, the script initializes again with the same configuration and the new values. The full-screen view clones the drawn SVG, so it shows what the page shows. Reading nineteen variables costs well under a millisecond (NFR-04) and adds no request (NFR-02).

**A value that is no color (FR-09).** The script tests the computed text with `CSS.supports('color', …)`. When the test fails, or the text is empty, it takes the value that `theme.css` declares for the same variable, read from the theme's first `:root` rule through `document.styleSheets`, and warns once per page load with `console.warn` naming the variable. The theme is a file of the same origin, shipped beside the script. A private mix is always resolved from the theme's declaration, on a probe that carries the resolved hues as its own custom properties, so an invalid hue does not poison its fill. Rejected: `@property` registration, which falls back natively but leaves the script unable to say which variable was wrong. Also rejected: a second copy of every default in the script, which NFR-01 forbids.

**What does not change.** A `classDef` in the Markdown keeps winning for its nodes (FR-07): Mermaid applies class styles over the theme. The layout, the fonts, the sizes, the frame, the print rules and the dark surfaces of the theme stay as they are.

**No ADR.** The decision that Faber owns the portal files and a team customizes through its own sheet is ADR 0009, and this spec applies it.

## 3. Impact on docs and ADRs

- `docs/project/documentation.md`: the row "Colors, fonts and spacing" loses "A diagram keeps the palette of the portal, which these variables do not reach." A new subsection, "Color the diagrams", lists the thirteen variables with what each colors and its shipped value. It says that `--accent` also gives the border of a node, the border and fill of an actor and the fill of a label box. It says which roles sit under text, and that a `classDef` keeps its colors.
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

- [x] M01.TASK01: In `theme.css`, declare in `:root` the thirteen variables and the five private mixes of section 1, with the values given there. Extend the opening comment.
- [x] M01.TASK02: In `mermaid.js`, replace the literal `themeVariables` colors with a table from each Mermaid key to its variable. Add the reading of section 2: computed value, `CSS.supports`, the theme's declaration as fallback with one warning per variable, the probe, and the pixel. Read at import and again before each pass of `hook.doneEach`, and initialize Mermaid again only when the values changed.
- [x] M01.TASK03: Add `TestDiagramsTakeEveryColorFromTheTheme` to `internal/templates/portal_test.go`. It fails, naming the line, when `mermaid.js` writes a color in hex digits of any case, with or without alpha, or as `rgb()`/`hsl()` channels. It fails, naming the role, when a variable the script names is not declared in the theme's `:root`. It fails when the theme declares a public `--diagram-*` variable the script never reads, and when a private mix does not mix its hue.
- [x] M01.TASK04: `make build`, then `bin/faber update` to bring this repository's `docs/assets/faber/` and `.faber.json` in line with the templates.
- [x] M01.VAL01 (AC-08): `scripts/go-test-nonempty.sh TestDiagramsTakeEveryColorFromTheTheme -count=1 -run '^TestDiagramsTakeEveryColorFromTheTheme$' ./internal/templates` passes. Write one color back into the shipped `mermaid.js` as `#94a3b8`, `#94A3B8` and `rgb(148, 163, 184)` in turn: each run fails and names the line.
- [x] M01.VAL02 (AC-09): Remove the declaration of `--diagram-edge` from the shipped `theme.css`: the test fails and names `--diagram-edge` with the keys it feeds. Write `--_diagram-actor-fill` as the literal `#123650`: the test fails and names the mix.
- [x] M01.CLOSE01: `make ci-fast` exits 0 after the last edit, `git diff --check` is clean, and the evidence is recorded.

### M02: Prove the palette in a browser

- [x] M02.TASK01: In `scripts/test-portal.sh`, give the guide a sequence diagram with a note, a loop and an activation, a node with `classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc`, and a second page with a diagram. On the default site, after drawing, compare the thirty-two `themeVariables` Mermaid holds (`mermaidAPI.getSiteConfig()`) with the table of today's colors written in the script.
- [x] M02.TASK02: On the customized site (`--accent: #f59e0b`), read the flowchart and the sequence diagram. The node border is the amber and the actor border its mix. No element has `rgb(56, 189, 248)` or `rgb(81, 189, 237)`. The `classDef` node has its three colors, and a node without a class has the amber border. Then set `--accent` inline to another color, open the second page and the full-screen view, and read the new color in both.
- [x] M02.TASK03: Rewrite the team's sheet and reopen the site through `about:blank` for each case. `--diagram-edge: #22c55e` gives green edges and leaves every other key at its value. `--accent` and `--diagram-node-fill` are written together as `hsl()`, as named colors, as `color-mix()` and as `oklch()`. `--diagram-note: not-a-color` keeps the shipped note colors with every diagram drawn, and the console shows one warning that names `--diagram-note`.
- [x] M02.TASK04: With `--accent` at `#fde68a` and at `#1e3a8a`, compute in the page the contrast of an actor's text against its fill. Both stay at 4.5:1 or more.
- [x] M02.VAL01 (AC-01, AC-05, AC-06): `make test-portal` exits 0. Then, one at a time, initialize Mermaid only at import, and drop `--accent` from the actor mixes. The first makes the second page keep the earlier color and the run fail. The second makes the run fail on the actor border.
- [x] M02.VAL02 (AC-03, AC-04, AC-07): Hand the text of each public variable to Mermaid instead of the pixel, as written and then as computed: `hsl()` and the named colors pass, and `color-mix()` fails the run. Remove the fallback: the case `not-a-color` fails. Warn on every pass: the warning appears more than once and the run fails.
- [x] M02.VAL03 (AC-12): The checks of `scripts/test-portal.sh` on the time of the first script keep their limits (NFR-04). The resources the page requests are the same list as on `main`, with no new script (NFR-02).
- [x] M02.CLOSE01: `make ci-fast` and `make test-portal` exit 0 after the last edit, and the evidence is recorded.

### M03: Document the palette

- [x] M03.TASK01: In `docs/project/documentation.md`, remove the sentence about the palette and add "Color the diagrams" with the thirteen variables, as section 3 says. Add the two rows of proof to `docs/internals/architecture.md`.
- [x] M03.TASK02: Add `TestDocsNameEveryDiagramVariable` to `internal/contract`. It reads the public `--diagram-*` declarations of the shipped `theme.css` through `templates.PortalFiles` and the table of the new subsection, and fails, naming the variable, when one side has a name the other lacks.
- [x] M03.VAL01 (AC-11): `make docs-check` exits 0. Delete one row of the table: the test fails and names the variable. Add a row for `--diagram-shadow`: the test fails and names it.
- [x] M03.CLOSE01: `make ci-fast` exits 0 after the last edit, and the evidence is recorded.

### M04: Compare, update and run the full gate

- [x] M04.TASK01: Create a baseline worktree of `main` at `../.worktrees/faber/palette-baseline`. Serve it and the branch on two free ports. At 1440 px, capture every page of `docs/` that has a diagram, twice on the baseline, then on the branch.
- [x] M04.TASK02: In `.work/tmp/`, create a Git repository with the published faber 0.4.0. Run `faber init` and `faber docs init`, add a team sheet with `--accent: #f59e0b`, and commit. Then run `faber update` with a build of the branch, `make build VERSION=0.5.0 BIN_DIR=<lab>/bin`.
- [x] M04.VAL01 (AC-02): Count the differing pixels of each page between the two baseline captures and between the baseline and the branch. The branch differs by no more than the baseline differs from itself. A count, not a sum of differences.
- [x] M04.VAL02 (AC-10): After the update, `git status` lists files under `docs/assets/faber/` and `.faber.json` alone, `faber check` passes, and the site served by `faber docs serve` draws a node border in the amber with no edit to the team's sheet.
- [x] M04.VAL03 (AC-12): `make test-portal` exits 0. `make test-mermaid`, `make test-adr` and `make test-comparison` exit 0 against `make docs-serve` on a free port.
- [ ] M04.CLOSE01: `make ci-full` exits 0 on the final revision, the baseline worktree is removed, and an independent review of the whole diff is asked for.

## 6. Final Integrated Validation

- [ ] Verify all twelve criteria against the final revision.
- [ ] Recheck documentation and outstanding work for this phase.
- [ ] On the pull request, `Fast CI Gate (PR)` passes on the head that is merged.
- [ ] After the release, read a diagram on the published site and confirm the notes say that diagrams follow `--accent`.

## Evidence

- 2026-12-14 · Completed M01.TASK01, M01.TASK02, M01.TASK03, M01.TASK04, M01.VAL01, M01.VAL02, M01.CLOSE01 · local · working-diff · theme.css declares the thirteen --diagram-&#42; variables and the five --&#95;diagram-&#42; mixes; mermaid.js holds the PALETTE table, reads it at import and before each pass, and initializes Mermaid again only when a color changed. scripts/go-test-nonempty.sh TestDiagramsTakeEveryColorFromTheTheme: 1 passed. VAL01: lineColor written back as &#39;#94a3b8&#39;, &#39;#94A3B8&#39; and &#39;rgb(148, 163, 184)&#39; each failed, naming mermaid.js:24 and the whole color, and so did &#39;hsl(215 20% 65%)&#39;. VAL02: without --diagram-edge the test failed with &#39;theme.css declares no --diagram-edge, which mermaid.js gives lineColor, signalColor&#39;; --&#95;diagram-actor-fill written as #123650 failed with &#39;is not a mix of a hue of the theme&#39;. Files restored and compared with cmp. bin/faber update brought docs/assets/faber/ and .faber.json in line (cmp equal). This repository&#39;s site served on 3152: the 32 themeVariables Mermaid holds equal the 32 colors written on main, with no console error or warning. make ci-fast: exit 0, golangci-lint 0 issues, coverage 92.4%, 6 checks passed.

- 2026-12-14 · Completed M02.TASK01, M02.TASK02, M02.TASK03, M02.TASK04, M02.VAL01, M02.VAL02, M02.VAL03, M02.CLOSE01 · local · working-diff · scripts/test-portal.sh gives the diagrams of the palette their own page, paleta.md, beside the guide: the check of diagrams() holds the guide to exactly two, so the guide is the second page. Default site: the 32 themeVariables of getSiteConfig() equal the shipped table. Customized site: node border #f59e0b, actor border and fill and label box fill its mixes, no element keeps rgb(56, 189, 248) or rgb(81, 189, 237), the classDef node keeps its three colors; --accent set inline to #22c55e reaches the guide and its full-screen view. --diagram-edge: #22c55e moves lineColor and signalColor alone. --accent and --diagram-node-fill in hsl(), named, color-mix() and oklch() give the computed border and fill. --diagram-note: not-a-color keeps #243448/#9baec7 with both diagrams drawn and one warning across three pages. Actor text contrast stays at 4.5:1 or more with #fde68a and #1e3a8a. Correction of AC-04 and M02.TASK03/VAL02, made before any check of them: Mermaid copies nodeBorder into the CSS, so an accent in any notation drew right even as text; the case now writes the node fill too, which Mermaid computes from, and adds oklch(), and the negative control says that hsl() and named colors pass as text. make test-portal: exit 0. Mutations, each restored and compared with cmp: initialize only at import failed with &#39;the second page kept the earlier accent&#39;; #38bdf8 in place of var(--accent) in the actor border mix failed with &#39;border of an actor&#39;; the text as written failed at the color-mix() case with &#39;2 diagrams of the palette page were not drawn&#39; (hsl and named passed); the computed text failed at the default site with &#39;the shipped palette changed&#39;; no fallback failed with &#39;a note lost its shipped colors&#39;; a warning on every pass failed with &#39;4 warnings name --diagram-note, instead of one&#39;. VAL03: the limits of the first-script checks are unchanged and pass; served side by side, main and this branch request the same 61 resources and run 24 scripts on a page with diagrams. make ci-fast: exit 0 on the working diff of M02 and M03, 0 lint issues, coverage 92.4%.

- 2026-12-14 · Completed M03.TASK01, M03.TASK02, M03.VAL01, M03.CLOSE01 · local · working-diff · docs/project/documentation.md: the row of colors says a diagram follows --accent and links to the new section Color the diagrams, which lists the thirteen variables with what each colors and its shipped value, says what --accent gives, which fills sit under text, which notations work, what an invalid value does and that a classDef keeps its colors. docs/internals/architecture.md has the two rows of proof. TestDocsNameEveryDiagramVariable (internal/contract) runs in make docs-check, named in AGENTS.md, the help of docs-check and CONTRIBUTING.md. Mutations, restored and compared with cmp: the row of --diagram-lifeline deleted failed with &#39;theme.css declares --diagram-lifeline, which &#34;Color the diagrams&#34; does not list&#39;; a row of --diagram-shadow failed with &#39;lists --diagram-shadow, which theme.css does not declare&#39;; the heading renamed failed with &#39;has no section&#39;. In the browser the section shows 13 rows and the link of the table of colors reaches it. make docs-check: exit 0. make ci-fast: exit 0 after the last edit, 0 lint issues, coverage 92.4%.

- 2026-12-14 · Completed M04.TASK01, M04.TASK02, M04.VAL01, M04.VAL02, M04.VAL03 · local · 4251eee · VAL01: the baseline worktree of main (722d1b5) and this branch served side by side; each of the 23 diagram frames of the 17 pages of docs/ with a diagram captured alone at 1440 px, five times on main and three on the branch. 18 frames are identical across all eight captures. In the other five (README-0, internals/releasing-1 and -2, workflow/lifecycle-0 and -1) main varies from itself; held out against a map of the pixels that vary across three other main captures, a main capture leaves 6 to 19 pixels outside it and a branch capture 5 to 18, in the same box of the same node, with a largest channel change of at most 18 of 255 on the branch against 27 on main. A counted, not summed, difference: one changed pixel counts as 1. VAL02: a Git repository with faber 0.4.0 (init, docs init, a sheet with --accent: #f59e0b linked after the theme, a page with a flowchart), committed, then faber update with make build VERSION=0.5.0: git status lists .faber.json, docs/assets/faber/mermaid.js and theme.css alone, faber check 6 passed, and faber docs serve draws the node border rgb(245, 158, 11) with the sheet untouched. VAL03: make test-portal exit 0 on 4251eee; make test-mermaid, make test-adr and make test-comparison exit 0 against make docs-serve DOCS&#95;PORT=3162. make ci-full exit 0 on 4251eee: 0 lint issues, coverage 92.4%, test-upgrade verified, no vulnerabilities. The baseline worktree is removed.
