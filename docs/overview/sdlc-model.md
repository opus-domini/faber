# Operating Model: Pragmatic SDD and Harness Engineering

This page explains how a change moves from request to merged Pull Request in `faber` and in repositories created with `faber new` or adopted with `faber init`. It covers which proportionality track to pick, which [`sdlc-*` skill](/reference/skills.md#complete-catalog) runs at each step, where each artifact lives, and which checks back the process. The model combines *Pragmatic Spec-Driven Development (SDD)*, which writes intent into versioned `specs/` before code only when the change's track requires it, with *Harness Engineering*, which turns the costliest rules into commands that fail (`depguard`, `faber check`, contract tests, and `make ci-fast`) instead of relying on prompts alone.

## Why This Model Exists

When AI agents author a large share of the codebase, typing speed is no longer the constraint. New failure modes appear both before and after the diff:

- **Ambiguous intent:** requirements remain trapped in ephemeral chat sessions, forcing Pull Request reviewers to reverse-engineer hundreds of lines of code to guess what was supposed to be built.
- **Accelerated architectural erosion:** rules expressed only in natural language (`AGENTS.md`) degrade across long contexts and iterative refactors. Agents follow probabilistic prose loosely, yet immediately fix deterministic compiler, linter, or test failures.
- **Doc drift and false-positive tests:** stale documentation erodes team trust, and mistyped test filters pass while executing zero tests.

## Why Pragmatic SDD

This operating model draws on four practices: Spec-Driven Development, brownfield-first adoption, testable acceptance criteria, and Harness Engineering. Acceptance criteria are BDD `Given/When/Then` scenarios or EARS (Easy Approach to Requirements Syntax) statements such as `When <trigger>, the system shall <behavior>`. The model sits between two extremes that fail in practice:

| Approach | Typical failure mode | How `faber`'s Pragmatic SDD solves it |
|---|---|---|
| **Vibe coding (chat-only)** | Fast first PR; chaotic second month. Decisions vanish in chat, cross-layer coupling grows silently, and regressions slip past review. | Has `sdlc-specify` and `sdlc-plan` write versioned specifications (`specs/`) before code on `standard` and `architectural` changes (by instruction), guards focused test runs with `scripts/go-test-nonempty.sh`, and enforces package boundaries mechanically via `depguard` inside `make ci-fast`. |
| **Heavy SDD / waterfall frameworks** | Rigid ceremony requiring multiple mandatory documents even for a 5-line bugfix. Engineers route around the process (compliance theater). | Applies **explicit proportionality** (`fast`, `standard`, and `architectural` tracks) and keeps only **2 human gates** where course-correction is cheapest: Human Gate #1 (Scope) before planning and Human Gate #2 (Design) before coding. |

## Why Mechanical Guardrails Beat Prompts

Prompts and `AGENTS.md` establish intent, vocabulary, and priorities, but nothing fails when an agent ignores them. `faber` converts the highest-cost invariants into checks that exit non-zero on violation:

- **`depguard` (`golangci-lint` v2):** fails `make lint`, and therefore `make ci-fast`, on imports that cross layer boundaries. In a generated repository, for example, it rejects `internal/domain` importing `internal/api` or `internal/cli` and, with `--storage`, non-test code outside the storage adapter importing `database/sql` or the database driver. Agents see the exact error when they run `make ci-fast` locally and fix it before opening a PR, freeing human reviewers to focus on design and product trade-offs.
- **`scripts/go-test-nonempty.sh`:** in Go, running `go test -run '^TestWithTypo$' ./...` prints only a warning (`no tests to run`) and exits with code `0`. Humans and agents routinely mistake that false positive for a green test run. This script inspects `go test -json` output and exits `1` if no `"Action":"run"` event matches the expected test prefix. It runs when invoked, as `sdlc-implement` instructs for every named test; `faber check` (`nonempty-test-script`) only checks that the script exists, is non-empty, and is executable.
- **`TestDocsSidebar` (`internal/contract/docs_test.go`):** fails CI if a link in `docs/_sidebar.md` or in a sidebar-linked directory index (such as `docs/adr/README.md`) points to a missing page, or if any `.md` page under `docs/` (outside `docs/assets/`) is reachable from neither. It does not check links inside page bodies.
- **`work-gitignored`, `ephemeral-artifacts-in-work`, and `specs-no-binaries` (`faber check`):** `work-gitignored` fails unless the root `.gitignore` ignores `.work/` (plus any legacy `.refs/`/`.tmp/` folder present on disk in brownfield repos). It reads `.gitignore` only, so it cannot catch files already committed or force-added under `.work/`. `ephemeral-artifacts-in-work` fails when `Makefile` sets `COVERAGE_PROFILE` or `COVERAGE_HTML` outside `.work/tmp/` (including inside `ifdef` or `$(if ...)` branches) or when ephemeral test/coverage artifacts (`test-results/`, `coverage.txt*`, `coverage.out`, `cover.out`, `coverage.html`) exist at the repository root. `specs-no-binaries` fails when binary media or HTML previews exist under `specs/`. `faber` runs all three inside `make ci-fast` via `make self-check`. Generated CI does not run `faber check`; to make these rules blocking there, add the pinned steps from [Quickstart: GitHub Actions CI Integration](/getting-started/quickstart.md#github-actions-ci-integration). [Audit Rules and Makefile](/reference/audit-and-makefile.md#base-invariants-15-rules) lists every base invariant.
- **Single interface (`make ci-fast` / `make ci-full`):** GitHub Actions runs the same `make ci-fast` target that humans and agents run locally, on Pull Requests and pushes to `main` (including `test-web` and `build-web` when `--web` is enabled). On pushes to `main`, a dependent job adds `make vuln`, so mainline CI covers the `make ci-full` composition (`ci-fast` + `vuln`) without calling that target. Local and CI runs execute the same Makefile targets.

## Proportionality Tracks

Not every task warrants the full lifecycle. Pick the right track explicitly up front:

| Track | When to use | Minimum workflow |
|---|---|---|
| **Fast** | Isolated bugfix, copy tweak, or low-risk configuration change | Clear issue or context → branch + tests + `make ci-fast` → PR |
| **Standard** | New feature, new endpoint/command, or substantial refactor | `sdlc-specify` → *(Human Gate #1)* → `sdlc-plan` → *(Human Gate #2)* →<br>`sdlc-implement` → `sdlc-review` → `sdlc-docs` → PR |
| **Architectural** | New storage engine, boundary change, external integration, or contract break | Standard track with the 10-section Full Format `spec.md` and a permanent ADR in `docs/adr/`. Optional: `sdlc-research` for external comparisons (cached in `.work/refs/`) and `sdlc-challenge` for One-Way Doors, decisions that are expensive to reverse. |

At Human Gate #1 (Scope) a person approves `spec.md` before `sdlc-plan` runs; at Human Gate #2 (Design) a person approves `plan.md` before `sdlc-implement` runs. Both are instructions in `sdlc-specify` and `sdlc-plan`, which stop and wait; no tool blocks the next skill. The next section details the Standard track, which the Architectural track extends.

## SDLC Flow with Principle of Least Privilege

The 8 canonical skills (6 core lifecycle skills plus optional read-only `sdlc-preview` and `sdlc-challenge`) separate **read-only** phases from **controlled write** phases to avoid two recurring agent errors: writing code prematurely during discovery, and a reviewer silently patching issues instead of producing an auditable verdict. These write scopes are instructions in each `SKILL.md`, not a sandbox; see [SDLC Skills Catalog: Write-Scope Boundaries](/reference/skills.md#write-scope-boundaries).

The diagram traces the Standard track from top to bottom: solid arrows are the required path, and dotted arrows are optional aids and the post-review fix loop.

```mermaid
%%{init: {'flowchart': {'nodeSpacing': 28, 'rankSpacing': 28}}}%%
flowchart TB
  RES["sdlc-research<br/>optional: research.md"]
  PV["sdlc-preview<br/>optional: HTML preview"]
  REQ["Issue or request"]
  S["1. sdlc-specify: spec.md"]
  G1{{"Human Gate #1: Scope"}}
  P["2. sdlc-plan: plan.md (milestones)"]
  G2{{"Human Gate #2: Design"}}
  I["3. sdlc-implement: code, tests"]
  V["4. sdlc-review: review.md only"]
  D["5. sdlc-docs: docs/, README.md"]
  PR["Pull Request: make ci-fast in CI"]
  CH["sdlc-challenge<br/>optional: One-Way Doors"]

  REQ -.-> RES -.-> S
  PV -.-> G1
  PV -.-> G2
  REQ --> S --> G1 --> P --> G2 --> I --> V
  V -->|"approved"| D --> PR
  V -.->|"fix(review)"| I
  CH -.-> G2

  classDef entry fill:#1d4ed8,stroke:#60a5fa,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#4338ca,stroke:#818cf8,color:#f8fafc,stroke-width:1.5px
  classDef readonly fill:#0f766e,stroke:#2dd4bf,color:#f8fafc,stroke-width:1.5px
  classDef domain fill:#047857,stroke:#34d399,color:#f8fafc,stroke-width:1.5px
  classDef neutral fill:#334155,stroke:#94a3b8,color:#f8fafc,stroke-width:1.5px
  classDef gate fill:#b45309,stroke:#fbbf24,color:#fefce8,stroke-width:2px

  class REQ entry
  class S,P,V readonly
  class I,D core
  class PR domain
  class RES,PV,CH neutral
  class G1,G2 gate
```

*The Standard track has two human gates and one mechanical check: by instruction in each `SKILL.md`, no skill writes code before Human Gate #2 and `sdlc-review` writes only `review.md`; `make ci-fast` on the Pull Request is the mechanical check. Legend: the blue box is the incoming request, teal skills are read-only over code, indigo skills write code or docs, amber hexagons are human gates, slate boxes are optional aids, and the green box is the Pull Request outcome.*

Milestones in `plan.md` declare their `docs/` impact and map every acceptance criterion (`AC-*`) to named tests executed via `scripts/go-test-nonempty.sh` (summarized in `plan.md`'s `AC Coverage` table and annotated with `// AC-xx:` comments in `_test.go` files). Before running `sdlc-implement` in a freshly scaffolded repository, create the green baseline commit (`make tidy && make ci-fast`, then `git add -A && git commit`) so feature branches and `git diff main...HEAD` never mix the initial scaffold into feature diffs. `sdlc-review` audits the diff on 6 axes including `AC Traceability`; under Axis 5 it flags unverified ACs or test theater as `MAJOR`, and under Axis 6 it flags material documentation drift as `MAJOR`. After review, `sdlc-docs` distills the change into living docs and validates with `make docs-check` before the Pull Request.

## Post-Review Remediation Loop

This loop is the dotted `fix(review)` edge in the SDLC Flow diagram. It preserves the principle of least privilege without stalling fixes after review:

1. By instruction in its `SKILL.md`, `sdlc-review` reads code, docs, and `plan.md` and writes only `specs/{YYYY-MM}/{DD}-{slug}/review.md`.
2. When the verdict is `CHANGES_REQUESTED` or `BLOCKED`, `sdlc-implement` enters remediation mode: it fixes the `REV-*` findings on the same branch, validates with `make ci-fast` (logging to `.work/tmp/logs/ci-fast.log`), and creates dedicated `fix(review): ...` commits without rewriting closed milestone history.
3. `sdlc-review` re-evaluates the updated diff and appends a `## Re-evaluation (YYYY-MM-DD)` section to the original `review.md` until the review converges on `APPROVED`.

## Git Worktree Policy

Implementation proceeds on a standard feature branch (`feat/<slug>`) while only one task is active. Worktrees add friction and cold Go/npm caches, so a sibling worktree is created only under these **4 triggers** (the same rule `sdlc-implement` and `AGENTS.md` apply):

1. **Parallel execution:** multiple agents or independent workstreams edit the same repository concurrently.
2. **Active baseline comparison:** side-by-side A/B benchmarking or regression diagnosis against `main` (results in `.work/tmp/bench/`).
3. **Urgent hotfix or review with a dirty tree:** switching branches without disturbing work in progress.
4. **Clean isolated verification:** building or auditing on a clean checkout without touching local state (for example, `sdlc-review` running `make ci-fast` in a detached worktree).

**Path rule:** by instruction in `sdlc-implement`, `sdlc-review`, and `AGENTS.md`, every worktree lives in a sibling directory outside the repository (`../.worktrees/<repo>/<slug>`), never inside the repository root. A nested checkout pollutes `git status`, and path-walking tools such as `golangci-lint fmt` and code search can traverse a duplicate copy of the codebase. Remove each worktree with `git worktree remove` when its work is done.

## State Zones and Artifact Policy

Mixing external research, disposable agent outputs, per-change history, and permanent documentation causes four predictable failures:

1. **Putting living docs in `specs/`:** forces newcomers to read dozens of dated initiative folders just to reconstruct how the system behaves today.
2. **Putting one-off plans and checklists in `docs/`:** clutters the reference portal with expired milestones and superseded decisions.
3. **Committing external references or binary media in `specs/`:** permanently bloats Git history, introduces third-party licenses, and confuses linters and code search.
4. **Sprawling ephemeral dotdirs at root and logs in `/tmp`:** maintaining separate `.refs/`, `.tmp/`, `.notes/`, and `.artifacts/` roots clutters `ls -la`, duplicates `.gitignore` lines, and multiplies audit rules, while shared `/tmp/ci-fast.log` paths collide across parallel agents or worktrees and root-level `coverage.txt` files accumulate megabytes of forgotten artifacts.

`faber` therefore replaces those root dotdirs and shared `/tmp` log paths with one gitignored root for local working state, `.work/`, which is created on demand and never scaffolded ([ADR 0005](/adr/0005-ephemeral-zones-artifacts-and-agentic-testing.md)). The diagram shows where each kind of artifact lives: solid arrows are the distillation path, and dotted arrows are optional or CI-only flows.

```mermaid
flowchart TB
  subgraph SG_LOCAL[".work/ (gitignored)"]
    REFS[".work/refs/<br/>External reference cache<br/>Preserved by make clean"]
    TMP[".work/tmp/<br/>Logs, bench, coverage, previews<br/>Wiped by make clean"]
  end

  SPECS["specs/{YYYY-MM}/{DD}-{slug}/<br/>Versioned point-in-time record<br/>Text only"]
  DOCS["docs/, docs/adr/, docs/assets/<br/>Versioned living truth<br/>Checked by TestDocsSidebar"]
  CI["GitHub Actions run<br/>Step summary and coverage<br/>artifact kept 7 days"]

  REFS -.->|"sdlc-research"| SPECS
  SPECS -->|"sdlc-docs distills"| DOCS
  TMP -.->|"uploaded in CI"| CI

  classDef domain fill:#047857,stroke:#34d399,color:#f8fafc,stroke-width:1.5px
  classDef neutral fill:#334155,stroke:#94a3b8,color:#f8fafc,stroke-width:1.5px

  class SPECS,DOCS domain
  class REFS,TMP,CI neutral
```

*Knowledge flows one way, from `.work/` to `specs/` to `docs/`. ADR 0005 records that code and `docs/` must not depend on `specs/` or `.work/`; `AGENTS.md` instructs this for `specs/` and `.work/tmp/previews/`, and `sdlc-docs` for `specs/`. Legend: slate boxes are not versioned, and green boxes are versioned in Git.*

### Artifact Policy by Zone

ADR 0005's three artifact buckets are local disposable (`.work/tmp/`), CI ephemeral (GitHub Actions), and durable visual (`docs/assets/<topic>/`); the table places them alongside the preserved `.work/refs/` cache and the versioned `specs/` zone.

| Zone | Lifecycle | What belongs here | Mechanism |
|---|---|---|---|
| **`.work/refs/`** (local) | Gitignored under `.work/`, **preserved** by `make clean` | Shallow clones, RFCs, and external reference code for `sdlc-research` | Single `work-gitignored` rule in `faber check` |
| **`.work/tmp/`** (disposable local) | Gitignored under `.work/`, **only subdirectory wiped** by `make clean` | `.work/tmp/logs/ci-fast.log`, `.work/tmp/bench/`, `.work/tmp/test-results/`, `.work/tmp/coverage.out`, `.work/tmp/coverage.html`, `.work/tmp/previews/`, `.work/tmp/screenshots/`, `.work/tmp/challenge/<slug>/` | `work-gitignored` + `ephemeral-artifacts-in-work` rules in `faber check` + `make clean` (`rm -rf .work/tmp`) |
| **GitHub Actions CI** (ephemeral) | Coverage artifact expires after **7 days** | Coverage summary in `$GITHUB_STEP_SUMMARY` + `.work/tmp/coverage.out` uploaded via `actions/upload-artifact@v7` | `contents: read` permission in `ci.yml`, so the job token cannot push |
| **`specs/`** (versioned) | Point-in-time PR history, **text-only** | `spec.md`, `research.md`, `plan.md`, `review.md` | `specs-no-binaries` rule in `faber check` fails on binary media and HTML previews ([Audit Rules and Makefile](/reference/audit-and-makefile.md#base-invariants-15-rules) lists the extensions) |
| **`docs/` and `docs/assets/`** (versioned) | Permanent living truth | Mermaid diagrams (text-first) and durable visuals in `docs/assets/<topic>/` referenced by `docs/` pages | `TestDocsSidebar` (`make docs-check`) + local preview via `make docs-serve` |

Keeping code and `docs/` independent of `specs/` lets a team archive dated `specs/{YYYY-MM}/` folders without breaking either.

## Language Governance Across Projects

The [managed harness files](/reference/manifest.md#managed-files) stay single-source English, so every repository shares one SHA-256 baseline per file, while each repository writes its documentation and specifications in its own language (see [ADR 0006](/adr/0006-english-core-and-project-locales.md)):

- **Code, identifiers, comments, CLI messages, `Makefile`, commits, and the 8 canonical `sdlc-*` skills** stay in English (`en`).
- **Project living docs (`docs/`) and specifications (`specs/`)** declare explicit BCP-47 language tags such as `pt-BR` in `.faber.json` (`project.docs_lang` and `project.specs_lang`, both defaulting to `"en"`) and in `AGENTS.md` (`Language & Conventions`).
- Every canonical skill reads `AGENTS.md` and `.faber.json` so AI agents author `specs/` in `specs_lang` and `docs/` in `docs_lang` without duplicating skill files per language.

The flags that set these locales, and their precedence, are in [CLI Commands: Locale Precedence](/reference/cli.md#locale-precedence).

## Agentic Verification Pyramid

In the era of AI agents, making a high line-coverage floor (`90%+`) the primary quality gate triggers **Goodhart's Law**: once the metric becomes the target, agents manufacture "test theater" (getter-only tests, mock mirrors, and assertion-free calls) that turn coverage green while contract, concurrency, and boundary regressions slip through. Conversely, removing the coverage floor completely allows entire packages to go untested.

`faber` addresses this tension by pairing a **modest sanity floor** (`COVERAGE_MIN ?= 65` in generated templates; `COVERAGE_MIN ?= 75` in `faber` itself) with five high-signal layers. [ADR 0005](/adr/0005-ephemeral-zones-artifacts-and-agentic-testing.md) records the decision, and each layer below states where it runs:

1. **Mechanical invariants and negative proofs:** `depguard`, `TestDocsSidebar`, `TestSkillsCanonicalSync`, `work-gitignored`, `ephemeral-artifacts-in-work`, `specs-no-binaries`, `os.OpenRoot` symlink confinement, and all-or-nothing conflict handling in `faber init`. A planted-violation proof backs `depguard`: `TestGoldenDepguardBlocksSQLiteLeak` adds a `database/sql` import to `internal/domain` in a SQLite scaffold and asserts that `depguard` rejects it. `depguard` runs in `make lint` and the tests in `make test`, and `make ci-fast` runs both (the tests through `test-coverage`); the three audit rules run only where `faber check` runs (`make self-check` in `faber`, an opt-in CI step in generated repositories).
2. **Contracts and behavioral tests (`AC-*` acceptance criteria):** each acceptance criterion maps to black-box tests over real boundaries (`t.TempDir()`, `httptest`, SQLite `:memory:`) that verify observable contracts such as exit codes `0`/`1`/`64` and `--json` envelopes. They run with `-race -shuffle=on` in every `make test` and `make ci-fast`; focused runs during development go through `scripts/go-test-nonempty.sh`.
3. **Hardened Golden E2E Matrix:** `TestGoldenGeneratedProjectsCompileTestAndLint` scaffolds 9 capability profiles and requires each to pass the `faber check` audit, `gofmt`, `go vet`, `go test -race`, and `golangci-lint` (failing explicitly, never skipping silently, if `golangci-lint` is missing when `CI=true`). It exercises the Go side only; template render tests assert that `--web` projects wire `test-web` and `build-web` into `make ci-fast`. It runs only in `faber`, inside `make test` and `make ci-fast`, and `make test-short` skips it.
4. **Native Go fuzzing (`Fuzz*`):** zero extra dependencies, exercising parsers and untrusted inputs (`FuzzCleanRel`, `FuzzParse`, `FuzzValidate`, `FuzzNormalizeArgs`, `FuzzParseGolangciVersion`, `FuzzParseMakefileCoverage`). Seed corpora run deterministically in every unfiltered `go test` run, including `make test` and `make test-short`, and active fuzzing runs on demand via `make fuzz` (`FUZZ_TIME ?= 15s`). No CI job runs `make fuzz`.
5. **Anti-Test-Theater rule:** `sdlc-implement` prohibits padding coverage with synthetic tests, and `sdlc-review` Axis 5 classifies assertion-free tests, getter-only tests, and mock-mirror tests as `MAJOR`. It is applied at review time by the agent running `sdlc-review`; no code enforces it.

> **Faber vs. generated repositories:** `TestSkillsCanonicalSync`, `TestDocsReferences`, the Hardened Golden E2E Matrix and its `depguard` negative proof, the 6 named `Fuzz*` targets above, and `COVERAGE_MIN ?= 75` belong to `faber`'s own repository; [Faber CLI Internals: How Faber Verifies Itself](/architecture/overview.md#how-faber-verifies-itself) maps them to its CI gates. Generated applications start with `COVERAGE_MIN ?= 65`, `depguard` rules, `TestDocsSidebar`, per-layer starter tests, and a wired `make fuzz` target ready for team-authored `Fuzz*` functions; both exclude `/cmd/` from coverage. See [Generated App Blueprint: Generated Testing Baseline](/guide/project-blueprint.md#generated-testing-baseline).

---

Next: [CLI Commands](/reference/cli.md)
