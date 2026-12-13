# Initiatives

An initiative is one change, from the first question to the last review. It has one dated ID, and its records sit together in one directory.

```text
specs/2026-12/13-expire-stale-reservations/
├── research.md    Optional. A comparison of competing approaches.
├── spec.md        What must be true, and how to tell.
├── plan.md        Milestones, checks and dated evidence.
└── review.md      Independent findings and every later evaluation.
```

The ID is `2026-12/13-expire-stale-reservations`: the day the initiative started, then a slug of 3 to 6 words. Create each file when the work needs it. A [small fix](../workflow/lifecycle.md#proportionality-tracks) needs none of them.

```mermaid
flowchart LR
  Q["research.md<br/>optional"]:::optional -.-> S["spec.md"]:::record --> P["plan.md"]:::record --> R["review.md"]:::record

  classDef record fill:#123650,stroke:#58bff2,color:#f8fafc
  classDef optional fill:#302d60,stroke:#a6a1ff,color:#f8fafc
```

`faber plan new` and `faber review new` need a specification that passes its check. Architecture decisions live elsewhere, in a [numbered catalog](documentation.md#give-a-decision-a-permanent-address).

## Start an initiative

```bash
faber spec new expire-stale-reservations --compact
```

The command prints the new ID. From then on, the slug alone is enough for every command.

**Start with research when a fact is in dispute.** If nobody agrees on which clock decides the deadline, compare the options first:

```bash
faber research new compare-expiry-clocks
```

List each source as `- REF-01: Clock contract in the checkout API` and keep cloned material in `.work/refs/`. Once the team picks a direction, `faber spec new compare-expiry-clocks` adds the specification to the same directory.

**Two initiatives can share a slug.** Use the full ID from `faber status` to address one, and `--date YYYY-MM-DD` to start another on purpose.

## Read what exists

| I need to… | Command |
|---|---|
| See every initiative, even one without a spec | `faber status` |
| See where one stands: states, open items, findings | `faber status <slug>` |
| List only the plans, or only the reviews | `faber plan list`, `faber review list` |
| Read a record | `faber spec show <slug>` |
| Check a record before asking for approval | `faber spec check <slug>` |

Every command reads the files as they are now. Nothing is cached. A file Faber does not recognize stays readable through `show`, and its state is reported as `unrecognized` instead of being guessed. [Record commands](../reference/cli.md#record-commands) lists them all.

## When the rule changes

Two situations look alike and need different answers.

| What happened | What to do |
|---|---|
| A test fails against the rule you agreed on | Same initiative. Reopen the affected plan items and [reassess the repair](../workflow/review.md#close-the-loop). |
| The rule itself changes, such as a new grace period after noon | New initiative. Run `faber spec new add-checkout-grace-period` and cite the earlier ID in its context. |

Leave the old criteria and evaluations as they are. A criterion added afterwards makes the earlier reviews incomplete, and an ID reused for different behavior hides the change from every check.

Next: [Living documentation](documentation.md)
