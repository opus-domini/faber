<!-- faber:execution v7 en -->
# Execution — executable engineering workflow

- **Plan** [plan.md](plan.md)
- **Requirements** [requirements.md](requirements.md)

<!-- faber:baseline
     plan.md sha256:ffa2e08fa6bacfb047d4187cdae799f63c183319c1243d1962e69c8ce4a9c244
     requirements.md sha256:7e52dc6ed2458b6c21ab7f00f284850110f1ed8684a3aab02c98933da94a746c -->

## M01: Spec records

### Tasks

- [x] [M01.TASK01](plan.md#m01-tasks) Discover all four records and generate localized research and requirements drafts.

### Validations

- [x] [M01.VAL01](plan.md#m01-validations) Run `make ci-fast` and exercise reuse, invalid paths and exclusivity. (AC-01)

### Closure criteria

- [x] [M01.CLOSE01](plan.md#m01-closure-criteria) Check scope and diff. Document spec IDs in M05.

### Evidence

#### EV-001

**Observed**

_2026-12-12 · local · M01 working diff_

M01: `make ci-fast` passed at 86.6% coverage. Verified research-first IDs, localization, symlinks, duplicate drafts and the revised usage error for invalid IDs. `git diff --check` passed.

#### EV-011

**Archived** `M01.TASK01`, `M01.VAL01`, `M01.CLOSE01`

_2026-12-17 · archive · 75cf984_

Transcribed the checked M01 items from the original plan. No new verification or per-item run is claimed.

## M02: Planning and session recovery

### Tasks

- [x] [M02.TASK01](plan.md#m02-tasks) Generate plans and expose shared diagnostics and status.

### Validations

- [x] [M02.VAL01](plan.md#m02-validations) Run `make ci-fast` and inspect records in an unrecognized format and code examples. (AC-02)

### Closure criteria

- [x] [M02.CLOSE01](plan.md#m02-closure-criteria) Check scope and diff. Document the syntax and handoff in M05.

### Evidence

#### EV-002

**Observed**

_2026-12-12 · local · M02 working diff_

M02: `make ci-fast` passed at 87.3%. Inspected this spec and a free-form record, which reports an unrecognized format. Negative checks cover missing criteria, repeated IDs, ignored examples and diagnostics shared by status and checks. `git diff --check` passed.

#### EV-012

**Archived** `M02.TASK01`, `M02.VAL01`, `M02.CLOSE01`

_2026-12-17 · archive · 75cf984_

Transcribed the checked M02 items from the original plan. No new verification or per-item run is claimed.

## M03: Independent review

### Tasks

- [x] [M03.TASK01](plan.md#m03-tasks) Create and inspect reviews and append scoped reassessments.

### Validations

- [x] [M03.VAL01](plan.md#m03-validations) Run `make ci-fast` and verify chronology, stale writes and findings. (AC-03)

### Closure criteria

- [x] [M03.CLOSE01](plan.md#m03-closure-criteria) Check scope and diff. Document review responsibilities in M05.

### Evidence

#### EV-003

**Observed**

_2026-12-12 · local · M03 working diff_

M03: `make ci-fast` passed at 87.4%. Tested two same-day re-evaluations, CRLF prefix preservation, distinct snapshots, stale digests, unresolved blockers and pending verdicts. `git diff --check` passed.

#### EV-013

**Archived** `M03.TASK01`, `M03.VAL01`, `M03.CLOSE01`

_2026-12-17 · archive · 75cf984_

Transcribed the checked M03 items from the original plan. No new verification or per-item run is claimed.

## M04: Milestone recording pilot

### Tasks

- [x] [M04.TASK01](plan.md#m04-tasks) Compare a single guarded batch with direct edits on temporary copies and test reopens.

### Validations

- [x] [M04.VAL01](plan.md#m04-validations) Run `make ci-fast` and the local pilot. Check unchanged bytes, ambiguity and concurrency. (AC-04)

### Closure criteria

- [x] [M04.CLOSE01](plan.md#m04-closure-criteria) Record the pilot decision. Document the result in M05.

### Evidence

#### EV-004

**Completed** `M04.TASK01`, `M04.VAL01`, `M04.CLOSE01`

_2026-12-12 · local · M04 working diff_

make ci-fast passed at 87.8%. Pilot in two plan copies: 1 batch for 3 ticks and a note vs 4 manual targets. Matched expected bytes (3 of 4427 changed plus append), one winner in 2 writers, exact preview, reopen and refusal on an unrecognized plan verified. Retain optional batches. No time or token claims.

## M05: Supporting tools and integration

### Tasks

- [x] [M05.TASK01](plan.md#m05-tasks) Add catalog and preview operations. Simplify skills and publish command capabilities in the binary.
- [x] [M05.TASK02](plan.md#m05-tasks) Align the contributor map, ADR 0005, examples and desktop navigation.

### Validations

- [x] [M05.VAL01](plan.md#m05-validations) Exercise catalog and preview cases through `make ci-fast`. (AC-05)
- [x] [M05.VAL02](plan.md#m05-validations) Run `make ci-full`, `make fuzz`, desktop checks and independent review. (AC-06)

### Closure criteria

- [x] [M05.CLOSE01](plan.md#m05-closure-criteria) Verify the final diff and local server. Preserve the uncommitted working tree.

### Evidence

#### EV-005

**Completed** `M05.TASK01`, `M05.TASK02`, `M05.VAL01`

_2026-12-12 · local · M05 working diff A_

make ci-fast, make ci-full, make fuzz, make test-adr test-mermaid passed. Checked rendered record and spec guides at 1440px. Updated the handoff assertion to match the status command. Independent review pending.

#### EV-006

**Reopened** `M05.TASK01`, `M05.VAL01`

_2026-12-12 · local · Diff A independent review_

**Findings** REV-001, REV-002, REV-003, REV-004, REV-005

REV-001 through REV-005 require corrections before completion.

#### EV-007

**Completed** `M05.TASK01`, `M05.VAL01`

_2026-12-12 · local · M05 working diff B_

**Findings** REV-001, REV-002, REV-003, REV-004, REV-005

Regression suite failed on diff A as expected. After corrections make ci-fast passed at 88.4%. Shared slug resolution, structural syntax, review follow-up, links and offline resources covered. Verified the managed file updates in an isolated adopted project with team content intact.

#### EV-008

**Reopened** `M05.TASK01`, `M05.VAL01`

_2026-12-12 · local · Diff B independent review_

**Findings** REV-006, REV-007

REV-006 and REV-007 invalidate structural checks.

#### EV-009

**Completed** `M05.TASK01`, `M05.VAL01`

_2026-12-12 · local · M05 working diff C_

**Findings** REV-006, REV-007

Both regression tests failed before remediation. make ci-fast passed at 88.4% after the fixes. Reproduced both cases on local record copies. Malformed task rejected, requirement references preserved.

#### EV-010

**Completed** `M05.VAL02`, `M05.CLOSE01`

_2026-12-12 · local · M05 working diff C_

make ci-full passed at 88.4%, make fuzz passed, make test-adr test-mermaid passed.

Confirmed ten rendered desktop pages, a Portuguese Python demo, concurrent writers, an update and read-only discovery of the specs in other adopted repositories.

Independent local review approved all six criteria with no unresolved findings. git diff --check passed, local server HTTP 200, changes unstaged.

## FINAL: Final Integrated Validation

### Local

- [x] [FINAL01](plan.md#local) Validate all acceptance criteria in the local scope.
- [x] [FINAL02](plan.md#local) Recheck after independent review and verify the local pages. No release was requested.

### Evidence

#### EV-014

**Archived** `FINAL01`, `FINAL02`

_2026-12-17 · archive · 75cf984_

Transcribed the checked FINAL items from the original plan. No new verification or per-item run is claimed.
