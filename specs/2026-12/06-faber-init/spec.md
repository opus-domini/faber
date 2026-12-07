# Specification: Safe Brownfield Adoption (`faber init`) and 3-Verb Lifecycle

> Target: `specs/2026-12/06-faber-init/spec.md`
> Track: `architectural`
> Status: `approved`

## 1. Summary and Problem

Existing (brownfield) Go repositories need to adopt `faber`'s SDLC harness without rewriting business code, losing legacy team skills, or relying on fragile inference when directory layouts differ from greenfield defaults.

Before this initiative, brownfield adoption was coupled to `faber update`, blurring two distinct lifecycle phases (initial adoption vs ongoing evolution), offering no way to declare capabilities and metadata when legacy layouts differed (for example, Omarchy plugins embedded at `internal/omarchy/plugin/manifest.json` instead of `packaging/omarchy/manifest.json`), emitting no warnings for legacy skills or allowlist (`.gitignore` with `*`), and omitting a residual manual checklist after adoption.

This initiative explicitly separates the lifecycle into three verbs (`new`, `init` with alias `adopt`, and `update` with alias `sync`), centralizes confined atomic filesystem operations in the leaf package `internal/safefs`, and fixes real-world edge cases observed across mature Go repositories.

## 2. Current Context (Repository Evidence)

- `internal/updater/updater.go`: mixed ongoing updates and brownfield adoption without `.faber.json`, writing via `root.WriteFile` directly instead of atomic temp-file-and-rename.
- `internal/manifest/manifest.go`: used a fixed `.faber.json.tmp` name in `WriteToRoot` and read `go.mod` without prior symlink validation in `InferFromRepo`.
- `internal/scaffold/generator.go`: validated symlinks only on leaf paths without `RejectAncestorSymlinks`.
- `internal/audit/checker.go`: suggested `faber update` when `.faber.json` was missing, failed `refs-gitignored` on allowlist `.gitignore` (`*`), and accepted only `packaging/omarchy/manifest.json` for `cap-omarchy-manifest`.
- `internal/cli/cli.go`: normalized bare `--storage` only for `new`, without handling path arguments such as `.` or `../repo`.

## 3. Goals

1. Implement `faber init [path]` (alias `adopt`) for safe adoption of existing Go repositories (containing `go.mod`).
2. Establish strict lifecycle separation: `new` creates a fresh project, `init` adopts an existing repository lacking `.faber.json`, and `update` evolves exclusively already-initialized repositories.
3. Support `--dry-run`, `--force`, `--json`, and tri-state overrides (`--cli`, `--api`, `--storage`, `--web`, `--daemon`, `--omarchy`, `--module`, `--author`) with `$FABER_AUTHOR` precedence and standardized validation (exit code `64`).
4. Guarantee brownfield safety: refuse re-initialization without `--force`, enforce all-or-nothing behavior on conflicts without `--force`, preserve business code and legacy skills, emit explicit warnings (non-canonical skills, allowlist `.gitignore` `*`, missing `docs/_sidebar.md`), and report the residual manual checklist via `audit.Check` / `audit.CheckResidual`.
5. Centralize confined `os.OpenRoot` operations, full symlink rejection, and atomic writes in `internal/safefs`, tighten `depguard` in `.golangci.yml`, and add `make self-check` to the `ci-fast` gate.

## 4. Out of Scope (Non-Goals)

- Automatically editing `.gitignore`, `.github/workflows/ci.yml`, `.golangci.yml`, `Makefile`, `AGENTS.md`, or `docs/` during `faber init`.
- Automatically deleting or migrating legacy skills in `.agents/skills/` or directories such as `.notes/`.
- Adding an interactive terminal wizard, line-by-line 3-way merge (diff3), or new external dependencies to `go.mod`.

## 5. Functional Requirements

- **RF-01 (`faber init` preconditions):** require a regular (non-symlink) `go.mod` at the repository root; refuse an existing `.faber.json` without `--force` with exit code `1` and an actionable hint pointing to `faber update` or `--force`; always reject symlinks or directories at `.faber.json` and ancestor segments even with `--force`.
- **RF-02 (Strict separation of `faber update`):** refuse execution when `.faber.json` is missing (exit code `1`), directing the user to `faber init`.
- **RF-03 (Overrides and inference):** infer metadata and capabilities via `manifest.InferFromRepo`, apply author precedence (`--author` > `$FABER_AUTHOR` > existing author on re-init with `--force` > `Maintainer`), support tri-state capability overrides (`--web` implies `api` and `--omarchy` implies `cli`, unless explicitly negated via `--api=false`/`--cli=false`), and accept bare `--storage` before paths like `.` or `../repo`.
- **RF-04 (All-or-nothing adoption on conflicts):** when any managed file diverges without `--force`, write zero files and no `.faber.json`, emit the full report (`conflicts > 0`, `manifest_written: false`), and exit with code `1`.
- **RF-05 (Advisory warnings and residual checklist):** detect and preserve non-canonical skills under `.agents/skills/` (`legacy_skills`), warn when an allowlist `.gitignore` (`*`) hides `.faber.json`/`.agents/`/`specs/`, warn when `docs/_sidebar.md` is missing, and return the residual manual checklist (`audit.CheckResidual` on `--dry-run`/conflict; `audit.Check` after clean apply).
- **RF-06 (`faber init` exit code contract):** exit `0` when adoption converges with zero conflicts (even if manual checklist items or warnings remain), `1` on conflicts, preexisting `.faber.json` without `--force`, missing `go.mod`, or operational/symlink errors, and `64` on usage/validation errors.
- **RF-07 (Audit, template, and CI refinements):** recognize allowlist `.gitignore` (`*` without `!.refs`) in `refs-gitignored`, accept `internal/omarchy/plugin/manifest.json` in `cap-omarchy-manifest`, run `make test-web build-web` in `ci.yml.tmpl` when `.Web` is enabled, add `make self-check` to `ci-fast`, include `faber init .` in `install.sh`, and eliminate em-dashes (`U+2014`) in canonical harness files and `AGENTS.md.tmpl`.

## 6. Non-Functional Requirements and Invariants

- **RNF-01 (Zero new dependencies):** Go stdlib and `github.com/spf13/cobra` only.
- **RNF-02 (Confinement and atomicity):** all reads and writes in `manifest`, `audit`, `updater`, and `scaffold` go through `internal/safefs` using `os.OpenRoot`, ancestor and leaf symlink rejection, and atomic writes via `O_CREATE|O_EXCL` + `Chmod` + `Rename`.
- **RNF-03 (`depguard` boundaries):** `safefs-is-leaf`, `spec-is-leaf`, `manifest-isolation`, `templates-isolation` (blocking `doctor` and `cobra`), `audit-no-mutators`, `cmd-layer`, and `core-no-cli` green with `0 issues` in `golangci-lint`.
- **RNF-04 (Harness parity):** `TestSkillsCanonicalSync` green for all 9 managed files with synchronized digests in `.faber.json`.

## 7. Acceptance Criteria (BDD)

### CA-01: Clean adoption of a brownfield repository with legacy layout and warnings
- **Given** a Go repository containing `go.mod`, `internal/cli`, `internal/omarchy/plugin/manifest.json`, an allowlist `.gitignore` (`*`), legacy skills (`make-analysis`, `make-plan`), and `ci.yml` missing `persist-credentials: false`
- **When** I run `faber init <dir> --omarchy --dry-run` followed by `faber init <dir> --omarchy`
- **Then** `--dry-run` does not modify disk, both exit `0`, all 9 canonical files and `.faber.json` are created on apply, legacy skills and business code stay intact, warnings for legacy skills and allowlist `.gitignore` are emitted, and the residual checklist reports only `ci-workflow`.

### CA-02: Refusal of re-initialization without `--force` and separation of `update`
- **Given** a repository already initialized with `.faber.json`
- **When** I run `faber init <dir>` without `--force`
- **Then** it fails with exit code `1` and a hint pointing to `faber update` or `--force`; and when `.faber.json` is absent, `faber update <dir>` fails with exit code `1` directing to `faber init`.

### CA-03: All-or-nothing protection on brownfield conflicts and `--force` override
- **Given** a brownfield repository with a diverging `specs/README.md` and the remaining 8 harness files absent
- **When** I run `faber init <dir>` without `--force`
- **Then** no files and no `.faber.json` are written to disk and the command exits `1` with the full report; running `faber init <dir> --force` converges all 9 files, writes `.faber.json`, and exits `0`.

### CA-04: `--storage` normalization and input validation
- **Given** an existing Go repository
- **When** I run `faber init --storage <dir> --dry-run --json`
- **Then** `--storage` defaults to `sqlite` with exit code `0`; and running `faber init <dir> --storage mongodb` fails with exit code `64`.

## 8. Expected Impacts

- New `internal/safefs/` package and tests.
- Exported validation helpers in `internal/spec/` and `CanonicalSkillNames()` in `internal/templates/`.
- Evolution of `internal/manifest/`, `internal/scaffold/`, `internal/audit/`, `internal/updater/` (`init.go` + `updater.go`), and `internal/cli/` (`init.go`, `cli.go`, `update.go`).
- Tightened `depguard` rules in `.golangci.yml`, `self-check` in `Makefile`, tip in `install.sh`, canonical template/skill alignment, and living documentation updates (`docs/`, `README.md`, `ADR 0003`).

## 9. Risks and Mitigations

- **Risk:** breaking `go test ./...` in brownfield repositories lacking `docs/_sidebar.md` after installing `internal/contract/docs_test.go`.
  - **Mitigation:** emit an explicit warning in `faber init` whenever `docs/_sidebar.md` is missing while keeping the 9-file canonical contract intact.
- **Risk:** `depguard` blocking black-box tests in `audit_test` and `safefs_test`.
  - **Mitigation:** apply `"!$test"` exclusions on `audit-no-mutators` and `safefs-is-leaf` in `.golangci.yml`, protecting 100% of production code.

## 10. Open Questions

No open questions. Design consolidated and approved before implementation.
