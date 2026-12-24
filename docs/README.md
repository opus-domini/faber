# One engineering workflow across repositories

Faber gives engineers and AI agents a shared way to plan, test and review a change. The CLI checks the Markdown records in your repository. Open the local UI to see what passed, what remains open and which revision a reviewer examined.

<nav class="learning-paths" aria-label="Choose a starting point">

- [**Try it** Take one decision from request to evidence in an empty directory.](getting-started/quickstart.md)
- [**Adopt it** Run one command in an existing repository.](getting-started/adoption.md)
- [**Open the UI** Follow a requirement to its test result and review.](guides/spec-ui.md)

</nav>

## The workflow at a glance

```mermaid
flowchart LR
  accTitle: The workflow at a glance
  accDescr: The requirements say what must be true, and a person approves the scope. A plan lists milestones and checks, and a person approves the design. Then the work is implemented with recorded evidence, an independent review audits it and sends findings back, and the living documentation is updated last.

  L1(["<b>1 · Decide</b>"]):::data ~~~ S("<b>requirements.md</b><br/>What must be true"):::action --> G1{{"A person approves<br/>the scope"}}:::gate --> P("<b>plan.md</b><br/>Milestones and checks"):::action --> G2{{"A person approves<br/>the design"}}:::gate
  L2(["<b>2 · Deliver</b>"]):::data ~~~ I("<b>execution.md</b><br/>Record evidence"):::action --> V("<b>review.md</b><br/>Independent audit"):::entry --> D("<b>docs/</b><br/>What is true now"):::core
  V -. Findings .-> I
  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px
  classDef action fill:#302d60,stroke:#a6a1ff,color:#f8fafc,stroke-width:1.5px
  classDef gate fill:#513619,stroke:#ffbe52,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
  classDef data fill:#243448,stroke:#9baec7,color:#f8fafc,stroke-width:1.5px
```

| Part | Role |
|---|---|
| [Skills](reference/skills.md) | Eight instruction files that tell an agent how to do each step and where to stop for a person. |
| [Specs](project/specs.md) | A spec is one dated directory per change. It holds `requirements.md`, `plan.md`, `execution.md`, `review.md` and an optional `research.md`. |
| [CLI](reference/cli.md) | `faber` creates and checks records, records approvals, computes the progress and the verdict, and reports open work. |
| [Browser UI](guides/spec-ui.md) | `faber ui` lets you filter specs, follow an impact from a rule to a task and read the source behind each result. It leaves the files untouched. |

A typo does not need all of this. [Pick the track](workflow/lifecycle.md#proportionality-tracks) that fits the change.

## What will the next engineer find?

A reservation expires at noon. The rule passed its test. Can the team ship?

```mermaid
flowchart LR
  accTitle: One rule, two kinds of evidence
  accDescr: The owner chooses rejection at noon. The plan includes an isolated test that passed and a separate check of checkout and API behavior that remains open.
  D{{"<b>Owner decides</b><br/>Reject at noon"}}:::gate --> S("<b>requirements.md</b><br/>Two criteria"):::action
  S --> P("<b>plan.md</b><br/>Two checks"):::action
  P --> A("<b>AC-01</b> · Rule tested"):::core
  P --> B("<b>AC-02</b> · Clients untested"):::open
  classDef action fill:#302d60,stroke:#a6a1ff,color:#f8fafc,stroke-width:1.5px
  classDef gate fill:#513619,stroke:#ffbe52,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
  classDef open fill:#1a2436,stroke:#9baec7,color:#f8fafc,stroke-width:1.5px,stroke-dasharray:5 4
```

**Not yet.** Client behavior is still unverified, and the repository says so.

```text
$ faber status expire-stale-reservations
  plan.md          recognized  sha256:4e90da8a…  approved by Lab owner on 2026-12-13
    L49  [ ]  M01.TASK02   Connect checkout and the API to the rule
    L54  [ ]  M01.VAL02    Check both callers at all three times with a stale row
```

The [tutorial](getting-started/quickstart.md) builds this exact state from an empty directory. Run `faber ui expire-stale-reservations` and open [**Trace**](guides/spec-ui.md#check-the-reservation-rule) to see which check ran. A teammate can [resume the work](workflow/sessions.md#resume-without-guessing) from those same files.

## What happens after a fix?

In the [service example](workflow/review.md#record-a-verdict), checkout still accepts a stale reservation. A reviewer blocks the first revision. The team reopens the check, fixes the caller and tests both paths. **Overview** shows the approval on the second revision alongside two final checks that are still open.

![Faber Overview for the example service. The second evaluation approves the change that the first one blocked, and two final checks remain open.](assets/ui/reservation-overview.png)

## Who owns each decision?

| Participant | Responsibility |
|---|---|
| Engineer | [Choose the scope and the design](workflow/lifecycle.md), grant permission and judge the result. |
| Agent | [Follow a skill](reference/skills.md), investigate callers and surface missing evidence. |
| Faber CLI | [Create and check records](reference/cli.md#record-commands), protect existing files and report open work. |
| Project tools | [Exercise the actual behavior](guides/verification.md) with the team's own tests and checks. |

Not sure the records are worth their cost? [See when they pay off](getting-started/why.md) and [how Faber compares](getting-started/comparison.md).

[Install Faber](getting-started/installation.md) · [Connect your agent](workflow/harness.md#connect-your-agent) · [Architecture decisions](internals/adr/)
