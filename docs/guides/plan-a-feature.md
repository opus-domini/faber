# Plan the work

> **Tutorial** · [1 Start](../getting-started/quickstart.md) · [2 Requirements](first-feature.md) · **3 Plan** · [4 Test and record](record-evidence.md) · [5 Hand off](../workflow/sessions.md#resume-without-guessing)

**How will we know each criterion holds?** A plan answers that before any code exists. Every acceptance criterion gets a validation, and every validation is a checkbox someone must earn.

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

```bash
faber plan new expire-stale-reservations
```

Faber refuses to create a plan until the requirements are `recognized`. The template already lists one validation for each criterion it found there.

## Write the milestones

**Working with an agent?** In a real project, `faber-plan` traces the callers, names the test commands and proposes the milestones. It stops before implementation.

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

Read the IDs as a sentence. `M01.VAL01 (AC-01)` is the first validation of milestone 1, and it proves criterion `AC-01`.

| Item | Meaning |
|---|---|
| `M01.TASK01` | Work to do. |
| `M01.VAL01 (AC-01)` | A check that proves one acceptance criterion. |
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

A recognized plan can have every item open. Group the declarations under the generated headings. The checklist is created separately in `execution.md`. The check proves the trace: every criterion in the requirements has a validation, and every validation names a criterion that exists.

See it fail once. Change `(AC-02)` to `(AC-03)` and run the check again. It reports `unknown_ac` with the line number. Restore the reference.

## Approve the design

<p class="callout important"><strong>Design decision</strong> · For this exercise, authorize only the isolated rule and its test. Integration, commits and publication stay outside the approval.</p>

The second human gate covers the plan as reviewed. Work that the approval does not name stays unauthorized, however reasonable it looks.

**Next:** [4 · Test and record evidence](record-evidence.md)
