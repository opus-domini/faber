<!-- faber:execution v8 en -->

# Execution — trace spec decisions

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:854b7ee468f6ae71be4e49013dda03c06ba922728733440fcfc080172afa60ad
     plan.md sha256:687628250131ef66b81412afc8f9a413f17c7e46c49dbf78d93e6b5b4797f736 -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Recognize and validate the decision history | 5 of 5 | — |
| M02: Present the choices in Read | 4 of 4 | — |
| M03: Convert all historical records and teach the format | 5 of 5 | — |
| FINAL: Final Validation | 2 of 2 | — |

### M01: Recognize and validate the decision history

- [x] M01.TASK01: Inspect typed entries and derive relationships, states and diagnostics in the spec package · [EV-014](#ev-014)
- [x] M01.TASK02: Expose the inspection in command output, JSON and the generated interface contract · [EV-010](#ev-010)
- [x] M01.VAL01 (AC-01, AC-02, AC-03, AC-04, AC-05, AC-06, AC-09, AC-10): Exercise identity, authority and invalid histories · [EV-014](#ev-014)
- [x] M01.VAL02 (AC-07, AC-08, AC-11, AC-14, AC-15): Distinguish disclosure, pending confirmation and execution provenance · [EV-014](#ev-014)
- [x] M01.CLOSE01: Verify inspection, report and contract tests pass together on the new format · [EV-014](#ev-014)

### M02: Present the choices in Read

- [x] M02.TASK01: Render linked declarations with localized labels, outstanding choices and source navigation · [EV-015](#ev-015)
- [x] M02.TASK02: Support previews, reverse links, focus return and responsive layouts in both themes · [EV-015](#ev-015)
- [x] M02.VAL01 (AC-11, AC-12, AC-13): Follow the real links and exercise narrow and wide reading · [EV-015](#ev-015)
- [x] M02.CLOSE01: Verify the integrated reader exposes no invented state and preserves source navigation · [EV-015](#ev-015)

### M03: Convert all historical records and teach the format

- [x] M03.TASK01: Convert all dated requirements and plans with verified baselines and preserved history · [EV-016](#ev-016)
- [x] M03.TASK02: Update the shared harness, decision catalog and living guides · [EV-003](#ev-003), corrected in [EV-004](#ev-004)
- [x] M03.VAL01 (AC-07, AC-08, AC-09, AC-14, AC-16): Compare the complete history before and after explicit conversion · [EV-016](#ev-016)
- [x] M03.VAL02 (AC-15, AC-17): Verify the documented workflow and the adopted files · [EV-003](#ev-003), corrected in [EV-004](#ev-004)
- [x] M03.CLOSE01: Verify the converted records, architecture decision and installed workflow agree · [EV-016](#ev-016)

### FINAL: Final Validation

- [x] FINAL01: Run make ci-fast and verify the final local diff and working tree · [EV-017](#ev-017)
- [x] FINAL02: Run make test-ui and recheck the converted records and the built interface · [EV-017](#ev-017)

## 2. Evidence

### EV-001

**Choice history follows replaced deferrals and rejects competing or stale answers**

- **Recorded** 2026-12-18 on 828a2e9, uncommitted
- **Done** M01.TASK01, M01.TASK02
- **Passed** M01.VAL01, M01.VAL02, M01.CLOSE01

On codex/ui-refinements, make test-short and the focused choice, status and API tests passed. TestChoiceHistory followed a deferral through two replacements in either order. The negative cases rejected competing answers, cycles, a plan claiming scope and stale inputs even before the first event. An observation preserved both pins and changed no mark. The CLI and the running API returned identical entries and source lines across all eleven specs.

### EV-002

**The reader traces deferrals to their sources and shows all 115 entries without overflow**

- **Recorded** 2026-12-18 on 828a2e9, uncommitted
- **Done** M02.TASK01, M02.TASK02
- **Passed** M02.VAL01, M02.CLOSE01

make web-check passed 308 tests. make test-ui passed 43 browser checks. The reader kept links and dates visible at 360 and 1309 CSS pixels in light, dark and system modes. It followed a deferral to a decision, a rule, an amendment and its source, preserved focus and left embedded HTML inert. The local build displayed all 115 entries across the 22 requirements and plan views at 1309 pixels without page overflow.

### EV-003

**The ten historical specs convert with their pins verified and reviews unchanged**

- **Recorded** 2026-12-18 on 828a2e9, uncommitted
- **Done** M03.TASK01, M03.TASK02
- **Passed** M03.VAL01, M03.VAL02, M03.CLOSE01

Compared the ten historical specs with 828a2e9 and verified all twenty original pins before conversion. Inspection recognized 87 decisions, 14 drafting questions and six amendments. Two confirmations remain unrecorded. Criterion blocks and all ten reviews remained byte-identical. Only the pins changed in the ten execution records, preserving 151 events and 41 evaluations across the records. Both draft forms and the late observation passed TestDocumentedChoices. make docs-check, faber docs check, faber adr check 0015 and make self-check passed.

### EV-004

**The later observation was recorded by `TestChoicesFreezeWithExecution`**

- **Recorded** 2026-12-18 on 828a2e9, uncommitted
- **Corrects** [EV-003](#ev-003): TestDocumentedChoices covered the full and compact examples and the amendment with separate confirmation. TestChoicesFreezeWithExecution was the test that recorded the later observation and verified that it preserved the declarations and progress. Both passed.

### EV-005

**`make ci-fast` and `make test-ui` pass and the converted specs match the originals**

- **Recorded** 2026-12-18 on 828a2e9, uncommitted
- **Passed** FINAL01, FINAL02

make ci-fast passed with 92.6% Go coverage, 308 interface tests and six local harness checks. make test-ui passed all 43 checks. Rechecked every converted spec against the original inspection, including unchanged execution events and review bytes. The worktree server returned eleven specs and matched the CLI for every question, decision and amendment. Reviewed git status and git diff --check. The branch contains only local changes and awaits independent review.

### EV-006

**First review reproduced missing authority checks and undiagnosed malformed declarations**

- **Recorded** 2026-12-18 on e825799
- **Reopened** M01.TASK01, M01.TASK02, M01.VAL01, M01.VAL02 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003), [REV-004](review.md#rev-004)): The first review reproduced missing authority checks, truncated conditions, undiagnosed malformed declarations and quoted scope metadata.
- **Also reopened** M01.CLOSE01

### EV-007

**Reviewers found ambiguous link labels, lost focus and history, and clipped conditions**

- **Recorded** 2026-12-18 on e825799
- **Reopened** M02.TASK01, M02.TASK02, M02.VAL01 ([REV-005](review.md#rev-005), [REV-006](review.md#rev-006), [REV-007](review.md#rev-007), [REV-008](review.md#rev-008), [REV-009](review.md#rev-009)): Reviewers found ambiguous relationship labels, lost keyboard focus and history, translated identities and clipped conditions.
- **Also reopened** M02.CLOSE01

### EV-008

**Converted wording lost a count, a change of approach and recorded provenance**

- **Recorded** 2026-12-18 on e825799
- **Reopened** M03.TASK01, M03.VAL01 ([REV-010](review.md#rev-010), [REV-011](review.md#rev-011), [REV-012](review.md#rev-012), [REV-013](review.md#rev-013)): The converted wording loses a count, a change of approach, recorded provenance and the distinction between a prior promise and observed behavior.
- **Also reopened** M03.CLOSE01

### EV-009

**Integrated checks and comparison must be repeated after the fixes**

- **Recorded** 2026-12-18 on e825799
- **Reopened** FINAL01, FINAL02 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003), [REV-004](review.md#rev-004), [REV-005](review.md#rev-005), [REV-006](review.md#rev-006), [REV-007](review.md#rev-007), [REV-008](review.md#rev-008), [REV-009](review.md#rev-009), [REV-010](review.md#rev-010), [REV-011](review.md#rev-011), [REV-012](review.md#rev-012), [REV-013](review.md#rev-013)): Repeat integrated checks and an independent comparison after correcting the inspector, the reading view and the conversion.

### EV-010

**Authority and parsing defects are fixed, with four tests that failed on the old code**

- **Recorded** 2026-12-18 on e825799, uncommitted
- **Repairs** [EV-006](#ev-006)
- **Done** M01.TASK01, M01.TASK02 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003), [REV-004](review.md#rev-004))
- **Passed** M01.VAL01, M01.VAL02, M01.CLOSE01

All eleven focused tests passed through the nonempty runner, including TestChoiceAuthorityMetadata, TestChoiceDiagnostics, TestStatusChoices and TestAPIContract. The four new or extended regression tests failed on the original code. CLI probes kept a linked source intact, refused unknown actors and sources, retained both halves of the deferral and ignored the body quote. Both draft formats located the malformed heading. make test-short, make lint and make fuzz FUZZ_TIME=4s passed.

It covers the inspector diff.

### EV-011

**Long conditions, keyboard focus and return navigation pass in the browser**

- **Recorded** 2026-12-18 on e825799, uncommitted
- **Repairs** [EV-007](#ev-007)
- **Done** M02.TASK01, M02.TASK02 ([REV-005](review.md#rev-005), [REV-006](review.md#rev-006), [REV-007](review.md#rev-007), [REV-008](review.md#rev-008), [REV-009](review.md#rev-009))
- **Passed** M02.VAL01, M02.CLOSE01

make web-check passed 310 tests. make test-ui passed 50 browser checks including the nested view checks. The expanded attention panel kept both lines of a long condition at 360 and 1309 pixels in light, dark and system modes. The keyboard test followed the fourth question to a plan, returned twice and reactivated the selected line. The tightened visibility check passed on a separate run. In the real palette spec, Enter moved from AMD-01 to AC-04, Tab reached FR-04 and the trace route and both returns kept focus at both widths. The tests distinguish the current decision, earlier decisions and amendments, and preserve Plan and Plano as separate names.

It covers the reader diff.

### EV-012

**Citations to decisions in other records and review rounds read as plain text**

- **Recorded** 2026-12-18 on e825799, uncommitted
- **Reopened** M02.TASK01, M02.TASK02, M02.VAL01 ([REV-011](review.md#rev-011), [REV-012](review.md#rev-012), [REV-013](review.md#rev-013)): The historical comparison exposed precise Markdown citations to a decision in another record and to review rounds. Read currently leaves them as ordinary text. Verify both directions with the restored citations.
- **Also reopened** M02.CLOSE01

It covers the reader diff.

### EV-013

**Invisible characters, a transposed prefix and a second quote need authority rechecks**

- **Recorded** 2026-12-18 on e825799, uncommitted
- **Reopened** M01.TASK01, M01.VAL01, M01.VAL02 ([REV-001](review.md#rev-001), [REV-003](review.md#rev-003), [REV-004](review.md#rev-004)): Independent checks on compact and full files reproduced an invisible variation selector in an unknown actor, a transposed amendment prefix with complete metadata and a second, unrelated quote ahead of section one. Recheck these boundaries and the effect on authority.
- **Also reopened** M01.CLOSE01

The working diff was `039e2cee8c32`.

### EV-014

**Authority boundaries hold in 130 negative cases and all 116 choices agree**

- **Recorded** 2026-12-18 on e825799, uncommitted
- **Repairs** [EV-013](#ev-013)
- **Done** M01.TASK01 ([REV-001](review.md#rev-001), [REV-003](review.md#rev-003), [REV-004](review.md#rev-004))
- **Passed** M01.VAL01, M01.VAL02, M01.CLOSE01

The 12 focused tests, make test-short and eight fuzz targets passed. An independent reviewer checked 130 negative authority cases, invisible marks, split link text, valid punctuated citations, the six field orders of an amendment in both formats and quoted decisions outside the metadata block. A transposed ID in copies of all four historical requirements with amendments produced a diagnostic at the declaration. CLI and API agreed on all 116 choices across 22 records, including the complete deferral condition. A disposable copy rejected a write after each input changed and accepted an observation against the original inputs without changing progress or any of the seven evaluations.

The working diff was `7a1fe10aaed9`.

### EV-015

**All 13 historical citations reach their lines and return focus in the reader**

- **Recorded** 2026-12-18 on e825799, uncommitted
- **Repairs** [EV-012](#ev-012)
- **Done** M02.TASK01, M02.TASK02 ([REV-005](review.md#rev-005), [REV-006](review.md#rev-006), [REV-007](review.md#rev-007), [REV-008](review.md#rev-008), [REV-009](review.md#rev-009), [REV-011](review.md#rev-011), [REV-012](review.md#rev-012), [REV-013](review.md#rev-013))
- **Passed** M02.VAL01, M02.CLOSE01

The reader passed 313 web tests and all 44 browser checks. At 360 and 1309 pixels the three themes preserved the colors of the target IDs and the full deferral. The links give the relationship and title on hover and focus, including Covered by in the criterion preview. All 13 historical citations reached their recorded lines and returned focus. Repeating the three local links after scrolling returned to the same decisions without another history entry. The tests reject conflicting task, milestone and final check IDs. In the ELK spec the route from DEC-03 through FR-05 and AC-11 reached M05.VAL01 and [EV-007](#ev-007). Three returns restored focus, then Source opened line 349.

The working diff was `fbaec0eadb9f`.

### EV-016

**The ten converted specs match the originals in criteria, marks, events and findings**

- **Recorded** 2026-12-18 on e825799, uncommitted
- **Repairs** [EV-008](#ev-008)
- **Done** M03.TASK01 ([REV-010](review.md#rev-010), [REV-011](review.md#rev-011), [REV-012](review.md#rev-012), [REV-013](review.md#rev-013))
- **Passed** M03.VAL01, M03.CLOSE01

Compared all ten historical specs against 828a2e9 and e825799 after verifying both input hashes at each revision. All 133 criteria, 305 marks, 151 events, 41 evaluations and 125 findings agreed. The original review files and the execution bytes outside the hashes stayed identical. The vocabulary history dates the twelve edits across four specs separately from confirmation and identifies the retrospective rules. The portal records the approved font loader beside the former approach. The ELK and sRGB choices retain the recorded dates and the limits on attribution. CLI and API agreed on the 87 decisions, 14 historical questions and seven amendments, including the two unknown confirmations. Stale input tests refused edits. The documented drafts, guide and ADR 0015 passed their checks.

The working diff was `fbaec0eadb9f`.

### EV-017

**The product passes all checks and the CLI, API and files agree on 116 choices**

- **Recorded** 2026-12-18 on e825799, uncommitted
- **Repairs** [EV-009](#ev-009)
- **Passed** FINAL01, FINAL02 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003), [REV-004](review.md#rev-004), [REV-005](review.md#rev-005), [REV-006](review.md#rev-006), [REV-007](review.md#rev-007), [REV-008](review.md#rev-008), [REV-009](review.md#rev-009), [REV-010](review.md#rev-010), [REV-011](review.md#rev-011), [REV-012](review.md#rev-012), [REV-013](review.md#rev-013))

The product and historical patch excludes this spec. SHA-256 fbaec0eadb9f2d5e1b58c926547b2f3ecc1863a95e8b56d9222e560eb77696ac identifies the binary Git diff from e825799. make ci-fast passed with zero lint issues, 92.8% Go coverage, 313 web tests and six harness checks. make test-short and the 12 focused Go tests passed. make test-ui passed all 44 checks on this product. The CLI, API and local files agreed on all 116 choices across eleven specs. The browser followed the palette amendment into Trace and back at both widths. git diff --check passed. The original scope, plan and first review stayed byte-identical.

The working diff was `fbaec0eadb9f`.
