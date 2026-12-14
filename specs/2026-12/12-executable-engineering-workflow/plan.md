<!-- faber:plan v1 -->
# Implementation plan — Executable engineering workflow

> Requirements: `specs/2026-12/12-executable-engineering-workflow/requirements.md`
> Vocabulary: updated on 2026-12-14 by `specs/2026-12/14-one-word-per-record`. Commands, files and tests carry their current names. Decisions, results, dates and line numbers are as first written.

## 1. Executive Summary and Target State
Deliver the five approved stages. Implement, test and review locally. The existing conversation authorizes the scope and execution of this design.

## 2. Architectural Decisions and Boundaries
### Adversarial Consensus Summary
- **Isolation Tier:** Tier 1, three independent reviews and one cross-examination.
- **Decision:** One Markdown record per phase. Share structural interpretation across read operations. Keep judgments, consent and native tests outside the CLI.
- **Rejected Alternatives:** A second state store would conflict with human edits. One command per checkbox would multiply agent calls.
- **Accepted Trade-offs and Mitigations:** Constrained machine-readable lines, free prose elsewhere. Concurrency guards and explicit unknown results take priority over convenience.
- **Residual Dissent and Falsifiers:** Prefer refusing uncertain edits over creating a second patch path. Withhold direct editing if the pilot loses unrelated bytes or misrepresents work.

## 3. Impact on docs and ADRs
ADR 0005 and workflow, command, adoption and contributor documentation describe responsibilities and evidence limits. Durable documentation is delivered in M05.

## 4. Execution Strategy and Ordering
Use the existing CLI boundary and confined writes. Inspect the Markdown syntax tree. Verify behavioral tests with the repository Makefile, then exercise real disposable projects. Re-evaluate findings on the same working diff.

## 5. Implementation Milestones

### M01: Spec records
- [x] M01.TASK01: Discover all four records and generate localized research and requirements drafts.
- [x] M01.VAL01 (AC-01): Run `make ci-fast` and exercise reuse, invalid paths and exclusivity.
- [x] M01.CLOSE01: Check scope and diff. Document spec IDs in M05.

### M02: Planning and session recovery
- [x] M02.TASK01: Generate plans and expose shared diagnostics and status.
- [x] M02.VAL01 (AC-02): Run `make ci-fast` and inspect records in an unrecognized format and code examples.
- [x] M02.CLOSE01: Check scope and diff. Document the syntax and handoff in M05.

### M03: Independent review
- [x] M03.TASK01: Create and inspect reviews and append scoped reassessments.
- [x] M03.VAL01 (AC-03): Run `make ci-fast` and verify chronology, stale writes and findings.
- [x] M03.CLOSE01: Check scope and diff. Document review responsibilities in M05.

### M04: Milestone recording pilot
- [x] M04.TASK01: Compare a single guarded batch with direct edits on temporary copies and test reopens.
- [x] M04.VAL01 (AC-04): Run `make ci-fast` and the local pilot. Check unchanged bytes, ambiguity and concurrency.
- [x] M04.CLOSE01: Record the pilot decision. Document the result in M05.

### M05: Supporting tools and integration
- [x] M05.TASK01: Add catalog and preview operations. Simplify skills and publish command capabilities in the binary.
- [x] M05.TASK02: Align the contributor map, ADR 0005, examples and desktop navigation.
- [x] M05.VAL01 (AC-05): Exercise catalog and preview cases through `make ci-fast`.
- [x] M05.VAL02 (AC-06): Run `make ci-full`, `make fuzz`, desktop checks and independent review.
- [x] M05.CLOSE01: Verify the final diff and local server. Preserve the uncommitted working tree.

## 6. Final Integrated Validation
- [x] Validate all acceptance criteria in the local scope.
- [x] Recheck after independent review and verify the local pages. No release was requested.

## Evidence

- 2026-12-12 · M01 · local · M01 working diff · `make ci-fast` passed at 86.6% coverage. Verified research-first IDs, localization, symlinks, duplicate drafts and the revised usage error for invalid IDs. `git diff --check` passed.

- 2026-12-12 · M02 · local · M02 working diff · `make ci-fast` passed at 87.3%. Inspected this spec and a free-form record, which reports an unrecognized format. Negative checks cover missing criteria, repeated IDs, ignored examples and diagnostics shared by status and checks. `git diff --check` passed.

- 2026-12-12 · M03 · local · M03 working diff · `make ci-fast` passed at 87.4%. Tested two same-day re-evaluations, CRLF prefix preservation, distinct snapshots, stale digests, unresolved blockers and pending verdicts. `git diff --check` passed.

- 2026-12-12 · Completed M04.TASK01, M04.VAL01, M04.CLOSE01 · local · M04 working diff · make ci-fast passed at 87.8%. Pilot in two plan copies: 1 batch for 3 ticks and a note vs 4 manual targets. Matched expected bytes (3 of 4427 changed plus append), one winner in 2 writers, exact preview, reopen and refusal on an unrecognized plan verified. Retain optional batches. No time or token claims.

- 2026-12-12 · Completed M05.TASK01, M05.TASK02, M05.VAL01 · local · M05 working diff A · make ci-fast, make ci-full, make fuzz, make test-adr test-mermaid passed. Checked rendered record and spec guides at 1440px. Updated the handoff assertion to match the status command. Independent review pending.

- 2026-12-12 · Reopened M05.TASK01, M05.VAL01 · local · Diff A independent review · REV-001 through REV-005 require corrections before completion.

- 2026-12-12 · Completed M05.TASK01, M05.VAL01 · local · M05 working diff B · Regression suite failed on diff A as expected. After corrections make ci-fast passed at 88.4%. Shared slug resolution, structural syntax, review follow-up, links and offline resources covered. Verified the managed file updates in an isolated adopted project with team content intact.

- 2026-12-12 · Reopened M05.TASK01, M05.VAL01 · local · Diff B independent review · REV-006 and REV-007 invalidate structural checks.

- 2026-12-12 · Completed M05.TASK01, M05.VAL01 · local · M05 working diff C · Both regression tests failed before remediation. make ci-fast passed at 88.4% after the fixes. Reproduced both cases on local record copies. Malformed task rejected, requirement references preserved.

- 2026-12-12 · Completed M05.VAL02, M05.CLOSE01 · local · M05 working diff C · make ci-full passed at 88.4%, make fuzz passed, make test-adr test-mermaid passed. Confirmed ten rendered desktop pages, a Portuguese Python demo, concurrent writers, an update and read-only discovery of the specs in other adopted repositories. Independent local review approved all six criteria with no unresolved findings. git diff --check passed, local server HTTP 200, changes unstaged.
