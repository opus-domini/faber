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
| `faber-requirements` | Agree on scope, testable criteria, impacts and [changes to approved rules](../project/specs.md#change-an-approved-rule). | `requirements.md` |
| `faber-research` | [Answer one question](../project/specs.md#answer-one-question-first) from cited evidence and current behavior. Optional. | `research.md` |
| `faber-plan` | Turn [approved requirements](cli.md#approvals) into milestones, impact responses, validations and final checks. | `plan.md` |
| `faber-execution` | Build one milestone at a time and [record evidence](../guides/record-evidence.md) against the approved plan. | Code, tests and `execution.md` |
| `faber-review` | [Audit a revision independently](../workflow/review.md#record-a-verdict) or [check a repair](../workflow/review.md#close-the-loop). | `review.md` |
| `faber-docs` | Update living documentation, [ADRs and their catalog](cli.md#faber-adr), and [navigation](cli.md#faber-docs). | `docs/` and `README.md` |
| `faber-preview` | Read a spec in [`faber ui`](../guides/spec-ui.md) or compare proposed designs. Optional. | Nothing for a spec. Disposable HTML for a mockup. |
| `faber-challenge` | Examine a hard-to-reverse choice and [return a recommendation](../workflow/review.md#before-implementing-challenge-a-costly-choice) to the author. Optional. | Nothing |

**One word per record.** The same name identifies the skill, command and record, as in `faber-plan`, `faber plan` and `plan.md`. [Specs](../project/specs.md#one-word-per-record) lists all five.

**The skill carries the judgment. The command acts on the file.** Ask `faber-review` to challenge an implementation. Run `faber review check <id>` to check the structure of its report. A well-formed report can still [block the change](../workflow/review.md#record-a-verdict). ADRs [0007](../internals/adr/0007-skill-namespace.md) and [0008](../internals/adr/0008-one-word-per-record.md) explain the naming.

**One [criterion](../project/specs.md#write-an-acceptance-criterion) can cover several cases.** The planner links validations to the AC ID. The implementer verifies each assigned scenario, example row and constraint. The reviewer gives one result for the AC and names any case that failed or remains unverified.

## Ask for a preview

“Show me the plan” sends the agent to [`faber ui <id> --port 0`](cli.md#faber-ui). The agent verifies that the server is running and appends `/plan` to the printed spec address. If the agent cannot keep it running, it provides the command. Use **Read again** to refresh after an edit.

“Compare two possible checkout screens” calls for a separate offline mockup with labeled sample data, a visible notice and the path of its source record. For an authorized mockup the agent [prepares a fresh copy](cli.md#faber-preview-new) of the preview template and verifies the source link before customization. Check the finished mockup with [`faber preview check`](cli.md#faber-preview-check). Return the decision to the record author.

## What each skill may edit

| Skill | May edit | Leaves alone |
|---|---|---|
| `faber-requirements` | `requirements.md` | Code, `docs/`, the plan |
| `faber-research` | `research.md`, authorized reference material in `.work/refs/` and disposable analysis in `.work/tmp/` | Product files, other records and the material it read |
| `faber-plan` | `plan.md` | Code, `docs/`, branches and commits |
| `faber-execution` | Code, tests and the evidence in `execution.md` | Anything outside the approved plan |
| `faber-review` | The selected `review.md` only | All other checkout files. Only `faber review record` writes the review. |
| `faber-docs` | `docs/`, ADRs, `README.md` | Product code and tests |
| `faber-preview` | Mockups in `.work/tmp/previews/` and local screenshots in `.work/tmp/screenshots/` | Code, `specs/`, `docs/` |
| `faber-challenge` | Nothing. Work in memory. | All project and workspace files. The owning author considers the summary. |

The CLI checks what a record says. It cannot authenticate an actor, establish reviewer independence or restrict an agent's other tools. **Use your agent's permission settings to enforce file access.**

Committing, pushing, installing or deploying each needs separate authorization. An instruction to edit a draft gives no authority to create a missing record.

## Who approves what

On the [standard and architectural tracks](../workflow/lifecycle.md#proportionality-tracks), two decisions belong to a person.

| Decision | What the person reviews | Skill that records the sourced decision when authorized |
|---|---|---|
| [Scope](../guides/first-feature.md#approve-the-scope) | The complete `requirements.md` draft | `faber-requirements` |
| [Design](../guides/plan-a-feature.md#approve-the-design) | The complete `plan.md` draft for the exact approved requirements | `faber-plan` |

The person makes the decision and records it with [`faber approve`](cli.md#faber-approve). An agent never answers for them. It can record a decision that the person took somewhere else, with the digest they read, their name and that place. This also applies to drafts written by hand. Creating the plan needs current scope approval. Creating execution requires both [recorded approvals](cli.md#approvals) and freezes the two inputs before the first event.

A [new session](../workflow/sessions.md#resume-without-guessing) checks both approvals, verifies the original instruction and observes its limits. A passing check, recommendation, conversation summary or approved review cannot replace either decision. A changed scope requires a new design review. A later change to a frozen rule needs a linked spec.

## Use a skill

Most agents list the skills they find. Look for the `faber-` prefix in your agent's picker. [Connect your agent](../workflow/harness.md#connect-your-agent) covers the directories each tool reads.

If discovery is unavailable, give the agent the installed path.

> Read `.agents/skills/faber-requirements/SKILL.md`. Follow our project instructions and investigate how reservations expire. Show me the draft requirements and stop before planning.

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

Each skill puts complete commands beside the decisions that lead to them. Substitute the project directory for `<root>` and a dated spec ID for `<id>`. `faber -C "<root>" status <id> --summary --json` locates the records and their digests. A well-formed result alone cannot establish permission or intent.

| The skill does not | Because |
|---|---|
| Read `.faber.json` | [`faber config show`](cli.md#faber-config) prints the languages, from any directory. |
| Guess a record's path, or read a whole file for one item | `status` and [focused reads](cli.md#focused-reads) find both. Create a record only when authorized. |
| Repeat the form of a record | `specs/README.md` shows each one in full, and [the check](cli.md#record-states) names what breaks it. |
| Edit progress marks by hand | [`faber execution record`](cli.md#faber-execution-record) adds one entry of evidence and computes the marks from it. |
| Write in `review.md` by hand | [`faber review record`](cli.md#faber-review-record) adds a whole evaluation and computes the verdict section from all of them. |
| Compute milestone counts or trace a criterion to its evidence | [`faber ui`](cli.md#faber-ui) shows them from the same inspection as `faber status`. |
| Decide whether `.work/` is safe | Check `work-gitignored` with `faber check` and inspect `faber work prepare --dry-run --json` before writing to a fresh checkout. Prepare only authorized paths. |

[`TestHarnessPortableText`](../internals/architecture.md#claims-and-their-proofs) fails the build when a shipped skill names the manifest or one of its fields.

### Who writes each file

| File | How an agent writes it |
|---|---|
| `research.md`, `requirements.md`, `plan.md` | In Markdown, as a person does. Then it runs the check. |
| `execution.md` | With [`execution record`](cli.md#faber-execution-record), against the current digest. |
| `review.md` | With [`review record`](cli.md#faber-review-record), against the current digest. |
| A page, an ADR | In Markdown. An ADR and its row in the catalog can change together through [`adr edit`](cli.md#faber-adr), and a link of the sidebar through [`docs edit`](cli.md#faber-docs). |
| A mockup | [`preview new`](cli.md#faber-preview-new) makes a fresh copy, which the agent then edits. |

An agent never changes approved text on its own. The owner says what to change, and [approves again](../project/specs.md#change-an-approved-rule).

## Add your own skills

Keep team skills in `.agents/skills/` beside the shared ones, under a different prefix such as `team-release`.

- Faber never edits them. An adoption lists the ones it finds under `custom_skills` in `faber init --json`.
- The [`faber-skills` check](checks.md) verifies the shared skills and ignores yours.
- To change how a shared skill behaves in your project, put the rule in `AGENTS.md` or in a team skill. An edited `faber-*` file becomes a [conflict on the next update](../guides/upgrades.md#resolve-a-conflict).

[Next · Manifest and ownership](manifest.md)
