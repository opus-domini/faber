<!-- faber:execution v7 en -->
# Execution — verify installed skill commands

- **Plan** [plan.md](plan.md)
- **Requirements** [requirements.md](requirements.md)

<!-- faber:baseline
     plan.md sha256:e6cac7d316cde720348dc6d30e4a1f2280e6c6a6a0f1105dd60c5b38f33ce9b6
     requirements.md sha256:f77b2881703017c5ea5a277b8feffd7ae9c99d3f84a72977217db8d51f401ffe -->

## M01: Verify the command contract installed in a project

### Tasks

- [x] [M01.TASK01](plan.md#m01-tasks) Enforce the recovery budget and expose session and rule coverage facts.
- [x] [M01.TASK02](plan.md#m01-tasks) Verify source and local references in Go and retire the shipped script.
- [x] [M01.TASK03](plan.md#m01-tasks) Ship all eight instruction sets with complete calls and execute their examples in tests.

### Validations

- [x] [M01.VAL01](plan.md#m01-validations) Check whole edit sequences, size boundaries and missing receipts. (AC-01)
- [x] [M01.VAL02](plan.md#m01-validations) Verify installed examples and failure paths on isolated projects. (AC-02)
- [x] [M01.VAL03](plan.md#m01-validations) Compare coverage, open work and verdicts to the full inspection. (AC-03)
- [x] [M01.VAL04](plan.md#m01-validations) Verify source, offline resource confinement and adoption updates. (AC-04)

### Closure criteria

- [x] [M01.CLOSE01](plan.md#m01-closure-criteria) Pass the fast gate and verify that managed copies agree.

### Evidence

#### EV-001

**Completed** `M01.TASK01`, `M01.VAL01`, `M01.VAL03`

_2026-12-19 · local · Working diff 587852efe4b5 over e4e9827 on codex/ui-refinements_

**Findings** REV-001, REV-002

Guarded editing and focused reads agree on the saved base limit. Both output modes refuse a receipt or recovery report that would exceed the budget. TestTextEditReservesJSONReceipt and TestRequirementsBaseLimit reproduced the two review failures before repair and passed afterwards. TestRequirementsReceiptLimit exercises the large publication and lost reply. The independent boundary runs covered the limit and one byte on either side.

TestSessionStatus and TestUncoveredRequirements passed. Across 14 local specs the reviewer compared the summary to full status and file digests. On the 13 earlier specs the summary totaled 18,486 bytes against 1,379,147 bytes of full JSON. Ten rules lacked explicit AC links. This measures size and declared links only.

#### EV-002

**Completed** `M01.TASK02`, `M01.VAL04`

_2026-12-19 · local · Working diff 587852efe4b5 over e4e9827 on codex/ui-refinements_

**Findings** REV-005, REV-006, REV-007

TestNativePreview and TestPreviewReferences passed with a real source, denied paths, missing and remote assets, CSS image alternatives, data images and inline fonts. The separate resource and source matrix passed 38 cases plus three MIME and diagnostic checks. I opened the checked file locally and switched the sample state and tab. The updated catalog and import diagrams rendered in the local portal.

make test-upgrade passed. An isolated update from the previous managed files refused a locally edited script with no changes. A clean update removed the retired script, preserved the template and team file, then reported 18 unchanged files including the portal.

#### EV-003

**Completed** `M01.TASK03`, `M01.VAL02`

_2026-12-19 · local · Working diff 587852efe4b5 over e4e9827 on codex/ui-refinements_

**Findings** REV-003, REV-004

TestInstalledSkillCommands ran 62 distinct examples from eight adopted skills. A test overlay omitting only the execution digest and check now fails. Fresh checkouts prepare temporary paths before coverage. Unknown files survive refusal. The workflow also rejected missing guards, stale digests, duplicate evaluations and a new round during a pending review.

A separate run of the compiled binary exercised all 62 templates in 67 calls in an adopted Git project with spaces in its path. Both loopback servers returned HTTP 200 and stopped. I checked the spec in the actual UI and the changed pages in the local docs. The calls used controlled parameters. They do not measure autonomous choice or justify changing adoption policy.

#### EV-004

**Completed** `M01.CLOSE01`

_2026-12-19 · local · Working diff 587852efe4b5 over e4e9827 on codex/ui-refinements_

make ci-fast passed after the fixes with zero lint issues, 93.5% Go coverage, 314 web tests, a rebuilt binary and six repository checks. The managed copies matched. The fast gate covered the focused regressions. make test-upgrade and git diff --check passed. No release or installation was performed.

## FINAL: Final Integrated Validation

### Local

- [x] [FINAL01](plan.md#local) Review the working diff from independent perspectives and verify the review record.

### Evidence

#### EV-005

**Completed** `FINAL01`

_2026-12-19 · local · Working diff 587852efe4b5 over e4e9827 on codex/ui-refinements_

Three independent reviewers rechecked recovery and status, agent-facing commands, and the preview and update path. All seven findings in EVAL-001 were resolved in EVAL-002. The additional server ownership, review scope and inline font cases passed. The earlier evaluation was preserved. The refreshed review index and faber review check passed locally.
