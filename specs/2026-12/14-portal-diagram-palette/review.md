<!-- faber:review v8 en -->

# Review — portal diagram palette

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**The page now gives advice that keeps every diagram readable**

- **Verdict** approved · [EVAL-003](#eval-003)
- **Reviewed** 2026-12-14 on 8456290
- **Limit** This verdict covers local verification only. Remote CI (`Fast CI Gate (PR)` on the merged head), the release notes and the published site are later phases, and they are not approved here.

### Findings

- [ ] [REV-009](#rev-009) (minor): A plan record says a mutation named nine roles; it named eight
- [x] [REV-001](#rev-001) (major): The title of a group keeps a literal box of the shipped group fill · resolved in [EVAL-002](#eval-002)
- [x] [REV-002](#rev-002) (major): `--diagram-group-text` is documented and named for a text it does not color · resolved in [EVAL-002](#eval-002)
- [x] [REV-003](#rev-003) (minor): AC-04 was rewritten after approval, and the record says so only in the plan · resolved in [EVAL-002](#eval-002)
- [x] [REV-004](#rev-004) (minor): The static test does not hold the set of Mermaid keys · resolved in [EVAL-002](#eval-002)
- [x] [REV-005](#rev-005) (suggestion): Every color passes through canvas readback, which some browsers alter · resolved in [EVAL-002](#eval-002)
- [x] [REV-006](#rev-006) (suggestion): The "Shipped value" column of the page is not checked · resolved in [EVAL-002](#eval-002)
- [x] [REV-007](#rev-007) (suggestion): A stray blank line in `scripts/test-portal.sh` · resolved in [EVAL-002](#eval-002)
- [x] [REV-008](#rev-008) (major): The advice for light fills makes every sequence diagram unreadable · resolved in [EVAL-003](#eval-003)

### Criteria

- **Passed** AC-01–AC-12

### History

| Evaluation | Reviewed | Verdict | Open |
| --- | --- | --- | ---: |
| [EVAL-003](#eval-003) The page now gives advice that keeps every diagram readable | 2026-12-14 on 8456290 | approved | 1 |
| [EVAL-002](#eval-002) The seven findings are resolved, but the advice for light fills hides every sequence diagram | 2026-12-14 on c2fbb54 | changes requested | 1 |
| [EVAL-001](#eval-001) The title of a group ignores the color that a team gives to the group | unrecorded on 333ac70 | changes requested | 7 |

## 2. Evaluations

### EVAL-001

**The title of a group ignores the color that a team gives to the group**

- **Verdict** changes requested
- **Reviewed** unrecorded on 333ac70
- **Limit** This verdict covers local verification only. Remote CI (`Fast CI Gate (PR)` on the merged head), the release notes and the published site are later phases, and plan §6 keeps them open.

<!-- faber:reviewed content sha256:f6caee1858f0385cf55e8b280c05653837f97eb1a278ed1d58d27b400fe53587 -->

Two major findings are open, two minor ones and three suggestions. Every acceptance criterion passed when I reran it, and the static tests fail the way the criteria say they must. A site that sets nothing draws what `main` draws. On 14 of the 17 pages of `docs/` that have a diagram, the SVG markup is the same byte for byte. On the other three it differs only in random control points of straight lines, and `main` differs from itself in the same way.

Both major findings concern what a team sees once it sets a variable. No criterion reads that element by element:

- The title of a group sits on a box that `theme.css` still paints with the literal `#0f172a` (REV-001). A team's `--diagram-group-fill` leaves that box behind every subgraph title. A team that follows the page's advice for a light fill sets a dark `--diagram-text`, and then the title has a contrast of 1:1: it disappears.
- `--diagram-group-text` does not color the title of a group, though the page and the plan say it does (REV-002). Mermaid draws that title with `--diagram-text`. `--diagram-group-text` colors the text of a class diagram, which sits on the node fill. The name becomes a public interface that a later release cannot change without breaking a team's sheet. With a light node fill, the page's advice leaves the text of a class diagram at 1.13:1.

The edit of AC-04 during implementation is justified and was disclosed honestly. I reproduced both facts it rests on. An accent alone, handed to Mermaid as text, draws correctly in every notation, so the original criterion could not fail. Mermaid also reads `hsl()` and named colors, so the original negative control ("fails these three") was false. The new criterion keeps the three original values in the test and is stricter. What is wrong is where the edit is recorded and how it is described (REV-003).

I audited the committed diff: 15 files, 794 lines added and 99 removed. The checkout was clean at the start and holds only this record at the end. Builds and browser scripts ran in a detached worktree at `../.worktrees/faber/review-portal-diagram-palette` (`333ac70`), which I removed afterwards. Go mutations ran in a `git archive` copy of `333ac70`. Browser experiments ran on scratch sites served from `.work/tmp/review-palette/` on ports 3170 to 3174. Each mutation was undone from a byte copy and checked with `cmp` before the next.

They are not approved here.

#### Findings

##### REV-001

**The title of a group keeps a literal box of the shipped group fill**

- **Severity** major

`internal/templates/assets/base/docs/assets/faber/theme.css:1633-1639` (and this repository's copy at the same lines) paints `.mermaid .cluster-label span` and `.mermaid-lightbox .cluster-label span` with `background: #0f172a`. The box exists to equal the group fill. `mermaid.js:521-523` raises the titles above the edges so that "the .cluster-label span background in theme.css masks them". Before this change both colors were fixed and equal. Now the group fill is `--diagram-group-fill` and the box is not.

Measured on a scratch site with the HEAD portal:

- With `--diagram-group-fill: #14532d`, the group is `rgb(20, 83, 45)` and the box behind its title is `rgb(15, 23, 42)`: a dark slate patch on a green group.
- The page advises a dark `--diagram-text` for a light fill (`docs/project/documentation.md:146`). With `--diagram-node-fill: #f1f5f9; --diagram-text: #0f172a`, the flowchart group title and the composite-state title both draw text `rgb(15, 23, 42)` on a box of `rgb(15, 23, 42)`: contrast 1:1, so the titles vanish.

Impact: Goal 2 and FR-03 promise that a team can change any color the portal gives a diagram. The page describes `--diagram-group-fill` as "The fill of a group (a subgraph), under its title", and the title does not sit on it. The default palette is unaffected, which is why AC-02 and every check pass.

- **Fix** paint the box with `var(--diagram-group-fill)` in both selectors. Then make a test able to fail. One option is a static check that a rule inside `.mermaid` or `.mermaid-lightbox` writes no color the palette owns. The other is a case in `scripts/test-portal.sh`: with `--diagram-group-fill` set, the title box equals the group's fill. On `main`, the composite state of a state diagram already sits on the node fill, not the group fill, so its title box mismatched before this change. Decide whether that case belongs here.

##### REV-002

**`--diagram-group-text` is documented and named for a text it does not color**

- **Severity** major

`docs/project/documentation.md:136` and the table in plan §1 say `--diagram-group-text` colors "The title of a group and text drawn on the background of the diagram". The variable feeds a single key, `textColor` (`mermaid.js:25`). Mermaid draws the title of a group with `titleColor`, which is `--diagram-text` (`mermaid.js:30`). The drawn flowchart carries Mermaid's own rule `.cluster-label span{color:#f8fafc;}`.

I gave each variable a distinct color. The flowchart group title and the composite-state title took the color of `--diagram-text`. The only text that took `--diagram-group-text` was the class diagram: the class names and the members, which sit on `--diagram-node-fill`.

Impact:

- The row is false, and FR-08 asks the page to say what each variable colors.
- The row of `--diagram-text` ("The text of a node") is not true for a class diagram.
- The advice at line 146, "change `--diagram-text` with it", fails for class diagrams. With `--diagram-node-fill: #f1f5f9; --diagram-text: #0f172a`, flowchart text has 16.30:1 and class text keeps `rgb(226, 232, 240)` on `rgb(241, 245, 249)`, 1.13:1.
- Requirements §8 says the variables become an interface that a later release cannot rename without breaking a team's sheet. FR-03 asks for names that say what each variable colors. This name has to be right before the first release.

- **Fix** decide what `--diagram-group-text` is for, then make the name, the table in plan §1 and the page agree with the drawing. One way is to rename it after what `textColor` paints. Another is to give the text of a class diagram the node-text variable, but that changes today's `#e2e8f0` to `#f8fafc` and so touches AC-02. Correct the advice under the table. Add a browser check that names, for one diagram of each kind, which variable paints the group title and the class text. The current checks compare the 32 values and cannot see which element a key paints.

##### REV-003

**AC-04 was rewritten after approval, and the record says so only in the plan**

- **Severity** minor

The amendment is sound, and I reproduced both facts it rests on. An accent alone handed to Mermaid as text draws correctly even as `color-mix()` or `oklch()`, because Mermaid copies the border into CSS and the browser computes it. Mermaid reads `hsl()` and named colors. So the approved AC-04 could not fail, and its negative control was false. The new AC-04 keeps the three original values in `scripts/test-portal.sh`, adds the node fill and `oklch()`, and says correctly what a text-handing script does.

Three things fall short:

- The diff of `requirements.md:76` rewrites the whole criterion, its Given and Then clauses included, not only its last sentence.
- `requirements.md` is an approved point-in-time record, yet it carries no note of the change. The only disclosure is the M02 evidence line of `plan.md`, and no confirmation by the owner is recorded.
- The checkbox of M02.VAL02 (`plan.md:106`) says more than the recorded run showed. By the evidence, the computed-text mutation failed earlier, at the comparison of the default site, so "as computed: `hsl()` and the named colors pass" was not observed. The text-as-written run stopped at `color-mix()`, so the failure of `oklch()` that AC-04 now asserts never ran. I ran both cases by hand, and they behave as the criterion says (AC-04 above).

- **Fix** have the owner confirm the amended AC-04 on the pull request. Add a dated note to the header of `requirements.md` that names the correction and its reason. Make the evidence of M02.VAL02 say what each mutation actually showed.

##### REV-004

**The static test does not hold the set of Mermaid keys**

- **Severity** minor

`TestDiagramsTakeEveryColorFromTheTheme` (`internal/templates/portal_test.go:65-117`) checks that every variable the table names is declared, and that every declared diagram variable is read. It does not check which keys the table gives. With the line `lineColor: '--diagram-edge',` deleted, the test and `make ci-fast` passed, because `--diagram-edge` is still read through `signalColor`. Mermaid then derives `lineColor` itself, a color no variable of the theme reaches, which is what FR-01 rules out.

Only the comparison of 32 values at `scripts/test-portal.sh:399` catches this, and `.github/workflows/ci.yml` runs no browser script.

- **Fix** list the 32 keys in the Go test and fail on a missing or extra one. A key name is not a color, so this does not conflict with NFR-01.

##### REV-005

**Every color passes through canvas readback, which some browsers alter**

- **Severity** suggestion

`channels()` (`mermaid.js:68-75`) reads each color back from one canvas pixel, the default palette included. Browsers with anti-fingerprinting protection (Firefox with `privacy.resistFingerprinting`, Tor Browser, Mullvad Browser, LibreWolf) block or randomize `getImageData`, and Brave and Safari add noise to it. Under blocking, the 32 keys would collapse to one color, where `main` drew a fixed palette. I could not reproduce this here, because no Firefox is installed. The reasoning comes from how those browsers document their protection.

Possible remedy: when `getComputedStyle` returns `rgb()` or `rgba()`, which Mermaid reads, hand that text over, and keep the pixel for `color()` and `oklch()`. The default palette and the hex, `hsl()` and named notations would then not depend on the canvas. The exact comparison of the default site would need to accept `rgb()` text.

##### REV-006

**The "Shipped value" column of the page is not checked**

- **Severity** suggestion

`TestDocsNameEveryDiagramVariable` (`internal/contract/docs_diagram_test.go`) compares names only. Writing `#ffffff` for `--diagram-edge` in the page's table passed it. Today every value in the column matches `theme.css`. The test could compare the third column with the declaration, as it already compares the first.

##### REV-007

**A stray blank line in `scripts/test-portal.sh`**

- **Severity** suggestion

The diff adds a second blank line after `clean_console` at `scripts/test-portal.sh:406-407`.

#### Criteria

- **Passed** AC-01: `make test-portal` exited 0. On the customized site, the node border is `#f59e0b`. The actor border, the actor fill and the label-box fill are its mixes. No element of the flowchart or the sequence keeps `rgb(56, 189, 248)` or `rgb(81, 189, 237)`. In my own drawing with distinct colors, `--accent` painted every node border of the flowchart, the state diagram and the class diagram, and the sequence actor took the two mixes of it.
- **Passed** AC-02: I served `docs/` of `main` and of `333ac70` side by side at 1440 px and compared the SVG markup of every diagram on the 17 pages that have one, after normalizing Mermaid's random ids. Fourteen pages are the same byte for byte. In `README.md`, `internals/releasing.md` and `workflow/lifecycle.md`, the only differing tokens are the control points of straight path segments: 8, 16 and 8 tokens, none of them a color. `README.md` of `main` differs from itself across two loads in the same way. On HEAD's own site, Mermaid holds the same 32 values `main` wrote as literals. This is stricter than the pixel count recorded in the plan, and it agrees with it.
- **Passed** AC-03: `make test-portal` exited 0. With `--diagram-edge: #22c55e`, only `lineColor` and `signalColor` change among the 32 values, and the flowchart edge and the message line are green. With distinct colors, `--diagram-edge` painted exactly edges, arrowheads, message lines and the start dot of a state diagram.
- **Passed** AC-04: `make test-portal` exited 0 for `hsl()`, named, `color-mix()` and `oklch()` values of `--accent` and `--diagram-node-fill`, and the three values of the original criterion are among them. I checked the negative control independently with a scratch copy of the script. Handing each public variable to Mermaid as written: `hsl()` and named colors drew, while `color-mix()` and `oklch()` stopped Mermaid with `Unsupported color format` and every diagram stayed as source. Handing the computed text gave the same split. With the accent alone as text, `color-mix()` and `oklch()` still drew right. This is why the amendment was needed (REV-003).
- **Passed** AC-05: `make test-portal` exited 0: an accent changed after the first drawing reaches the guide and its full-screen view. With the second read removed, the run failed with `the second page kept the earlier accent: 245, 158, 11`.
- **Passed** AC-06: `make test-portal` exited 0: the `classDef` node has fill `#123650`, border `#58bff2` and text `#f8fafc`, and a node without a class has the amber border.
- **Passed** AC-07: `make test-portal` exited 0: with `--diagram-note: not-a-color`, the note keeps `#243448` and `#9baec7`, both diagrams draw, and one warning names `--diagram-note` across three passes over pages.
- **Passed** AC-08: `TestDiagramsTakeEveryColorFromTheTheme` failed for hex, uppercase hex and `rgb()` channels written back, naming `mermaid.js:24` and the line each time, and passed again once the file was restored.
- **Passed** AC-09: The same test failed without `--diagram-edge`, naming the variable and the keys it feeds, and failed on a private mix written as a literal. A neighboring gap is REV-004.
- **Passed** AC-10: I used the published 0.4.0 binary (commit `6b19356`) to run `init` and `docs init` in a scratch repository. I added a team sheet with `--accent: #f59e0b`, linked after the theme, and a page with a flowchart. Then I ran `faber update` with `make build VERSION=0.5.0` of `333ac70`. It printed `Applied 3 changes`. Compared with a copy taken before the update, only `.faber.json`, `docs/assets/faber/mermaid.js` and `docs/assets/faber/theme.css` changed. `faber check` passed 6 checks with 19 managed files, and the served site drew the node border `rgb(245, 158, 11)` with the sheet untouched. I compared with a copy rather than with `git status`, so that I committed nothing.
- **Passed** AC-11: `make docs-check` passed inside `make ci-fast`. The page lists the thirteen public variables, and deleting a row or adding an unknown one failed `TestDocsNameEveryDiagramVariable`, naming the variable. The test checks the list, not what each row says (REV-002, REV-006).
- **Passed** AC-12: `make test-portal` exited 0. `make test-mermaid`, `make test-adr` and `make test-comparison` exited 0 against `make docs-serve DOCS_PORT=3174` in the worktree.

#### Checks

**Revision.** `333ac70` on `feat/portal-diagram-palette`, five commits over `main` (`722d1b5`), read as `git diff 722d1b5...HEAD`.

**What I ran.** In the worktree: `make ci-fast` exited 0 (0 lint issues, coverage 92.4%, `TestDocsNameEveryDiagramVariable` among the five documentation tests, `self-check` 6 passed with 19 managed files). `make test-portal` exited 0 in 1 min 25 s. `make test-mermaid`, `make test-adr` and `make test-comparison` each exited 0 against `make docs-serve DOCS_PORT=3174`. `make test-upgrade` exited 0 and `make vuln` exited 0 with no vulnerability, so every part of `make ci-full` passes on `333ac70`. In the checkout: `make build` exited 0, `scripts/go-test-nonempty.sh TestDiagramsTakeEveryColorFromTheTheme -count=1 -run '^TestDiagramsTakeEveryColorFromTheTheme$' ./internal/templates` passed one test, and `git diff --check 722d1b5...HEAD` was clean. `shellcheck` reports nothing new in `scripts/test-portal.sh` compared with `main`.

**Requirements.** FR-01, FR-02, FR-04 to FR-07 and FR-09 hold as written. FR-01 holds for the 32 keys counted in requirements §2. `background: 'transparent'` and `darkMode` stay in the script, and that count already left them out. FR-03 asks for one variable per role, named for what it colors. One role still has a literal (REV-001), and one name does not say what it colors (REV-002). FR-08 lists every variable, but one description is false (REV-002). NFR-01 holds for the scenarios of AC-08 and AC-09. A key removed from the table still passes `make ci-fast` (REV-004). NFR-02 holds: the diff adds no request, script or `import`, and the probe and canvas live in memory. NFR-03 holds (AC-10). For NFR-04, the first-script time limits of `scripts/test-portal.sh` are unchanged and passed. I found no scope creep: the starter files, the CLI, `.faber.json`'s schema and `.golangci.yml` are untouched.

**Architecture and boundaries.** The palette lives in `theme.css` beside `--accent`, as ADR 0009 asks. `mermaid.js` holds a table from each Mermaid key to a variable (`mermaid.js:14-47`). `internal/contract` reads the theme through `templates.PortalFiles`, an import `depguard` already allows, and lint reported nothing. This repository's copies of `mermaid.js` and `theme.css` equal the templates (`TestOwnManagedFilesAreTheShippedOnes`), and `.faber.json` carries their digests.

**Correctness.** `readPalette` (`mermaid.js:80-105`) reads each public variable as computed, checks it with `CSS.supports`, and falls back to the theme's own `:root` declaration with one warning per variable per page load. It mixes each private wash from the theme's declaration over the hues it just read. Each color goes through one canvas pixel, so Mermaid gets `#rrggbb`, or `rgba()` for a translucent color. `paletteOf` initializes Mermaid again only when the JSON of the 32 values changed (`mermaid.js:158-166`), and it runs at import and before each pass over a page with diagrams (`mermaid.js:792`). With the HEAD script, seven combinations of accent and node fill each drew every diagram with the border and fill the browser computes: hex, `hsl()`, named, `color-mix()`, `oklch()`, and hex mixed with `oklch()` both ways. Readback through a canvas has one exposure I could not test here (REV-005).

**Security and supply chain.** The diff adds no input from outside the site, no dependency and no request. `securityLevel: 'strict'` is unchanged. Mermaid now gets hex digits produced by a canvas instead of literals, which narrows what reaches its CSS. The diff carries no binary media.

**Test quality.** I ran fourteen mutations of the static tests in a copy of `333ac70`:
- Failed as AC-08 asks, each naming `mermaid.js:24`: `'#94a3b8'`, `'#94A3B8'` and `'rgb(148, 163, 184)'` written back for `lineColor`.
- Also failed: `rgb(148 163 184)`, and a hex written into `settings()`, which named `mermaid.js:147`.
- Failed as AC-09 asks: without `--diagram-edge`, the message was `theme.css declares no --diagram-edge, which mermaid.js gives lineColor, signalColor`. With `--_diagram-actor-fill` written as `#123650`, it was `--_diagram-actor-fill is not a mix of a hue of the theme: #123650`. A `--diagram-shadow` that nothing reads failed too.
- Failed as AC-11 asks: deleting the row of `--diagram-lifeline`, and adding a row for `--diagram-shadow`. Each message named the variable.
- Passed, where I expected a pass: `'slategray'` written for `lineColor`. NFR-01 asks only about hex and `rgb()`.
- Passed, though they should fail: dropping the `lineColor` entry from the table (REV-004), and a wrong value in the "Shipped value" column of the page (REV-006).

In the browser: with `paletteOf(mermaid)` removed from the pass at `mermaid.js:792`, `make test-portal` failed with `the second page kept the earlier accent: 245, 158, 11`. The checks of `scripts/test-portal.sh` compare the 32 values Mermaid holds and read a few elements per role. None of them reads which element a key paints, so REV-001 and REV-002 pass every test.

**Documentation and operability.** "Color the diagrams" in `docs/project/documentation.md:119-146` lists the thirteen variables, and each shipped value matches `theme.css`. I checked each description against a drawing in which every variable had a distinct color, across a flowchart with a group, a sequence with a note, a loop, an alternative and an activation, a state diagram with a composite state, and a class diagram. Eleven rows are right. The row of `--diagram-group-fill` and the row of `--diagram-group-text`, together with the advice under the table, are wrong (REV-001, REV-002). The two rows of proof in `docs/internals/architecture.md`, and the mentions of `TestDocsNameEveryDiagramVariable` in `AGENTS.md`, `CONTRIBUTING.md` and the help of `make docs-check`, are accurate.

**Recommended next steps.**

1. Fix REV-001 and REV-002 on this branch. Add a browser check that would have caught each, and confirm that it fails before the fix.
2. Settle REV-003 with the owner: confirm the amended AC-04 and note the correction in `requirements.md`. Then align the M02.VAL02 evidence.
3. Pin the 32 keys in the Go test (REV-004). REV-005 to REV-007 are optional.
4. Rerun `make ci-fast` and `make test-portal` on the fixed revision. If REV-002 changes a shipped color, also rerun the AC-02 comparison, then request a re-evaluation.
5. Later phases stay open: `Fast CI Gate (PR)` on the merged head, release notes that say diagrams now follow `--accent`, and a diagram read on the published site.

### EVAL-002

**The seven findings are resolved, but the advice for light fills hides every sequence diagram**

- **Verdict** changes requested
- **Reviewed** 2026-12-14 on c2fbb54
- **Limit** This verdict covers local verification only. Remote CI (`Fast CI Gate (PR)` on the merged head), the release notes and the published site are later phases, and they are not approved here.

<!-- faber:reviewed content sha256:63af3f0ef5100ca75be75f5d5bd7d1f1a070ab8c63b5510f0b4135c6edff9153 -->

#### Findings

- **Resolved** [REV-001](#rev-001): `theme.css:1637` paints the box behind a group title with `var(--diagram-group-fill)`. [EV-009](execution.md#ev-009) [EV-010](execution.md#ev-010)
- **Resolved** [REV-002](#rev-002): `--diagram-group-text` is gone before any release named it. `textColor` takes `--_diagram-soft-text` (`theme.css:45`), which gives `#e2e8f0` by default as before. [EV-009](execution.md#ev-009) [EV-010](execution.md#ev-010) [EV-011](execution.md#ev-011)
- **Resolved** [REV-003](#rev-003): `requirements.md:6` carries a dated note that names the change, its reason and how it reaches the owner, without claiming an approval it does not have. M02.VAL02 (`plan.md:108`) now names three mutations and what each did, and agrees with the evidence at `plan.md:155`. The owner's reading on the pull request stays a condition of that phase, as said above. [EV-010](execution.md#ev-010)
- **Resolved** [REV-004](#rev-004): The test lists the 32 keys. With `lineColor` dropped it failed with `the PALETTE table of mermaid.js gives no lineColor, which Mermaid then derives itself`. With an extra `arrowheadColor` it failed with `gives arrowheadColor, which this test does not know`. [EV-009](execution.md#ev-009)
- **Resolved** [REV-005](#rev-005): `mermaid.js` no longer reads a canvas: no `getImageData`, no `<canvas>`. The probe takes `color-mix(in srgb, <value> 100%, transparent)` (`mermaid.js:104`), and `channels()` (`mermaid.js:67-79`) clamps the channels of the computed `color(srgb …)` into `#rrggbb` or `rgba()`. The default palette comes out as `main`'s 32 values (AC-02), and every edge value under AC-04 drew. I could not test an anti-fingerprinting browser. The exposure is gone by construction, because nothing on this path reads pixels. [EV-009](execution.md#ev-009) [EV-010](execution.md#ev-010)
- **Resolved** [REV-006](#rev-006): With `#ffffff` written for `--diagram-edge` in the page, the test failed with `"Color the diagrams" gives --diagram-edge the value #ffffff, which theme.css declares as #94a3b8`. [EV-011](execution.md#ev-011)
- **Resolved** [REV-007](#rev-007): The added blank line after `clean_console` is gone. The two doubled blank lines left in `scripts/test-portal.sh`, at 442 and 456, come from `main` (lines 366 and 380 there). [EV-010](execution.md#ev-010)

##### REV-008

**The advice for light fills makes every sequence diagram unreadable**

- **Severity** major

`docs/project/documentation.md:145` reads: "The theme is dark, and so are the fills under the text of a diagram: a node, a group, the box of an edge label, a note and an actor. To make them light, make them all light and darken `--diagram-text`."

A team cannot make a note or an actor light. The fill of a note is `--_diagram-note-fill`, 15% of the note's hue over `#0f1e32`. The fill of an actor, and of the box that names a loop, is `--_diagram-actor-fill`, 25% of the accent over `#050918` (`theme.css:46,48`). The text of a message sits on the frame of the diagram, which the requirements keep dark. `--diagram-text` colors the text on all of them (`actorTextColor`, `noteTextColor`, `labelTextColor` and `signalTextColor`, `mermaid.js:34-43`).

Measured on `c2fbb54` with the sheet that `scripts/test-portal.sh:690-707` uses (`--diagram-node-fill: #f1f5f9`, `--diagram-group-fill: #e2e8f0`, `--diagram-edge-label-fill: #f8fafc`, `--diagram-text: #0f172a`):

| Text | Contrast with its background |
|---|---|
| An actor's name on the actor | 1.42:1 |
| A note's text on the note | 1.41:1 |
| The loop label on its box | 1.42:1 |
| A message on the frame | 1.03:1 |

With `--accent` and `--diagram-note` also set to `#ffffff`, the lightest a team can choose, the same texts reach 1.93:1, 1.69:1, 1.93:1 and 1.03:1. The flowchart, the class diagram and the state diagram on the same page read at 13.6:1 or more.

The browser case introduces itself as "Light diagrams, as the guide to the portal says". It draws this sequence diagram on the same page and reads only the flowchart and the class diagram.

Impact: a team that follows the page loses every sequence diagram of its site. Requirements §4 rules out a light theme. §9 accepts that a team may pick an unreadable color, provided "the documentation says which roles sit under text". This paragraph instead promises a light setup the theme cannot deliver, and a test presents itself as proof of it.

- **Fix** say what holds. Notes, actors, the box of a loop and the frame stay dark whatever a team sets, and `--diagram-text` colors the text on them, so it has to stay light. The fills under that same text (a node, a group, an edge label) therefore have to stay dark too. Drop the light recipe, or plan light diagrams as a spec of their own that splits the text by surface. Then make the browser case agree with the page: either read every text role it draws, or drop it along with the recipe. Rerun `make ci-fast` and `make test-portal` and request another re-evaluation.

#### Criteria

- **Passed** AC-01: `make test-portal` exited 0, and its check of the shipped blue now also covers the class diagram. In my drawing with a distinct color per variable, `--accent` painted every node border of the flowchart, the state diagram and the class diagram, and the sequence actor took its two mixes.
- **Passed** AC-02: I compared the SVG markup of every diagram on the 17 pages of `docs/` that have one, `main` against `c2fbb54`. Fourteen pages are the same byte for byte. `README.md`, `internals/releasing.md` and `workflow/lifecycle.md` differ only in 8, 16 and 8 control points of straight path segments, with no color among them: the same pages and counts as for `333ac70`. On this repository's site, Mermaid holds the same 32 values `main` wrote. That includes `textColor` `#e2e8f0`, which now comes from `--_diagram-soft-text`.
- **Passed** AC-03: `make test-portal` exited 0. With distinct colors, `--diagram-edge` painted exactly the edges, the arrowheads, the message lines and the start dot of a state diagram.
- **Passed** AC-04: `make test-portal` exited 0 for the four notations. The conversion that replaced the canvas gave a drawn diagram with a valid color for every value I tried as both `--accent` and `--diagram-node-fill`: `#f59e0b`, `lab(60 40 60)` and `currentcolor`. `rgb(245 158 11 / 50%)` (becomes `rgba(245, 158, 11, 0.5)`) and `transparent`. The out-of-gamut `oklch(90% 0.4 150)` and `color(display-p3 1 0 0)`, clamped to `#00ff00` and `#ff0000`. `oklch(70% none 200)`, `rgb(none 100 100)` and `hsl(none 50% 50%)`. No diagram fell back to its source. The negative control I measured in the first evaluation still describes the script: text as written stops Mermaid at `color-mix()` and `oklch()`.
- **Passed** AC-05: `make test-portal` exited 0: an accent changed after the first drawing reaches the guide and its full-screen view. The read before each pass (`mermaid.js:796`) is unchanged by the fixes.
- **Passed** AC-06: `make test-portal` exited 0: the `classDef` node keeps its three colors, and a node without a class has the amber border.
- **Passed** AC-07: `make test-portal` exited 0: the note keeps its shipped colors with every diagram drawn, and one warning names `--diagram-note` across three passes.
- **Passed** AC-08: `'#94a3b8'`, `'#94A3B8'` and `'rgb(148, 163, 184)'` written back each failed `TestDiagramsTakeEveryColorFromTheTheme`, naming `mermaid.js:24`. Each also reported the key the literal displaced.
- **Passed** AC-09: Without `--diagram-edge`, the test failed with `theme.css declares no --diagram-edge, which mermaid.js gives lineColor, signalColor`. A private mix written as a literal failed as no mix.
- **Passed** AC-10: I used the published 0.4.0 binary to run `init` and `docs init` in a scratch repository. I added a sheet with `--accent: #f59e0b` and `--diagram-group-fill: #14532d`, and a page with a group. `faber update` from `make build VERSION=0.5.0` of `c2fbb54` printed `Applied 3 changes`. Compared with a copy taken before the update, only `.faber.json`, `docs/assets/faber/mermaid.js` and `docs/assets/faber/theme.css` changed, and `faber check` passed with 19 managed files. The served site drew the node border `rgb(245, 158, 11)`, and both the group and the box behind its title `rgb(20, 83, 45)`.
- **Passed** AC-11: `make docs-check` passed inside `make ci-fast`, and the page lists twelve variables. Deleting a row, adding an unknown one and writing a wrong shipped value each failed `TestDocsNameEveryDiagramVariable`, naming the variable.
- **Passed** AC-12: `make test-portal` exited 0. `make test-mermaid`, `make test-adr` and `make test-comparison` exited 0 against `make docs-serve DOCS_PORT=3174` in the worktree.

#### Checks

**Revision.** C2fbb54 on feat/portal-diagram-palette, four commits over 333ac70 (318e430, 7e603dc, 3ccb136, c2fbb54) beside the review record 0946bd8, read as git diff 333ac70..c2fbb54.

The seven findings of the first evaluation are resolved, and I judged each by the proof its own text named. All twelve criteria pass again on `c2fbb54`. One new major finding is open, REV-008. It sits in the paragraph that the fix of REV-002 rewrote. That paragraph tells a team to make the fills under text light and darken `--diagram-text`, which a team cannot do for a note, an actor or the box that names a loop. Their fills are private dark washes. The text of a message sits on the dark frame. With the exact sheet that `scripts/test-portal.sh` uses to prove this advice, the sequence diagram on the same page draws its actor names, its note, its loop label and its messages at contrasts of 1.03:1 to 1.42:1. The wording of `333ac70` ("change `--diagram-text` with it") had the same flaw. In the first evaluation I measured class diagrams and group titles but not the sequence, so I missed it then.

What I ran on `c2fbb54`, in a detached worktree at `../.worktrees/faber/review-portal-diagram-palette` that I removed afterwards:
- `make ci-fast` exited 0: 0 lint issues, coverage 92.4%, five documentation tests passed, `self-check` 6 passed.
- `make test-portal` exited 0 in 1 min 28 s.
- `make test-mermaid`, `make test-adr` and `make test-comparison` each exited 0 against `make docs-serve DOCS_PORT=3174`.
- `make test-upgrade` and `make vuln` exited 0, so every part of `make ci-full` passes.
- `git diff --check 333ac70..c2fbb54` was clean, and `faber requirements check` and `faber plan check` exited 0.

I ran fifteen mutations of the static tests in a `git archive` copy of `c2fbb54`, each undone from a byte copy and checked with `cmp`, and all fifteen failed as they should. The browser experiments ran on scratch sites under `.work/tmp/review-palette/re/` on ports 3170 to 3174. No tracked file other than this record changed in this round, not even for the length of a test.

On REV-003, the record is now honest. The note at `requirements.md:6` says what changed in AC-04, why, and that the behavior asked for is the same. It says the change "is reported to the owner with the pull request". It does not claim the owner approved it. A message from an agent saying the owner authorized the sequence is not the owner's consent, and the record does not rest on one. The owner's reading of the change on the pull request remains a condition of that phase.

**REV-001.**

- With distinct colors, the title boxes of the flowchart and the composite state took `--diagram-group-fill`. In the updated 0.4.0 repository the box equals the group fill.
- Under the light sheet the group title reads at 14.48:1, and `scripts/test-portal.sh` now reads that box.
- The static test now scans the theme rules that style what Mermaid draws. `#0f172a` and `rgba(15, 23, 42, 1)` written back, and a new literal in `.mermaid-lightbox .cluster-label p`, each failed naming the selector.
- The composite state of a state diagram is filled with the node fill while its title box takes the group fill. That was already so on `main` and is a choice, not a defect.

**REV-002.**

- With distinct colors, group titles took `--diagram-text`, and the soft shade painted class text, state transition labels and the text of a pie chart. That is what `docs/project/documentation.md:133` now says, and line 134 names the box behind the title.
- Under the light sheet, class text reads at 13.62:1.
- The soft shade written as a literal, or mixed from `--text-strong`, failed the static test.
- The paragraph at line 145 that came with this fix is REV-008.

### EVAL-003

**The page now gives advice that keeps every diagram readable**

- **Verdict** approved
- **Reviewed** 2026-12-14 on 8456290
- **Limit** This verdict covers local verification only. Remote CI (`Fast CI Gate (PR)` on the merged head), the release notes and the published site are later phases, and they are not approved here.

<!-- faber:reviewed content sha256:fe58049daa6966d0ed73ff670e21983b558f6878c0149f69b119ec7f77306059 -->

#### Findings

- **Resolved** [REV-008](#rev-008): The guide no longer promises light fills, and the browser case now reads every text the page draws. [EV-016](execution.md#ev-016) [EV-017](execution.md#ev-017) [EV-018](execution.md#ev-018)

##### REV-009

**A plan record says a mutation named nine roles; it named eight**

- **Severity** minor

The evidence for M02.TASK03 at `plan.md:167` says that the case with `#0f172a` for the text "fails with 'text below 4.5:1' naming all nine roles".

It cannot. The condition of a loop takes `loopTextColor` from `--diagram-loop-text` (`mermaid.js:44`), not from `--diagram-text`, so it stays at 12.4:1 on the frame however dark the team's text is. The same mutation in my run named eight roles, without the condition of a loop. The ratios it gave for the actor, the note, the loop and the message match those the record quotes. So the check works as claimed, and only the count is wrong.

Impact: a record presented as evidence says the check proved more than it did. No behavior depends on it.

- **Fix** correct the record, for example "naming eight of the nine roles; the condition of a loop follows `--diagram-loop-text`". Leave the check as it is: the role guards `--diagram-loop-text` against the frame.

#### Criteria

- **Passed** AC-01: `make test-portal` exited 0. Its check of the actor under a light and a dark accent (`scripts/test-portal.sh:761-766`) now calls the shared `contrast` (`scripts/test-portal.sh:154`), with the same arithmetic as before. `mermaid.js` and `theme.css` are unchanged since my drawing with a distinct color per variable.
- **Passed** AC-02: The product files are byte for byte those of `c2fbb54`. In the previous round I compared their SVG markup with `main` on the 17 pages that draw a diagram, and they hold the same 32 values. The default sheet is untouched by the fix.
- **Passed** AC-03: `make test-portal` exited 0, and the case of `--diagram-edge: #22c55e` is unchanged.
- **Passed** AC-04: `make test-portal` exited 0 for the four notations. The conversion in `mermaid.js` is unchanged since the edge values I drew in the previous round.
- **Passed** AC-05: `make test-portal` exited 0, and the accent changed after the first drawing still reaches the guide and its full-screen view.
- **Passed** AC-06: `make test-portal` exited 0, and the `classDef` node keeps its three colors.
- **Passed** AC-07: `make test-portal` exited 0, and the note keeps its shipped colors with one warning that names `--diagram-note`.
- **Passed** AC-08: `TestDiagramsTakeEveryColorFromTheTheme` passed in `make ci-fast`. It and `mermaid.js` are unchanged since the three literals I wrote back each failed it.
- **Passed** AC-09: The same test passed, unchanged since a deleted `--diagram-edge` and a private mix written as a literal each failed it.
- **Passed** AC-10: `make test-upgrade` exited 0. The embedded assets an update writes are byte for byte those my 0.4.0 lab updated to. There, only `.faber.json`, `mermaid.js` and `theme.css` changed, and the amber border and the green group reached the page.
- **Passed** AC-11: `make docs-check` passed inside `make ci-fast`. The fix rewrote only the paragraph under the table. The table still lists twelve variables with their shipped values, and `TestDocsNameEveryDiagramVariable` passed.
- **Passed** AC-12: `make test-portal` exited 0. `make test-mermaid`, `make test-adr` and `make test-comparison` exited 0 against `make docs-serve DOCS_PORT=3176` in the worktree.

#### Checks

**Revision.** 8456290 on feat/portal-diagram-palette, the fix 2a5ad7e over c2fbb54 beside the plan and review records of 8456290, read as git diff c2fbb54..8456290.

REV-008 is resolved, and nothing is left open at major or above. The fix `2a5ad7e` changes two files:
- One paragraph of `docs/project/documentation.md`.
- One browser case of `scripts/test-portal.sh`, whose contrast arithmetic now sits in `palette_js` for both cases that use it.

`8456290` adds only plan records and the previous re-evaluation, unchanged. `git diff --stat c2fbb54..8456290` lists nothing under `internal/` or `docs/assets/`, and nothing in `.faber.json`. `mermaid.js`, `theme.css` and `portal.js` of `8456290` are byte for byte those I measured in the previous round. So every criterion whose proof rests on the product, rather than on the case or the page that changed, holds by that identity, and I say so where it applies.

One new minor finding, REV-009: a plan record overstates by one what a mutation named.

What I ran on `8456290`, in a detached worktree at `../.worktrees/faber/review-portal-diagram-palette` that I removed afterwards:
- `make ci-fast` exited 0: 0 lint issues, coverage 92.4%, `TestDocsNameEveryDiagramVariable` passed, and `self-check` passed 6 of 6.
- `make test-portal` exited 0 in 1 min 28 s.
- `make test-mermaid`, `make test-adr` and `make test-comparison` each exited 0 against `make docs-serve DOCS_PORT=3176`.
- `make test-upgrade` and `make vuln` exited 0, so every part of `make ci-full` passes.
- `git diff --check c2fbb54..8456290` was clean. `faber requirements check` and `faber plan check` exited 0.

I ran one mutation of the new case in the worktree, undone from a byte copy and checked with `cmp` against `git show 8456290:scripts/test-portal.sh`. The browser experiment ran on a scratch site under `.work/tmp/review-palette/re2/` on port 3175. No tracked file of the checkout other than this record changed.

The owner's reading of the AC-04 change on the pull request is still a condition of that phase. The two local items of section 6 of the plan (`plan.md:130-131`) are the implementer's to close on this revision.

**REV-008.**

- The page: `docs/project/documentation.md:145` now says that the text stays light, and that the frame and the fills of a note, an actor and the box that names a loop are dark shades. It tells a team to give its own fills a dark color and `--diagram-text` a light one.
  - Each claim matches the code. `noteBkgColor` and `labelBoxBkgColor` come from the private washes (`mermaid.js:38,41`), and line 121 says the box of a loop is mixed from `--accent`.
  - The frame takes `--code-bg` (`theme.css:1508`), a dark surface of the theme that no diagram variable changes. In print it takes a dark literal (`theme.css:2793`).
  - Nothing else in `docs/` still advises light fills.
- The case: `scripts/test-portal.sh:692-717` sets `--diagram-group-fill: #14532d` and `--diagram-text: #fde68a`. It checks the same five colors as before, then requires 4.5:1 for nine roles against what each sits on (lines 704-716): the group title, a node, an edge label, an actor, a note, the name of a loop, the condition of a loop, a message and a class.
  - The palette page draws a flowchart, a sequence diagram and a class diagram and nothing else (`scripts/test-portal.sh:52-80`), so the nine cover it.
  - `paint` throws when a selector finds nothing (line 149), so a role that disappears fails rather than passes.
- Mutation: the same case with `--diagram-text: #0f172a`, and its five expected colors made to match, failed `make test-portal` (exit 2) with `text below 4.5:1: title of a group 1.96; text of a node 1.22; label of an edge 1.03; text of an actor 1.42; text of a note 1.41; name of a loop 1.42; text of a message 1.03; text of a class 1.02`. The sequence texts are exactly those of REV-008. After the mutation was undone, `cmp` matched the file to `8456290`.
- My own measurement: I used my scratch site, which also draws a state diagram and a pie chart, with the test's sheet. All 13 text roles I measured read at 7.32:1 or more. That covers the nine roles of the test plus a state's name, a transition label, and the title and legend of a pie chart. The lowest is the group title, `#fde68a` on `#14532d`.
- Removing the light case lost no assertion: it set `--diagram-node-fill` and `--diagram-edge-label-fill` but never read either, and the notation case still reads the node fill.
