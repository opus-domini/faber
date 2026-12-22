<!-- faber:execution v7 en -->
# Execution — trace spec decisions

- **Plan** [plan.md](plan.md)
- **Requirements** [requirements.md](requirements.md)

<!-- faber:baseline
     plan.md sha256:563533318cf9d61af0a1c0534ce60b1359827c0c8763dbd2d61141e8a83c1302
     requirements.md sha256:a8ae965d8476a156e2e6a76e42be90d04a43daeb9b6de304a6c6374bc82f5c12 -->

## M01: Recognize and validate the decision history

### Tasks

- [x] [M01.TASK01](plan.md#m01-tasks) Inspect typed entries and derive relationships, states and diagnostics in the spec package.
- [x] [M01.TASK02](plan.md#m01-tasks) Expose the inspection in command output, JSON and the generated interface contract.

### Validations

- [x] [M01.VAL01](plan.md#m01-validations) Exercise identity, authority and invalid histories. (AC-01, AC-02, AC-03, AC-04, AC-05, AC-06, AC-09, AC-10)
- [x] [M01.VAL02](plan.md#m01-validations) Distinguish disclosure, pending confirmation and execution provenance. (AC-07, AC-08, AC-11, AC-14, AC-15)

### Closure criteria

- [x] [M01.CLOSE01](plan.md#m01-closure-criteria) Verify inspection, report and contract tests pass together on the new format.

### Evidence

#### EV-001

**Completed** `M01.TASK01`, `M01.TASK02`, `M01.VAL01`, `M01.VAL02`, `M01.CLOSE01`

_2026-12-18 · local · working diff over 828a2e9_

On codex/ui-refinements, make test-short and the focused choice, status and API tests passed. TestChoiceHistory followed a deferral through two replacements in either order. The negative cases rejected competing answers, cycles, a plan claiming scope and stale inputs even before the first event. An observation preserved both pins and changed no mark. The CLI and the running API returned identical entries and source lines across all eleven specs.

#### EV-006

**Reopened** `M01.TASK01`, `M01.TASK02`, `M01.VAL01`, `M01.VAL02`, `M01.CLOSE01`

_2026-12-18 · local · e825799_

**Findings** REV-001, REV-002, REV-003, REV-004

The first review reproduced missing authority checks, truncated conditions, undiagnosed malformed declarations and quoted scope metadata.

#### EV-010

**Completed** `M01.TASK01`, `M01.TASK02`, `M01.VAL01`, `M01.VAL02`, `M01.CLOSE01`

_2026-12-18 · local · inspector diff over e825799_

**Findings** REV-001, REV-002, REV-003, REV-004

All eleven focused tests passed through the nonempty runner, including TestChoiceAuthorityMetadata, TestChoiceDiagnostics, TestStatusChoices and TestAPIContract. The four new or extended regression tests failed on the original code. CLI probes kept a linked source intact, refused unknown actors and sources, retained both halves of the deferral and ignored the body quote. Both draft formats located the malformed heading. make test-short, make lint and make fuzz FUZZ_TIME=4s passed.

#### EV-013

**Reopened** `M01.TASK01`, `M01.VAL01`, `M01.VAL02`, `M01.CLOSE01`

_2026-12-18 · local · Working diff 039e2cee8c32 over e825799_

**Findings** REV-001, REV-003, REV-004

Independent checks on compact and full files reproduced an invisible variation selector in an unknown actor, a transposed amendment prefix with complete metadata and a second, unrelated quote ahead of section one. Recheck these boundaries and the effect on authority.

#### EV-014

**Completed** `M01.TASK01`, `M01.VAL01`, `M01.VAL02`, `M01.CLOSE01`

_2026-12-18 · local · Working diff 7a1fe10aaed9 over e825799_

**Findings** REV-001, REV-003, REV-004

The 12 focused tests, make test-short and eight fuzz targets passed. An independent reviewer checked 130 negative authority cases, invisible marks, split link text, valid punctuated citations, the six field orders of an amendment in both formats and quoted decisions outside the metadata block. A transposed ID in copies of all four historical requirements with amendments produced a diagnostic at the declaration. CLI and API agreed on all 116 choices across 22 records, including the complete deferral condition. A disposable copy rejected a write after each input changed and accepted an observation against the original inputs without changing progress or any of the seven evaluations.

## M02: Present the choices in Read

### Tasks

- [x] [M02.TASK01](plan.md#m02-tasks) Render linked declarations with localized labels, outstanding choices and source navigation.
- [x] [M02.TASK02](plan.md#m02-tasks) Support previews, reverse links, focus return and responsive layouts in both themes.

### Validations

- [x] [M02.VAL01](plan.md#m02-validations) Follow the real links and exercise narrow and wide reading. (AC-11, AC-12, AC-13)

### Closure criteria

- [x] [M02.CLOSE01](plan.md#m02-closure-criteria) Verify the integrated reader exposes no invented state and preserves source navigation.

### Evidence

#### EV-002

**Completed** `M02.TASK01`, `M02.TASK02`, `M02.VAL01`, `M02.CLOSE01`

_2026-12-18 · local · working diff over 828a2e9_

make web-check passed 308 tests. make test-ui passed 43 browser checks. The reader kept links and dates visible at 360 and 1309 CSS pixels in light, dark and system modes. It followed a deferral to a decision, a rule, an amendment and its source, preserved focus and left embedded HTML inert. The local build displayed all 115 entries across the 22 requirements and plan views at 1309 pixels without page overflow.

#### EV-007

**Reopened** `M02.TASK01`, `M02.TASK02`, `M02.VAL01`, `M02.CLOSE01`

_2026-12-18 · local · e825799_

**Findings** REV-005, REV-006, REV-007, REV-008, REV-009

Reviewers found ambiguous relationship labels, lost keyboard focus and history, translated identities and clipped conditions.

#### EV-011

**Completed** `M02.TASK01`, `M02.TASK02`, `M02.VAL01`, `M02.CLOSE01`

_2026-12-18 · local · reader diff over e825799_

**Findings** REV-005, REV-006, REV-007, REV-008, REV-009

make web-check passed 310 tests. make test-ui passed 50 browser checks including the nested view checks. The expanded attention panel kept both lines of a long condition at 360 and 1309 pixels in light, dark and system modes. The keyboard test followed the fourth question to a plan, returned twice and reactivated the selected line. The tightened visibility check passed on a separate run. In the real palette spec, Enter moved from AMD-01 to AC-04, Tab reached FR-04 and the trace route and both returns kept focus at both widths. The tests distinguish the current decision, earlier decisions and amendments, and preserve Plan and Plano as separate names.

#### EV-012

**Reopened** `M02.TASK01`, `M02.TASK02`, `M02.VAL01`, `M02.CLOSE01`

_2026-12-18 · local · reader diff over e825799_

**Findings** REV-011, REV-012, REV-013

The historical comparison exposed precise Markdown citations to a decision in another record and to review rounds. Read currently leaves them as ordinary text. Verify both directions with the restored citations.

#### EV-015

**Completed** `M02.TASK01`, `M02.TASK02`, `M02.VAL01`, `M02.CLOSE01`

_2026-12-18 · local · Working diff fbaec0eadb9f over e825799_

**Findings** REV-005, REV-006, REV-007, REV-008, REV-009, REV-011, REV-012, REV-013

The reader passed 313 web tests and all 44 browser checks. At 360 and 1309 pixels the three themes preserved the colors of the target IDs and the full deferral. The links give the relationship and title on hover and focus, including Covered by in the criterion preview. All 13 historical citations reached their recorded lines and returned focus. Repeating the three local links after scrolling returned to the same decisions without another history entry. The tests reject conflicting task, milestone and final check IDs. In the ELK spec the route from DEC-03 through FR-05 and AC-11 reached M05.VAL01 and EV-007. Three returns restored focus, then Source opened line 349.

## M03: Convert all historical records and teach the format

### Tasks

- [x] [M03.TASK01](plan.md#m03-tasks) Convert all dated requirements and plans with verified baselines and preserved history.
- [x] [M03.TASK02](plan.md#m03-tasks) Update the shared harness, decision catalog and living guides.

### Validations

- [x] [M03.VAL01](plan.md#m03-validations) Compare the complete history before and after explicit conversion. (AC-07, AC-08, AC-09, AC-14, AC-16)
- [x] [M03.VAL02](plan.md#m03-validations) Verify the documented workflow and the adopted files. (AC-15, AC-17)

### Closure criteria

- [x] [M03.CLOSE01](plan.md#m03-closure-criteria) Verify the converted records, architecture decision and installed workflow agree.

### Evidence

#### EV-003

**Completed** `M03.TASK01`, `M03.TASK02`, `M03.VAL01`, `M03.VAL02`, `M03.CLOSE01`

_2026-12-18 · local · working diff over 828a2e9_

Compared the ten historical specs with 828a2e9 and verified all twenty original pins before conversion. Inspection recognized 87 decisions, 14 drafting questions and six amendments. Two confirmations remain unrecorded. Criterion blocks and all ten reviews remained byte-identical. Only the pins changed in the ten execution records, preserving 151 events and 41 evaluations across the records. Both draft forms and the late observation passed TestDocumentedChoices. make docs-check, faber docs check, faber adr check 0015 and make self-check passed.

#### EV-004

**Corrected** `EV-003`

_2026-12-18 · local · working diff over 828a2e9_

TestDocumentedChoices covered the full and compact examples and the amendment with separate confirmation. TestChoicesFreezeWithExecution was the test that recorded the later observation and verified that it preserved the declarations and progress. Both passed.

#### EV-008

**Reopened** `M03.TASK01`, `M03.VAL01`, `M03.CLOSE01`

_2026-12-18 · local · e825799_

**Findings** REV-010, REV-011, REV-012, REV-013

The converted wording loses a count, a change of approach, recorded provenance and the distinction between a prior promise and observed behavior.

#### EV-016

**Completed** `M03.TASK01`, `M03.VAL01`, `M03.CLOSE01`

_2026-12-18 · local · Working diff fbaec0eadb9f over e825799_

**Findings** REV-010, REV-011, REV-012, REV-013

Compared all ten historical specs against 828a2e9 and e825799 after verifying both input hashes at each revision. All 133 criteria, 305 marks, 151 events, 41 evaluations and 125 findings agreed. The original review files and the execution bytes outside the hashes stayed identical. The vocabulary history dates the twelve edits across four specs separately from confirmation and identifies the retrospective rules. The portal records the approved font loader beside the former approach. The ELK and sRGB choices retain the recorded dates and the limits on attribution. CLI and API agreed on the 87 decisions, 14 historical questions and seven amendments, including the two unknown confirmations. Stale input tests refused edits. The documented drafts, guide and ADR 0015 passed their checks.

## FINAL: Final Integrated Validation

### Local

- [x] [FINAL01](plan.md#local) Run make ci-fast and verify the final local diff and working tree.
- [x] [FINAL02](plan.md#local) Run make test-ui and recheck the converted records and the built interface.

### Evidence

#### EV-005

**Completed** `FINAL01`, `FINAL02`

_2026-12-18 · local · working diff over 828a2e9_

make ci-fast passed with 92.6% Go coverage, 308 interface tests and six local harness checks. make test-ui passed all 43 checks. Rechecked every converted spec against the original inspection, including unchanged execution events and review bytes. The worktree server returned eleven specs and matched the CLI for every question, decision and amendment. Reviewed git status and git diff --check. The branch contains only local changes and awaits independent review.

#### EV-009

**Reopened** `FINAL01`, `FINAL02`

_2026-12-18 · local · e825799_

**Findings** REV-001, REV-002, REV-003, REV-004, REV-005, REV-006, REV-007, REV-008, REV-009, REV-010, REV-011, REV-012, REV-013

Repeat integrated checks and an independent comparison after correcting the inspector, the reading view and the conversion.

#### EV-017

**Completed** `FINAL01`, `FINAL02`

_2026-12-18 · local · Working diff fbaec0eadb9f over e825799_

**Findings** REV-001, REV-002, REV-003, REV-004, REV-005, REV-006, REV-007, REV-008, REV-009, REV-010, REV-011, REV-012, REV-013

The product and historical patch excludes this spec. SHA-256 fbaec0eadb9f2d5e1b58c926547b2f3ecc1863a95e8b56d9222e560eb77696ac identifies the binary Git diff from e825799. make ci-fast passed with zero lint issues, 92.8% Go coverage, 313 web tests and six harness checks. make test-short and the 12 focused Go tests passed. make test-ui passed all 44 checks on this product. The CLI, API and local files agreed on all 116 choices across eleven specs. The browser followed the palette amendment into Trace and back at both widths. git diff --check passed. The original scope, plan and first review stayed byte-identical.
