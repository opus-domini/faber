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

A five-minute delay exposes the trade-off. Deleting stale data saves storage. Enforcing the deadline on read prevents a late checkout. Share the strongest objections once. Return the recommendation, cost and conditions for reconsideration to the owner of the requirements, research, plan or proposed ADR.

Use `faber-challenge` for expensive choices. A single reviewer can run a pre-mortem and identify it as one perspective. Use a focused test when it can settle the question.

The challenge is read-only. When the task identifies one existing record and one field, use the CLI handoff by default. Check [support for that operation](harness.md) before opening the project. For a plan, for example, use `faber challenge handoff specs/<id>/plan.md --field strategy --input - --json` with the dated ID. Send one concise summary on stdin. If the discussion has no clear destination, keep the recommendation in the conversation.

```json
[{"op":"handoff","summary":"Check expiry on read. A cleanup sweep alone leaves a five-minute window. Reassess if the read exceeds its latency budget."}]
```

Check the owner, source text, line, digest and summary returned. The owning author decides whether to propose an edit. A handoff writes nothing and authorizes no change.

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

Run `faber review new expire-stale-reservations` once for the spec. Keep the generated index and the heading `## EVAL-001`. Each evaluation owns its five sections, including the first one. Resume only a pending evaluation for the same revision and phase. A completed evaluation looks like this under its heading.

<details>
<summary>Read the blocked review · Rule passes, checkout fails</summary>

```markdown
- **Verdict** BLOCKED
- **Date** 2026-12-13
- **Phase** local
- **Revision** service diff A

### 1. Executive Summary

Checkout accepts an expired reservation.

### 2. Verification by Axis

The domain rule passes three fixed times. The API rejects a stale row.
Checkout trusts a cached row. Its test only covers a missing row.

### 3. AC Traceability

- AC-01: PASS — The rule accepts 11:59:59 and rejects noon and 12:00:01.
- AC-02: FAIL — A row present at noon succeeds in checkout only.

### 4. Findings

#### REV-001: Checkout bypasses the deadline [BLOCKER]

The cached lookup in checkout skips the shared rule.
Test a stale hit at noon before changing the lookup.

### 5. Recommended Next Steps

Exercise both clients at all three times and repeat the review.
```

</details>

After editing a draft directly in Markdown, read the current review digest with `faber status expire-stale-reservations`. Replace the example digest below with the full value. Refresh the Markdown index and check the result. The table links to each round, newest first. Its two summary links distinguish the last complete evaluation from any pending one.

```bash
faber review index expire-stale-reservations --expect sha256:887cd35f…
faber review check expire-stale-reservations
```

```text
Faber review check · 2026-12/13-expire-stale-reservations
  review.md  recognized  sha256:0587b203…
    L14  EVAL-001  2026-12-13  local  service diff A  BLOCKED  open: REV-001
```

**The check passes for a `BLOCKED` review.** It verifies that the findings, the trace and the verdict agree with each other. The verdict itself is the reviewer's. Each line under the file is one evaluation: the line where it starts, its ID, date, phase, revision, verdict and the findings still open.

| Verdict | Meaning |
|---|---|
| `PENDING` | The evaluation is not finished. `review check` fails until a reviewer decides. |
| `BLOCKED` | A `BLOCKER` finding is open. |
| `CHANGES_REQUESTED` | No open `BLOCKER`. At least one open `MAJOR` or two or more open structural `MINOR` findings require a fix. |
| `APPROVED` | No criterion failed or is missing, and no `BLOCKER` or `MAJOR` finding is open. |

The check rejects a verdict that contradicts the file, such as `APPROVED` next to a failed criterion. It counts only findings still open at that evaluation. The reviewer decides whether several minor issues together justify holding the change.

Locate the rounds with `faber review show <id> --index --json`. To inspect one result directly, use `faber review show <id> --round EVAL-001 --item AC-02 --json`. A result in `recorded` belongs to the selected evaluation. Use `latest_complete` for the most recent verdict. A pending evaluation may propose a different result. These queries leave the Markdown index untouched.

### Edit a pending evaluation through the CLI

Use this path only when the independent reviewer has authorization for the specific operations. Keep proposals, references and receipts outside the checkout under review. Match the selected field and the index to the same digest before changing it.

For `review edit` and `review reconcile`, follow the [preview and publication sequence](../project/specs.md#publish-a-reviewed-edit) with the `review` role, the exact `review.md` destination and the dated ID. Name the pending round in each operation and each grant's `round` selector. Authorize results, open finding decisions, new findings and citations separately. A change to the generated index also needs its own grant. Only the last pending round is editable.

`pending` holds proposals. A proposed resolution still counts as open in `latest_complete`. Use `complete` only when the entire round and its evidence support the verdict. Check the resulting index and run `faber review check <id>`. A matching write by itself establishes neither the verdict nor the reviewer's independence.

## Close the loop

The implementer reopens the affected checks, and Faber reopens the closure and the final checks with them. They add the failing test, repair checkout and repeat the checks. Name `REV-001` in `findings` on the reopening and on the new result. This leaves the finding open until the reviewer decides. A reviewer then inspects that new revision. Take the review digest from `faber status` and name the revision that was fixed.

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

The command appends a new evaluation with the verdict `PENDING`, the criteria to trace and every finding still open. The first evaluation stays as it was written. If the checks support it, change the verdict and complete the five sections.

```markdown
- **Verdict** APPROVED
- **Date** 2026-12-14
- **Phase** local
- **Revision** service diff B

### 1. Executive Summary

Checkout now rejects a reservation at noon.

### 2. Verification by Axis

Only checkout changed. I tested the API and checkout against a stale row.

### 3. AC Traceability

- AC-01: PASS — [EVAL-001](#eval-001) covers the unchanged rule and clock. I verified their diff was empty.
- AC-02: PASS — Both clients matched all three results with the row present.

### 4. Findings

- REV-001: RESOLVED — The stale checkout now rejects noon.

### 5. Recommended Next Steps

Run integration checks in CI.
```

For a direct Markdown edit, refresh the index with the new digest. Run `faber review check expire-stale-reservations` again. A link such as `[EV-003](execution.md#ev-003)` can cite a recorded result. Explain why the result covers this revision. A previous pass never fills a new result automatically.

```text
Faber review check · 2026-12/13-expire-stale-reservations
  review.md  recognized  sha256:f345850b…
    L15  EVAL-001  2026-12-13  local  service diff A  BLOCKED   open: REV-001
    L47  EVAL-002  2026-12-14  local  service diff B  APPROVED  no open findings
```

The file now tells the whole story: what was wrong, on which revision, and which revision fixed it.

Local approval leaves CI and the release unverified. Use `DEFERRED` only for a criterion that belongs to a later phase, and name the owner, the phase and the condition that completes it. A check that is required now and is missing prevents approval.

To [compare both evaluations in the UI](../guides/spec-ui.md#follow-a-repair-through-review), open **Review** and select **Evaluation 1**. Expand `REV-001` to see the original blocker and the later decision that resolved it. The revision on each evaluation tells you which code the reviewer examined.

[Distill the result into living docs](../project/documentation.md) · [See evidence by phase](lifecycle.md#record-evidence-by-phase)
