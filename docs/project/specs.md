# Specs

A spec is one change, from the first question to the last review. It has one dated ID, and its records sit together in one directory.

```text
specs/2026-12/13-expire-stale-reservations/
├── research.md        Optional. The answer to one question, and its sources.
├── requirements.md    What must be true, and how to tell.
├── plan.md            Design, milestones and planned checks.
├── execution.md       Computed progress, then one log of evidence.
└── review.md          Independent findings and every later evaluation.
```

The ID is `2026-12/13-expire-stale-reservations`: the day the spec started, then a slug of 3 to 6 words. The requirements come with the spec, as a draft. Add each other record when the work needs it. A [small fix](../workflow/lifecycle.md#proportionality-tracks) needs no spec at all.

## One word per record

Each record has one word. The skill that writes it, the command that acts on it and the file all carry that word, so what you say is what you type.

| Record | Skill | Command | File |
|---|---|---|---|
| Requirements | `faber-requirements` | `faber requirements` | `requirements.md` |
| Research | `faber-research` | `faber research` | `research.md` |
| Plan | `faber-plan` | `faber plan` | `plan.md` |
| Execution | `faber-execution` | `faber execution` | `execution.md` |
| Review | `faber-review` | `faber review` | `review.md` |

To write the requirements of a spec, ask your agent for `faber-requirements`, check the result with `faber requirements check` and read it in `requirements.md`. [ADR 0008](../internals/adr/0008-one-word-per-record.md) explains the choice.

## The fields under each title

Every record says where it stands in a short list right under its title. The list reads the same in the file, on your Git host and in [`faber ui`](../guides/spec-ui.md).

```markdown
<!-- faber:requirements v7 en -->
# Requirements — expire stale reservations

- **Track** standard (compact)
- **Status** approved
- **Decided by** Ana Lima
- **Date** 2026-12-13
- **Source** Answered at a terminal

<!-- faber:approval
     reviewed sha256:887cd35f…
     bound sha256:0587b203… -->
```

| Where | Fields, in this order |
|---|---|
| Requirements | `Track` and `Status`. After a decision also `Decided by`, `Date` and `Source`. |
| Plan | `Requirements` and `Status`. After a decision the same three. |
| Research | `Examined`, the day and the commit that the author read. |
| Execution | `Plan` and `Requirements`. |
| Review | `Requirements`. |

**Faber writes this list.** `Status` is `pending` until the owner runs [`faber approve`](../reference/cli.md#faber-approve). An amendment to an approved scope turns it into `amendment proposed` and then into `reopened`, with a link under `Amendment` in place of the decision. `unrecorded` marks a record from before Faber wrote approvals.

The labels stay in English in every language, and the first line names the language of the record. The digests and one line for each earlier approval sit in a comment, which a rendered page hides. A check refuses a missing, repeated or unknown field, another order and a wrong `Track`, `Status` or link. It says nothing about the decision: [`approval.state`](../workflow/lifecycle.md#check-the-revision-before-advancing) tells whether Faber wrote it for this exact text. A note of your own goes in a paragraph below the list. [ADR 0020](../internals/adr/0020-one-list-of-fields.md) explains the choice.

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

`faber plan new` requires [approved requirements](../guides/first-feature.md#approve-the-scope). `faber execution new` also needs an [approved plan](../guides/plan-a-feature.md#approve-the-design) for that exact scope. These decisions are required even for handwritten drafts. `faber review new` needs requirements that pass their structural check. If the spec has none, use `faber requirements new`. Architecture decisions live in a [numbered catalog](documentation.md#give-a-decision-a-permanent-address).

## Trace goals and risks

Give a goal, a non-goal or a risk an ID when someone will refer to it again. Plain prose is enough for the problem, context and incidental observations. Every family is optional. Keep the ID when editing or moving a declaration. Use uppercase letters and at least two digits. Gaps are fine.

| Declaration | Full section | Compact section | What it tells the reader |
|---|---|---|---|
| `G-01` | 3 | 1 | The outcome a rule supports |
| `NG-01` | 4 | 1 | A boundary of this delivery |
| `RISK-01` | 9 | 4 | What could happen and why it matters |

Keep each declaration at the top level. In compact section 4 put risks before the choice entries. Keep obligations in FRs or NFRs. For example, leaving the cleanup schedule alone sets a boundary. Rejecting an expired reservation even when cleanup runs late is an invariant that needs a criterion.

The following full example illustrates the notation. The people, dates and choices belong to the example. Keep the title, the fields and the numbered headings of your own draft.

```markdown
## 1. Summary and Problem

A late checkout can take a seat that someone else reserved.

## 2. Current Context (Repository Evidence)

Checkout and the API both read a reservation until cleanup removes it.

## 3. Goals

- G-01: Keep the seat available after expiry.
- G-02: Give callers the same answer at the deadline.

## 4. Out of Scope (Non-Goals)

- NG-01: Changing the cleanup schedule is outside this release.

## 5. Functional Requirements

- FR-01 (G-01, G-02): Reject reservations at or after expiry in both callers.

## 6. Non-Functional Requirements and Invariants

- NFR-01 (G-01): Delayed cleanup must never extend a reservation.

## 7. Acceptance Criteria

- AC-01 (FR-01, NFR-01): Apply the cutoff to a stale row
  - Given a stored reservation that expired at noon
  - When checkout and the API read it at noon
  - Then both reject the reservation

## 8. Expected Impacts (Architecture, Contracts, CLI/API, Docs)

- IMP-01 (FR-01): **Docs** — Document the cutoff for both callers.

## 9. Risks and Mitigations

- RISK-01: A stale row can let two customers claim a seat.
  - Mitigation (FR-01, NFR-01): Compare the deadline even when the row exists.
  - Check (AC-01): Exercise both callers at the deadline.
- RISK-02: A customer can still see an expired reservation.
  - Mitigation (FR-01): Reject the stale reservation at checkout.
  - Mitigation: Explain the delay in the help text.
- RISK-03: A slow clock on one client can shift its cutoff.

## 10. Decisions and Open Questions

#### DEC-01

**Keep the current cleanup schedule**

- Affects NG-01, RISK-02
- **Decided by** Owner
- **Date** 2026-12-13

The owner accepts a delay in removing the expired row for this release.
```

The example leaves `RISK-03` unanswered. `DEC-01` accepts only the delay described in `RISK-02`. Preserve those distinctions during a [format conversion](../guides/upgrades.md#convert-a-record).

FRs and NFRs can name one or more goals. Criteria cite only FRs and NFRs. Indent each response under its risk by two spaces. Keep the words `Mitigation` and `Check` in English. A mitigation can stand alone or cite rules. A check names one or more criteria. Give each response its own explanation. A risk can have no response yet.

A rule can support several goals or mitigate several risks. Write it once. List each target once per response. `Affects` on a decision or question and `Changes` on an amendment can also name goals, non-goals and risks. A link records a relationship. Only an explicit decision identifies who accepted a consequence. A check describes the example tested. Follow the criterion to its validation, evidence and review for the actual result.

The diagram palette change in this repository illustrates the distinction. In `14-portal-diagram-palette`, `NG-01` excludes a light theme. `FR-07` requires a color written in `classDef` to win over the palette. `AC-06` tests that guarantee. In **Read**, follow `FR-07` to `AC-06`. The exclusion contributes no result to the review.

## The design in a plan

Sections 1 to 3 of `plan.md` explain the design. The milestones and the final validation say what to do and how to prove it. A few lines have a fixed form, so that `faber approve` and [`faber ui`](../guides/spec-ui.md) can show them where they matter.

| Where | Line | What it says |
|---|---|---|
| Section 2, **Boundaries** | `- **Name** — Role` | A part that carries the design, and its role in it. |
| Section 2, **Decisions** | `#### DEC-01` | A [choice](#trace-a-choice), with the alternative that lost. |
| Section 3, first line | `- **Branch** name` | Where the work happens. |
| Section 3, **Open risks** | One item per risk | What this plan does not remove. The owner reads it again before approving. |
| Section 4, under a milestone | `- **Delivers** text` | What the milestone leaves working. |

Each line is optional. Leave out a group that would only say "none".

**Where do the files go?** In the task that changes them. A page of documentation or an ADR is a task too, linked to the impact it addresses, so its checkbox and its evidence follow it into `execution.md`.

**When does a milestone close?** When its closure criteria hold, and before the next milestone starts. Put a check that needs a published or installed result in the final validation. If you record work on a later milestone first, `faber execution record` warns you and names what is still open.

## Trace an expected impact

Give each consequence worth citing its own stable `IMP` ID. When the owner explicitly promises stability, such as keeping a response format unchanged, give that promise an ID too. Put these declarations at the top level of full section 8 or compact section 4, before any risks or groups of choices. One impact can cite several source rules. Omit the parentheses if no FR or NFR is its source. The short `**Area** — ` prefix is optional.

```markdown
- IMP-01 (FR-01): **Docs** — Document the cutoff for both callers.
- IMP-02 (FR-01, NFR-01): Keep the existing rejection response.
```

If there are no impacts, replace the entire list with one reason such as `- No impacts: Only a private test fixture changes.` A placeholder or an empty area label leaves work outstanding. Keep caveats in prose alongside the declarations.

A task can address several impacts and several tasks can address the same impact. Declare only the links the planner intends.

```markdown
- M01.TASK03 (IMP-01, IMP-02): Document the cutoff and the unchanged response.
- M01.TASK04 (IMP-02): Keep the current response in the API adapter.
```

Follow [the links in Trace](../guides/spec-ui.md#follow-an-expected-impact) to find an impact with no planned response. You can conclude that a link is missing only after inspecting a complete plan. An impact does not count towards coverage, progress or approval. Use `VAL` to check acceptance criteria and record what actually ran as evidence.

## Write an acceptance criterion

An acceptance criterion has a short title and links to its requirements. The indented body describes the behavior. Write the title and steps in the language of the record and keep the keywords as shown. Use two spaces of indentation and one line per step.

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

Start with `Given` when the context matters. Follow `When` with `Then`. Use `And` or `But` to continue the same phase. Repeat `When` and `Then` when a new action has its own outcome. For several independent contexts under one AC, start each with `#### Scenario: Title` or `#### Scenario Outline: Title`. Only an outline takes examples.

Write `Constraint:` for a measurable invariant. Place it alone or before all the scenarios it governs. An optional `- Note: ...` at the end explains a decision. Keep a single AC ID for the whole behavior. Every example and shared constraint contributes to its review result.

In outline steps, `<` through the next `>` marks a parameter, even inside a code span. Write `<decision>` in the step and `decision` in the table header. Put literal values such as HTML tags or `2 < 3` in the table cells. Keep HTML comments outside parameter names. A parameter inside a comment cannot supply a column. Ordinary scenarios treat angle brackets as text.

Keep the outer pipes of the table and put at least three dashes in each separator cell. Column names are distinct and match the placeholders exactly. Start a name with an ASCII letter or underscore and continue with letters, digits, underscores or hyphens. Each row supplies one nonempty value per column. Use plain text values without pipe characters. Separate headings and tables with blank lines. An HTML comment alone leaves a step, constraint or value incomplete.

Keep every row in the two-space indented table. Use one row for each required case, such as each viewport or each side of a deadline. Put expected messages in `Then`. A note only explains a decision.

In **Read**, choose an example to fill the steps of its outline. **Show template** restores the placeholders. **Trace** follows the AC through its validations, evidence and evaluations. **Plan** links each validation to the AC it covers. **Review** lets you expand its title without leaving the evaluation. A selected example illustrates a case. Only a recorded evaluation supplies a review result.

## Trace a choice

Give a choice an ID when another reader may need its reason. Use section 10 of full requirements or section 4 of compact requirements. A group can stay empty. Keep the field names and relations in English in every language. Use two or more digits per ID. Keep the ID when moving or retitling an entry. Allocate decision IDs across requirements and plan together.

### Full requirements example

In section 10, distinguish a suggestion from an actual decision. `Status` stays `pending` until a person approves the scope. Design approval is separate.

```markdown
### Questions

#### Q-01

**Should we export the report?**

- **For** Owner
- Affects FR-01

**Impact** An export needs a rule for private fields.

**Suggested** Wait for feedback from both clients.

### Decisions

#### DEC-01

**Defer the export**

- Defers [Q-01](#q-01)
- Affects FR-01
- **Decided by** Owner
- **Date** 2026-12-12

We need to know which fields readers share.

**Revisit when** Both clients finish the pilot.

#### DEC-02

**Use a single cutoff**

- Affects FR-01, AC-01
- **Decided by** Owner
- **Date** 2026-12-12

Two different cutoffs let a second client claim an expired seat.
```

A direct decision such as `DEC-02` needs no question. Write `- **Scope** Checkout` for a choice without specific rule IDs. To settle the deferral, add a decision with both `- Supersedes [DEC-01](#dec-01)` and `- Answers [Q-01](#q-01)`, matching the party named in `For`. A passed deadline leaves the question deferred. Keep the earlier entry. A decision can answer several questions by listing links separated by commas. Restate the outcome of each affected question when superseding a decision in the same record.

### Compact requirements example

In section 4 delegate only the technical choice. Describe the limits in its impact.

```markdown
#### Q-01

**Where should the rule read the clock?**

- **Delegated to** Plan
- Affects FR-01

**Impact** Both callers must agree on the instant of expiry.
```

Answer it in section 2 of the plan. Keep the requirements unchanged.

```markdown
#### DEC-01

**Pass the instant to the rule**

- Answers [Q-01](requirements.md#q-01)
- Affects FR-01
- **Decided by** Designer
- **Date** 2026-12-13

Tests can supply noon exactly without waiting for the clock.
```

### Publish a reviewed edit

An edit through the CLI has two inputs. The **scope** says what the instruction allows. The **operations** say what to change. Write the scope from the instruction and not from the operations, so that a mismatch shows up. This scope allows one new goal and nothing else.

```json
{"origin":"Owner request","role":"requirements","destination":"specs/<id>/requirements.md","required":[{"op":"add","target":"G"}],"exclude":["create"]}
```

These are the operations that go with it.

```json
[{"op":"add","kind":"G","text":"Keep the deadline visible."}]
```

Run the three commands separately and replace `<id>` with the dated ID. Pass the scope as one argument and the operations on standard input. Faber reads them from a file or a pipe and refuses JSON typed at a terminal. This example keeps both files in `.work/tmp/`, which Git ignores. In a new clone, `faber work prepare` creates it.

```text
faber requirements edit <id> --input - --scope '<scope>' --dry-run --json < .work/tmp/operations.json > .work/tmp/preview.json
faber requirements edit <id> --from - --review <reference> --json < .work/tmp/preview.json
faber requirements reconcile <id> --from - --review <reference> --writer-status <exit> --receipt '<receipt>' --json < .work/tmp/preview.json
```

1. **Preview.** Compare the path, the text and the effects with the instruction. Keep the whole JSON reply, and keep its `review` value separately.
2. **Publish.** If you may publish, send the unchanged preview on standard input. Keep the exit status and the JSON receipt separately.
3. **Reconcile.** Send the same preview with that exit status and receipt. While the record is still incomplete it exits 1, also when every change is there. If a reply is missing, use [the recovery procedure](../guides/troubleshooting.md#did-a-draft-edit-reach-the-file). Never send a proposal again automatically.

`faber plan edit` works the same way, with its own role and file. The [CLI reference](../reference/cli.md#reviewed-edits) lists every operation and field.

### Change an approved rule

Until `execution.md` or `review.md` exists, there are two ways to change an approved rule. Both need a new decision from the owner.

| | Edit the file | Record an amendment |
|---|---|---|
| **When** | The change explains itself, such as a corrected value or a missing case. | A later reader needs to know why the rule changed. |
| **What you do** | Commit the approved record. Then edit the Markdown and run [`faber approve`](../reference/cli.md#faber-approve) again. | Propose, confirm and approve again, as described below. |
| **Where the earlier text stays** | In the Git history, if you committed the approved record. `faber approve` then shows the lines that changed since. | In the record too, with the reason, the date and the person who confirmed it. |

An edit [reopens](../workflow/lifecycle.md#check-the-revision-before-advancing) the requirements and the plan that follows them, so both need a new approval.

An approved goal, criterion or plan has only the first way. The editors of the CLI refuse to change a record that was approved, so an agent edits the Markdown by hand, and only on the owner's explicit instruction. A reopened plan is the exception. Once its scope is approved, `faber plan edit` changes it.

### Amend a rule before execution

An amendment is a sourced proposal and a separate confirmation. Start by inspecting the rule and both approval states. The example below assumes both approvals are current, no execution or review has started, and `FR-01` contains the exact sentence above.

Use [the sequence above](#publish-a-reviewed-edit) for **each** request with the authorization for that step. Replace the scope's `required` list for the proposal with the following grants. Include the plan grant only if the plan is approved.

```json
[{"op":"amend","target":"AMD","links":[{"relation":"Changes","id":"FR-01"}]},
 {"op":"invalidate","target":"requirements"},{"op":"invalidate","target":"plan"}]
```

Submit one `amend` for one rule. Copy its exact text without the ID, goal links or list marker.

```json
[{"op":"amend","actor":"Engineer","source":"Cutoff proposal","date":"2026-12-13",
  "title":"Identify the callers","changes":["FR-01"],
  "before":"Reject reservations at or after expiry in both callers.",
  "after":"Reject reservations at or after expiry in checkout and the API.",
  "why":"A third caller is planned.","impact":"Verify both named callers."}]
```

Check that the original rule is intact. The requirements now show `proposed` and the earlier approvals cannot open execution. Inspect the allocated AMD ID. Here it is `AMD-01`. Wait for the owner's decision on that exact change.

If confirmed, use a new scope with these required grants.

```json
[{"op":"confirm","target":"AMD-01"},{"op":"replace-text","target":"FR-01","exact":"Reject reservations at or after expiry in checkout and the API."}]
```

Submit both operations in one request. The old and new values must match the proposal exactly.

```json
[{"op":"confirm","id":"AMD-01","actor":"Owner","date":"2026-12-14","source":"Cutoff decision"},
 {"op":"replace-text","id":"FR-01",
  "old":"Reject reservations at or after expiry in both callers.",
  "new":"Reject reservations at or after expiry in checkout and the API."}]
```

The confirmed change needs a new decision on the scope and then one on the plan. Run [`faber approve <id>`](../reference/cli.md#faber-approve) once for each.

When reading an older amendment, distinguish the previous wording, the change and the evidence of authority. This example records a change to a criterion. The owner confirmed it on the following day.

```markdown
#### AMD-01

**Include the exact deadline in the test**

- Changes AC-01
- **Changed** 2026-12-13
- **Confirmed by** Owner
- **Confirmed** 2026-12-14
- **Source** Owner comment on the cutoff proposal

**Before** Check a request after noon.

**After** Check noon itself as well.

**Why** An inclusive comparison passes the original test.

**Impact** Update the validation and repeat the boundary check for review.
```

An existing `- Authorized by [DEC-02](#dec-02)` points to the decision that expressly authorized the change. `Changes` can also name a linked decision. Verify the authority and meaning independently. The link cannot stand in for scope or design approval. Run `faber requirements check <id>` and `faber plan check <id>`. Inspect outstanding choices with `faber status <id>`.

Creation of `execution.md` freezes both input files, even before the first entry. Record later facts that leave the baseline unchanged as an observation with `faber execution record`, naming the choice, date and source. For a changed baseline open a linked, dated spec. During an explicit format conversion verify both original hashes first. Preserve the original records for comparison. A drafting question with unknown outcome uses `- **Origin** Draft` and `- **Outcome** Unrecorded` in place of an assignment. Never infer delegation or approval from later work.

Older records can lack exact dates. During a verified conversion use `- **Origin** Historical` with `Unrecorded` for a missing actor or date. Preserve a known bound such as `Before release`. For an amendment use `Recorded` instead of `Changed` when only the disclosure date is known. `Confirmation` can be `Unrecorded` for a historical amendment. An active proposal uses `Pending`.

In [Read](../guides/spec-ui.md#trace-a-decision), follow an ID to the entry that explains it. The source line belongs to the inspected revision. In a new revision, resolve the ID again.

## Read a milestone

Start with the decision at the top of `requirements.md`. Separate the owner's decisions from suggested defaults and questions. If a change was recorded as an amendment, its entry names the date, the affected IDs, the person who decided and the impact. A structural check can pass with the decision still pending.

Follow `AC-01 (FR-01, NFR-01)` to the rule and invariant it tests. When a rule or a choice depends on [research](#answer-one-question-first), follow its `REC-01` to what was found and from there to the source.

In `plan.md` read the tasks, validations and closure criteria of one milestone. The first line of each item must make sense on its own. Put implementation details, commands and expected failures on indented lines below it. Group the final integrated checks by phase.

After design approval, run `faber execution new <id>`. The file it creates has two sections:

- **Progress** is computed from the plan and the entries. A table counts what holds in each milestone and names what is open. Below it stand the limits of the evidence, then one checklist per milestone. Each item repeats its title and links from the plan and leads to the entry it stands on. An open item that once held says which entry reopened it.
- **Evidence** is a log that only grows. Each entry has a title that states the result, the date with the commit, and one line per result or cause.

The first word of a line says what it does. **Done** is for tasks, **Passed** and **Failed** for checks. **Reopened** gives the cause that undid a mark, and **Also reopened** lists the closure and the final checks that fell with it. **Observed** changes no mark. **Limit** says what the evidence does not cover, until an entry has **Lifted** it. **Corrects** and **Repairs** name earlier entries, whose text stays. An item that rests on a corrected entry names the correction too. These words are in English in every language, like the labels under each title.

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

[Record the first result](../guides/record-evidence.md#record-the-result).

## Follow a repair

Suppose the first evaluation raises `REV-001` after a local test passed. The implementer records what happened.

```markdown
### EV-002

**Checkout still accepts a reservation at noon**

- **Recorded** 2026-12-14 on 3c1b2a0
- **Reopened** M01.VAL02 (REV-001): checkout reads the row before the rule.
- **Also reopened** M01.CLOSE01

### EV-003

**Both clients refuse the stale row at noon**

- **Recorded** 2026-12-15 on 8d4e5f6
- **Repairs** [EV-002](#ev-002)
- **Passed** M01.VAL02 (REV-001): `make test-clients`: 6 passed, checkout and the API at all three times.
- **Passed** M01.CLOSE01: `make check` exited 0.
```

The implementer names the finding on both lines. Faber adds the closure that falls with the check and the link to the entry that a repair answers. Unaffected work keeps its marks. The finding stays open until an independent reviewer resolves it.

Open `review.md`. Its first section says how the change stands: the latest verdict, what nobody checked, each finding with the evaluation that closed it and the history. Follow `EVAL-002` to read how the reviewer checked `REV-001` on the new revision. `EVAL-001` still describes the first one. [Review a repair](../workflow/review.md#close-the-loop).

## Start a spec

```bash
faber spec new expire-stale-reservations --compact
```

The command creates the directory with the draft of `requirements.md` and prints the new ID. A unique slug works for ordinary reads. Use the full dated ID for reviewed edits, their destinations and reconciliation.

**A spec is created once.** Run the command again and Faber names the spec that already has the slug. The other records join a spec that exists, so a mistyped slug is an error and never a second spec.

**Two specs can share a slug.** Use the full ID from `faber status` to address one, and `--date YYYY-MM-DD` to start another on purpose.

### Answer one question first

Start with research when a fact is in dispute. If nobody agrees on which clock decides the deadline, find out before the requirements settle:

```bash
faber spec new compare-expiry-clocks
faber research new compare-expiry-clocks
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

**Link each point from the item that answers it.** Write `[REC-01](research.md)` in the rule, the decision or the task that takes it up, or in the non-goal that leaves it out. While a decision waits, the checks and [`faber approve`](../reference/cli.md#faber-approve) list each point to fix, adopt or settle that no item answers:

```text
$ faber requirements check compare-expiry-clocks
Faber requirements check · 2026-12/13-compare-expiry-clocks
  requirements.md  recognized  sha256:59be16b0a7c1c70e02c8f9c5bd6c3f2b5a3a7bb6d6a92a2a54c84c5b0f0f1a11
    REC-03  unanswered  Open — Does a payment that started before the deadline count?
Hint: No item answers these points of the research. Link each one, as [REC-03](research.md), from the item that takes it up or leaves it out. If nobody decided that yet, ask the owner
```

The list never fails a check, and a link says where the answer is, not that it is a good one. Read both. [ADR 0024](../internals/adr/0024-answer-one-question-in-a-research.md) explains the format.

### Add linked items

Fresh requirements drafts have no numbered declarations. You can write the declarations directly in Markdown. To ask for a [guarded draft edit](../reference/cli.md#faber-requirements-edit), name the behavior and the example together. The `@expiry` alias refers to the new rule, even if the file already contains other rules. In a scope for `requirements`, use the following `required` grants.

```json
[{"op":"add","target":"FR"},{"op":"add","target":"AC","links":[{"relation":"Covers","id":"@expiry"}]}]
```

Pass the operations as a separate input.

```json
[
  {"op":"add","kind":"FR","as":"expiry","text":"Reject payment at or after expiry."},
  {"op":"add","kind":"AC","covers":["@expiry"],"title":"Pay at expiry",
   "body":"- Given a reservation expires at noon\n- When I pay at noon\n- Then payment is refused"}
]
```

Only the allocated IDs appear in the file. A fresh draft gets `FR-01` and `AC-01`. Use **Read** in the [spec interface](../reference/cli.md#faber-ui) to follow the links in either direction. Finish the surrounding prose and record the owner's decisions.

Before removing an item, inspect incoming links across all records. Check the removal and retirement in the preview. A line such as `- Retired: IMP-03` before the first section keeps the number reserved. Leave it in place. The retired ID can never name a new declaration or satisfy a link.

## Read what exists

| I need to… | Command |
|---|---|
| See every spec and the records it has | `faber status` |
| See where one stands: states, open items, findings | `faber status <slug>` |
| List only the plans, or only the reviews | `faber plan list`, `faber review list` |
| Read a record | `faber requirements show <slug>` |
| Check a record before asking for approval | `faber requirements check <slug>` |
| Record the decision on the scope or the plan | `faber approve <slug>` |

Every command reads the files as they are now. Nothing is cached. A file Faber does not recognize stays readable through `show`, and its state is reported as `unrecognized` instead of being guessed. [Record commands](../reference/cli.md#record-commands) lists them all.

## When the rule changes

Check whether execution has started before deciding where to record the change.

| What happened | What to do |
|---|---|
| A test fails against the rule you agreed on | Same spec. Reopen the affected plan items and [reassess the repair](../workflow/review.md#close-the-loop). |
| The owner wants to change an approved FR or NFR before execution or review | [Edit the rule or record an amendment](#change-an-approved-rule), then approve again. |
| The rule itself changes after execution or review starts, such as a new grace period after noon | New spec. Run `faber spec new add-checkout-grace-period` and cite the earlier ID in its context. |

Leave the old criteria and evaluations as they are. A criterion added afterwards makes the earlier reviews incomplete, and an ID reused for different behavior hides the change from every check.

Next: [Living documentation](documentation.md)
