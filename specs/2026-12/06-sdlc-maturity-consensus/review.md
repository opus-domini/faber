# Independent Review: SDLC Maturity, Zero-TUI CLI, Local `.work/` Workspace, and Agentic Testing

> Target: `specs/2026-12/06-sdlc-maturity-consensus/review.md`
> References: `spec.md`, `plan.md`
> Audited range: `main..feat/sdlc-maturity-consensus` (pre-merge working tree + re-evaluation)
> Verdict: `APPROVED`

## 1. Executive Summary

Independent adversarial audit completed across all Go source changes, `Makefile`, `.gitignore`, CI workflows, embedded templates, canonical skills, `AGENTS.md`, ADRs `0004` and `0005`, and living documentation.

Round 1 found only 2 `MINOR` documentation parity items (`REV-001` and `REV-002`), promptly fixed and revalidated. With zero `BLOCKER`, zero `MAJOR`, and zero `MINOR` open, the final verdict is **`APPROVED`**.

## 2. Verification Matrix by Axis

| Axis | Status | Evidence / Observation |
| --- | --- | --- |
| Spec Adherence | OK | All requirements (`RF-01` through `RF-06`), invariants (`RNF-01` through `RNF-04`), criteria `CA-01` through `CA-04`, and consolidation under `.work/` fully satisfied. |
| Architecture and Boundaries | OK | `go.mod` unchanged (1 direct dependency: `cobra`); `golangci-lint run ./...` with `0 issues` (including `depguard`); `os.OpenRoot` confinement and symlink rejection preserved across `audit` and `updater`. |
| Correctness and Edge Cases | OK | `make self-check` 14/14 (`work-gitignored` allowlist `*` + brownfield `.refs/`/`.tmp/` guard, `specs-no-binaries`); `faber doctor` healthy requiring `make`; `internal/cli/style.go` disabled in pipe/`--json`/`NO_COLOR`/`CLICOLOR=0`/`TERM=dumb`; `shouldRunWizard` free of PTY ambush; `--cli` template with `wantsJSON` + `cliErrorEnvelope`; `--web` chained in `Makefile.tmpl` `build`/`ci-fast` without duplication in `ci.yml.tmpl`. |
| Security and Supply Chain | OK | `govulncheck`: 0 vulnerabilities; fixed the `"./ "` bypass in `safefs.CleanRel` uncovered by `FuzzCleanRel`; zero `coverage.txt` at root and zero binary media under `specs/`. |
| Test Quality (Anti-Test-Theater) | OK | `make ci-full` PASS (23s, **87.9%** coverage >= 75%, profile in `.work/tmp/coverage.out`, 9 golden profiles green, `golden_test.go` fail-closed in CI, real assertions in `pkg/faber/version_test.go`); `make test-short` PASS; `make fuzz FUZZ_TIME=2s` PASS across all 4 targets (~4.44M executions); `TestDocsSidebar` and `TestSkillsCanonicalSync` green via `scripts/go-test-nonempty.sh`. |
| Documentation and Operability | OK | `make coverage-html` writes `.work/tmp/coverage.html` and prints `file://` without launching a browser; `make help \| cat` emits 0 ANSI escapes; ADRs `0004`/`0005`, guides, and templates synced; audit across 92 files confirmed 0 em-dashes, 0 `.notes` in skills/`specs/README.md`, and 100% org-agnostic copy. |

## 3. Findings

### REV-001: Residual mention of `DOD` in the `sdlc-plan` table [`MINOR` - Resolved]
- **Location:** `docs/reference/skills.md:51`
- **Evidence:** The table listed `(M01.TAR01, VAL, FEC, DOD)`, whereas `.agents/skills/sdlc-plan/SKILL.md:42-44` consolidated compact closeout to `TAR`, `VAL`, and `FEC` only.
- **Impact:** Minor drift between reference docs and the canonical skill contract.
- **Recommended action:** Remove `DOD` from the list in `docs/reference/skills.md:51`.

### REV-002: Imprecise description of the two-step storage prompt [`MINOR` - Resolved]
- **Location:** `docs/reference/cli.md:65` and `docs/adr/0004-zero-tui-agent-first-cli.md:23`
- **Evidence:** Both passages implied `none` was accepted directly in the numbered selector (`1-4`), whereas `internal/cli/new.go` first asks `Include isolated storage adapter? (y/N)` (`n` selects `none`) and only then displays the `1-4` selector (`sqlite`, `postgres`, `mysql`, `mariadb`).
- **Impact:** Could lead an operator to type `none` at the second prompt and receive a validation error.
- **Recommended action:** Document the explicit two-step flow in both files.

## 4. Verification Evidence and Smoke Tests

- **Full gate (`make ci-full`):** PASS in 23s (`tidy-check`, `fmt-check`, `vet`, `lint` 0 issues, `test-coverage` 87.9% in `.work/tmp/coverage.out`, `docs-check` `TestDocsSidebar`, `build`, `self-check` 14/14, `vuln` 0 vulnerabilities).
- **Native fuzzing (`make fuzz FUZZ_TIME=2s`):** PASS across all 4 targets (`FuzzNormalizeArgs`, `FuzzParse`, `FuzzCleanRel`, `FuzzValidate`) totaling ~4.44M executions.
- **Read-only brownfield smoke tests:**
  - Allowlist-gitignore (`*`) brownfield Go repository with legacy `.refs/`/`.notes/` folders: `work-gitignored` PASS, advisory migration warning emitted, repository untouched.
  - Brownfield Go repository missing `.work/` in `.gitignore`: exit code `1` with actionable `work-gitignored` hint, repository untouched.
- **Isolated temporary directory smoke tests:**
  - Scaffold `--cli --api --storage --web` passed 17/17 in `faber check` with `build-web` and `test-web` integrated.
  - `specs-no-binaries` blocked a `.png` file under `specs/` (exit code `1`).
  - `work-gitignored` blocked missing `.work/` and exposed on-disk `.refs/` (exit code `1`), passing once ignored.
  - `make clean` removed `.work/tmp/` while preserving `.work/refs/` and `.work/notes/`.

## Re-evaluation (2026-12-06)

> Incremental range audited: post-round-1 documentation fixes (`docs/reference/skills.md`, `docs/reference/cli.md`, `docs/adr/0004-zero-tui-agent-first-cli.md`)
> Updated verdict: `APPROVED`

| Finding | Status | Evidence |
| --- | --- | --- |
| REV-001 | Resolved | `docs/reference/skills.md:51` updated to (`M01.TAR01`, `VAL`, `FEC`), matching `.agents/skills/sdlc-plan/SKILL.md`. |
| REV-002 | Resolved | `docs/reference/cli.md:65` and `docs/adr/0004-zero-tui-agent-first-cli.md:23` updated describing the `y/N` confirmation followed by the `1-4` selector. |

### New Findings
- None. `make docs-check` green and editorial hygiene clean.
