<!-- faber:execution v8 en -->

# Execution — visualize engineering records

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:36b26f597c3c4df23766ace9fc227eafcbf79dfc7a39bb9a10004b330b32b229
     plan.md sha256:4d2c47ad32059317f9528078591a463d1bcc81969eb26283d60435f0c8d04a22 -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Share observed records and protect disposable output | 5 of 5 | — |
| M02: Publish the snapshot of one spec | 7 of 7 | — |
| M03: Ship the workflow and document the boundary | 3 of 3 | — |
| FINAL: Final Validation | 2 of 2 | — |

### M01: Share observed records and protect disposable output

- [x] M01.TASK01: Extend the inspection with locations, results and evidence · [EV-029](#ev-029)
- [x] M01.TASK02: Share the workspace ownership check for protected temporary output · [EV-001](#ev-001)
- [x] M01.VAL01 (AC-06, AC-07, AC-09, AC-10): Test evidence attribution and incomplete records · [EV-014](#ev-014)
- [x] M01.VAL02 (AC-12): Verify workspace ownership checks and safe cleanup · [EV-001](#ev-001)
- [x] M01.CLOSE01: Review the source boundaries and run make ci-fast before recording M01 · [EV-029](#ev-029)

### M02: Publish the snapshot of one spec

- [x] M02.TASK01: Build the localized offline renderer and protected reader · [EV-030](#ev-030)
- [x] M02.TASK02: Wire the command, JSON, help, dry run and stable dated destination into internal/cli · [EV-015](#ev-015)
- [x] M02.VAL01 (AC-01, AC-02, AC-03, AC-09, AC-10, AC-12): Check CLI targets, errors, dry runs and workspace cleanup · [EV-015](#ev-015)
- [x] M02.VAL02 (AC-04, AC-11, AC-15): Verify snapshot fidelity, privacy and navigation · [EV-023](#ev-023)
- [x] M02.VAL03 (AC-05, AC-13, AC-16, AC-18, AC-19, AC-21): Exercise nineteen milestones at phone and desktop sizes · [EV-030](#ev-030)
- [x] M02.VAL04 (AC-06, AC-07, AC-08, AC-17, AC-20, AC-22, AC-23): Inspect the two real traces and their keyboard focus · [EV-015](#ev-015)
- [x] M02.CLOSE01: Validate the generated snapshot and record the results · [EV-030](#ev-030)

### M03: Ship the workflow and document the boundary

- [x] M03.TASK01: Update the shared skill, records guide and managed copies · [EV-031](#ev-031)
- [x] M03.VAL01 (AC-14): Verify the documentation, upgrade path and installed guidance · [EV-031](#ev-031)
- [x] M03.CLOSE01: Review docs, ADR catalog, working tree and checks. Record the local result · [EV-031](#ev-031)

### FINAL: Final Validation

- [x] FINAL01: Run make ci-fast and make test-preview against the final code and inspect git diff --check · [EV-033](#ev-033)
- [x] FINAL02: Recheck acceptance coverage, documentation and generated pages · [EV-033](#ev-033)

## 2. Evidence

### EV-001

**Preview facts keep the inspected plan and link only explicit batches**

- **Recorded** 2026-12-15 on an uncommitted diff
- **Done** M01.TASK01, M01.TASK02
- **Passed** M01.VAL01, M01.VAL02, M01.CLOSE01

TestPreviewFacts and TestPreparedWorkspace each passed once. A replaced plan preserved its inspected digest and text.

Only explicit batches linked across sections.

Pending reviews kept earlier results. A missing or changed marker failed, and a clean kept workspace ownership.

Restored the existing cleanup diagnostic after TestWorkPrepare caught a wording change.

make ci-fast passed with 0 lint issues and 6 repository checks. git diff --check passed.

### EV-002

**Offline preview passes at 360 and 1440 px on both real examples**

- **Recorded** 2026-12-15 on an uncommitted diff
- **Done** M02.TASK01, M02.TASK02
- **Passed** M02.VAL01–VAL04, M02.CLOSE01

TestPreviewRender and TestSnapshot passed.

make test-preview passed offline at 360 and 1440 px on a copied file, 19 milestones, 9 tasks, 6 validations, 4 closure checks, keyboard navigation, both languages, partial and ambiguous records and regeneration.

Fixed the test to reload after a new render when only the URL fragment changed.

Checked both real examples with agent-browser at 1117 × 1279 and 1366 × 768.

All seven events of M02.TASK03 fit after tightening the short desktop layout.

The selected connection stopped at the chosen branch of AC-12, L151 and L165 stayed distinct, and L165 opened in the plan.

M05.VAL03 retained L263 and focus on return.

AC-08 passed at f0254f2 with CHANGES_REQUESTED for the revision.

make ci-fast passed, 0 lint issues, coverage 92.3%, 6 repository checks. ShellCheck and git diff --check passed.

### EV-003

**Selecting the last of 24 validations left its passage above the viewport**

- **Recorded** 2026-12-15 on an uncommitted diff
- **Reopened** M02.TASK01, M02.VAL03, M02.VAL04: The added long-tree case in make test-preview reproduced a missing detail panel at desktop width. Selecting the last of 24 validations left its passage above the viewport. Keep the passage reachable at the selected branch and recheck both widths.
- **Also reopened** M02.CLOSE01

### EV-004

**The passage stays reachable on desktop and phone widths**

- **Recorded** 2026-12-15 on an uncommitted diff
- **Repairs** [EV-003](#ev-003)
- **Done** M02.TASK01
- **Passed** M02.VAL03, M02.VAL04, M02.CLOSE01

make test-preview passed at 1440 and 360 px after anchoring the passage on desktop and constraining the tree on phones.

With the footer visible the first fix still cut off the passage heading, so the regression checks both edges at M19.VAL06.

Both historical examples passed the keyboard, branch color, source and return checks at 1117 × 1279 and 1366 × 768.

make ci-fast passed, 0 issues, coverage 92.3%.

### EV-005

**Docs, the preview skill and capabilities cover the new command**

- **Recorded** 2026-12-15 on an uncommitted diff
- **Done** M03.TASK01
- **Passed** M03.VAL01, M03.CLOSE01

make docs-check passed after giving each test package a separate row in the architecture table.

The portal rendered the new command reference, skills and architecture diagrams and ADR 0011 as Proposed. faber docs check, faber adr check 0011, make test-adr DOCS_PORT=3176, make test-upgrade, ShellCheck and make ci-fast passed.

The installed skill in temporary projects referenced preview render and #plan after init and matched the shipped file after update.

The command appeared in help and version --json capabilities. Status, show and record checks passed in the workflow tests.

make fuzz FUZZ_TIME=2s passed all seven targets.

### EV-006

**Integrated diff passes and the three example pages match their records**

- **Recorded** 2026-12-15 on an uncommitted diff
- **Observed** FINAL

On 2026-12-15 the integrated working diff passed `make ci-fast test-preview` with zero lint issues, 92.3% Go coverage and both offline browser widths. `git diff --check` passed.

All 23 criteria have declared validations.

For the two historical examples and this spec, the generated pages passed `preview check` and each included record matched `show` byte for byte and `status` by path, digest, diagnostics and state.

This is local evidence.

Independent review, publication and installation are separate.

### EV-007

**Incomplete evaluations showed as decisions and plan record fields split at a separator**

- **Recorded** 2026-12-15 on 0c84b18
- **Reopened** M01.TASK01, M01.VAL01 ([REV-002](review.md#rev-002), [REV-003](review.md#rev-003)): REV-002 and REV-003 exposed incomplete evaluations presented as decisions and plan record fields split at a literal separator. Recheck the inspected facts and the writer together.
- **Also reopened** M01.CLOSE01

### EV-008

**Eight review findings require a new snapshot check, from scope to byte fidelity**

- **Recorded** 2026-12-15 on 0c84b18
- **Reopened** M02.TASK01, M02.VAL01–VAL04 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003), [REV-004](review.md#rev-004), [REV-005](review.md#rev-005), [REV-006](review.md#rev-006), [REV-007](review.md#rev-007), [REV-008](review.md#rev-008)): REV-001 through REV-008 require a new snapshot check for review scope, incomplete records, evidence metadata, diagnostic links, keyboard focus, the milestone picker, byte fidelity and criterion targets.
- **Also reopened** M02.CLOSE01

### EV-009

**Evidence fields no longer shift at a literal separator**

- **Recorded** 2026-12-15 on 0c84b18, uncommitted
- **Repairs** [EV-007](#ev-007)
- **Done** M01.TASK01 ([REV-002](review.md#rev-002), [REV-003](review.md#rev-003))
- **Passed** M01.VAL01, M01.CLOSE01

REV-002 and REV-003.

TestEvidenceFieldBoundaries reproduced the shifted phase and revision before the fix.

It now passes together with TestPreviewFacts and TestPreparedWorkspace. Per-evaluation completeness stays out of status JSON.

Ambiguous entries keep the full text after the ID list.

make ci-fast passed with zero issues and 92.4% coverage.

make fuzz FUZZ_TIME=2s passed seven targets. git diff --check passed.

### EV-010

**Snapshot keeps bytes and declaration targets, with offline checks passing**

- **Recorded** 2026-12-15 on 0c84b18, uncommitted
- **Repairs** [EV-008](#ev-008)
- **Done** M02.TASK01 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003), [REV-004](review.md#rev-004), [REV-005](review.md#rev-005), [REV-006](review.md#rev-006), [REV-007](review.md#rev-007), [REV-008](review.md#rev-008))
- **Passed** M02.VAL01–VAL04, M02.CLOSE01

REV-001 through REV-008.

TestSnapshot caught the changed bytes and missing declaration target before the fix.

TestSnapshot and TestPreviewRender now pass.

make ci-fast test-preview test-upgrade passed with 92.4% coverage.

The offline checks used the real writer, scoped approvals, partial evaluations, diagnostic links, keyboard returns, M19 and byte comparison with show.

Both historical examples and M19.VAL06 passed at 1117 x 1279 and 1366 x 768. ShellCheck, node --check and git diff --check passed.

The working diff was `e04f97eaaceb`.

### EV-011

**Snapshot named findings by ID alone and took its title from the folder name**

- **Recorded** 2026-12-15 on a55d3f2
- **Reopened** M01.TASK01, M01.VAL01 ([REV-009](review.md#rev-009), [REV-012](review.md#rev-012)): REV-009 and REV-012: the inspection kept neither the passage of a finding nor the heading of a record, so the snapshot named open findings by ID alone and took its title from the folder name.
- **Also reopened** M01.CLOSE01

### EV-012

**Render failed during other writes and the page had display and phone-width faults**

- **Recorded** 2026-12-15 on a55d3f2
- **Reopened** M02.TASK01, M02.TASK02, M02.VAL01–VAL04 ([REV-009](review.md#rev-009), [REV-010](review.md#rev-010), [REV-011](review.md#rev-011), [REV-012](review.md#rev-012), [REV-013](review.md#rev-013), [REV-014](review.md#rev-014), [REV-015](review.md#rev-015), [REV-016](review.md#rev-016), [REV-017](review.md#rev-017), [REV-018](review.md#rev-018)): REV-009 to REV-018: a render failed at once while another command wrote, and the page printed backticks outside the reader, repeated two labels and the unrecognized state, renamed Focus when pressed, ran passages to the full width, broke a label and cut the checklist at phone width, and asked for a typeface it does not carry.
- **Also reopened** M02.CLOSE01

### EV-013

**Output had four names, ADR 0011 was still proposed and an escape was undocumented**

- **Recorded** 2026-12-15 on a55d3f2
- **Reopened** M03.TASK01, M03.VAL01 ([REV-019](review.md#rev-019), [REV-020](review.md#rev-020), [REV-021](review.md#rev-021), [REV-022](review.md#rev-022)): REV-019 to REV-022: the shipped text gave the output four names, ADR 0011 was still proposed, the escape of the field separator was undocumented and the records used a retired word.
- **Also reopened** M03.CLOSE01

### EV-014

**Findings keep their passage and records keep their heading title**

- **Recorded** 2026-12-15 on 14086a0
- **Repairs** [EV-011](#ev-011)
- **Done** M01.TASK01 ([REV-009](review.md#rev-009), [REV-012](review.md#rev-012))
- **Passed** M01.VAL01, M01.CLOSE01

REV-009 and REV-012. scripts/go-test-nonempty.sh, 1 passed each: TestReviewFindingsKeepTheirPassage, TestRecordTitle, TestPreviewFacts, TestEvidenceFieldBoundaries. A finding keeps its ID, title, severity and line, a heading inside a fence or with an unknown severity adds none, and the JSON of status carries no new field. A title drops the form name in both template languages and is empty without a first-level heading.

make ci-fast: exit 0, 0 lint issues, coverage 92.4%, 6 checks passed.

### EV-015

**Renders wait for other writers and the page passes 1440 and 360 px checks**

- **Recorded** 2026-12-15 on 14086a0
- **Repairs** [EV-012](#ev-012)
- **Done** M02.TASK01, M02.TASK02 ([REV-009](review.md#rev-009), [REV-010](review.md#rev-010), [REV-011](review.md#rev-011), [REV-012](review.md#rev-012), [REV-013](review.md#rev-013), [REV-014](review.md#rev-014), [REV-015](review.md#rev-015), [REV-016](review.md#rev-016), [REV-017](review.md#rev-017), [REV-018](review.md#rev-018))
- **Passed** M02.VAL01–VAL04, M02.CLOSE01

REV-009 to REV-018. 1 passed each: TestLockWaitsForAnotherWriter, TestWriterLock, TestPreviewRender, TestSnapshot, TestUnreliableSnapshotLinks.

make test-preview: exit 0 at 1440 and 360 px with 21 new checks; against a binary built from a55d3f2, 17 of them fail and the 4 that guard kept behavior pass.

Two concurrent loops of 40 renders on one project: 0 of 80 failed, 67 before; with the project held by another process a render failed after 506 ms and said to run it again.

Three dated specs of this repository and a Portuguese spec of another project, six views each at 1440 and 360 px with the network off: 48 of 48 without overflow, resource entry or backtick outside evidence text, and each page passed preview check.

At 1117 x 1279 and 1366 x 768 the palette example showed the seven events of M02.TASK03 with the reason at L173, AC-12 kept one event for M02.VAL03 and five for M04.VAL03 with reopenings at L151 and L165, the L165 event opened in the plan and returned to Trace, and M05.VAL03 of the versions example showed its reason at L263 without scrolling.

make ci-fast: exit 0.

### EV-016

**Docs use one name each for preview terms and ADR 0011 is accepted**

- **Recorded** 2026-12-15 on 14086a0
- **Repairs** [EV-013](#ev-013)
- **Done** M03.TASK01 ([REV-019](review.md#rev-019), [REV-020](review.md#rev-020), [REV-021](review.md#rev-021), [REV-022](review.md#rev-022))
- **Passed** M03.VAL01, M03.CLOSE01

REV-019 to REV-022.

make docs-check passed inside make ci-fast: exit 0.

make test-upgrade: exit 0. faber update synced three managed skills and their digests, and faber check passed 6 of 6. faber adr check 0011 recognized the accepted record.

Help of faber preview defines preview, snapshot and mockup once.

No shipped text outside ADR 0008 and the changelog says initiative, and none says prototype.

### EV-017

**The word prototype remains once outside specs, as JavaScript `Object.prototype`**

- **Recorded** 2026-12-15 on 14086a0
- **Corrects** [EV-016](#ev-016): Correction to the line above: The word prototype remains once outside specs: Object.prototype of JavaScript in docs/assets/faber/adr.js and its embedded copy. No shipped text uses it as a name for a mockup.

### EV-018

**Commit `14086a0` passes the gates after the second review**

- **Recorded** 2026-12-15 on 14086a0
- **Observed** FINAL

After the second review, commit `14086a0` passed `make ci-fast test-preview test-upgrade` on 2026-12-15 with zero lint issues, 92.4% Go coverage and both offline browser widths, and `git diff --check` passed.

The pages of the two historical examples and of this spec were generated again with that binary and passed `preview check`.

This is local evidence too.

### EV-019

**Record titles kept the closing number signs of a heading**

- **Recorded** 2026-12-15 on 69a869e
- **Reopened** M01.TASK01 ([REV-026](review.md#rev-026)): REV-026: the title of a record kept the run of number signs that may close its heading, so the page showed them.
- **Also reopened** M01.CLOSE01

### EV-020

**Focus stayed off screen in one column and headings were upper-cased**

- **Recorded** 2026-12-15 on 69a869e
- **Reopened** M02.TASK01, M02.VAL02, M02.VAL03 ([REV-025](review.md#rev-025), [REV-026](review.md#rev-026)): REV-025 and REV-026: in one column, choosing a row scrolled to the detail and left the focus on a row outside the screen, which fails AC-13, and the page put the first letter of a heading in upper case.
- **Also reopened** M02.CLOSE01

### EV-021

**Reference misstated the shared wait and the plan named a digest without its commit**

- **Recorded** 2026-12-15 on 69a869e
- **Reopened** M03.TASK01, M03.VAL01 ([REV-010](review.md#rev-010), [REV-021](review.md#rev-021), [REV-027](review.md#rev-027)): Notes of the re-evaluation under REV-010 and REV-021, and REV-027: the reference stated the shared wait under one command alone, its paragraph on stored fields contradicted itself, and this plan named a requirements digest without its commit.
- **Also reopened** M03.CLOSE01

### EV-022

**Titles drop closing number signs and keep the ones that belong to the text**

- **Recorded** 2026-12-15 on 08ef336
- **Repairs** [EV-019](#ev-019)
- **Done** M01.TASK01 ([REV-026](review.md#rev-026))
- **Passed** M01.CLOSE01

REV-026. scripts/go-test-nonempty.sh TestRecordTitle in ./internal/spec: 1 passed, with eight new cases: a closed heading in English and in Portuguese, a heading indented three spaces, a number sign that belongs to the text (F# before a closing run, C# alone), an empty heading, and two headings underlined with equals signs, one of which starts with a number sign.

make ci-fast: exit 0, 0 lint issues, coverage 92.4%, 6 of 6 repository checks.

### EV-023

**Focus moves to the detail head and titles keep the heading letter for letter**

- **Recorded** 2026-12-15 on 08ef336
- **Repairs** [EV-020](#ev-020)
- **Done** M02.TASK01 ([REV-025](review.md#rev-025), [REV-026](review.md#rev-026))
- **Passed** M02.VAL02, M02.VAL03, M02.CLOSE01

REV-025 and REV-026.

make test-preview: exit 0 at 1440 and 360 px.

New at 360 by 640: with the nine tasks of M19 listed, the detail starts below the screen; Enter on a row puts the visible focus on the head of the detail, which names the item, and the next Tab reaches its source line.

The first heading names the spec letter for letter (the queue study), and a Portuguese heading that starts in lower case and ends in number signs is titled eBPF na fila de pedidos.

The same script against a binary of 14086a0, with a check that reports and goes on: these five checks fail, six failures with the Portuguese title at both widths, and every other check passes.

On the page of 2026-12/14-latest-stable-versions, Enter on the row of each of the 52 items left the focus on the head of its detail, visible and inside the screen: 52 of 52 at 360 by 900 and 52 of 52 at 360 by 640, where the re-evaluation counted 4 and 33 focused rows outside on 69a869e.

Emphasis and link marks in a title stay as typed, as in every passage outside the reader.

make ci-fast: exit 0.

### EV-024

**Reference states one writer at a time and the plan names each digest commit**

- **Recorded** 2026-12-15 on 08ef336
- **Repairs** [EV-021](#ev-021)
- **Done** M03.TASK01 ([REV-027](review.md#rev-027))
- **Passed** M03.VAL01, M03.CLOSE01

docs/reference/cli.md: the conventions say that one command writes to a project at a time, that it waits up to half a second, and that a dry run and a reading command never wait, which internal/cli/operations.go, internal/updater/run.go and internal/workspace/workspace.go do by skipping the lock; the paragraph under faber preview render is gone; the row once named Preview is named Dry run; the paragraph on faber plan record says that record keeps every word and writes markup as references; the section of the snapshot says the title is the first heading as written.

make docs-check inside make ci-fast: exit 0.

make test-upgrade: exit 0. REV-027: section 2 of this plan names the commit of each requirements digest, and git diff --word-diff of a55d3f2..14086a0 on requirements.md shows the retired word replaced in ten lines and nothing else.

### EV-025

**Commit `08ef336` passes the gates after the third review**

- **Recorded** 2026-12-15 on 08ef336
- **Observed** FINAL: After the third review, commit `08ef336` passed `make ci-fast test-preview test-upgrade` on 2026-12-15 with zero lint issues, 92.4% Go coverage and both offline browser widths, and `git diff --check` passed. The three pages were generated again with that binary and passed `preview check`. This is local evidence as well.

### EV-026

**Heading code kept an unreachable branch and no test needed its tab conditions**

- **Recorded** 2026-12-15 on 8fc6872
- **Reopened** M01.TASK01 ([REV-030](review.md#rev-030)): REV-030: heading kept a branch that no input reaches, and no case of TestRecordTitle needed the two conditions that accept a tab.
- **Also reopened** M01.CLOSE01

### EV-027

**Focus ring covered first letters and the inspector head could scroll off screen**

- **Recorded** 2026-12-15 on 8fc6872
- **Reopened** M02.TASK01, M02.VAL03 ([REV-029](review.md#rev-029), [REV-031](review.md#rev-031)): REV-029 and REV-031: the ring of the focus covered the first letter of the item and of the chapter it marked, and at 360 by 900 the Trace view scrolled before a clamped criterion gained its control, which left the head of the inspector under the edge of the screen.
- **Also reopened** M02.CLOSE01

### EV-028

**Reference and plan misdescribed the page title and the reworded lines**

- **Recorded** 2026-12-15 on 8fc6872
- **Reopened** M03.TASK01, M03.VAL01 ([REV-028](review.md#rev-028)): REV-028 and a note of the re-evaluation: the reference said the title is the heading as written, while the page drops the form name, and section 2 of this plan said that 14086a0 changed nothing but one word in ten lines, two of which it reworded.
- **Also reopened** M03.CLOSE01

### EV-029

**Unreachable heading branch removed and tab cases added**

- **Recorded** 2026-12-15 on e9e2c17
- **Repairs** [EV-026](#ev-026)
- **Done** M01.TASK01 ([REV-030](review.md#rev-030))
- **Passed** M01.CLOSE01

REV-030.

The branch is removed, since markdown.Parse emits no line for an empty heading. scripts/go-test-nonempty.sh TestRecordTitle in ./internal/spec: 1 passed, with two new cases, a heading opened with a tab and a closing run that follows a tab.

In a copy outside the repository, removing the tab from the test of the opening sign failed the first case, and removing it from the test of the closing run failed the second.

make ci-fast: exit 0, 0 lint issues, coverage 92.4%, 6 of 6 repository checks.

### EV-030

**Focus ring clears the text and the inspector head stays on screen**

- **Recorded** 2026-12-15 on e9e2c17
- **Repairs** [EV-027](#ev-027)
- **Done** M02.TASK01 ([REV-029](review.md#rev-029), [REV-031](review.md#rev-031))
- **Passed** M02.VAL03, M02.CLOSE01

REV-029 and REV-031.

make test-preview: exit 0 at 1440 and 360 px.

New checks: the text of a focused chapter heading, and both ends of the focused head of an item, start more than the 3 px of the ring from the edge of their box; and at 360 by 900, with a criterion long enough to be clamped and still on the screen, Enter on its first node leaves the head of the inspector inside the screen and the focus on the node.

The same script against a binary of 08ef336, with a check that reports and goes on: these three checks fail in four runs, the chapter at both widths, and every other check passes.

Against the fixed binary none fails.

On the page of the suite the head of the inspector ended at y = 929.1 of 900 before and ends at 900.1 now, since the browser scrolls by whole pixels.

On the page of 2026-12/14-latest-stable-versions, Enter on each of the 62 nodes and events of the 21 criteria left the head of the inspector inside the screen and the focus visible on the chosen node in 62 of 62 cases at 360 by 900 and at 360 by 640, where the re-evaluation counted 41 of 62 at 360 by 900 on 8fc6872.

At 360 by 640 the focused head of M02.VAL01 keeps 6 px between each edge of its box and its text, with no horizontal scroll.

make ci-fast: exit 0.

### EV-031

**Reference and plan now describe the page title and reworded lines correctly**

- **Recorded** 2026-12-15 on e9e2c17
- **Repairs** [EV-028](#ev-028)
- **Done** M03.TASK01 ([REV-028](review.md#rev-028))
- **Passed** M03.VAL01, M03.CLOSE01

REV-028. docs/reference/cli.md says that the title of the page is the first first-level heading of the first record, letter for letter, without the form name, and that the folder name stands in for a record without such a heading.

Title in internal/spec/passages.go removes the form name, and two checks of scripts/test-preview.sh cover the folder name and the heading.

Section 2 of this plan names the two lines that 14086a0 reworded.

make docs-check inside make ci-fast: exit 0.

make test-upgrade: exit 0.

### EV-032

**Commit `e9e2c17` passes the gates after the fourth review**

- **Recorded** 2026-12-15 on e9e2c17
- **Observed** FINAL

After the fourth review, commit `e9e2c17` passed `make ci-fast test-preview test-upgrade` on 2026-12-15 with zero lint issues, 92.4% Go coverage and both offline browser widths, and `git diff --check` passed.

The three pages were generated once more with that binary and passed `preview check`.

This is local evidence, like the rest of this section.

### EV-033

**Old marks of the final items transcribed from the original plan**

- **Recorded** 2026-12-17 on 75cf984
- **Archived** FINAL01, FINAL02: Transcribed the checked FINAL items from the original plan. No new verification or per-item run is claimed.
