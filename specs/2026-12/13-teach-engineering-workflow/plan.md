<!-- faber:plan v1 -->
# Implementation plan — Teach a portable engineering workflow

> Requirements: `specs/2026-12/13-teach-engineering-workflow/requirements.md`
> Vocabulary: updated on 2026-12-14 by `specs/2026-12/14-one-word-per-record`. Commands, files and tests carry their current names. Decisions, results, dates and line numbers are as first written.

## 1. Executive Summary and Target State

Teach one engineering decision across roles. Keep adoption simple and the worked laboratory optional.

## 2. Architectural Decisions and Boundaries

### Adversarial Consensus Summary

- **Isolation Tier:** Tier 1. Six independent contexts in two waves reviewed entry, teaching, agent portability, visual interaction, engineering evidence and editorial economy. Each participated in one cross-examination.
- **Decision:** Keep the established routes. Use a runnable example for the rule and a separate example for integrated review. Put the agent handoff in Sessions.
- **Rejected Alternatives:** A stack-specific service would burden the first exercise. A new approval file or handoff page would compete with the actual decision and plan.
- **Accepted Trade-offs and Mitigations:** Check published Markdown with the CLI. Reuse the portal's time ruler and pairs. Test keyboard access and real desktop rendering.
- **Residual Dissent and Falsifiers:** Three instants could be independent criteria. Group them under one rule and reserve the second criterion for agreement between consumers. Reconsider if a cold reader cannot identify that work.

## 3. Impact on docs and ADRs

The product and command contract are unchanged. Apply existing decisions 0001, 0003, 0005 and 0006. Keep shared portal assets synchronized and guidance scoped to the project that owns each check.

## 4. Execution Strategy and Ordering

The user authorized applying the consensus and local commits. Check examples in disposable repositories, then preview on desktop and verify the final tree. Keep the local server available.

## 5. Implementation Milestones

### M01: Teach a verifiable workflow

- [x] M01.TASK01: Replace the circular path with a worked rule, plan, handoff and review.
- [x] M01.TASK02: Align entry, operations, agent instructions and ownership with the actual CLI.
- [x] M01.VAL01 (AC-01): Run the examples, negative controls and the documentation contract tests.
- [x] M01.VAL02 (AC-02): Check the isolated rule and a fresh reader's interpretation of open work.
- [x] M01.CLOSE01: Inspect the resulting reading paths and run make ci-fast.

### M02: Verify the desktop experience

- [x] M02.TASK01: Make navigation accessible and verify shared assets and routes.
- [x] M02.VAL01 (AC-03): Check lesson layout, keyboard handoff and the existing browser exercises.
- [x] M02.VAL02 (AC-04): Run CLI checks, make ci-full and an independent local review.
- [x] M02.CLOSE01: Confirm navigation, tests, tracked files and local documentation.

## 6. Final Integrated Validation

- [x] Review all four criteria and any remediation.
- [x] Verify the staged scope, local documentation and final commit series.

## Evidence

- 2026-12-13 · Completed M01.TASK01, M01.TASK02, M01.VAL01, M01.VAL02, M01.CLOSE01 · local · Workflow guide diff · make ci-fast passed at 88.9% with TestDocumentedWorkflow. Direct lab run accepted three times, rejected the inclusive mutation at noon, and passed after restoration. A fresh read-only agent identified AC-02 and missing authorization with only the disposable repository. Links and sidebar passed. git diff --check passed.

- 2026-12-13 · Completed M02.TASK01, M02.VAL01 · local · Guide diff A · make test-adr test-mermaid passed with keyboard and desktop controls. 24 article routes passed at 1280 and 1440 with no measured overflow. The source matched the rendered examples. Tested focus and current-page navigation in new English and pt-BR portals. make ci-full passed at 88.9%. Independent review pending.

- 2026-12-13 · Completed M02.VAL02, M02.CLOSE01 · local · Guide diff A, final pass · Independent review APPROVED, four criteria passed and no findings. Verified local CLI and browser checks, make ci-full, 11 rendered examples, and the guide series against the reviewed files. Repeated the first isolated fast gate after a transient lint lock, then verified each commit with make ci-fast. No publication or installation.
