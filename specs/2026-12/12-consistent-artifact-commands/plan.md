<!-- faber:plan v1 -->
# Implementation plan — Consistent artifact commands

> Requirements: `specs/2026-12/12-consistent-artifact-commands/requirements.md`
> Vocabulary: updated on 2026-12-14 by `specs/2026-12/14-one-word-per-record`. Commands, files and tests carry their current names. Decisions, results, dates and line numbers are as first written.

## 1. Executive Summary and Target State

Apply the approved resource-first grammar to every record command. Leave the records of other specs untouched.

## 2. Architectural Decisions and Boundaries

Make identity resolution a single domain operation under the existing write lock. Share structural checks between dated records and numbered decisions. Keep catalog lookup in the portal and presentation in the CLI.

## 3. Impact on docs and ADRs

Align English docs, canonical skills, embedded copies and the manifest. Explain the JSON change, ID rules and exceptions in ADR 0006.

## 4. Execution Strategy and Ordering

Start with failing CLI examples, then run the repository checks and verify the installed skills in a disposable checkout. No publication or installation is in scope.

## 5. Implementation Milestones

### M01: Resolve dated identities

- [x] M01.TASK01: Reuse existing slugs, reject ambiguity and support explicit dates both ways.
- [x] M01.VAL01 (AC-01): Run `make ci-fast` and exercise cross-day creation and failed writes.
- [x] M01.CLOSE01: Inspect the diff and carry the date rules into M03.

### M02: Complete the command matrix

- [x] M02.TASK01: Implement shared output and six missing operations with structural validation.
- [x] M02.VAL01 (AC-02): Exercise all twenty operations, help, dry runs and IDs with `make ci-fast`.
- [x] M02.VAL02 (AC-03): Check localization, draft gaps, mismatches, ambiguous selectors and examples.
- [x] M02.CLOSE01: Inspect the diff and verify existing decisions using the new commands.

### M03: Publish the contract inside the repository

- [x] M03.TASK01: Synchronize help, docs, ADR, skills, templates and contract tests.
- [x] M03.VAL01 (AC-04): Run `make ci-full`, `make fuzz`, adoption, browser checks and local review.
- [x] M03.CLOSE01: Verify the assembled working tree and record remaining limitations.

## 6. Final Integrated Validation

- [x] Verify all four acceptance criteria and review findings against the local revision.
- [x] Confirm local documentation and clean staging area.

## Evidence

- 2026-12-12 · Completed M01.TASK01, M01.VAL01, M01.CLOSE01 · local · Identity diff · Cross-day reuse and ambiguity tests failed before the fix. make ci-fast passed at 88.6% with symmetric lookup, explicit date and no-write coverage. git diff --check passed.

- 2026-12-13 · Completed M02.TASK01, M02.VAL01, M02.VAL02, M02.CLOSE01 · local · Command matrix diff · Matrix tests failed before implementation. make ci-fast passed at 88.9%. All 20 operation slots, dry-run IDs, bilingual structural checks, raw reads, and diagnostics verified. Every repository decision passed adr check. git diff --check passed.

- 2026-12-13 · Completed M03.TASK01 · local · Consistency diff A · make ci-full and make test-adr test-mermaid passed. Inspected CLI reference at 1280 and 1440 pixels. Updating an adopted project changed six managed files, then none. Preserved team files and dated research. Independent review pending.

- 2026-12-13 · Reopened M01.TASK01, M01.VAL01, M01.CLOSE01 · local · Consistency diff A independent review · REV-001. An existing short slug failed validation before lookup.

- 2026-12-13 · Reopened M02.TASK01, M02.VAL01, M02.VAL02, M02.CLOSE01 · local · Consistency diff A independent review · REV-002 to REV-004. Numeric ADR slugs shadow IDs. Duplicated sections and contradictory metadata need regression tests.

- 2026-12-13 · Completed M01.TASK01, M01.VAL01, M01.CLOSE01 · local · Consistency diff B · REV-001. Lookup now precedes validation for a new name. The failing cases with existing names passed in both directions and with conflicting dates. make ci-fast and the non-empty TestExistingSpecNames run passed.

- 2026-12-13 · Completed M02.TASK01, M02.VAL01, M02.VAL02, M02.CLOSE01 · local · Consistency diff B · REV-002 through REV-004. make ci-fast passed at 88.9%. Six focused CLI tests passed. Verified every repository ADR plus a catalog with a numeric slug, correct diagnostic lines, ordered metadata and duplicate sections after appendices. git diff --check passed.

- 2026-12-13 · Completed M03.VAL01, M03.CLOSE01 · local · Consistency diff B · Independent re-evaluation APPROVED with all four criteria verified and zero open findings. make ci-full, make fuzz, make test-adr test-mermaid and desktop checks passed. Verified the five resource families with en, pt-BR and fr, concurrent writes and an adopted project with a numeric ADR slug. Local validation only. No installation or publication.
