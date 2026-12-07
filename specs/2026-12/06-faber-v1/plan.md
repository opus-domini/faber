# Implementation Plan: Faber v1

> Target: `specs/2026-12/06-faber-v1/plan.md`
> Reference spec: `specs/2026-12/06-faber-v1/spec.md`
> Planned branch: `feat/faber-v1`

## 1. Executive Summary and Target State

Build `faber` v1 as a single static Go binary (`CGO_ENABLED=0`) able to scaffold composable AI-ready Go repositories (`new`), audit Golden Path compliance (`check`), synchronize canonical harness files (`sync`), and diagnose the local toolchain (`doctor`), verified by unit tests, end-to-end golden tests, `make ci-full`, and self-audit `faber check .`.

## 2. Architectural Decisions and Boundaries

- **Leaf package `internal/spec`:** models `ProjectConfig`, `StorageKind` (`none`, `sqlite`), default normalization, and strict validation (kebab-case name regex, valid Go module path, path traversal rejection, and coherent flag combinations such as `--web` automatically enabling `--api` to serve embedded assets).
- **Embedded templates in `internal/templates`:** uses `//go:embed all:assets` with `text/template` and custom `[[ ]]` delimiters to avoid colliding with `{{ }}` in GitHub Actions, Go templates, and JSX/Docsify.
- **Minimal external dependencies:** only `github.com/spf13/cobra v1.10.2` in `faber` (stdlib interactive wizard with injectable `io.Reader`/`io.Writer` for full testability).
- **`depguard` boundaries:** active in `.golangci.yml` from the initial commit.
- **Required ADR:** `docs/adr/0001-golden-path-harness.md` documenting why deterministic guardrails plus embedded templates were chosen over external generators (Cookiecutter/Yeoman) and prompt-only workflows.

## 3. Impact on `docs/` and ADRs

- Create the complete Docsify portal in `docs/` (`index.html`, `_sidebar.md`, `README.md`, `overview/sdlc-model.md`, `getting-started/quickstart.md`, `architecture/overview.md`, `reference/cli.md`, `reference/skills.md`, `adr/README.md`, `adr/0001-golden-path-harness.md`) plus root `README.md`.
- Validate thoroughly via `make docs-check` (`TestDocsSidebar`).

## 4. Execution Strategy and Order

1. **M01: Go foundation and domain (`pkg/faber`, `internal/spec`):** initialize `go.mod`, exported package errors, version metadata, and config validation.
2. **M02: Template engine and embedded assets (`internal/templates`):** embed all Golden Path templates (base + `cli`, `api`, `storage`, `web`, `daemon`, `omarchy`) and the 6 canonical `sdlc-*` skills.
3. **M03: Core use cases (`internal/scaffold`, `internal/audit`, `internal/syncer`, `internal/doctor`):** safe disk generation, Golden Path auditing, ongoing harness sync, and local toolchain diagnostics.
4. **M04: Cobra CLI layer (`internal/cli`, `cmd/faber`):** grouped commands (`new`, `check`, `sync`, `doctor`, `version`, `completion`), interactive wizard, text/`--json` output, and stable exit codes.
5. **M05: Contracts, Docsify portal, ADR 0001, and golden tests (`docs/`, `internal/contract`, `internal/scaffold/golden_test.go`):** living Docsify documentation, ADR 0001, `TestDocsSidebar`, `TestSkillsCanonicalSync`, and end-to-end validation of generated projects.

---

## 5. Implementation Milestones

### M01: Go Foundation and Domain (`pkg/faber`, `internal/spec`)

#### Goal
Establish `go.mod`, the public `pkg/faber` contract, and the leaf package `internal/spec` with validation and normalization for `ProjectConfig`.

#### Tasks
- [x] M01.TAR01: Create `go.mod` (`github.com/opus-domini/faber`, Go `1.27.4`) with `github.com/spf13/cobra v1.10.2`.
- [x] M01.TAR02: Implement `pkg/faber/version.go` with `Version()`, `Commit()`, `ErrUsage`, and `ErrCheckFailed` without importing `internal/`.
- [x] M01.TAR03: Implement `internal/spec/config.go` (`ProjectConfig`, `StorageKind`, `Default()`, `Normalize()`, `Validate()`, and Go package/identifier/title helpers).
- [x] M01.TAR04: Write comprehensive unit tests in `pkg/faber/version_test.go` and `internal/spec/config_test.go`.

`docs/` update: not applicable for this milestone.

#### Validations
- [x] M01.VAL01: Run `scripts/go-test-nonempty.sh TestProjectConfig -run '^TestProjectConfig' ./internal/spec` (15 tests executed).
- [x] M01.VAL02: Given an invalid name (`../escape` or empty) or unknown storage kind, when `Validate()` is called, it returns an error wrapping `faber.ErrUsage` with a clear message.
- [x] M01.VAL03: Run `go vet ./...` and `golangci-lint run ./...` (`0 issues`).

#### Milestone Closeout
- [x] M01.FEC01: Review `git diff --check` and confirm milestone scope.
- [x] M01.FEC02: Update checkboxes and evidence in this `plan.md`.
- [x] M01.FEC03: Run `fmt-check`, `vet`, `lint`, and `test` after the last edit.
- [x] M01.FEC04: Create semantic local commit for the milestone on branch `feat/faber-v1`.

#### Definition of Done
- [x] M01.DOD01: `internal/spec` domain and `pkg/faber` public contract implemented without violating `depguard`.
- [x] M01.DOD02: Named tests and lint pass.
- [x] M01.DOD03: `docs/` update marked as not applicable.
- [x] M01.DOD04: Local commit created before starting M02.

#### Suggested Commit
```text
feat(spec): implement project config domain model and public package contract
```

---

### M02: Template Engine and Embedded Assets (`internal/templates`)

#### Goal
Embed all Go Golden Path templates (base + `--cli`, `--api`, `--storage sqlite`, `--web`, `--daemon`, `--omarchy`) and the 6 canonical `sdlc-*` skills with deterministic rendering using `[[ ]]` delimiters.

#### Tasks
- [x] M02.TAR01: Create `internal/templates/assets/` containing canonical harness files (6 `sdlc-*` skills, `specs/README.md`, `scripts/go-test-nonempty.sh`) and all `.tmpl` files for base and capabilities.
- [x] M02.TAR02: Implement `internal/templates/render.go` exposing `RenderProject(cfg spec.ProjectConfig) ([]File, error)` and `CanonicalHarnessFiles() ([]File, error)` with deterministic ordering and permission flags (`Executable`).
- [x] M02.TAR03: Write tests in `internal/templates/render_test.go` covering all capability combinations, preserved `{{ }}` delimiters in GitHub Actions/Docsify, and determinism.

`docs/` update: not applicable for this milestone.

#### Validations
- [x] M02.VAL01: Run `scripts/go-test-nonempty.sh TestRenderProject -run '^TestRenderProject' ./internal/templates` (3 tests executed).
- [x] M02.VAL02: Given `ProjectConfig` with `--storage sqlite`, when rendered, `.golangci.yml` includes the `depguard` rule for `database/sql` and `modernc.org/sqlite`.
- [x] M02.VAL03: Run `go vet ./...` and `golangci-lint run ./...` (`0 issues`).

#### Milestone Closeout
- [x] M02.FEC01: Review `git diff --check` and confirm milestone scope.
- [x] M02.FEC02: Update checkboxes and evidence in this `plan.md`.
- [x] M02.FEC03: Run `fmt-check`, `vet`, `lint`, and `test` after the last edit.
- [x] M02.FEC04: Create semantic local commit for the milestone on branch `feat/faber-v1`.

#### Definition of Done
- [x] M02.DOD01: Renderer and embedded assets complete while respecting `depguard`.
- [x] M02.DOD02: Named tests and lint pass.
- [x] M02.DOD03: `docs/` update marked as not applicable.
- [x] M02.DOD04: Local commit created before starting M03.

#### Suggested Commit
```text
feat(templates): add embedded golden path templates and deterministic renderer
```

---

### M03: Core Use Cases (`scaffold`, `audit`, `syncer`, `doctor`)

#### Goal
Implement safe disk generation (`internal/scaffold`), Golden Path auditing (`internal/audit`), ongoing harness sync (`internal/syncer`), and local toolchain diagnostics (`internal/doctor`), all free of Cobra dependencies.

#### Tasks
- [x] M03.TAR01: Implement `internal/scaffold/generator.go` with overwrite protection (without `--force`), directory creation/permissions, optional `git init -b main`, and unit tests in `generator_test.go`.
- [x] M03.TAR02: Implement `internal/audit/checker.go` with structured checks (toolchain, `.golangci.yml` + `depguard`, `Makefile` targets, `AGENTS.md`, 6 `sdlc-*` skills, `specs/README.md`, `.refs/` in `.gitignore`, `docs/_sidebar.md`, `scripts/go-test-nonempty.sh`) plus `checker_test.go`.
- [x] M03.TAR03: Implement `internal/syncer/syncer.go` to sync canonical harness files with `DryRun` support and `created`/`updated`/`unchanged` classification plus `syncer_test.go`.
- [x] M03.TAR04: Implement `internal/doctor/doctor.go` checking `go`, `git`, `mise`, `golangci-lint`, `govulncheck`, `node`, and `npm` with an injectable command runner for tests plus `doctor_test.go`.

`docs/` update: not applicable for this milestone.

#### Validations
- [x] M03.VAL01: Run `scripts/go-test-nonempty.sh TestGenerate -run '^TestGenerate' ./internal/scaffold` (3), `TestCheck` (2), `TestSync` (2), and `TestRunDoctor` (2).
- [x] M03.VAL02: Given a freshly generated repository, when `mise.toml` and one `sdlc-*` skill are removed, `audit.Check` fails naming the exact missing items and `syncer.Sync` restores the missing skill.
- [x] M03.VAL03: Run `go vet ./...` and `golangci-lint run ./...` (`0 issues`).

#### Milestone Closeout
- [x] M03.FEC01: Review `git diff --check` and confirm milestone scope.
- [x] M03.FEC02: Update checkboxes and evidence in this `plan.md`.
- [x] M03.FEC03: Run `fmt-check`, `vet`, `lint`, and `test` after the last edit.
- [x] M03.FEC04: Create semantic local commit for the milestone on branch `feat/faber-v1`.

#### Definition of Done
- [x] M03.DOD01: Four core use-case packages implemented without violating `depguard`.
- [x] M03.DOD02: Named tests and lint pass.
- [x] M03.DOD03: `docs/` update marked as not applicable.
- [x] M03.DOD04: Local commit created before starting M04.

#### Suggested Commit
```text
feat(core): implement scaffold generator, golden path checker, harness syncer and doctor
```

---

### M04: Cobra CLI Layer and Entrypoint (`internal/cli`, `cmd/faber`)

#### Goal
Build the grouped `gh`-style Cobra command tree (`new`, `check`, `sync`, `doctor`, `version`, `completion`), testable interactive wizard, `--json` output, and stable exit codes (`0`, `1`, `64`).

#### Tasks
- [x] M04.TAR01: Implement `internal/cli/{cli.go,help.go,version.go,completion.go,doctor.go,new.go,check.go,sync.go}` and `cmd/faber/main.go`.
- [x] M04.TAR02: Implement the interactive wizard in `internal/cli/new.go` (triggered when `--non-interactive` is not set and parameters are omitted) using injectable `io.Reader`/`io.Writer`.
- [x] M04.TAR03: Write comprehensive CLI tests in `internal/cli/cli_test.go` covering grouped help, exit codes (`0`/`1`/`64`), `--json`, interactive mode, `new`, `check`, `sync`, `doctor`, `version`, and `completion`.

`docs/` update: not applicable for this milestone.

#### Validations
- [x] M04.VAL01: Run `scripts/go-test-nonempty.sh TestCLI -run '^TestCLI' ./internal/cli` (5 tests executed).
- [x] M04.VAL02: Given compiled binary `bin/faber`, when running `./bin/faber --help`, `./bin/faber version`, and `./bin/faber doctor --json`, outputs follow the grouped layout and valid JSON.
- [x] M04.VAL03: Run `make build`, `make vet`, `make lint` (`0 issues`), and `make test-coverage` (`83.2% >= 80%`).

#### Milestone Closeout
- [x] M04.FEC01: Review `git diff --check` and confirm milestone scope.
- [x] M04.FEC02: Update checkboxes and evidence in this `plan.md`.
- [x] M04.FEC03: Run `fmt-check`, `tidy-check`, `vet`, `lint`, `test`, and `build` after the last edit.
- [x] M04.FEC04: Create semantic local commit for the milestone on branch `feat/faber-v1`.

#### Definition of Done
- [x] M04.DOD01: Complete CLI compiles and passes all tests.
- [x] M04.DOD02: Exit codes and `--json` output verified.
- [x] M04.DOD03: `docs/` update marked as not applicable.
- [x] M04.DOD04: Local commit created before starting M05.

#### Suggested Commit
```text
feat(cli): wire cobra grouped commands, interactive wizard and json output
```

---

### M05: Contracts, Docsify Portal, and End-to-End Golden Tests

#### Goal
Create the Docsify living documentation portal + ADR 0001 + `README.md`, add `internal/contract/contract_test.go` (`TestDocsSidebar` and `TestSkillsCanonicalSync`), and add end-to-end golden tests (`internal/scaffold/golden_test.go`) that scaffold real projects and run `go vet`, `go test`, and `golangci-lint` inside them.

#### Tasks
- [x] M05.TAR01: Create living documentation in `docs/` (`index.html`, `_sidebar.md`, `README.md`, `overview/sdlc-model.md`, `getting-started/quickstart.md`, `architecture/overview.md`, `reference/cli.md`, `reference/skills.md`, `adr/README.md`, `adr/0001-golden-path-harness.md`) and root `README.md`.
- [x] M05.TAR02: Implement `internal/contract/contract_test.go` with `TestDocsSidebar` (valid links + zero orphan `.md` pages) and `TestSkillsCanonicalSync` (byte-for-byte parity between `.agents/skills/` + `scripts/go-test-nonempty.sh` + `specs/README.md` and the embedded templates).
- [x] M05.TAR03: Implement `internal/scaffold/golden_test.go` generating `base`, `cli+api+storage`, and `full` (`cli+api+storage+web+daemon+omarchy`) profiles, running `go vet ./...`, `go test ./...`, `TestDocsSidebar`, and `golangci-lint run` inside generated projects, verifying `audit.Check` passes for all profiles and confirming `depguard` blocks `database/sql` leakage into `internal/domain/`.

#### Validations
- [x] M05.VAL01: Run `scripts/go-test-nonempty.sh TestDocsSidebar -run '^TestDocsSidebar$' ./internal/contract` (1), `TestSkillsCanonicalSync` (1), and `TestGolden` (5 tests/subtests executed).
- [x] M05.VAL02: Given `./bin/faber check .`, when executed at `faber`'s repository root, it returns `passed` (`12 passed, 0 failed`, exit code `0`).
- [x] M05.VAL03: Run `make ci-fast` and `make ci-full` (`0 issues`, `83.2%` coverage, `No vulnerabilities found.`).

#### Milestone Closeout
- [x] M05.FEC01: Review `git diff --check` and confirm milestone scope.
- [x] M05.FEC02: Update checkboxes and evidence in this `plan.md`.
- [x] M05.FEC03: Run `make ci-fast` after the last edit.
- [x] M05.FEC04: Create semantic local commit for the milestone on branch `feat/faber-v1`.

#### Definition of Done
- [x] M05.DOD01: Docsify, ADR 0001, `TestDocsSidebar`, `TestSkillsCanonicalSync`, and end-to-end golden tests green.
- [x] M05.DOD02: `make ci-fast` and `make test-coverage` (`83.2% >= 80%`) approved with recorded evidence.
- [x] M05.DOD03: `docs/` validated with `make docs-check`.
- [x] M05.DOD04: Local commit created before final integrated validation.

#### Suggested Commit
```text
feat(docs): add docsify portal, adr 0001, harness contracts and golden e2e tests
```

---

## 6. Final Integrated Validation

- [x] All milestones closed with 1 local commit each on branch `feat/faber-v1`.
- [x] Adherence verified against all acceptance criteria (`CA-01` through `CA-06`) in `spec.md`.
- [x] Executed `./bin/faber check . --json` confirming `faber` self-compliance (`12 passed, 0 failed`).
- [x] Executed `make ci-full` on the integrated final state (`0 issues`, `85.1%` coverage, `No vulnerabilities found.`) and in a clean `git worktree` simulating CI.
- [x] Executed independent review (`sdlc-review`), fixed all findings (`REV-001`..`REV-013`), and updated `specs/2026-12/06-faber-v1/review.md` with `APPROVED` re-evaluation.
- [x] Confirmed no temporary files, `.refs/`, or secrets in the diff.
- [x] Confirmed no `push` occurred without explicit authorization.
