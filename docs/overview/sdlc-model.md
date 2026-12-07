# Pragmatic SDD and Harness Engineering

## Why This Model Exists

When AI agents author a large share of the codebase, typing speed is no longer the constraint. New failure modes appear both before and after the diff:

- **Ambiguous intent:** requirements remain trapped in ephemeral chat sessions, forcing Pull Request reviewers to reverse-engineer hundreds of lines of code to guess what was supposed to be built.
- **Accelerated architectural erosion:** rules expressed only in natural language (`AGENTS.md`) degrade across long contexts and iterative refactors. Agents follow probabilistic prose loosely, yet immediately fix deterministic compiler, linter, or test failures.
- **Doc drift and false-positive tests:** stale documentation erodes team trust, and unmatched test filters (`go test -run '^TestWithTypo$'`) exit with status `0` while executing zero tests.

## Why Pragmatic SDD

`faber`'s operating model synthesizes proven industry practices (Spec-Driven Development, brownfield-first adoption, BDD/EARS acceptance criteria, and Harness Engineering), deliberately positioned between two extremes that fail in practice:

| Approach | Typical failure mode | How `faber`'s Pragmatic SDD solves it |
|---|---|---|
| **Vibe coding (chat-only)** | Fast first PR; chaotic second month. Decisions vanish in chat, cross-layer coupling grows silently, and regressions slip past review. | Requires versioned specifications (`specs/`) before code on substantial changes and enforces boundaries mechanically via `depguard`, `go-test-nonempty.sh`, and `make ci-fast`. |
| **Heavy SDD / waterfall frameworks** | Rigid ceremony requiring multiple mandatory documents even for a 5-line bugfix. Engineers route around the process (compliance theater). | Applies **explicit proportionality** (`fast`, `standard`, and `architectural` tracks) and keeps only **2 human gates** where course-correction is cheapest: before planning and before coding. |

## SDLC Flow with Principle of Least Privilege

The 8 canonical skills (6 core lifecycle skills plus optional read-only `sdlc-preview` and `sdlc-challenge`) separate **read-only** phases from **controlled write** phases. This separation prevents two recurring agent errors: writing code prematurely during discovery and allowing a reviewer to silently patch issues instead of producing an auditable verdict.

```mermaid
%%{init: {'flowchart': {'nodeSpacing': 28, 'rankSpacing': 34, 'padding': 10}}}%%
flowchart TB
  subgraph SG_DISCOVERY["1. Discovery (Read-Only)"]
    REQ["Issue or Request"]
    R["Optional: sdlc-research<br/>research.md (.work/refs/)"]
    S["1. sdlc-specify<br/>spec.md"]
    G1{{"Human Gate #1: Scope"}}
    P["2. sdlc-plan<br/>plan.md (WBS)"]
    G2{{"Human Gate #2: Design"}}

    REQ --> S
    R -.->|"benchmarks"| S
    S --> G1 --> P --> G2
  end

  subgraph SG_DELIVERY["2. Delivery and Quality"]
    I["3. sdlc-implement<br/>Code, tests, plan.md"]
    D["sdlc-docs (when docs change)<br/>docs/, ADRs, README.md"]
    V["4. sdlc-review<br/>review.md only (6 axes)"]
    PR["Pull Request<br/>make ci-fast / ci-full"]

    I --> V
    V -.->|"fix(review): ..."| I
    I -.->|"doc changes"| D
    D -.->|"Axis 6 check"| V
    V -->|"APPROVED"| PR
    D -.->|"final sync"| PR
  end

  G2 -->|"Gate #2 approved"| I

  classDef neutral fill:#334155,stroke:#94a3b8,color:#f8fafc,stroke-width:1.5px
  classDef readonly fill:#0f766e,stroke:#2dd4bf,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#4338ca,stroke:#818cf8,color:#f8fafc,stroke-width:1.5px
  classDef gate fill:#b45309,stroke:#fbbf24,color:#fefce8,stroke-width:2px
  classDef domain fill:#047857,stroke:#34d399,color:#f8fafc,stroke-width:1.5px

  class REQ neutral
  class R,S,P,V readonly
  class G1,G2 gate
  class I,D core
  class PR domain
```

## State Zones and Artifact Policy

Mixing external research, disposable agent outputs, per-change history, and permanent documentation causes four predictable failures:

1. **Putting living docs in `specs/`:** forces newcomers to read dozens of dated initiative folders just to reconstruct how the system behaves today.
2. **Putting one-off plans and checklists in `docs/`:** clutters the reference portal with expired milestones and superseded decisions.
3. **Committing external references or binary media in `specs/`:** permanently bloats Git history, introduces third-party licenses, and confuses linters and code search.
4. **Sprawling ephemeral dotdirs at root and logs in `/tmp`:** maintaining separate `.refs/`, `.tmp/`, `.notes/`, and `.artifacts/` roots clutters `ls -la`, duplicates `.gitignore` lines, and multiplies audit rules, while shared `/tmp/ci-fast.log` paths collide across parallel agents or worktrees and root-level `coverage.txt` files accumulate megabytes of forgotten artifacts.

`faber` therefore consolidates all gitignored local state under **one root directory `.work/`** (created on demand, never pre-generated) with a unidirectional distillation flow into `specs/` and `docs/` (detailed in [ADR 0005](/adr/0005-ephemeral-zones-artifacts-and-agentic-testing.md)):

```mermaid
flowchart TB
  subgraph SG_LOCAL[".work/ (Gitignored)"]
    REFS[".work/refs/<br/>Read-only external cache<br/>Preserved by make clean"]
    TMP[".work/tmp/<br/>Logs, bench, coverage, previews<br/>Wiped by make clean"]
  end

  subgraph SG_GIT["Versioned Zones (Git)"]
    SPECS["specs/{YYYY-MM}/{DD}-{slug}/<br/>Point-in-time PR history<br/>Text-only, zero binaries"]
    DOCS["docs/, docs/adr/, docs/assets/<br/>Permanent living truth<br/>Docsify + TestDocsSidebar"]
  end

  CI["GitHub Actions CI<br/>$GITHUB_STEP_SUMMARY +<br/>upload-artifact (7 days)"]

  REFS -->|"sdlc-research<br/>comparisons"| SPECS
  SPECS -->|"sdlc-docs<br/>distills truth"| DOCS
  TMP -.->|"coverage.out<br/>in CI"| CI

  classDef neutral fill:#334155,stroke:#94a3b8,color:#f8fafc,stroke-width:1.5px
  classDef gate fill:#b45309,stroke:#fbbf24,color:#fefce8,stroke-width:2px
  classDef readonly fill:#0f766e,stroke:#2dd4bf,color:#f8fafc,stroke-width:1.5px
  classDef domain fill:#047857,stroke:#34d399,color:#f8fafc,stroke-width:1.5px
  classDef entry fill:#1d4ed8,stroke:#60a5fa,color:#f8fafc,stroke-width:1.5px

  class REFS neutral
  class TMP gate
  class SPECS readonly
  class DOCS domain
  class CI entry
```

### 3-Bucket Artifact Policy

| Bucket / Zone | Lifecycle | What belongs here | Mechanical guarantee |
|---|---|---|---|
| **`.work/refs/`** (local) | Gitignored under `.work/`, **preserved** by `make clean` | Shallow clones, RFCs, and external reference code for `sdlc-research` | Single `work-gitignored` rule in `faber check` |
| **`.work/tmp/`** (disposable local) | Gitignored under `.work/`, **only subdirectory wiped** by `make clean` | `.work/tmp/logs/ci-fast.log`, `.work/tmp/bench/`, `.work/tmp/coverage.out`, `.work/tmp/coverage.html`, `.work/tmp/previews/`, `.work/tmp/screenshots/` | `work-gitignored` rule in `faber check` + `make clean` (`rm -rf .work/tmp`) |
| **GitHub Actions CI** (ephemeral) | Automatic **7-day** retention | Coverage summary in `$GITHUB_STEP_SUMMARY` + `.work/tmp/coverage.out` uploaded via `actions/upload-artifact@v7` | Never committed back to the repository |
| **`specs/`** (versioned) | Point-in-time PR history, **text-only** | `spec.md`, `research.md`, `plan.md`, `review.md` | `specs-no-binaries` rule rejects `.png`/`.jpg`/`.jpeg`/`.gif`/`.webp`/`.webm`/`.mp4`/`.pdf`/`.html`/`.htm` |
| **`docs/` and `docs/assets/`** (versioned) | Permanent living truth | Mermaid diagrams (text-first) and durable visuals in `docs/assets/<topic>/` referenced by `docs/` pages | `TestDocsSidebar` (`make docs-check`) + local preview via `make docs-serve` |

Golden rule: **code, `README.md`, and `docs/` never depend on `specs/` or `.work/`**. Even if `specs/` is archived in the future, the codebase and living documentation remain 100% self-contained.

## Language Governance Across Projects

To keep canonical harness distribution deterministic across teams worldwide while letting each repository write documentation and specifications in its native language (see [ADR 0006](/adr/0006-english-core-and-project-locales.md)):

- **Code, identifiers, comments, CLI messages, `Makefile`, commits, and the 8 canonical `sdlc-*` skills** stay in English (`en`).
- **Project living docs (`docs/`) and specifications (`specs/`)** declare explicit BCP-47 locales in `.faber.json` (`project.docs_lang` and `project.specs_lang`, both defaulting to `"en"`) and in `AGENTS.md` (`Language & Conventions`).
- Every canonical skill reads `AGENTS.md` and `.faber.json` so AI agents author `specs/` in `specs_lang` and `docs/` in `docs_lang` without duplicating skill files per language.

## Git Worktree Policy

When the working tree is clean, implementation proceeds on a standard branch (`feat/<slug>`). Creating worktrees indiscriminately adds friction and cold Go/npm caches. `git worktree` is triggered only when one of **4 objective conditions** applies:

1. **Dirty working tree:** `git status --porcelain` reports uncommitted changes when starting a new initiative or review.
2. **Parallel work:** multiple features or multiple agents operate simultaneously on the same repository.
3. **High-risk refactor or comparative benchmark:** side-by-side comparison of behavior or benchmarks (`before` vs `after`) stored in `.work/tmp/bench/` against the base branch.
4. **Clean adversarial review:** `sdlc-review` needs to audit and test a diff in a clean detached checkout without interference from work-in-progress files in the main checkout.

**Mandatory path rule:** every worktree must live in a **sibling** directory outside the repository (`../.worktrees/<repo>/<slug>`), **never** inside the repository root (where `go test ./...`, `golangci-lint`, and search tools would traverse a duplicate copy of the codebase). Remove the worktree with `git worktree remove` once the branch is merged or closed.

## Post-Review Remediation Loop

To preserve the principle of least privilege without stalling fixes after review:

1. `sdlc-review` runs read-only against code, docs, and `plan.md`, writing **exclusively** `specs/{YYYY-MM}/{DD}-{slug}/review.md`.
2. When the verdict is `CHANGES_REQUESTED` or `BLOCKED`, `sdlc-implement` enters remediation mode: it fixes the `REV-*` findings, validates with `make ci-fast` (logging to `.work/tmp/logs/ci-fast.log`), and creates dedicated `fix(review): ...` commits without rewriting closed milestone history.
3. `sdlc-review` re-evaluates the updated diff and appends a `## Re-evaluation` section to the original `review.md` until the review converges on `APPROVED`.

## Agentic Verification Pyramid

In the era of AI agents, making a high line-coverage floor (`90%+`) the primary quality gate triggers **Goodhart's Law**: once the metric becomes the target, agents manufacture "test theater" (getter-only tests, mock mirrors, and assertion-free calls) that turn coverage green while contract, concurrency, and boundary regressions slip through. Conversely, removing the coverage floor completely allows entire packages to go untested.

`faber` solves this tension by pairing a **modest sanity floor** (`COVERAGE_MIN ?= 65` in generated templates; `COVERAGE_MIN ?= 75` in `faber` itself) with five high-signal deterministic layers:

```mermaid
flowchart TB
  subgraph SG_GOV["Exploration and Governance"]
    T5["5. Anti-Test-Theater<br/>65% / 75% floor + Review Axis 5"]
    T4["4. Native Fuzzing (Fuzz*)<br/>Zero-dep parsers + make fuzz"]
    T5 ~~~ T4
  end

  subgraph SG_BASE["Deterministic Foundation"]
    T3["3. Hardened Golden E2E Matrix<br/>Scaffolds + CI lint + --web"]
    T2["2. Contracts and AC Tests<br/>Real boundaries, -race, nonempty"]
    T1["1. Invariants and Negative Proofs<br/>depguard, Sidebar, work/specs, OpenRoot"]
    T3 ~~~ T2 ~~~ T1
  end

  T4 ~~~ T3

  classDef domain fill:#047857,stroke:#34d399,color:#f8fafc,stroke-width:1.5px
  classDef readonly fill:#0f766e,stroke:#2dd4bf,color:#f8fafc,stroke-width:1.5px
  classDef entry fill:#1d4ed8,stroke:#60a5fa,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#4338ca,stroke:#818cf8,color:#f8fafc,stroke-width:1.5px
  classDef gate fill:#b45309,stroke:#fbbf24,color:#fefce8,stroke-width:2px

  class T1 domain
  class T2 readonly
  class T3 entry
  class T4 core
  class T5 gate
```

1. **Mechanical invariants and negative proofs:** `depguard` + negative tests proving violations fail (such as SQLite driver leakage), `TestDocsSidebar`, `TestSkillsCanonicalSync`, `work-gitignored`, `specs-no-binaries`, `os.OpenRoot` symlink confinement, and all-or-nothing atomicity on conflict.
2. **Contracts and behavioral tests (`AC-*` / acceptance criteria):** every acceptance criterion maps to black-box tests over real boundaries (`t.TempDir()`, `httptest`, SQLite `:memory:`), executed with `-race -shuffle=on`, verifying exit codes `0`/`1`/`64`, `--json` envelopes, and focused runs via `scripts/go-test-nonempty.sh`.
3. **Hardened Golden E2E Matrix:** builds, vets, tests, and lints generated projects end to end (failing explicitly, never skipping silently, if `golangci-lint` is missing when `CI=true`); `--web` projects wire `test-web` and `build-web` directly into `make ci-fast`.
4. **Native Go fuzzing (`Fuzz*`):** zero extra dependencies, exercising parsers and untrusted inputs (`FuzzCleanRel`, `FuzzParse`, `FuzzValidate`, `FuzzNormalizeArgs`). Seed corpora run deterministically inside `make test`, active fuzzing runs on demand via `make fuzz` (`FUZZ_TIME ?= 15s`), and `make test-short` delivers rapid iteration in seconds.
5. **Anti-Test-Theater rule:** `sdlc-implement` prohibits padding coverage with synthetic tests, and `sdlc-review` Axis 5 classifies assertion-free tests, getter-only tests, and mock-mirror tests as `MAJOR`.

> **Faber vs. generated repositories:** `TestSkillsCanonicalSync`, the Hardened Golden E2E Matrix, the 4 named `Fuzz*` targets above, and `COVERAGE_MIN ?= 75` belong to `faber`'s own repository. Generated applications start with `COVERAGE_MIN ?= 65` (excluding `/cmd/`), per-layer starter tests, and a wired `make fuzz` target ready for team-authored `Fuzz*` functions; see [Generated Testing Baseline](/guide/project-blueprint.md#generated-testing-baseline).

## Why Mechanical Guardrails Beat Prompts

Prompts and `AGENTS.md` establish intent, vocabulary, and priorities, yet offer zero execution guarantee. `faber` converts the highest-cost invariants into automated checks that exit non-zero on violation:

- **`depguard` (`golangci-lint` v2):** mechanically blocks imports that cross layer boundaries (for example, domain packages importing HTTP/CLI, or code outside the storage adapter importing database drivers). Agents see the exact error in `make ci-fast` and fix it before opening a PR, freeing human reviewers to focus on design and product trade-offs.
- **`scripts/go-test-nonempty.sh`:** in Go, running `go test -run '^TestWithTypo$' ./...` prints only a warning (`no tests to run`) and exits with **code `0`**. Humans and agents routinely mistake that false positive for a green test run. This script inspects `go test -json` output and exits `1` if no `"Action":"run"` event matches the expected test prefix.
- **`TestDocsSidebar` (`internal/contract/docs_test.go`):** fails CI if `docs/_sidebar.md` contains a broken link or if any `.md` page under `docs/` is orphaned outside sidebar navigation, preventing silent doc rot.
- **`work-gitignored` and `specs-no-binaries` (`faber check`):** guarantee that all local state under `.work/` (plus any legacy `.refs/`/`.tmp/` folders present on disk in brownfield repos) stays out of version control and that binary media or HTML previews never inflate history under `specs/`.
- **Single interface (`make ci-fast` / `make ci-full`):** the exact command run locally by humans and agents runs in GitHub Actions (including `test-web` and `build-web` when `--web` is enabled), eliminating local-versus-CI drift.

## Proportionality Tracks

Not every task warrants the full lifecycle. Pick the right track explicitly up front:

| Track | When to use | Minimum workflow |
|---|---|---|
| **Fast** | Isolated bugfix, copy tweak, or low-risk configuration change | Clear issue or context -> branch + tests + `make ci-fast` -> PR |
| **Standard** | New feature, new endpoint/command, or substantial refactor | `sdlc-specify` -> `sdlc-plan` -> `sdlc-implement` -> `sdlc-review` -> `sdlc-docs` -> PR |
| **Architectural** | New storage engine, boundary change, external integration, or contract break | Standard track + `sdlc-research` (`.work/refs/`) + permanent ADR in `docs/adr/` |

---

Next: [CLI Commands](/reference/cli.md)
