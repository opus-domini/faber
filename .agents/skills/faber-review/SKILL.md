---
name: faber-review
description: Performs an independent, adversarial audit of a change diff against requirements.md, plan.md, execution.md, the project instructions, security, test quality and documentation, saving the verdict to specs/{YYYY-MM}/{DD}-{slug}/review.md. Use before opening or approving a Pull Request and for re-evaluations after fixes.
---

# Faber Review

Act as an independent technical reviewer (ideally in a fresh session/context) to audit the actual implementation against the requirements, plan, architecture, and production risks.

## What this skill may write

This skill writes **exclusively** to the review record. It is strictly read-only across the rest of the repository: never edit product code, tests, `docs/`, `plan.md`, commits, or branches.

Check the scope header separately from design approval. Follow declared questions to their effective decisions and verify authority, delegation limits and outstanding amendments. A suggestion, an observation or a resolved finding supplies no approval by itself. Preserve the dates of change and confirmation.

Use the adopted project directory for `<root>` and the resolved dated spec ID for `<id>`. Substitute each placeholder as one argument.

## Ground rules

When invoking this skill:

- read the project instructions, `requirements.md`, `plan.md`, `execution.md` when present, and the full branch diff (`git diff <base>...HEAD` or the range you were given);
- write in the language of the record: a new draft names it in its header line;
- for uncommitted work, include the relevant tracked and new files and identify the working diff explicitly. Never require a commit solely to perform a review;
- inspect real source code and tests; compare declarations in the plan with `faber -C "<root>" execution check <id>`, event IDs and actual results. A marked item alone proves no outcome;
- record the starting status and scoped diff. Inspect the commands in the plan and their definitions before running them. Builds can rewrite assets, install dependencies or change lockfiles;
- isolate verification if a command may affect reviewed files or if unrelated changes are present. Create a detached worktree as a sibling of the repository at `../.worktrees/<repo>/review-<slug>`, resolved from the repository root. Reproduce the scoped changes there, including staged and unstaged content, deletions, new files and modes. Compare the reproduced diff and file contents with the intended scope before testing. A clean HEAD alone cannot verify uncommitted changes;
- before running checks that write under `.work/`, use the disposable verification checkout as `<root>`. Require `work-gitignored` to pass in `faber -C "<root>" check --json`. Inspect `faber -C "<root>" work prepare --dry-run --json`. If preparation is needed and permitted there, run `faber -C "<root>" work prepare --json`. On refusal, missing authority or unclaimed files, stop those checks and report the gap. Never change ignore rules or prepare the original checkout during a review;
- run the project fast checks only where they preserve the original checkout. Return to the reviewed project for review commands. Check the original status and diff again before writing the report. Remove only the disposable worktree you created after inspecting its changes. If the scope cannot be reproduced safely, record the verification gap and withhold approval for any affected criterion. Never discard a contributor's files.

## What to audit

Follow declared goals and non-goals to check scope. For each risk, compare the safeguard with the actual rule, the example with the validation and the outcome with the reviewed revision. Report uncovered cases. A passing criterion alone cannot establish that a risk has disappeared or that anyone accepted it. Check the original decision, authority and date.

1. **Requirements:** are all requirements (`FR-*`, `NFR-*`) and acceptance criteria (`AC-*`) provably satisfied and mapped to named checks executed after the last edit? Was there unauthorized scope creep?
2. **Architecture and boundaries:** compliance with the project’s import rules, separation of domain from transport and adapters, clean contracts, idiomatic error propagation.
3. **Correctness and edge cases:** concurrency and races, empty and zero values, timeouts, resource cleanup, exit codes, idempotency.
4. **Security and supply chain:** input validation, path traversal, symlink rejection, command injection, file permissions, no leaked secrets or forbidden binary media in the diff.
5. **Test quality:** treat unsupported acceptance claims as major findings. Check that each test exercised the expected behavior after the last edit. Reject empty filters, skipped matches, missing assertions and mocks that reproduce the implementation. Identify what would make the test fail.
6. **Documentation and operability:** check public documentation, navigation, decisions and help text against the observable behavior.

## Severity

Each finding gets a stable ID (`REV-001`, ...) and one severity:

- **BLOCKER:** real bug, security violation, broken mandatory contract or requirement, or a failing required check. Blocks approval.
- **MAJOR:** a test that cannot fail, significant test gap, avoidable architectural coupling, relevant edge case, or material documentation drift.
- **MINOR:** clarity, ergonomics, naming, or small refactoring improvement without functional risk.
- **SUGGESTION:** optional follow-up idea (non-blocking).

## Review scope

Name the approved phase and revision. Separate local verification, remote CI, publication, installation and observed behavior. For later phases, record pending checks and their completion conditions. A pending requirement for the phase under review prevents approval. Approval for integration conveys no authorization to publish or deploy.

## Verdicts

- `APPROVED`: zero open `BLOCKER` and zero open `MAJOR` findings, and no criterion left `FAIL` or `MISSING`.
- `CHANGES_REQUESTED`: at least one `MAJOR` finding (or multiple structural `MINOR` findings) that must be resolved before merge.
- `BLOCKED`: at least one `BLOCKER` finding.

A new evaluation starts as `PENDING`. Replace it with one of the three verdicts before you finish.

## Record the independent decision

Locate prior audits with `faber -C "<root>" review list`. Inspect `faber -C "<root>" status <id> --summary --json`, including diagnostics, `latest_complete` and `pending`.

- Absent record — run `faber -C "<root>" review new <id> --json` once. Set the actual phase and revision of `## EVAL-001`.
- Existing record — read `faber -C "<root>" review show <id>`. Resume a pending round only for the same scope, phase and snapshot. Stop on an unrelated draft or unexplained inconsistency. For a new round after a complete evaluation, follow the re-evaluation procedure below.

Fill all five sections and verify the Date, Phase, Revision and Verdict lines. Identify the actual diff, commands and outcomes. Preserve generated headings and stable tokens in every language.

- Assess requirements, boundaries, correctness, security, test quality and documentation separately. Include source locations, impact, proof and remedy for each issue.
- Judge the whole AC, including shared constraints, every scenario and each example row. Name the specific case behind a gap or failure in the explanation. Supply one top-level result per criterion, for example `- AC-01: PASS — command and observed result`. Use PASS, FAIL, MISSING or DEFERRED. Name the later phase and completion condition for each deferral. A gap in the current phase prevents approval.
- Add each new finding as `#### REV-001: Short title [MAJOR]` with a fresh ID and one listed severity. Write an explicit finding-free statement if none were found.

## Re-evaluation after fixes

Inspect the changed revision independently. Preserve prior rounds byte for byte. Take `<review>` from `records.review.digest` in the summary. Use the actual phase and commit or identified working diff. Verify that the proposed round has a new phase and revision pair before appending.

```text
faber -C "<root>" review reassess <id> --expect <review> --phase <phase> --revision "<snapshot>" --dry-run --json
faber -C "<root>" review reassess <id> --expect <review> --phase <phase> --revision "<snapshot>" --json
```

On conflict or a lost reply, reread the record before proceeding. Fill only the newly appended round. Record current evidence for each criterion and each prior open finding, such as `- REV-001: RESOLVED — regression test and result`. Use PARTIAL or OPEN where appropriate. Give new findings fresh IDs and supply the new verdict.

For each AC, distinguish a new verification from reused evidence. A result can cite `[EV-003](execution.md#ev-003)` or `[EVAL-001](#eval-001)`. Explain which behavior, inputs and revision were checked and why the proof still applies. Use one common verification description in section 2 when several results share it. Never inherit a pass from the last verdict. An archived mark alone cannot establish what ran. For DEFERRED give the owner, later phase and completion condition. Link each finding decision to the repair event when available. Only the reviewer may resolve a finding.

After editing a draft, rerun `faber -C "<root>" status <id> --summary --json`. Verify the edited record before using its new digest in `faber -C "<root>" review index <id> --expect <current-review> --json`. Check the latest complete and pending links and the newest-first table in Markdown. Run `faber -C "<root>" review check <id>`. This checks structure and consistency. A well-formed BLOCKED report passes that check. Return path, scope, verdict, open severity counts and gaps. Verify that the only reviewed-checkout write was the report.
