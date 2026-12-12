# How we lead a change

The software development lifecycle (SDLC) is the sequence of decisions that takes a request into a reviewed change. Start by agreeing on the risk. Pick a track, then use only the skills that help the team make or verify a decision.

| Decision | Person responsible | Agent contribution | Evidence or stopping point |
|---|---|---|---|
| What should change? | Product or engineering owner | Investigate ambiguity and write acceptance criteria | Approve scope before planning a standard change |
| How should it work? | Technical owner | Compare designs and define milestones | Approve the design before implementation |
| Is it correct? | Reviewer | Challenge the diff and reproduce checks | Fix and re-evaluate material findings |
| May we ship it? | Authorized maintainer | Identify the tested revision and remaining risks | Separate authorization and a passing release gate |

Use the [session walkthrough](/overview/sessions.md) for concrete prompts and the [harness guide](/overview/harness.md) to connect these decisions to actual tools.

## Start with the decision

Use the [sample service](/getting-started/quickstart.md) to frame a review.

1. **Agree on the behavior.** For a failed storage ping, `GET /healthz` returns `503` and reports `degraded`. The response should avoid leaking connection details. Identify which clients depend on the contract.
2. **Assign ownership.** The domain builds the initial health snapshot. The HTTP handler calls the storage interface and maps a failed ping to the degraded response. The storage adapter implements the ping. [The starter architecture](/guide/project-blueprint.md) shows the relevant boundaries.
3. **Request a counterexample.** A successful response tells you little about an outage. Ask for a test that forces a failed ping and observes both status and body. A linter can check the package boundary separately.
4. **Choose the scope.** A small correction to an existing test warrants a focused change. An externally visible contract change deserves an explicit design review.

## Record evidence by phase

Here is a sample review record for that endpoint. Each row answers a different question. Use real revisions and results when applying it.

| Phase | Evidence to request | What remains open |
|---|---|---|
| Local implementation | Working diff, named test for the failed ping and `make ci-fast` result | CI on the proposed revision |
| Pull request | CI link and exact tested SHA | The release artifact |
| Release | Tag, source SHA and verified artifact | Installation in the target environment |
| Installation | Running version and response to a controlled request | Behavior under representative traffic |
| Observation | Time window, workload and observed outcomes | Conditions outside that window |

A code-only change can finish at local review. Leave later phases unclaimed unless the task includes them and you have the evidence. User authorization and repository policy govern commits, pushes and changes to running systems. Each step needs its own authority.

## Why Mechanical Guardrails Beat Prompts

Prompts and `AGENTS.md` establish intent, vocabulary, and priorities, but nothing fails when an agent ignores them. `faber` converts the highest-cost invariants into checks that exit non-zero on violation:

- **`depguard` (`golangci-lint` v2):** fails `make lint`, and therefore `make ci-fast`, on imports that cross layer boundaries. In a generated repository, for example, it rejects `internal/domain` importing `internal/api` or `internal/cli` and, with `--storage`, non-test code outside the storage adapter importing `database/sql` or the database driver. Agents see the exact error when they run `make ci-fast` locally and fix it before opening a PR, freeing human reviewers to focus on design and product trade-offs.
- **Named Go tests.** The [verification exercise](/guide/verification.md) shows how a package can pass when a filter runs no tests. `scripts/go-test-nonempty.sh` requires a top-level pass for the requested prefix. Pair it with a fresh, exact filter for each required test.
- **`TestDocsSidebar` (`internal/contract/docs_test.go`):** fails CI if a link in `docs/_sidebar.md` or in a sidebar-linked directory index (such as `docs/adr/README.md`) points to a missing page, or if any `.md` page under `docs/` (outside `docs/assets/`) is reachable from neither. It does not check links inside page bodies.
- **`work-gitignored`, `ephemeral-artifacts-in-work`, and `specs-no-binaries` (`faber check`):** `work-gitignored` fails unless the root `.gitignore` ignores `.work/` (plus any legacy `.refs/`/`.tmp/` folder present on disk in brownfield repos). It reads `.gitignore` only, so it cannot catch files already committed or force-added under `.work/`. `ephemeral-artifacts-in-work` fails when a root test or coverage output that `make clean` removes, such as `coverage.out` or `test-results/`, exists on disk. `specs-no-binaries` fails when binary media or HTML previews exist under `specs/`. `faber` runs all three inside `make ci-fast` via `make self-check`. Generated CI does not run `faber check`; to make these rules blocking there, add the pinned steps from [Quickstart: GitHub Actions CI Integration](/getting-started/quickstart.md#github-actions-ci-integration). [Audit Rules and Makefile](/reference/audit-and-makefile.md#base-invariants) lists every base invariant.
- **One way to run checks.** Pull requests and maintainers use `make ci-fast`. Mainline CI adds `make vuln`. Faber itself also exercises full generated builds and historical upgrades in a separate job. [Where each gate runs](/architecture/overview.md#where-each-gate-runs) lists the differences.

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
  S -.-> PV
  PV -.-> G1
  P -.-> PV2["Optional plan preview"]:::neutral -.-> G2
  REQ --> S --> G1 --> P --> G2 --> I --> V
  V -->|"approved"| D --> PR
  V -.->|"fix(review)"| I
  P -.-> CH -.-> G2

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

The two diamonds are human decisions. The optional paths help resolve uncertainty. The solid path ends in PR checks. A passing build has no authority to approve scope, design or publication.

Milestones in `plan.md` declare their `docs/` impact, and each acceptance criterion (`AC-*`) is cited by a validation tag such as `M01.VAL01 (AC-01)` that names the check proving it (instructed by `sdlc-plan`; no code checks it). `sdlc-implement` stops when the repository has no commit yet, so create the green baseline commit right after scaffolding ([Quickstart: Create a Project](/getting-started/quickstart.md#_2-create-a-project)). `sdlc-review` audits the diff on 6 axes and records an `AC Traceability` table in `review.md`; under Axis 5 it flags an unproven `AC-*` or test theater as `MAJOR`, and under Axis 6 it flags material documentation drift as `MAJOR`. After review, `sdlc-docs` distills the change into living docs and validates with `make docs-check` before the Pull Request.

## Post-Review Remediation Loop

This loop is the dotted `fix(review)` edge in the SDLC Flow diagram. It preserves the principle of least privilege without stalling fixes after review:

1. By instruction in its `SKILL.md`, `sdlc-review` reads code, docs, and `plan.md` and writes only `specs/{YYYY-MM}/{DD}-{slug}/review.md`.
2. If the review requests changes, `sdlc-implement` fixes the findings on the same branch, runs `make ci-fast` and records the outcome. Dedicated `fix(review)` commits require explicit authorization.
3. `sdlc-review` re-evaluates the updated diff and appends a `## Re-evaluation (YYYY-MM-DD)` section to the original `review.md` until the review converges on `APPROVED`.

## Continue in another session

Keep the decisions in the existing artifacts or a retrievable approval. [Resume the work](/overview/sessions.md#resume-without-guessing) against the current diff. Use [workspace and records](/reference/workspace.md) to choose where each item belongs. [Adversarial review](/overview/review.md) shows how to preserve the original tree while checking a build.

## Agentic Verification Pyramid

Coverage describes which statements ran. It cannot tell a reviewer whether a test asserted the right behavior. A test that calls the health handler without checking its status would still execute the handler.

`faber` addresses this tension by pairing a **modest sanity floor** (`COVERAGE_MIN ?= 65` in generated templates; `COVERAGE_MIN ?= 75` in `faber` itself) with five high-signal layers. [ADR 0005](/adr/0005-ephemeral-zones-artifacts-and-agentic-testing.md) records the decision, and each layer below states where it runs:

1. **Mechanical invariants and negative proofs:** `depguard`, `TestDocsSidebar`, `TestSkillsCanonicalSync`, `work-gitignored`, `ephemeral-artifacts-in-work`, `specs-no-binaries`, `os.OpenRoot` symlink confinement, and all-or-nothing conflict handling in `faber init` and `faber update`. A planted-violation proof backs `depguard`: `TestGoldenDepguardBlocksSQLiteLeak` adds a `database/sql` import to `internal/domain` in a SQLite scaffold and asserts that `depguard` rejects it. `depguard` runs in `make lint` and the tests in `make test`, and `make ci-fast` runs both (the tests through `test-coverage`); the three audit rules run only where `faber check` runs (`make self-check` in `faber`, an opt-in CI step in generated repositories).
2. **Contracts and behavioral tests (`AC-*` acceptance criteria):** each acceptance criterion maps to black-box tests over real boundaries (`t.TempDir()`, `httptest`, SQLite `:memory:`) that verify observable contracts such as exit codes `0`/`1`/`64` and `--json` envelopes. They run with `-race -shuffle=on` in every `make test` and `make ci-fast`; focused runs during development go through `scripts/go-test-nonempty.sh`.
3. **Hardened Golden E2E Matrix:** `TestGoldenGeneratedProjectsCompileTestAndLint` scaffolds 9 capability profiles and requires each to pass the `faber check` audit, `gofmt`, `go vet`, `go test -race`, and `golangci-lint` (failing explicitly, never skipping silently, if `golangci-lint` is missing when `CI=true`). It exercises the Go side. Separately, `make test-generated` runs a real frontend install, test and build as part of a complete starter build. It runs only in `faber`, inside `make test` and `make ci-fast`, and `make test-short` skips it.
4. **Native Go fuzzing (`Fuzz*`):** zero extra dependencies, exercising parsers and untrusted inputs (`FuzzCleanRel`, `FuzzParse`, `FuzzValidate`, `FuzzNormalizeArgs`, `FuzzParseGolangciVersion`). Seed corpora run deterministically in every unfiltered `go test` run, including `make test` and `make test-short`, and active fuzzing runs on demand via `make fuzz` (`FUZZ_TIME ?= 15s`). No CI job runs `make fuzz`.
5. **Anti-Test-Theater rule:** `sdlc-implement` prohibits padding coverage with synthetic tests, and `sdlc-review` Axis 5 classifies assertion-free tests, getter-only tests, and mock-mirror tests as `MAJOR`. It is applied at review time by the agent running `sdlc-review`; no code enforces it.

> **Faber vs. generated repositories:** `TestSkillsCanonicalSync`, `TestDocsReferences`, the Hardened Golden E2E Matrix and its `depguard` negative proof, the named `Fuzz*` targets above, and `COVERAGE_MIN ?= 75` belong to `faber`'s own repository; [Faber CLI Internals: How Faber Verifies Itself](/architecture/overview.md#how-faber-verifies-itself) maps them to its CI gates. Generated applications start with `COVERAGE_MIN ?= 65`, `depguard` rules, `TestDocsSidebar`, per-layer starter tests, and a wired `make fuzz` target ready for team-authored `Fuzz*` functions; both exclude `/cmd/` from coverage. See [Generated App Blueprint: Generated Testing Baseline](/guide/project-blueprint.md#generated-testing-baseline).

---

Continue with [Working with AI agents](/overview/sessions.md).
