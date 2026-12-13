# One engineering workflow across repositories

Faber gives engineers and AI agents a shared way to specify, plan, test and review a change. Decisions and evidence stay in the repository as Markdown. Switch agents or languages, and the next session can still read the rule, the test result and the work left open.

<nav class="learning-paths" aria-label="Choose a starting point">

- [**Try it** Take one decision from request to evidence in an empty directory.](getting-started/quickstart.md)
- [**Adopt it** Run one command in an existing repository.](getting-started/adoption.md)
- [**Resume work** Find what is open and what you may do next.](workflow/sessions.md#resume-without-guessing)

</nav>

## The workflow at a glance

```mermaid
flowchart LR
  accTitle: The workflow at a glance
  accDescr: A request becomes a spec. A person approves the scope. The plan follows, and a person approves the design. Implementation records evidence, an independent review audits it and sends findings back, and the living documentation is updated last.
  R(["Request"]):::entry --> S("<b>spec.md</b><br/>What must be true"):::action
  S --> G1{{"Approve<br/>scope"}}:::gate
  G1 --> P("<b>plan.md</b><br/>Milestones and checks"):::action
  P --> G2{{"Approve<br/>design"}}:::gate
  G2 --> I("<b>Implement</b><br/>Record evidence"):::action
  I --> V("<b>review.md</b><br/>Independent audit"):::entry
  V -.->|Findings| I
  V --> D("<b>docs/</b><br/>What is true now"):::core
  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px
  classDef action fill:#302d60,stroke:#a6a1ff,color:#f8fafc,stroke-width:1.5px
  classDef gate fill:#513619,stroke:#ffbe52,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
```

Three parts make it work.

| Part | Role |
|---|---|
| [Skills](reference/skills.md) | Eight instruction files that tell an agent how to do each step and where to stop for a person. |
| [Records](project/initiatives.md) | One dated directory per change, holding `spec.md`, `plan.md`, `review.md` and an optional `research.md`. |
| [CLI](reference/cli.md) | `faber` creates the records, checks their structure, guards edits to evidence and reports open work. |

A typo does not need all of this. [Pick the track](workflow/lifecycle.md#proportionality-tracks) that fits the change.

## What will the next engineer find?

A reservation expires at noon. The rule passed its test. Can the team ship?

```mermaid
flowchart LR
  accTitle: One rule, two kinds of evidence
  accDescr: The owner chooses rejection at noon. The plan includes an isolated test that passed and a separate check of checkout and API behavior that remains open.
  D["Owner decides<br/>Reject at noon"]:::owner --> S["spec.md<br/>Two criteria"]:::step
  S --> P["plan.md<br/>Two checks"]:::step
  P --> A["AC-01 · Rule tested"]:::done
  P --> B["AC-02 · Clients untested"]:::open
  classDef step fill:#123650,stroke:#58bff2,color:#f8fafc
  classDef owner fill:#302d60,stroke:#a6a1ff,color:#f8fafc
  classDef done fill:#10433f,stroke:#3dd9ae,color:#f8fafc
  classDef open fill:#513619,stroke:#ffbe52,color:#f8fafc
```

**Not yet.** Client behavior is still unverified, and the repository says so.

```text
$ faber status expire-stale-reservations
specs/2026-12/13-expire-stale-reservations/plan.md · recognized sha256:f2d59a9b…
  L31  [ ] M01.TASK02 Connect checkout and API to the rule.
  L32  [ ] M01.VAL02 Check both callers at all three times with a stale row.
```

The [tutorial](getting-started/quickstart.md) builds this exact state from an empty directory.

## Who owns each decision?

| Participant | Responsibility |
|---|---|
| Engineer | [Choose the scope and the design](workflow/lifecycle.md), grant permission and judge the result. |
| Agent | [Follow a skill](reference/skills.md), investigate callers and surface missing evidence. |
| Faber CLI | [Create and check records](reference/cli.md#record-commands), protect existing files and report open work. |
| Project tools | [Exercise the actual behavior](guides/verification.md) with the team's own tests and checks. |

Not sure the records are worth their cost? [See when they pay off](getting-started/why.md) and [how Faber compares](getting-started/comparison.md).

[Install Faber](getting-started/installation.md) · [Connect your agent](workflow/harness.md#connect-your-agent) · [Architecture decisions](internals/adr/)
