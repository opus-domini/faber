# Specification: SDLC Maturity, Zero-TUI CLI, Local `.work/` Workspace, and Agentic Testing Strategy

> Target: `specs/2026-12/06-sdlc-maturity-consensus/spec.md`
> Track: `architectural`
> Status: `approved`

## 1. Summary and Problem

As `faber` matured across real projects and human-plus-agent SDLC workflows, five concrete sources of operational friction emerged:

1. **`Makefile` and CI ergonomics:** standardized targets were missing for local docs preview (`make docs-serve`), fast short tests (`make test-short`), native fuzzing (`make fuzz`), HTML coverage inspection (`make coverage-html`), and format/tidy fixes (`make fix`), alongside `install` portability (removing GNU-only `-D`), ANSI-safe `make help` without TTY/`NO_COLOR`, deduplication of `test-web build-web` in `ci.yml.tmpl`, and `make` checks in `faber doctor`.
2. **Terminal safety and lightweight UX without heavy TUIs:** the auto-trigger on `faber new <name>` could ambush PTY sessions even when `<name>` was already provided; invalid wizard inputs aborted immediately with exit code `64` without inline retry; and minimal ANSI styling respecting `NO_COLOR`/`CLICOLOR`/`TERM=dumb` and `--json` was missing. Heavy TUI frameworks (`bubbletea`/`lipgloss`/`huh`) were explicitly rejected to preserve a minimal static binary, zero new dependencies, and immunity from alt-screen or OSC 10/11 traps for agents.
3. **Proliferation of ephemeral root dotdirs:** keeping separate `.refs/`, `.tmp/`, and `.notes/` folders at repository root does not scale, multiplies `.gitignore` entries, duplicates `faber check` rules, and clutters `ls -la`. Consolidating all local scratch zones under a single gitignored root directory (`.work/`) scales cleanly and keeps `make clean` safe by removing only `.work/tmp/`.
4. **SDLC skill rigor and artifact policy:** formalization was needed for the 4-trigger rule on sibling `git worktree` paths (`../.worktrees/<repo>/<slug>`), the explicit post-review remediation flow (`fix(review):` + `## Re-evaluation`), compact milestone closeout in `sdlc-plan`, compact 4-section option in `sdlc-specify`, the Anti-Test-Theater axis in `sdlc-review`, and mechanical blocking of binary media in `specs/` (`specs-no-binaries`), routing durable documentation images to `docs/assets/<topic>/`.
5. **Honest testing against Goodhart's Law:** high unexamined coverage floors encourage theater tests. The strategy sets pragmatic floors (`COVERAGE_MIN=75` in `faber`, `65` in generated projects), removes vacuous assertions (`_ = faber.Commit()`), prevents silent `golangci-lint` skips in CI golden tests, and adds 4 native `Fuzz*` targets on critical parsers/validators.

## 2. Current Context (Repository Evidence)

- `Makefile` and `internal/templates/assets/base/Makefile.tmpl`: used `COVERAGE_PROFILE ?= coverage.txt`, `COVERAGE_MIN` of `80`/`70`, direct `gofmt` instead of `golangci-lint fmt`, `install -Dm755`, unconditional ANSI escapes in `make help`, and lacked `docs-serve`, `test-short`, `coverage-html`, `fuzz`, and `fix`.
- `internal/templates/assets/base/ci.yml.tmpl`: duplicated `make test-web build-web` outside `ci-fast`, and neither `ci.yml` nor `ci.yml.tmpl` published coverage summaries to `$GITHUB_STEP_SUMMARY` or uploaded 7-day coverage artifacts.
- `internal/cli/new.go`: `shouldRunWizard` fired even when `<name>` was supplied without capability flags in a TTY, and failed on the first invalid answer without retry loops or final confirmation.
- `internal/doctor/doctor.go`: required `go`, `git`, and `golangci-lint`, omitting `make`.
- `internal/audit/checker.go`: ran 13 baseline rules with standalone `refs-gitignored`, lacking a unified `.work/` workspace rule and binary media blocking under `specs/`.
- `internal/templates/assets/cli/cli.go.tmpl`: did not propagate `wantsJSON` and `cliErrorEnvelope` to generated `--cli` projects.
- `pkg/faber/version_test.go` contained `_ = faber.Commit()`, and `internal/scaffold/golden_test.go` silently skipped `golangci-lint` even under CI.

## 3. Goals

1. Standardize `Makefile`, `Makefile.tmpl`, `.gitignore`, `gitignore.tmpl`, `ci.yml`, and `ci.yml.tmpl` around the unified local `.work/` workspace and new ergonomic targets (`docs-serve`, `test-short`, `coverage-html`, `fuzz`, `fix`).
2. Evolve `faber`'s CLI with zero-dep ANSI styling (`internal/cli/style.go`), elimination of PTY ambushes in `faber new`, a polished stdlib wizard with retries/numbered selector/implication hints/confirmation, required `make` in `faber doctor`, and inherited JSON error contracts in `--cli` templates.
3. Consolidate baseline auditing into 14 invariants by replacing `refs-gitignored` with `work-gitignored` (including a brownfield guard against exposed legacy `.refs/`/`.tmp/` on disk), adding `specs-no-binaries`, and emitting a non-destructive advisory warning in `faber init` for legacy dotdirs.
4. Raise test honesty (removing theater in `version_test.go`, fail-closed `golangci-lint` under CI in `golden_test.go`, and 4 native `Fuzz*` targets).
5. Update all 6 canonical skills, `specs/README.md`, `AGENTS.md`, `AGENTS.md.tmpl`, `.faber.json`, and living documentation (ADRs `0004` and `0005` plus guides).

## 4. Out of Scope (Non-Goals)

- Adding any external dependency to `go.mod` (`bubbletea`, `lipgloss`, `huh`, and similar libraries are explicitly rejected).
- Replacing `Makefile` with `just` or `mise tasks`.
- Adding a `faber completion install` command (handled by `install.sh`).
- Automatically moving or deleting existing `.refs/`, `.tmp/`, or `.notes/` folders in brownfield repositories.
- Introducing a `.artifacts/` root directory.

## 5. Functional Requirements

- **RF-01 (`Makefile` and templates):** provide `docs-serve` (only `docs-serve`, no `docs` alias, tagged `[blocking]`, `DOCS_HOST ?= 127.0.0.1`, `DOCS_PORT ?= 3000`, `python3 -m http.server` with explicit error if `python3` is missing), `test-short`, `fuzz` (`FUZZ_TIME ?= 15s`), `coverage-html` (writes `.work/tmp/coverage.html` and prints a `file://` URL without opening a browser), `fix` (`fmt tidy`), `fmt`/`fmt-check` via `golangci-lint fmt` (checking non-empty `--diff`), portable `install` (`mkdir -p` + `install -m 755`), ANSI-safe `help` without TTY/`NO_COLOR`, `COVERAGE_PROFILE ?= .work/tmp/coverage.out`, `COVERAGE_MIN ?= 75` (`Makefile`) / `65` (`Makefile.tmpl`), `clean` clearing only `$(BIN_DIR) dist .work/tmp coverage.txt cover.out`, and chaining `build-web`/`test-web` into `build` and `ci-fast` when `.Web` is active.
- **RF-02 (`.work/` workspace and CI):** consolidate `.gitignore` and `gitignore.tmpl` on the single `.work/` directory (retaining `/bin/`, `/dist/`, `coverage.*`, `*.out`, `*.test`). Remove duplicate `make test-web build-web` in `ci.yml.tmpl` (retaining `Setup Node`), publish coverage summary to `$GITHUB_STEP_SUMMARY`, and upload `.work/tmp/coverage.out` via `actions/upload-artifact@v4` (`retention-days: 7`, `if: always()`).
- **RF-03 (Zero-TUI CLI, PTY guards, and doctor):** add `internal/cli/style.go` active only when `stdoutIsTTY && !asJSON && NO_COLOR == "" && CLICOLOR != "0" && TERM != "dumb"`, styling `PASS`, `FAIL`, `WARN`, `TODO`, `conflict`, and `hint:` in `check`, `doctor`, `init`, and `update`. Fix `shouldRunWizard` to require both stdin and stdout TTY, `TERM != "dumb"`, `!envNonInteractive()`, and never trigger when `<name>` is supplied without `--interactive`. Polish wizard with retries (max 3 attempts), numbered storage selector (`1) sqlite [default] .. 4) mariadb`), implication hints (`--web -> enables api`, `--omarchy -> enables cli`), and `Proceed? (Y/n)` confirmation. Require `make` in `internal/doctor/doctor.go`. Propagate `wantsJSON` + `cliErrorEnvelope` in `internal/templates/assets/cli/{cli.go.tmpl,cli_test.go.tmpl}`.
- **RF-04 (14-rule audit and brownfield warning):** replace `refs-gitignored` with `work-gitignored` (safe for allowlist `*` + brownfield guard checking that any on-disk `.refs/` or `.tmp/` is also ignored) and add `specs-no-binaries` (confined in `os.Root`, rejecting `.png`, `.jpg`, `.jpeg`, `.gif`, `.webp`, `.webm`, `.mp4`, `.pdf`, and symlinks under `specs/`). Emit a non-blocking advisory warning in `faber init` when legacy `.refs/`, `.tmp/`, or `.notes/` exist at root.
- **RF-05 (Test quality and fuzzing):** replace `_ = faber.Commit()` in `pkg/faber/version_test.go` with real assertions; fail `golden_test.go` when `golangci-lint` is missing and `CI` is truthy; add `FuzzCleanRel`, `FuzzParse`, `FuzzValidate`, and `FuzzNormalizeArgs`.
- **RF-06 (Canonical skills, `AGENTS.md`, and sync):** update all 6 canonical skills and `specs/README.md` (under `internal/templates/assets/harness/` and synced at root + `.faber.json` via `faber update .`), `AGENTS.md`, and `AGENTS.md.tmpl` (including a 1-line passive note about `.work/notes/` exclusively in `AGENTS.md` and `AGENTS.md.tmpl`), covering `.work/refs/`, `.work/tmp/`, the 4-trigger `git worktree` rule, `fix(review):` + `## Re-evaluation`, compact `sdlc-plan`, compact `sdlc-specify`, Axis 5 Anti-Test-Theater, and `docs/assets/<topic>/` policy.

## 6. Non-Functional Requirements and Invariants

- **RNF-01 (Zero new dependencies):** `go.mod` retains exclusively `github.com/spf13/cobra`.
- **RNF-02 (Clean output for agents):** under pipes, tests, `--json`, `NO_COLOR=1`, `CLICOLOR=0`, or `TERM=dumb`, zero ANSI escape bytes (`\033[`) are emitted.
- **RNF-03 (Filesystem safety):** all checks in `audit` (including `specs-no-binaries` and the brownfield guard in `work-gitignored`) stay confined to `os.Root` and reject symlinks.
- **RNF-04 (Editorial hygiene and parity):** zero em-dashes (`U+2014`), direct jargon-free prose, 100% org-agnostic copy, and green `TestSkillsCanonicalSync` (at this milestone, docs/skills/specs used pt-BR and Go/CLI/Makefile used English; later unified to English-default with configurable locales in `06-english-oss-and-locales`).

## 7. Acceptance Criteria (BDD)

### CA-01: `.work/` workspace and brownfield guard in `faber check`
- **Given** a repository generated by `faber` or adopted via `faber init`
- **When** I run `faber check .`
- **Then** all 14 baseline invariants pass; if `.work/` is removed from `.gitignore`, or if an unignored legacy `.refs/`/`.tmp/` exists on disk, `work-gitignored` fails with an actionable hint; and if any `.png`/`.pdf`/`.mp4` file exists under `specs/`, `specs-no-binaries` fails listing the file.

### CA-02: Zero PTY ambush and polished wizard in `faber new`
- **Given** a session with stdin and stdout TTY without `--non-interactive`
- **When** I run `faber new my-app`
- **Then** the wizard does not auto-launch; running `faber new` with no args in a TTY (or with `--interactive`) validates input with up to 3 attempts, offers the numbered storage selector (`1-4`), prints capability implications (`--web` and `--omarchy`), and honors `Proceed? (Y/n)`, aborting without writing files on `n`.

### CA-03: Zero-dep ANSI styling and JSON error contract for agents
- **Given** TTY output vs pipe/`--json`/`NO_COLOR=1`/`CLICOLOR=0`/`TERM=dumb`
- **When** I run `faber doctor`, `faber check`, `faber init`, or `faber update`
- **Then** ANSI sequences appear only in enabled human TTY output and zero escapes appear in JSON, pipes, or color-disabled environments; and generated `--cli` projects emit valid `cliErrorEnvelope` JSON on errors with `--json`.

### CA-04: Full verification, fuzzing, and canonical parity
- **Given** the updated `faber` repository
- **When** I run `make ci-full`, `make fuzz FUZZ_TIME=2s`, and `scripts/go-test-nonempty.sh TestSkillsCanonicalSync -run '^TestSkillsCanonicalSync$' ./internal/contract`
- **Then** all pass with `0 issues` in `golangci-lint`, coverage above `75%`, `14/14` in `make self-check`, and all 4 `Fuzz*` targets passing cleanly.

## 8. Expected Impacts

- `Makefile`, `.gitignore`, `.github/workflows/ci.yml`, `AGENTS.md`, `.faber.json`, `.agents/skills/sdlc-*/SKILL.md`, `specs/README.md`.
- `internal/audit/`, `internal/cli/` (new `style.go`), `internal/doctor/`, `internal/spec/`, `internal/updater/`, `internal/safefs/`, `internal/manifest/`, `internal/scaffold/`, `pkg/faber/`.
- `internal/templates/assets/{base,cli,harness}/**`.
- Living documentation (`README.md`, `docs/**`, ADRs `0004` and `0005`, and doc templates) delivered in the parallel documentation track.

## 9. Risks and Mitigations

- **Risk:** brownfield repositories with root `.refs/` losing protection when migrating `.gitignore` to `.work/`.
  - **Mitigation:** `work-gitignored` includes a brownfield guard via `Lstat` for `.refs/` and `.tmp/`, and `faber init` preserves legacy folders while emitting an explicit migration warning.
- **Risk:** breaking column alignment in CLI output when wrapping badges in ANSI escape codes.
  - **Mitigation:** apply width padding (`%-9s`) prior to ANSI wrapping in `internal/cli/style.go`, preserving byte-for-byte identical output when styling is disabled.

## 10. Open Questions

No open questions. Architectural consensus settled (including unanimous consolidation under `.work/`) prior to final integration.
