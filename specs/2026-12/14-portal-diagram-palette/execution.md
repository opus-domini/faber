<!-- faber:execution v8 en -->

# Execution — portal diagram palette

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:a759875cb3b35f5f60ac5057c39f993eb9a66001fc6250617b0ebd2ec6004f87
     plan.md sha256:4ed30801f065587969491093ba0afab9bd36c088fc3a1740e75aa399f0492ecd -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Move every color of a diagram into the theme | 7 of 7 | — |
| M02: Prove the palette in a browser | 8 of 8 | — |
| M03: Document the palette | 4 of 4 | — |
| M04: Compare, update and run the full gate | 6 of 6 | — |
| FINAL: Final Validation | 4 of 4 | — |

### M01: Move every color of a diagram into the theme

- [x] M01.TASK01: Declare the palette and its private color mixes in the theme · [EV-009](#ev-009)
- [x] M01.TASK02: Read Mermaid colors from the active theme · [EV-009](#ev-009)
- [x] M01.TASK03: Test that the theme supplies every diagram color · [EV-009](#ev-009)
- [x] M01.TASK04: Update the managed assets in this repository · [EV-001](#ev-001)
- [x] M01.VAL01 (AC-08): Verify that a hardcoded diagram color breaks the theme test · [EV-009](#ev-009)
- [x] M01.VAL02 (AC-09): Catch missing theme variables and hardcoded private mixes · [EV-009](#ev-009)
- [x] M01.CLOSE01: The fast gate passes and the evidence is recorded · [EV-009](#ev-009)

### M02: Prove the palette in a browser

- [x] M02.TASK01: Create a fixture with custom styles for the portal browser suite · [EV-010](#ev-010)
- [x] M02.TASK02: Verify that node and actor borders follow the accent · [EV-002](#ev-002)
- [x] M02.TASK03: Exercise custom colors and check diagram text contrast · [EV-020](#ev-020)
- [x] M02.TASK04: Measure actor contrast under both light and dark accents · [EV-002](#ev-002)
- [x] M02.VAL01 (AC-01, AC-05, AC-06): Detect stale colors on navigation and missing accent mixes · [EV-010](#ev-010)
- [x] M02.VAL02 (AC-03, AC-04, AC-07): Verify conversion of CSS colors into values Mermaid understands · [EV-010](#ev-010)
- [x] M02.VAL03 (AC-12): Keep diagram loading within the time and request limits · [EV-002](#ev-002)
- [x] M02.CLOSE01: `make ci-fast` and `make test-portal` exit 0 after the last edit, and the evidence is recorded · [EV-020](#ev-020)

### M03: Document the palette

- [x] M03.TASK01: Explain diagram palette customization in the portal guide · [EV-017](#ev-017)
- [x] M03.TASK02: Check the documented variable list against the theme · [EV-011](#ev-011)
- [x] M03.VAL01 (AC-11): Detect missing, extra or incorrectly documented variables · [EV-011](#ev-011)
- [x] M03.CLOSE01: `make ci-fast` exits 0 after the last edit, and the evidence is recorded · [EV-017](#ev-017)

### M04: Compare, update and run the full gate

- [x] M04.TASK01: Capture reference pages from a clean checkout of main · [EV-004](#ev-004)
- [x] M04.TASK02: Exercise the portal upgrade in a temporary repository · [EV-004](#ev-004)
- [x] M04.VAL01 (AC-02): Compare changed pixels with normal baseline variation · [EV-012](#ev-012)
- [x] M04.VAL02 (AC-10): Verify that upgrading preserves the team's customization · [EV-012](#ev-012)
- [x] M04.VAL03 (AC-12): Run the portal, Mermaid, ADR and comparison suites · [EV-018](#ev-018)
- [x] M04.CLOSE01: Pass the full checks and remove the temporary checkout · [EV-018](#ev-018)

### FINAL: Final Validation

#### Local

- [x] FINAL01: Verify all twelve criteria against the final revision · [EV-024](#ev-024)
- [x] FINAL02: Recheck documentation and outstanding work for this phase · [EV-024](#ev-024)

#### CI

- [x] FINAL03: On the pull request, `Fast CI Gate (PR)` passes on the head that is merged · [EV-024](#ev-024)

#### Publication

- [x] FINAL04: After the release, read a diagram on the published site · [EV-024](#ev-024)

## 2. Evidence

### EV-001

**Diagrams take every color from theme variables, with unchanged colors on the site**

- **Recorded** 2026-12-14 on an uncommitted diff
- **Done** M01.TASK01–TASK04
- **Passed** M01.VAL01, M01.VAL02, M01.CLOSE01

theme.css declares the thirteen --diagram-\* variables and the five --\_diagram-\* mixes; mermaid.js holds the PALETTE table, reads it at import and before each pass, and initializes Mermaid again only when a color changed. scripts/go-test-nonempty.sh TestDiagramsTakeEveryColorFromTheTheme: 1 passed.

VAL01: lineColor written back as '#94a3b8', '#94A3B8' and 'rgb(148, 163, 184)' each failed, naming mermaid.js:24 and the whole color, and so did 'hsl(215 20% 65%)'.

VAL02: without --diagram-edge the test failed with 'theme.css declares no --diagram-edge, which mermaid.js gives lineColor, signalColor'; --\_diagram-actor-fill written as #123650 failed with 'is not a mix of a hue of the theme'.

Files restored and compared with cmp. bin/faber update brought docs/assets/faber/ and .faber.json in line (cmp equal).

This repository's site served on 3152: the 32 themeVariables Mermaid holds equal the 32 colors written on main, with no console error or warning.

make ci-fast: exit 0, golangci-lint 0 issues, coverage 92.4%, 6 checks passed.

### EV-002

**Customized colors reach diagrams and invalid values keep the shipped colors**

- **Recorded** 2026-12-14 on an uncommitted diff
- **Done** M02.TASK01–TASK04
- **Passed** M02.VAL01–VAL03, M02.CLOSE01

scripts/test-portal.sh gives the diagrams of the palette their own page, paleta.md, beside the guide: the check of diagrams() holds the guide to exactly two, so the guide is the second page.

Default site: the 32 themeVariables of getSiteConfig() equal the shipped table.

Customized site: node border #f59e0b, actor border and fill and label box fill its mixes, no element keeps rgb(56, 189, 248) or rgb(81, 189, 237), the classDef node keeps its three colors; --accent set inline to #22c55e reaches the guide and its full-screen view. --diagram-edge: #22c55e moves lineColor and signalColor alone. --accent and --diagram-node-fill in hsl(), named, color-mix() and oklch() give the computed border and fill. --diagram-note: not-a-color keeps #243448/#9baec7 with both diagrams drawn and one warning across three pages.

Actor text contrast stays at 4.5:1 or more with #fde68a and #1e3a8a.

Correction of AC-04 and M02.TASK03/VAL02, made before any check of them: Mermaid copies nodeBorder into the CSS, so an accent in any notation drew right even as text; the case now writes the node fill too, which Mermaid computes from, and adds oklch(), and the negative control says that hsl() and named colors pass as text.

make test-portal: exit 0. Mutations, each restored and compared with cmp: initialize only at import failed with 'the second page kept the earlier accent'; #38bdf8 in place of var(--accent) in the actor border mix failed with 'border of an actor'; the text as written failed at the color-mix() case with '2 diagrams of the palette page were not drawn' (hsl and named passed); the computed text failed at the default site with 'the shipped palette changed'; no fallback failed with 'a note lost its shipped colors'; a warning on every pass failed with '4 warnings name --diagram-note, instead of one'.

VAL03: the limits of the first-script checks are unchanged and pass; served side by side, main and this branch request the same 61 resources and run 24 scripts on a page with diagrams.

make ci-fast: exit 0 on the working diff of M02 and M03, 0 lint issues, coverage 92.4%.

### EV-003

**Guide lists the thirteen diagram variables and a test keeps the list complete**

- **Recorded** 2026-12-14 on an uncommitted diff
- **Done** M03.TASK01, M03.TASK02
- **Passed** M03.VAL01, M03.CLOSE01

docs/project/documentation.md: the row of colors says a diagram follows --accent and links to the new section Color the diagrams, which lists the thirteen variables with what each colors and its shipped value, says what --accent gives, which fills sit under text, which notations work, what an invalid value does and that a classDef keeps its colors. docs/internals/architecture.md has the two rows of proof.

TestDocsNameEveryDiagramVariable (internal/contract) runs in make docs-check, named in AGENTS.md, the help of docs-check and CONTRIBUTING.md. Mutations, restored and compared with cmp: the row of --diagram-lifeline deleted failed with 'theme.css declares --diagram-lifeline, which "Color the diagrams" does not list'; a row of --diagram-shadow failed with 'lists --diagram-shadow, which theme.css does not declare'; the heading renamed failed with 'has no section'.

In the browser the section shows 13 rows and the link of the table of colors reaches it.

make docs-check: exit 0.

make ci-fast: exit 0 after the last edit, 0 lint issues, coverage 92.4%.

### EV-004

**Branch matches main visually and an upgrade from 0.4.0 keeps the team sheet**

- **Recorded** 2026-12-14 on 4251eee
- **Done** M04.TASK01, M04.TASK02
- **Passed** M04.VAL01–VAL03

VAL01: the baseline worktree of main (722d1b5) and this branch served side by side; each of the 23 diagram frames of the 17 pages of docs/ with a diagram captured alone at 1440 px, five times on main and three on the branch. 18 frames are identical across all eight captures.

In the other five (README-0, internals/releasing-1 and -2, workflow/lifecycle-0 and -1) main varies from itself; held out against a map of the pixels that vary across three other main captures, a main capture leaves 6 to 19 pixels outside it and a branch capture 5 to 18, in the same box of the same node, with a largest channel change of at most 18 of 255 on the branch against 27 on main. A counted, not summed, difference: one changed pixel counts as 1.

VAL02: a Git repository with faber 0.4.0 (init, docs init, a sheet with --accent: #f59e0b linked after the theme, a page with a flowchart), committed, then faber update with make build VERSION=0.5.0: git status lists .faber.json, docs/assets/faber/mermaid.js and theme.css alone, faber check 6 passed, and faber docs serve draws the node border rgb(245, 158, 11) with the sheet untouched.

VAL03: make test-portal exit 0 on 4251eee; make test-mermaid, make test-adr and make test-comparison exit 0 against make docs-serve DOCS_PORT=3162.

make ci-full exit 0 on 4251eee: 0 lint issues, coverage 92.4%, test-upgrade verified, no vulnerabilities.

The baseline worktree is removed.

### EV-005

**Group title box kept a literal color and `--diagram-group-text` colored no title**

- **Recorded** 2026-12-14 on 333ac70
- **Reopened** M01.TASK01–TASK03, M01.VAL01, M01.VAL02 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-004](review.md#rev-004), [REV-005](review.md#rev-005)): Review of 333ac70: the box behind the title of a group kept the literal #0f172a (REV-001); --diagram-group-text colored no group title, since Mermaid paints with textColor the text of a class diagram, a state transition and a chart (REV-002); the test passed with a key missing from the table (REV-004); a painted pixel fails in a browser that hides what a canvas returns (REV-005).
- **Also reopened** M01.CLOSE01

### EV-006

**No check read group title or class text, and one recorded result was never reached**

- **Recorded** 2026-12-14 on 333ac70
- **Reopened** M02.TASK01, M02.TASK03, M02.VAL01, M02.VAL02 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003), [REV-005](review.md#rev-005), [REV-007](review.md#rev-007)): Review of 333ac70: no check read a group title or the text of a class diagram once a team set a variable (REV-001, REV-002); VAL02 claimed results for the computed text that the recorded run never reached (REV-003); the conversion changes (REV-005); a stray blank line (REV-007).
- **Also reopened** M02.CLOSE01

### EV-007

**Guide rows for group title text were wrong and shipped values were not compared**

- **Recorded** 2026-12-14 on 333ac70
- **Reopened** M03.TASK01, M03.TASK02, M03.VAL01 ([REV-002](review.md#rev-002), [REV-006](review.md#rev-006)): Review of 333ac70: the row of --diagram-group-text was false and --diagram-text left out the title of a group (REV-002); the test compared names and not the shipped values (REV-006).
- **Also reopened** M03.CLOSE01

### EV-008

**Review fixes changed theme files, so comparison, upgrade and browser checks run again**

- **Recorded** 2026-12-14 on 333ac70
- **Reopened** M04.VAL01–VAL03: The review fixes change mermaid.js and theme.css, so the comparison with main, the update of a 0.4.0 repository and the browser checks run again on the head that carries them.

### EV-009

**Group title box follows the theme and twelve diagram variables pass mutation checks**

- **Recorded** 2026-12-14 on 3ccb136
- **Repairs** [EV-005](#ev-005)
- **Done** M01.TASK01–TASK03 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-004](review.md#rev-004), [REV-005](review.md#rev-005))
- **Passed** M01.VAL01, M01.VAL02, M01.CLOSE01

Review fixes in 318e430, 7e603dc and 3ccb136. theme.css declares twelve --diagram-\* variables and six private shades, among them --\_diagram-soft-text, which gives textColor #e2e8f0 from --diagram-text; the box behind the title of a group takes --diagram-group-fill. mermaid.js reads each color as the computed color(srgb …) of color-mix(in srgb, \<value> 100%, transparent) and clamps its channels; in Chromium it gave the same hex as the canvas on 37 values.

TestDiagramsTakeEveryColorFromTheTheme passes. Mutations, each restored with cmp: '#94a3b8', '#94A3B8' and 'rgb(148, 163, 184)' written back each fail naming mermaid.js:24; without --diagram-edge it fails naming the variable and its keys; --\_diagram-actor-fill as #123650 fails as no mix; lineColor deleted fails with 'gives no lineColor, which Mermaid then derives itself'; an unknown key arrowheadColor fails; the title box written as #0f172a and as rgba(15, 23, 42, 1) each fail with 'theme.css colors a drawing with a literal'. bin/faber update keeps docs/assets/faber/ and .faber.json equal to the templates in each commit.

make ci-full on 3ccb136: exit 0, 0 lint issues, coverage 92.4%.

### EV-010

**Light fills keep class text readable and palette mutations fail as expected**

- **Recorded** 2026-12-14 on 3ccb136
- **Repairs** [EV-006](#ev-006)
- **Done** M02.TASK01, M02.TASK03 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003), [REV-005](review.md#rev-005), [REV-007](review.md#rev-007))
- **Passed** M02.VAL01, M02.VAL02, M02.CLOSE01

The palette page gains a class diagram, and a case sets --diagram-node-fill #f1f5f9, --diagram-group-fill #e2e8f0, --diagram-edge-label-fill #f8fafc and --diagram-text #0f172a: the group fill, the box behind its title, the title, a node's text and a class's text (the mix of #0f172a) follow, and the text of a class keeps 4.5:1.

The color helper refuses a value that is no color.

make test-portal: exit 0 on 3ccb136.

Mutations on the final code, each restored with cmp: palette read only at import fails with 'the second page kept the earlier accent'; #38bdf8 in the actor border mix fails on the actor border; the text as written fails at the color-mix() case, the sixth load, with '3 diagrams of the palette page were not drawn' after hsl() and the named colors passed; the computed text unread fails at the default site; unclamped channels fail at oklch() with 'not a color: none'; the title box as #0f172a fails with 'box behind the title of a group'; the soft text mixed from --text-strong fails with 'text of a class'; no fallback fails with 'a note lost its shipped colors'; a warning on every pass fails with '4 warnings name --diagram-note'.

make ci-full on 3ccb136: exit 0.

### EV-011

**Guide lists twelve variables and the test compares their shipped values**

- **Recorded** 2026-12-14 on 3ccb136
- **Repairs** [EV-007](#ev-007)
- **Done** M03.TASK01, M03.TASK02 ([REV-002](review.md#rev-002), [REV-006](review.md#rev-006))
- **Passed** M03.VAL01, M03.CLOSE01

Color the diagrams lists twelve variables; --diagram-text names the title of a group and the softer shade of the text of a class diagram, a state transition and a chart; --diagram-group-fill names the box behind its title; the paragraph says to make every fill under text light and darken --diagram-text.

TestDocsNameEveryDiagramVariable compares the shipped value too. Mutations, restored with cmp: #94a3b9 for --diagram-edge fails naming both values; the row of --diagram-lifeline deleted fails; a row of --diagram-shadow fails; a value without backticks fails.

make docs-check and make ci-full on 3ccb136: exit 0.

### EV-012

**Comparison, upgrade and browser checks pass again on the reviewed fixes**

- **Recorded** 2026-12-14 on 3ccb136
- **Repairs** [EV-008](#ev-008)
- **Passed** M04.VAL01–VAL03, M04.CLOSE01

VAL01 on 3ccb136: three captures of each of the 23 diagram frames at 1440 px against the five of main. 18 frames are identical in all eight.

In the other five every difference of the branch lies in the box where main varies from itself; the largest channel change of the branch is at most that of main in four, and in workflow/lifecycle-1 the branch reached 17 once while six more captures of main reached 21.

Mermaid holds the same 32 values as main on this site.

VAL02: a new repository on faber 0.4.0 with --accent #f59e0b and a group, updated by make build VERSION=0.5.0 of 3ccb136: git status lists .faber.json, docs/assets/faber/mermaid.js and theme.css alone, faber check 6 passed, the node border is rgb(245, 158, 11) and the box behind the group title has the group fill, with the team's files unchanged.

VAL03: make test-portal exit 0; make test-mermaid, test-adr and test-comparison exit 0 against make docs-serve DOCS_PORT=3162. CLOSE01: make ci-full exit 0 on 3ccb136 (0 lint issues, coverage 92.4%, test-upgrade verified, no vulnerabilities); the baseline worktree is removed; the independent review of 333ac70 asked for changes, fixed in 318e430, 7e603dc and 3ccb136, and its re-evaluation is asked for.

### EV-013

**Light fills left sequence diagram text unreadable and unchecked**

- **Recorded** 2026-12-14 on c2fbb54
- **Reopened** M02.TASK03 ([REV-008](review.md#rev-008)): Re-evaluation of c2fbb54 (REV-008): the case of light fills drew a sequence diagram whose actor, note, loop and message texts read at 1.03:1 to 1.42:1, and checked only the flowchart and the class diagram.
- **Also reopened** M02.CLOSE01

### EV-014

**Guide advised light fills that the dark sequence shades do not allow**

- **Recorded** 2026-12-14 on c2fbb54
- **Reopened** M03.TASK01 ([REV-008](review.md#rev-008)): Re-evaluation of c2fbb54 (REV-008): the guide told a team to make every fill under text light and darken --diagram-text, which the dark shades of a note, an actor and the loop box, and the dark frame, do not allow.
- **Also reopened** M03.CLOSE01

### EV-015

**Light-fill fix needs the browser checks and full gate run again**

- **Recorded** 2026-12-14 on c2fbb54
- **Reopened** M04.VAL03 ([REV-008](review.md#rev-008)): The fix of REV-008 changes scripts/test-portal.sh and the guide, so the browser checks and the full gate run again on the head that carries it.
- **Also reopened** M04.CLOSE01

### EV-016

**All checked diagram text keeps 4.5:1 with a dark group fill and light text**

- **Recorded** 2026-12-14 on 2a5ad7e
- **Repairs** [EV-013](#ev-013)
- **Done** M02.TASK03 ([REV-008](review.md#rev-008))
- **Passed** M02.CLOSE01

Fix of REV-008 in 2a5ad7e.

The case sets --diagram-group-fill #14532d and --diagram-text #fde68a: the group fill, the box behind its title, the title, a node's text and a class's text (the mix of #fde68a) follow, and the title of a group, a node, an edge label, an actor, a note, the name and the condition of a loop, a message and a class all keep 4.5:1 against what they sit on.

make test-portal: exit 0. Mutations, restored with cmp: the title box as #0f172a fails with 'box behind the title of a group: 15, 23, 42 instead of 20, 83, 45'; the soft text mixed from --text-strong fails with 'text of a class'; the same case with #0f172a for the text fails with 'text below 4.5:1' naming all nine roles, the actor at 1.42, the note at 1.41, the loop at 1.42 and the message at 1.03.

make ci-fast: exit 0.

### EV-017

**Guide now says diagram text stays light and custom fills stay dark**

- **Recorded** 2026-12-14 on 2a5ad7e
- **Repairs** [EV-014](#ev-014)
- **Done** M03.TASK01 ([REV-008](review.md#rev-008))
- **Passed** M03.CLOSE01: Fix of REV-008 in 2a5ad7e: the guide says the text of a diagram stays light, that the frame and the fills of a note, an actor and the loop box are dark, and that a team gives a fill of its own a dark color and --diagram-text a light one. make docs-check and make ci-fast: exit 0 on 2a5ad7e.

### EV-018

**Browser checks and full gate pass with the light-fill fix**

- **Recorded** 2026-12-14 on 2a5ad7e
- **Repairs** [EV-015](#ev-015)
- **Passed** M04.VAL03, M04.CLOSE01 ([REV-008](review.md#rev-008))

On 2a5ad7e: make test-portal exit 0; make test-mermaid, test-adr and test-comparison exit 0 against make docs-serve DOCS_PORT=3162; make ci-full exit 0 (0 lint issues, coverage 92.4%, test-upgrade verified, no vulnerabilities).

The baseline worktree is removed.

The review of 333ac70 asked for changes (REV-001 to REV-007), fixed in 318e430, 7e603dc, 3ccb136 and c2fbb54; its re-evaluation of c2fbb54 resolved them and opened REV-008, fixed in 2a5ad7e, and a second re-evaluation is asked for.

### EV-019

**Evidence said the dark-text mutation named nine roles when it named eight**

- **Recorded** 2026-12-14 on 8456290
- **Reopened** M02.TASK03 ([REV-009](review.md#rev-009)): REV-009: the evidence of 2a5ad7e says the dark-text mutation names all nine roles; it names eight, since the condition of a loop takes --diagram-loop-text and stays at 12.4:1.
- **Also reopened** M02.CLOSE01

### EV-020

**Corrected evidence names eight roles for the dark-text mutation**

- **Recorded** 2026-12-14 on 8456290
- **Repairs** [EV-019](#ev-019)
- **Done** M02.TASK03 ([REV-009](review.md#rev-009))
- **Passed** M02.CLOSE01

Corrected evidence of 2a5ad7e (REV-009): with #0f172a for the text the case fails with 'text below 4.5:1' naming the eight roles that take --diagram-text or its shade, the actor at 1.42, the note at 1.41, the name of a loop at 1.42 and the message at 1.03; the condition of a loop takes --diagram-loop-text and stays above 4.5:1.

make test-portal and make ci-fast exit 0 on 8456290, as the second re-evaluation reran.

### EV-021

**All twelve criteria are verified and the second review approved the revision**

- **Recorded** 2026-12-14 on 8456290
- **Observed** FINAL

Final validation: The twelve criteria are verified on this revision: AC-01 to AC-12 by the checks of M01 to M04 and by the second re-evaluation of the review, which reran them and approved 8456290 with REV-001 to REV-008 resolved and REV-009, a count in this record, corrected here.

The guide, the architecture page, AGENTS.md and CONTRIBUTING.md name the twelve variables and the two tests; no other page of docs/ advises a light fill.

Open for later phases: Fast CI Gate on the pull request, the owner's reading of the change of AC-04 on it, and the published site after the release.

### EV-022

**Pull request #28 passed its checks and was merged by rebase**

- **Recorded** 2026-12-15 on acdb946, remote CI
- **Observed** FINAL: Pull request: Pull request #28 ran `Fast CI Gate (PR)` and `Harness upgrades` on its head acdb946, and both passed. It was merged by rebase as 7e5182d, pinned to that head, and the push run of `ci.yml` on 7e5182d passed.

### EV-023

**Release v0.4.1 is published and the site serves the new diagram colors**

- **Recorded** 2026-12-15 on v0.4.1, publication
- **Observed** FINAL

Publication: Release pull request #26 passed `Fast CI Gate (PR)` on c8318ff, whose CHANGELOG.md and body carry the hand-written notes.

It was squash-merged as 056698b, and `release.yml` on c8318ff passed.

Release v0.4.1 publishes eight archives and SBOMs; `cosign verify-blob` verifies its checksums file, and every file matches it.

Its notes say that `--accent` gives the border of a node, the fill and border of an actor and the box that names a loop, and that twelve variables color the other roles.

The site deployed from 056698b (Last-Modified 2026-12-15 03:01:04 GMT) serves the eight files of `docs/assets/faber/` byte for byte, and scripts/test-mermaid.sh, test-adr.sh and test-comparison.sh against https://opus-domini.github.io/faber exit 0.

On that site an actor's border is rgb(81, 189, 237), the mix of the shipped accent; with `--accent: #f59e0b` set on the page, the next diagram draws it rgb(232, 164, 47), the mix of the new accent.

The site of a repository that sets `--accent: #34d399` and was updated to 0.4.1 draws its actor border rgb(78, 207, 161), the mix of its own accent.

### EV-024

**Old marks of the final items transcribed from the original plan**

- **Recorded** 2026-12-17 on 75cf984
- **Archived** FINAL01–FINAL04: Transcribed the checked FINAL items from the original plan. No new verification or per-item run is claimed.
