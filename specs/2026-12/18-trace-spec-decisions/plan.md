<!-- faber:plan v6 -->
# Implementation plan — trace spec decisions

> Record · en · `specs/2026-12/18-trace-spec-decisions/plan.md`
> Requirements: `specs/2026-12/18-trace-spec-decisions/requirements.md`

## 1. Executive Summary and Target State

Read one revision of the existing five records. Report the effective answer, a delegation or the condition of a deferral at the question. Present historical uncertainty and amendment confirmation separately. The header remains the human decision on the scope.

## 2. Architectural Decisions and Boundaries

### Decisions

#### DEC-04

**Recognize one version of each record**

- Affects NFR-03, NFR-04
- **Decided by** Implementer
- **Date** 2026-12-18

Use v4 for requirements and plans and keep the other markers unchanged. A single Go inspection owns IDs, locations, explicit links and effective states. Parse the top-level Markdown blocks in the numbered sections. Prose remains readable and never supplies a relationship by implication.

#### DEC-05

**Resolve links from the answering record**

- Affects FR-05, FR-06, FR-10
- **Decided by** Implementer
- **Date** 2026-12-18

Validate the questions and decisions of the requirements first. A plan may contribute answers only to bounded technical delegations. Resolve replacements by identity even after reordering. Only a consistent set contributes answers. Preserve the independent requirements check. The UI places links beside the existing reading content and keeps the source locations of the inspected declarations.

## 3. Impact on docs and ADRs

Extend ADRs 0013 and 0014 with the new format and boundary. Update the workflow templates, installed copies and digests together. Cover status, examples, Read and explicit conversion in the guides. Keep the old review prose, results and evidence as dated testimony.

## 4. Execution Strategy and Ordering

Work locally on the existing codex/ui-refinements branch. Use the owner's approval of the pattern, visual design and complete conversion on December 18. Verify the original bytes and save the inspection before conversion. Include this spec in the marker transition. Recompute only the two pins in each verified execution after checking the converted declarations. No release, installation, remote work or edits to another repository are part of the local checks.

## 5. Implementation Milestones

### M01: Recognize and validate the decision history

#### M01 Tasks

- M01.TASK01: Inspect typed entries and derive relationships, states and diagnostics in the spec package.
- M01.TASK02: Expose the inspection in command output, JSON and the generated interface contract.

#### M01 Validations

- M01.VAL01 (AC-01, AC-02, AC-03, AC-04, AC-05, AC-06, AC-09, AC-10): Exercise identity, authority and invalid histories.
  Run make test-short with new positive and negative decision cases. Require the matching focused tests to pass, including both formats and every broken link case.
- M01.VAL02 (AC-07, AC-08, AC-11, AC-14, AC-15): Distinguish disclosure, pending confirmation and execution provenance.
  Run make test-short. Check CLI and API inspection against the same facts, including observation and stale digests.

#### M01 Closure criteria

- M01.CLOSE01: Verify inspection, report and contract tests pass together on the new format.

### M02: Present the choices in Read

#### M02 Tasks

- M02.TASK01: Render linked declarations with localized labels, outstanding choices and source navigation.
- M02.TASK02: Support previews, reverse links, focus return and responsive layouts in both themes.

#### M02 Validations

- M02.VAL01 (AC-11, AC-12, AC-13): Follow the real links and exercise narrow and wide reading.
  Run make web-check and make test-ui. Check the built interface at 360 and 1309 CSS pixels in light, dark and system modes. Check missing and hostile data, focus return and existing evidence navigation.

#### M02 Closure criteria

- M02.CLOSE01: Verify the integrated reader exposes no invented state and preserves source navigation.

### M03: Convert all historical records and teach the format

#### M03 Tasks

- M03.TASK01: Convert all dated requirements and plans with verified baselines and preserved history.
- M03.TASK02: Update the shared harness, decision catalog and living guides.

#### M03 Validations

- M03.VAL01 (AC-07, AC-08, AC-09, AC-14, AC-16): Compare the complete history before and after explicit conversion.
  Run faber status --json on each spec. Reject a mismatched starting digest. Compare marks, declarations, prior wording, event histories, findings and evaluations.
- M03.VAL02 (AC-15, AC-17): Verify the documented workflow and the adopted files.
  Run make docs-check, faber docs check and make self-check. Exercise both draft forms and an observed confirmation.

#### M03 Closure criteria

- M03.CLOSE01: Verify the converted records, architecture decision and installed workflow agree.

## 6. Final Integrated Validation

### Local

- FINAL01: Run make ci-fast and verify the final local diff and working tree.
- FINAL02: Run make test-ui and recheck the converted records and the built interface.
