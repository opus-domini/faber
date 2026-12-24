<!-- faber:execution v8 en -->

# Execution — verify installed skill commands

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:fd57b1b91c4cf3b2aae3409a1c5b73aa63572603b9e479aab35b127416182d4a
     plan.md sha256:f1706e1cd887731d208d9cc4e302e40261551b1803c2055feaa056de4887d79b -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Verify the command contract installed in a project | 8 of 8 | — |
| FINAL: Final Validation | 1 of 1 | — |

### M01: Verify the command contract installed in a project

- [x] M01.TASK01: Enforce the recovery budget and expose session and rule coverage facts · [EV-001](#ev-001)
- [x] M01.TASK02: Verify source and local references in Go and retire the shipped script · [EV-002](#ev-002)
- [x] M01.TASK03: Ship all eight instruction sets with complete calls and execute their examples in tests · [EV-003](#ev-003)
- [x] M01.VAL01 (AC-01): Check whole edit sequences, size boundaries and missing receipts · [EV-001](#ev-001)
- [x] M01.VAL02 (AC-02): Verify installed examples and failure paths on isolated projects · [EV-003](#ev-003)
- [x] M01.VAL03 (AC-03): Compare coverage, open work and verdicts to the full inspection · [EV-001](#ev-001)
- [x] M01.VAL04 (AC-04): Verify source, offline resource confinement and adoption updates · [EV-002](#ev-002)
- [x] M01.CLOSE01: Pass the fast gate and verify that managed copies agree · [EV-004](#ev-004)

### FINAL: Final Validation

- [x] FINAL01: Review the working diff from independent perspectives and verify the review record · [EV-005](#ev-005)

## 2. Evidence

### EV-001

**Editing and focused reads agree on the base limit, and oversized receipts are refused**

- **Recorded** 2026-12-19 on e4e9827, uncommitted
- **Done** M01.TASK01 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002))
- **Passed** M01.VAL01, M01.VAL03

Guarded editing and focused reads agree on the saved base limit. Both output modes refuse a receipt or recovery report that would exceed the budget. TestTextEditReservesJSONReceipt and TestRequirementsBaseLimit reproduced the two review failures before repair and passed afterwards. TestRequirementsReceiptLimit exercises the large publication and lost reply. The independent boundary runs covered the limit and one byte on either side.

TestSessionStatus and TestUncoveredRequirements passed. Across 14 local specs the reviewer compared the summary to full status and file digests. On the 13 earlier specs the summary totaled 18,486 bytes against 1,379,147 bytes of full JSON. Ten rules lacked explicit AC links. This measures size and declared links only.

The working diff was `587852efe4b5`. The branch was `codex/ui-refinements`.

### EV-002

**Preview checks pass, and a clean update removes the retired script**

- **Recorded** 2026-12-19 on e4e9827, uncommitted
- **Done** M01.TASK02 ([REV-005](review.md#rev-005), [REV-006](review.md#rev-006), [REV-007](review.md#rev-007))
- **Passed** M01.VAL04

TestNativePreview and TestPreviewReferences passed with a real source, denied paths, missing and remote assets, CSS image alternatives, data images and inline fonts. The separate resource and source matrix passed 38 cases plus three MIME and diagnostic checks. I opened the checked file locally and switched the sample state and tab. The updated catalog and import diagrams rendered in the local portal.

make test-upgrade passed. An isolated update from the previous managed files refused a locally edited script with no changes. A clean update removed the retired script, preserved the template and team file, then reported 18 unchanged files including the portal.

The working diff was `587852efe4b5`. The branch was `codex/ui-refinements`.

### EV-003

**Installed skill examples all run, and a missing digest check now fails the test**

- **Recorded** 2026-12-19 on e4e9827, uncommitted
- **Done** M01.TASK03 ([REV-003](review.md#rev-003), [REV-004](review.md#rev-004))
- **Passed** M01.VAL02

TestInstalledSkillCommands ran 62 distinct examples from eight adopted skills. A test overlay omitting only the execution digest and check now fails. Fresh checkouts prepare temporary paths before coverage. Unknown files survive refusal. The workflow also rejected missing guards, stale digests, duplicate evaluations and a new round during a pending review.

A separate run of the compiled binary exercised all 62 templates in 67 calls in an adopted Git project with spaces in its path. Both loopback servers returned HTTP 200 and stopped. I checked the spec in the actual UI and the changed pages in the local docs. The calls used controlled parameters. They do not measure autonomous choice or justify changing adoption policy.

The working diff was `587852efe4b5`. The branch was `codex/ui-refinements`.

### EV-004

**The fast gate and upgrade checks pass after the fixes**

- **Recorded** 2026-12-19 on e4e9827, uncommitted
- **Passed** M01.CLOSE01: make ci-fast passed after the fixes with zero lint issues, 93.5% Go coverage, 314 web tests, a rebuilt binary and six repository checks. The managed copies matched. The fast gate covered the focused regressions. make test-upgrade and git diff --check passed. No release or installation was performed.

The working diff was `587852efe4b5`. The branch was `codex/ui-refinements`.

### EV-005

**A second evaluation finds all seven review findings resolved**

- **Recorded** 2026-12-19 on e4e9827, uncommitted
- **Passed** FINAL01: Three independent reviewers rechecked recovery and status, agent-facing commands, and the preview and update path. All seven findings in EVAL-001 were resolved in EVAL-002. The additional server ownership, review scope and inline font cases passed. The earlier evaluation was preserved. The refreshed review index and faber review check passed locally.

The working diff was `587852efe4b5`. The branch was `codex/ui-refinements`.
