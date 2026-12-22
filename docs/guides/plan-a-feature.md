# Plan the work

> **Tutorial** · [1 Start](../getting-started/quickstart.md) · [2 Requirements](first-feature.md) · **3 Plan** · [4 Test and record](record-evidence.md) · [5 Hand off](../workflow/sessions.md#resume-without-guessing)

**How will we know each criterion holds?** A plan answers that before any code exists. Map each acceptance criterion to a validation. The plan declares what to verify. Evidence and checkboxes belong in `execution.md`.

```mermaid
flowchart LR
  accTitle: Two criteria need different tests
  accDescr: The approved scope has two criteria. A fixed clock can prove the isolated deadline rule in the lab. Only checks against both consumers can prove they agree, so that work stays open.
  R{{"<b>Approved scope</b><br/>Two criteria"}}:::gate --> T("<b>AC-01</b><br/>The deadline"):::action
  R --> U("<b>AC-02</b><br/>Both clients agree"):::action
  T --> V("<b>M01.VAL01</b><br/>A fixed clock"):::action --> P("<b>Proven</b><br/>in the lab"):::core
  U --> W("<b>M01.VAL02</b><br/>Checkout and API"):::action --> O("<b>Open</b><br/>Needs a real service"):::open
  classDef action fill:#302d60,stroke:#a6a1ff,color:#f8fafc,stroke-width:1.5px
  classDef gate fill:#513619,stroke:#ffbe52,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
  classDef open fill:#1a2436,stroke:#9baec7,color:#f8fafc,stroke-width:1.5px,stroke-dasharray:5 4
```

## Create the plan

Continue in the lab, after a person [approved the two criteria](first-feature.md#approve-the-scope).

When requirements delegate a question to the plan, you can record an authorized answer in a draft. Check the entry in the plan itself. The question stays delegated in requirements until the plan is structurally complete. Approval of that exact design is a separate step.

```bash
faber plan new expire-stale-reservations
```

`plan new` requires complete requirements and a recorded scope approval for their exact revision. If it refuses, [record the owner’s decision](first-feature.md#approve-the-scope) with `faber approve` before continuing. The plan template already lists one validation per criterion.

## Write the milestones

**Working with an agent?** In a real project, `faber-plan` traces the callers, names the test commands and proposes the milestones. It stops before implementation.

Inspect `faber plan show <id> --index --json` to discover the plan's items and sections. For a known target, use `--item M01.VAL01` or `--section strategy` in place of `--index`.

Check the [default for each operation](../reference/skills.md#draft-editing). For an authorized edit, use `complete` on a placeholder, `replace` on authored text and `add` to allocate a new declaration. For a new TASK, VAL or CLOSE, name its milestone as `parent`. For FINAL, name the phase. Keep the initial final checks or explicitly replace them. Verify that each resulting declaration appears under its intended heading.

**Working by hand?** Keep the title and the list with the link to `requirements.md`. Replace the six numbered sections with this plan.

<details>
<summary>Copy the complete example plan · 2 tasks and 2 validations</summary>

```markdown
## 1. Executive Summary and Target State

Enforce one strict deadline even when cleanup runs late.

## 2. Architectural Decisions and Boundaries

Compare the supplied instant to expiry. Reading the clock inside
the rule would make the exact instant hard to reproduce.

## 3. Impact on docs and ADRs

Document the cutoff for both callers. Leave cleanup unchanged.

## 4. Execution Strategy and Ordering

Use a disposable directory. Test the isolated rule first.
The lab has no consumers. Keep their checks open for a real project.

## 5. Implementation Milestones

### M01: Enforce the deadline

#### M01 Tasks

- M01.TASK01: Implement the isolated rule in expiry-check.sh.
- M01.TASK02: Connect checkout and API to the rule.

#### M01 Validations

- M01.VAL01 (AC-01): Run sh expiry-check.sh and reject an inclusive rule.
- M01.VAL02 (AC-02): Check both callers at all three times with a stale row.

#### M01 Closure criteria

- M01.CLOSE01: Review the diff and run the project's checks.

## 6. Final Integrated Validation

### Local

- FINAL01: Verify both criteria on the integrated revision.
- FINAL02: Check published guidance against the observed cutoff.
```

</details>

Read the IDs as a sentence. `M01.VAL01 (AC-01)` is the first validation of milestone 1. Its job is to test `AC-01`.

| Item | Meaning |
|---|---|
| `M01.TASK01` | Work to do. |
| `M01.VAL01 (AC-01)` | A check mapped to one acceptance criterion. |
| `M01.CLOSE01` | The closing review of the milestone. |
| `FINAL01` | A check on the integrated change, recorded after verification. |

## Check the trace

```bash
faber plan check expire-stale-reservations
```

```text
Faber plan check · 2026-12/13-expire-stale-reservations
  plan.md  recognized  sha256:7eb5a8da…
    L31  [ ]  M01.TASK01   Implement the isolated rule in expiry-check.sh.
    L32  [ ]  M01.TASK02   Connect checkout and API to the rule.
    L36  [ ]  M01.VAL01    Run sh expiry-check.sh and reject an inclusive rule.
    L37  [ ]  M01.VAL02    Check both callers at all three times with a stale row.
    L41  [ ]  M01.CLOSE01  Review the diff and run the project's checks.
    L47  [ ]  FINAL01      Verify both criteria on the integrated revision.
    L48  [ ]  FINAL02      Check published guidance against the observed cutoff.
```

A recognized plan can have every item open. Group the declarations under the generated headings. Faber checks that every criterion has a validation and every validation names an existing criterion. It creates the checklist separately when execution starts.

See it fail once. Change `(AC-02)` to `(AC-03)` and run the check again. It reports `unknown_ac` with the line number. Restore the reference.

**What about the documentation impact?** The lab deliberately leaves `IMP-01` without a linked task. The final check mentions published guidance, but that wording creates no link. In a project that authorized a documentation task, a declaration such as `- M01.TASK03 (IMP-01): Document the cutoff.` would make the response explicit. Use `impacts` on a new TASK or `link` on an existing one. Inspect `record.items[].impacts` separately from `record.items[].criteria` in `faber plan check <id> --json`. Only VAL links to criteria.

## Approve the design

<p class="callout important"><strong>Design decision</strong> · For this exercise, authorize only the isolated rule and its test. Integration, commits and publication stay outside the approval.</p>

The owner approves the design for the reviewed revision. That decision can limit what the next session may implement. The lab authorizes the isolated work only.

Use the same command as for the scope. The requirements are approved, so the plan is the decision that waits now.

```bash
faber approve expire-stale-reservations
```

```text
Faber approve · 2026-12/13-expire-stale-reservations
  Record       specs/2026-12/13-expire-stale-reservations/plan.md
  Digest       sha256:7eb5a8da41c9
  Approval     none yet
  Declares     1 milestone, 5 items, 2 final checks
  Open points  none

Faber records the decision. It does not verify the person.
Record that Lab owner approves specs/2026-12/13-expire-stale-reservations/plan.md? [y/N] y
Recorded in specs/2026-12/13-expire-stale-reservations/plan.md: approved by Lab owner on 2026-12-13
Hint: Start the execution record with `faber execution new 2026-12/13-expire-stale-reservations`
```

The approval of a plan also names the requirements it follows. If they change before execution, both need a new decision. `faber approve` asks for the scope first. If the earlier scope is committed in Git, it shows what changed in it when you come back to the plan.

An agent that records a decision you took somewhere else also passes `--requirements`, the digest of the approved requirements that you read. `faber plan check <id>` and `faber requirements check <id>` print the complete digests.

```text
faber approve <id> --expect <plan-digest> --requirements <requirements-digest> --by "Lab owner" --source "Lab design decision"
```

A rule can still [change before execution](../project/specs.md#change-an-approved-rule).

**Next:** [4 · Test and record evidence](record-evidence.md)
