# Specification: Faber v1 (Golden Path CLI & AI-Ready SDLC Harness)

> Target: `specs/2026-12/06-faber-v1/spec.md`
> Track: `architectural`
> Status: `approved`

## 1. Summary and Problem

Maintaining multiple Go repositories with consistent engineering quality, especially when teams work alongside AI coding agents across the SDLC, quickly produces **structural drift**: diverging Makefiles, missing toolchain pinning (`mise.toml`), loose lint rules, broken Docsify documentation, and missing agent contracts (`AGENTS.md` and skills).

`faber` solves this across the full repository lifecycle: at initial project creation (generating composable Go repositories with a complete Golden Path) and during ongoing maintenance (auditing existing repositories with `faber check` and synchronizing canonical harness files with `faber sync`).

## 2. Current Context (Repository Evidence)

The repository was initialized with the canonical harness (`AGENTS.md`, `.agents/skills/sdlc-*/SKILL.md`, `specs/README.md`, `Makefile`, `mise.toml`, `.golangci.yml` v2 with `depguard`, `.github/workflows/ci.yml`, and `scripts/go-test-nonempty.sh`), prior to product Go source code.

The architectural baseline consolidates proven patterns from production Go repositories:
- grouped `gh`-style Cobra CLI layout with stable exit codes (`0`, `1`, `64`);
- strict layer separation enforced via `depguard`;
- split `ci-fast` (PR) and `ci-full` (mainline) verification gates;
- living Docsify documentation validated mechanically by `TestDocsSidebar`.

## 3. Goals

1. Create AI-ready Go projects by composing capabilities (`--cli`, `--api`, `--storage`, `--web`, `--daemon`, `--omarchy`) in interactive or non-interactive mode (`--non-interactive` / `--json`).
2. Guarantee that every generated project starts compilable, testable, and compliant with `go vet`, `go test -race`, `TestDocsSidebar`, and `golangci-lint` (including `depguard`).
3. Provide ongoing repository governance via `faber check` (deterministic compliance auditing with human and `--json` CI output) and `faber sync` (controlled propagation of canonical skills and scripts with `--dry-run`).
4. Provide local toolchain diagnostics via `faber doctor`, along with `version` and `completion`.

## 4. Out of Scope (Non-Goals)

- Scaffolding languages outside the Go ecosystem in v1 (the SDLC model is language-agnostic, while the v1 generator targets Go plus an optional React/Vite SPA).
- Creating remote GitHub repositories or running `git push` automatically.
- Replacing the version manager (`mise`) or installing OS-level binaries automatically.
- Reformatting or refactoring existing business code during `faber sync` (sync operates exclusively on canonical harness files).

## 5. Functional Requirements

- **RF-01 (`faber new <name>`):** generate a complete Go project layout in the target directory (default `./<name>` or `--dir`), accepting `--module`, `--description`, `--go-version`, `--cli`, `--api`, `--storage <none|sqlite>`, `--web`, `--daemon`, `--omarchy`, `--git-init`, `--force`, `--non-interactive`, and `--json`.
- **RF-02 (Safe interactive wizard):** when invoked without capability flags in an interactive terminal (without `--non-interactive`), guide step-by-step configuration via injectable, testable `stdin`/`stdout` streams.
- **RF-03 (Mandatory Golden Path baseline):** every generated project includes `go.mod`, `mise.toml`, `.editorconfig`, `.gitignore`, `LICENSE`, `.golangci.yml` v2 with `depguard`, `Makefile` (`ci-fast`, `ci-full`, `docs-check`, `test-coverage`, `vuln`), `scripts/go-test-nonempty.sh`, `.github/workflows/ci.yml`, `AGENTS.md`, `CLAUDE.md`, `.agents/skills/sdlc-*/SKILL.md`, `specs/README.md`, `docs/` (Docsify + Mermaid + `docs/adr/`), `internal/contract/docs_test.go`, `internal/domain/`, `pkg/<name>/`, and `cmd/<name>/main.go`.
- **RF-04 (Composable capabilities):**
  - `--cli`: grouped Cobra CLI (`doctor`, `version`, `completion`, plus `serve`/`daemon` when combined with `--api`/`--daemon`).
  - `--api`: `net/http` server with `/healthz`, `/api/v1/status`, DTOs decoupled from `internal/domain`, and graceful shutdown.
  - `--storage sqlite`: `internal/storage` port + `internal/storage/sqlite` adapter (`modernc.org/sqlite`) + `depguard` rule blocking `database/sql` and `modernc.org/sqlite` outside the adapter.
  - `--web`: `frontend/` (Vite + React 19 + TS + Vitest) + `internal/ui/embed.go` (`//go:embed all:dist`), served by the API when `--api` is enabled.
  - `--daemon`: `internal/daemon` with `context.Context` lifecycle + `packaging/systemd/<name>.service`.
  - `--omarchy`: `packaging/omarchy/{manifest.json,Service.qml,BarWidget.qml}` + `install-omarchy`/`uninstall-omarchy` targets in `Makefile`.
- **RF-05 (`faber check [path]`):** audit a Go repository against the Golden Path checklist (required files, `ci-fast`/`ci-full`/`docs-check` targets in `Makefile`, presence of the 6 `sdlc-*` skills, `specs/README.md` contract, `depguard` in `.golangci.yml`, `.refs/` in `.gitignore`), returning exit code `0` when compliant and `1` on failure, with `--json` support.
- **RF-06 (`faber sync [path]`):** synchronize canonical harness files (`.agents/skills/sdlc-*/SKILL.md`, `scripts/go-test-nonempty.sh`, `specs/README.md`) into an existing repository, reporting planned changes (created/updated/unchanged) and supporting `--dry-run` and `--json`.
- **RF-07 (`faber doctor`):** check availability and versions of `go`, `git`, `mise`, `golangci-lint`, `govulncheck`, `node`, and `npm`, reporting per-item status and `--json`.
- **RF-08 (`version` and `completion`):** expose version/commit via `faber version` / `--version` and shell completion for `bash`, `zsh`, and `fish`.

## 6. Non-Functional Requirements and Invariants

- **RNF-01 (Single static binary and hermeticity):** `CGO_ENABLED=0`, templates embedded via `//go:embed`, zero external runtime dependencies beyond the filesystem.
- **RNF-02 (Mechanical boundaries):** `depguard` in `.golangci.yml` enforces that `pkg/faber` never imports `internal/`, `internal/spec` remains a pure leaf package, and core use-case packages never import `internal/cli` or `cobra`.
- **RNF-03 (Write safety):** validate project/module names against path traversal; refuse to overwrite non-empty directories without `--force`; preserve proper file modes (`0755` for scripts, `0644` for regular files).
- **RNF-04 (Coverage and golden tests):** minimum 80% coverage in `faber` plus end-to-end tests that generate real projects in `t.TempDir()` and execute `go vet`, `go test`, and `TestDocsSidebar` inside the generated projects.
- **RNF-05 (Canonical parity):** contract test guaranteeing that `faber`'s own `.agents/skills/sdlc-*/SKILL.md` and `scripts/go-test-nonempty.sh` match the embedded templates shipped inside the binary byte for byte.

## 7. Acceptance Criteria (BDD / EARS)

### CA-01: Generate baseline + CLI + API + SQLite project
- **Given** an empty temporary directory
- **When** I run `faber new demo --module github.com/acme/demo --cli --api --storage sqlite --non-interactive`
- **Then** the project is created with exit code `0`, includes `mise.toml`, `.golangci.yml` (with SQLite `depguard` rule), `Makefile`, `AGENTS.md`, the 6 `sdlc-*` skills, `specs/README.md`, and `docs/_sidebar.md`, and passes `go vet ./...` and `go test ./...`.

### CA-02: Generate project with all capabilities (`--web`, `--daemon`, `--omarchy`)
- **Given** an empty temporary directory
- **When** I run `faber new fullapp --cli --api --storage sqlite --web --daemon --omarchy --non-interactive`
- **Then** the project includes `frontend/`, `internal/ui/embed.go`, `internal/daemon/`, `packaging/systemd/fullapp.service`, and `packaging/omarchy/{manifest.json,Service.qml,BarWidget.qml}`, and passes `go vet ./...` and `go test ./...`.

### CA-03: Guard against accidental overwrite and invalid names
- **Given** an already populated target directory or a project name containing `../`
- **When** I run `faber new` without `--force` or with an invalid name
- **Then** the command fails with a usage or conflict error (exit code `64` for invalid input, `1` for conflict) without modifying existing files.

### CA-04: Golden Path audit (`faber check`)
- **Given** a repository freshly generated by `faber new`
- **When** I run `faber check <dir> --json`
- **Then** the report returns `passed: true` and exit code `0`; and when `.agents/skills/sdlc-review/SKILL.md` or `mise.toml` is removed, `faber check` reports the exact failures and exits with code `1`.

### CA-05: Ongoing harness sync (`faber sync`)
- **Given** a repository with an outdated or missing `sdlc-review` skill
- **When** I run `faber sync <dir> --dry-run`
- **Then** it prints the pending change without writing to disk; and running `faber sync <dir>` restores canonical content and makes `faber check <dir>` pass again.

### CA-06: Dogfooding and documentation contract
- **Given** the `faber` repository itself
- **When** I run `make ci-full` and `./bin/faber check .`
- **Then** every gate (`tidy-check`, `fmt-check`, `vet`, `lint`, `test-coverage`, `docs-check`, `build`, `vuln`) and the self-audit `faber check .` exit with code `0`.

## 8. Expected Impacts (Architecture, Contracts, CLI/API, Docs)

- Full creation of `pkg/faber`, `cmd/faber`, and `internal/{spec,templates,scaffold,audit,syncer,doctor,cli,contract}`.
- Creation of the Docsify portal in `docs/` with quickstart guide, Pragmatic SDD model, Mermaid architecture diagram, CLI/skills reference, and ADR `0001-golden-path-harness.md`.
- End-to-end verification against a standalone generated sample project.

## 9. Risks and Mitigations

- **Risk:** generated projects with `--cli` or `--storage sqlite` requiring Go module downloads during golden tests.
  - **Mitigation:** pin already cached module versions (`cobra v1.10.2`, `modernc.org/sqlite v1.63.0`) and run `go vet` / `go test` inheriting `GOCACHE`/`GOMODCACHE` from the test environment.
- **Risk:** drift between `faber`'s embedded templates and its own repository harness.
  - **Mitigation:** `TestSkillsCanonicalSync` in `internal/contract/contract_test.go` fails CI on any byte-level divergence.

## 10. Open Questions and Defaults

No blocking open questions. The CLI name (`faber`), v1 scope, initial v1 language defaults (English code, initial v1 docs/specs in pt-BR, later expanded to English-default with configurable locales), and `sdlc-` skill prefix were settled prior to implementation.
