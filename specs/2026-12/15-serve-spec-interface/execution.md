<!-- faber:execution v7 en -->
# Execution — serve spec interface

- **Plan** [plan.md](plan.md)
- **Requirements** [requirements.md](requirements.md)

<!-- faber:baseline
     plan.md sha256:54fb1fc2222219629e384fd5c0a71d9b5b4938373b228f45cc585948fbe11ca5
     requirements.md sha256:d4998c67d5c94185b4d4486ee59076efed7526bb0c458c7c5b75caeed8d74ae0 -->

## M01: The server, the API, the facts and the end of the snapshot

### Tasks

- [x] [M01.TASK01](plan.md#m01-tasks) Expose inspection results and missing spec errors to the server.
- [x] [M01.TASK02](plan.md#m01-tasks) Render Markdown and serve inspection results from the UI package.
- [x] [M01.TASK03](plan.md#m01-tasks) Embed the browser bundle and provide a clear missing-build error.
- [x] [M01.TASK04](plan.md#m01-tasks) Add the local UI command and its options.
- [x] [M01.TASK05](plan.md#m01-tasks) Cover server lifecycle, confinement, policy and record rendering.
- [x] [M01.TASK06](plan.md#m01-tasks) Record the architecture of the loopback interface in ADR 0012.
- [x] [M01.TASK07](plan.md#m01-tasks) Align the preview skill and commands with the new interface.

### Validations

- [x] [M01.VAL01](plan.md#m01-validations) Verify that serving lasts until the command is interrupted. (AC-01)
- [x] [M01.VAL02](plan.md#m01-validations) `scripts/go-test-nonempty.sh TestUIRefusesBeforeListening -count=1 -run '^TestUIRefusesBeforeListening$' ./internal/cli` passes. (AC-02)
- [x] [M01.VAL03](plan.md#m01-validations) Enforce loopback hosts, safe origins and read-only methods. (AC-03)
- [x] [M01.VAL04](plan.md#m01-validations) Prove that serving a project leaves it unchanged. (AC-04)
- [x] [M01.VAL05](plan.md#m01-validations) Verify the error from a binary built without the interface. (AC-05)
- [x] [M01.VAL06](plan.md#m01-validations) `bin/faber preview render x` exits 64 as an unknown command. (AC-06)
- [x] [M01.VAL07](plan.md#m01-validations) Compare every API response with the CLI inspection. (AC-07)
- [x] [M01.VAL08](plan.md#m01-validations) Check the response policy and the rendered markup. (AC-09, AC-10)

### Closure criteria

- [x] [M01.CLOSE01](plan.md#m01-closure-criteria) Pass the fast checks and the upgrade suite.

### Evidence

#### EV-001

**Completed** `M01.TASK01`, `M01.TASK02`, `M01.TASK03`, `M01.TASK04`, `M01.TASK05`, `M01.TASK06`, `M01.TASK07`, `M01.VAL01`, `M01.VAL02`, `M01.VAL03`, `M01.VAL04`, `M01.VAL05`, `M01.VAL06`, `M01.VAL07`, `M01.VAL08`, `M01.CLOSE01`

_2026-12-15 · local · working-diff_

go test ./internal/spec: TestReviewKeepsEachDecision, TestPurposeIsTheFirstParagraphOfTheSummary, TestFindingEndsBeforeTheNextHeading, TestSummarizeCountsAndTheLatestEvaluation and TestNoSpecIsNotABrokenProject pass; six mutations of internal/spec (the claim condition of a finding end, a heading of any level, a quoted purpose, the first evaluation as the latest, a plan counted when not valid, the purpose guard) each failed its test. scripts/go-test-nonempty.sh passed 1 test each for the three TestUI&#42; tests, TestEmbeddedPreview, TestShippedSkillOperations and TestAdvertisedOperations in ./internal/cli, the fifteen server, API and render tests plus TestAPIServesConcurrentReaders under -race in ./internal/ui, and TestHarnessPortableText and TestOwnManagedFilesAreTheShippedOnes in ./internal/contract. FuzzAPIRequest ran 30 s, 4.7 million executions, no failure; its allowed statuses were measured by widening the set one at a time (206 and 416 for a range, 307 for a path the mux cleans, 400 for the target &#42;), and TASK05 now names that set.

Twelve mutations, each restored and compared with cmp, failed their test: cancellation ignored (the server did not stop), a Listen before the resolution (an unknown spec named the taken port), the host check off (IPv6 loopback answered 200), the listener on 0.0.0.0 (printed http://&#91;::&#93;:port/), navigation reaching /api/, a write with its error ignored and a write that needs to succeed (serving changed the project), the shipped skill naming faber preview render again, the list in discovery order, script-src with unsafe-inline, the default table alignment (a style attribute) and links rendered (an &lt;a&gt; tag).

Two weak spots found by them were fixed first: the printed address comes from the listener, and the no-write test also compares a writable tree.

Lab: a binary with a one-page bundle served a committed copy of the fixture, every answer 200, git status --porcelain empty, exit 0 on SIGTERM; for 2026-12/14-latest-stable-versions the API agrees with faber status --json on the state, digest, 21 criteria and 52 + 5 items of each record and gives the purpose at line 9. A binary built by go build from a copy of the files Git would commit refused faber ui with both ways to get the interface, exit 1, and faber status listed 10 specs. bin/faber preview render x exited 64.

make ci-fast exited 0 (coverage 92.6%, self-check 6 passed), make test-upgrade exited 0 and compares the updated faber-preview skill with the shipped one, git diff --check is clean, and bin/faber adr check 0012 reports recognized.

## M02: The toolchain, the supply chain and the release

### Tasks

- [x] [M02.TASK01](plan.md#m02-tasks) Create the web package with pinned dependencies and a lockfile.
- [x] [M02.TASK02](plan.md#m02-tasks) Integrate the web package into the build and verification targets.
- [x] [M02.TASK03](plan.md#m02-tasks) Add Node and web dependencies to the version inventory.
- [x] [M02.TASK04](plan.md#m02-tasks) Set up the pinned Node runtime in CI.

### Validations

- [x] [M02.VAL01](plan.md#m02-validations) In a clean worktree of the branch with the pinned Go and Node, `make build` builds the interface and then `bin/faber`. (AC-28, AC-01)
- [x] [M02.VAL02](plan.md#m02-validations) Check the web package and generated API types for drift. (AC-29)
- [x] [M02.VAL03](plan.md#m02-validations) `go test ./internal/versions` passes. (AC-30)
- [x] [M02.VAL04](plan.md#m02-validations) Measure binary growth against the agreed limit. (AC-31)

### Closure criteria

- [x] [M02.CLOSE01](plan.md#m02-closure-criteria) Verify the full build, web checks and upgrade path.

### Evidence

#### EV-002

**Completed** `M02.TASK01`, `M02.TASK02`, `M02.TASK03`, `M02.TASK04`, `M02.VAL01`, `M02.VAL02`, `M02.VAL03`, `M02.VAL04`, `M02.CLOSE01`

_2026-12-15 · local · working-diff_

Go 1.27.5, Node 26.15.0.

make ci-fast exit 0 after the last edit (Go coverage 92.5%; web-check: vp check on 18 files, 22 tests, coverage 92/90/90.9/91.66 against 80).

VAL01 in a clean worktree holding the exact tree (../.worktrees/faber/m02-clean): make build ran npm ci --ignore-scripts then vp build then go build; bin/faber ui --port 0 answered 200 for / (equal to the built index.html), /theme.js (text/javascript) and /favicon.svg (image/svg+xml), all no-cache; git status --porcelain was the same before and after; go list ./... gave 17 packages, none under web/; after make clean, dist/.gitkeep stayed and go build ./... passed; make web-dev on 5173 answered 200 for /api/project from bin/faber ui --port 3100; npm ls shows every plugin on vite@npm:@voidzero-dev/vite-plus-core@8.4.2000 and vitest 5.1.2.

VAL02: TestAPIContract passes; a type error in routes/index.tsx, a failing assertion in app.test.tsx, labels.ts out of format and statements raised to 95 each made make web-check exit 2 and name the file (.work/tmp/m02-web-mutations.log); Project.name renamed to title made TestAPIContract fail, -update rewrote api.gen.ts, then vp check failed with TS2339 at src/routes/&#95;&#95;root.tsx:20 (.work/tmp/m02-rename.log).

VAL03: go test ./internal/versions passes (Node index recorded with v27.0.0-alpha.0.3.0 at its top gives 26.15.0, a security release counts at once); react written ^19.3.1 made make ci-fast fail naming web/package.json:8 react; the vitest override at 5.1.1 failed naming vitest follows vite-plus; the row of react removed failed naming web/package.json:8 19.3.1; scheduler resolved from another host failed naming scheduler@0.28.0; make versions-check exit 0: Node and the 17 rows of web/package.json, three following vite-plus 1.10.0, 9 packages carried in the bundle, 53 current, 0 advisories.

VAL04: bin/faber 12,247,200 bytes against 11,911,328 for git archive 164d559 built with make build, +335,872. CLOSE01: make release-check exit 0; make release-snapshot exit 0 wrote four archive SBOMs and faber-0.4.3-snapshot-interface.sbom.json, all five in the checksums, the interface one names react and 18 other packages and no development one (it names @types/react and csstype, marked devOptional); the snapshot binary serves / with 200; a build with -tags release fails without dist/app/index.html; make test-ui exit 0, and a wrong sheet, a wrong brand, another project and an inline style each failed it (.work/tmp/m02-ui-mutations.log); make test-upgrade exit 0; git diff --check clean.

#### EV-003

**Reopened** `M02.VAL03`, `M02.CLOSE01`

_2026-12-15 · local · working-diff_

The previous line miscounts the packages carried in the bundle: make versions-check lists 11, not 9. M02.CLOSE01 reopens with it.

#### EV-004

**Completed** `M02.VAL03`, `M02.CLOSE01`

_2026-12-15 · local · working-diff_

make versions-check exit 0 (.work/tmp/m02-versions-check.log): Node and the 17 rows of web/package.json, three following vite-plus 1.10.0, 11 packages carried in the bundle (@tanstack/history, query-core, react-store, router-core, store, cookie-es, isbot, scheduler, seroval, seroval-plugins, use-sync-external-store), 53 current, 0 advisories.

The four mutations and the checks of CLOSE01 in the line before the previous one stand: no file changed since.

## M03: The list of specs

### Tasks

- [x] [M03.TASK01](plan.md#m03-tasks) Build the list of specs (FR-09), Theme and the language of the labels, with their unit tests.
- [x] [M03.TASK02](plan.md#m03-tasks) Create the browser harness and its first navigation checks.
- [x] [M03.TASK03](plan.md#m03-tasks) Measure the time of `/api/specs` on a synthetic project of 200 specs, and record it.

### Validations

- [x] [M03.VAL01](plan.md#m03-validations) Verify ordering, filtering and progress in the spec list. (AC-11)
- [x] [M03.VAL02](plan.md#m03-validations) Check that the browser stays inside the local content policy. (AC-10)

### Closure criteria

- [x] [M03.CLOSE01](plan.md#m03-closure-criteria) `make ci-fast` and `make test-ui` exit 0 after the last edit, `git diff --check` is clean, and the evidence is recorded.

### Evidence

#### EV-005

**Completed** `M03.TASK01`, `M03.TASK02`, `M03.TASK03`, `M03.VAL01`, `M03.VAL02`, `M03.CLOSE01`

_2026-12-15 · local · working-diff_

make ci-fast exit 0 (Go coverage 92.5%; web: 69 tests, coverage 95.48/89.1/92.59/95.38); make test-ui exit 0, 5 checks (served, list, filter, empty_project, theme) with the policy asserted after each: nothing refused, every resource from the origin of the page, no error; no faber server left listening after a full run or a refused CHECK name.

The list reads the specs newest first as the server gives them, with 9 of 12 and an amber CHANGES_REQUESTED, no count for requirements alone, unrecognized and no zero for the legacy spec; Theme keeps Dark after a reload; labels in en and pt-BR (labels.test.ts: same keys, every Portuguese label translated). Mutations, each run with CHECK and restored byte for byte (.work/tmp/m03-mutations&#42;.log): the list reversed failed list (newest first); CHANGES_REQUESTED grey failed list (amber); a count without a recognized plan failed list (no count); the filter reading the ID alone failed filter (matching row); the brand without the filter failed filter (filter as it was); the empty project without faber spec new failed empty_project; Theme not stored failed theme (kept after a reload); an image of example.com in the list and a &lt;style&gt; element in the shell each failed served with The policy refused part of the page.

TASK03: /api/specs on 200 synthetic specs (112,503 bytes) answers in 0.040 s median over 11 readings (min 0.037, max 0.042), one spec in 0.007 s (.work/tmp/m03-measure.log). git diff --check clean.

## M04: One spec: the frame, the states, the Overview, Read and Sources

### Tasks

- [x] [M04.TASK01](plan.md#m04-tasks) Validate spec routes and query selections.
- [x] [M04.TASK02](plan.md#m04-tasks) Define state indicators and test contrast in both themes.
- [x] [M04.TASK03](plan.md#m04-tasks) Build the shared frame, overview, reader and source inspector.
- [x] [M04.TASK04](plan.md#m04-tasks) Translate the first views into Brazilian Portuguese.

### Validations

- [x] [M04.VAL01](plan.md#m04-validations) Confirm that the top of each view leaves room for content. (AC-12)
- [x] [M04.VAL02](plan.md#m04-validations) Check the overview against a completed real plan. (AC-13)
- [x] [M04.VAL03](plan.md#m04-validations) Distinguish the latest completed evaluation from a pending draft. (AC-14)
- [x] [M04.VAL04](plan.md#m04-validations) Preserve selections through reload and browser history. (AC-15)
- [x] [M04.VAL05](plan.md#m04-validations) Check the reading outline, source text and diagnostic links. (AC-16)
- [x] [M04.VAL06](plan.md#m04-validations) Verify which views are unavailable for incomplete records. (AC-23)
- [x] [M04.VAL07](plan.md#m04-validations) Check source information and labels in both languages and themes. (AC-25, AC-26)
- [x] [M04.VAL08](plan.md#m04-validations) Render hostile document content without executing it. (AC-09)
- [x] [M04.VAL09](plan.md#m04-validations) The unit test of contrast passes, with 4.5 or more for every ink and 3 or more for the ring of the focus. (AC-21)
- [x] [M04.VAL10](plan.md#m04-validations) Keep the last successful reading during an outage and recover. (AC-33)

### Closure criteria

- [x] [M04.CLOSE01](plan.md#m04-closure-criteria) `make ci-fast` and `make test-ui` exit 0 after the last edit, `git diff --check` is clean, and the evidence is recorded.

### Evidence

#### EV-006

**Completed** `M04.TASK01`, `M04.TASK02`, `M04.TASK03`, `M04.TASK04`, `M04.VAL01`, `M04.VAL02`, `M04.VAL03`, `M04.VAL04`, `M04.VAL05`, `M04.VAL06`, `M04.VAL07`, `M04.VAL08`, `M04.VAL09`, `M04.VAL10`, `M04.CLOSE01`

_2026-12-15 · local · working-diff_

make ci-fast exit 0 (Go coverage 92.5%; web: 110 tests, coverage 95.35/87.54/94.38/95.1, with the unit tests of contrast, of one spec through the router, of the queries, of the facts and of the plural labels); make test-ui exit 0, 15 checks with the policy asserted after each (served, list, filter, empty_project, theme, start, overview, standing, addresses, read_record, locks, sources, language, hostile, outage).

The suite reads a project in en with five synthetic specs (the busy spec with a title of two lines on a phone, requirements alone, a plan without its marker beside a recognized review, a hostile record with an aligned table, no recognized record) and one in pt-BR.

Each validation failed under its mutation, restored byte for byte (.work/tmp/m04-mutations.log): VAL01, 40 px above the tabs, the start at 206 px, more than 180; VAL02, focus not restored, Back returns without the focus on line-indicator-criteria; VAL03, the latest evaluation taken from the first in Summarize, TestSummarizeCountsAndTheLatestEvaluation and the standing check fail; VAL04, choices that replace the entry, Back does not undo the choice; VAL05, the source without its line ends, not the file; VAL06, the Trace not locked by the plan, facts.test and the locks check fail; VAL07, a pt-BR label removed fails tsc with TS2741, a title written in English fails the language check on pt-BR, Sources without the digest fails; VAL08, raw HTML left to goldmark, the three texts are not on the page; VAL09, the light amber ink at #c98a2b, amber-ink on amber-ground in light 2.58; VAL10, a failed reading sent to the list, no notice in the view.

In the lab (.work/tmp/ui-lab): the view starts at 166 px at 1366 x 768 and at 87 px at 360 x 640 with a title of two lines; the Overview of 2026-12/14-latest-stable-versions shows the purpose at requirements.md L9, 21 criteria, seven milestones with their counts and reopenings, the final checks 5 of 5 apart, three records, three evaluations with their own verdict and revision (f0254f2, 4a1663d, 69872f5) and the entries of lines 275, 273, 271 and 269; the requirements of 2026-12/15-visualize-engineering-records show ten sections in the outline. git diff --check clean.

## M05: The Plan at every width

### Tasks

- [x] [M05.TASK01](plan.md#m05-tasks) Lay out the milestone list and item details on desktop.
- [x] [M05.TASK02](plan.md#m05-tasks) Build the grouped checklist and filtering controls.
- [x] [M05.TASK03](plan.md#m05-tasks) Give small screens a separate item view with return navigation.
- [x] [M05.TASK04](plan.md#m05-tasks) Test filtering and closure dependencies.

### Validations

- [x] [M05.VAL01](plan.md#m05-validations) Navigate and filter a plan with nineteen milestones. (AC-17)
- [x] [M05.VAL02](plan.md#m05-validations) Keep item selection and focus on narrow screens. (AC-24)
- [x] [M05.VAL03](plan.md#m05-validations) Refresh the current item when its mark changes on disk. (AC-08)
- [x] [M05.VAL04](plan.md#m05-validations) Check the space available for plan content on desktop. (AC-12)

### Closure criteria

- [x] [M05.CLOSE01](plan.md#m05-closure-criteria) `make ci-fast` and `make test-ui` exit 0 after the last edit, `git diff --check` is clean, and the evidence is recorded.

### Evidence

#### EV-007

**Completed** `M05.TASK01`, `M05.TASK02`, `M05.TASK03`, `M05.TASK04`, `M05.VAL01`, `M05.VAL02`, `M05.VAL03`, `M05.VAL04`, `M05.CLOSE01`

_2026-12-15 · local · working-diff_

make ci-fast exit 0 (Go coverage 92.5%; web: 138 tests, coverage 95.77/87.7/95/95.63, with the unit tests of the checklist (state, waiting of a closure check, filter, groups, entries, latest result, place), of code spans and of the Plan through the router); make test-ui exit 0, 19 checks with the policy asserted after each (the 15 of M04, then dense, phone_item, read_again, plan_start), the language check on two items of the Plan in en and pt-BR.

The suite adds a dense plan of 19 milestones whose M07 has 9 tasks, 6 validations and 4 closure checks, with a review.

Each validation failed under its mutation, restored byte for byte (.work/tmp/m05-mutations.log, .work/tmp/m05-mutations-filter.log): VAL01, the detail not sticky, the detail of M07.CLOSE04 leaves the screen; the reopening clamped, the check at 1366 x 768 fails; the toggle of an entry by its count of characters, the unit test of the toggle fails; VAL02, Next adding an entry, Back does not return to the list; Previous and Next outside the filter, the place 1 is not said; Next alone outside the filter, Next does not skip M07.TASK06; VAL03, the control reading only the list, the row does not show the mark; the focus listener removed, the focus does not read again; VAL04, the detail under the checklist, the checklist and the detail are not on the screen; TASK04, a closure check that never waits, checklist.test fails; a code span keeping its spaces, inline.test fails.

In the lab (.work/tmp/m05-lab-val03.json): at 1366 x 768 and 1117 x 1279, with the page not scrolled, M05.VAL03 of 2026-12/14-latest-stable-versions shows its mark, AC-08 with PASS at 69872f5, its entries of lines 251, 263 and 265 in order on the screen and the reopening whole; one action opens /trace?ac=AC-08. git diff --check clean.

## M06: The Trace, the Evidence and the Review at every width

### Tasks

- [x] [M06.TASK01](plan.md#m06-tasks) Build the criterion trace and its validation branches.
- [x] [M06.TASK02](plan.md#m06-tasks) Build the evidence log, filters and entry detail.
- [x] [M06.TASK03](plan.md#m06-tasks) Build review navigation, findings and criterion results.
- [x] [M06.TASK04](plan.md#m06-tasks) Preserve selection between lists and details on small screens.

### Validations

- [x] [M06.VAL01](plan.md#m06-validations) Follow both validation branches for a shared criterion. (AC-18)
- [x] [M06.VAL02](plan.md#m06-validations) Verify evidence filter counts, intersection and reset. (AC-19)
- [x] [M06.VAL03](plan.md#m06-validations) Check finding density and earlier evaluation results. (AC-20)
- [x] [M06.VAL04](plan.md#m06-validations) Check the three new views and their detail screens on phones. (AC-24, AC-12)

### Closure criteria

- [x] [M06.CLOSE01](plan.md#m06-closure-criteria) `make ci-fast` and `make test-ui` exit 0 after the last edit, `git diff --check` is clean, and the evidence is recorded.

### Evidence

#### EV-008

**Completed** `M06.TASK01`, `M06.TASK02`, `M06.TASK03`, `M06.TASK04`, `M06.VAL01`, `M06.VAL02`, `M06.VAL03`, `M06.VAL04`, `M06.CLOSE01`

_2026-12-15 · local · working-diff_

make ci-fast exit 0 (Go coverage 92.6%; web: 170 tests, coverage 96.38/89.98/95.17/96.23, with the unit tests of the chain, of the two filters with their faceted counts, of the two groups of findings and of the three views through the router); make test-ui exit 0, 24 checks in 44 s with the policy asserted after each (the 19 of M05, then trace_chain, evidence_filters, review_groups, views_on_a_phone, views_start), and the language check on the three views in en and pt-BR.

Drift from the plan: FR-18 keeps an entry outside the form that faber plan record writes, so internal/spec now keeps it whole under no action, phase or revision; and AC-20 counts five open and fourteen resolved, so the Review groups the findings as open and resolved, a PARTIAL or OPEN decision staying with its open finding, and the Overview counts resolutions too.

The suite adds 2026-12/10-evening-waitlist after the shapes of the two real specs.

Lab at 1440 × 900: AC-08 of 2026-12/14-latest-stable-versions shows M04.VAL03 and M05.VAL03, the reopening on M05.VAL03 alone, its entries 251, 263 and 265 each with its action, line and phase, PASS with CHANGES_REQUESTED at f0254f2 in the step of the reviews, no element joining a result to an entry, and the keyboard going criterion, validations, entries, results; 2026-12/15-visualize-engineering-records shows the 16 findings of evaluation 3 in rows of 44 px, 5 open and 14 resolved at evaluation 4, AC-13: FAIL with its explanation whole, Show the 22 that pass, and the passage of REV-024 as the record wrote it.

Each validation failed under its mutation, restored byte for byte (.work/tmp/m06-mutations.log, .work/tmp/m06-mutations-first.log): VAL01, the results drawn inside the entries and a result the keyboard reaches first; VAL02, the entry outside the form left out of the counts, the phase ignored once an action is chosen, and an item opening the wrong milestone; VAL03, rows of two lines, every decision counted as resolved, the explanation cut to one line, and the passes shown before they are asked for; VAL04, the table kept beside an entry on a phone, the other findings kept beside the open one, and the Review starting 326 px down. git diff --check clean.

## M07: The interface as a whole

### Tasks

- [x] [M07.TASK01](plan.md#m07-tasks) Exercise all six views across themes, screen sizes and keyboard paths.
- [x] [M07.TASK02](plan.md#m07-tasks) Translate every label into Brazilian Portuguese and remove unused code.

### Validations

- [x] [M07.VAL01](plan.md#m07-validations) Distinguish each state even when colors are removed. (AC-21)
- [x] [M07.VAL02](plan.md#m07-validations) Keep selections consistent and distinguish the active tab. (AC-22)
- [x] [M07.VAL03](plan.md#m07-validations) Keep keyboard focus visible at desktop and phone sizes. (AC-27)
- [x] [M07.VAL04](plan.md#m07-validations) Check the six views across widths and languages. (AC-24, AC-26, AC-12)
- [x] [M07.VAL05](plan.md#m07-validations) Catch a style that violates the browser policy. (AC-10)
- [x] [M07.VAL06](plan.md#m07-validations) The size of `bin/faber` is measured again against 11,911,328 bytes, and stays within 2,000,000 more. (AC-31)
- [x] [M07.VAL07](plan.md#m07-validations) Verify a failing negative control for each interface criterion. (AC-32)

### Closure criteria

- [x] [M07.CLOSE01](plan.md#m07-closure-criteria) `make ci-fast` and `make test-ui` exit 0 after the last edit, `git diff --check` is clean, and the evidence is recorded.

### Evidence

#### EV-009

**Completed** `M07.TASK01`, `M07.TASK02`, `M07.VAL01`, `M07.VAL02`, `M07.VAL03`, `M07.VAL04`, `M07.VAL05`, `M07.VAL06`, `M07.VAL07`, `M07.CLOSE01`

_2026-12-15 · local · working-diff_

make ci-fast exit 0 (Go coverage 92.6%; web: 177 tests, coverage 96.51/90.01/95.48/96.35); make test-ui exit 0, 29 checks with the policy asserted after each and now on every page a check leaves too: the 24 of M06, with views_on_a_phone renamed detail_screens and widened to the Plan and to 720 x 900 with the focus on the way back after each choice, then every_state_marks, one_selection, keyboard_path, six_views and still.

The suite adds 2026-12/09-every-state, whose plan and review use every state of FR-20.

TASK01 found and fixed: the Overview tab stayed current under every view (now exact); the milestones opened past the right edge at 360 px (now an anchored area that stays on the screen and scrolls); the ring of the focus was cut at the edges of the two bars (now drawn inside them) and a control reached by Tab could sit under the bar of the views (scroll padding); a recognized record said its state by its icon alone (now in words for a screen reader); the line of a result measured 21 px wide; the list marks the spec the reader comes back from.

TASK02: every label has its pt-BR (labels.test: same keys, each translated); removed the label chooseEvaluation, recordOf, the traceFilters constant and its type, eight exports nothing imports, and RequirePrepared with its test, unused since the snapshot left in M01 (deadcode finds nothing else outside internal/versions, whose checks run as tests by design); architecture.md cites TestCleanGuardsOnlyTheDeletion in its place.

Each validation failed under its mutation, restored byte for byte (.work/tmp/m07-mutations.log): VAL01, DEFERRED red fails every_state_marks (DEFERRED is red with circle-x) and states.test, and an item state without its word fails the reading without colors; VAL02, a stripe on the left of a chosen row and the Overview tab current under every view; VAL03, the ring taken from the links, the ring drawn outside the bars, the milestones placed as before, and each scroll padding removed; VAL04, the focus left on the list after a choice, the line of a result under 44 px, and a text written in the Trace in place of a label; VAL05, a style element put in by the Evidence fails at the next page with The policy refused part of the Evidence; NFR-09, the brand moving on its own fails still.

VAL06: bin/faber 12,394,656 bytes, 483,328 over 11,911,328, within 2,000,000.

VAL07: each of AC-08 to AC-27 names a mutation that failed its check: AC-08 M05.VAL03; AC-09 M04.VAL08; AC-10 M03.VAL02 and M07.VAL05; AC-11 M03.VAL01; AC-12 M04.VAL01, M05.VAL04 and M06.VAL04; AC-13 M04.VAL02; AC-14 M04.VAL03; AC-15 M04.VAL04; AC-16 M04.VAL05; AC-17 M05.VAL01; AC-18 M06.VAL01; AC-19 M06.VAL02; AC-20 M06.VAL03; AC-21 M04.VAL09 and M07.VAL01; AC-22 M07.VAL02; AC-23 M04.VAL06; AC-24 M05.VAL02, M06.VAL04 and M07.VAL04; AC-25 the Theme of M03 and M04.VAL07; AC-26 M04.VAL07 and M07.VAL04; AC-27 M07.VAL03. git diff --check clean.

## M08: The living documentation

### Tasks

- [x] [M08.TASK01](plan.md#m08-tasks) Document the UI command, build, release and architecture.

### Validations

- [x] [M08.VAL01](plan.md#m08-validations) Remove obsolete snapshot instructions and validate the updated links. (AC-06)

### Closure criteria

- [x] [M08.CLOSE01](plan.md#m08-closure-criteria) Pass the fast checks, browser suite and upgrade tests.

### Evidence

#### EV-010

**Completed** `M08.TASK01`, `M08.VAL01`, `M08.CLOSE01`

_2026-12-15 · local · working-diff_

The reference of the CLI gains a section faber ui (the address, the seven addresses of the views with their queries, Sources, the labels, the refusals with their exit codes 1 and 64 and their HTTP statuses 403 and 405, measured on bin/faber), drops faber preview render from the table of commands, its section and the table of JSON fields, and faber preview check defines a preview as a mockup.

The lifecycle, the skills, the manifest, the workspace and README.md lead to faber ui; the architecture gains the package internal/ui, the arrow ui to spec, a section on the interface with its flow in Mermaid, and TestAPIContract among the claims; the guide to releases gains the SBOM of the interface, the release tag, the job interface and Node for the local targets, and names Interface in a browser; the installation builds with Go, Node and Make, and says what go build and go install lack.

The shipped specs/README.md still said the skill reads an offline snapshot: it and its copy name faber ui, and bin/faber update moved its digest in .faber.json.

In the portal, the sequence of the interface, the import map and the pair of the release pipeline read at 1440 px.

VAL01: grep -rn 'preview render' over docs/, internal/templates/, .agents/, AGENTS.md, CONTRIBUTING.md, README.md and specs/README.md finds nothing outside ADR 0011 and ADR 0012 (exit 1); make docs-check exit 0 (TestDocsReferences: 44 files, 385 links, 175 anchors, 105 cited tests); TestOwnManagedFilesAreTheShippedOnes and TestHarnessPortableText pass. CLOSE01: make ci-fast exit 0 (Go coverage 92.6%, web 177 tests), make test-ui exit 0 (29 checks), make test-upgrade exit 0, git diff --check clean.

## FINAL: Final Integrated Validation

### Local

- [x] [FINAL01](plan.md#local) Verify the final branch against every criterion.

### CI

- [x] [FINAL02](plan.md#ci) Confirm the pull request checks and the authorized ruleset change.

### Review

- [x] [FINAL03](plan.md#review) Verify the independent review and post-merge documentation.

### Release

- [x] [FINAL04](plan.md#release) The notes of release 0.4.3 describe the interface before that release is merged, with the owner's word.

### Evidence

#### EV-011

**Observed**

_2026-12-16 · local · 594aa17_

**Findings** REV-001, REV-002, REV-003, REV-004, REV-005, REV-006, REV-007, REV-008, REV-009, REV-010, REV-011, REV-012, REV-013, REV-014, REV-015, REV-016, REV-017, REV-018

Final validation: make ci-full exit 0 (Go coverage 92.6%; web 186 tests, statements 97.01%; govulncheck clean; the harness upgrades pass) and make test-ui exit 0 (29 checks) on 594aa17, the last commit that changes code; the commits after it change review.md and plan.md alone. git diff --check main..HEAD is clean and bin/faber is 12,402,848 bytes, 491,520 over main.

Six evaluations in review.md trace AC-01 to AC-33; the last, APPROVED at 594aa17, gives 32 PASS and AC-32 DEFERRED to the pull request. REV-001 to REV-018 are resolved, each with a test that fails without its fix, except REV-014: two local commits dropped the executable bit of scripts/test-ui.sh, and rewriting them would orphan the revisions that four evaluations cite. faber-docs checked docs/ and README.md against the behavior: docs/reference/cli.md now says how a page reads again and what a failed reading keeps, the section reads well on the portal at 1440 px, and make docs-check exits 0.

#### EV-012

**Observed**

_2026-12-16 · ci · e802c6c_

Final validation: Pull request 39, run 49721452996: `Fast CI Gate (PR)`, `Harness upgrades` and `Interface in a browser` pass, the last in the Chrome of the runner.

Its first two runs at f3acded failed the second Back of `addresses`: the router keeps the place of an entry only after it has seen the page scroll, and the key came before the next frame. 44e7ab3 makes a wait that fails say what the page showed (the focus was right and the place 0, not 40); e802c6c lets a frame pass between the scroll and the key, as a person's scroll does, and the check passes even when the choice follows that frame at once, and fails as on the runner without it. `make test-ui` passes 29 checks locally at e802c6c.

The ruleset of main now requires `Fast CI Gate (PR)` and `Interface in a browser`, and nothing else in it changed.

#### EV-013

**Observed**

_2026-12-16 · release · be5e373_

Final validation: After pull request 39, the generated notes of release 0.4.3 (pull request 36) listed 65 entries, among them a command this spec removed and every fix of its review.

They were rewritten by hand in the body of the pull request, from which the release takes its notes, and in the 0.4.3 section of CHANGELOG.md: the interface of faber ui leads, faber-preview reads a spec in it, and only fixes of released behavior remain.

The owner approved them before the merge.

Release v0.4.3 (run 49787840079) carries those notes, its checksums verify with cosign against release.yml, and its archives hold THIRD_PARTY_NOTICES.

#### EV-014

**Archived** `FINAL01`, `FINAL02`, `FINAL03`, `FINAL04`

_2026-12-17 · archive · 75cf984_

Transcribed the checked FINAL items from the original plan. No new verification or per-item run is claimed.
