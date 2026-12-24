---
name: faber-review
description: Performs an independent, adversarial audit of a change diff against requirements.md, plan.md, execution.md, the project instructions, security, test quality and documentation, saving the verdict to specs/{YYYY-MM}/{DD}-{slug}/review.md. Use before opening or approving a Pull Request and for re-evaluations after fixes.
---

# Faber Review

Act as an independent technical reviewer (ideally in a fresh session/context) to audit the actual implementation against the requirements, plan, architecture, and production risks.

## Check support before opening the project

Run `faber version --json` alone first. Check each needed command in `capabilities`. For focused reads and authoring, require protocol 1 in `authoring.limits.version` and the matching role, command, subject, action, phase and fields in `authoring.operations`. If support is missing or uncertain, report the gap and stop before project access, including help and read-only probes. Never edit `review.md` by hand, and never substitute a direct edit after a refusal: its first section is computed and its evaluations are history.

Each operation has its own default. Use the commands below for `default: true`. A row with `default: false` needs explicit opt-in for that operation on this task. A capability, a passing check or an approved plan gives no independent review authority. Neither does a request from the implementer to close a finding.

## What this skill may write

This skill writes **exclusively** to the review record. It is strictly read-only across the rest of the repository: never edit product code, tests, `docs/`, `plan.md`, commits, or branches.

Check the `Status` of the requirements separately from that of the plan. Follow declared questions to their effective decisions and verify authority, delegation limits and outstanding amendments. A suggestion, an observation or a resolved finding supplies no approval by itself. Preserve the dates of change and confirmation.

Use the adopted project directory for `<root>` and the resolved dated spec ID for `<id>`. Substitute each placeholder as one argument.

## Inspect a review

For a lookup, choose the narrowest relevant command. The index says where everything stands: each evaluation, each finding with the last word about it, and each criterion with the evaluation that checked it. Then select one evaluation, finding or criterion.

```text
faber -C "<root>" review show <id> --index --json
faber -C "<root>" review show <id> --item <subject> --json
```

Check the path, digest and selected ID. A finding or a criterion comes with every line that an evaluation wrote about it. If the record is invalid, report the diagnostic and withhold conclusions.

## Ground rules for an independent audit

When conducting an independent audit, follow these steps.

- before you read anything, keep `project` from `faber -C "<root>" status <id> --summary --json`. It names the revision, the content of the project and the last entry of evidence. The evaluation covers exactly that;
- read the project instructions, `requirements.md`, `plan.md`, `execution.md` when present, and the full branch diff (`git diff <base>...HEAD` or the range you were given);
- write in the language of the record: the first line of a new draft names it;
- for uncommitted work, include the relevant tracked and new files and identify the working diff explicitly. Never require a commit solely to perform a review;
- inspect real source code and tests; compare declarations in the plan with `faber -C "<root>" execution check <id>`, the entries of evidence, the limits that still stand and the actual results. A marked item alone proves no outcome;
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

Separate local verification, remote CI, publication, installation and observed behavior. Whatever you did not check is a `limit`, one line for each thing: a platform, a phase, a scenario, a tool that was missing. A reader sees the limits next to the verdict, so an approval without them claims that you checked everything. Work that belongs to a later phase is `defer`, with the phase and its completion condition. Approval for integration conveys no authorization to publish or deploy.

## Verdicts

- `APPROVED`: zero open `BLOCKER` and zero open `MAJOR` findings, no failed criterion and none without proof.
- `CHANGES_REQUESTED`: at least one open `MAJOR` finding, or two or more `MINOR` findings that must be resolved before merge.
- `BLOCKED`: at least one open `BLOCKER` finding.

The verdict is yours. Faber refuses one that contradicts your own findings and results.

## Record the independent decision

Without an ID, find the review with `faber -C "<root>" review list`. Inspect `faber -C "<root>" status <id> --summary --json`, including diagnostics, `latest_evaluation` and `next_finding`.

- Absent record: opening a review closes scope and design edits, approvals and research edits immediately. A review of pending requirements is possible. Confirm this is the intended point to freeze them and creation is authorized. Run `faber -C "<root>" review new <id> --json` once.
- Existing record: read `faber -C "<root>" review show <id>`. Each new evaluation comes after the others and never changes them.

Finish the audit before you write. One command records a whole evaluation, so there is no draft to resume. Supply one JSON array on stdin. `title` states the result in one line that a person understands without the rest. Each other operation is one line or one passage of the evaluation.

```json
[
  {"op": "title", "text": "A request at the deadline is still accepted"},
  {"op": "verdict", "text": "BLOCKED"},
  {"op": "limit", "text": "One time zone. The two callers were read and not run."},
  {"op": "finding", "ids": ["REV-001"], "severity": "BLOCKER", "title": "The deadline itself is accepted", "where": "`expiry.sh:3`", "text": "A request at noon returns 0. AC-01 asks for a refusal at the deadline.", "fix": "Refuse when the hour is equal, and test noon."},
  {"op": "fail", "ids": ["AC-01"], "findings": ["REV-001"], "text": "The request at noon was accepted. EV-001 tested 11:59 and 12:01 only."},
  {"op": "pass", "ids": ["AC-02"], "text": "A hold from the day before expired."},
  {"op": "checks", "text": "I ran `sh expiry-check.sh` at 11:59, 12:00 and 12:01, and read the diff of `expiry.sh`."}
]
```

| Operation | When |
| --- | --- |
| `limit` | Something that this evaluation does not cover, one operation for each. An open finding that you did not look at is one: name it. |
| `finding` | A new problem. Give the next number, one severity, the location, the proof with its impact, and the fix. |
| `resolve`, `partial`, `open` | You checked an earlier finding. Say what you ran or read, and name the entry of the repair. Only the reviewer resolves a finding, and a resolved one takes no other word. If someone resolved it before you, put your own check under `checks`. |
| `pass` | You checked the whole criterion now: shared constraints, every scenario and each example row. |
| `carry` | It passed before and nothing that it depends on changed. Say what you compared to know that. Faber names the evaluation that checked it. |
| `fail`, `missing` | A case failed, or nothing proves it. Name the case, and the open `BLOCKER` or `MAJOR` that says what to repair. |
| `defer` | It belongs to a later phase. |
| `text` | Context that a reader needs before the findings. Most evaluations need none. |
| `checks` | How you checked: the commands, their results and what would have made them fail. |

Every criterion needs one result. Group criteria on one line only when the same sentence is true for each of them. Name `EV-003`, `EVAL-001` or `REV-002` in plain words and Faber links them.

Take `<review>` from `records.review.digest` in the summary and `<project>` from the value of `project` that you kept before reading. Inspect the first command's proposed evaluation. Run the second only for the same text.

```text
faber -C "<root>" review record <id> --expect <review> --read "<project>" --input - --dry-run --json
faber -C "<root>" review record <id> --expect <review> --read "<project>" --input - --json
```

Read the `warnings` that a preview gives. An open finding without a word needs a check or a `limit`, above all if its repair is recorded. A project that changed while you read stays outside the evaluation. Check the difference and take a new `project`, or publish what you read with a `limit` that names what changed since.

- **A refusal** says which claim cannot stand and why. Correct the claim and never the evidence.
- **A stale digest** means that someone else recorded an evaluation first and nothing of yours was recorded. Read theirs before you decide what yours still adds, and take the digest and `next_finding` again.
- **A lost reply** does not say whether the evaluation was recorded. Wait for confirmed termination, then compare the digest of the review in the summary with the `after` of your last preview. If they differ, look for yours in `review show <id>`. If it is there, never send it again. If it is not, send the same evaluation once more.

## Re-evaluation after fixes

Inspect the changed revision independently. Start from the open findings and from the entries of evidence after the last evaluation. Verify each repair yourself: an entry that says it passed is a claim to check. For each criterion decide between `pass`, which you checked now, and `carry`, which rests on an earlier check and on your reason. Never carry a result because the last verdict was good. Faber refuses to carry one whose check failed or was reopened since. If a resolved problem is back, raise a new finding and name the old one. A severity never changes: if it was wrong, raise the problem again with the right one, and resolve the old finding with that reason.

```json
[
  {"op": "title", "text": "Noon is refused, and the reply still calls the hold valid"},
  {"op": "verdict", "text": "CHANGES_REQUESTED"},
  {"op": "text", "text": "The repair changed `expiry.sh` alone, so the callers were not read again."},
  {"op": "resolve", "ids": ["REV-001"], "text": "I ran `sh expiry-check.sh` at noon and it refused the hold. EV-004 is the repair."},
  {"op": "finding", "ids": ["REV-002"], "severity": "MAJOR", "title": "The reply contradicts the refusal", "where": "`expiry.sh:9`", "text": "The refused hold gets the text of a valid one.", "fix": "Say that the hold expired, and test the text."},
  {"op": "missing", "ids": ["AC-01"], "findings": ["REV-002"], "text": "No check reads the reply."},
  {"op": "carry", "ids": ["AC-02"], "text": "`git diff` since EVAL-001 does not touch the comparison of days."},
  {"op": "checks", "text": "I ran `sh expiry-check.sh` at 11:59, 12:00 and 12:01, and read the reply of each request."}
]
```

A repair that covers only a part is `partial`, with what works and what is missing: "The API refuses noon since EV-004. Checkout still accepts it."

Run `faber -C "<root>" review check <id>` after recording. A well-formed BLOCKED review passes that check, because it reads structure and consistency only. Return path, scope, verdict, limits, open severity counts and gaps. Verify that the only write in the reviewed checkout was the report.
