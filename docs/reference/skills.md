# Skills

A skill is a Markdown file of instructions that an agent reads before doing one kind of work. `faber init` installs eight of them in `.agents/skills/`. Each one says what to produce, what the agent may edit and when it must stop and ask a person.

```mermaid
flowchart LR
  accTitle: The eight skills, in working order
  accDescr: Five core skills run in order, which is requirements, plan, implement, review and docs. Three optional skills support them. Research comes before the requirements. Challenge can inform a plan. Preview can show a proposal or read existing records at any stage.
  C("faber-challenge"):::open -.-> P
  S("<b>faber-requirements</b>"):::action --> P("<b>faber-plan</b>"):::action --> I("<b>faber-execution</b>"):::action --> R("<b>faber-review</b>"):::action --> D("<b>faber-docs</b>"):::action
  Q("faber-research"):::open -.-> S
  V("faber-preview"):::open -.-> P
  V -.-> I
  V -.-> R
  classDef action fill:#302d60,stroke:#a6a1ff,color:#f8fafc,stroke-width:1.5px
  classDef open fill:#1a2436,stroke:#9baec7,color:#f8fafc,stroke-width:1.5px,stroke-dasharray:5 4
```

## The eight skills

| Skill | Ask for it when you want to | It writes |
|---|---|---|
| `faber-requirements` | Agree on scope, testable criteria, impacts and [changes to approved rules](cli.md#approvals-and-amendments). | `requirements.md` |
| `faber-research` | Compare [cited evidence](cli.md#faber-research-edit) with current behavior. Optional. | `research.md` |
| `faber-plan` | Turn [approved requirements](cli.md#faber-plan-edit) into milestones, impact responses, validations and final checks. | `plan.md` |
| `faber-execution` | Build one milestone at a time and [record evidence](../guides/record-evidence.md) against the approved plan. | Code, tests and `execution.md` |
| `faber-review` | Audit a revision independently, [complete a pending round](cli.md#faber-review-edit) or [reassess a repair](../workflow/review.md#close-the-loop). | `review.md` |
| `faber-docs` | Update living documentation, [ADRs and their catalog](cli.md#faber-adr), and [navigation](cli.md#faber-docs). | `docs/` and `README.md` |
| `faber-preview` | Read a spec in [`faber ui`](../guides/spec-ui.md) or compare proposed designs. Optional. | Nothing for a spec. Disposable HTML for a mockup. |
| `faber-challenge` | Examine a hard-to-reverse choice and [return a recommendation](cli.md#faber-challenge-handoff) to the author. Optional. | Nothing |

**One word per record.** The same name identifies the skill, command and record, as in `faber-plan`, `faber plan` and `plan.md`. [Specs](../project/specs.md#one-word-per-record) lists all five.

**The skill carries the judgment. The command acts on the file.** Ask `faber-review` to challenge an implementation. Run `faber review check <id>` to check the structure of its report. A well-formed report can still [block the change](../workflow/review.md#record-a-verdict). ADRs [0007](../internals/adr/0007-skill-namespace.md) and [0008](../internals/adr/0008-one-word-per-record.md) explain the naming.

**One [criterion](../project/specs.md#write-an-acceptance-criterion) can cover several cases.** The planner links validations to the AC ID. The implementer verifies each assigned scenario, example row and constraint. The reviewer gives one result for the AC and names any case that failed or remains unverified.

## Ask for a preview

“Show me the plan” sends the agent to [`faber ui <id> --port 0`](cli.md#faber-ui). The agent verifies that the server is running and appends `/plan` to the printed spec address. If the agent cannot keep it running, it provides the command. Use **Read again** to refresh after an edit.

“Compare two possible checkout screens” calls for a separate offline mockup with labeled sample data, a visible notice and the path of its source record. For an authorized mockup the agent [prepares a fresh copy](cli.md#faber-preview-prepare) of the preview template and verifies the source link before customization. Check the finished mockup with [`faber preview check`](cli.md#faber-preview-check). Return the decision to the record author.

## What each skill may edit

| Skill | May edit | Leaves alone |
|---|---|---|
| `faber-requirements` | `requirements.md` | Code, `docs/`, the plan |
| `faber-research` | `research.md`, authorized reference material in `.work/refs/` and disposable analysis in `.work/tmp/` | Product files, other records and existing reference edits |
| `faber-plan` | `plan.md` | Code, `docs/`, branches and commits |
| `faber-execution` | Code, tests, `execution.md` checkboxes and evidence | Anything outside the approved plan |
| `faber-review` | The selected `review.md` only | All other checkout files. Keep proposals and receipts outside it. |
| `faber-docs` | `docs/`, ADRs, `README.md` | Product code and tests |
| `faber-preview` | Mockups in `.work/tmp/previews/` and local screenshots in `.work/tmp/screenshots/` | Code, `specs/`, `docs/` |
| `faber-challenge` | Nothing. Work in memory. | All project and workspace files. The owning author considers the summary. |

The CLI checks declared effects against the supplied scope. It cannot authenticate an actor, establish reviewer independence or restrict an agent's other tools. **Use your agent's permission settings to enforce file access.**

Committing, pushing, installing or deploying each needs separate authorization. An instruction to edit a draft gives no authority to create a missing record.

## Who approves what

On the [standard and architectural tracks](../workflow/lifecycle.md#proportionality-tracks), two decisions belong to a person.

| Decision | What the person reviews | Skill that records the sourced decision when authorized |
|---|---|---|
| [Scope](../guides/first-feature.md#approve-the-scope) | The complete `requirements.md` draft | `faber-requirements` |
| [Design](../guides/plan-a-feature.md#approve-the-design) | The complete `plan.md` draft for the exact approved requirements | `faber-plan` |

The person makes the decision and records it with [`faber approve`](cli.md#faber-approve). An agent never answers for them. It can record a decision that the person took somewhere else, with the digest they read, their name and that place. This also applies to drafts written by hand. Creating the plan needs current scope approval. Creating execution requires both [recorded approvals](cli.md#approvals-and-amendments) and freezes the two inputs before the first event.

A [new session](../workflow/sessions.md#resume-without-guessing) checks both indexes, verifies the original instruction and observes its limits. A passing check, recommendation, conversation summary or approved review cannot replace either decision. A changed scope requires a new design review. A later change to a frozen rule needs a linked spec.

## Use a skill

Most agents list the skills they find. Look for the `faber-` prefix in your agent's picker. [Connect your agent](../workflow/harness.md#connect-your-agent) covers the directories each tool reads.

If discovery is unavailable, give the agent the installed path.

> Read `.agents/skills/faber-requirements/SKILL.md`. Check the installed commands before opening the project. Follow our project instructions and investigate how reservations expire. Show me the draft requirements and stop before planning.

## Language

The skill files are written in English and are identical in every repository. That is what lets `faber update` [compare them with one baseline](manifest.md#managed-files).

A skill uses the record or page language and asks the CLI for project defaults. It never reads `.faber.json` to choose a language.

| What the skill writes | Language |
|---|---|
| `requirements.md`, `research.md`, `plan.md`, `review.md` | The language on the first line of the draft, set from `specs-lang` at creation |
| Evidence in `execution.md` | The language of the plan |
| A page or a decision that already exists | The one it is written in |
| A new page under `docs/` or a new ADR | The `docs-lang` that [`faber config show`](cli.md#faber-config) prints |

Code, commands and commit messages follow your project's own conventions. [Languages](cli.md#languages) lists the flags and environment variables that choose both values, and the command that changes them.

## What a skill leaves to the CLI

Each skill puts complete commands beside the decisions that lead to them. Substitute the project directory for `<root>` and a dated spec ID for `<id>`. Check the request against the proposed changes before a write. A well-formed result alone cannot establish permission or intent.

Start with [the installed capabilities](cli.md#version). For planning, execution and review, `faber -C "<root>" status <id> --summary --json` then locates the records and their digests.

| The skill does not | Because |
|---|---|
| Read `.faber.json` | [`faber config show`](cli.md#faber-config) prints the languages, from any directory. |
| Guess a record's path | `status` and [focused reads](cli.md#focused-reads) identify the dated record. Create one only when authorized. |
| Edit progress marks by hand | [`faber execution record`](cli.md#faber-execution-record) updates marks and adds the event under the same milestone or the final checks. |
| Rebuild the review index by hand | [`faber review index`](cli.md#faber-review-index) refreshes the table after the reviewer edits a draft. |
| Compute milestone counts or trace a criterion to its evidence | [`faber ui`](cli.md#faber-ui) shows them from the same inspection as `faber status`. |
| Decide whether `.work/` is safe | Check `work-gitignored` with `faber check` and inspect `faber work prepare --dry-run --json` before writing to a fresh checkout. Prepare only authorized paths. |
| Infer support from help | `faber version --json` lists commands and operation details. Help explains the syntax once support is established. |

[`TestHarnessPortableText`](../internals/architecture.md#claims-and-their-proofs) fails the build when a shipped skill names the manifest or one of its fields.

### Read a specific record

The skills use [focused reads](cli.md#focused-reads) by default. Select a known target directly and use the index for discovery. A full audit still needs the original records, diff and verification evidence.

| Record | Default selection |
|---|---|
| Requirements, research and plan | `show` with `--index`, `--item` or `--section` for each record |
| Review | `show` with `--index`, `--round` or `--round` and `--item` together |
| ADR | `show` with `--index` for one four-digit ID |

These thirteen queries and the [challenge handoff](cli.md#faber-challenge-handoff) are read-only. Use the handoff when a challenge has a clear destination and field. Otherwise keep the recommendation in the conversation. Only the owning author can propose an edit.

### Draft editing

Check the exact operation in [the installed catalog](cli.md#version). A skill uses the reviewed CLI workflow for an authorized edit marked `default: true`. A row marked `default: false` needs explicit opt-in for that operation on this task. Neither setting authorizes a write.

Check each operation against the original request. Some changes require a separate decision even when the CLI is the default.

| Editor | What the author verifies |
|---|---|
| `requirements edit` | This editor changes an approved rule only after a [sourced amendment and its confirmation](cli.md#approvals-and-amendments). The owner can also have the rule [edited by hand](../project/specs.md#change-an-approved-rule) and approve again. |
| `research edit` | Before retiring a source, check citations in research, requirements and the plan. |
| `plan edit` | A validation names the criteria it tests. This editor leaves an approved plan alone. |
| `review edit` | Only the independent reviewer can withdraw a new finding, resolve a prior one or complete the evaluation. |
| `adr edit` | Changing a Proposed decision's status needs the owner's explicit decision and matching catalog metadata. Update the row only if missing or different. Finish authorized relationship edits first. |
| `docs edit` | Changing a sidebar link needs authority for both the old and new destinations. |

For a requested [mockup](#ask-for-a-preview), `preview prepare` is the default for a fresh disposable file. Reading a spec uses `faber ui` and creates no mockup.

1. Run `faber version --json` alone. Before project access verify the needed commands in `capabilities`. For [reviewed edits](cli.md#reviewed-edits), require the matching reconciliation command, protocol 1 and the exact role, subject, action, phase, fields, selectors and relationships in `authoring.operations`. For `requirements edit` with `replace-text`, require `"exact":"new"` and put the authorized replacement in the grant’s `exact` field. If support is missing or uncertain, report the gap and stop.
2. Check the whole batch before preparing it. For example, adding a TASK and a VAL uses two different rows. If either lacks authority, support or required opt-in, stop before proposing either change. A person can still draft in Markdown. An agent must never bypass a refusal by hand. The one exception is [text that was approved](../project/specs.md#change-an-approved-rule) and that the owner tells it to change.
3. Derive the scope independently from the original instruction. Name the destination, required and permitted effects, selectors, links and exclusions. List links on the operation's grant and grant each generated effect separately. Check the exact before and after text, including generated IDs, before publishing once.
4. Preserve the intact proposal, separately held review reference, writer exit and any receipt. [Reconcile](cli.md#faber-requirements-reconcile) every attempt with the same command family. Report the writer's status, receipt, observed effects and current structural check separately. An [uncertain reply](../guides/troubleshooting.md#did-a-draft-edit-reach-the-file) stops further writes.

Execution evidence uses [`execution record`](cli.md#faber-execution-record) with the current digest. A [challenge handoff](cli.md#faber-challenge-handoff) is read-only. Neither uses the proposal workflow.

### How an operation becomes a default

Evaluate the highest impact in a request, including links and generated effects. Reuse one representative workflow across the operations it actually exercises.

| Operation | Evidence for adoption |
|---|---|
| Focused reads and challenge handoffs | Check correct selection, refusal of an invalid target and an unchanged project locally. |
| Reversible draft changes and disposable previews | Add a real agent workflow. Compare the request, files, CLI results and final report independently. |
| Removals, relationship changes and other sensitive changes | Also exercise a relevant failure and recovery, such as a concurrent edit before a removal. A focused local test can establish this behavior. |

For example, adding a goal on its own changes a draft. A batch that also adds a criterion covering two rules needs the stronger check. Preserve the distinction between a successful save and an incomplete document.

Check each claim against the evidence the agent saw. A preview shows the proposed change. The writer or its supervisor supplies process status. [Reconciliation](cli.md#faber-requirements-reconcile) inspects the current files and uses the status the caller supplied. A correct exit code paired with the wrong source still counts as a reporting error.

Each operation needs independent review and explicit owner acceptance of its exact contract. The owner can name several operations in one decision. An unintended write, an incorrect effect, a failed recovery or an inaccurate report keeps the affected operation optional. A new selector needs fresh evidence.

When reassessing an existing decision, preserve the original results and exclude inaccurate reports from the evidence for every affected operation. Have an independent reviewer check any other evidence for the same operation and scenario. A passing example alone cannot erase a failure or authorize adoption. If a required scenario loses its last valid report, the operation needs explicit opt-in.

## Add your own skills

Keep team skills in `.agents/skills/` beside the shared ones, under a different prefix such as `team-release`.

- Faber never edits them. An adoption lists the ones it finds under `custom_skills` in `faber init --json`.
- The [`faber-skills` check](checks.md) verifies the shared skills and ignores yours.
- To change how a shared skill behaves in your project, put the rule in `AGENTS.md` or in a team skill. An edited `faber-*` file becomes a [conflict on the next update](../guides/upgrades.md#resolve-a-conflict).

[Next · Manifest and ownership](manifest.md)
