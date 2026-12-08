<div align="center">
  <img src="assets/images/logo.png" alt="Faber logo" width="260" data-no-zoom />
  <hr />
  <p><strong>Craft Go repositories with guardrails that fail the build, not just prompts. Built for humans and AI agents.</strong></p>
</div>

Rules written only in prose (`AGENTS.md`, review comments) erode as AI agents refactor, yet agents fix a failing linter or test at once. `faber` is a single static Go binary that turns those rules into checks that fail: it scaffolds Go repositories with `depguard` boundaries and agent skills built in, adopts existing repositories without touching business code, and audits both with `faber check`.

## Try in 60 Seconds

Install `faber`, scaffold a service, and run its local CI gate:

```bash
curl -fsSL https://raw.githubusercontent.com/opus-domini/faber/main/install.sh | bash
faber new my-api --cli --api --storage
cd my-api && mise install
make tidy && make ci-fast
```

The [Quickstart](/getting-started/quickstart.md) covers prerequisites, `faber doctor`, setups without mise, and adopting an existing repository.

## Composable Capabilities

`faber new` always writes the base files and adds one capability per flag; `faber init` accepts the same flags to record capabilities in `.faber.json` without generating their files.

| Flag | What it adds |
|---|---|
| *(base)* | `.faber.json`, `mise.toml`, `.golangci.yml` (`depguard`), `Makefile`, least-privilege CI (`make ci-fast`; `make vuln` on `main`), `.gitignore` entry for the `.work/` workspace, Docsify + `TestDocsSidebar`, `AGENTS.md`, 8 `sdlc-*` skills, `specs/README.md`, `scripts/go-test-nonempty.sh` |
| `--cli` | Grouped Cobra CLI (`doctor`, `version`, `completion`) with exit codes `0`/`1`/`64`; `doctor --json` reports health, and any error under `--json` prints a JSON error envelope |
| `--api` | `net/http` server with `/healthz`, `/api/v1/status`, isolated DTOs, and graceful shutdown |
| `--storage [engine]` | `internal/storage` port and `depguard`-isolated adapter (`sqlite` default, `postgres`, `mysql`, `mariadb`) |
| `--web` | Vite + React + TypeScript SPA in `web/` embedded via `//go:embed` (implies `--api`) |
| `--daemon` | Background lifecycle manager in `internal/daemon/` and user systemd unit |
| `--omarchy` | Omarchy bar plugin under `internal/omarchy/plugin/`, installed with `make install-omarchy` (implies `--cli`) |

Only `--storage`, `--web`, and `--omarchy` add [capability rules](/reference/audit-and-makefile.md#capability-specific-rules) to `faber check`; `--cli`, `--api`, and `--daemon` add none.

## Why Faber Exists

`faber` rests on three design choices:

1. **Mechanical guardrails over prompt hope:** generated repositories ship `depguard` package boundaries, the `TestDocsSidebar` contract test, and `scripts/go-test-nonempty.sh`, and `faber check` audits the Golden Path: [14 base invariants](/reference/audit-and-makefile.md#base-invariants-14-rules) plus the capability rules declared in `.faber.json` ([ADR 0001](/adr/0001-golden-path-harness.md)).
2. **Versioned intent and honest verification:** specs stay text-only in `specs/`, living docs stay in `docs/`, scratch stays in `.work/`, and verification pairs modest coverage floors with contract tests and Go fuzzing ([ADR 0005](/adr/0005-ephemeral-zones-artifacts-and-agentic-testing.md)).
3. **Safe evolution and agent-friendly CLI:** `.faber.json` tracks the [13 managed harness files](/reference/manifest.md#managed-files) (the 8 `sdlc-*` skills with their assets and scripts, `specs/README.md`, `scripts/go-test-nonempty.sh`, and `internal/contract/docs_test.go`) by SHA-256, so `faber update` touches only those files and `.faber.json` ([ADR 0002](/adr/0002-managed-manifest-and-updates.md)). All commands share exit codes `0`/`1`/`64`, all but `completion` support `--json`, and the three that write files support `--dry-run` ([CLI Commands: Agent-First CLI Contract](/reference/cli.md#agent-first-cli-contract), [ADR 0004](/adr/0004-zero-tui-agent-first-cli.md)).

## Scope and Limits

These bullets bound the product; mechanism-level limits live in [Faber CLI Internals: Limitations and Non-Goals](/architecture/overview.md#limitations-and-non-goals).

- **What `faber` owns:** after creation, only `.faber.json` and the [managed harness files](/reference/manifest.md#managed-files); `faber update` never upgrades other files.
- **No in-place customization:** a local edit to a managed file is never overwritten without `--force`: `faber update` reports it as a `conflict` and exits `1`, and `faber check` fails `faber-manifest` until the file is reverted or replaced with `faber update --force` ([Manifest (.faber.json): Editing Rules](/reference/manifest.md#editing-rules)).
- **No rule waivers:** `faber check` has no skip flag; its only option is `--json`.
- **GitHub Actions only:** the `ci-workflow` rule audits `.github/workflows/ci.yml`.
- **Platforms:** release archives and `install.sh` cover Linux and macOS on `amd64` and `arm64`.
- **Layout:** one Go module with `go.mod` at the repository root, which `faber init` requires.
- **Starter prose:** built-in `en` and `pt-BR` (also used for `pt`); other BCP-47 language tags get English starter text.

## Repository Lifecycle

`faber` separates scaffolding, adoption, auditing, and harness upgrades into four distinct verbs; the dotted arrow marks an optional next step:

```mermaid
flowchart TD
  subgraph SG_ENTRY["Project Entry"]
    NEW["faber new<br/>Scaffold a new Go repo"]
    INIT["faber init<br/>Adopt an existing Go repo"]
  end

  MANIFEST[".faber.json<br/>Capabilities, locales, SHA-256<br/>(13 managed harness files)"]

  CHECK["faber check<br/>Read-only audit (local or CI)"]
  UPDATE["faber update<br/>3-way SHA-256 upgrades"]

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

*`new` writes the whole scaffold once; `init` and `update` write only `.faber.json` and the managed harness files; `check` only reads and reports.*

## Where to Start

Each row routes a task to the page that owns it, in sidebar order:

| What you want to do | Read next |
|---|---|
| Install `faber`, scaffold a new repo, or adopt an existing one | [Quickstart](/getting-started/quickstart.md) |
| Understand generated app layers, `depguard` rules, and stack trade-offs | [Generated App Blueprint](/guide/project-blueprint.md) |
| Add features and tests, run the service, fix common failures, and upgrade the harness | [Evolving Generated Apps](/guide/evolving-apps.md) |
| Learn the spec-driven workflow, proportionality tracks, `.work/` layout, and verification pyramid | [Operating Model](/overview/sdlc-model.md) |
| Look up CLI commands, flags, locales, and adoption or upgrade flows | [CLI Commands](/reference/cli.md) |
| Look up `.faber.json` fields, the managed files, and what is safe to edit | [Manifest (.faber.json)](/reference/manifest.md) |
| Look up the 14 base invariants, capability rules, and `Makefile` targets | [Audit Rules and Makefile](/reference/audit-and-makefile.md) |
| Use the 8 `sdlc-*` agent skills to specify, research, plan, preview, challenge, implement, review, and document changes | [SDLC Skills Catalog](/reference/skills.md) |
| Verify a downloaded release or inspect the release pipeline | [Releasing and Verification](/reference/releasing.md) |
| Inspect `faber`'s own package layers, design principles, how it verifies its claims, and its limitations | [Faber CLI Internals](/architecture/overview.md) |
| Read the permanent design decisions behind `faber` | [Decisions (ADRs)](/adr/) |

---

Next: [Quickstart](/getting-started/quickstart.md)
