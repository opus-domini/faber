<!-- faber:execution v8 en -->
# Execution — serve spec interface

- **Plan** [plan.md](plan.md)
- **Requirements** [requirements.md](requirements.md)

<!-- faber:baseline
     plan.md sha256:6a689355d61bd6d1ae56e215429219d58c08ecc50c0c197a2b445f2ea04cc4b7
     requirements.md sha256:d4998c67d5c94185b4d4486ee59076efed7526bb0c458c7c5b75caeed8d74ae0 -->

## 1. Progress

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: The server, the API, the facts and the end of the snapshot | 16 of 16 | — |
| M02: The toolchain, the supply chain and the release | 9 of 9 | — |
| M03: The list of specs | 6 of 6 | — |
| M04: One spec: the frame, the states, the Overview, Read and Sources | 15 of 15 | — |
| M05: The Plan at every width | 9 of 9 | — |
| M06: The Trace, the Evidence and the Review at every width | 9 of 9 | — |
| M07: The interface as a whole | 10 of 10 | — |
| M08: The living documentation | 3 of 3 | — |
| FINAL: Final Validation | 4 of 4 | — |

### M01: The server, the API, the facts and the end of the snapshot

- [x] M01.TASK01: Expose inspection results and missing spec errors to the server. · [EV-001](#ev-001)
- [x] M01.TASK02: Render Markdown and serve inspection results from the UI package. · [EV-001](#ev-001)
- [x] M01.TASK03: Embed the browser bundle and provide a clear missing-build error. · [EV-001](#ev-001)
- [x] M01.TASK04: Add the local UI command and its options. · [EV-001](#ev-001)
- [x] M01.TASK05: Cover server lifecycle, confinement, policy and record rendering. · [EV-001](#ev-001)
- [x] M01.TASK06: Record the architecture of the loopback interface in ADR 0012. · [EV-001](#ev-001)
- [x] M01.TASK07: Align the preview skill and commands with the new interface. · [EV-001](#ev-001)
- [x] M01.VAL01 (AC-01): Verify that serving lasts until the command is interrupted. · [EV-001](#ev-001)
- [x] M01.VAL02 (AC-02): `scripts/go-test-nonempty.sh TestUIRefusesBeforeListening -count=1 -run '^TestUIRefusesBeforeListening$' ./internal/cli` passes. · [EV-001](#ev-001)
- [x] M01.VAL03 (AC-03): Enforce loopback hosts, safe origins and read-only methods. · [EV-001](#ev-001)
- [x] M01.VAL04 (AC-04): Prove that serving a project leaves it unchanged. · [EV-001](#ev-001)
- [x] M01.VAL05 (AC-05): Verify the error from a binary built without the interface. · [EV-001](#ev-001)
- [x] M01.VAL06 (AC-06): `bin/faber preview render x` exits 64 as an unknown command. · [EV-001](#ev-001)
- [x] M01.VAL07 (AC-07): Compare every API response with the CLI inspection. · [EV-001](#ev-001)
- [x] M01.VAL08 (AC-09, AC-10): Check the response policy and the rendered markup. · [EV-001](#ev-001)
- [x] M01.CLOSE01: Pass the fast checks and the upgrade suite. · [EV-001](#ev-001)

### M02: The toolchain, the supply chain and the release

- [x] M02.TASK01: Create the web package with pinned dependencies and a lockfile. · [EV-002](#ev-002)
- [x] M02.TASK02: Integrate the web package into the build and verification targets. · [EV-002](#ev-002)
- [x] M02.TASK03: Add Node and web dependencies to the version inventory. · [EV-002](#ev-002)
- [x] M02.TASK04: Set up the pinned Node runtime in CI. · [EV-002](#ev-002)
- [x] M02.VAL01 (AC-28, AC-01): In a clean worktree of the branch with the pinned Go and Node, `make build` builds the interface and then `bin/faber`. · [EV-002](#ev-002)
- [x] M02.VAL02 (AC-29): Check the web package and generated API types for drift. · [EV-002](#ev-002)
- [x] M02.VAL03 (AC-30): `go test ./internal/versions` passes. · [EV-004](#ev-004)
- [x] M02.VAL04 (AC-31): Measure binary growth against the agreed limit. · [EV-002](#ev-002)
- [x] M02.CLOSE01: Verify the full build, web checks and upgrade path. · [EV-004](#ev-004)

### M03: The list of specs

- [x] M03.TASK01: Build the list of specs (FR-09), Theme and the language of the labels, with their unit tests. · [EV-005](#ev-005)
- [x] M03.TASK02: Create the browser harness and its first navigation checks. · [EV-005](#ev-005)
- [x] M03.TASK03: Measure the time of `/api/specs` on a synthetic project of 200 specs, and record it. · [EV-005](#ev-005)
- [x] M03.VAL01 (AC-11): Verify ordering, filtering and progress in the spec list. · [EV-005](#ev-005)
- [x] M03.VAL02 (AC-10): Check that the browser stays inside the local content policy. · [EV-005](#ev-005)
- [x] M03.CLOSE01: `make ci-fast` and `make test-ui` exit 0 after the last edit, `git diff --check` is clean, and the evidence is recorded. · [EV-005](#ev-005)

### M04: One spec: the frame, the states, the Overview, Read and Sources

- [x] M04.TASK01: Validate spec routes and query selections. · [EV-006](#ev-006)
- [x] M04.TASK02: Define state indicators and test contrast in both themes. · [EV-006](#ev-006)
- [x] M04.TASK03: Build the shared frame, overview, reader and source inspector. · [EV-006](#ev-006)
- [x] M04.TASK04: Translate the first views into Brazilian Portuguese. · [EV-006](#ev-006)
- [x] M04.VAL01 (AC-12): Confirm that the top of each view leaves room for content. · [EV-006](#ev-006)
- [x] M04.VAL02 (AC-13): Check the overview against a completed real plan. · [EV-006](#ev-006)
- [x] M04.VAL03 (AC-14): Distinguish the latest completed evaluation from a pending draft. · [EV-006](#ev-006)
- [x] M04.VAL04 (AC-15): Preserve selections through reload and browser history. · [EV-006](#ev-006)
- [x] M04.VAL05 (AC-16): Check the reading outline, source text and diagnostic links. · [EV-006](#ev-006)
- [x] M04.VAL06 (AC-23): Verify which views are unavailable for incomplete records. · [EV-006](#ev-006)
- [x] M04.VAL07 (AC-25, AC-26): Check source information and labels in both languages and themes. · [EV-006](#ev-006)
- [x] M04.VAL08 (AC-09): Render hostile document content without executing it. · [EV-006](#ev-006)
- [x] M04.VAL09 (AC-21): The unit test of contrast passes, with 4.5 or more for every ink and 3 or more for the ring of the focus. · [EV-006](#ev-006)
- [x] M04.VAL10 (AC-33): Keep the last successful reading during an outage and recover. · [EV-006](#ev-006)
- [x] M04.CLOSE01: `make ci-fast` and `make test-ui` exit 0 after the last edit, `git diff --check` is clean, and the evidence is recorded. · [EV-006](#ev-006)

### M05: The Plan at every width

- [x] M05.TASK01: Lay out the milestone list and item details on desktop. · [EV-007](#ev-007)
- [x] M05.TASK02: Build the grouped checklist and filtering controls. · [EV-007](#ev-007)
- [x] M05.TASK03: Give small screens a separate item view with return navigation. · [EV-007](#ev-007)
- [x] M05.TASK04: Test filtering and closure dependencies. · [EV-007](#ev-007)
- [x] M05.VAL01 (AC-17): Navigate and filter a plan with nineteen milestones. · [EV-007](#ev-007)
- [x] M05.VAL02 (AC-24): Keep item selection and focus on narrow screens. · [EV-007](#ev-007)
- [x] M05.VAL03 (AC-08): Refresh the current item when its mark changes on disk. · [EV-007](#ev-007)
- [x] M05.VAL04 (AC-12): Check the space available for plan content on desktop. · [EV-007](#ev-007)
- [x] M05.CLOSE01: `make ci-fast` and `make test-ui` exit 0 after the last edit, `git diff --check` is clean, and the evidence is recorded. · [EV-007](#ev-007)

### M06: The Trace, the Evidence and the Review at every width

- [x] M06.TASK01: Build the criterion trace and its validation branches. · [EV-008](#ev-008)
- [x] M06.TASK02: Build the evidence log, filters and entry detail. · [EV-008](#ev-008)
- [x] M06.TASK03: Build review navigation, findings and criterion results. · [EV-008](#ev-008)
- [x] M06.TASK04: Preserve selection between lists and details on small screens. · [EV-008](#ev-008)
- [x] M06.VAL01 (AC-18): Follow both validation branches for a shared criterion. · [EV-008](#ev-008)
- [x] M06.VAL02 (AC-19): Verify evidence filter counts, intersection and reset. · [EV-008](#ev-008)
- [x] M06.VAL03 (AC-20): Check finding density and earlier evaluation results. · [EV-008](#ev-008)
- [x] M06.VAL04 (AC-24, AC-12): Check the three new views and their detail screens on phones. · [EV-008](#ev-008)
- [x] M06.CLOSE01: `make ci-fast` and `make test-ui` exit 0 after the last edit, `git diff --check` is clean, and the evidence is recorded. · [EV-008](#ev-008)

### M07: The interface as a whole

- [x] M07.TASK01: Exercise all six views across themes, screen sizes and keyboard paths. · [EV-009](#ev-009)
- [x] M07.TASK02: Translate every label into Brazilian Portuguese and remove unused code. · [EV-009](#ev-009)
- [x] M07.VAL01 (AC-21): Distinguish each state even when colors are removed. · [EV-009](#ev-009)
- [x] M07.VAL02 (AC-22): Keep selections consistent and distinguish the active tab. · [EV-009](#ev-009)
- [x] M07.VAL03 (AC-27): Keep keyboard focus visible at desktop and phone sizes. · [EV-009](#ev-009)
- [x] M07.VAL04 (AC-24, AC-26, AC-12): Check the six views across widths and languages. · [EV-009](#ev-009)
- [x] M07.VAL05 (AC-10): Catch a style that violates the browser policy. · [EV-009](#ev-009)
- [x] M07.VAL06 (AC-31): The size of `bin/faber` is measured again against 11,911,328 bytes, and stays within 2,000,000 more. · [EV-009](#ev-009)
- [x] M07.VAL07 (AC-32): Verify a failing negative control for each interface criterion. · [EV-009](#ev-009)
- [x] M07.CLOSE01: `make ci-fast` and `make test-ui` exit 0 after the last edit, `git diff --check` is clean, and the evidence is recorded. · [EV-009](#ev-009)

### M08: The living documentation

- [x] M08.TASK01: Document the UI command, build, release and architecture. · [EV-010](#ev-010)
- [x] M08.VAL01 (AC-06): Remove obsolete snapshot instructions and validate the updated links. · [EV-010](#ev-010)
- [x] M08.CLOSE01: Pass the fast checks, browser suite and upgrade tests. · [EV-010](#ev-010)

### FINAL: Final Validation

#### Local

- [x] FINAL01: Verify the final branch against every criterion. · [EV-014](#ev-014)

#### CI

- [x] FINAL02: Confirm the pull request checks and the authorized ruleset change. · [EV-014](#ev-014)

#### Review

- [x] FINAL03: Verify the independent review and post-merge documentation. · [EV-014](#ev-014)

#### Release

- [x] FINAL04: The notes of release 0.4.3 describe the interface before that release is merged, with the owner's word. · [EV-014](#ev-014)

## 2. Evidence

### EV-001

**`faber ui` serves the read-only API, and twelve mutations of the server fail their tests**

- **Recorded** 2026-12-15 on working-diff
- **Done** M01.TASK01–TASK07
- **Passed** M01.VAL01–VAL08, M01.CLOSE01

go test ./internal/spec: TestReviewKeepsEachDecision, TestPurposeIsTheFirstParagraphOfTheSummary, TestFindingEndsBeforeTheNextHeading, TestSummarizeCountsAndTheLatestEvaluation and TestNoSpecIsNotABrokenProject pass; six mutations of internal/spec (the claim condition of a finding end, a heading of any level, a quoted purpose, the first evaluation as the latest, a plan counted when not valid, the purpose guard) each failed its test. scripts/go-test-nonempty.sh passed 1 test each for the three TestUI\* tests, TestEmbeddedPreview, TestShippedSkillOperations and TestAdvertisedOperations in ./internal/cli, the fifteen server, API and render tests plus TestAPIServesConcurrentReaders under -race in ./internal/ui, and TestHarnessPortableText and TestOwnManagedFilesAreTheShippedOnes in ./internal/contract. FuzzAPIRequest ran 30 s, 4.7 million executions, no failure; its allowed statuses were measured by widening the set one at a time (206 and 416 for a range, 307 for a path the mux cleans, 400 for the target \*), and TASK05 now names that set.

Twelve mutations, each restored and compared with cmp, failed their test: cancellation ignored (the server did not stop), a Listen before the resolution (an unknown spec named the taken port), the host check off (IPv6 loopback answered 200), the listener on 0.0.0.0 (printed http://[::\]:port/), navigation reaching /api/, a write with its error ignored and a write that needs to succeed (serving changed the project), the shipped skill naming faber preview render again, the list in discovery order, script-src with unsafe-inline, the default table alignment (a style attribute) and links rendered (an \<a> tag).

Two weak spots found by them were fixed first: the printed address comes from the listener, and the no-write test also compares a writable tree.

Lab: a binary with a one-page bundle served a committed copy of the fixture, every answer 200, git status --porcelain empty, exit 0 on SIGTERM; for 2026-12/14-latest-stable-versions the API agrees with faber status --json on the state, digest, 21 criteria and 52 + 5 items of each record and gives the purpose at line 9. A binary built by go build from a copy of the files Git would commit refused faber ui with both ways to get the interface, exit 1, and faber status listed 10 specs. bin/faber preview render x exited 64.

make ci-fast exited 0 (coverage 92.6%, self-check 6 passed), make test-upgrade exited 0 and compares the updated faber-preview skill with the shipped one, git diff --check is clean, and bin/faber adr check 0012 reports recognized.

### EV-002

**The embedded web bundle builds, serves and passes its checks**

- **Recorded** 2026-12-15 on working-diff
- **Done** M02.TASK01–TASK04
- **Passed** M02.VAL01–VAL04, M02.CLOSE01

Go 1.27.5, Node 26.15.0.

make ci-fast exit 0 after the last edit (Go coverage 92.5%; web-check: vp check on 18 files, 22 tests, coverage 92/90/90.9/91.66 against 80).

VAL01 in a clean worktree holding the exact tree (../.worktrees/faber/m02-clean): make build ran npm ci --ignore-scripts then vp build then go build; bin/faber ui --port 0 answered 200 for / (equal to the built index.html), /theme.js (text/javascript) and /favicon.svg (image/svg+xml), all no-cache; git status --porcelain was the same before and after; go list ./... gave 17 packages, none under web/; after make clean, dist/.gitkeep stayed and go build ./... passed; make web-dev on 5173 answered 200 for /api/project from bin/faber ui --port 3100; npm ls shows every plugin on vite@npm:@voidzero-dev/vite-plus-core@8.4.2000 and vitest 5.1.2.

VAL02: TestAPIContract passes; a type error in routes/index.tsx, a failing assertion in app.test.tsx, labels.ts out of format and statements raised to 95 each made make web-check exit 2 and name the file (.work/tmp/m02-web-mutations.log); Project.name renamed to title made TestAPIContract fail, -update rewrote api.gen.ts, then vp check failed with TS2339 at src/routes/\_\_root.tsx:20 (.work/tmp/m02-rename.log).

VAL03: go test ./internal/versions passes (Node index recorded with v27.0.0-alpha.0.3.0 at its top gives 26.15.0, a security release counts at once); react written ^19.3.1 made make ci-fast fail naming web/package.json:8 react; the vitest override at 5.1.1 failed naming vitest follows vite-plus; the row of react removed failed naming web/package.json:8 19.3.1; scheduler resolved from another host failed naming scheduler@0.28.0; make versions-check exit 0: Node and the 17 rows of web/package.json, three following vite-plus 1.10.0, 9 packages carried in the bundle, 53 current, 0 advisories.

VAL04: bin/faber 12,247,200 bytes against 11,911,328 for git archive 164d559 built with make build, +335,872. CLOSE01: make release-check exit 0; make release-snapshot exit 0 wrote four archive SBOMs and faber-0.4.3-snapshot-interface.sbom.json, all five in the checksums, the interface one names react and 18 other packages and no development one (it names @types/react and csstype, marked devOptional); the snapshot binary serves / with 200; a build with -tags release fails without dist/app/index.html; make test-ui exit 0, and a wrong sheet, a wrong brand, another project and an inline style each failed it (.work/tmp/m02-ui-mutations.log); make test-upgrade exit 0; git diff --check clean.

### EV-003

**The bundle's package count was wrong: `make versions-check` lists 11, not 9**

- **Recorded** 2026-12-15 on working-diff
- **Reopened** M02.VAL03: The previous line miscounts the packages carried in the bundle: make versions-check lists 11, not 9. M02.CLOSE01 reopens with it.
- **Also reopened** M02.CLOSE01

### EV-004

**The version check passes with 11 packages carried in the bundle**

- **Recorded** 2026-12-15 on working-diff
- **Repairs** [EV-003](#ev-003)
- **Passed** M02.VAL03, M02.CLOSE01

make versions-check exit 0 (.work/tmp/m02-versions-check.log): Node and the 17 rows of web/package.json, three following vite-plus 1.10.0, 11 packages carried in the bundle (@tanstack/history, query-core, react-store, router-core, store, cookie-es, isbot, scheduler, seroval, seroval-plugins, use-sync-external-store), 53 current, 0 advisories.

The four mutations and the checks of CLOSE01 in the line before the previous one stand: no file changed since.

### EV-005

**The spec list and theme work in the browser under the policy of the server**

- **Recorded** 2026-12-15 on working-diff
- **Done** M03.TASK01–TASK03
- **Passed** M03.VAL01, M03.VAL02, M03.CLOSE01

make ci-fast exit 0 (Go coverage 92.5%; web: 69 tests, coverage 95.48/89.1/92.59/95.38); make test-ui exit 0, 5 checks (served, list, filter, empty_project, theme) with the policy asserted after each: nothing refused, every resource from the origin of the page, no error; no faber server left listening after a full run or a refused CHECK name.

The list reads the specs newest first as the server gives them, with 9 of 12 and an amber CHANGES_REQUESTED, no count for requirements alone, unrecognized and no zero for the legacy spec; Theme keeps Dark after a reload; labels in en and pt-BR (labels.test.ts: same keys, every Portuguese label translated). Mutations, each run with CHECK and restored byte for byte (.work/tmp/m03-mutations\*.log): the list reversed failed list (newest first); CHANGES_REQUESTED grey failed list (amber); a count without a recognized plan failed list (no count); the filter reading the ID alone failed filter (matching row); the brand without the filter failed filter (filter as it was); the empty project without faber spec new failed empty_project; Theme not stored failed theme (kept after a reload); an image of example.com in the list and a \<style> element in the shell each failed served with The policy refused part of the page.

TASK03: /api/specs on 200 synthetic specs (112,503 bytes) answers in 0.040 s median over 11 readings (min 0.037, max 0.042), one spec in 0.007 s (.work/tmp/m03-measure.log). git diff --check clean.

### EV-006

**Overview and reading views of a spec pass 15 browser checks**

- **Recorded** 2026-12-15 on working-diff
- **Done** M04.TASK01–TASK04
- **Passed** M04.VAL01–VAL10, M04.CLOSE01

make ci-fast exit 0 (Go coverage 92.5%; web: 110 tests, coverage 95.35/87.54/94.38/95.1, with the unit tests of contrast, of one spec through the router, of the queries, of the facts and of the plural labels); make test-ui exit 0, 15 checks with the policy asserted after each (served, list, filter, empty_project, theme, start, overview, standing, addresses, read_record, locks, sources, language, hostile, outage).

The suite reads a project in en with five synthetic specs (the busy spec with a title of two lines on a phone, requirements alone, a plan without its marker beside a recognized review, a hostile record with an aligned table, no recognized record) and one in pt-BR.

Each validation failed under its mutation, restored byte for byte (.work/tmp/m04-mutations.log): VAL01, 40 px above the tabs, the start at 206 px, more than 180; VAL02, focus not restored, Back returns without the focus on line-indicator-criteria; VAL03, the latest evaluation taken from the first in Summarize, TestSummarizeCountsAndTheLatestEvaluation and the standing check fail; VAL04, choices that replace the entry, Back does not undo the choice; VAL05, the source without its line ends, not the file; VAL06, the Trace not locked by the plan, facts.test and the locks check fail; VAL07, a pt-BR label removed fails tsc with TS2741, a title written in English fails the language check on pt-BR, Sources without the digest fails; VAL08, raw HTML left to goldmark, the three texts are not on the page; VAL09, the light amber ink at #c98a2b, amber-ink on amber-ground in light 2.58; VAL10, a failed reading sent to the list, no notice in the view.

In the lab (.work/tmp/ui-lab): the view starts at 166 px at 1366 x 768 and at 87 px at 360 x 640 with a title of two lines; the Overview of 2026-12/14-latest-stable-versions shows the purpose at requirements.md L9, 21 criteria, seven milestones with their counts and reopenings, the final checks 5 of 5 apart, three records, three evaluations with their own verdict and revision (f0254f2, 4a1663d, 69872f5) and the entries of lines 275, 273, 271 and 269; the requirements of 2026-12/15-visualize-engineering-records show ten sections in the outline. git diff --check clean.

### EV-007

**The Plan view and its checklist pass 19 browser checks**

- **Recorded** 2026-12-15 on working-diff
- **Done** M05.TASK01–TASK04
- **Passed** M05.VAL01–VAL04, M05.CLOSE01

make ci-fast exit 0 (Go coverage 92.5%; web: 138 tests, coverage 95.77/87.7/95/95.63, with the unit tests of the checklist (state, waiting of a closure check, filter, groups, entries, latest result, place), of code spans and of the Plan through the router); make test-ui exit 0, 19 checks with the policy asserted after each (the 15 of M04, then dense, phone_item, read_again, plan_start), the language check on two items of the Plan in en and pt-BR.

The suite adds a dense plan of 19 milestones whose M07 has 9 tasks, 6 validations and 4 closure checks, with a review.

Each validation failed under its mutation, restored byte for byte (.work/tmp/m05-mutations.log, .work/tmp/m05-mutations-filter.log): VAL01, the detail not sticky, the detail of M07.CLOSE04 leaves the screen; the reopening clamped, the check at 1366 x 768 fails; the toggle of an entry by its count of characters, the unit test of the toggle fails; VAL02, Next adding an entry, Back does not return to the list; Previous and Next outside the filter, the place 1 is not said; Next alone outside the filter, Next does not skip M07.TASK06; VAL03, the control reading only the list, the row does not show the mark; the focus listener removed, the focus does not read again; VAL04, the detail under the checklist, the checklist and the detail are not on the screen; TASK04, a closure check that never waits, checklist.test fails; a code span keeping its spaces, inline.test fails.

In the lab (.work/tmp/m05-lab-val03.json): at 1366 x 768 and 1117 x 1279, with the page not scrolled, M05.VAL03 of 2026-12/14-latest-stable-versions shows its mark, AC-08 with PASS at 69872f5, its entries of lines 251, 263 and 265 in order on the screen and the reopening whole; one action opens /trace?ac=AC-08. git diff --check clean.

### EV-008

**Trace, Evidence and Review views pass, with unformed entries kept whole**

- **Recorded** 2026-12-15 on working-diff
- **Done** M06.TASK01–TASK04
- **Passed** M06.VAL01–VAL04, M06.CLOSE01

make ci-fast exit 0 (Go coverage 92.6%; web: 170 tests, coverage 96.38/89.98/95.17/96.23, with the unit tests of the chain, of the two filters with their faceted counts, of the two groups of findings and of the three views through the router); make test-ui exit 0, 24 checks in 44 s with the policy asserted after each (the 19 of M05, then trace_chain, evidence_filters, review_groups, views_on_a_phone, views_start), and the language check on the three views in en and pt-BR.

Drift from the plan: FR-18 keeps an entry outside the form that faber plan record writes, so internal/spec now keeps it whole under no action, phase or revision; and AC-20 counts five open and fourteen resolved, so the Review groups the findings as open and resolved, a PARTIAL or OPEN decision staying with its open finding, and the Overview counts resolutions too.

The suite adds 2026-12/10-evening-waitlist after the shapes of the two real specs.

Lab at 1440 × 900: AC-08 of 2026-12/14-latest-stable-versions shows M04.VAL03 and M05.VAL03, the reopening on M05.VAL03 alone, its entries 251, 263 and 265 each with its action, line and phase, PASS with CHANGES_REQUESTED at f0254f2 in the step of the reviews, no element joining a result to an entry, and the keyboard going criterion, validations, entries, results; 2026-12/15-visualize-engineering-records shows the 16 findings of evaluation 3 in rows of 44 px, 5 open and 14 resolved at evaluation 4, AC-13: FAIL with its explanation whole, Show the 22 that pass, and the passage of REV-024 as the record wrote it.

Each validation failed under its mutation, restored byte for byte (.work/tmp/m06-mutations.log, .work/tmp/m06-mutations-first.log): VAL01, the results drawn inside the entries and a result the keyboard reaches first; VAL02, the entry outside the form left out of the counts, the phase ignored once an action is chosen, and an item opening the wrong milestone; VAL03, rows of two lines, every decision counted as resolved, the explanation cut to one line, and the passes shown before they are asked for; VAL04, the table kept beside an entry on a phone, the other findings kept beside the open one, and the Review starting 326 px down. git diff --check clean.

### EV-009

**Every state, keyboard path and narrow screens pass after interface defects were fixed**

- **Recorded** 2026-12-15 on working-diff
- **Done** M07.TASK01, M07.TASK02
- **Passed** M07.VAL01–VAL07, M07.CLOSE01

make ci-fast exit 0 (Go coverage 92.6%; web: 177 tests, coverage 96.51/90.01/95.48/96.35); make test-ui exit 0, 29 checks with the policy asserted after each and now on every page a check leaves too: the 24 of M06, with views_on_a_phone renamed detail_screens and widened to the Plan and to 720 x 900 with the focus on the way back after each choice, then every_state_marks, one_selection, keyboard_path, six_views and still.

The suite adds 2026-12/09-every-state, whose plan and review use every state of FR-20.

TASK01 found and fixed: the Overview tab stayed current under every view (now exact); the milestones opened past the right edge at 360 px (now an anchored area that stays on the screen and scrolls); the ring of the focus was cut at the edges of the two bars (now drawn inside them) and a control reached by Tab could sit under the bar of the views (scroll padding); a recognized record said its state by its icon alone (now in words for a screen reader); the line of a result measured 21 px wide; the list marks the spec the reader comes back from.

TASK02: every label has its pt-BR (labels.test: same keys, each translated); removed the label chooseEvaluation, recordOf, the traceFilters constant and its type, eight exports nothing imports, and RequirePrepared with its test, unused since the snapshot left in M01 (deadcode finds nothing else outside internal/versions, whose checks run as tests by design); architecture.md cites TestCleanGuardsOnlyTheDeletion in its place.

Each validation failed under its mutation, restored byte for byte (.work/tmp/m07-mutations.log): VAL01, DEFERRED red fails every_state_marks (DEFERRED is red with circle-x) and states.test, and an item state without its word fails the reading without colors; VAL02, a stripe on the left of a chosen row and the Overview tab current under every view; VAL03, the ring taken from the links, the ring drawn outside the bars, the milestones placed as before, and each scroll padding removed; VAL04, the focus left on the list after a choice, the line of a result under 44 px, and a text written in the Trace in place of a label; VAL05, a style element put in by the Evidence fails at the next page with The policy refused part of the Evidence; NFR-09, the brand moving on its own fails still.

VAL06: bin/faber 12,394,656 bytes, 483,328 over 11,911,328, within 2,000,000.

VAL07: each of AC-08 to AC-27 names a mutation that failed its check: AC-08 M05.VAL03; AC-09 M04.VAL08; AC-10 M03.VAL02 and M07.VAL05; AC-11 M03.VAL01; AC-12 M04.VAL01, M05.VAL04 and M06.VAL04; AC-13 M04.VAL02; AC-14 M04.VAL03; AC-15 M04.VAL04; AC-16 M04.VAL05; AC-17 M05.VAL01; AC-18 M06.VAL01; AC-19 M06.VAL02; AC-20 M06.VAL03; AC-21 M04.VAL09 and M07.VAL01; AC-22 M07.VAL02; AC-23 M04.VAL06; AC-24 M05.VAL02, M06.VAL04 and M07.VAL04; AC-25 the Theme of M03 and M04.VAL07; AC-26 M04.VAL07 and M07.VAL04; AC-27 M07.VAL03. git diff --check clean.

### EV-010

**Living documentation and the shipped specs guide lead to `faber ui`**

- **Recorded** 2026-12-15 on working-diff
- **Done** M08.TASK01
- **Passed** M08.VAL01, M08.CLOSE01

The reference of the CLI gains a section faber ui (the address, the seven addresses of the views with their queries, Sources, the labels, the refusals with their exit codes 1 and 64 and their HTTP statuses 403 and 405, measured on bin/faber), drops faber preview render from the table of commands, its section and the table of JSON fields, and faber preview check defines a preview as a mockup.

The lifecycle, the skills, the manifest, the workspace and README.md lead to faber ui; the architecture gains the package internal/ui, the arrow ui to spec, a section on the interface with its flow in Mermaid, and TestAPIContract among the claims; the guide to releases gains the SBOM of the interface, the release tag, the job interface and Node for the local targets, and names Interface in a browser; the installation builds with Go, Node and Make, and says what go build and go install lack.

The shipped specs/README.md still said the skill reads an offline snapshot: it and its copy name faber ui, and bin/faber update moved its digest in .faber.json.

In the portal, the sequence of the interface, the import map and the pair of the release pipeline read at 1440 px.

VAL01: grep -rn 'preview render' over docs/, internal/templates/, .agents/, AGENTS.md, CONTRIBUTING.md, README.md and specs/README.md finds nothing outside ADR 0011 and ADR 0012 (exit 1); make docs-check exit 0 (TestDocsReferences: 44 files, 385 links, 175 anchors, 105 cited tests); TestOwnManagedFilesAreTheShippedOnes and TestHarnessPortableText pass. CLOSE01: make ci-fast exit 0 (Go coverage 92.6%, web 177 tests), make test-ui exit 0 (29 checks), make test-upgrade exit 0, git diff --check clean.

### EV-011

**Final gates pass and the review approves, with only a lost executable bit left unfixed**

- **Recorded** 2026-12-16 on 594aa17
- **Observed** FINAL (REV-001–REV-018)

Final validation: make ci-full exit 0 (Go coverage 92.6%; web 186 tests, statements 97.01%; govulncheck clean; the harness upgrades pass) and make test-ui exit 0 (29 checks) on 594aa17, the last commit that changes code; the commits after it change review.md and plan.md alone. git diff --check main..HEAD is clean and bin/faber is 12,402,848 bytes, 491,520 over main.

Six evaluations in review.md trace AC-01 to AC-33; the last, APPROVED at 594aa17, gives 32 PASS and AC-32 DEFERRED to the pull request. REV-001 to REV-018 are resolved, each with a test that fails without its fix, except REV-014: two local commits dropped the executable bit of scripts/test-ui.sh, and rewriting them would orphan the revisions that four evaluations cite. faber-docs checked docs/ and README.md against the behavior: docs/reference/cli.md now says how a page reads again and what a failed reading keeps, the section reads well on the portal at 1440 px, and make docs-check exits 0.

### EV-012

**Pull request 39 passes its CI jobs, and main now requires the browser job**

- **Recorded** 2026-12-16 on e802c6c, ci
- **Observed** FINAL

Final validation: Pull request 39, run 49721452996: `Fast CI Gate (PR)`, `Harness upgrades` and `Interface in a browser` pass, the last in the Chrome of the runner.

Its first two runs at f3acded failed the second Back of `addresses`: the router keeps the place of an entry only after it has seen the page scroll, and the key came before the next frame. 44e7ab3 makes a wait that fails say what the page showed (the focus was right and the place 0, not 40); e802c6c lets a frame pass between the scroll and the key, as a person's scroll does, and the check passes even when the choice follows that frame at once, and fails as on the runner without it. `make test-ui` passes 29 checks locally at e802c6c.

The ruleset of main now requires `Fast CI Gate (PR)` and `Interface in a browser`, and nothing else in it changed.

### EV-013

**Release 0.4.3 carries hand-rewritten notes approved by the owner**

- **Recorded** 2026-12-16 on be5e373, release
- **Observed** FINAL

Final validation: After pull request 39, the generated notes of release 0.4.3 (pull request 36) listed 65 entries, among them a command this spec removed and every fix of its review.

They were rewritten by hand in the body of the pull request, from which the release takes its notes, and in the 0.4.3 section of CHANGELOG.md: the interface of faber ui leads, faber-preview reads a spec in it, and only fixes of released behavior remain.

The owner approved them before the merge.

Release v0.4.3 (run 49787840079) carries those notes, its checksums verify with cosign against release.yml, and its archives hold THIRD_PARTY_NOTICES.

### EV-014

**Old marks of final validation transcribed**

- **Recorded** 2026-12-17 on 75cf984
- **Archived** FINAL01–FINAL04: Transcribed the checked FINAL items from the original plan. No new verification or per-item run is claimed.
