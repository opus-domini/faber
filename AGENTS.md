# Repository Guidelines: faber

`faber` is a standalone Go CLI for scaffolding, adopting, auditing, and evolving Go repositories with mechanical guardrails built for both humans and AI agents.

## Language & Conventions

- **Code, comments, CLI, Makefile, commits:** `en`
- **Living documentation (`docs/`):** `en`
- **Specifications & plans (`specs/`):** `en`
- **Canonical SDLC skills (`.agents/skills/`):** single-source English instructions; generated artifacts follow the configured `docs/` and `specs/` languages above (also persisted in `.faber.json`).

## Architecture & Enforced Boundaries

The package boundaries below are mechanically enforced by `depguard` in `.golangci.yml`:

- `cmd/faber/`: minimal entrypoint; delegates directly to `internal/cli.Execute(ctx)`.
- `pkg/faber/`: public contract (version, commit, and sentinel errors). **Never imports `internal/`.**
- `internal/safefs/`: confined file I/O using `os.OpenRoot`, ancestor and leaf symlink rejection, and atomic writes. **Stdlib leaf package.**
- `internal/spec/`: pure domain model (project config, capabilities, BCP-47 locales, Go import path validation and naming). **Leaf package with no Cobra or execution-layer dependencies.**
- `internal/manifest/`: deterministic `.faber.json` manifest, SHA-256 hashing, release precedence, capability validation, backwards-compatible locale defaults, and confined `os.Root` persistence.
- `internal/templates/`: embedded filesystem (`//go:embed`) and deterministic renderer. **Never imports `internal/cli`, `internal/scaffold`, `internal/audit`, `internal/updater`, `internal/doctor`, or `cobra`.**
- `internal/scaffold/`: orchestrates `faber new` (safe disk generation, permissions, and optional `git init`).
- `internal/audit/`: orchestrates `faber check` (read-only audit of the base invariants, including `work-gitignored`, `ephemeral-artifacts-in-work`, and `specs-no-binaries`, plus capability rules from `.faber.json`).
- `internal/updater/`: orchestrates `faber init` (safe brownfield adoption with residual checklist) and `faber update` (3-way SHA-256 managed-file evolution, preflight conflict stops, team-owned checklist, `--dry-run` and `--force`).
- `internal/doctor/`: orchestrates `faber doctor` (local toolchain checks for required `go`, `git`, `make`, `golangci-lint` and optional tools).
- `internal/cli/`: grouped Cobra command tree (`gh`-style), zero-dependency ANSI styler (`style.go` honoring TTY, `NO_COLOR`, `CLICOLOR`, `TERM=dumb`), stdlib interactive wizard with strict TTY guards, stable exit codes (`0`, `1`, `64`), and human/`--json` output.
- `internal/contract/`: contract tests for Docsify `docs/_sidebar.md` and directory-index integrity (`TestDocsSidebar`); links, images, and heading anchors in `docs/` and the root Markdown files, backticked `Test*`/`Fuzz*` names, and the managed-file table in `docs/reference/manifest.md` (`TestDocsReferences`); byte-for-byte sync between `faber`'s own managed harness files and the embedded harness templates (`TestSkillsCanonicalSync`); byte-for-byte sync between `docs/assets/` CSS/JS and `internal/templates/assets/base/docs/assets/` (`TestDocsAssetsSync`); and a deny-list scan of the shipped harness templates for `faber`-only or vendor-only text (`TestHarnessPortableText`).

## Primary Commands (Single Interface)

Always use `Makefile` targets so local runs match CI identically:

- `make docs-serve`: serve Docsify documentation locally on loopback (`127.0.0.1:3000`) `[blocking]`.
- `make build`: build the binary into `bin/faber`.
- `make test`: run Go tests with `-race -shuffle=on`.
- `make test-short`: run fast Go tests (`-short -race -shuffle=on`).
- `make test-coverage`: run tests with the minimum coverage gate (`COVERAGE_MIN=75`, profile at `.work/tmp/coverage.out`).
- `make coverage-html`: generate HTML coverage report at `.work/tmp/coverage.html` and print its `file://` URL.
- `make fuzz`: run all native Go `Fuzz*` targets (`FUZZ_TIME=15s` per target).
- `make fix`: run `fmt` (`golangci-lint fmt`) and `tidy`.
- `make lint`: run `golangci-lint run` (including `depguard`).
- `make docs-check`: run `TestDocsSidebar` (links and orphan pages across `docs/_sidebar.md` and linked directory indexes such as `docs/adr/README.md`) and `TestDocsReferences` (body links and anchors in `docs/` and the root Markdown files, cited test names, and the managed-file table).
- `make self-check`: run `bin/faber check .` against this repository.
- `make ci-fast`: fast Pull Request gate (`tidy-check`, `fmt-check`, `vet`, `lint`, `test-coverage`, `docs-check`, `build`, `self-check`).
- `make test-generated` runs the starter build gates including the web pipeline (Node and npm required).
- `make example` keeps an assembled flag-service under `.work/tmp/`. `make test-example` tests the exercise and its negative import proof, then removes it.
- `make test-upgrade` exercises upgrades from three pinned historical revisions (full Git history required).
- `make ci-full` runs `ci-fast`, `test-generated`, `test-example`, `test-upgrade` and `vuln`.
- `make clean`: remove `bin/`, `dist/`, `.work/tmp/`, and stray root coverage/test files (preserving `.work/refs/` and `.work/notes/`).

## SDLC Workflow & Proportionality

Canonical skills live in `.agents/skills/`:

1. `sdlc-specify`: discovery and specification (`specs/.../spec.md`, full or 4-section compact format), read-only.
2. `sdlc-research`: comparative analysis of external references in `.work/refs/` (`specs/.../research.md`), read-only.
3. `sdlc-plan`: technical design and milestone WBS plan (`specs/.../plan.md`), read-only.
4. `sdlc-implement`: incremental milestone execution on a feature branch with verified evidence, post-review `fix(review):` remediation, and local commits only with explicit user authorization.
5. `sdlc-review`: independent adversarial audit of the diff against spec, plan, architecture, and Anti-Test-Theater (writes only `specs/.../review.md`, supporting `## Re-evaluation`).
6. `sdlc-docs`: living documentation sync in `docs/` (Mermaid first, durable images in `docs/assets/<topic>/`) and `docs/adr/`.
7. `sdlc-preview` *(optional, read-only)*: builds a disposable offline single-file HTML preview in `.work/tmp/previews/` from `spec.md`/`plan.md` before Gate #1/#2 (with mandatory Sync-Back to Markdown and mechanical guard `check-preview.sh`).
8. `sdlc-challenge` *(optional, read-only)*: bounded adversarial review and consensus check for pre-implementation One-Way Doors distilled into existing `specs/` or `docs/adr/` slots.

### Proportionality Tracks

- **Fast track** (simple bugfix or small localized adjustment): issue/context -> branch implementation + `make ci-fast` -> PR.
- **Standard track** (feature or significant change): `sdlc-specify` -> *(human gate)* -> `sdlc-plan` -> *(human gate)* -> `sdlc-implement` -> `sdlc-review` -> `sdlc-docs` -> PR.
- **Architectural track** (new cross-cutting capability or migration): standard track with the Full Format `spec.md` plus an ADR under `docs/adr/`; `sdlc-research` (using `.work/refs/`) is optional.

## Non-Negotiable Quality, Zone, and Evidence Rules

- **A checkbox is evidence, never intent:** mark `[x]` only after verification ran after the latest edit.
- **Anti-Test-Theater and non-empty filters:** write tests that prove invariants, contracts, negative cases, edge cases, and `Fuzz*` (never `_ = fn()`, getter-only tests, or implementation-mirroring mocks). Run focused Go tests via `scripts/go-test-nonempty.sh <TestName> -count=1 -run '^<TestName>$' <package>`.
- **Unified local workspace (`.work/`):** `.work/` is always gitignored (`work-gitignored`). Write disposable outputs (logs, test results, coverage, benchmarks, previews) under `.work/tmp/` (cleaned by `make clean`), never at the repository root; `faber check` (`ephemeral-artifacts-in-work`) fails only on root coverage/test-result files. Store external references in `.work/refs/` (preserved by `make clean`).
- **Optional personal scratchpad (`.work/notes/`):** preserved by `make clean` and gitignored; strictly for human use, never for formal plans, scripts, or `sdlc-*` skill input.
- **Strict separation of historical records and living docs:** `specs/` stores point-in-time text/Mermaid records only (binary media and HTML previews are blocked by `specs-no-binaries`); living documentation lives in `docs/` (durable images only under `docs/assets/<topic>/`). Code and `docs/` never depend on `specs/` or `.work/tmp/previews/`.
- **External `git worktree` only (4 triggers):** place worktrees only as siblings outside the repo at `../.worktrees/<repo>/<slug>` (never inside repo root) for parallel execution, baseline comparison, hotfix with a dirty tree, or clean review verification.
- **Safe Git hygiene:** make product changes on a dedicated branch with Conventional Commits; never run `commit`, `push`, `reset --hard`, `checkout --`, or `amend` without explicit authorization.
