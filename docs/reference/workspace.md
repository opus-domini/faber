# Workspace and records

Keep temporary runs local, the history of a decision in the initiative and the current contract in the documentation. [Working across sessions](/overview/sessions.md) explains how to resume with these records.

## Git Worktree Policy

Implementation proceeds on a standard feature branch (`feat/<slug>`) while only one task is active. Worktrees add friction and cold Go/npm caches, so a sibling worktree is created only under these **4 triggers** (the same rule `sdlc-implement` and `AGENTS.md` apply):

1. **Parallel execution:** multiple agents or independent workstreams edit the same repository concurrently.
2. **Active baseline comparison:** side-by-side A/B benchmarking or regression diagnosis against the default branch (results in `.work/tmp/bench/`).
3. **Urgent hotfix or review with a dirty tree:** switching branches without disturbing work in progress.
4. **Clean isolated verification:** building or auditing on a clean checkout without touching local state (for example, `sdlc-review` running `make ci-fast` in a detached worktree).

**Path rule:** by instruction in `sdlc-implement`, `sdlc-review`, and `AGENTS.md`, every worktree lives in a sibling directory outside the repository (`../.worktrees/<repo>/<slug>`), never inside the repository root. A nested checkout pollutes `git status`, and path-walking tools such as `golangci-lint fmt` and code search can traverse a duplicate copy of the codebase. Remove each worktree with `git worktree remove` when its work is done.

## State Zones and Artifact Policy

Mixing external research, disposable agent outputs, per-change history, and permanent documentation causes four predictable failures:

1. **Putting living docs in `specs/`:** forces newcomers to read dozens of dated initiative folders just to reconstruct how the system behaves today.
2. **Putting one-off plans and checklists in `docs/`:** clutters the reference portal with expired milestones and superseded decisions.
3. **Committing external references or binary media in `specs/`:** permanently bloats Git history, introduces third-party licenses, and confuses linters and code search.
4. **Sprawling ephemeral dotdirs at root and logs in `/tmp`:** maintaining separate `.refs/`, `.tmp/`, `.notes/`, and `.artifacts/` roots clutters `ls -la`, duplicates `.gitignore` lines, and multiplies audit rules, while shared `/tmp/ci-fast.log` paths collide across parallel agents or worktrees and root-level `coverage.txt` files accumulate megabytes of forgotten artifacts.

Faber keeps local material under the gitignored `.work/` directory, created on demand ([ADR 0005](/adr/0005-ephemeral-zones-artifacts-and-agentic-testing.md)). Follow the references and the disposable outputs separately.

```mermaid
flowchart TB
  accTitle: What survives make clean?
  accDescr: Local references survive cleanup and can inform versioned records. Local temporary files are removed. CI uploads its own coverage report for seven days.
  W([".work/ · local only"]):::entry --> R("<b>.work/refs/</b><br/>Keep references"):::data
  W --> T("<b>.work/tmp/</b><br/>Delete outputs"):::data
  R -.->|Research| S("<b>specs/</b><br/>Change record"):::core
  S -->|Distill| D("<b>docs/</b><br/>Living guides"):::core
  T -.->|In CI| C("<b>Coverage</b><br/>7-day artifact"):::data
  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
  classDef data fill:#243448,stroke:#9baec7,color:#f8fafc,stroke-width:1.5px
```

The arrows trace how knowledge moves. A guide must stand on its own even if the reader has no access to the research or historical record. In CI, the runner uploads its own coverage profile. Nothing uploads your local scratch files.

### Artifact Policy by Zone

ADR 0005's three artifact buckets are local disposable (`.work/tmp/`), CI ephemeral (GitHub Actions), and durable visual (`docs/assets/<topic>/`); the table places them alongside the preserved `.work/refs/` cache and the versioned `specs/` zone.

| Zone | Lifecycle | What belongs here | Mechanism |
|---|---|---|---|
| **`.work/refs/`** (local) | Gitignored under `.work/`, **preserved** by `make clean` | Shallow clones, RFCs, and external reference code for `sdlc-research` | Single `work-gitignored` rule in `faber check` |
| **`.work/tmp/`** (disposable local) | Gitignored under `.work/`, **only subdirectory wiped** by `make clean` | `.work/tmp/logs/ci-fast.log`, `.work/tmp/bench/`, `.work/tmp/coverage.out`, `.work/tmp/coverage.html`, `.work/tmp/previews/`, `.work/tmp/screenshots/`, `.work/tmp/challenge/<slug>/` | `work-gitignored` rule in `faber check` + `make clean` (`rm -rf .work/tmp`); `ephemeral-artifacts-in-work` fails on stray root coverage/test outputs |
| **GitHub Actions CI** (ephemeral) | Coverage artifact expires after **7 days** | Coverage summary in `$GITHUB_STEP_SUMMARY` + `.work/tmp/coverage.out` uploaded via `actions/upload-artifact@v7` | `contents: read` permission in `ci.yml`, so the job token cannot push |
| **`specs/`** (versioned) | Point-in-time PR history, **text-only** | `spec.md`, `research.md`, `plan.md`, `review.md` | `specs-no-binaries` rule in `faber check` fails on binary media and HTML previews ([Audit Rules and Makefile](/reference/audit-and-makefile.md#base-invariants) lists the extensions) |
| **`docs/` and `docs/assets/`** (versioned) | Permanent living truth | Mermaid diagrams (text-first) and durable visuals in `docs/assets/<topic>/` referenced by `docs/` pages | `TestDocsSidebar` (`make docs-check`) + local preview via `make docs-serve` |

Keeping code and `docs/` independent of `specs/` lets a team archive dated `specs/{YYYY-MM}/` folders without breaking either.

## Language Governance Across Projects

The [managed harness files](/reference/manifest.md#managed-files) stay single-source English, so every repository shares one SHA-256 baseline per file, while each repository writes its documentation and specifications in its own language (see [ADR 0006](/adr/0006-english-core-and-project-locales.md)):

- **Code, identifiers, comments, CLI messages, `Makefile`, commits, and the 8 canonical `sdlc-*` skills** stay in English (`en`).
- **Project living docs (`docs/`) and specifications (`specs/`)** declare explicit BCP-47 language tags such as `pt-BR` in `.faber.json` (`project.docs_lang` and `project.specs_lang`, both defaulting to `"en"`) and in `AGENTS.md` (`Language & Conventions`).
- Every canonical skill reads `AGENTS.md` and `.faber.json` so AI agents author `specs/` in `specs_lang` and `docs/` in `docs_lang` without duplicating skill files per language.

The flags that set these locales, and their precedence, are in [CLI Commands: Locale Precedence](/reference/cli.md#locale-precedence).
