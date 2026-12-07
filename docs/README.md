<div align="center">
  <img src="assets/images/logo.png" alt="Faber logo" width="420" />
  <hr />
  <p><strong>Craft Go repositories with real guardrails, not just prompts. Built for humans and AI agents.</strong></p>
</div>

**Faber** (Latin: artisan, builder) is a standalone, org-agnostic Go CLI compiled as a single static binary for creating structured Go repositories, adopting existing brownfield repositories safely, and keeping them aligned over time without drift.

## Why Faber Exists

When generating code with AI agents becomes fast and inexpensive, the engineering bottleneck shifts from typing lines of Go to **governing intent, architectural boundaries, and continuous verification**:

1. **Prompts do not prevent architectural erosion:** natural-language guidance in `AGENTS.md` is probabilistic. During large refactors, agents readily import `database/sql` inside HTTP handlers or mix CLI concerns into domain logic. `faber` turns critical boundaries into deterministic compiler and linter failures (`depguard` in `.golangci.yml`), `TestDocsSidebar` against orphaned documentation, `scripts/go-test-nonempty.sh` against `go test -run` false positives, and 14 base rules in `faber check` (including `.work/` gitignored and zero binary media in `specs/`).
2. **Versioned intent and a single local workspace without clutter:** instead of relying on ephemeral chat history or rigid waterfall processes that slow down trivial fixes, `faber` pairs text-only specifications in `specs/`, living documentation in `docs/` (`docs/assets/` for durable visuals), a single gitignored local directory `.work/` (`.work/refs/` preserved and `.work/tmp/` cleaned by `make clean`), and three risk-proportional tracks (`fast`, `standard`, and `architectural`).
3. **Agentic verification against Goodhart's Law:** high line-coverage floors push agents to fabricate empty tests. `faber` combines a modest sanity floor (`75%` in `faber`, `65%` in generated templates) with the **Anti-Test-Theater** rule, output contracts, negative proofs, a hardened E2E golden matrix, and native Go fuzzing (`Fuzz*`).
4. **Agent-First CLI without heavy TUI frameworks:** rejects `bubbletea`/`lipgloss`/`huh` to keep 1 direct dependency and a lean binary (~6 MB), adopting zero-dep ANSI styling aware of TTY/`NO_COLOR` (no alt-screen or OSC 10/11 probes), strict PTY guards, and a guaranteed `--json` contract even on errors (inherited by `--cli` templates).
5. **Safe evolution with explicit ownership and locale boundaries:** the `.faber.json` manifest records capabilities, explicit `docs_lang` and `specs_lang` locales (defaulting to `"en"`), and SHA-256 digests for strictly **9 canonical harness files**, allowing CI compliance audits (`faber check`) and safe upgrades (`faber update`) without ever touching business code.

## Repository Lifecycle

`faber` separates new project scaffolding, brownfield adoption, compliance auditing, and ongoing evolution into distinct verbs so intent is never ambiguous for humans or automation:

```mermaid
flowchart LR
  subgraph SG_ENTRY["Golden Path Entry"]
    NEW["faber new<br/>New project (greenfield)"]
    INIT["faber init<br/>Existing repo (brownfield)"]
  end

  MANIFEST[".faber.json<br/>Capabilities + Locales + SHA-256<br/>(9 managed files)"]

  subgraph SG_CONT["Continuous Operation"]
    CHECK["faber check<br/>Read-only CI audit"]
    UPDATE["faber update<br/>3-way SHA-256 evolution"]
  end

  NEW --> MANIFEST
  INIT -->|"never touches business code"| MANIFEST
  MANIFEST --> CHECK
  MANIFEST --> UPDATE
  UPDATE -->|"updates baseline"| MANIFEST
  CHECK -. "detects drift or<br/>available updates" .-> UPDATE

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

| Your goal right now | Recommended reading |
|---|---|
| Create a new Go repository, adopt an existing one, configure locales, or run `Makefile` targets | [Quickstart](/getting-started/quickstart.md) |
| Understand Pragmatic SDD, `.work/`, `specs/`, `docs/`, `git worktree`, and the Agentic Verification Pyramid | [Pragmatic SDD & Harness Engineering](/overview/sdlc-model.md) |
| Inspect `faber` internal packages, `internal/cli/style.go`, `depguard`, `os.OpenRoot`, and contract tests | [Architecture & Boundaries](/architecture/overview.md) |
| Look up CLI commands, locale flags/env vars, the 14 `faber check` rules, wizard/ANSI behavior, and `Makefile` targets | [CLI Commands](/reference/cli.md) |
| Review the 6 canonical `sdlc-*` skills, review remediation, locale rules, and Anti-Test-Theater | [SDLC Skills Catalog](/reference/skills.md) |
| Understand Release Please + GoReleaser publishing, recovery, SBOMs, and `cosign` verification | [Releasing & Verification](/reference/releasing.md) |
| Review permanent architectural decisions (zero-TUI, `.work/`, agentic testing, English core and project locales) | [ADR Index](/adr/) |

## Serving Documentation Locally

```bash
make docs-serve
```

The `docs-serve` target (`[blocking]`) serves the Docsify portal at `http://127.0.0.1:3000` (configurable via `DOCS_HOST` and `DOCS_PORT`).
