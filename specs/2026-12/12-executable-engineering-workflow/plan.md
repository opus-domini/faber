<!-- faber:plan v4 -->
# Implementation plan — Executable engineering workflow

> Record · en · `specs/2026-12/12-executable-engineering-workflow/plan.md`
> Requirements: `specs/2026-12/12-executable-engineering-workflow/requirements.md`
> Vocabulary: updated on 2026-12-14 by `specs/2026-12/14-one-word-per-record`. Commands, files and tests carry their current names. Decisions, results, dates and line numbers are as first written.
> Execution: [checklist and history](execution.md), separated on 2026-12-17. Earlier line references refer to the plan at `75cf984`.

## 1. Executive Summary and Target State
Deliver the five approved stages. Implement, test and review locally. The existing conversation authorizes the scope and execution of this design.

## 2. Architectural Decisions and Boundaries

### Decisions

#### DEC-02

**Use a single Markdown record per phase**

- **Origin** Historical
- **Decided by** Unrecorded
- **Date** Unrecorded

One Markdown record per phase. Share structural interpretation across read operations. Keep judgments, consent and native tests outside the CLI.

### Adversarial Consensus Summary
- **Isolation Tier:** Tier 1, three independent reviews and one cross-examination.
- **Decision:** See [DEC-02](#dec-02).
- **Rejected Alternatives:** A second state store would conflict with human edits. One command per checkbox would multiply agent calls.
- **Accepted Trade-offs and Mitigations:** Constrained machine-readable lines, free prose elsewhere. Concurrency guards and explicit unknown results take priority over convenience.
- **Residual Dissent and Falsifiers:** Prefer refusing uncertain edits over creating a second patch path. Withhold direct editing if the pilot loses unrelated bytes or misrepresents work.

## 3. Impact on docs and ADRs
ADR 0005 and workflow, command, adoption and contributor documentation describe responsibilities and evidence limits. Durable documentation is delivered in M05.

## 4. Execution Strategy and Ordering
Use the existing CLI boundary and confined writes. Inspect the Markdown syntax tree. Verify behavioral tests with the repository Makefile, then exercise real disposable projects. Re-evaluate findings on the same working diff.

## 5. Implementation Milestones

### M01: Spec records

#### M01 Tasks

- M01.TASK01: Discover all four records and generate localized research and requirements drafts.

#### M01 Validations

- M01.VAL01 (AC-01): Run `make ci-fast` and exercise reuse, invalid paths and exclusivity.

#### M01 Closure criteria

- M01.CLOSE01: Check scope and diff. Document spec IDs in M05.

### M02: Planning and session recovery

#### M02 Tasks

- M02.TASK01: Generate plans and expose shared diagnostics and status.

#### M02 Validations

- M02.VAL01 (AC-02): Run `make ci-fast` and inspect records in an unrecognized format and code examples.

#### M02 Closure criteria

- M02.CLOSE01: Check scope and diff. Document the syntax and handoff in M05.

### M03: Independent review

#### M03 Tasks

- M03.TASK01: Create and inspect reviews and append scoped reassessments.

#### M03 Validations

- M03.VAL01 (AC-03): Run `make ci-fast` and verify chronology, stale writes and findings.

#### M03 Closure criteria

- M03.CLOSE01: Check scope and diff. Document review responsibilities in M05.

### M04: Milestone recording pilot

#### M04 Tasks

- M04.TASK01: Compare a single guarded batch with direct edits on temporary copies and test reopens.

#### M04 Validations

- M04.VAL01 (AC-04): Run `make ci-fast` and the local pilot. Check unchanged bytes, ambiguity and concurrency.

#### M04 Closure criteria

- M04.CLOSE01: Record the pilot decision. Document the result in M05.

### M05: Supporting tools and integration

#### M05 Tasks

- M05.TASK01: Add catalog and preview operations. Simplify skills and publish command capabilities in the binary.
- M05.TASK02: Align the contributor map, ADR 0005, examples and desktop navigation.

#### M05 Validations

- M05.VAL01 (AC-05): Exercise catalog and preview cases through `make ci-fast`.
- M05.VAL02 (AC-06): Run `make ci-full`, `make fuzz`, desktop checks and independent review.

#### M05 Closure criteria

- M05.CLOSE01: Verify the final diff and local server. Preserve the uncommitted working tree.

## 6. Final Integrated Validation

### Local

- FINAL01: Validate all acceptance criteria in the local scope.
- FINAL02: Recheck after independent review and verify the local pages. No release was requested.
