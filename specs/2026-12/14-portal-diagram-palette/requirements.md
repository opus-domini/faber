<!-- faber:requirements v8 en -->

# Requirements — portal diagram palette

- **Track** standard
- **Status** unrecorded

The owner approved the scope on 2026-12-14 and confirmed the AC-04 amendment on 2026-12-15.

Scope references added on 2026-12-18. The original decisions, evidence and line citations describe the records at the time of the work.

## 1. Summary and Problem

A team gives its site a color by setting `--accent` in a style sheet of its own. The sidebar, the links, the notes, the search and the decision catalog follow. The diagrams do not. A node keeps the blue border of the shipped accent on a site whose accent is green or amber, because the script that draws the diagrams holds its own palette and reads no variable of the theme.

The documentation says so: "A diagram keeps the palette of the portal, which these variables do not reach." The statement is true and it is a limit, not a design. A team has no supported way to change one color of a diagram. Its only moves are to edit a file Faber owns, which `faber check` reports and the next `faber update` stops on, or to leave the portal with `faber docs eject`.

The review of the spec `2026-12/14-update-docs-portal` measured the limit as REV-014 and left its second part for a later spec. This is that spec.

## 2. Current Context (Repository Evidence)

Read on 2026-12-14 at `391f499`. Paths are under `internal/templates/assets/base/docs/`.

- `assets/faber/mermaid.js:54-85` gives Mermaid 32 colors as literals, 19 distinct ones. No other line of the script holds a color.
- Five of the 32 belong to the accent. The border of a node is the shipped accent itself, `#38bdf8`, written twice (lines 56 and 66). The border of a sequence actor is a shade of it (`#51bded`, line 72), and the fill of an actor and of a label box is a dark wash of it (`#123650`, lines 71 and 80).
- Four belong to a second hue, an indigo: the secondary fill and border (lines 57 and 59) and the activation bar of a sequence (lines 84 and 85).
- The other 23 are the slate neutrals of the theme: fills, text, lines, notes and the borders of a cluster.
- `assets/faber/theme.css:3-25` declares the variables a team sets, among them `--accent`, `--accent-hover`, `--warn-accent`, `--surface`, `--text` and `--border`. `TestThemeMixesEveryTintFromItsVariable` proves that no rule of the theme writes the accent or the warning color as a literal. Nothing of the kind covers the script.
- The review measured it: on a site with `--accent: #f59e0b` a node kept a border of `rgb(56, 189, 248)` (REV-014 in `specs/2026-12/14-update-docs-portal/review.md`).
- `docs/project/documentation.md:67` tells a team to link a style sheet after `assets/faber/theme.css` and to set the variables the theme declares, and it ends with the sentence quoted above.
- The starter page links the theme at `index.html.tmpl:20` and loads `assets/faber/portal.js` at line 32, which loads the diagram script. A team links its own sheet between the two.
- Mermaid's `base` theme computes shades from the colors it receives. Its documentation says that the theming engine recognizes a color written in hex and not one written as a name, and it reads no CSS variable. A variable of the theme can hold any color a browser accepts, and since 0.3.0 the theme itself declares two with `color-mix()`.
- An author colors a node by meaning with a `classDef` of literal colors in the Markdown. The `faber-docs` skill asks for it, so the diagram also reads in the preview of GitHub, which knows no style sheet of the site. Fifteen pages of this repository do it.
- `scripts/test-portal.sh` already builds a customized site with `--accent: #f59e0b` and `--warn-accent: #22c55e` and reads the tint of a note and the wash of a warning in a browser. It reads no diagram. `scripts/test-mermaid.sh` reads pan, zoom and the full-screen view of this repository's own diagrams.
- The theme is dark by design. The frame of a diagram and 14 washes of the dark surfaces are literals in `theme.css`, and a printed page keeps the dark panel of a diagram "because their colors are drawn for it".

## 3. Goals

- G-01: A team that sets `--accent` gets a site of one color, diagrams included, with no second setting.

- G-02: A team can change any color the portal gives a diagram, in the style sheet where it already sets the others, by a name that says what the color is for.

- G-03: A site that sets nothing draws every diagram as it does today.

## 4. Out of Scope (Non-Goals)

- NG-01: No light theme, and no change to the frame of a diagram or to the dark surfaces of the theme.

- NG-02: No second place for colors: no setting in `window.$docsify` for the palette of a diagram.

- NG-03: No change to how an author colors a node.

A `classDef` stays literal in the Markdown, and it keeps winning over the palette for the nodes that use it.

- NG-04: No change to the layout, the fonts or the sizes of a diagram, and none to what a printed page shows.

- NG-05: No reading of the palette by the `faber` binary: `faber check` verifies the files, not the colors.

## 5. Functional Requirements

- FR-01 (G-02): Every color the portal gives Mermaid comes from a variable of the theme. The script that draws the diagrams holds no color literal.
- FR-02 (G-01): The colors that belong to the accent today follow `--accent`: the border of a node, the border of a sequence actor, and the fill of an actor and of a label box.
- FR-03 (G-02): The theme declares one variable for each other role of the palette, named for what it colors. A team sets it in its own style sheet, as it sets `--accent`.
- FR-04 (G-02): A variable of the palette accepts any color a browser accepts: hex, `rgb()`, `hsl()`, a named color and `color-mix()`.
- FR-05 (G-02): The value a team's sheet sets wins over the theme's on the first drawing of the first page, after a navigation, and in the full-screen view.
- FR-06 (G-03): With no variable set by the team, every diagram is drawn with the colors of today.
- FR-07: A node that carries a `classDef` keeps the colors of its `classDef`, whatever the palette.
- FR-08 (G-02): The documentation page lists the variables of the palette with what each one colors, and loses the sentence that says the variables do not reach a diagram.
- FR-09: When a variable of the palette holds a value that is not a color, the diagram is drawn with the shipped color for that role and the console names the variable.

## 6. Non-Functional Requirements and Invariants

- NFR-01: A test of `make ci-fast` fails when the diagram script writes a color as a literal, in hex digits of any case or as `rgb()` channels, and when a role of the palette has no variable in the theme.
- NFR-02: The palette adds no request to the network and no script to the page.
- NFR-03: The team's part of the portal stays one style sheet. No file of the team has to change for a site to keep working after `faber update`.
- NFR-04: Reading the palette does not delay the first drawing by a measurable amount: the checks of `scripts/test-portal.sh` on the time of the first script keep their limits.

## 7. Acceptance Criteria

- AC-01 (FR-02): Apply the accent to flowcharts and sequence diagrams
  - Given a site whose sheet sets `--accent: #f59e0b` and nothing else
  - When a flowchart and a sequence diagram are drawn
  - Then the border of a node and the border of an actor are that amber or its shade
  - And both the flowchart and sequence diagram follow the accent
  - But no element of either diagram has the shipped `#38bdf8` or `#51bded`

- AC-02 (FR-06): Preserve the default site palette
  - Given this repository's own site, which sets no variable of the palette
  - When its pages with diagrams are captured before and after the change
  - Then they differ by no more than two captures of one revision differ on the same day, counted in pixels.

- AC-03 (FR-03): Override a single neutral role
  - Given a sheet that sets the variable of one neutral role, such as the line of an edge, to `#22c55e`
  - When a diagram is drawn
  - Then its edges have that color and every other role keeps its shipped color.

- AC-04 (FR-04): Resolve CSS colors in the browser

  #### Scenario Outline: CSS notation

  - Given a sheet that sets `--accent` and `--diagram-node-fill` using `<notation>` alone
  - When a diagram is drawn
  - Then the border and fill of a node have the colors the browser computes for those values

  ##### Examples:

  | notation |
  | -------- |
  | hsl() |
  | a named color |
  | color-mix() |
  | oklch() |

  #### Scenario Outline: Check the control without browser color conversion

  - Given a sheet that sets both `--accent` and `--diagram-node-fill` using `<notation>`
  - When a script passes the variable text directly to Mermaid
  - Then drawing the diagram `<outcome>`

  ##### Examples:

  | notation      | outcome  |
  | ------------- | -------- |
  | hex           | succeeds |
  | hsl()         | succeeds |
  | a named color | succeeds |
  | color-mix()   | fails    |
  | oklch()       | fails    |

- AC-05 (FR-05): Keep the team color in full screen
  - Given the site described in `AC-01`
  - When I open a second page with a diagram
  - And I open the full-screen view
  - Then both views show the team’s color
  - But neither uses a palette captured only before the team’s stylesheet took effect

- AC-06 (FR-07): Preserve explicit node colors
  - Given a diagram whose node carries `classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc` on the site of AC-01
  - When it is drawn
  - Then that node has exactly those three colors and a node without a class has the amber border.

- AC-07 (FR-09): Handle an invalid palette value
  - Given a sheet that sets one variable of the palette to `not-a-color`
  - When a diagram is drawn
  - Then that role has its shipped color, the diagram is complete and the console names the variable once.

- AC-08 (FR-01, NFR-01): Catch hard-coded colors

  #### Scenario Outline: Color literals

  - Given the diagram script has one color written back as `<literal>`
  - When `make ci-fast` runs
  - Then the test of NFR-01 fails and names the line

  ##### Examples:

  | literal |
  | ------- |
  | hex |
  | uppercase hex |
  | rgb() channels |

- AC-09 (FR-01, NFR-01): Catch a missing theme variable
  - Given the theme with the variable of one role removed
  - When `make ci-fast` runs
  - Then the same test fails and names the role.

- AC-10 (FR-05, NFR-03): Upgrade a portal with a custom accent
  - Given a repository on the last published release with a recorded portal and a sheet that sets `--accent`
  - When `faber update` of the new binary runs
  - Then it changes portal files and `.faber.json` alone, and the diagrams of the site follow the accent with no edit by the team.

- AC-11 (FR-08): Keep documentation aligned with the theme
  - Given the documentation page after the change
  - When `make docs-check` runs
  - Then it exits 0
  - And the page lists each variable the theme declares for the palette
  - When the page and the theme disagree on the list
  - Then a test fails

- AC-12 (FR-01, NFR-02, NFR-04): Run all browser checks
  - Given the change complete
  - When `make test-portal`, `make test-mermaid`, `make test-adr` and `make test-comparison` run
  - Then each exits 0.

## 8. Expected Impacts (Architecture, Contracts, CLI/API, Docs)

- IMP-01: `assets/faber/mermaid.js` and `assets/faber/theme.css` change, in the shipped templates and in this repository's copy.
- IMP-02: The starter files do not change, the `faber` CLI gains nothing and `.faber.json` keeps its schema.

- IMP-03: The theme gains variables, which become part of what a team may rely on: a later release that renames or removes one breaks a team's sheet.
- IMP-04: The documentation page lists them, and the test of AC-11 keeps the list true.

- IMP-05: A site that already sets `--accent` sees its diagrams change color on the update. That is the purpose, and it is visible, so the change is a feature and the release notes say it.

- IMP-06: `internal/templates/portal_test.go` gains the test of NFR-01 beside `TestThemeMixesEveryTintFromItsVariable`.
- IMP-07: `scripts/test-portal.sh` reads diagrams on its customized site.
- IMP-08: `docs/project/documentation.md` gains the list and `docs/internals/architecture.md` gains a row of proof.

- IMP-09: The `faber-docs` skill keeps its advice on `classDef`.
- IMP-10: No ADR: the rule that Faber owns the portal files and a team customizes through its own sheet is ADR 0009, and this spec applies it.

## 9. Risks and Mitigations

- RISK-01: The colors Mermaid derives from a base color can shift when the base arrives in another notation.
  - Check (AC-02, AC-04): Compare the drawing of this repository's site and exercise the supported notations.

- RISK-02: The script can read the palette before the team's sheet applies, and then show the shipped colors on the first page alone.
  - Check (AC-05): Read the first page, a second one and the full-screen view.

- RISK-03: A team can pick a color that makes a label unreadable.
  - Mitigation: The theme stays dark by design, the documentation says which roles sit under text, and the choice is the team's.

- RISK-04: The list of variables can grow into an interface that no release can change.
  - Mitigation (FR-03): Limit the variables to one per role of today's palette. Justify each name in the plan.

- RISK-05: The accent of a team now reaches a sequence actor whose fill was tuned for the shipped blue.
  - Check (AC-01): Read both kinds of diagram.
  - Mitigation: The plan checks the contrast of the text of an actor against a light and a dark accent.

- RISK-06: The spec `2026-12/14-latest-stable-versions` changes the same script, moves Mermaid to a new major version and makes ELK the layout engine.
  - Mitigation: It is implemented first, so this spec is planned and verified on the script it leaves.

## 10. Decisions and Open Questions

### Decisions

No question of scope is open. The owner decided each point on 2026-12-14 and approved this scope for planning.

#### DEC-01

**Follow the site accent**

- **Affects** FR-02, G-01
- **Origin** historical
- **Decided by** Owner
- **Date** 2026-12-14

The diagrams follow `--accent` by default (FR-02). A team that set one color expects one color, and the rule of the theme, one value moves them all, then has no exception. A site that already sets its accent sees its diagrams change color on the update.

#### DEC-02

**Expose independent color roles**

- **Affects** FR-03, G-02
- **Origin** historical
- **Decided by** Owner
- **Date** 2026-12-14

The palette exposes one variable per role of today's palette that is not derived from another, about a dozen, the indigo of the secondary hue among them (FR-03). The plan justifies each name.

#### DEC-03

**Compare the new palette after the Mermaid upgrade**

- **Affects** AC-02, G-03
- **Origin** historical
- **Decided by** Owner
- **Date** 2026-12-14

This spec is implemented after `2026-12/14-latest-stable-versions`, on Mermaid 12, in a pull request of its own. The comparison of AC-02 is then taken once, against the drawing a team will have. Its plan is written when that change is merged, so that it names the script as it will be. Both can go out in one release if both are ready.

#### DEC-13

**Exercise color conversion in the palette test**

- **Affects** AC-04
- **Decided by** Owner
- **Date** 2026-12-15
- **Origin** historical

**Before** The test exercised a border and could pass without converting a color.

**After** Set the fill as well as the accent and include `oklch()`.

**Why** Changed on 2026-12-14, during implementation: AC-04 now writes the fill of a node beside the accent, adds `oklch()`, and says which notations Mermaid reads as text. Mermaid copies a border into its CSS, so the approved case passed even without the conversion it was meant to prove. The behavior it asks for is the same; the change is reported to the owner with the pull request (REV-003).

**Impact** Repeat M02.VAL02. The resolution of REV-003 did not supply owner confirmation. Confirmed by the owner on 2026-12-15, after the release of 0.4.1: the changed AC-04 stands.

This was AMD-01 until the records changed their format. It was written on 2026-12-14 and confirmed on 2026-12-15. Source: Owner confirmation after release 0.4.1.
