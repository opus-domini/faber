<div align="center">
    <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/assets/images/logo.png" />
        <source media="(prefers-color-scheme: light)" srcset="docs/assets/images/logo-light.png" />
        <img src="docs/assets/images/logo.png" alt="Faber" width="320" />
    </picture>
    <p><strong>One engineering workflow for people and AI agents, in any repository.</strong></p>
    <p>
        <a href="https://github.com/opus-domini/faber/actions/workflows/ci.yml"><img src="https://github.com/opus-domini/faber/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
        <a href="https://github.com/opus-domini/faber/releases"><img src="https://img.shields.io/github/v/release/opus-domini/faber" alt="Latest release"></a>
        <a href="LICENSE"><img src="https://img.shields.io/github/license/opus-domini/faber.svg" alt="MIT license"></a>
    </p>
    <p>
        <a href="https://opus-domini.github.io/faber/"><strong>Documentation</strong></a> ·
        <a href="https://opus-domini.github.io/faber/#/getting-started/quickstart">Tutorial</a> ·
        <a href="https://opus-domini.github.io/faber/#/guides/spec-ui">Browser UI</a> ·
        <a href="https://opus-domini.github.io/faber/#/getting-started/comparison">Compare workflows</a>
    </p>
</div>

Faber helps engineers and AI agents **define requirements, plan, implement, review and document** a change. Eight agent skills guide the work. A CLI checks the records and a local browser UI shows what passed, what remains open and which revision a reviewer examined. The records are plain Markdown in your repository, so the next session can continue without the original conversation.

It runs in any repository, with any agent. Your language, build and CI stay yours. Starting a brand-new Go or TypeScript project from scratch? [Sator](https://opus-domini.github.io/sator/) generates a tested starter with Faber pre-initialized.

## Why

An agent can write the code in minutes. What usually goes missing is everything around it.

| What goes missing | What Faber keeps in the repository |
|---|---|
| **The decision.** Who chose this rule, and what exactly was agreed? | `requirements.md`: requirements and acceptance criteria that a person approves before any plan. |
| **The evidence.** Was it tested, and on which revision? | `execution.md`: Faber computes the progress from a log of evidence. Every mark links to the entry with the command that ran and its result. |
| **The second opinion.** Who tried to break it? | `review.md`: an independent audit whose findings and verdicts are never rewritten. |
| **The current truth.** What should a reader rely on today? | `docs/` and decision records, updated when the change is accepted. |

## How it works

```mermaid
---
config:
  look: classic
  layout: dagre
  flowchart:
    diagramPadding: 16
    rankSpacing: 28
    padding: 10
    wrappingWidth: 240
---
flowchart TB
  accTitle: How Faber works
  accDescr: The requirements say what must be true, and a person approves the scope. A plan lists milestones and checks, and a person approves the design. Then the work is implemented with recorded evidence, an independent review audits it and sends findings back, and the living documentation is updated last.

  subgraph DECIDE["1 · Decide"]
    direction LR
    S("<b>requirements.md</b><br/>What must be true"):::action --> G1{{"A person approves<br/>the scope"}}:::gate --> P("<b>plan.md</b><br/>Milestones and checks"):::action --> G2{{"A person approves<br/>the design"}}:::gate
  end
  subgraph DELIVER["2 · Deliver"]
    direction LR
    I("<b>execution.md</b><br/>Record evidence"):::action --> V("<b>review.md</b><br/>Independent audit"):::entry --> D("<b>docs/</b><br/>What is true now"):::core
    V -. Findings .-> I
  end
  DECIDE --> DELIVER
  class DECIDE,DELIVER group
  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px
  classDef action fill:#302d60,stroke:#a6a1ff,color:#f8fafc,stroke-width:1.5px
  classDef gate fill:#513619,stroke:#ffbe52,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
  classDef group fill:none,stroke:#64748b,stroke-width:1px,stroke-dasharray:4 4
```

| Part | Role |
|---|---|
| **Skills** | Eight Markdown instruction files in `.agents/skills/`. They tell an agent how to do each step and where to stop for a human decision. |
| **Specs** | A spec is one directory per change, `specs/YYYY-MM/DD-slug/`. It holds `requirements.md`, `plan.md`, `execution.md`, `review.md` and an optional `research.md`. |
| **CLI** | `faber` checks the records, asks for the decisions that wait and guards reviewed edits. It reports which items still need evidence. |
| **Browser UI** | `faber ui` reads the same records. Filter specs, follow a milestone or trace an acceptance criterion back to its evidence. |

The steps scale with the change. A typo takes the [fast track](https://opus-domini.github.io/faber/#/workflow/lifecycle?id=proportionality-tracks) and skips the records.

## Install

```bash
curl -fsSL https://raw.githubusercontent.com/opus-domini/faber/main/install.sh | bash
```

One static binary for Linux and macOS, on amd64 and arm64. The installer verifies the release checksum, installs to `~/.local/bin` and never uses `sudo`. The [installation guide](https://opus-domini.github.io/faber/#/getting-started/installation) covers pinned versions, signature verification and building from source.

## Quick start

First run `faber version --json`. Check that the installed binary advertises the commands and operations you need. Then adopt a repository. Installation leaves application code alone.

```console
$ cd your-project
$ faber init
Faber init · /home/you/your-project
Installed 8 skills in .agents/skills/ and the records guide at specs/README.md.
Protected .work/ and created .faber.json.
All 6 checks passed. Faber is ready.
Hint: Try `faber spec new expire-stale-reservations --compact`
```

Start a change. The CLI creates the dated spec and tells you what its requirements still need.

```console
$ faber spec new expire-stale-reservations --compact
2026-12/13-expire-stale-reservations

$ faber requirements check expire-stale-reservations
Faber requirements check · 2026-12/13-expire-stale-reservations
  requirements.md  partial  sha256:4fb580aa…
    L1   incomplete  Complete at least one AC declaration
    L1   incomplete  Complete at least one FR declaration
    L1   incomplete  Complete at least one NFR declaration
    L7   incomplete  Complete the empty section
    L9   incomplete  Complete the empty section
    L11  incomplete  Complete the empty section
    L13  incomplete  Complete the final section
    L13  incomplete  Complete an expected impact or give a reason with - No impacts: ...
```

Write the draft in Markdown or give the task to an agent.

> Use the `faber-requirements` skill. A reservation expires at noon and cleanup runs five minutes later. Trace both callers, write the requirements and stop before planning.

The owner decides with `faber approve expire-stale-reservations`, once for the [scope](https://opus-domini.github.io/faber/#/guides/first-feature?id=approve-the-scope) before the plan and once for the [design](https://opus-domini.github.io/faber/#/guides/plan-a-feature?id=approve-the-design) before `execution.md`. A passing check shows the record is well formed. Each approval names the person, date, source and exact revision. Even a new execution record without evidence freezes both inputs.

After the isolated test passes, a different session can see what still needs work.

```console
$ faber status expire-stale-reservations
Faber status · 2026-12/13-expire-stale-reservations
  research.md      absent
  requirements.md  recognized  sha256:13c36012…
  plan.md          recognized  sha256:d6d13f7c…
    L49  [ ]  M01.TASK02   Connect checkout and API to the rule.
    L54  [ ]  M01.VAL02    Check both callers at all three times with a stale row.
    L58  [ ]  M01.CLOSE01  Review the diff and run the project's checks.
    L64  [ ]  FINAL01      Verify both criteria on the integrated revision.
    L65  [ ]  FINAL02      Check published guidance against the observed cutoff.
  execution.md     recognized  sha256:cc29ebbc…
  review.md        absent
```

The [tutorial](https://opus-domini.github.io/faber/#/getting-started/quickstart) takes this example from an empty directory to recorded evidence in about fifteen minutes.

## Follow a spec in the browser

Run `faber ui` to browse the project or `faber ui expire-stale-reservations` to open this spec directly. Open the printed address and choose **Trace**. The deadline rule passed its isolated test. The checks for checkout and the API are still open.

The [UI walkthrough](https://opus-domini.github.io/faber/#/guides/spec-ui) continues with an example service. A reviewer blocked the first revision after finding that checkout bypassed the rule. The second revision earned local approval. Two final checks still need evidence.

![The example service in Faber. Overview shows the approval, both evaluations and the two final checks still open.](docs/assets/ui/reservation-overview.png)

## Skills

`faber init` installs these in `.agents/skills/`. Each one names an activity, lists what the agent may edit and says where it must stop.

Check `authoring.operations` in `faber version --json` for the requested action, subject and selectors. For authorized edits, skills use the CLI when `default: true`. An operation marked `default: false` needs explicit opt-in for that task. Check [each operation in a batch](docs/reference/skills.md#draft-editing). Stop if the installed version lacks the operation. Handwritten drafts follow the same approval gates.

| Skill | Use it to | Writes |
|---|---|---|
| `faber-requirements` | Turn a request into scope and testable acceptance criteria. | `requirements.md` |
| `faber-research` | Compare options and external references before choosing. | `research.md` |
| `faber-plan` | Break approved requirements into milestones, with a check for every criterion. | `plan.md` |
| `faber-execution` | Build one milestone at a time and record what was verified. | Code, tests, `execution.md` |
| `faber-review` | Audit the diff against the requirements and the plan, looking for what would break. | `review.md` |
| `faber-docs` | Bring the living documentation and decision records up to date. | `docs/` |
| `faber-preview` | Read a spec in the interface of `faber ui`, or compare proposed designs in a separate mockup. Optional. | `.work/tmp/previews/` |
| `faber-challenge` | Stress-test a hard-to-reverse choice and return a recommendation to the author. Optional. | None |

## Use it with your agent

The skills are plain Markdown, so any agent that can read files can follow them.

- **Agents that read `.agents/skills/`** find the skills on their own. Look for `faber-` in the skill list.
- **Claude Code** reads `.claude/skills/`. Link the skills and commit the links, as [this repository does](.claude/skills).
- **Any other agent** works with a path: *"Read `.agents/skills/faber-requirements/SKILL.md` and follow it."*

[Connect your agent](https://opus-domini.github.io/faber/#/workflow/harness?id=connect-your-agent) has the commands.

## What Faber does not do

- It never runs your code or your tests. A check reads files. Your own tools prove behavior.
- It checks the declared scope and record boundaries. The agent runtime controls file access. People must verify who gave the instruction and what it authorized.
- It does not judge content. `faber requirements check` proves the requirements are well formed. A person decides whether the rule is right.

## Built with Faber

This repository follows its own workflow. The [`specs/`](specs) directory holds the specs behind the CLI, [`docs/internals/adr/`](docs/internals/adr) the decisions, and [`AGENTS.md`](AGENTS.md) the rules every agent reads first.

**Upgrading an existing project?** The first line of a record names its format. An older one stays readable as source. `faber update` refreshes managed files and leaves project history alone. Follow the [conversion guide](https://opus-domini.github.io/faber/#/guides/upgrades?id=convert-a-record) before changing a historical baseline.

## Documentation

| I want to | Start here |
|---|---|
| Decide whether this fits my team | [Why Faber?](https://opus-domini.github.io/faber/#/getting-started/why) · [Compare workflows](https://opus-domini.github.io/faber/#/getting-started/comparison) |
| Try it in fifteen minutes | [Tutorial](https://opus-domini.github.io/faber/#/getting-started/quickstart) |
| Browse specs and trace a review | [Browser UI](https://opus-domini.github.io/faber/#/guides/spec-ui) |
| Adopt it in an existing repository | [Adopt a repository](https://opus-domini.github.io/faber/#/getting-started/adoption) |
| Hand work to another person or agent | [Working across sessions](https://opus-domini.github.io/faber/#/workflow/sessions) |
| Look up a command or a JSON field | [CLI reference](https://opus-domini.github.io/faber/#/reference/cli) |
| See how it is built | [How Faber works](https://opus-domini.github.io/faber/#/internals/architecture) |

## Contributing

Issues and pull requests are welcome. Read [CONTRIBUTING.md](CONTRIBUTING.md) first, and report vulnerabilities privately as described in [SECURITY.md](SECURITY.md).

## License

[MIT](LICENSE)
