<!-- faber:execution v7 en -->
# Execution — consistent artifact commands

- **Plan** [plan.md](plan.md)
- **Requirements** [requirements.md](requirements.md)

<!-- faber:baseline
     plan.md sha256:9ebf29bfd0efb3f42de1ec644332e60d97adcfaf6551b7ffdf54eeece20ed4e6
     requirements.md sha256:5facf346d2796efb5d7b54ee7027c6ae1077b73ea39af131582f63a706e2cf34 -->

## M01: Resolve dated identities

### Tasks

- [x] [M01.TASK01](plan.md#m01-tasks) Reuse existing slugs, reject ambiguity and support explicit dates both ways.

### Validations

- [x] [M01.VAL01](plan.md#m01-validations) Run `make ci-fast` and exercise cross-day creation and failed writes. (AC-01)

### Closure criteria

- [x] [M01.CLOSE01](plan.md#m01-closure-criteria) Inspect the diff and carry the date rules into M03.

### Evidence

#### EV-001

**Completed** `M01.TASK01`, `M01.VAL01`, `M01.CLOSE01`

_2026-12-12 · local · Identity diff_

Cross-day reuse and ambiguity tests failed before the fix. make ci-fast passed at 88.6% with symmetric lookup, explicit date and no-write coverage. git diff --check passed.

#### EV-004

**Reopened** `M01.TASK01`, `M01.VAL01`, `M01.CLOSE01`

_2026-12-13 · local · Consistency diff A independent review_

**Findings** REV-001

REV-001. An existing short slug failed validation before lookup.

#### EV-006

**Completed** `M01.TASK01`, `M01.VAL01`, `M01.CLOSE01`

_2026-12-13 · local · Consistency diff B_

**Findings** REV-001

REV-001. Lookup now precedes validation for a new name. The failing cases with existing names passed in both directions and with conflicting dates. make ci-fast and the non-empty TestExistingSpecNames run passed.

## M02: Complete the command matrix

### Tasks

- [x] [M02.TASK01](plan.md#m02-tasks) Implement shared output and six missing operations with structural validation.

### Validations

- [x] [M02.VAL01](plan.md#m02-validations) Exercise all twenty operations, help, dry runs and IDs with `make ci-fast`. (AC-02)
- [x] [M02.VAL02](plan.md#m02-validations) Check localization, draft gaps, mismatches, ambiguous selectors and examples. (AC-03)

### Closure criteria

- [x] [M02.CLOSE01](plan.md#m02-closure-criteria) Inspect the diff and verify existing decisions using the new commands.

### Evidence

#### EV-002

**Completed** `M02.TASK01`, `M02.VAL01`, `M02.VAL02`, `M02.CLOSE01`

_2026-12-13 · local · Command matrix diff_

Matrix tests failed before implementation. make ci-fast passed at 88.9%. All 20 operation slots, dry-run IDs, bilingual structural checks, raw reads, and diagnostics verified. Every repository decision passed adr check. git diff --check passed.

#### EV-005

**Reopened** `M02.TASK01`, `M02.VAL01`, `M02.VAL02`, `M02.CLOSE01`

_2026-12-13 · local · Consistency diff A independent review_

**Findings** REV-002, REV-003, REV-004

REV-002 to REV-004. Numeric ADR slugs shadow IDs. Duplicated sections and contradictory metadata need regression tests.

#### EV-007

**Completed** `M02.TASK01`, `M02.VAL01`, `M02.VAL02`, `M02.CLOSE01`

_2026-12-13 · local · Consistency diff B_

**Findings** REV-002, REV-003, REV-004

REV-002 through REV-004. make ci-fast passed at 88.9%. Six focused CLI tests passed. Verified every repository ADR plus a catalog with a numeric slug, correct diagnostic lines, ordered metadata and duplicate sections after appendices. git diff --check passed.

## M03: Publish the contract inside the repository

### Tasks

- [x] [M03.TASK01](plan.md#m03-tasks) Synchronize help, docs, ADR, skills, templates and contract tests.

### Validations

- [x] [M03.VAL01](plan.md#m03-validations) Run `make ci-full`, `make fuzz`, adoption, browser checks and local review. (AC-04)

### Closure criteria

- [x] [M03.CLOSE01](plan.md#m03-closure-criteria) Verify the assembled working tree and record remaining limitations.

### Evidence

#### EV-003

**Completed** `M03.TASK01`

_2026-12-13 · local · Consistency diff A_

make ci-full and make test-adr test-mermaid passed. Inspected CLI reference at 1280 and 1440 pixels. Updating an adopted project changed six managed files, then none. Preserved team files and dated research. Independent review pending.

#### EV-008

**Completed** `M03.VAL01`, `M03.CLOSE01`

_2026-12-13 · local · Consistency diff B_

Independent re-evaluation APPROVED with all four criteria verified and zero open findings.

make ci-full, make fuzz, make test-adr test-mermaid and desktop checks passed.

Verified the five resource families with en, pt-BR and fr, concurrent writes and an adopted project with a numeric ADR slug.

Local validation only.

No installation or publication.

## FINAL: Final Integrated Validation

### Local

- [x] [FINAL01](plan.md#local) Verify all four acceptance criteria and review findings against the local revision.
- [x] [FINAL02](plan.md#local) Confirm local documentation and clean staging area.

### Evidence

#### EV-009

**Archived** `FINAL01`, `FINAL02`

_2026-12-17 · archive · 75cf984_

Transcribed the checked FINAL items from the original plan. No new verification or per-item run is claimed.
