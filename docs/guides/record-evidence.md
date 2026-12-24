# Test and record evidence

> **Tutorial** · [1 Start](../getting-started/quickstart.md) · [2 Requirements](first-feature.md) · [3 Plan](plan-a-feature.md) · **4 Test and record** · [5 Hand off](../workflow/sessions.md#resume-without-guessing)

**Which part of the change can we honestly mark complete?** The lab can test the deadline rule. Only a project with both consumers can show that checkout and the API enforce it. The plan must say exactly that.

## Test the boundary

Model the rule in seconds since midnight, with noon fixed at `43200`. In the lab, create `expiry-check.sh` with this content. It needs only a POSIX shell.

```bash
available() {
  [ "$1" -lt "$2" ]
}

check() {
  actual=reject
  if available "$1" 43200
  then
    actual=accept
  fi
  if [ "$actual" != "$2" ]
  then
    printf 'FAIL %s expected %s got %s\n' "$1" "$2" "$actual"
    return 1
  fi
  printf 'PASS %s %s\n' "$1" "$actual"
}

check 43199 accept && check 43200 reject && check 43201 reject
```

Run `sh expiry-check.sh` three times: as written, with the bug, and restored.

| Comparison | What you should see |
|---|---|
| Strict `-lt` | Three `PASS` lines. Exit 0. |
| Change only `-lt` to `-le` | `FAIL 43200 expected reject got accept`. Exit 1. |
| Restore `-lt` | Three `PASS` lines again. Exit 0. |

The middle run matters most. A test that has never failed proves little, and this one fails on exactly the bug the owner ruled out. [Prove a check works](verification.md) has more counterexamples of this kind.

**What did that prove?** `AC-01`, the isolated rule. A real checkout could still bypass it, so `AC-02` stays open.

## Record the result

After [recording design approval](plan-a-feature.md#approve-the-design), create the execution record once. `execution new` verifies both approvals and pins the exact requirements and plan. **Creation freezes both files before the first entry.** `execution.md` has two sections. The first is the progress, which Faber computes. The second is the evidence, one entry after another. On a later visit, start with `status` and read the existing record.

```bash
faber execution new expire-stale-reservations
faber status expire-stale-reservations
```

Read the digest on the `execution.md` row.

```text
  execution.md     recognized  sha256:8b79d8f9…  0 of 7
```

Then preview the entry. Use the full digest printed by your own `status`. An execution record edited since then is refused.

```bash
faber execution record expire-stale-reservations --dry-run \
  --expect sha256:8b79d8f9… --input - <<'JSON'
[
  {"op": "title", "text": "The deadline itself is refused"},
  {"op": "done", "ids": ["M01.TASK01"]},
  {"op": "pass", "ids": ["M01.VAL01"], "text": "`sh expiry-check.sh`: 3 passed. With `-le` it accepted noon and exited 1."},
  {"op": "limit", "ids": ["M01.VAL01"], "text": "the rule alone. Checkout and the API were not run."}
]
JSON
```

| Operation | What to give it |
|---|---|
| `title` | The result in one line that a person understands without the rest. |
| `done` | The tasks that are finished. |
| `pass` | The checks that ran. Give the command and the figure that decides it. |
| `limit` | What the evidence does not cover. |

The [reference](../reference/cli.md#faber-execution-record) lists the other six. The preview shows the entry and the progress it would leave. If it matches what you observed, run the same command without `--dry-run`.

```text
Faber execution record · 2026-12/13-expire-stale-reservations
  Updated  execution.md  sha256:6635e593…
```

Faber added this entry to the evidence. It writes the date, and in a Git repository also the commit.

```markdown
### EV-001

**The deadline itself is refused**

- **Recorded** 2026-12-13
- **Done** M01.TASK01
- **Passed** M01.VAL01: `sh expiry-check.sh`: 3 passed. With `-le` it accepted noon and exited 1.
- **Limit** M01.VAL01: the rule alone. Checkout and the API were not run.
```

It also computed the progress again. Two boxes are marked, each with a link to the entry that proves it, and the limit stays in view until a later entry lifts it. Run `faber execution check expire-stale-reservations` to check that the progress agrees with the entries. Faber never runs the text. With `jq`, a script can read the digest directly: `faber status expire-stale-reservations --json | jq -r '.records.execution.digest'`.

## Read the handoff

```bash
faber status expire-stale-reservations
```

```text
Faber status · 2026-12/13-expire-stale-reservations
  research.md      absent
  requirements.md  recognized  sha256:d7775b73…  approved by Lab owner on 2026-12-13
  plan.md          recognized  sha256:4e90da8a…  approved by Lab owner on 2026-12-13
    L49  [ ]  M01.TASK02   Connect checkout and the API to the rule
    L54  [ ]  M01.VAL02    Check both callers at all three times with a stale row
    L58  [ ]  M01.CLOSE01  Review the diff and run the project's checks
    L64  [ ]  FINAL01      Verify both criteria on the integrated revision
    L65  [ ]  FINAL02      Check published guidance against the observed cutoff
  execution.md     recognized  sha256:6635e593…  2 of 7, 1 limit
  review.md        absent
  Stands   Open: M01.TASK02 and 4 more
  Project  no commit after EV-001
```

The next session can see that the rule passed in isolation. Neither caller has been tested and no one has reviewed the change. Read the result with `faber execution show expire-stale-reservations` or open [the same handoff in the UI](spec-ui.md#check-the-reservation-rule) with `faber ui expire-stale-reservations`. In **Trace**, compare the evidence for `AC-01` with the missing check result for `AC-02`.

**The lab ends here.** It has no checkout and no API, so the remaining items stay open on purpose.

## When evidence changes

- **The digest is stale.** Someone edited the execution record after you read it. Nothing of yours was written. Read the new entries, leave out what they already record and preview the rest again. If only the reply was lost, send the same call again. Faber refuses it if the first one was recorded.

```mermaid
sequenceDiagram
  accTitle: A stale digest stops the edit
  accDescr: You read the execution digest. Another session records evidence first, which changes execution.md. Your edit with the old digest is refused and nothing is written. You read execution.md again and record against the new digest.
  participant Y as You
  participant P as execution.md
  participant O as Another session
  Y->>P: faber status
  P-->>Y: sha256:8b79d8f9…
  O->>P: Record with --expect sha256:8b79d8f9…
  Note over P: New evidence changes the digest
  Y->>P: Record with --expect sha256:8b79d8f9…
  P--xY: Stale digest · nothing is written
  Y->>P: faber status, read the change, record again
```

- **A later edit invalidates the test.** Record a `reopen` with the item and the cause. Faber reopens the closure of the milestone and the final checks with it. The earlier entry stays in the file.

```json
[
  {"op": "title", "text": "The deadline is accepted again"},
  {"op": "reopen", "ids": ["M01.VAL01"], "text": "the refactoring brought `-le` back."}
]
```

- **The repair works.** Record the new result with `pass`. The entry names the one it repairs without your help.

**Next:** [5 · Hand off the work](../workflow/sessions.md#resume-without-guessing)
