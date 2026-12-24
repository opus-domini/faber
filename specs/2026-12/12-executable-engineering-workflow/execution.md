<!-- faber:execution v8 en -->

# Execution — executable engineering workflow

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:a8ced1a0f114f1fe2e72e3e994467d56a10123cb44cdcb247f6ff194cf8403b2
     plan.md sha256:8a88c03faf232430dac18b1a44da2aabfc0559fc3d800c7edb07a7d142027977 -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Spec records | 3 of 3 | — |
| M02: Planning and session recovery | 3 of 3 | — |
| M03: Independent review | 3 of 3 | — |
| M04: Milestone recording pilot | 3 of 3 | — |
| M05: Supporting tools and integration | 5 of 5 | — |
| FINAL: Final Validation | 2 of 2 | — |

### M01: Spec records

- [x] M01.TASK01: Discover all four records and generate localized research and requirements drafts · [EV-011](#ev-011)
- [x] M01.VAL01 (AC-01): Run `make ci-fast` and exercise reuse, invalid paths and exclusivity · [EV-011](#ev-011)
- [x] M01.CLOSE01: Check scope and diff. Document spec IDs in M05 · [EV-011](#ev-011)

### M02: Planning and session recovery

- [x] M02.TASK01: Generate plans and expose shared diagnostics and status · [EV-012](#ev-012)
- [x] M02.VAL01 (AC-02): Run `make ci-fast` and inspect records in an unrecognized format and code examples · [EV-012](#ev-012)
- [x] M02.CLOSE01: Check scope and diff. Document the syntax and handoff in M05 · [EV-012](#ev-012)

### M03: Independent review

- [x] M03.TASK01: Create and inspect reviews and append scoped reassessments · [EV-013](#ev-013)
- [x] M03.VAL01 (AC-03): Run `make ci-fast` and verify chronology, stale writes and findings · [EV-013](#ev-013)
- [x] M03.CLOSE01: Check scope and diff. Document review responsibilities in M05 · [EV-013](#ev-013)

### M04: Milestone recording pilot

- [x] M04.TASK01: Compare a single guarded batch with direct edits on temporary copies and test reopens · [EV-004](#ev-004)
- [x] M04.VAL01 (AC-04): Run `make ci-fast` and the local pilot. Check unchanged bytes, ambiguity and concurrency · [EV-004](#ev-004)
- [x] M04.CLOSE01: Record the pilot decision. Document the result in M05 · [EV-004](#ev-004)

### M05: Supporting tools and integration

- [x] M05.TASK01: Add catalog and preview operations. Simplify skills and publish command capabilities in the binary · [EV-009](#ev-009)
- [x] M05.TASK02: Align the contributor map, ADR 0005, examples and desktop navigation · [EV-005](#ev-005)
- [x] M05.VAL01 (AC-05): Exercise catalog and preview cases through `make ci-fast` · [EV-009](#ev-009)
- [x] M05.VAL02 (AC-06): Run `make ci-full`, `make fuzz`, desktop checks and independent review · [EV-010](#ev-010)
- [x] M05.CLOSE01: Verify the final diff and local server. Preserve the uncommitted working tree · [EV-010](#ev-010)

### FINAL: Final Validation

- [x] FINAL01: Validate all acceptance criteria in the local scope · [EV-014](#ev-014)
- [x] FINAL02: Recheck after independent review and verify the local pages. No release was requested · [EV-014](#ev-014)

## 2. Evidence

### EV-001

**Research-first IDs, localization, symlinks and duplicate drafts are verified**

- **Recorded** 2026-12-12 on M01 working diff
- **Observed** M01: M01: `make ci-fast` passed at 86.6% coverage. Verified research-first IDs, localization, symlinks, duplicate drafts and the revised usage error for invalid IDs. `git diff --check` passed.

### EV-002

**Inspection and shared diagnostics pass the negative checks on records**

- **Recorded** 2026-12-12 on M02 working diff
- **Observed** M02: M02: `make ci-fast` passed at 87.3%. Inspected this spec and a free-form record, which reports an unrecognized format. Negative checks cover missing criteria, repeated IDs, ignored examples and diagnostics shared by status and checks. `git diff --check` passed.

### EV-003

**Same-day re-evaluations keep the CRLF prefix and distinct snapshots**

- **Recorded** 2026-12-12 on M03 working diff
- **Observed** M03: M03: `make ci-fast` passed at 87.4%. Tested two same-day re-evaluations, CRLF prefix preservation, distinct snapshots, stale digests, unresolved blockers and pending verdicts. `git diff --check` passed.

### EV-004

**Pilot used one batch instead of four manual targets, so batches stay optional**

- **Recorded** 2026-12-12 on M04 working diff
- **Done** M04.TASK01
- **Passed** M04.VAL01, M04.CLOSE01: make ci-fast passed at 87.8%. Pilot in two plan copies: 1 batch for 3 ticks and a note vs 4 manual targets. Matched expected bytes (3 of 4427 changed plus append), one winner in 2 writers, exact preview, reopen and refusal on an unrecognized plan verified. Retain optional batches. No time or token claims.

### EV-005

**Checks and rendered record and spec guides pass, independent review pending**

- **Recorded** 2026-12-12 on M05 working diff A
- **Done** M05.TASK01, M05.TASK02
- **Passed** M05.VAL01: make ci-fast, make ci-full, make fuzz, make test-adr test-mermaid passed. Checked rendered record and spec guides at 1440px. Updated the handoff assertion to match the status command. Independent review pending.

### EV-006

**Five review findings require corrections before completion**

- **Recorded** 2026-12-12 on Diff A independent review
- **Reopened** M05.TASK01, M05.VAL01 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003), [REV-004](review.md#rev-004), [REV-005](review.md#rev-005)): REV-001 through REV-005 require corrections before completion.

### EV-007

**Review corrections pass and managed updates keep team content**

- **Recorded** 2026-12-12 on M05 working diff B
- **Repairs** [EV-006](#ev-006)
- **Done** M05.TASK01 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003), [REV-004](review.md#rev-004), [REV-005](review.md#rev-005))
- **Passed** M05.VAL01: Regression suite failed on diff A as expected. After corrections make ci-fast passed at 88.4%. Shared slug resolution, structural syntax, review follow-up, links and offline resources covered. Verified the managed file updates in an isolated adopted project with team content intact.

### EV-008

**Two review findings invalidate the structural checks**

- **Recorded** 2026-12-12 on Diff B independent review
- **Reopened** M05.TASK01, M05.VAL01 ([REV-006](review.md#rev-006), [REV-007](review.md#rev-007)): REV-006 and REV-007 invalidate structural checks.

### EV-009

**Malformed task is rejected and requirement references are preserved**

- **Recorded** 2026-12-12 on M05 working diff C
- **Repairs** [EV-008](#ev-008)
- **Done** M05.TASK01 ([REV-006](review.md#rev-006), [REV-007](review.md#rev-007))
- **Passed** M05.VAL01: Both regression tests failed before remediation. make ci-fast passed at 88.4% after the fixes. Reproduced both cases on local record copies. Malformed task rejected, requirement references preserved.

### EV-010

**Independent local review approved all six criteria with no open findings**

- **Recorded** 2026-12-12 on M05 working diff C
- **Passed** M05.VAL02, M05.CLOSE01

make ci-full passed at 88.4%, make fuzz passed, make test-adr test-mermaid passed.

Confirmed ten rendered desktop pages, a Portuguese Python demo, concurrent writers, an update and read-only discovery of the specs in other adopted repositories.

Independent local review approved all six criteria with no unresolved findings. git diff --check passed, local server HTTP 200, changes unstaged.

### EV-011

**Old marks of milestone 1 transcribed from the original plan**

- **Recorded** 2026-12-17 on 75cf984
- **Archived** M01.TASK01, M01.VAL01, M01.CLOSE01: Transcribed the checked M01 items from the original plan. No new verification or per-item run is claimed.

### EV-012

**Old marks of milestone 2 transcribed from the original plan**

- **Recorded** 2026-12-17 on 75cf984
- **Archived** M02.TASK01, M02.VAL01, M02.CLOSE01: Transcribed the checked M02 items from the original plan. No new verification or per-item run is claimed.

### EV-013

**Old marks of milestone 3 transcribed from the original plan**

- **Recorded** 2026-12-17 on 75cf984
- **Archived** M03.TASK01, M03.VAL01, M03.CLOSE01: Transcribed the checked M03 items from the original plan. No new verification or per-item run is claimed.

### EV-014

**Old marks of the final items transcribed from the original plan**

- **Recorded** 2026-12-17 on 75cf984
- **Archived** FINAL01, FINAL02: Transcribed the checked FINAL items from the original plan. No new verification or per-item run is claimed.
