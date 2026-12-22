# Write the requirements

> **Tutorial** · [1 Start](../getting-started/quickstart.md) · **2 Requirements** · [3 Plan](plan-a-feature.md) · [4 Test and record](record-evidence.md) · [5 Hand off](../workflow/sessions.md#resume-without-guessing)

**Can a customer use a reservation exactly at noon?** The reservation expires at 12:00. A cleanup job runs five minutes later. Until then, checkout and the API can still see the row.

<figure class="time-ruler">
  <figcaption><strong>One deadline, two consumers.</strong> Both must give the same answer even while the row exists.</figcaption>
  <dl>
    <div><dt>11:59:59</dt><dd><strong>Accept</strong>Before expiry</dd></div>
    <div><dt>12:00:00</dt><dd><strong>Reject</strong>At expiry</dd></div>
    <div><dt>12:00:01</dt><dd><strong>Reject</strong>After expiry</dd></div>
  </dl>
  <p>Only the middle case distinguishes <code>now &lt; expiry</code> from <code>now &lt;= expiry</code>.</p>
</figure>

<p class="callout important"><strong>Owner’s decision</strong> · Reject at the deadline. Leave the cleanup schedule alone.</p>

The requirements turn that decision into text a test can be held against.

## Fill in the requirements

The draft came with the spec you created in [step 1](../getting-started/quickstart.md#create-the-first-spec). Print it with `faber requirements show expire-stale-reservations`, or open `requirements.md` in your editor.

**Working with an agent?** Give it the skill and the decision.

> Use the `faber-requirements` skill. Reject a reservation at its deadline and leave the cleanup schedule alone. In this empty lab, treat both callers and the time source as assumptions. Edit only the compact requirements, show the boundary cases and stop before planning.

**Working by hand?** Keep the marker, title, path, `Track` and `> Decision: PENDING` in the generated header. Replace everything from the first numbered heading onward with this example. The technical choice under `DEC-01` explains the cutoff. Scope approval comes later.

```markdown
## 1. Problem and Scope (Including Out of Scope)

A stored reservation may remain visible after expiry.

- G-01: Checkout and the API must enforce the same deadline.
- NG-01: Changing the cleanup schedule is outside this change.

## 2. Requirements (FR / NFR)

- FR-01 (G-01): Accept a reservation only while current time is before expiry.
- NFR-01 (G-01): A delayed cleanup must never extend the reservation.

## 3. Acceptance Criteria

- AC-01 (FR-01): Enforce the expiry boundary

  #### Scenario Outline: A reservation expires at noon

  - Given a reservation that expires at noon
  - When checkout checks it at `<time>`
  - Then the decision is `<decision>`

  ##### Examples:

  | time     | decision |
  | -------- | -------- |
  | 11:59:59 | accept   |
  | 12:00:00 | reject   |
  | 12:00:01 | reject   |

- AC-02 (FR-01, NFR-01): Keep both callers in agreement
  - Given the reservation row still exists
  - When checkout and the API check each example in `AC-01`
  - Then both return the expected decision
  - But neither extends the deadline

## 4. Impacts and Risks (Code, Docs, and Open Questions)

- IMP-01 (FR-01): **Docs** — Document the exact cutoff for both clients.

- RISK-01: A stale row can mislead callers.
  - Mitigation (FR-01, NFR-01): Evaluate expiry even if cleanup runs late.
  - Check (AC-02): Compare both callers while the row still exists.

### Decisions

#### DEC-01

**Reject the deadline itself in both clients**

- Affects FR-01, AC-01, RISK-01
- **Decided by** Owner
- **Date** 2026-12-13

An inclusive comparison would give the same seat to two callers. Confirm that both consumers use the same time source before implementation.
```

| Line | Why it is there |
|---|---|
| `G-01` and `NG-01` | Distinguish the intended outcome from the cleanup schedule. |
| `IMP-01` | Tells the author which guide to update and links the rule behind it. |
| `RISK-01` | Pairs the safeguard with the example that exercises it. |
| `FR-01` | Names the behavior. |
| `NFR-01` | Protects it when cleanup falls behind. |
| `AC-01` | One isolated test can prove it. |
| `AC-02` | Only observing both callers can prove it. |
| `DEC-01` | Records why the same cutoff applies to both clients. |

This example uses direct Markdown editing. Inspect the draft with `faber requirements show <id> --index --json`. A fresh draft has no numbered declarations. Once they exist, select a declaration with `--item FR-01` or prose with `--section scope` in place of `--index`. For a [reviewed edit](../reference/cli.md#faber-requirements-edit), check the [default for each operation](../reference/skills.md#draft-editing), exact values, protection and links before authorizing changes. A saved partial draft still needs work.

In compact requirements, keep `IMP-01` and any other [expected impacts](../project/specs.md#trace-an-expected-impact) before the first risk or choice group. Supply an explicit reason with `- No impacts: Only a private test fixture changes.` only if there really are none.

## Check the structure

```bash
faber requirements check expire-stale-reservations
```

```text
Faber requirements check · 2026-12/13-expire-stale-reservations
  requirements.md  recognized  sha256:db7c9433…
```

`recognized` means every section has content and every ID is unique and in its place. The digest identifies these exact bytes.

## Challenge the draft

A passing check is worth more once you have seen it fail. Try each edit, run the check, then restore the text.

| Edit | What happens | Who catches it |
|---|---|---|
| Rename `AC-02` to `AC-01` | `requirements check` exits 1 and points at the duplicate. `faber check` still passes. | Faber checks IDs. |
| Change `reject` to `accept` in the `12:00:00` row | The structure still passes. The example now contradicts `FR-01`. | A reviewer who compares the example with the rule. |

Restore the original noon result before asking anyone to approve the draft.

## Approve the scope

Read the restored file and run `faber requirements check <id>` again. For this exercise, the lab owner makes the following decision.

> Scope approved for the two criteria in this draft. Plan the shared deadline and the checks for both callers. Leave cleanup unchanged. Stop before implementation.

Record that decision with one command.

```bash
faber approve expire-stale-reservations
```

```text
Faber approve · 2026-12/13-expire-stale-reservations
  Record       specs/2026-12/13-expire-stale-reservations/requirements.md
  Digest       sha256:db7c9433e2f8
  Approval     none yet
  Declares     1 G, 1 NG, 1 FR, 1 NFR, 2 AC, 1 IMP, 1 RISK
  Open points  none

Faber records the decision. It does not verify the person.
Record that Lab owner approves specs/2026-12/13-expire-stale-reservations/requirements.md? [y/N] y
Recorded in specs/2026-12/13-expire-stale-reservations/requirements.md: approved by Lab owner on 2026-12-13
Hint: Create the plan with `faber plan new 2026-12/13-expire-stale-reservations`
```

Read the name in the question. It comes from `git config user.name`. If it is not yours, answer `n` and run the command again with `--by "Your name"`. Only `y` or `yes` records the decision.

**Open points** lists the questions without an answer, including the ones put off until later, the amendments without a confirmation and the rules without a criterion. They do not block the decision. They are there so that you decide with them in view.

The decision covers the exact text on the screen. If you edit the requirements afterwards, the approval no longer holds and `faber plan new` refuses. Run `faber approve` again. If the approved text is committed in Git, it then shows what changed since.

**Deciding with an agent?** An agent does not answer the question for you. Run the command yourself. If you already decided somewhere else, such as in the conversation or in a pull request, the agent can record that with the digest you read, your name and the place where you decided. The screen above shows only the start of the digest. `faber requirements check <id>` prints all of it.

```text
faber approve <id> --expect <digest> --by "Lab owner" --source "Lab scope decision"
```

Keep private details out of the source. Point to the decision and do not quote it.

**Next:** [3 · Plan the work](plan-a-feature.md)
