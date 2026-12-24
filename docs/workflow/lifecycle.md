# Tracks and approvals

Choose the smallest process that can still expose a mistake. The same feature can need different treatment as its scope grows.

## Proportionality tracks

| Change | Track | What it takes |
|---|---|---|
| Test a deadline the team already agreed on | **Fast** | Confirm the current rule, add the missing assertion and run the local checks. No records. |
| Agree on expiry across checkout and API | **Standard** | Requirements and a plan, each approved by a person. Evidence per criterion and an independent review. |
| Change a public time contract across services | **Architectural** | The Standard track with the full requirements template and an [ADR](../project/documentation.md#give-a-decision-a-permanent-address) for alternatives, costs and consequences. |

When in doubt, start on the fast track and move up as soon as the change needs a decision someone else must be able to read later.

## Who can proceed?

Standard and architectural changes have two human gates. At each one, a person reviews the exact record and decides. The CLI checks whether that decision was recorded for the current revision.

| Gate | A person approves | The agent may then |
|---|---|---|
| 1 · Scope | The problem, rules, impacts and acceptance criteria in `requirements.md` | Create a plan for the approved requirements. |
| 2 · Design | The approach, milestones and checks in `plan.md` for that approved scope | Create the execution record and carry out the authorized work. |
| Publish | The specific action on the reviewed change | Commit, push or open a pull request only as authorized. |

**Publishing needs its own permission on every track.** The scope decision does not authorize implementation. A team can approve a design but limit implementation to one milestone.

<div class="mermaid-pair">

```mermaid
flowchart TB
  accTitle: 1. Human decisions
  accDescr: On the Standard track a request becomes a spec with written requirements. A person approves scope before planning and design before implementation.
  REQ(["Request"]):::entry --> S("<b>faber-requirements</b><br/>Write requirements.md"):::action
  S --> G1{{"<b>Human gate 1</b><br/>Approve scope"}}:::gate
  G1 --> P("<b>faber-plan</b><br/>Write plan.md"):::action
  P --> G2{{"<b>Human gate 2</b><br/>Approve design"}}:::gate
  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px
  classDef action fill:#302d60,stroke:#a6a1ff,color:#f8fafc,stroke-width:1.5px
  classDef gate fill:#513619,stroke:#ffbe52,color:#f8fafc,stroke-width:1.5px
```

```mermaid
flowchart TB
  accTitle: 2. Delivery and review
  accDescr: With the design approved, implement and verify. The reviewer records findings and returns fixes to implementation. After review, update the docs. Opening a pull request requires separate authorization.
  I("<b>faber-execution</b><br/>Implement and verify"):::action --> V("<b>faber-review</b><br/>Write review.md"):::entry
  V -.->|Revise| I
  V -->|Accepted| D("<b>faber-docs</b><br/>Update living docs"):::action
  D --> G{{"Permission to publish?"}}:::gate
  G -->|Granted| PR(["Open PR · Verify CI"]):::core
  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px
  classDef action fill:#302d60,stroke:#a6a1ff,color:#f8fafc,stroke-width:1.5px
  classDef gate fill:#513619,stroke:#ffbe52,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
```

</div>

The [skills](../reference/skills.md#what-each-skill-may-edit) tell an agent when to stop. The CLI checks the record boundaries, and the runtime controls file access. People must verify that the instruction actually came from the named owner.

## Check the revision before advancing

Use `faber requirements show <id> --index --json` and `faber plan show <id> --index --json` for existing records. Check `approval.state` separately from the structural `state`. The top-level `digest` identifies the file now. `approval.reviewed` identifies the revision the person read before the decision was recorded.

An approval covers one exact text. An edit reopens the record, and undoing the edit restores the approval.

```mermaid
stateDiagram-v2
  accTitle: The states of an approval
  accDescr: A draft is pending until a person approves it. An edit reopens an approved record, and so does a new scope under a plan. Approving again or undoing the edit makes it approved. An amendment is proposed until someone confirms it, and that reopens the record too. Execution starts from approved alone.
  direction LR
  [*] --> pending
  pending --> approved: Approve
  approved --> reopened: Edit the text<br/>or its scope
  reopened --> approved: Approve again<br/>or undo the edit
  approved --> proposed: Propose an<br/>amendment
  proposed --> reopened: Confirm it
  approved --> [*]: Start execution
  classDef core fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
  classDef gate fill:#513619,stroke:#ffbe52,color:#f8fafc,stroke-width:1.5px
  classDef action fill:#302d60,stroke:#a6a1ff,color:#f8fafc,stroke-width:1.5px
  class approved core
  class pending,reopened gate
  class proposed action
```

| Approval state | Next step |
|---|---|
| `pending` | Finish the draft and obtain a decision. |
| `approved` | Verify the actor, source and limits. A plan must also name the current approved requirements digest. |
| `reopened` | The text changed after the decision, the plan follows an earlier scope, or an amendment was confirmed. Read what changed and obtain a new decision. |
| `proposed` | An amendment awaits confirmation. The original rule still applies. |
| `invalid` | The record fails its check, an edit damaged its approval lines, or an approved text changed after execution or review began. Fix the record or undo the edit. |
| `unrecorded` | The record is from before Faber wrote approvals. Read it and obtain a decision. |

The owner runs [`faber approve <id>`](../reference/cli.md#faber-approve) to record the [scope](../guides/first-feature.md#approve-the-scope) and then the [design](../guides/plan-a-feature.md#approve-the-design). Before it asks, the command shows what is still open and what changed since the last approval, if Git has that text. This also applies to handwritten drafts. Faber records who decided, when and where, and does not verify the person. A declaration such as `DEC-01` explains a choice and cannot substitute for either approval.

Before execution or review, an approved FR or NFR can still [change with a new decision](../project/specs.md#change-an-approved-rule). Creating `execution.md` freezes both inputs immediately. An existing `review.md` also closes amendments and approvals. A later rule change needs a linked spec. For a defect against the existing rule, preserve the baseline and follow the repair cycle below.

## Record evidence by phase

A local test says nothing about CI, and CI says nothing about production. Record only what you observed, and say where it ran when that was not your checkout.

| Phase | Evidence to ask for | What stays open |
|---|---|---|
| Local implementation | Working diff, named test and the results of the project’s checks | CI on the proposed revision |
| Pull request | CI link and the exact tested SHA | The release artifact |
| Release | Tag, source SHA and verified artifact | Installation in the target environment |
| Installation | Running version and the response to a controlled request | Behavior under representative traffic |
| Observation | Time window, workload and observed outcomes | Conditions outside that window |

Each acceptance criterion is tied to a check in the plan, such as `M01.VAL01 (AC-01)`. Record the outcome in `execution.md` after the last edit. Faber names the commit, and a limit says what the check left out. [The tutorial shows the command](../guides/record-evidence.md#record-the-result).

## Follow work in a browser

Run [`faber ui <id-or-slug>`](../reference/cli.md#faber-ui) and open the printed address. **Plan** separates milestone items from the final checks. Choose **Open** to see the remaining work. The totals still include marked items.

Select a validation to see why it reopened and which revision passed the next check. **Trace** shows every validation linked to a criterion and the result each evaluation gave it. A criterion can pass while the reviewer requests changes to that revision. [Follow a spec in the browser](../guides/spec-ui.md) to try this with the reservation example.

## When a review finds a problem

1. `faber-review` writes the findings and the acceptance evidence in `review.md`. It leaves the reviewed code as it is.
2. `faber-execution` fixes the findings on the same branch, repeats the failing check and runs the project’s fast checks. It commits only with permission.
3. The reviewer [checks the new revision](review.md#close-the-loop) and records another evaluation. After approval, `faber-docs` updates the living documentation.

## When to pause

Pause the affected work when a decision is missing or the boundary of the change moves. Keep unrelated work going.

| Situation | Next step |
|---|---|
| Nobody can point to the approval for this revision | Stop and ask. A green check is not permission. |
| A fact is in dispute, or two approaches compete | [Answer that question](../project/specs.md#answer-one-question-first) in a research. |
| The choice is expensive to reverse | Ask for a [challenge](review.md#before-implementing-challenge-a-costly-choice) before committing to it. |
| A decision was made on a preview | Copy it into the Markdown record before anyone approves. |

[Try a cold handoff](sessions.md#resume-without-guessing) · [Write the requirements](../guides/first-feature.md)
