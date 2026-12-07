# SDLC Skills Catalog

Every repository created with `faber new` or adopted with `faber init` receives six canonical skills under `.agents/skills/`.

## Why Separate Read-Only Skills from Controlled Write Skills

Applying the **principle of least privilege** to agent workflows removes two classic sources of rework:

1. **Premature coding during discovery:** when the specification or planning step can edit source code, agents frequently start coding before scope and design are aligned, creating expensive diffs to discard.
2. **Reviews that silently patch themselves:** when a reviewer edits code mid-audit, findings disappear without a trace and confirmation bias rises. A strictly read-only review produces an auditable verdict (`review.md`) grounded in objective evidence.

Accordingly, 4 of the 6 skills are **read-only over code and docs** (writing only their own artifact inside `specs/`), and only 2 hold write permissions over strictly separated scopes:

```mermaid
flowchart TB
  subgraph SG_RO["Discovery & Audit (4 Skills: no code/docs edits)"]
    direction LR
    RES["sdlc-research<br/>research.md (.work/refs/)"]
    SPEC["sdlc-specify<br/>spec.md (compact option)"]
    PLAN["sdlc-plan<br/>plan.md (lean gate)"]
    REV["sdlc-review<br/>Writes only review.md<br/>6 axes + Anti-Test-Theater"]

    RES -.-> SPEC
    SPEC --> PLAN
    PLAN ~~~ REV
  end

  subgraph SG_WR["Scoped Write (2 Skills)"]
    direction LR
    IMP["sdlc-implement<br/>Branch/sibling worktree: code,<br/>tests, .work/tmp/, fix(review):"]
    DOCS["sdlc-docs<br/>Documentation: docs/, docs/assets/,<br/>docs/adr/, README.md"]

    IMP ~~~ DOCS
  end

  SG_RO <-->|"Human gates authorize writes / diff returns for review"| SG_WR

  classDef readonly fill:#0f766e,stroke:#2dd4bf,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#4338ca,stroke:#818cf8,color:#f8fafc,stroke-width:1.5px

  class RES,SPEC,PLAN,REV readonly
  class IMP,DOCS core
```

## Language & Locale Contract

The 6 canonical skills stay single-source **English** across every repository so `faber update` maintains a single deterministic SHA-256 baseline with zero N-language drift (see [ADR 0006](/adr/0006-english-core-and-project-locales.md)). Each authoring skill (`sdlc-specify`, `sdlc-research`, `sdlc-plan`, `sdlc-review`, and `sdlc-docs`) reads the target repository's `AGENTS.md` (`Language & Conventions`) and `.faber.json`:

- Write `specs/` artifacts (`spec.md`, `research.md`, `plan.md`, `review.md`) in `project.specs_lang` (default `"en"`).
- Write living documentation (`docs/`, `docs/adr/`, `README.md`) in `project.docs_lang` (default `"en"`).
- Keep code, comments, CLI messages, `Makefile` targets, and commit messages in English (`en`).

## Complete Catalog

| Skill | Mode | Output Artifact | Purpose & Guardrails |
|---|---|---|---|
| `sdlc-specify` | Read-only (code/docs) | `specs/{YYYY-MM}/{DD}-{slug}/spec.md` | Aligns problem statement, current context, scope, non-goals, requirements (`RF-*`/`RNF-*`), proportionality track, and BDD/EARS acceptance criteria before technical design. Allows a compact 4-section format for smaller `standard`-track changes. Authors in `specs_lang`. |
| `sdlc-research` | Read-only (code/docs) | `specs/{YYYY-MM}/{DD}-{slug}/research.md` | Compares external references stored under `.work/refs/` (always gitignored under `.work/` and preserved by `make clean`) against local code, avoiding cargo-culting incompatible designs. Authors in `specs_lang`. |
| `sdlc-plan` | Read-only (code/docs) | `specs/{YYYY-MM}/{DD}-{slug}/plan.md` | Locks architectural decisions and breaks delivery into WBS milestones (`M01.TAR01`, `VAL`, `FEC`) with a single lean closeout gate per milestone (covering `make ci-fast` without redundant checklists) and explicit impact on `docs/` and `docs/adr/`. Authors in `specs_lang`. |
| `sdlc-implement` | Write (branch or sibling worktree) | Code, tests, local commits, and updated `plan.md` | Executes milestone by milestone, writing gate logs to `.work/tmp/logs/ci-fast.log` and disposable scripts/benchmarks to `.work/tmp/bench/`. Validates focused tests with `scripts/go-test-nonempty.sh`, enforces **Anti-Test-Theater**, uses a sibling `git worktree` (`../.worktrees/<repo>/<slug>`, never inside the repo root) only under the 4 objective triggers, and handles post-review remediation via `fix(review): ...` commits. |
| `sdlc-review` | Read-only (code/docs/plan) | `specs/{YYYY-MM}/{DD}-{slug}/review.md` | Writes **exclusively** `review.md` (never edits code, docs, or `plan.md`). On dirty working trees, verifies the diff in a clean detached `git worktree`. Audits across 6 axes classifying findings as `BLOCKER`, `MAJOR`, `MINOR`, or `SUGGESTION`, enforces **Anti-Test-Theater** on Axis 5 (flagging getter-only, mock-mirror, or assertion-free tests as `MAJOR`), and appends `## Re-evaluation` on follow-up passes. Authors in `specs_lang`. |
| `sdlc-docs` | Write (docs) | `docs/`, `docs/assets/`, `docs/adr/`, and `README.md` | Distills permanent changes into Docsify (with zero dependency on `specs/`), prefers text-first Mermaid diagrams, stores durable binary visuals strictly under `docs/assets/<topic>/` (never in `specs/`), validates with `make docs-check`, and supports local preview via `make docs-serve`. Never edits Go code. Authors in `docs_lang`. |

## Coexistence with Legacy Skills (Brownfield Repositories)

Teams adopting `faber` in existing repositories often already maintain custom skills under `.agents/skills/` (such as `custom-analysis`, `custom-plan`, or domain-specific workflows).

- `faber init` **never deletes or overwrites skills outside the canonical set** of 6 `sdlc-*` skills.
- Non-canonical skills are detected and listed under `legacy_skills` (and `warnings`) so the team can deliberately keep them side by side or migrate gradually.

## Safe Evolution Without Drift

When a canonical skill improves in `faber`, adopted repositories receive the update with 3-way SHA-256 conflict detection via `.faber.json`, preserving any local customizations:

```bash
faber update <repo-path> --dry-run
faber update <repo-path>
```
