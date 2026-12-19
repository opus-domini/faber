<!-- faber:plan v5 -->
# Implementation plan — verify installed skill commands

> Record · en · `specs/2026-12/19-verify-installed-skill-commands/plan.md`
> Requirements: `specs/2026-12/19-verify-installed-skill-commands/requirements.md`

## 1. Executive Summary and Target State

Ship complete operations for the eight skills and exercise them as installed. A successful write must remain observable within the documented limits.

## 2. Architectural Decisions and Boundaries

Keep candidate and observation semantics in the spec package. Measure the encoded responses in the CLI before any write. Reuse the report and its summary for focused status. Check HTML in the portal with confined file reads and remove the embedded shell guard.

## 3. Impact on docs and ADRs

Update the command reference, managed file inventory, guide and examples with the implementation. Preserve the existing ownership and authority model.

## 4. Execution Strategy and Ordering

On codex/ui-refinements, verify recovery first. Then implement the read and preview checks before updating the distributed skills, examples and contract tests. Use an adopted project and verify state transitions without running shell text from Markdown.

## 5. Implementation Milestones

### M01: Verify the command contract installed in a project

#### M01 Tasks

- M01.TASK01: Enforce the recovery budget and expose session and rule coverage facts.
- M01.TASK02: Verify source and local references in Go and retire the shipped script.
- M01.TASK03: Ship all eight instruction sets with complete calls and execute their examples in tests.

#### M01 Validations

- M01.VAL01 (AC-01): Check whole edit sequences, size boundaries and missing receipts.
- M01.VAL02 (AC-02): Verify installed examples and failure paths on isolated projects.
- M01.VAL03 (AC-03): Compare coverage, open work and verdicts to the full inspection.
- M01.VAL04 (AC-04): Verify source, offline resource confinement and adoption updates.

#### M01 Closure criteria

- M01.CLOSE01: Pass the fast gate and verify that managed copies agree.

## 6. Final Integrated Validation

### Local

- FINAL01: Review the working diff from independent perspectives and verify the review record.
