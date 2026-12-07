# Implementation Plan: SDLC Maturity, Zero-TUI CLI, Local `.work/` Workspace, and Agentic Testing

> Target: `specs/2026-12/06-sdlc-maturity-consensus/plan.md`
> Reference spec: `specs/2026-12/06-sdlc-maturity-consensus/spec.md`
> Commit policy: integration and commits coordinated after independent verifier approval alongside the documentation track (`docs/`).

## 1. Executive Summary and Target State

Consolidate the five pillars of `faber`'s SDLC maturity consensus: standardized `Makefile`/CI interface under the unified local `.work/` workspace, zero-TUI Agent-First CLI (zero-dep `style.go`, PTY ambush fix, polished wizard, required `make` in `doctor`, JSON error contract in `--cli` templates), 14-invariant baseline audit (`work-gitignored` with brownfield guard + `specs-no-binaries`), anti-theater tests with 4 native `Fuzz*` targets, and updates across all 6 canonical skills, `specs/README.md`, `AGENTS.md`, and `.faber.json`.

## 2. Architectural Decisions and Boundaries

- **Unified `.work/` local workspace:** replaces three root dotdirs with a single `.gitignore` entry; `make clean` clears only `.work/tmp/`, preserving `.work/refs/` and `.work/notes/`.
- **Zero new dependencies (`go.mod`):** ANSI styler and interactive wizard live wholly inside `internal/cli` using stdlib only.
- **Preserved `depguard` boundaries:** `internal/spec` exports `ValidateName` while remaining a leaf package; `internal/audit` remains strictly read-only and confined to `os.Root`.
- **Track separation:** living documentation (`README.md`, `docs/**`, ADRs `0004` and `0005`, doc templates) is updated in parallel by the documentation track and verified together at the integrated gate.

## 3. Impact on `docs/` and ADRs

- New ADRs `docs/adr/0004-zero-tui-agent-first-cli.md` and `docs/adr/0005-ephemeral-zones-artifacts-and-agentic-testing.md`.
- Updates to `README.md`, `docs/README.md`, `docs/getting-started/quickstart.md`, `docs/overview/sdlc-model.md`, `docs/architecture/overview.md`, `docs/reference/{cli,skills}.md`, and `internal/templates/assets/base/{README.md.tmpl,docs/**}`.

## 4. Execution Strategy and Order

1. **M01:** Update `Makefile`, `Makefile.tmpl`, `.gitignore`, `gitignore.tmpl`, `ci.yml`, `ci.yml.tmpl`, and delete legacy `coverage.txt`.
2. **M02:** Evolve `internal/spec`, `internal/doctor`, `internal/audit` (`work-gitignored`, `specs-no-binaries`), `internal/updater` (brownfield advisory warning), and `internal/cli` (`style.go`, `shouldRunWizard`, polished wizard, `--cli` templates).
3. **M03:** Remove test theater in `pkg/faber/version_test.go`, make `golden_test.go` fail-closed in CI, add the 4 native `Fuzz*` targets, and update canonical skills, `AGENTS.md`, `AGENTS.md.tmpl`, and `.faber.json`.

## 5. Implementation Milestones

### M01: `Makefile`, `.gitignore` (`.work/`), and CI Workflow Standardization

#### Goal
Establish `.work/` as the single gitignored local workspace and deliver all new `Makefile` targets and CI coverage publishing.

#### Tasks
- [x] M01.TAR01: Update `Makefile` and `internal/templates/assets/base/Makefile.tmpl` (`docs-serve`, `test-short`, `fuzz`, `coverage-html`, `fix`, `fmt`/`fmt-check` via `golangci-lint fmt`, portable `install`, ANSI-safe `help`, `COVERAGE_PROFILE ?= .work/tmp/coverage.out`, `COVERAGE_MIN` 75/65, `clean` clearing `.work/tmp`, `.Web` integration in `build` and `ci-fast`).
- [x] M01.TAR02: Consolidate `.gitignore` and `internal/templates/assets/base/gitignore.tmpl` on `.work/` and remove residual root `coverage.txt`.
- [x] M01.TAR03: Update `.github/workflows/ci.yml` and `internal/templates/assets/base/ci.yml.tmpl` (remove duplicate `test-web build-web`, publish coverage to `$GITHUB_STEP_SUMMARY`, upload `.work/tmp/coverage.out` with 7-day retention) and update `internal/templates/render_test.go`.

#### Validations
- [x] M01.VAL01: Run `make help` without TTY (confirm zero ANSI escapes) and `scripts/go-test-nonempty.sh TestRenderProjectFullCapabilities -run '^TestRenderProjectFullCapabilities$' ./internal/templates`.

#### Milestone Closeout
- [x] M01.FEC01: Verify alignment across `Makefile`, `Makefile.tmpl`, `ci.yml`, and `ci.yml.tmpl` and record evidence.
- [x] M01.FEC02: `docs/` update: handled in parallel by the documentation track (`quickstart.md`, `cli.md`, ADR `0005`).

### M02: Zero-TUI CLI, `doctor` `make`, 14-Rule Audit, and Brownfield Guard

#### Goal
Deliver zero-dep ANSI styling, eliminate PTY ambush in `faber new`, polish the stdlib wizard, require `make` in `doctor`, propagate JSON error contracts in `--cli` templates, and consolidate auditing into 14 baseline rules.

#### Tasks
- [x] M02.TAR01: Export `ValidateName` in `internal/spec/config.go` and require `make` in `internal/doctor/doctor.go` + `doctor_test.go`.
- [x] M02.TAR02: Implement `work-gitignored` (with brownfield guard for on-disk `.refs/`/`.tmp/`) and `specs-no-binaries` in `internal/audit/checker.go` + `checker_test.go`, plus advisory warning for legacy directories in `internal/updater/init.go` + `init_test.go`.
- [x] M02.TAR03: Create `internal/cli/style.go`, fix `shouldRunWizard` and polish the wizard in `internal/cli/new.go`, style `check`/`doctor`/`init`/`update`, update help text for `check` (14 rules) and `doctor` (`make`), and propagate `wantsJSON` + `cliErrorEnvelope` in `internal/templates/assets/cli/{cli.go.tmpl,doctor.go.tmpl,cli_test.go.tmpl}`.

#### Validations
- [x] M02.VAL01: Run `go test -race -short -shuffle=on ./internal/spec ./internal/doctor ./internal/audit ./internal/updater ./internal/cli`.

#### Milestone Closeout
- [x] M02.FEC01: Run `golangci-lint run ./...` (`0 issues`) and `make self-check` (`14 passed, 0 failed`).
- [x] M02.FEC02: `docs/` update: handled in parallel by the documentation track (ADR `0004`, `cli.md`, `architecture/overview.md`).

### M03: Anti-Test-Theater, Native Fuzzing, and Canonical Skills

#### Goal
Eliminate test theater, prevent silent CI skips, add 4 native `Fuzz*` targets, and sync the entire canonical harness and `AGENTS.md`.

#### Tasks
- [x] M03.TAR01: Replace `_ = faber.Commit()` in `pkg/faber/version_test.go` and fail `internal/scaffold/golden_test.go` when `golangci-lint` is absent under truthy `CI`.
- [x] M03.TAR02: Add native `FuzzCleanRel`, `FuzzParse`, `FuzzValidate`, and `FuzzNormalizeArgs` targets with clean seed corpora.
- [x] M03.TAR03: Update all 7 canonical files in `internal/templates/assets/harness/`, `AGENTS.md`, and `internal/templates/assets/base/AGENTS.md.tmpl`, and sync `.agents/skills/`, `specs/README.md`, and `.faber.json` via `./bin/faber update .`.

#### Validations
- [x] M03.VAL01: Run `scripts/go-test-nonempty.sh TestSkillsCanonicalSync -run '^TestSkillsCanonicalSync$' ./internal/contract`.
- [x] M03.VAL02: Run `make fuzz FUZZ_TIME=2s` confirming all 4 `Fuzz*` targets pass.

#### Milestone Closeout
- [x] M03.FEC01: Run `make fmt-check vet lint`, `make test-short`, `make self-check`, and verify zero em-dashes (`U+2014`) and forbidden jargon across owned files.
- [x] M03.FEC02: `docs/` update: synchronized with the documentation track (`docs/reference/skills.md`, `docs/overview/sdlc-model.md`, ADRs `0004` and `0005`).

## 6. Final Integrated Validation

- [x] Adherence verified against acceptance criteria (`CA-01` through `CA-04`) in `spec.md`.
- [x] Local verification completed (`make fmt-check vet lint`, `make test-short`, `TestSkillsCanonicalSync`, `make self-check`, `make fuzz FUZZ_TIME=2s`).
- [x] Confirmed zero `.work/`, `coverage.txt`, binary media in `specs/`, or em-dashes across owned files.
- [x] Final integrated gate (`make ci-full`, including `TestDocsSidebar` and golden tests) and independent review completed after the documentation track and verifier sign-off. (PASS: `make ci-full` 23s, 0 `golangci-lint` issues, 87.9% coverage in `.work/tmp/coverage.out`, 14/14 `make self-check`, 9 golden profiles, 4 `Fuzz*` targets ~4.44M executions, 0 `govulncheck` vulnerabilities, independent review `APPROVED` in `review.md`.)
