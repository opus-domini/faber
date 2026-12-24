# Specs

A spec is one change, from the first question to the last review. It has one dated ID, and its records sit together in one directory.

```text
specs/2026-12/13-expire-stale-reservations/
├── research.md        Optional. The answer to one question, and its sources.
├── requirements.md    What must be true, and how to tell.
├── plan.md            The design, the milestones and the planned checks.
├── execution.md       The progress, computed from a log of evidence.
└── review.md          The verdict, computed from a log of evaluations.
```

The ID is `2026-12/13-expire-stale-reservations`: the day the spec started, then a slug of 3 to 6 words. The requirements come with the spec, as a draft. Add each other record when the work needs it. A [small fix](../workflow/lifecycle.md#proportionality-tracks) needs no spec at all.

People and agents write the first three in Markdown. Faber writes the last two from the results that you hand it, so nobody keeps a table of progress or a verdict by hand.

## One word per record

Each record has one word. The skill that writes it, the command that acts on it and the file all carry that word, so what you say is what you type.

| Record | Skill | Command | File |
|---|---|---|---|
| Research | `faber-research` | `faber research` | `research.md` |
| Requirements | `faber-requirements` | `faber requirements` | `requirements.md` |
| Plan | `faber-plan` | `faber plan` | `plan.md` |
| Execution | `faber-execution` | `faber execution` | `execution.md` |
| Review | `faber-review` | `faber review` | `review.md` |

To write the requirements of a spec, ask your agent for `faber-requirements`, check the result with `faber requirements check` and read it in `requirements.md`. [ADR 0008](../internals/adr/0008-one-word-per-record.md) explains the choice.

## One form for the five

Learn one record and you can read the others. Each one is plain Markdown that reads the same in an editor, on your Git host and in [`faber ui`](../guides/spec-ui.md).

- **An item opens with its ID**, then the IDs that it answers: `- AC-01 (FR-01): title`. Indented lines below hold the rest.
- **The first line of an item makes sense alone.** Lists, checks and the interface show nothing else, so it stays short: up to 100 characters in a criterion, a recommendation, a finding and each item of the plan.
- **A label is in bold and has no colon**, as in `- **Affects** FR-01`. It takes a capital and its value does not. On an indented line under an item it is plain and has one, as in `- Mitigation (FR-01): text`.
- **Blank lines stand around every heading**, so the source is as easy to read as the page.
- **Labels, keywords and IDs stay in English** in every language. The first line of the file names the language of the rest.

The check refuses what breaks this form and shows the line to write. A line that looks like an item and is none, such as `- AC 01: title`, fails too, because it would drop out in silence. `specs/README.md`, which `faber init` puts in your project, shows every record in full.

### The fields under each title

A short list under the title says where the record stands.

```markdown
<!-- faber:requirements v8 en -->

# Requirements — expire stale reservations

- **Track** standard
- **Status** pending
```

| Where | Fields, in this order |
|---|---|
| Requirements | `Track` and `Status`. After a decision also `Decided by`, `Date` and `Source`. |
| Plan | `Requirements` and `Status`. After a decision the same three. |
| Research | `Examined`, the day and the commit that the author read. |
| Execution | `Requirements` and `Plan`. |
| Review | `Requirements`, and `Plan` and `Execution` when they exist. |

**Faber writes this list.** `Status` is `pending` until the owner runs [`faber approve`](../reference/cli.md#faber-approve). `unrecorded` marks a record from before Faber wrote approvals. The digests and one line for each earlier approval sit in a comment, which a rendered page hides. If you edit an approved text, the file still says `approved`, because Faber did not write that edit. [`faber status`](../reference/cli.md#faber-status) then says `reopened`, or `invalid` once an execution exists, and the check lists [what changed](#change-an-approved-rule).

A note of your own goes in a paragraph below the list. [ADR 0020](../internals/adr/0020-one-list-of-fields.md) explains the choice.

## One criterion, four records

IDs tie the files together. Follow one criterion from the requirements to its check, its evidence and its review.

```mermaid
flowchart LR
  accTitle: One criterion, followed through four records
  accDescr: A criterion declared in requirements.md gets a validation in plan.md. Recording a result adds a dated entry to execution.md, which marks the validation. review.md gives every criterion a result, and a failed one produces a finding.
  subgraph REQ["requirements.md"]
    AC("<b>AC-01</b><br/>A criterion"):::action
  end
  subgraph REVIEW["review.md"]
    RES("<b>Passed or Failed AC-01</b><br/>The reviewer's result"):::entry
    REV("<b>REV-001</b><br/>A finding to fix"):::stop
  end
  subgraph PLAN["plan.md"]
    VAL("<b>M01.VAL01 (AC-01)</b><br/>The planned check"):::action
  end
  subgraph EXEC["execution.md"]
    EV("<b>EV-001</b><br/>Test and revision"):::core
  end
  AC --> VAL --> EV
  AC --> RES -.->|If it fails| REV
  class REQ,PLAN,EXEC,REVIEW group
  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px
  classDef action fill:#302d60,stroke:#a6a1ff,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
  classDef stop fill:#522137,stroke:#fd8095,color:#f8fafc,stroke-width:1.5px
  classDef group fill:none,stroke:#64748b,stroke-width:1px,stroke-dasharray:4 4
```

A validation that passed and a passing review answer different questions. The entry says what ran and what it does not cover. The reviewer decides whether the criterion holds on the revision under review. [Open Trace in the UI](../guides/spec-ui.md#check-the-reservation-rule) to see an example with evidence and no verdict yet.

`faber plan new` requires [approved requirements](../guides/first-feature.md#approve-the-scope). `faber execution new` also needs an [approved plan](../guides/plan-a-feature.md#approve-the-design) for that exact scope. `faber review new` needs requirements that pass their check. Architecture decisions live in a [numbered catalog](documentation.md#give-a-decision-a-permanent-address).

## Write the requirements

This is a complete record. The people, dates and choices belong to the example.

```markdown
<!-- faber:requirements v8 en -->

# Requirements — expire stale reservations

- **Track** standard
- **Status** pending

## 1. Summary and Problem

A late checkout can take a seat that someone else reserved.

## 2. Current Context (Repository Evidence)

`pay.go` and `api.go` accept a reservation while its row exists, up to an hour after the expiry.

## 3. Goals

- G-01: A seat is free again at the deadline.
- G-02: Checkout and the API give the same answer.

## 4. Out of Scope (Non-Goals)

- NG-01: The cleanup keeps its schedule.

## 5. Functional Requirements

- FR-01 (G-01, G-02): Checkout and the API refuse a reservation at or after its expiry.
  The database clock decides. This takes up [REC-01](research.md) and [REC-02](research.md).

## 6. Non-Functional Requirements and Invariants

- NFR-01 (G-01): A late cleanup never extends a reservation.

## 7. Acceptance Criteria

- AC-01 (FR-01, NFR-01): Refuse a stale row at the deadline
  - Given a reservation that expired at noon
  - And its row is still there
  - When checkout and the API read it at noon
  - Then both refuse it

## 8. Expected Impacts (Architecture, Contracts, CLI/API, Docs)

- IMP-01 (FR-01): **Docs** — The booking guide has to name the exact deadline.

## 9. Risks and Mitigations

- RISK-01: A stale row lets two customers claim one seat.
  - Mitigation (FR-01, NFR-01): Compare the deadline even when the row exists.
  - Check (AC-01): Ask both callers at the deadline.

- RISK-02: A customer still sees a reservation that expired.

## 10. Decisions and Open Questions

### Questions

#### Q-01

**Does a payment that started before the deadline count?**

- **For** Ana Lima
- **Affects** FR-01

This is [REC-03](research.md).

**Impact** A slow bank could cost the customer the seat.

**Suggested** Count the moment when the payment starts.

#### Q-02

**Where does the rule read the clock?**

- **Delegated to** Plan
- **Affects** FR-01

**Impact** Both callers have to agree on the same instant.

### Decisions

#### DEC-01

**Keep the schedule of the cleanup**

- **Affects** NG-01, RISK-02
- **Decided by** Ana Lima
- **Date** 2026-12-13
- **Source** Comment on the cutoff proposal

An expired row can stay visible for an hour, and nobody can book it.
```

Only rules (`FR`) and criteria (`AC`) are mandatory. A compact record puts the same items in four sections.

### Trace goals and risks

Give a goal, a non-goal, a guarantee or a risk an ID when another line will cite it. Plain prose is enough for the problem and its context. Keep obligations in the rules. Leaving the cleanup schedule alone sets a boundary, while refusing an expired reservation when the cleanup runs late is a guarantee that needs a criterion.

A mitigation says which rules reduce the risk, and a check says which criteria exercise it. A risk can have neither, like `RISK-02`. A link records a relation and nothing more. `DEC-01` shows who accepted the consequence of `RISK-02`, and a review says whether `AC-01` holds.

### Trace an expected impact

An impact is a consequence outside the rules that somebody has to handle, such as a page that becomes wrong. The bold word names its area. A task of the plan answers it.

```markdown
- M01.TASK03 (IMP-01): Name the deadline in `docs/booking.md`
```

The check of the plan names an impact that no task answers. If there is none at all, write one reason in place of the list, as `- **No impacts** Only a private test fixture changes.`

An impact does not count towards coverage, progress or approval. [Follow the links in Trace](../guides/spec-ui.md#follow-an-expected-impact) to see each one with its tasks.

### Write an acceptance criterion

A criterion is a test that can fail. It has a short title, the rules that it covers and the behavior in steps.

```markdown
- AC-01 (FR-01): Reject a late booking
  - Given a reservation expires at noon
  - And its row is still present
  - When I try to pay at noon
  - Then checkout refuses the payment
  - But the seat count stays unchanged

- AC-02 (FR-01, NFR-01): Apply the same cutoff in the API
  - Constraint: Read the clock once per request.

  #### Scenario Outline: Check the deadline

  - Given a reservation expires at noon
  - When I call the API at `<time>`
  - Then the decision is `<decision>`

  ##### Examples:

  | time     | decision |
  | -------- | -------- |
  | 11:59:59 | accept   |
  | 12:00:00 | reject   |

- AC-03 (NFR-02): Bound response time
  - Constraint: Each response takes at most 50 ms on the test machine.
```

Start with `Given` when the context matters. Follow `When` with `Then`. `And` and `But` continue the same phase. For several contexts under one criterion, start each with `#### Scenario: Title` or `#### Scenario Outline: Title`. Only an outline takes examples, and each row is one case. A `<name>` in a step is a column of the table. `Constraint:` states a measurable limit.

A criterion keeps one ID for all its scenarios, examples and constraints. Include the case that separates correct behavior from a plausible bug, such as noon itself.

In **Read**, choose an example to fill the steps of its outline. **Trace** follows the criterion through its validations, evidence and evaluations.

### Trace a choice

A question names who can answer it and what the answer changes. `Suggested` is what the author would do, and it decides nothing. A decision says who made it, when, where and why.

| Situation | What to write |
|---|---|
| A person decided | `Decided by`, `Date` and `Source`, and the reason in a paragraph. |
| An agent decided it on its own | `- **Decided by** Agent` alone. The approval of the record dates it. |
| The answer can wait | A decision with **Defers** and a paragraph **Revisit when**. |
| The plan should decide | A question with `- **Delegated to** Plan`. The plan answers it with **Answers**. |
| An earlier decision no longer holds | A new decision with **Supersedes**. The earlier one stays. |

This one puts a question off.

```markdown
#### DEC-03

**Leave slow payments for later**

- **Defers** [Q-01](#q-01)
- **Affects** FR-01
- **Decided by** Ana Lima
- **Date** 2026-12-14
- **Source** Comment on the draft

Nobody knows how often a bank takes that long.

**Revisit when** One month of payments is measured.
```

Decisions of the requirements and of the plan share one sequence of numbers. In [Read](../guides/spec-ui.md#trace-a-decision), follow an ID to the entry that explains it.

## The design in a plan

Sections 1 to 3 of `plan.md` explain the design. The milestones and the final validation say what to do and how to prove it. A few lines have a fixed form, so that `faber approve` and [`faber ui`](../guides/spec-ui.md) can show them where they matter.

```markdown
## 2. Decisions and Parts

### Parts

- **`expiry.go`** — Holds the rule and receives the instant.
- **Checkout and the API** — Read the database clock and ask the rule.

### Decisions

#### DEC-02

**Pass the instant to the rule**

- **Answers** [Q-02](requirements.md#q-02)
- **Affects** FR-01
- **Decided by** Agent

A test can supply noon without waiting for a clock.

**Alternative** Read the clock inside the rule. Every test would then need a fake clock.

## 3. Strategy and Order

- **Branch** `fix/reservation-expiry`, from `main`

The rule comes first, because both callers need it.

### Open risks

- A read on a replica can lag behind the clock of the primary.

## 4. Milestones

### M01: Enforce the deadline

- **Delivers** Checkout and the API refuse a reservation at its deadline.
```

| Where | Line | What it says |
|---|---|---|
| Section 2, **Parts** | `- **Name** — role` | A piece that carries the design, and what it does. At least one. |
| Section 2, **Decisions** | `#### DEC-02` | A [choice](#trace-a-choice), with one paragraph **Alternative** for what lost. |
| Section 3, first line | `- **Branch** name` | Where the work happens. |
| Section 3, **Open risks** | One item per risk | What this plan does not remove, or `None known.` The owner reads it again before approving. |
| Section 4, under a milestone | `- **Delivers** text` | What holds once the milestone closes, when its title does not say it. |

**Where do the files go?** In the task that changes them. A page of documentation or an ADR is a task too, linked to the impact it answers, so its checkbox and its evidence follow it into `execution.md`.

**When does a milestone close?** When its closure criteria hold, and before the next milestone starts. Put a check that needs a published or installed result in the final validation. If you record work on a later milestone first, `faber execution record` warns you and names what is still open.

A plan that came before Faber recorded approvals, with the status `unrecorded`, can lack its parts and its open risks.

## Read a milestone

After design approval, run `faber execution new <id>`. The file it creates has two sections:

- **Progress** is computed from the plan and the entries. A table counts what holds in each milestone and names what is open. Below it stand the limits of the evidence, then one checklist per milestone. Each item repeats its title and links from the plan and leads to the entry it stands on. An open item that once held says which entry reopened it.
- **Evidence** is a log that only grows. Each entry has a title that states the result, the date with the commit, and one line per result or cause.

The first word of a line says what it does. **Done** is for tasks, **Passed** and **Failed** for checks. **Reopened** gives the cause that undid a mark, and **Also reopened** lists the closure and the final checks that fell with it. **Observed** changes no mark. **Limit** says what the evidence does not cover, until an entry has **Lifted** it. **Corrects** and **Repairs** name earlier entries, whose text stays.

```mermaid
stateDiagram-v2
  accTitle: The marks of an item
  accDescr: An item starts open. A task that is done or a check that passes marks it. A failed check stays open. A reopening takes the mark away until the item is done or passes again. A marked check can pass again with a newer result.
  [*] --> Open
  Open --> Marked: Done or Passed
  Open --> Open: Failed
  Marked --> Marked: Passed again
  Marked --> Open: Reopened
```

Never edit the first section. The next `record` writes it again from the entries and shows each line that somebody else had put there. [Record the first result](../guides/record-evidence.md#record-the-result).

## Follow a repair

The first evaluation raised `REV-001`: a retry in the API was still accepted at noon, and no test had retried a request. The implementer records what happened.

```markdown
### EV-002

**A retry in the API still accepts noon**

- **Recorded** 2026-12-15 on 4c1d9e0
- **Reopened** M01.VAL01 ([REV-001](review.md#rev-001)): the test never retried a request.

### EV-003

**The API asks the rule again before a retry**

- **Recorded** 2026-12-16 on 8d4e5f6
- **Repairs** [EV-002](#ev-002)
- **Passed** M01.VAL01 ([REV-001](review.md#rev-001)): `make test-expiry`: 8 passed, with a retry.
- **Passed** M01.CLOSE01: `make check` exited 0.
```

The implementer names the finding on both results. Faber adds the link to the entry that a repair answers. Unaffected work keeps its marks. The finding stays open until an independent reviewer resolves it.

Open `review.md`. Its first section says how the change stands: the latest verdict, what nobody checked, each finding with the evaluation that closed it and the history. `EVAL-001` still describes the first revision. [Review a repair](../workflow/review.md#close-the-loop).

## Start a spec

```bash
faber spec new expire-stale-reservations --compact
```

The command creates the directory with the draft of `requirements.md` and prints the new ID. A unique slug works in every command.

**A spec is created once.** Run the command again and Faber names the spec that already has the slug. The other records join a spec that exists, so a mistyped slug is an error and never a second spec.

**Two specs can share a slug.** Use the full ID from `faber status` to address one, and `--date YYYY-MM-DD` to start another on purpose.

### Answer one question first

Start with research when a fact is in dispute. If nobody agrees on which clock decides the deadline, find out before the requirements settle:

```bash
faber research new expire-stale-reservations
```

A research answers one question, and its first two sections are enough to decide:

```markdown
## 1. Answer

**Which clock decides that a reservation expired?**

The database clock. Checkout and the API ask two clocks today, and both can accept the same seat.

- **Limit** Nothing ran under production load.

## 2. Recommendations and Open Points

- REC-01 (REF-01): **Fix** — Checkout trusts the clock of its own server
  - `pay.go:41` compares with the local time. In 3 of 200 runs both callers accepted the same seat.

- REC-02 (REF-01, REF-02): **Adopt** — Read the database clock once per request
  - It costs 0.4 ms.
  - Against: One more argument in four callers.

- REC-03: **Open** — Does a payment that started before the deadline count?

## 3. Sources

- REF-01: Two-client run on the test cluster, 2026-12-13. 200 runs, failures included.
- REF-02: PostgreSQL 18 manual, section 9.9, date and time functions.
```

| Word | What it asks of the reader |
|---|---|
| **Fix** | Something is wrong today. |
| **Adopt** | Start doing this. |
| **Open** | Someone has to decide or measure it. |
| **Keep**, **Defer**, **Reject** | Nothing. The point is closed until new facts appear. |

A `Limit` names what the author did not examine and that could change the answer. Tables, diagrams and long runs go in an optional last section, `## 4. Evidence`, where headings are free. Keep cloned material in `.work/refs/`.

**Link each point from the item that answers it.** Write `[REC-01](research.md)` in the rule, the decision or the task that takes it up, or in the non-goal that leaves it out. While a decision waits, the checks and [`faber approve`](../reference/cli.md#faber-approve) list each point to fix, adopt or settle that no item answers. This is the check of the [requirements above](#write-the-requirements) without the sentence that names `REC-03`:

```text
$ faber requirements check expire-stale-reservations
Faber requirements check · 2026-12/13-expire-stale-reservations
  requirements.md  recognized  sha256:33bcc77d…
    L58  Q-01  open       Does a payment that started before the deadline count?
    L69  Q-02  delegated  Where does the rule read the clock?
    REC-03  unanswered  Open — Does a payment that started before the deadline count?
Hint: No item answers these points of the research. Link each one, as [REC-03](research.md), from the item that takes it up or leaves it out. If nobody decided that yet, ask the owner
```

The list never fails a check, and a link says where the answer is, not that it is a good one. Read both. [ADR 0024](../internals/adr/0024-answer-one-question-in-a-research.md) explains the format.

## Read what exists

| I need to… | Command |
|---|---|
| See every spec and the records it has | `faber status` |
| See where one stands: states, open items, findings | `faber status <slug>` |
| Read a record | `faber requirements show <slug>` |
| List its items, or read one with everything that names it | `faber requirements show <slug> --index`, or `--item FR-01` |
| Check a record before asking for approval | `faber requirements check <slug>` |
| Record the decision on the scope or the plan | `faber approve <slug>` |

Every command reads the files as they are now. Nothing is cached. A file Faber does not recognize stays readable through `show`, and its state is reported as `unrecognized` instead of being guessed. [Record commands](../reference/cli.md#record-commands) lists them all.

## When the rule changes

Check whether execution has started before deciding where to record the change.

| What happened | What to do |
|---|---|
| A test fails against the rule you agreed on | Same spec. Reopen the affected plan items and [reassess the repair](../workflow/review.md#close-the-loop). |
| The owner wants to change an approved rule before execution or review | [Edit the rule](#change-an-approved-rule), then approve again. |
| The rule itself changes after execution or review starts, such as a new grace period after noon | New spec. Run `faber spec new add-checkout-grace-period` and cite the earlier ID in its context. |

### Change an approved rule

1. **Commit the approved text.** The next approval compares with it.
2. **Edit the rule in its place.** If a later reader needs to know why it changed, add a [decision](#trace-a-choice) with the reason.
3. **Read what the change touches.** The check lists it, with the items that cite each one.
4. **Ask the owner again.** `faber approve <id>` shows the lines that changed. The plan that followed the earlier text needs a new decision too.

Here somebody reworded `FR-01` after the approval:

```text
$ faber requirements check expire-stale-reservations
Faber requirements check · 2026-12/13-expire-stale-reservations
  requirements.md  recognized  sha256:8f78a44c…
    L65  Q-01  open  Does a payment that started before the deadline count?
  requirements.md changed since Ana Lima approved it on 2026-12-14
    FR-01  changed  cited by AC-01, IMP-01, RISK-01, Q-01, Q-02, DEC-02
  The owner has to approve this text again
```

**After an approval, never give a number a new meaning.** A removed `FR-02` leaves a gap. If the number comes back for another rule, every link and every earlier evaluation that names it now says something else, and the check can only tell you that the text changed.

`faber execution new` freezes both files, even before the first entry. A later fact that leaves them as they are is an observation in the execution. [ADR 0025](../internals/adr/0025-write-the-records-in-markdown.md) explains why nothing but the decision itself needs a command.

Next: [Living documentation](documentation.md)
