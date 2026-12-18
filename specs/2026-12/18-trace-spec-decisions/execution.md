<!-- faber:execution v2 -->
# Execution — trace spec decisions

[Plan](plan.md) · [Requirements](requirements.md)

<!-- plan.md sha256:2545ee503a5c1a5c9a81ddd85604f39339359a62ca5180525a9d68ea05f59321
     requirements.md sha256:e56d150f17fcabe6072e88ded64d137ec5c28d130f241a151fbaff8677cae3fe -->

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

## FINAL: Final Integrated Validation

### Local

- [x] [FINAL01](plan.md#local) Run make ci-fast and verify the final local diff and working tree.
- [x] [FINAL02](plan.md#local) Run make test-ui and recheck the converted records and the built interface.

### Evidence

#### EV-005

**Completed** `FINAL01`, `FINAL02`

_2026-12-18 · local · working diff over 828a2e9_

make ci-fast passed with 92.6% Go coverage, 308 interface tests and six local harness checks. make test-ui passed all 43 checks. Rechecked every converted spec against the original inspection, including unchanged execution events and review bytes. The worktree server returned eleven specs and matched the CLI for every question, decision and amendment. Reviewed git status and git diff --check. The branch contains only local changes and awaits independent review.
