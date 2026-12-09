# ADR 0005: Unified Local Workspace (`.work/`), Artifact Policy, and Agentic Verification Pyramid

- **Status:** Accepted (amended 2026-12-07: `specs-no-binaries` also rejects `.html` and `.htm` since `sdlc-preview` introduced disposable HTML previews under `.work/tmp/previews/`; amended 2026-12-09: added 15th base invariant `ephemeral-artifacts-in-work` requiring `Makefile` coverage targets under `.work/tmp/` and rejecting root test/coverage artifacts on disk)
- **Date:** 2026-12-06

## 1. Context

Continuous operation of Go repositories maintained by humans and AI agents exposed four recurring sources of structural decay:

1. **Root dotdir sprawl:** maintaining multiple separate local dotdirs at the repository root (`.refs/`, `.tmp/`, `.notes/`, `.artifacts/`) does not scale. Every new local workflow clutters `ls -la`, multiplies `.gitignore` entries (including in allowlist-gitignore repos), and forces `faber check` to duplicate ignore rules.
2. **Local artifact clutter and `/tmp` collisions:** root-level coverage files (`coverage.txt`, `cover.out`) accumulated megabytes of forgotten artifacts; skill commands piped logs to global paths (`/tmp/ci-fast.log`) that collided when parallel agents or `git worktree` sessions ran concurrently; and binary screenshots ended up committed under `specs/`, permanently inflating Git history.
3. **Gaps in agent execution workflows:** repositories lacked objective triggers for isolating work in a `git worktree` without polluting the Go module root, as well as a standard remediation loop when `sdlc-review` returned `CHANGES_REQUESTED` or `BLOCKED` (resolved by the post-review remediation loop in `sdlc-implement` and `sdlc-review`; see [Operating Model](/overview/sdlc-model.md#post-review-remediation-loop)).
4. **Goodhart's Law on line coverage with AI agents:** when a high global line-coverage threshold (`80%+` or `90%+`) is the primary quality gate, agents practice "test theater" (getter-only tests, mock mirrors, or assertion-free calls) to cross the numeric line without validating contracts, concurrency, or security boundaries.

## 2. Decision

Standardize a single gitignored local root directory (**`.work/`**), a 3-bucket artifact policy, and a 5-layer Agentic Verification Pyramid across both `faber` and every generated or audited repository:

### 2.1 Unified Local Workspace (`.work/`) and 3-Bucket Artifact Policy

- **Single local root (gitignored, created on demand):** `.work/` replaces scattered root dotdirs (one `.work/` line in `.gitignore` and `gitignore.tmpl`; subdirectories are created on demand via `mkdir -p`, never pre-created at scaffold time):
  - **`.work/tmp/` (only subdirectory cleaned by `make clean`):** unified home for disposable agent and tool outputs (`.work/tmp/logs/ci-fast.log`, `.work/tmp/bench/`, `.work/tmp/test-results/`, `.work/tmp/coverage.out`, `.work/tmp/coverage.html`, `.work/tmp/previews/`, `.work/tmp/screenshots/`). Grouping all disposables under `.work/tmp/` keeps `make clean` (`rm -rf "$(BIN_DIR)" dist .work/tmp coverage.txt cover.out coverage.out coverage.html test-results`) future-proof with zero `Makefile` churn when new scratch types appear.
  - **`.work/refs/` (preserved by `make clean`):** read-only local cache of shallow clones and external references used by `sdlc-research`.
  - **`.work/notes/` (passive, preserved by `make clean`):** optional personal scratchpad noted in a single line of `AGENTS.md` / `AGENTS.md.tmpl`; never written by `sdlc-*` skills and never exposed as a formal zone in `docs/`.
- **Versioned zones (one-way distillation flow `.work/` -> `specs/` -> `docs/`):** code and `docs/` must not depend on `specs/` or `.work/`.
  - **`specs/{YYYY-MM}/{DD}-{slug}/` (text-only):** versioned PR history (`spec.md`, `research.md`, `plan.md`, `review.md`). Binary media (`.png`, `.jpg`, `.jpeg`, `.gif`, `.webp`, `.webm`, `.mp4`, `.pdf`) is prohibited.
  - **`docs/` and `docs/adr/` (permanent living truth):** self-contained documentation served locally via `make docs-serve` (loopback `127.0.0.1:3000`, marked `[blocking]`) and verified in CI by `TestDocsSidebar`. Diagrams follow a text-first Mermaid approach; durable binary visuals live strictly under `docs/assets/<topic>/` and must be referenced by a `docs/` page.
- **3-Bucket policy:**
  1. **Local disposable:** `.work/tmp/` (`COVERAGE_PROFILE ?= .work/tmp/coverage.out`, `make coverage-html` writes `.work/tmp/coverage.html` and prints a `file://` URL without launching a browser, `make clean` wipes only `.work/tmp/` + `bin/` + `dist/` + legacy `coverage.txt`/`cover.out`/`coverage.out`/`coverage.html`/`test-results`, preserving `.work/refs/` and everything else outside `.work/tmp/`).
  2. **CI ephemeral:** GitHub Actions publishes coverage summary to `$GITHUB_STEP_SUMMARY` and uploads `.work/tmp/coverage.out` via `actions/upload-artifact@v7` with `retention-days: 7`, never committing generated artifacts back into Git.
  3. **Durable visual:** `docs/assets/<topic>/`, never `specs/`.
- **Mechanical enforcement in `faber check` and brownfield adoption (`faber init`):**
  - Baseline expands to **15 base rules**, consolidating ignore checks into **`work-gitignored`** (accepts explicit `.work/` or allowlist `*` without `!.work`, plus a brownfield leak guard checking that any legacy `.refs/` or `.tmp/` present on disk is also gitignored) alongside **`ephemeral-artifacts-in-work`** (verifying every uncommented non-recipe `COVERAGE_PROFILE`/`COVERAGE_HTML` assignment in `Makefile` targets `.work/tmp/` and rejecting root `test-results/`, `coverage.txt*`, `coverage.out`, `cover.out`, and `coverage.html` on disk) and **`specs-no-binaries`**.
  - `faber init` still never edits `.gitignore` or moves user files; when legacy `.refs/`, `.tmp/`, or `.notes/` exist at root, it emits a non-blocking warning recommending migration into `.work/{refs,tmp,notes}/`.
- **Sibling `git worktree` (`../.worktrees/<repo>/<slug>`):** never inside the repository root (where the nested checkout shows up as untracked state in the main checkout and path-walking tools such as `golangci-lint fmt` can traverse the duplicate copy), triggered only by 4 objective conditions (parallel execution, active baseline comparison such as A/B benchmarks against `main`, urgent hotfix or review with a dirty tree, or clean isolated verification) and removed on completion.

### 2.2 Agentic Verification Pyramid (5 Layers) and Anti-Test-Theater

- **Modest sanity floor against Goodhart's Law:** set `COVERAGE_MIN ?= 65` in generated templates and `COVERAGE_MIN ?= 75` in `faber` itself, treating coverage as a floor against completely untested packages rather than a vanity trophy.
- **Five high-signal layers:**
  1. **Mechanical invariants and negative proofs:** `depguard` + negative leakage proofs, `TestDocsSidebar`, `TestSkillsCanonicalSync`, `work-gitignored`, `ephemeral-artifacts-in-work`, `specs-no-binaries`, `os.OpenRoot` symlink validation, and all-or-nothing conflict atomicity.
  2. **Contracts and behavioral tests (`AC-*`):** black-box tests over real boundaries (`t.TempDir()`, `httptest`, SQLite `:memory:`), `-race -shuffle=on`, `scripts/go-test-nonempty.sh`, and exit-code `0`/`1`/`64` + `--json` contracts.
  3. **Hardened Golden E2E Matrix:** compiles, tests, and lints the Go code of generated scaffolds end to end; fails explicitly (never skips silently) when `golangci-lint` is missing under `CI=true`; in generated `--web` projects, whose npm/Vitest pipeline the matrix does not run, `make build` depends on `build-web` and `make ci-fast` runs `test-web` and `build-web` to eliminate local-versus-CI divergence.
  4. **Native Go fuzzing (`Fuzz*`, zero dependencies):** `FuzzCleanRel` (`internal/safefs`), `FuzzParse` (`internal/manifest`), `FuzzValidate` (`internal/spec`), and `FuzzNormalizeArgs` (`internal/cli`), running deterministically via seed corpora in `make test` and actively via `make fuzz` (`FUZZ_TIME ?= 15s`), paired with `make test-short` for rapid iteration.
  5. **Anti-Test-Theater rule:** instructed by `sdlc-implement` and audited in `sdlc-review` Axis 5, flagging getter-only, mock-mirror, or assertion-free tests as `MAJOR`.

## 3. Alternatives Considered

### 3.1 Local Directory Naming and Structure (Why `.work/` Won)

- **Three separate root dotdirs (`.refs/`, `.tmp/`, `.notes/`):** clutters repository root, duplicates `.gitignore` rules, and forces new `faber check` rules every time another local scratch need appears.
- **`.tmp/` as umbrella root:** severe data-loss hazard; muscle-memory `rm -rf .tmp` would wipe heavy shallow clones in `refs/` and personal notes in `notes/`.
- **`.local/`:** collides semantically with `PREFIX ?= $(HOME)/.local` (used in `Makefile` installation) and creates a dangerous Linux shell-history trap (`rm -rf .local` accidentally run in `~` destroys `~/.local`).
- **`.storage/`:** collides directly with `internal/storage/` and `--storage`, implying application database persistence.
- **`.state/`:** confuses dev scratch with daemon/XDG/Terraform runtime state, especially in `--daemon` repos.
- **`.records/`:** suggests immutable audit records rather than a local disposable workspace.
- **`.artifacts/`:** overlaps with disposable outputs and creates ambiguity against versioned specs.

Choosing **`.work/`** avoids every collision (in Go, `go.work` is a visible file and `../.worktrees/` sits outside the repo), clearly signals "local workspace for this checkout", and safely separates disposable scratch (`.work/tmp/`) from preserved caches (`.work/refs/`).

### 3.2 Coverage and Task Runner

- **Raising coverage floor to `90%+` or removing it entirely:** `90%+` invites AI-generated test theater; `0%` leaves entire packages dark. A modest floor (`65%`/`75%`) combined with Anti-Test-Theater and fuzzing balances signal and discipline.
- **Migrating from GNU `Makefile` to `just` or `mise tasks`:** adds another mandatory CI dependency (whereas `make` is ubiquitous and `mise` stays optional for local pinning) and fragments the single human + agent + CI interface.

## 4. Consequences

- **Positive:** clean repo root with 1 local dotdir (`.work/`); safe, extensible `make clean` (wipes only `.work/tmp/`); lean 15-rule `faber check` guarding against legacy `.refs/`/`.tmp/` leaks in brownfield repos and root test/coverage artifacts; safe parallel agent/worktree runs with zero `/tmp` collisions; binary media in `specs/` flagged by `faber check` (`specs-no-binaries`); true local-versus-CI parity (CI runs the same `make ci-fast` gate, including `docs-check` and, in `--web` projects, `test-web` and `build-web`); stronger parser and boundary bug discovery without encouraging coverage theater.
- **Trade-offs:** brownfield repos using denylist `.gitignore` files that adopt newer `faber` versions will need to add `.work/` to `.gitignore` (allowlist `*` repos already ignore `.work/` automatically) and migrate legacy `.refs/` to `.work/refs/` at their own pace.

---

Back to [ADR Index](./) | Related: [ADR 0003](0003-brownfield-init.md), [Operating Model](/overview/sdlc-model.md), [Audit Rules and Makefile](/reference/audit-and-makefile.md)
