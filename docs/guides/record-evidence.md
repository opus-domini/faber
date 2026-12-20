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

After [recording design approval](plan-a-feature.md#approve-the-design), create the execution record once. `execution new` verifies both approvals and pins the exact requirements and plan. **Creation freezes both files before the first event.** Each milestone repeats the planned descriptions beside its checkboxes. Its evidence appears below the checks. On a later visit, start with `status` and read the existing record.

```bash
faber execution new expire-stale-reservations
faber status expire-stale-reservations
```

Read the digest on the `execution.md` row.

```text
  execution.md     recognized  sha256:7e1883e4…
```

Then preview the edit. Use the full digest printed by your own `status`.

```bash
faber execution record expire-stale-reservations --dry-run \
  --done M01.TASK01,M01.VAL01 \
  --expect sha256:7e1883e4… \
  --phase local \
  --revision "$(cksum expiry-check.sh)" \
  --evidence "sh expiry-check.sh passed 3 cases, failed at noon with -le, passed after restore."
```

| Flag | What to give it |
|---|---|
| `--done` | The items this evidence covers, within one milestone. |
| `--expect` | The execution digest from `faber status`. An execution record edited since then is refused. |
| `--phase` | Where the verification ran: `local`, `ci` and so on. |
| `--revision` | Exactly what was tested. In a project, the commit or `working-diff`. Here, the checksum of the script. |
| `--evidence` | The command and its result. Multiple lines and paragraphs are supported. |

The preview shows the two boxes and the event it would add. If it matches what you observed, run the same command without `--dry-run`.

```text
Faber execution record · 2026-12/13-expire-stale-reservations
  Updated  execution.md  sha256:cc29ebbc…
```

Faber changed two checkboxes and added `EV-001` under the evidence of `M01`. Run `faber execution check expire-stale-reservations` to check that the marks agree with the event history. It never runs the evidence text. With `jq`, a script can read the digest directly: `faber status expire-stale-reservations --json | jq -r '.records.execution.digest'`.

## Read the handoff

```bash
faber status expire-stale-reservations
```

```text
Faber status · 2026-12/13-expire-stale-reservations
  research.md      absent
  requirements.md  recognized  sha256:13c36012…
  plan.md          recognized  sha256:7eb5a8da…
    L40  [ ]  M01.TASK02   Connect checkout and API to the rule.
    L45  [ ]  M01.VAL02    Check both callers at all three times with a stale row.
    L49  [ ]  M01.CLOSE01  Review the diff and run the project's checks.
    L55  [ ]  FINAL01      Verify both criteria on the integrated revision.
    L56  [ ]  FINAL02      Check published guidance against the observed cutoff.
  execution.md     recognized  sha256:cc29ebbc…
  review.md        absent
```

The next session can see that the rule passed in isolation. Neither caller has been tested and no one has reviewed the change. Read the result with `faber execution show expire-stale-reservations` or open [the same handoff in the UI](spec-ui.md#check-the-reservation-rule) with `faber ui expire-stale-reservations`. In **Trace**, compare the evidence for `AC-01` with the missing check result for `AC-02`.

**The lab ends here.** It has no checkout and no API, so the remaining items stay open on purpose.

## When evidence changes

- **The digest is stale.** Someone edited the execution record after you read it. Read the new entries and inspect what already happened before proposing another action. If a reply was lost, establish whether the writer has terminated. Avoid recording a result twice.

```mermaid
sequenceDiagram
  accTitle: A stale digest stops the edit
  accDescr: You read the execution digest. Another session records evidence first, which changes execution.md. Your edit with the old digest is refused and nothing is written. You read execution.md again and record against the new digest.
  participant Y as You
  participant P as execution.md
  participant O as Another session
  Y->>P: faber status
  P-->>Y: sha256:7e1883e4…
  O->>P: Record with --expect sha256:7e1883e4…
  Note over P: New evidence changes the digest
  Y->>P: Record with --expect sha256:7e1883e4…
  P--xY: Stale digest · nothing is written
  Y->>P: faber status, read the change, record again
```
- **A later edit invalidates the test.** Reopen the item with `--reopen M01.VAL01` in place of `--done`, plus the new digest, the affected revision and the reason as evidence. Include `M01.CLOSE01` if it was already checked. The earlier event stays in the file.

**Next:** [5 · Hand off the work](../workflow/sessions.md#resume-without-guessing)
