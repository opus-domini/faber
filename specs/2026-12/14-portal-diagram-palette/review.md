<!-- faber:review v1 -->
# Independent review — portal diagram palette

> Draft · en · `specs/2026-12/14-portal-diagram-palette/review.md`
> Requirements: `specs/2026-12/14-portal-diagram-palette/requirements.md`
> Phase: local
> Revision: `333ac70` on `feat/portal-diagram-palette`, five commits over `main` (`722d1b5`), read as `git diff 722d1b5...HEAD`
> Verdict: CHANGES_REQUESTED

## 1. Executive Summary

Two major findings are open, two minor ones and three suggestions. Every acceptance criterion passed when I reran it, and the static tests fail the way the criteria say they must. A site that sets nothing draws what `main` draws. On 14 of the 17 pages of `docs/` that have a diagram, the SVG markup is the same byte for byte. On the other three it differs only in random control points of straight lines, and `main` differs from itself in the same way.

Both major findings concern what a team sees once it sets a variable. No criterion reads that element by element:

- The title of a group sits on a box that `theme.css` still paints with the literal `#0f172a` (REV-001). A team's `--diagram-group-fill` leaves that box behind every subgraph title. A team that follows the page's advice for a light fill sets a dark `--diagram-text`, and then the title has a contrast of 1:1: it disappears.
- `--diagram-group-text` does not color the title of a group, though the page and the plan say it does (REV-002). Mermaid draws that title with `--diagram-text`. `--diagram-group-text` colors the text of a class diagram, which sits on the node fill. The name becomes a public interface that a later release cannot change without breaking a team's sheet. With a light node fill, the page's advice leaves the text of a class diagram at 1.13:1.

The edit of AC-04 during implementation is justified and was disclosed honestly. I reproduced both facts it rests on. An accent alone, handed to Mermaid as text, draws correctly in every notation, so the original criterion could not fail. Mermaid also reads `hsl()` and named colors, so the original negative control ("fails these three") was false. The new criterion keeps the three original values in the test and is stricter. What is wrong is where the edit is recorded and how it is described (REV-003).

I audited the committed diff: 15 files, 794 lines added and 99 removed. The checkout was clean at the start and holds only this record at the end. Builds and browser scripts ran in a detached worktree at `../.worktrees/faber/review-portal-diagram-palette` (`333ac70`), which I removed afterwards. Go mutations ran in a `git archive` copy of `333ac70`. Browser experiments ran on scratch sites served from `.work/tmp/review-palette/` on ports 3170 to 3174. Each mutation was undone from a byte copy and checked with `cmp` before the next.

This verdict covers local verification only. Remote CI (`Fast CI Gate (PR)` on the merged head), the release notes and the published site are later phases, and plan §6 keeps them open. They are not approved here.

## 2. Verification by Axis

- **What I ran.** In the worktree: `make ci-fast` exited 0 (0 lint issues, coverage 92.4%, `TestDocsNameEveryDiagramVariable` among the five documentation tests, `self-check` 6 passed with 19 managed files). `make test-portal` exited 0 in 1 min 25 s. `make test-mermaid`, `make test-adr` and `make test-comparison` each exited 0 against `make docs-serve DOCS_PORT=3174`. `make test-upgrade` exited 0 and `make vuln` exited 0 with no vulnerability, so every part of `make ci-full` passes on `333ac70`. In the checkout: `make build` exited 0, `scripts/go-test-nonempty.sh TestDiagramsTakeEveryColorFromTheTheme -count=1 -run '^TestDiagramsTakeEveryColorFromTheTheme$' ./internal/templates` passed one test, and `git diff --check 722d1b5...HEAD` was clean. `shellcheck` reports nothing new in `scripts/test-portal.sh` compared with `main`.

- **Requirements.** FR-01, FR-02, FR-04 to FR-07 and FR-09 hold as written. FR-01 holds for the 32 keys counted in requirements §2. `background: 'transparent'` and `darkMode` stay in the script, and that count already left them out. FR-03 asks for one variable per role, named for what it colors. One role still has a literal (REV-001), and one name does not say what it colors (REV-002). FR-08 lists every variable, but one description is false (REV-002). NFR-01 holds for the scenarios of AC-08 and AC-09. A key removed from the table still passes `make ci-fast` (REV-004). NFR-02 holds: the diff adds no request, script or `import`, and the probe and canvas live in memory. NFR-03 holds (AC-10). For NFR-04, the first-script time limits of `scripts/test-portal.sh` are unchanged and passed. I found no scope creep: the starter files, the CLI, `.faber.json`'s schema and `.golangci.yml` are untouched.

- **Architecture and boundaries.** The palette lives in `theme.css` beside `--accent`, as ADR 0009 asks. `mermaid.js` holds a table from each Mermaid key to a variable (`mermaid.js:14-47`). `internal/contract` reads the theme through `templates.PortalFiles`, an import `depguard` already allows, and lint reported nothing. This repository's copies of `mermaid.js` and `theme.css` equal the templates (`TestOwnManagedFilesAreTheShippedOnes`), and `.faber.json` carries their digests.

- **Correctness.** `readPalette` (`mermaid.js:80-105`) reads each public variable as computed, checks it with `CSS.supports`, and falls back to the theme's own `:root` declaration with one warning per variable per page load. It mixes each private wash from the theme's declaration over the hues it just read. Each color goes through one canvas pixel, so Mermaid gets `#rrggbb`, or `rgba()` for a translucent color. `paletteOf` initializes Mermaid again only when the JSON of the 32 values changed (`mermaid.js:158-166`), and it runs at import and before each pass over a page with diagrams (`mermaid.js:792`). With the HEAD script, seven combinations of accent and node fill each drew every diagram with the border and fill the browser computes: hex, `hsl()`, named, `color-mix()`, `oklch()`, and hex mixed with `oklch()` both ways. Readback through a canvas has one exposure I could not test here (REV-005).

- **Security and supply chain.** The diff adds no input from outside the site, no dependency and no request. `securityLevel: 'strict'` is unchanged. Mermaid now gets hex digits produced by a canvas instead of literals, which narrows what reaches its CSS. The diff carries no binary media.

- **Test quality.** I ran fourteen mutations of the static tests in a copy of `333ac70`:
  - Failed as AC-08 asks, each naming `mermaid.js:24`: `'#94a3b8'`, `'#94A3B8'` and `'rgb(148, 163, 184)'` written back for `lineColor`.
  - Also failed: `rgb(148 163 184)`, and a hex written into `settings()`, which named `mermaid.js:147`.
  - Failed as AC-09 asks: without `--diagram-edge`, the message was `theme.css declares no --diagram-edge, which mermaid.js gives lineColor, signalColor`. With `--_diagram-actor-fill` written as `#123650`, it was `--_diagram-actor-fill is not a mix of a hue of the theme: #123650`. A `--diagram-shadow` that nothing reads failed too.
  - Failed as AC-11 asks: deleting the row of `--diagram-lifeline`, and adding a row for `--diagram-shadow`. Each message named the variable.
  - Passed, where I expected a pass: `'slategray'` written for `lineColor`. NFR-01 asks only about hex and `rgb()`.
  - Passed, though they should fail: dropping the `lineColor` entry from the table (REV-004), and a wrong value in the "Shipped value" column of the page (REV-006).

  In the browser: with `paletteOf(mermaid)` removed from the pass at `mermaid.js:792`, `make test-portal` failed with `the second page kept the earlier accent: 245, 158, 11`. The checks of `scripts/test-portal.sh` compare the 32 values Mermaid holds and read a few elements per role. None of them reads which element a key paints, so REV-001 and REV-002 pass every test.

- **Documentation and operability.** "Color the diagrams" in `docs/project/documentation.md:119-146` lists the thirteen variables, and each shipped value matches `theme.css`. I checked each description against a drawing in which every variable had a distinct color, across a flowchart with a group, a sequence with a note, a loop, an alternative and an activation, a state diagram with a composite state, and a class diagram. Eleven rows are right. The row of `--diagram-group-fill` and the row of `--diagram-group-text`, together with the advice under the table, are wrong (REV-001, REV-002). The two rows of proof in `docs/internals/architecture.md`, and the mentions of `TestDocsNameEveryDiagramVariable` in `AGENTS.md`, `CONTRIBUTING.md` and the help of `make docs-check`, are accurate.

## 3. AC Traceability

- AC-01: PASS — `make test-portal` exited 0. On the customized site, the node border is `#f59e0b`. The actor border, the actor fill and the label-box fill are its mixes. No element of the flowchart or the sequence keeps `rgb(56, 189, 248)` or `rgb(81, 189, 237)`. In my own drawing with distinct colors, `--accent` painted every node border of the flowchart, the state diagram and the class diagram, and the sequence actor took the two mixes of it.

- AC-02: PASS — I served `docs/` of `main` and of `333ac70` side by side at 1440 px and compared the SVG markup of every diagram on the 17 pages that have one, after normalizing Mermaid's random ids. Fourteen pages are the same byte for byte. In `README.md`, `internals/releasing.md` and `workflow/lifecycle.md`, the only differing tokens are the control points of straight path segments: 8, 16 and 8 tokens, none of them a color. `README.md` of `main` differs from itself across two loads in the same way. On HEAD's own site, Mermaid holds the same 32 values `main` wrote as literals. This is stricter than the pixel count recorded in the plan, and it agrees with it.

- AC-03: PASS — `make test-portal` exited 0. With `--diagram-edge: #22c55e`, only `lineColor` and `signalColor` change among the 32 values, and the flowchart edge and the message line are green. With distinct colors, `--diagram-edge` painted exactly edges, arrowheads, message lines and the start dot of a state diagram.

- AC-04: PASS — `make test-portal` exited 0 for `hsl()`, named, `color-mix()` and `oklch()` values of `--accent` and `--diagram-node-fill`, and the three values of the original criterion are among them. I checked the negative control independently with a scratch copy of the script. Handing each public variable to Mermaid as written: `hsl()` and named colors drew, while `color-mix()` and `oklch()` stopped Mermaid with `Unsupported color format` and every diagram stayed as source. Handing the computed text gave the same split. With the accent alone as text, `color-mix()` and `oklch()` still drew right. This is why the amendment was needed (REV-003).

- AC-05: PASS — `make test-portal` exited 0: an accent changed after the first drawing reaches the guide and its full-screen view. With the second read removed, the run failed with `the second page kept the earlier accent: 245, 158, 11`.

- AC-06: PASS — `make test-portal` exited 0: the `classDef` node has fill `#123650`, border `#58bff2` and text `#f8fafc`, and a node without a class has the amber border.

- AC-07: PASS — `make test-portal` exited 0: with `--diagram-note: not-a-color`, the note keeps `#243448` and `#9baec7`, both diagrams draw, and one warning names `--diagram-note` across three passes over pages.

- AC-08: PASS — `TestDiagramsTakeEveryColorFromTheTheme` failed for hex, uppercase hex and `rgb()` channels written back, naming `mermaid.js:24` and the line each time, and passed again once the file was restored.

- AC-09: PASS — The same test failed without `--diagram-edge`, naming the variable and the keys it feeds, and failed on a private mix written as a literal. A neighboring gap is REV-004.

- AC-10: PASS — I used the published 0.4.0 binary (commit `6b19356`) to run `init` and `docs init` in a scratch repository. I added a team sheet with `--accent: #f59e0b`, linked after the theme, and a page with a flowchart. Then I ran `faber update` with `make build VERSION=0.5.0` of `333ac70`. It printed `Applied 3 changes`. Compared with a copy taken before the update, only `.faber.json`, `docs/assets/faber/mermaid.js` and `docs/assets/faber/theme.css` changed. `faber check` passed 6 checks with 19 managed files, and the served site drew the node border `rgb(245, 158, 11)` with the sheet untouched. I compared with a copy rather than with `git status`, so that I committed nothing.

- AC-11: PASS — `make docs-check` passed inside `make ci-fast`. The page lists the thirteen public variables, and deleting a row or adding an unknown one failed `TestDocsNameEveryDiagramVariable`, naming the variable. The test checks the list, not what each row says (REV-002, REV-006).

- AC-12: PASS — `make test-portal` exited 0. `make test-mermaid`, `make test-adr` and `make test-comparison` exited 0 against `make docs-serve DOCS_PORT=3174` in the worktree.

## 4. Findings

### REV-001: The title of a group keeps a literal box of the shipped group fill [MAJOR]

`internal/templates/assets/base/docs/assets/faber/theme.css:1633-1639` (and this repository's copy at the same lines) paints `.mermaid .cluster-label span` and `.mermaid-lightbox .cluster-label span` with `background: #0f172a`. The box exists to equal the group fill. `mermaid.js:521-523` raises the titles above the edges so that "the .cluster-label span background in theme.css masks them". Before this change both colors were fixed and equal. Now the group fill is `--diagram-group-fill` and the box is not.

Measured on a scratch site with the HEAD portal:
- With `--diagram-group-fill: #14532d`, the group is `rgb(20, 83, 45)` and the box behind its title is `rgb(15, 23, 42)`: a dark slate patch on a green group.
- The page advises a dark `--diagram-text` for a light fill (`docs/project/documentation.md:146`). With `--diagram-node-fill: #f1f5f9; --diagram-text: #0f172a`, the flowchart group title and the composite-state title both draw text `rgb(15, 23, 42)` on a box of `rgb(15, 23, 42)`: contrast 1:1, so the titles vanish.

Impact: Goal 2 and FR-03 promise that a team can change any color the portal gives a diagram. The page describes `--diagram-group-fill` as "The fill of a group (a subgraph), under its title", and the title does not sit on it. The default palette is unaffected, which is why AC-02 and every check pass.

Remedy: paint the box with `var(--diagram-group-fill)` in both selectors. Then make a test able to fail. One option is a static check that a rule inside `.mermaid` or `.mermaid-lightbox` writes no color the palette owns. The other is a case in `scripts/test-portal.sh`: with `--diagram-group-fill` set, the title box equals the group's fill. On `main`, the composite state of a state diagram already sits on the node fill, not the group fill, so its title box mismatched before this change. Decide whether that case belongs here.

### REV-002: `--diagram-group-text` is documented and named for a text it does not color [MAJOR]

`docs/project/documentation.md:136` and the table in plan §1 say `--diagram-group-text` colors "The title of a group and text drawn on the background of the diagram". The variable feeds a single key, `textColor` (`mermaid.js:25`). Mermaid draws the title of a group with `titleColor`, which is `--diagram-text` (`mermaid.js:30`). The drawn flowchart carries Mermaid's own rule `.cluster-label span{color:#f8fafc;}`.

I gave each variable a distinct color. The flowchart group title and the composite-state title took the color of `--diagram-text`. The only text that took `--diagram-group-text` was the class diagram: the class names and the members, which sit on `--diagram-node-fill`.

Impact:
- The row is false, and FR-08 asks the page to say what each variable colors.
- The row of `--diagram-text` ("The text of a node") is not true for a class diagram.
- The advice at line 146, "change `--diagram-text` with it", fails for class diagrams. With `--diagram-node-fill: #f1f5f9; --diagram-text: #0f172a`, flowchart text has 16.30:1 and class text keeps `rgb(226, 232, 240)` on `rgb(241, 245, 249)`, 1.13:1.
- Requirements §8 says the variables become an interface that a later release cannot rename without breaking a team's sheet. FR-03 asks for names that say what each variable colors. This name has to be right before the first release.

Remedy: decide what `--diagram-group-text` is for, then make the name, the table in plan §1 and the page agree with the drawing. One way is to rename it after what `textColor` paints. Another is to give the text of a class diagram the node-text variable, but that changes today's `#e2e8f0` to `#f8fafc` and so touches AC-02. Correct the advice under the table. Add a browser check that names, for one diagram of each kind, which variable paints the group title and the class text. The current checks compare the 32 values and cannot see which element a key paints.

### REV-003: AC-04 was rewritten after approval, and the record says so only in the plan [MINOR]

The amendment is sound, and I reproduced both facts it rests on. An accent alone handed to Mermaid as text draws correctly even as `color-mix()` or `oklch()`, because Mermaid copies the border into CSS and the browser computes it. Mermaid reads `hsl()` and named colors. So the approved AC-04 could not fail, and its negative control was false. The new AC-04 keeps the three original values in `scripts/test-portal.sh`, adds the node fill and `oklch()`, and says correctly what a text-handing script does.

Three things fall short:
- The diff of `requirements.md:76` rewrites the whole criterion, its Given and Then clauses included, not only its last sentence.
- `requirements.md` is an approved point-in-time record, yet it carries no note of the change. The only disclosure is the M02 evidence line of `plan.md`, and no confirmation by the owner is recorded.
- The checkbox of M02.VAL02 (`plan.md:106`) says more than the recorded run showed. By the evidence, the computed-text mutation failed earlier, at the comparison of the default site, so "as computed: `hsl()` and the named colors pass" was not observed. The text-as-written run stopped at `color-mix()`, so the failure of `oklch()` that AC-04 now asserts never ran. I ran both cases by hand, and they behave as the criterion says (AC-04 above).

Remedy: have the owner confirm the amended AC-04 on the pull request. Add a dated note to the header of `requirements.md` that names the correction and its reason. Make the evidence of M02.VAL02 say what each mutation actually showed.

### REV-004: The static test does not hold the set of Mermaid keys [MINOR]

`TestDiagramsTakeEveryColorFromTheTheme` (`internal/templates/portal_test.go:65-117`) checks that every variable the table names is declared, and that every declared diagram variable is read. It does not check which keys the table gives. With the line `lineColor: '--diagram-edge',` deleted, the test and `make ci-fast` passed, because `--diagram-edge` is still read through `signalColor`. Mermaid then derives `lineColor` itself, a color no variable of the theme reaches, which is what FR-01 rules out.

Only the comparison of 32 values at `scripts/test-portal.sh:399` catches this, and `.github/workflows/ci.yml` runs no browser script.

Remedy: list the 32 keys in the Go test and fail on a missing or extra one. A key name is not a color, so this does not conflict with NFR-01.

### REV-005: Every color passes through canvas readback, which some browsers alter [SUGGESTION]

`channels()` (`mermaid.js:68-75`) reads each color back from one canvas pixel, the default palette included. Browsers with anti-fingerprinting protection (Firefox with `privacy.resistFingerprinting`, Tor Browser, Mullvad Browser, LibreWolf) block or randomize `getImageData`, and Brave and Safari add noise to it. Under blocking, the 32 keys would collapse to one color, where `main` drew a fixed palette. I could not reproduce this here, because no Firefox is installed. The reasoning comes from how those browsers document their protection.

Possible remedy: when `getComputedStyle` returns `rgb()` or `rgba()`, which Mermaid reads, hand that text over, and keep the pixel for `color()` and `oklch()`. The default palette and the hex, `hsl()` and named notations would then not depend on the canvas. The exact comparison of the default site would need to accept `rgb()` text.

### REV-006: The "Shipped value" column of the page is not checked [SUGGESTION]

`TestDocsNameEveryDiagramVariable` (`internal/contract/docs_diagram_test.go`) compares names only. Writing `#ffffff` for `--diagram-edge` in the page's table passed it. Today every value in the column matches `theme.css`. The test could compare the third column with the declaration, as it already compares the first.

### REV-007: A stray blank line in `scripts/test-portal.sh` [SUGGESTION]

The diff adds a second blank line after `clean_console` at `scripts/test-portal.sh:406-407`.

## 5. Recommended Next Steps

1. Fix REV-001 and REV-002 on this branch. Add a browser check that would have caught each, and confirm that it fails before the fix.
2. Settle REV-003 with the owner: confirm the amended AC-04 and note the correction in `requirements.md`. Then align the M02.VAL02 evidence.
3. Pin the 32 keys in the Go test (REV-004). REV-005 to REV-007 are optional.
4. Rerun `make ci-fast` and `make test-portal` on the fixed revision. If REV-002 changes a shipped color, also rerun the AC-02 comparison, then request a re-evaluation.
5. Later phases stay open: `Fast CI Gate (PR)` on the merged head, release notes that say diagrams now follow `--accent`, and a diagram read on the published site.
