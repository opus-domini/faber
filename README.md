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
        <a href="https://opus-domini.github.io/faber/#/getting-started/comparison">Compare workflows</a>
    </p>
</div>

Faber is a small CLI and eight agent skills for changing software on purpose: **specify, plan, implement, review, document**. Each decision and each test result is written to the repository as plain Markdown, so the next engineer or the next agent session can continue without the chat that produced the change.

It runs in any repository, with any agent. Your language, build and CI stay yours.

## Why

An agent can write the code in minutes. What usually goes missing is everything around it.

| What goes missing | What Faber keeps in the repository |
|---|---|
| **The decision.** Who chose this rule, and what exactly was agreed? | `spec.md`: requirements and acceptance criteria that a person approves before any plan. |
| **The evidence.** Was it tested, and on which revision? | `plan.md`: a checkbox is ticked only together with the command that ran and its result. |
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
  accDescr: A spec says what must be true, and a person approves the scope. A plan lists milestones and checks, and a person approves the design. Then the work is implemented with recorded evidence, an independent review audits it and sends findings back, and the living documentation is updated last.

  subgraph DECIDE["1 · Decide"]
    direction LR
    S("<b>spec.md</b><br/>What must be true"):::action --> G1{{"A person approves<br/>the scope"}}:::gate --> P("<b>plan.md</b><br/>Milestones and checks"):::action --> G2{{"A person approves<br/>the design"}}:::gate
  end
  subgraph DELIVER["2 · Deliver"]
    direction LR
    I("<b>Implement</b><br/>Record evidence"):::action --> V("<b>review.md</b><br/>Independent audit"):::entry --> D("<b>docs/</b><br/>What is true now"):::core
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
| **Records** | One directory per change under `specs/YYYY-MM/DD-slug/`, holding `spec.md`, `plan.md`, `review.md` and an optional `research.md`. |
| **CLI** | `faber` creates the records, checks their structure, guards every edit to evidence and reports what is still open. |

The steps scale with the change. A typo takes the [fast track](https://opus-domini.github.io/faber/#/workflow/lifecycle?id=proportionality-tracks) and skips the records.

## Install

```bash
curl -fsSL https://raw.githubusercontent.com/opus-domini/faber/main/install.sh | bash
```

One static binary for Linux and macOS, on amd64 and arm64. The installer verifies the release checksum, installs to `~/.local/bin` and never uses `sudo`. The [installation guide](https://opus-domini.github.io/faber/#/getting-started/installation) covers pinned versions, signature verification and building from source.

## Quick start

Adopt a repository. Nothing in your application changes.

```console
$ cd your-project
$ faber init
Faber init · /home/you/your-project
Installed 8 skills in .agents/skills/ and the records guide at specs/README.md.
Protected .work/ and created .faber.json.
All 6 checks passed. Faber is ready.
Example: faber spec new expire-stale-reservations --compact
```

Start a change. The CLI creates the dated record and tells you what it still needs.

```console
$ faber spec new expire-stale-reservations --compact
2026-12/13-expire-stale-reservations

$ faber spec check expire-stale-reservations
specs/2026-12/13-expire-stale-reservations/spec.md · partial sha256:f69fc9c8…
  specs/2026-12/13-expire-stale-reservations/spec.md:7  incomplete  Complete the empty section
  specs/2026-12/13-expire-stale-reservations/spec.md:11  incomplete  Complete FR-01
  specs/2026-12/13-expire-stale-reservations/spec.md:13  incomplete  Complete NFR-01
  specs/2026-12/13-expire-stale-reservations/spec.md:17  incomplete  Complete AC-01
  specs/2026-12/13-expire-stale-reservations/spec.md:19  incomplete  Complete the final section
```

Fill it in by hand, or hand the step to your agent:

> Use the `faber-specify` skill. A reservation expires at noon and cleanup runs five minutes later. Trace both callers, write the specification and stop before planning.

Days later, a different agent in a fresh session asks where the work stands. It needs no chat history.

```console
$ faber status expire-stale-reservations
2026-12/13-expire-stale-reservations
specs/2026-12/13-expire-stale-reservations/research.md · absent
specs/2026-12/13-expire-stale-reservations/spec.md · recognized sha256:db7c9433…
specs/2026-12/13-expire-stale-reservations/plan.md · recognized sha256:f2d59a9b…
  L31  [ ] M01.TASK02 Connect checkout and API to the rule.
  L32  [ ] M01.VAL02 Check both callers at all three times with a stale row.
  L33  [ ] M01.CLOSE01 Review the diff and run the project's checks.
  L37  [ ] Verify both criteria on the integrated revision.
  L38  [ ] Check published guidance against the observed cutoff.
specs/2026-12/13-expire-stale-reservations/review.md · absent
```

The [tutorial](https://opus-domini.github.io/faber/#/getting-started/quickstart) takes this example from an empty directory to recorded evidence in about fifteen minutes.

## Skills

`faber init` installs these in `.agents/skills/`. Each one names an activity, lists what the agent may edit and says where it must stop.

| Skill | Use it to | Writes |
|---|---|---|
| `faber-specify` | Turn a request into scope and testable acceptance criteria. | `spec.md` |
| `faber-research` | Compare options and external references before choosing. | `research.md` |
| `faber-plan` | Break an approved spec into milestones, with a check for every criterion. | `plan.md` |
| `faber-implement` | Build one milestone at a time and record what was verified. | Code, tests, `plan.md` |
| `faber-review` | Audit the diff against the spec and the plan, looking for what would break. | `review.md` |
| `faber-docs` | Bring the living documentation and decision records up to date. | `docs/` |
| `faber-preview` | Show a spec or plan as a disposable HTML page before a decision. Optional. | `.work/tmp/previews/` |
| `faber-challenge` | Stress-test a choice that is expensive to reverse. Optional. | A recommendation |

## Use it with your agent

The skills are plain Markdown, so any agent that can read files can follow them.

- **Agents that read `.agents/skills/`** find the skills on their own. Look for `faber-` in the skill list.
- **Claude Code** reads `.claude/skills/`. Link each skill once and commit the links, as [this repository does](.claude/skills).
- **Any other agent** works with a path: *"Read `.agents/skills/faber-specify/SKILL.md` and follow it."*

[Connect your agent](https://opus-domini.github.io/faber/#/workflow/harness?id=connect-your-agent) has the commands.

## What Faber does not do

- It never runs your code or your tests. A check reads files. Your own tools prove behavior.
- It cannot enforce permissions. The skills tell an agent where to stop. Your agent runtime decides what it can touch.
- It does not judge content. `faber spec check` proves a spec is well formed. A person decides whether the rule is right.

## Built with Faber

This repository follows its own workflow. The [`specs/`](specs) directory holds the initiatives behind the CLI, [`docs/internals/adr/`](docs/internals/adr) the decisions, and [`AGENTS.md`](AGENTS.md) the rules every agent reads first.

## Documentation

| I want to | Start here |
|---|---|
| Decide whether this fits my team | [Why Faber?](https://opus-domini.github.io/faber/#/getting-started/why) · [Compare workflows](https://opus-domini.github.io/faber/#/getting-started/comparison) |
| Try it in fifteen minutes | [Tutorial](https://opus-domini.github.io/faber/#/getting-started/quickstart) |
| Adopt it in an existing repository | [Adopt a repository](https://opus-domini.github.io/faber/#/getting-started/adoption) |
| Hand work to another person or agent | [Working across sessions](https://opus-domini.github.io/faber/#/workflow/sessions) |
| Look up a command or a JSON field | [CLI reference](https://opus-domini.github.io/faber/#/reference/cli) |
| See how it is built | [How Faber works](https://opus-domini.github.io/faber/#/internals/architecture) |

## Contributing

Issues and pull requests are welcome. Read [CONTRIBUTING.md](CONTRIBUTING.md) first, and report vulnerabilities privately as described in [SECURITY.md](SECURITY.md).

## License

[MIT](LICENSE)
