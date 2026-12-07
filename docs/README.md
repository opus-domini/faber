<div align="center">
  <img src="assets/images/logo.png" alt="Faber logo" width="260" data-no-zoom />
  <hr />
  <p><strong>Craft Go repositories with real guardrails, not just prompts. Built for humans and AI agents.</strong></p>
</div>

**Faber** is a single static Go binary that scaffolds structured Go repositories, adopts existing Go repos safely, and audits engineering guardrails in CI. It keeps architecture boundaries, tests, docs, and AI agent workflows consistent without touching your business code.

## Try in 60 Seconds

```bash
curl -fsSL https://raw.githubusercontent.com/opus-domini/faber/main/install.sh | bash
faber new my-api --cli --api --storage
cd my-api && make tidy
make ci-fast
```

Want to adopt an existing Go repository or customize options? Follow the [Quickstart](/getting-started/quickstart.md).

## Composable Capabilities

| Flag | What it adds and audits |
|---|---|
| *(base)* | `.faber.json`, `mise.toml`, `.golangci.yml` (`depguard`), `Makefile`, hardened CI, `.work/`, Docsify + `TestDocsSidebar`, `AGENTS.md`, 8 `sdlc-*` skills, `specs/README.md` |
| `--cli` | Grouped Cobra CLI (`doctor`, `version`, `completion`) with `--json` and exit codes `0`/`1`/`64` |
| `--api` | `net/http` server with `/healthz`, `/api/v1/status`, isolated DTOs, and graceful shutdown |
| `--storage [engine]` | `internal/storage` port and `depguard`-isolated adapter (`sqlite` default, `postgres`, `mysql`, `mariadb`) |
| `--web` | Vite + React + TypeScript SPA in `web/` embedded via `//go:embed` (enables `--api`) |
| `--daemon` | Background lifecycle manager in `internal/daemon/` and user systemd unit |
| `--omarchy` | Embedded Omarchy bar plugin in `internal/omarchy/plugin/` (enables `--cli`) |

## Why Faber Exists

1. **Mechanical guardrails over prompt hope:** prose rules fade during refactors; `faber` enforces package boundaries (`depguard`), non-empty test runs, sidebar integrity, and 14 base CI audit rules.
2. **Versioned intent and honest verification:** specs stay text-only in `specs/`, living docs stay in `docs/`, scratch stays in `.work/`, and verification pairs modest coverage floors with contract tests and Go fuzzing ([ADR 0005](/adr/0005-ephemeral-zones-artifacts-and-agentic-testing.md)).
3. **Safe evolution and agent-friendly CLI:** `.faber.json` tracks 13 managed harness files by SHA-256 so `faber update` never touches business code, while every command guarantees `--dry-run`, `--json`, and semantic exit codes ([ADR 0004](/adr/0004-zero-tui-agent-first-cli.md)).

## Repository Lifecycle

`faber` separates scaffolding, adoption, auditing, and harness upgrades into four distinct verbs:

```mermaid
flowchart TD
  subgraph SG_ENTRY["Project Entry"]
    NEW["faber new<br/>Scaffold a new Go repo"]
    INIT["faber init<br/>Adopt an existing Go repo"]
  end

  MANIFEST[".faber.json<br/>Capabilities, locales, SHA-256<br/>(13 managed harness files)"]

  subgraph SG_CONT["Continuous Operation"]
    CHECK["faber check<br/>Read-only CI audit"]
    UPDATE["faber update<br/>3-way SHA-256 upgrades"]
  end

  NEW --> MANIFEST
  INIT -->|"never edits business code"| MANIFEST
  MANIFEST --> CHECK
  MANIFEST --> UPDATE
  UPDATE -->|"updates baseline"| MANIFEST
  CHECK -. "drift or upgrade" .-> UPDATE

  classDef entry fill:#1d4ed8,stroke:#60a5fa,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#4338ca,stroke:#818cf8,color:#f8fafc,stroke-width:1.5px
  classDef domain fill:#047857,stroke:#34d399,color:#f8fafc,stroke-width:1.5px
  classDef readonly fill:#0f766e,stroke:#2dd4bf,color:#f8fafc,stroke-width:1.5px

  class NEW,INIT entry
  class MANIFEST domain
  class CHECK readonly
  class UPDATE core
```

## Where to Start

| What you want to do | Read next |
|---|---|
| Install `faber`, scaffold a new repo, or adopt an existing one | [Quickstart](/getting-started/quickstart.md) |
| Understand generated app layers, `depguard` rules, and stack trade-offs | [Generated App Blueprint](/guide/project-blueprint.md) |
| Add features, write behavioral/fuzz tests, and handle common sharp edges | [Evolving Generated Apps](/guide/evolving-apps.md) |
| Learn the spec-driven workflow, `.work/` layout, and test pyramid | [Operating Model](/overview/sdlc-model.md) |
| Look up CLI commands, flags, locales, and adoption or upgrade flows | [CLI Commands](/reference/cli.md) |
| Check all 14 audit rules, capability checks, and `Makefile` targets | [Audit Rules and Makefile](/reference/audit-and-makefile.md) |
| Use the 8 `sdlc-*` agent skills for specs, previews, challenges, code, review, and docs | [SDLC Skills Catalog](/reference/skills.md) |
| Verify a downloaded release or inspect the release pipeline | [Releasing and Verification](/reference/releasing.md) |
| Inspect Faber's own CLI internals, `safefs`, and security confinement | [Faber CLI Internals](/architecture/overview.md) |
| Read the permanent design decisions behind `faber` | [Decisions (ADRs)](/adr/) |

Next: [Quickstart](/getting-started/quickstart.md)
