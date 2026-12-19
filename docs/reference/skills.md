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
| `faber-requirements` | Agree on the problem, the scope and testable acceptance criteria. | `requirements.md` |
| `faber-research` | Compare external references with the current code before deciding. | `research.md` |
| `faber-plan` | Turn approved requirements into tasks, validations and closure criteria per milestone, then final checks by phase. | `plan.md` |
| `faber-execution` | Build one milestone at a time and [record evidence](../guides/record-evidence.md) against the approved plan. | Code, tests and `execution.md` |
| `faber-review` | Audit a revision independently or [reassess a repair](../workflow/review.md#close-the-loop) while preserving earlier evaluations. | `review.md` |
| `faber-docs` | Bring documentation and decision records in line with what was built. | `docs/` and `README.md` |
| `faber-preview` | Read a spec in [`faber ui`](../guides/spec-ui.md) or compare proposed designs. Optional. | Nothing for a spec. Disposable HTML for a mockup. |
| `faber-challenge` | Have a hard-to-reverse decision attacked before it is made. Optional. | Nothing |

**One word per record.** A skill that writes a record shares its word with the command that acts on it and with the file: `faber-plan`, `faber plan` and `plan.md`. [Specs](../project/specs.md#one-word-per-record) lists all five.

**The skill carries the judgment. The command acts on the file.** Ask `faber-review` to challenge an implementation. Run `faber review check <id>` to check the structure of its report. A well-formed report can still [block the change](../workflow/review.md#record-a-verdict). ADRs [0007](../internals/adr/0007-skill-namespace.md) and [0008](../internals/adr/0008-one-word-per-record.md) explain the naming.

**One [criterion](../project/specs.md#write-an-acceptance-criterion) can cover several cases.** The planner links validations to the AC ID. The implementer verifies each assigned scenario, example row and constraint. The reviewer gives one result for the AC and names any case that failed or remains unverified.

## Ask for a preview

“Show me the plan” sends the agent to [`faber ui <id> --port 0`](cli.md#faber-ui). The agent reuses a running server for the project when possible. It returns the spec address followed by `/plan` while the server is running, or gives you the command if it cannot keep the server running. Use **Read again** to refresh after an edit. The agent stops the server it started when you are done.

“Compare two possible checkout screens” calls for a custom mockup with clearly labeled sample data. The agent keeps it apart from the interface and runs [`faber preview check`](cli.md#faber-preview-check). Record the choice in Markdown before approval.

## What each skill may edit

| Skill | May edit | Leaves alone |
|---|---|---|
| `faber-requirements` | `requirements.md` | Code, `docs/`, the plan |
| `faber-research` | `research.md`, references in `.work/refs/` | Code, `docs/` |
| `faber-plan` | `plan.md` | Code, `docs/`, branches and commits |
| `faber-execution` | Code, tests, `execution.md` checkboxes and evidence | Anything outside the approved plan |
| `faber-review` | `review.md` | Everything else, including the diff under review |
| `faber-docs` | `docs/`, ADRs, `README.md` | Product code and tests |
| `faber-preview` | Mockups in `.work/tmp/previews/` and local screenshots in `.work/tmp/screenshots/` | Code, `specs/`, `docs/` |
| `faber-challenge` | Scratch notes in `.work/tmp/challenge/<slug>/` | Code, `specs/`, `docs/`. The caller records the outcome. |

These are instructions, and an agent can ignore instructions. **Use your agent's own permission settings to enforce file access.**

No skill commits, pushes, installs or deploys on its own. Each of those needs your explicit permission, every time.

## Who approves what

On the [standard and architectural tracks](../workflow/lifecycle.md#proportionality-tracks), two decisions belong to a person.

| Decision | Made after | Skill that stops and asks |
|---|---|---|
| Scope | `requirements.md` is complete | `faber-requirements` |
| Design | `plan.md` is complete | `faber-plan` |

An approval covers the revision that was reviewed. When the scope or design changes materially, the skill pauses the affected work and asks again. When nothing changed, it reuses the approval already on record. See [Who can proceed?](../workflow/lifecycle.md#who-can-proceed)

A new session recovers those decisions from the conversation, the pull request or the records before it edits anything. See [Resume without guessing](../workflow/sessions.md#resume-without-guessing).

## Use a skill

Most agents list the skills they find. Look for the `faber-` prefix in your agent's picker. [Connect your agent](../workflow/harness.md#connect-your-agent) covers the directories each tool reads.

When an agent does not discover skills, give it the path:

> Read `.agents/skills/faber-requirements/SKILL.md` and our project instructions. Investigate how reservations expire. Show me the draft requirements and stop before planning.

## Language

The skill files are written in English and are identical in every repository. That is what lets `faber update` [compare them with one baseline](manifest.md#managed-files).

What a skill writes follows your project. No skill opens `.faber.json` to find out. It follows what it is writing, and asks the CLI for the rest:

| What the skill writes | Language |
|---|---|
| `requirements.md`, `research.md`, `plan.md`, `review.md` | The language in the draft header, set from `specs-lang` at creation |
| Evidence in `execution.md` | The language of the plan |
| A page or a decision that already exists | The one it is written in |
| A new page under `docs/` or a new ADR | The `docs-lang` that [`faber config show`](cli.md#faber-config) prints |

Code, commands and commit messages follow your project's own conventions. [Languages](cli.md#languages) lists the flags and environment variables that choose both values, and the command that changes them.

## What a skill leaves to the CLI

Each skill puts complete commands beside the decisions that lead to them. Substitute the project directory for `<root>` and a dated spec ID for `<id>`. Check the request against the proposed changes before a write. A well-formed result alone cannot establish permission or intent.

For planning, execution and review, `faber -C "<root>" status <id> --summary --json` locates the records and their digests. [Guarded draft editing](#optional-draft-editing) starts with a capability check.

| The skill does not | Because |
|---|---|
| Read `.faber.json` | [`faber config show`](cli.md#faber-config) prints the languages, from any directory. |
| Build a record's path | `faber spec new` and `faber <record> new` create the file and print the spec ID. |
| Edit progress marks by hand | [`faber execution record`](cli.md#faber-execution-record) updates marks and adds the event under the same milestone or the final checks. |
| Rebuild the review index by hand | [`faber review index`](cli.md#faber-review-index) refreshes the table after the reviewer edits a draft. |
| Compute milestone counts or trace a criterion to its evidence | [`faber ui`](cli.md#faber-ui) shows them from the same inspection as `faber status`. |
| Decide whether `.work/` is safe | Check `work-gitignored` with `faber check` and inspect `faber work prepare --dry-run --json` before writing to a fresh checkout. Prepare only authorized paths. |
| Repeat how a command works | `faber <command> --help` is the reference. |

[`TestHarnessPortableText`](../internals/architecture.md#claims-and-their-proofs) fails the build when a shipped skill names the manifest or one of its fields.

### Optional draft editing

`faber-requirements` writes Markdown directly by default. When the owner requests a [guarded edit](cli.md#faber-requirements-edit), the agent runs `faber version --json` alone before any project command. It proceeds only if `capabilities` lists both `requirements edit` and `requirements reconcile`. Otherwise it reports the gap immediately. Even a read with a new selector could fail on an older installation.

The agent locates the draft with `faber -C "<root>" status` and inspects it with `faber -C "<root>" status <id>`. It compares the preview with the owner's request and uses the same input for publication. A refusal or [uncertain reply](../guides/troubleshooting.md#did-a-draft-edit-reach-the-file) stops further writes. Once the writer exits, the [read-only verification command](cli.md#faber-requirements-reconcile) compares the saved proposal with the current record and any receipt. The skill cannot approve the scope.

## Add your own skills

Keep team skills in `.agents/skills/` beside the shared ones, under a different prefix such as `team-release`.

- Faber never edits them. An adoption lists the ones it finds under `custom_skills` in `faber init --json`.
- The [`faber-skills` check](checks.md) verifies the shared skills and ignores yours.
- To change how a shared skill behaves in your project, put the rule in `AGENTS.md` or in a team skill. An edited `faber-*` file becomes a [conflict on the next update](../guides/upgrades.md#resolve-a-conflict).

Next: [Manifest and ownership](manifest.md)
