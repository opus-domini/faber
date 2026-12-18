<!-- faber:plan v5 -->
# Implementation plan — Consistent artifact commands

> Record · en · `specs/2026-12/12-consistent-artifact-commands/plan.md`
> Requirements: `specs/2026-12/12-consistent-artifact-commands/requirements.md`
> Vocabulary: updated on 2026-12-14 by `specs/2026-12/14-one-word-per-record`. Commands, files and tests carry their current names. Decisions, results, dates and line numbers are as first written.
> Execution: [checklist and history](execution.md), separated on 2026-12-17. Earlier line references refer to the plan at `75cf984`.

## 1. Executive Summary and Target State

Apply the approved resource-first grammar to every record command. Leave the records of other specs untouched.

## 2. Architectural Decisions and Boundaries

### Decisions

#### DEC-02

**Resolve record identity once under the write lock**

- **Origin** Historical
- **Decided by** Unrecorded
- **Date** Unrecorded

Make identity resolution a single domain operation under the existing write lock. Share structural checks between dated records and numbered decisions. Keep catalog lookup in the portal and presentation in the CLI.

## 3. Impact on docs and ADRs

Align English docs, canonical skills, embedded copies and the manifest. Explain the JSON change, ID rules and exceptions in ADR 0006.

## 4. Execution Strategy and Ordering

Start with failing CLI examples, then run the repository checks and verify the installed skills in a disposable checkout. No publication or installation is in scope.

## 5. Implementation Milestones

### M01: Resolve dated identities

#### M01 Tasks

- M01.TASK01: Reuse existing slugs, reject ambiguity and support explicit dates both ways.

#### M01 Validations

- M01.VAL01 (AC-01): Run `make ci-fast` and exercise cross-day creation and failed writes.

#### M01 Closure criteria

- M01.CLOSE01: Inspect the diff and carry the date rules into M03.

### M02: Complete the command matrix

#### M02 Tasks

- M02.TASK01: Implement shared output and six missing operations with structural validation.

#### M02 Validations

- M02.VAL01 (AC-02): Exercise all twenty operations, help, dry runs and IDs with `make ci-fast`.
- M02.VAL02 (AC-03): Check localization, draft gaps, mismatches, ambiguous selectors and examples.

#### M02 Closure criteria

- M02.CLOSE01: Inspect the diff and verify existing decisions using the new commands.

### M03: Publish the contract inside the repository

#### M03 Tasks

- M03.TASK01: Synchronize help, docs, ADR, skills, templates and contract tests.

#### M03 Validations

- M03.VAL01 (AC-04): Run `make ci-full`, `make fuzz`, adoption, browser checks and local review.

#### M03 Closure criteria

- M03.CLOSE01: Verify the assembled working tree and record remaining limitations.

## 6. Final Integrated Validation

### Local

- FINAL01: Verify all four acceptance criteria and review findings against the local revision.
- FINAL02: Confirm local documentation and clean staging area.
