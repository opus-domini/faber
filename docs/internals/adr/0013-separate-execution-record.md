# ADR 0013 — Keep execution history beside the plan

- **Status:** Accepted
- **Date:** 2026-12-17

**Amended by [ADR 0022](0022-compute-the-progress-of-an-execution.md).** Faber computes the progress from one log of entries, which no longer sit under each milestone.

**Amended by [ADR 0023](0023-compute-the-verdict-of-a-review.md).** An evaluation has no fixed sections and no pending state, and the index is now a computed verdict.

## 1. Context

In a long change, working through review findings can produce more text than the design itself. A reader opening a milestone needs to know both what was agreed and why a validation was reopened. Recording new results in the plan also changes the digest of a design that a person has already approved.

## 2. Decision

Keep the design and the declarations in `plan.md`. Give tasks, validations and closure criteria separate headings in each milestone. Give each final check a stable ID. After approval, generate `execution.md` from that plan. Link to the plan and repeat only each short title and its acceptance references beside the mark. Keep supporting detail in the plan and each milestone's evidence with that milestone. The final checks have their own section with one heading per phase.

Link criteria to the requirements they test. Separate proposed defaults, scope decisions and amendments. A compact research record can support a decision with a registered source.

Each independent evaluation has a stable ID and five sections. Its body remains in chronological order. A replaceable Markdown index above the bodies links to complete and pending evaluations and lists the newest first. Separate the guarded index write from the read-only check. Event references to findings describe why work changed. Only a reviewer can resolve a finding. A reviewer can cite shared or prior proof with a reason for its applicability to the current revision.

In the vocabulary of [ADR 0008](0008-one-word-per-record.md), `faber-execution` uses `faber execution`. Each guarded edit updates one file. An event records a completion, reopening, observation or correction. Event IDs order the history across milestones even when new text shifts source lines. A correction preserves the original and cannot silently change a mark.

## 3. Alternatives considered

A single file made a small change convenient to review, but every new verification changed the approved plan. A separate chronological log of bare IDs forced readers to switch between files to understand a checkbox. Updating marks in the plan and history elsewhere would require coordinating two writes for each verification.

## 4. Consequences

The execution record repeats a controlled part of the plan. Faber checks the descriptions, the digests of the plan and requirements, and the history behind every mark. An inconsistent record cannot claim progress. A changed baseline requires a fresh design decision before further recording. The plan uses v3 and the other four records use v2. The CLI has one reader per kind. An explicit historical conversion preserves the original assertions and distinguishes transcribed marks from verification results.

This revises the evidence rules of [ADR 0005](0005-executable-engineering-workflow.md). The interface in [ADR 0012](0012-serve-specs-on-loopback.md) links declarations to the plan and results to the execution record. A review remains scoped to its own revision.

[ADR Index](./)
