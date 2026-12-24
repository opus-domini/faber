<!-- faber:execution v8 en -->

# Execution — consistent artifact commands

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:f4c88746eafc2d1106b2d743d3a7b759e7abc067af9c872b74b1e548b324aa2e
     plan.md sha256:bca6783f846ba8ecd83431acd55b52fc23fa5044055855fce0b585d5538cf1c9 -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Resolve dated identities | 3 of 3 | — |
| M02: Complete the command matrix | 4 of 4 | — |
| M03: Publish the contract inside the repository | 3 of 3 | — |
| FINAL: Final Validation | 2 of 2 | — |

### M01: Resolve dated identities

- [x] M01.TASK01: Reuse existing slugs, reject ambiguity and support explicit dates both ways · [EV-006](#ev-006)
- [x] M01.VAL01 (AC-01): Run `make ci-fast` and exercise cross-day creation and failed writes · [EV-006](#ev-006)
- [x] M01.CLOSE01: Inspect the diff and carry the date rules into M03 · [EV-006](#ev-006)

### M02: Complete the command matrix

- [x] M02.TASK01: Implement shared output and six missing operations with structural validation · [EV-007](#ev-007)
- [x] M02.VAL01 (AC-02): Exercise all twenty operations, help, dry runs and IDs with `make ci-fast` · [EV-007](#ev-007)
- [x] M02.VAL02 (AC-03): Check localization, draft gaps, mismatches, ambiguous selectors and examples · [EV-007](#ev-007)
- [x] M02.CLOSE01: Inspect the diff and verify existing decisions using the new commands · [EV-007](#ev-007)

### M03: Publish the contract inside the repository

- [x] M03.TASK01: Synchronize help, docs, ADR, skills, templates and contract tests · [EV-003](#ev-003)
- [x] M03.VAL01 (AC-04): Run `make ci-full`, `make fuzz`, adoption, browser checks and local review · [EV-008](#ev-008)
- [x] M03.CLOSE01: Verify the assembled working tree and record remaining limitations · [EV-008](#ev-008)

### FINAL: Final Validation

- [x] FINAL01: Verify all four acceptance criteria and review findings against the local revision · [EV-009](#ev-009)
- [x] FINAL02: Confirm local documentation and clean staging area · [EV-009](#ev-009)

## 2. Evidence

### EV-001

**Lookup across days is symmetric, with explicit dates and no writes**

- **Recorded** 2026-12-12 on Identity diff
- **Done** M01.TASK01
- **Passed** M01.VAL01, M01.CLOSE01: Cross-day reuse and ambiguity tests failed before the fix. make ci-fast passed at 88.6% with symmetric lookup, explicit date and no-write coverage. git diff --check passed.

### EV-002

**All 20 operation slots and bilingual structural checks are verified**

- **Recorded** 2026-12-13 on Command matrix diff
- **Done** M02.TASK01
- **Passed** M02.VAL01, M02.VAL02, M02.CLOSE01: Matrix tests failed before implementation. make ci-fast passed at 88.9%. All 20 operation slots, dry-run IDs, bilingual structural checks, raw reads, and diagnostics verified. Every repository decision passed adr check. git diff --check passed.

### EV-003

**Upgrading an adopted project changes six managed files, then none**

- **Recorded** 2026-12-13 on Consistency diff A
- **Done** M03.TASK01: make ci-full and make test-adr test-mermaid passed. Inspected CLI reference at 1280 and 1440 pixels. Updating an adopted project changed six managed files, then none. Preserved team files and dated research. Independent review pending.

### EV-004

**An existing short slug failed validation before lookup**

- **Recorded** 2026-12-13 on Consistency diff A independent review
- **Reopened** M01.TASK01, M01.VAL01 ([REV-001](review.md#rev-001)): REV-001. An existing short slug failed validation before lookup.
- **Also reopened** M01.CLOSE01

### EV-005

**Numeric ADR slugs shadowed IDs and duplicated sections need tests**

- **Recorded** 2026-12-13 on Consistency diff A independent review
- **Reopened** M02.TASK01, M02.VAL01, M02.VAL02 ([REV-002](review.md#rev-002), [REV-003](review.md#rev-003), [REV-004](review.md#rev-004)): REV-002 to REV-004. Numeric ADR slugs shadow IDs. Duplicated sections and contradictory metadata need regression tests.
- **Also reopened** M02.CLOSE01

### EV-006

**Lookup now runs before new-name validation for existing specs**

- **Recorded** 2026-12-13 on Consistency diff B
- **Repairs** [EV-004](#ev-004)
- **Done** M01.TASK01 ([REV-001](review.md#rev-001))
- **Passed** M01.VAL01, M01.CLOSE01: REV-001. Lookup now precedes validation for a new name. The failing cases with existing names passed in both directions and with conflicting dates. make ci-fast and the non-empty TestExistingSpecNames run passed.

### EV-007

**Numeric slugs, ordered metadata and duplicate sections are verified**

- **Recorded** 2026-12-13 on Consistency diff B
- **Repairs** [EV-005](#ev-005)
- **Done** M02.TASK01 ([REV-002](review.md#rev-002), [REV-003](review.md#rev-003), [REV-004](review.md#rev-004))
- **Passed** M02.VAL01, M02.VAL02, M02.CLOSE01: REV-002 through REV-004. make ci-fast passed at 88.9%. Six focused CLI tests passed. Verified every repository ADR plus a catalog with a numeric slug, correct diagnostic lines, ordered metadata and duplicate sections after appendices. git diff --check passed.

### EV-008

**Independent re-evaluation approved all four criteria with no open findings**

- **Recorded** 2026-12-13 on Consistency diff B
- **Passed** M03.VAL01, M03.CLOSE01

Independent re-evaluation APPROVED with all four criteria verified and zero open findings.

make ci-full, make fuzz, make test-adr test-mermaid and desktop checks passed.

Verified the five resource families with en, pt-BR and fr, concurrent writes and an adopted project with a numeric ADR slug.

Local validation only.

No installation or publication.

### EV-009

**Old marks of the final items transcribed from the original plan**

- **Recorded** 2026-12-17 on 75cf984
- **Archived** FINAL01, FINAL02: Transcribed the checked FINAL items from the original plan. No new verification or per-item run is claimed.
