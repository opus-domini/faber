# Adversarial review

**What could be wrong even if the suite passes?** The isolated reservation rule rejects noon. A checkout could still skip the rule whenever a cached row exists.

A review in Faber is adversarial on purpose: the reviewer looks for the input that breaks the claim, and works from the records and the diff, without the implementer's conversation.

| Moment | Skill | Result |
|---|---|---|
| [Before implementing](#before-implementing-challenge-a-costly-choice) | `faber-challenge` | A recommendation on a choice that is expensive to reverse |
| [After implementing](#after-implementing-audit-the-diff) | `faber-review` | `review.md` with findings and a [verdict](#record-a-verdict) |
| [After a fix](#close-the-loop) | `faber-review` | A new evaluation appended to the same file |

## Before implementing, challenge a costly choice

Should all consumers trust a cleanup job to invalidate reservations? Ask one reviewer to trace callers, one to simulate delayed cleanup and one to challenge the cost of changing every caller. Give them the same proposal independently.

A five-minute delay exposes the trade-off. Deleting stale data saves storage. Enforcing the deadline on read prevents a late checkout. Share the strongest objections once. Record the decision, cost and conditions for reconsideration in the existing requirements, plan or ADR.

Use `faber-challenge` for expensive choices. A single reviewer can run a pre-mortem and identify it as one perspective. Use a focused test when it can settle the question.

## After implementing, audit the diff

Give `faber-review` the approved criteria, plan, actual diff and phase under review. Prefer a fresh context. The reviewer owns the report. The implementer owns the repair.

| Claim | Counterexample | Evidence to look for |
|---|---|---|
| The rule rejects noon | [Allow equality](../guides/record-evidence.md#test-the-boundary) in an isolated copy. | The noon assertion fails. |
| Both clients enforce it | Leave the expired row in storage. | The API and checkout each reject it. |
| A required test ran | [Misspell its filter](../guides/verification.md#miss-the-test). | The project gate fails on zero matches. |
| Clients see a failure | [Change the body](../guides/verification.md#keep-the-status-break-the-response) but keep the error status. | A response assertion catches the contradiction. |

## Preserve the evidence

Inspect commands before running them. A build can replace tracked files. If verification could affect the review, use a [detached sibling worktree](../project/workspace.md#git-worktree-policy). Reproduce the scoped edits, new files, deletions and modes. Compare the copy first and verify the original tree afterward. Report any gap.

## Record a verdict

The [tutorial lab](../guides/record-evidence.md#read-the-handoff) stops before integration, so this example assumes a service with both callers. In a real review, write only what you observed in your own diff.

Run `faber review new expire-stale-reservations` once for the spec. Keep the generated header and the reference to the requirements. A completed review looks like this from the `Phase` line onward.

<details>
<summary>Read the blocked review · Rule passes, checkout fails</summary>

```markdown
> Phase: local
> Revision: service diff A
> Verdict: BLOCKED

## 1. Executive Summary

Checkout accepts an expired reservation.

## 2. Verification by Axis

The domain rule passes three fixed times. The API rejects a stale row.
Checkout trusts a cached row. Its test only covers a missing row.

## 3. AC Traceability

- AC-01: PASS — The rule accepts 11:59:59 and rejects noon and 12:00:01.
- AC-02: FAIL — A row present at noon succeeds in checkout only.

## 4. Findings

### REV-001: Checkout bypasses the deadline [BLOCKER]

The cached lookup in checkout skips the shared rule.
Test a stale hit at noon before changing the lookup.

## 5. Recommended Next Steps

Exercise both clients at all three times and repeat the review.
```

</details>

```bash
faber review check expire-stale-reservations
```

```text
Faber review check · 2026-12/13-expire-stale-reservations
  review.md  recognized  sha256:0587b203…
    L2  local  service diff A  BLOCKED  open: REV-001
```

**The check passes for a `BLOCKED` review.** It verifies that the findings, the trace and the verdict agree with each other. The verdict itself is the reviewer's. Each line under the file is one evaluation: the line where it starts, then phase, revision, verdict and the findings still open.

| Verdict | Meaning |
|---|---|
| `PENDING` | The evaluation is not finished. `review check` fails until a reviewer decides. |
| `BLOCKED` | A `BLOCKER` finding is open. |
| `CHANGES_REQUESTED` | No blocker, but findings such as a `MAJOR` still need a fix. |
| `APPROVED` | No criterion failed or is missing, and no `BLOCKER` or `MAJOR` finding is open. |

The check rejects a verdict that contradicts the file, such as `APPROVED` next to a failed criterion.

## Close the loop

The implementer adds the failing test, repairs checkout and repeats the affected checks. A reviewer then inspects that new revision. Take the review digest from `faber status` and name the revision that was fixed.

```mermaid
sequenceDiagram
  accTitle: One finding, from report to repair
  accDescr: The reviewer records a blocked evaluation with an open finding. The implementer repairs it on a new revision. The reviewer reassesses, which appends a pending evaluation, and completes it with the new verdict. The first evaluation stays as written.
  participant V as Reviewer
  participant F as review.md
  participant I as Implementer
  V->>F: Evaluation 1 · diff A · BLOCKED
  F-->>I: REV-001 is open
  I->>I: Failing test, repair, checks · diff B
  V->>F: faber review reassess · diff B
  Note over F: Evaluation 2 is appended as PENDING.<br/>Evaluation 1 stays as written.
  V->>F: Evaluation 2 · APPROVED · REV-001 resolved
```

```bash
faber review reassess expire-stale-reservations \
  --expect sha256:0587b203… --phase local --revision "service diff B"
```

The command appends a new evaluation with the verdict `PENDING`, the criteria to trace and every finding still open. The first evaluation stays as it was written. If the checks support it, complete the appended section from the verdict onward.

```markdown
> Verdict: APPROVED

- AC-01: PASS — All three isolated cases passed after the repair.
- AC-02: PASS — Both clients matched all three results with the row present.
- REV-001: RESOLVED — The stale checkout now rejects noon.
```

```text
Faber review check · 2026-12/13-expire-stale-reservations
  review.md  recognized  sha256:f345850b…
    L2   local  service diff A  BLOCKED   open: REV-001
    L35  local  service diff B  APPROVED  no open findings
```

The file now tells the whole story: what was wrong, on which revision, and which revision fixed it.

Local approval leaves CI and the release unverified. Use `DEFERRED` only for a criterion that belongs to a later phase, and name the owner, the phase and the condition that completes it. A check that is required now and is missing prevents approval.

[Distill the result into living docs](../project/documentation.md) · [See evidence by phase](lifecycle.md#record-evidence-by-phase)
