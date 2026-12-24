# specs/

Each directory here is a spec: one change, from the first question to the last review. Its versioned records are the requirements (`requirements.md`), research that answers one question (`research.md`), the implementation plan (`plan.md`), execution and evidence (`execution.md`) and the independent review verdicts (`review.md`).

They live beside the code, so decisions, acceptance criteria and verification evidence are reviewed in pull requests instead of vanishing in chat transcripts.

To read a spec in a browser, run `faber ui <id-or-slug>` and open the printed address. Append `/plan` to follow the milestones. Every page reads the records as they are on disk, and the server stops with Ctrl+C.

## Author a record

Confirm the project, dated spec and exact intent. A request to edit an existing record cannot authorize creation. Ordinary Markdown stays readable in a text editor. A new guarded operation is opt-in until it has passed independent evaluation and the owner has accepted it individually.

Before project access run `faber version --json`. Verify the commands, `authoring.limits.version` and exact role, subject, action, fields, selectors, relations and phase within `authoring.operations`. Stop on unsupported or uncertain operations. Follow the owning skill for complete calls. Inspect the record and affected items at one digest. An empty field, a missing draft and a protected record require different decisions.

For a typed change, prepare the authorized scope independently from the operations. Send one JSON array on stdin. Use `--dry-run` for a read-only proposal or `--save` for an authorized private archive under `.work/tmp/`. Whoever checks the proposal needs only standard output. Compare every target, selector, generated effect and changed byte against the request. Keep the returned `review` reference separately. Submit the complete proposal with `--from` and `--review`. Never reconstruct its input from a summary.

Save the writer status separately from its receipt. If interrupted, use the owning command's `reconcile` with the original proposal and review reference. Report possible outstanding writes, missing replies, observed effects, differences and the current check separately. Never retry automatically. Matching bytes cannot show who wrote them.

### Approve the exact revision

Run the record check. Then the owner runs `faber approve <id>` at a terminal, once for the requirements and once for the plan. The command shows what is still open and what changed since the last approval, and asks one question. An agent never answers it. If the owner decided somewhere else, an agent can record that decision with the digest they read, their name and that place. Without a terminal the command prints the complete call. Faber records the decision and does not verify the person. Checks cannot supply consent. Commit each approved record before you edit it, because the command takes the earlier text from the Git history.

A change to an approved rule needs a new approval of the affected records. Edit the rule, or record a sourced amendment when a later reader needs the reason. Creation of `execution.md` freezes both baselines. Earlier approvals and decisions stay in the file. After an edit by hand the earlier text is only in the Git history. An amendment keeps it in the record too.

### Keep the history legible

The first line of a record names its format and language, as in `<!-- faber:requirements v7 en -->`. Requirements use v7. The other four use v8. Under the title comes one short list of fields, and Faber writes it:

```markdown
- **Track** standard (compact)
- **Status** pending
```

`Status` is `pending`, `approved`, `amendment proposed` or `reopened`. After a decision the list also says who decided, when and where. `unrecorded` marks a record from before Faber wrote approvals. Digests stay in a comment below the list. Never edit those lines or that comment by hand. Only `Examined`, in a research, is the author's to correct. Put a note in a paragraph below them.

Preserve earlier formats as raw source until an explicitly authorized conversion has verified any original pins and compared the result with the original records. A harness update never converts team records.

Each citable impact belongs in full section 8 or compact section 4, before risks and choices. For example, `- IMP-01 (FR-01): **Docs** — Explain the cutoff.` names the source rule and area. Both are optional. A task can declare `- M01.TASK01 (IMP-01): Document the cutoff.` This link describes intended work. Validations still cite ACs. When there are no impacts, write one exclusive `- No impacts: <reason>` with a concrete reason. Prose alone cannot fill this field. Removed IDs stay reserved in the owning preamble. Leave every surviving ID unchanged.

## Structure

```text
specs/{YYYY-MM}/{DD}-{slug}/
  requirements.md   # Problem, scope, non-goals, requirements and acceptance criteria
  research.md       # (Optional) One question, its answer, what to do and on which sources
  plan.md           # Technical design, milestone items, validation and final check IDs
  execution.md      # Computed progress, then one log of evidence
  review.md         # Independent diff audit against requirements, plan and architecture
```

- `{YYYY-MM}`: month when the spec started (local timezone).
- `{DD}`: starting day prefix for chronological ordering.
- `{slug}`: short, stable `kebab-case` slug (3 to 6 words, e.g. `expire-stale-reservations`, `rate-limit-login-attempts`).

## Recover the session

Run `faber status` to list the specs and `faber status <id>` to see where one stands. `faber <command> --help` explains every command. Check the actual working tree and the authorized scope before acting.

Markdown is authoritative. Keep generated markers and numbered headings. Preserve stable ID prefixes, field labels and verdict tokens in every language. A check validates structure only. An earlier format requires an explicit conversion. Changing a marker alone loses the contract.

## Answer of the research

`research.md` answers one question. Its first two sections are enough to decide, and the sources follow. The question and every title take one line, with up to 100 characters. Add `## 4. Evidence` only for a table, a diagram or a run that a reader needs in order to check the answer.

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

| Word | What it says |
|---|---|
| **Examined** | Under the title, the day and the commit that the author read. |
| **Limit** | What the author did not examine and that could change the answer. |
| **Fix** | Something is wrong today. |
| **Adopt** | Start doing this. |
| **Open** | Someone has to decide or measure it. |
| **Keep**, **Defer**, **Reject** | The point is closed until new facts appear. |

Link each point from the item that answers it or leaves it out, as `[REC-01](research.md)`. While a decision waits, the checks list the points to fix, adopt or settle that no item answers.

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

The example leaves `RISK-03` unanswered. `DEC-01` accepts only the delay described in `RISK-02`. If you add links while converting earlier records, identify them as editorial additions and preserve the original decisions.

FRs and NFRs can name one or more goals. Criteria cite only FRs and NFRs. Indent each response under its risk by two spaces. Keep the words `Mitigation` and `Check` in English. A mitigation can stand alone or cite rules. A check names one or more criteria. Give each response its own explanation. A risk can have no response yet.

A rule can support several goals or mitigate several risks. Write it once. List each target once per response. `Affects` on a decision or question and `Changes` on an amendment can also name goals, non-goals and risks. A link records a relationship. Only an explicit decision identifies who accepted a consequence. A check describes the example tested. Follow the criterion to its validation, evidence and review for the actual result.

## Acceptance criteria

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

### Amend a rule before execution

Preserve the current declaration while the amendment is pending. After a sourced confirmation of an approved change, apply the exact replacement once and preserve the prior meaning in the amendment. Review the affected approvals. Here the owner confirmed on the following day.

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

Use `- Authorized by [DEC-02](#dec-02)` in place of confirmation fields only when that decision expressly authorizes the change. `Changes` can also name a linked decision. The reviewer verifies the authority and meaning. Run `faber requirements check <id>` and `faber plan check <id>`. Inspect outstanding choices with `faber status <id>`.

Creation of `execution.md` freezes both input files, even before the first entry. Record later facts that leave the baseline unchanged as an observation with `faber execution record`, naming the choice, date and source. For a changed baseline open a linked, dated spec. During an explicit format conversion verify both original hashes first. Preserve the original records for comparison. A drafting question with unknown outcome uses `- **Origin** Draft` and `- **Outcome** Unrecorded` in place of an assignment. Never infer delegation or approval from later work.

## Evidence of the execution

`execution.md` has two sections. Faber computes the first from the plan and the entries: how many items of each milestone hold, the limits that stand and the entry behind every mark. The second is a log that only grows.

```markdown
### EV-004

**The deadline itself is refused again**

- **Recorded** 2026-12-13 on 1f2e3d4, uncommitted
- **Repairs** [EV-003](#ev-003)
- **Done** M01.TASK01
- **Passed** M01.VAL01 (REV-001): `sh expiry-check.sh`: 3 passed.
- **Limit** M01.VAL01: one time zone.
```

| Word | What it says |
|---|---|
| **Recorded** | The date and the commit the project held, with `uncommitted` when files outside `specs/` differ from it. It is not proof of where the checks ran. |
| **Repairs** | The entries that had reopened or failed what this one marks. Faber derives it. |
| **Done** | Tasks that are finished. |
| **Passed**, **Failed** | Checks that ran, with their result. |
| **Reopened** | Marks that no longer hold, with the cause. |
| **Also reopened** | The closure of the milestone and the final checks that fall with them. Faber derives it. |
| **Observed** | A fact that changes no mark. |
| **Limit**, **Lifted** | What the evidence of an item does not cover, until an entry lifts it. |
| **Corrects** | An earlier entry that says something wrong. Its text stays, and the items that rest on it name the correction. |
| **Archived** | Marks transcribed from before the log. They prove nothing. |

## Evaluations of the review

`review.md` has two sections. Faber computes the first from the evaluations: the latest verdict, what nobody checked, each finding with the last word about it and each criterion with the evaluation that checked it. The second is a log that only grows.

```markdown
### EVAL-002

**The deadline itself is refused**

- **Verdict** APPROVED
- **Reviewed** 2026-12-14 on 37a1ee3
- **Limit** One time zone.

<!-- faber:reviewed content sha256:eb5bd1f4… after EV-004 -->

#### Findings

- **Resolved** [REV-001](#rev-001): the request at noon is refused, see [EV-004](execution.md#ev-004).

#### Criteria

- **Passed** AC-01: three requests around noon gave the expected answer.
- **Carried** AC-02–AC-04 from [EVAL-001](#eval-001): `git diff` is empty for the rule that they test.

#### Checks

I ran `sh expiry-check.sh` with and without the repair.
```

| Word | What it says |
|---|---|
| **Verdict** | `APPROVED`, `CHANGES_REQUESTED` or `BLOCKED`, from the reviewer. The open findings and the results must allow it. |
| **Reviewed** | The date and the commit that the reviewer read. The comment below keeps a digest of the project outside `specs/` and the last entry of evidence at that moment. |
| **Limit** | What the evaluation does not cover. |
| **Resolved**, **Partial**, **Open** | The last word about an earlier finding. One that nobody mentions stays open. |
| **Passed** | Checked in this evaluation. |
| **Carried** | Checked in the evaluation that the line names, with the reason why the result still holds. |
| **Failed**, **Missing** | A case failed, or nothing proves it. The line names the finding to repair. |
| **Deferred** | It belongs to a later phase, with the condition that completes it. |

A new finding is a heading such as `##### REV-002`, with a title in bold, its **Severity**, **Where** it is, the proof and the **Fix**.

## Rules

1. **Record the decision.** Keep proposed defaults, owner decisions and dated amendments separate. Link each criterion to the requirements it tests. Link each point of the research from the item that answers it or leaves it out, as `[REC-01](research.md)`.
2. **Keep the plan stable.** Name each part that carries the design and its role, the branch and the risks that stay open. Say what a milestone delivers. Group it into tasks, validations and closure criteria. Give each item a short first line. Indent the details below it. Close a milestone only on what can be proved before the next one. Group final checks by phase.
3. **Record what ran.** After approval use `faber execution new <id>`. Add each verified result with `faber execution record`, which computes the progress from the entries. State the result in the title, one result or cause per line, and as a limit what the evidence does not cover. Keep earlier entries intact. Name the finding on the line of a reopening and of its new result. Only the reviewer resolves a finding.
4. **Keep one review history.** After `faber review new <id>`, add each finished evaluation with `faber review record`. State the result in the title, a limit for what nobody checked, one result per criterion and one line about each earlier finding that you checked. A result can be carried from the evaluation that checked it when the reviewer says why it still holds. Earlier evaluations stay as they are.
5. **Strict separation from `docs/`:** living documentation (current architecture, guides, CLI/API reference, and permanent ADRs) lives exclusively under `docs/`. When a spec changes behavior or architecture, permanent knowledge is distilled into `docs/` via `faber-docs`; code, `README.md`, and `docs/` never depend on `specs/`.
6. **Text and versionable diagrams only (no binary media or HTML previews):** `specs/` accepts text only (Markdown, Mermaid, contract snippets). Binary media and HTML previews (`.png`, `.jpg`, `.jpeg`, `.gif`, `.webp`, `.webm`, `.mp4`, `.pdf`, `.html`, `.htm`) are forbidden under `specs/` and blocked by `specs-no-binaries` in `faber check`. Durable documentation images live in `docs/assets/<topic>/`, and disposable visual previews live in `.work/tmp/previews/<slug>/<view>.html` (never linked from `specs/`; accepted visual decisions must be written back into `requirements.md` or `plan.md`).
7. **No secrets or sensitive data:** everything in `specs/` enters Git history; never include tokens, passwords, private internal URLs, or customer payloads.
8. **Local workspace:** Keep references in `.work/refs/`. Only `.work/tmp/` is disposable. The entire workspace is gitignored. Before writing there, run `faber -C "<root>" check --json` and confirm `work-gitignored` passes. Inspect `faber -C "<root>" work prepare --dry-run --json`. If preparation is needed and authorized, run `faber -C "<root>" work prepare --json` before creating any files. Never claim existing material. Use the adopted project directory for `<root>`. Preserve the local cleanup marker. Never include personal notes in skill inputs or versioned records.
9. **Language:** a new draft names its language on its first line. Write the record in it, and keep an existing record in the language it already uses.
10. **Preserve history.** Convert the structure explicitly when adopting a new format. Preserve scope, dates, IDs, results and decisions. Distinguish an archived checkbox from a new verification. Never invent missing proof or a date.

## One word per record

Each record has one word. It names the skill that writes the record, the command that acts on it and the file itself:

| Record | Skill | Command | File |
|---|---|---|---|
| Requirements | [`faber-requirements`](../.agents/skills/faber-requirements/SKILL.md) | `faber requirements` | `requirements.md` |
| Research | [`faber-research`](../.agents/skills/faber-research/SKILL.md) | `faber research` | `research.md` |
| Plan | [`faber-plan`](../.agents/skills/faber-plan/SKILL.md) | `faber plan` | `plan.md` |
| Execution | [`faber-execution`](../.agents/skills/faber-execution/SKILL.md) | `faber execution` | `execution.md` |
| Review | [`faber-review`](../.agents/skills/faber-review/SKILL.md) | `faber review` | `review.md` |

`faber spec new <slug>` creates the spec, once, with the draft of its requirements. The other records join it later, each with its own `new`.

This `README.md` defines **where records live and how they are organized**. The skills in `.agents/skills/` define the content and quality of each one. Three more skills work around the records.

- [`faber-docs`](../.agents/skills/faber-docs/SKILL.md) -> living documentation and the project’s architecture decision catalog
- [`faber-preview`](../.agents/skills/faber-preview/SKILL.md) -> *(optional)* read a spec in the interface of `faber ui`, or compare separate design mockups in `.work/tmp/previews/`
- [`faber-challenge`](../.agents/skills/faber-challenge/SKILL.md) -> *(optional)* adversarial review of a decision, summarized in its record
