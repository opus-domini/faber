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

`plan new` requires complete requirements and a recorded scope approval for their exact revision. If it refuses, read `faber requirements show <id> --index --json`. Check `approval.state` and [record the owner’s decision](first-feature.md#approve-the-scope) before continuing. The plan template already lists one validation per criterion.

## Write the milestones

**Working with an agent?** In a real project, `faber-plan` traces the callers, names the test commands and proposes the milestones. It stops before implementation.

Inspect `faber plan show <id> --index --json` to discover the plan's items and sections. For a known target, use `--item M01.VAL01` or `--section strategy` in place of `--index`.

Check the [default for each operation](../reference/skills.md#draft-editing). For an authorized edit, use `complete` on a placeholder, `replace` on authored text and `add` to allocate a new declaration. For a new TASK, VAL or CLOSE, name its milestone as `parent`. For FINAL, name the phase. Keep the initial final checks or explicitly replace them. Verify that each resulting declaration appears under its intended heading.

**Working by hand?** Keep the header and the reference to `requirements.md`. Replace the six numbered sections with this plan.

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

Run `faber plan show <id> --index --json` and `faber requirements show <id> --index --json`. Read both records. Use the full top-level `digest` values for the plan draft and the **approved** requirements. Confirm the approval date is on or after the scope decision. Record the actual actor and source. Use the same [review and publication steps](first-feature.md#approve-the-scope), this time with role `plan` and a standalone `approve` request.

```json
{"origin":"Lab design decision","role":"plan","destination":"specs/2026-12/13-expire-stale-reservations/plan.md","required":[{"op":"approve","target":"plan"}],"exclude":["create"]}
```

```json
[{"op":"approve","digest":"<plan-digest>","requirements":"<approved-requirements-digest>","actor":"Lab owner","date":"2026-12-13","source":"Lab design decision"}]
```

Substitute your dated ID and actual values. Supply the request on stdin to preview, then the complete preview response to each subsequent command. Keep its `review` value independently. Publish only after checking the proposed change against the owner's decision.

```text
faber plan edit <id> --input - --scope '<scope>' --dry-run --json
faber plan edit <id> --from - --review <reference> --json
faber plan reconcile <id> --from - --review <reference> --writer-status <exit> --receipt '<receipt>' --json
```

Recheck both indexes. Both `approval.state` values must be `approved`. The plan's `approval.requirements` must match the current requirements digest. If the rule changes before execution, follow [the amendment process](../project/specs.md#amend-a-rule-before-execution).

**Next:** [4 · Test and record evidence](record-evidence.md)
