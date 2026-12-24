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

Give `faber-review` the approved criteria, plan and actual diff. Prefer a fresh context. The reviewer owns the report. The implementer owns the repair.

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

Before you read anything, keep one line of `faber status expire-stale-reservations --summary --json`. It names the commit, the content of the project outside `specs/` and the last entry of evidence.

```text
"project": "845afea sha256:eb5bd1f4… after EV-001"
```

Run `faber review new expire-stale-reservations` once for the spec. Then audit, and write when you are done: one command records a whole evaluation. Hand back the line that you kept with `--read`, and the review digest from `status` with `--expect`.

```bash
faber review record expire-stale-reservations --dry-run \
  --expect sha256:41d0a6b7… --read "845afea sha256:eb5bd1f4… after EV-001" --input - <<'JSON'
[
  {"op": "title", "text": "Checkout accepts an expired reservation"},
  {"op": "verdict", "text": "BLOCKED"},
  {"op": "limit", "text": "Both callers ran in one region only."},
  {"op": "finding", "ids": ["REV-001"], "severity": "BLOCKER", "title": "Checkout bypasses the deadline", "where": "`checkout/hold.go:41`", "text": "The cached lookup skips the shared rule. With a row present at noon, checkout charges the guest.", "fix": "Call the rule on a cache hit, and test a stale hit at noon."},
  {"op": "pass", "ids": ["AC-01"], "text": "The rule accepts 11:59:59 and rejects noon and 12:00:01."},
  {"op": "fail", "ids": ["AC-02"], "findings": ["REV-001"], "text": "The API rejects a stale row at noon. Checkout accepts it."},
  {"op": "checks", "text": "I ran both callers against a row that stays in storage. The test of checkout covers a missing row only, so it passed."}
]
JSON
```

The preview shows the evaluation as it will stay in the file. If it says what you observed, run the same command without `--dry-run`.

```text
Faber review record · 2026-12/13-expire-stale-reservations
  Updated  review.md  sha256:0587b203…
```

<details>
<summary>Read the blocked evaluation · Rule passes, checkout fails</summary>

```markdown
### EVAL-001

**Checkout accepts an expired reservation**

- **Verdict** BLOCKED
- **Reviewed** 2026-12-13 on 845afea
- **Limit** Both callers ran in one region only.

<!-- faber:reviewed content sha256:eb5bd1f4… after EV-001 -->

#### Findings

##### REV-001

**Checkout bypasses the deadline**

- **Severity** BLOCKER
- **Where** `checkout/hold.go:41`

The cached lookup skips the shared rule. With a row present at noon, checkout charges the guest.

- **Fix** Call the rule on a cache hit, and test a stale hit at noon.

#### Criteria

- **Failed** AC-02 ([REV-001](#rev-001)): The API rejects a stale row at noon. Checkout accepts it.
- **Passed** AC-01: The rule accepts 11:59:59 and rejects noon and 12:00:01.

#### Checks

I ran both callers against a row that stays in storage. The test of checkout covers a missing row only, so it passed.
```

</details>

`review.md` has two sections. The second one holds the evaluations, one after another, and none of them ever changes. The first is the verdict, which Faber computes from them: what the latest evaluation decided, what nobody checked, each finding with the last word about it and each criterion with the evaluation that checked it.

```bash
faber review check expire-stale-reservations
```

```text
Faber review check · 2026-12/13-expire-stale-reservations
  review.md  recognized  sha256:0587b203…
    L31  EVAL-001  2026-12-13  845afea  BLOCKED  open: REV-001
```

**The check passes for a `BLOCKED` review.** It verifies that the findings, the results and the verdict agree with each other. The verdict itself is the reviewer's. Each line under the file is one evaluation: the line where it starts, its ID, date, revision, verdict and the findings that it left open.

| Verdict | Meaning |
|---|---|
| `BLOCKED` | A `BLOCKER` finding is open. |
| `CHANGES_REQUESTED` | No open `BLOCKER`. At least one open `MAJOR` or two or more open `MINOR` findings require a fix. |
| `APPROVED` | No criterion failed or lacks proof, and no `BLOCKER` or `MAJOR` finding is open. |

Faber refuses a verdict that contradicts the evaluation, such as `APPROVED` next to a failed criterion. The reviewer decides whether several minor issues together justify holding the change.

Every criterion needs one result.

| Operation | What it claims |
|---|---|
| `pass` | You checked it now. |
| `carry` | It passed before, and you say why that result still holds. Faber names the evaluation that checked it. |
| `fail`, `missing` | A case failed, or nothing proves it. Name the open `BLOCKER` or `MAJOR` that says what to repair. |
| `defer` | It belongs to a later phase. Name the phase and the condition that completes it. |

A `limit` says what you did not check. It appears next to the verdict, so a reader sees both together.

Use `faber review show <id> --index --json` to see where everything stands, and `faber review show <id> --item AC-02 --json` to read every line about one criterion, finding or evaluation.

## Close the loop

The implementer reopens the affected checks, and Faber reopens the closure and the final checks with them. They add the failing test, repair checkout and repeat the checks. Name `REV-001` in `findings` on the reopening and on the new result. This leaves the finding open until the reviewer decides. A reviewer then inspects that new revision.

```mermaid
sequenceDiagram
  accTitle: One finding, from report to repair
  accDescr: The reviewer records a blocked evaluation with an open finding. The implementer repairs it and records the evidence. The reviewer checks the repair on the new revision and records a second evaluation that resolves the finding. The first evaluation stays as written.
  participant V as Reviewer
  participant F as review.md
  participant I as Implementer
  V->>F: EVAL-001 · BLOCKED · on 845afea
  F-->>I: REV-001 is open
  I->>I: Failing test, repair, checks · 37a1ee3
  I-->>V: execution.md records the repair
  V->>V: Check the repair again
  V->>F: EVAL-002 · APPROVED · REV-001 resolved
  Note over F: EVAL-001 stays as written.<br/>The first section is computed again.
```

The second evaluation says how the reviewer checked the repair, and which results still hold without a new check.

```json
[
  {"op": "title", "text": "Checkout refuses a reservation at noon"},
  {"op": "verdict", "text": "APPROVED"},
  {"op": "limit", "text": "The mobile client was read and not run."},
  {"op": "resolve", "ids": ["REV-001"], "text": "A stale row at noon is refused in checkout. Without the repair the new test fails."},
  {"op": "carry", "ids": ["AC-01"], "text": "The rule and its test did not change: `git diff` is empty for both."},
  {"op": "pass", "ids": ["AC-02"], "text": "Both callers gave the expected answer at all three times, with the row present."},
  {"op": "checks", "text": "I ran the new test with and without the repair, then both callers again."}
]
```

```text
Faber review check · 2026-12/13-expire-stale-reservations
  review.md  recognized  sha256:f345850b…
    L33  EVAL-001  2026-12-13  845afea  BLOCKED   open: REV-001
    L65  EVAL-002  2026-12-14  37a1ee3  APPROVED  no open findings
```

The file now tells the whole story: what was wrong, on which revision, and which revision fixed it.

- **You did not mention an open finding.** It stays open. The reply names it, and any repair recorded since the last word about it. If you did not look at it, say so in a `limit`.
- **The project changed while you read.** The evaluation still says what you read, and the reply says that something changed since. Check the difference, or name it in a `limit` and leave it to the next evaluation.
- **A check of a criterion was reopened since it passed.** Faber refuses to carry the result. Check it again.
- **The digest is stale.** Someone recorded an evaluation first. Read it before you decide what yours still adds.

Local approval leaves CI and the release unverified. A check that is required now and is missing prevents approval.

To [compare both evaluations in the UI](../guides/spec-ui.md#follow-a-repair-through-review), open **Review** and select `EVAL-001`. Open `REV-001` to see the original blocker and the later decision that resolved it.

[Distill the result into living docs](../project/documentation.md) · [See evidence by phase](lifecycle.md#record-evidence-by-phase)
