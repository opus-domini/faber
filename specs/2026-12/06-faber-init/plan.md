# Implementation Plan: Safe Brownfield Adoption (`faber init`)

> Target: `specs/2026-12/06-faber-init/plan.md`
> Reference spec: `specs/2026-12/06-faber-init/spec.md`
> Commit policy: integration and commits coordinated at delivery closeout alongside the documentation track (`docs/`).

## 1. Executive Summary and Target State

Deliver `faber init [path]` (alias `adopt`) with strict 3-verb lifecycle separation (`new` / `init` / `update`), centralize filesystem safety (`os.OpenRoot`, ancestor/leaf symlink rejection, and atomic writes with unique temp files) in `internal/safefs`, fix real brownfield edge cases in `audit` and `cli`, align canonical templates/skills, and validate with `golangci-lint` and `-race` tests.

## 2. Architectural Decisions and Boundaries

- `internal/safefs` is a stdlib leaf package (`safefs-is-leaf` in `.golangci.yml`), shared by `manifest`, `audit`, `updater`, and `scaffold`.
- `internal/updater` hosts both `Init` (`init.go`) and `Update` (`updater.go`) reusing the same two-phase 3-way SHA-256 engine; `internal/audit` stays strictly read-only (`audit-no-mutators`).
- `cmd/faber` delegates exclusively to `internal/cli` (`cmd-layer`).
- `faber init` exits `0` when harness adoption converges with zero conflicts (even with remaining manual checklist items), `1` on conflicts/preconditions/operational errors, and `64` on usage errors.

## 3. Impact on `docs/` and ADRs

- Living documentation (`README.md`, `docs/**`, `docs/adr/0003-brownfield-init.md`, and `internal/templates/assets/base/docs/**`) updated in the parallel documentation track and synchronized with the `faber init` and `internal/safefs` contracts.

## 4. Execution Strategy and Order

1. **M01**: Create `internal/safefs`, export validators in `internal/spec`, add `CanonicalSkillNames` in `internal/templates`, and migrate `manifest` and `scaffold` to `safefs`.
2. **M02**: Evolve `internal/audit` (`CheckResidual`, allowlist `.gitignore`, `internal/omarchy/plugin/manifest.json`, `faber init` hint) and implement `updater.Init` plus strict separation in `updater.Update`.
3. **M03**: Implement `internal/cli/init.go`, update `cli.go`/`update.go` (including `normalizeArgs`), tighten `.golangci.yml`, add `self-check` to `Makefile`, update `install.sh`, purge em-dashes in canonical files, and resync `.faber.json`.

## 5. Implementation Milestones

### M01: `safefs` Foundation, Domain Validators, and `manifest`/`scaffold` Migration

#### Goal
Centralize atomic writes and full symlink protection in `internal/safefs` and reuse pure validators from `internal/spec`.

#### Tasks
- [x] M01.TAR01: Create `internal/safefs/safefs.go` and `internal/safefs/safefs_test.go` (`OpenDir`, `CleanRel`, `RejectAncestorSymlinks`, `StatRegularNoSymlink`, `ReadRegularNoSymlink`, `WriteFileAtomic`).
- [x] M01.TAR02: Export `ValidateModule`, `ValidateSingleLine`, and `ParseStorage` in `internal/spec/config.go` and add tests in `internal/spec/config_test.go`.
- [x] M01.TAR03: Export `CanonicalSkillNames()` in `internal/templates/render.go` and migrate `internal/manifest/manifest.go` and `internal/scaffold/generator.go` to `internal/safefs`.

#### Validations
- [x] M01.VAL01: Run `go test -race -shuffle=on ./internal/safefs ./internal/spec ./internal/manifest`. (PASS: `safefs` 75.9%, `spec` 90.7%, `manifest` 88.7%.)

#### Definition of Done
- [x] M01.DOD01: Atomic writes with unique temp files and ancestor/leaf symlink rejection covered by unit tests.
- [x] M01.DOD02: `docs/` update: handled in the parallel documentation track (`docs/architecture/overview.md`).

### M02: Brownfield Auditing (`internal/audit`) and Adoption Engine (`internal/updater`)

#### Goal
Implement `updater.Init`, restrict `updater.Update` strictly to initialized repositories, and adapt `audit` to real brownfield layouts.

#### Tasks
- [x] M02.TAR01: Update `internal/audit/checker.go` (`CheckResidual`, allowlist `.gitignore` `*`, `cap-omarchy-manifest` accepting `internal/omarchy/plugin/manifest.json`, `faber init` hint, `safefs` and `CanonicalSkillNames` usage) and expand `internal/audit/checker_test.go`.
- [x] M02.TAR02: Refactor `internal/updater/updater.go` (reject missing `.faber.json`, write via `safefs.WriteFileAtomic`) and update `internal/updater/updater_test.go`.
- [x] M02.TAR03: Implement `internal/updater/init.go` and `internal/updater/init_test.go` (`go.mod` precondition, refuse re-init without `--force`, tri-state overrides, all-or-nothing on conflict, legacy skills / allowlist `.gitignore` / missing `docs/_sidebar.md` warnings, and residual checklist).

#### Validations
- [x] M02.VAL01: Run `go test -race -shuffle=on ./internal/audit ./internal/updater`. (PASS: `audit` 92.0%, `updater` 88.1%.)

#### Definition of Done
- [x] M02.DOD01: CA-01, CA-02, and CA-03 verified in automated tests with `-race`.
- [x] M02.DOD02: `docs/` update: handled in the parallel documentation track (`docs/adr/0003-brownfield-init.md`).

### M03: `faber init` CLI, `depguard` Guardrails, Templates, and Dogfooding

#### Goal
Expose `faber init [path]` (alias `adopt`), close `depguard` and CI gaps, align canonical files without em-dashes, and validate on `faber` itself plus dry-run smoke tests on real brownfield repositories.

#### Tasks
- [x] M03.TAR01: Create `internal/cli/init.go`, register in `internal/cli/cli.go`, adjust `normalizeArgs`, `helpCommandForArgs`, `errorCodeAndHint`, update `internal/cli/update.go`, and add tests in `internal/cli/cli_test.go`.
- [x] M03.TAR02: Tighten `.golangci.yml` (`safefs-is-leaf`, `cmd-layer`, `audit-no-mutators`, `templates-isolation`), add `make self-check` in `Makefile`, update `install.sh`, `AGENTS.md`, and `internal/templates/assets/base/ci.yml.tmpl`.
- [x] M03.TAR03: Remove em-dashes in `internal/templates/assets/harness/**` and `AGENTS.md.tmpl`, align the Mermaid rule in `sdlc-docs/SKILL.md`, and sync `.agents/skills/`, `specs/README.md`, and `.faber.json` via `./bin/faber update .`.

#### Validations
- [x] M03.VAL01: Run `golangci-lint run ./...` (`0 issues`) and `go test -race -shuffle=on ./internal/cli ./pkg/faber`. (PASS: `cli` 85.7%, `pkg/faber` 75.0%.)
- [x] M03.VAL02: Run `scripts/go-test-nonempty.sh TestSkillsCanonicalSync -run '^TestSkillsCanonicalSync$' ./internal/contract`. (PASS: 1 test executed.)
- [x] M03.VAL03: Run `make self-check` (`bin/faber check .`: 13 passed, 0 failed) and validate read-only `bin/faber init --dry-run` on real brownfield repositories.

#### Definition of Done
- [x] M03.DOD01: All modified Go packages compile cleanly with `0 issues` in `golangci-lint` and `-race` tests passing.
- [x] M03.DOD02: `docs/` update: synchronized with the parallel documentation track.

## 6. Final Integrated Validation

- [x] Adherence verified against acceptance criteria (`CA-01` through `CA-04`) in `spec.md`.
- [x] Confirmed zero em-dashes (`U+2014`) in canonical harness files, `AGENTS.md`, `AGENTS.md.tmpl`, and `specs/2026-12/06-faber-init/`.
- [x] Confirmed no premature commit or `push` occurred during staging and that reference repositories remained strictly read-only.
- [x] Executed full integrated gate (`make ci-full`, including `TestDocsSidebar` and golden tests) after completion of the documentation track (`docs/**` and `internal/templates/assets/base/docs/**`). (PASS: 0 lint issues, 87.4% coverage, 13/13 `make self-check`, 0 `govulncheck` vulnerabilities, independent review `APPROVED` in `review.md`.)
