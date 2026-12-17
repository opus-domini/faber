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

On the Standard track, two decisions belong to people. Faber calls each one a **human gate**: the agent stops, a person reads the record and decides.

| Gate | A person approves | The agent may then |
|---|---|---|
| 1 · Scope | `requirements.md`: the problem, the requirements and the acceptance criteria | Write the plan |
| 2 · Design | `plan.md`: the approach, the milestones and the checks | Implement and verify locally |
| Publish | The reviewed change | Commit, push or open a pull request |

Each approval covers the revision that was read. **Publishing needs its own permission on every track.**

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

The [skills](../reference/skills.md#what-each-skill-may-edit) tell an agent when to stop and what it may edit. They cannot block a write. Your agent runtime does that.

## Record evidence by phase

A local test says nothing about CI, and CI says nothing about production. Record only what you observed, and name the phase.

| Phase | Evidence to ask for | What stays open |
|---|---|---|
| Local implementation | Working diff, named test and the results of the project’s checks | CI on the proposed revision |
| Pull request | CI link and the exact tested SHA | The release artifact |
| Release | Tag, source SHA and verified artifact | Installation in the target environment |
| Installation | Running version and the response to a controlled request | Behavior under representative traffic |
| Observation | Time window, workload and observed outcomes | Conditions outside that window |

Each acceptance criterion is tied to a check in the plan, such as `M01.VAL01 (AC-01)`. Record the outcome in `execution.md` after the last edit and name the revision it ran on. [The tutorial shows the command](../guides/record-evidence.md#record-the-result).

## Follow work in a browser

Run [`faber ui <id-or-slug>`](../reference/cli.md#faber-ui) and open the printed address. **Plan** separates milestone items from the final checks. Choose **Open** to see the remaining work. The totals still include marked items.

Select a validation to see its history. If it was reopened and marked again, you can still read the reason and jump to the source line. **Trace** follows a criterion to every validation that declares it and to the result each evaluation gave it. A criterion can pass while the reviewer requests changes to that revision. While the tab is visible, **Auto** checks for changes every 30 seconds by default. Choose another interval or turn it off in the header. Returning to the window or pressing **Read again** also refreshes the page.

## When a review finds a problem

1. `faber-review` writes the findings and the acceptance evidence in `review.md`. It leaves the reviewed code as it is.
2. `faber-execution` fixes the findings on the same branch, repeats the failing check and runs the project’s fast checks. It commits only with permission.
3. The reviewer [checks the new revision](review.md#close-the-loop) and appends a dated re-evaluation. After approval, `faber-docs` updates the living documentation.

## When to pause

Pause the affected work when a decision is missing or the boundary of the change moves. Keep unrelated work going.

| Situation | Next step |
|---|---|
| Nobody can point to the approval for this revision | Stop and ask. A green check is not permission. |
| Two approaches compete | Compare them in a [research record](../project/specs.md#start-a-spec). |
| The choice is expensive to reverse | Ask for a [challenge](review.md#before-implementing-challenge-a-costly-choice) before committing to it. |
| A decision was made on a preview | Copy it into the Markdown record before anyone approves. |

[Try a cold handoff](sessions.md#resume-without-guessing) · [Write the requirements](../guides/first-feature.md)
