# SDLC Skills Catalog

A skill is a `SKILL.md` instruction file that an AI coding agent loads to run one lifecycle step, such as drafting a spec or reviewing a diff. Every repository created with `faber new` or adopted with `faber init` receives 8 canonical skills under `.agents/skills/`: 6 core lifecycle skills plus 2 optional read-only skills, `sdlc-preview` and `sdlc-challenge`. This page covers what each skill may write and produce, how locales apply, and how to load the skills in your agent.

The skills implement the [Operating Model](/overview/sdlc-model.md). At Human Gate #1 (Scope), a human approves `spec.md` before `sdlc-plan` runs; at Human Gate #2 (Design), a human approves `plan.md` before `sdlc-implement` runs. `fast`, `standard`, and `architectural` are the [proportionality tracks](/overview/sdlc-model.md#proportionality-tracks), and the Anti-Test-Theater rule is part of the [Agentic Verification Pyramid](/overview/sdlc-model.md#agentic-verification-pyramid).

## Write-Scope Boundaries

Applying the **principle of least privilege** to agent workflows targets two classic sources of rework:

1. **Premature coding during discovery:** when the specification or planning step can edit source code, agents frequently start coding before scope and design are aligned, creating expensive diffs to discard.
2. **Reviews that silently patch themselves:** when a reviewer edits code mid-audit, findings disappear without a trace and confirmation bias rises. A read-only review produces an auditable verdict (`review.md`) grounded in objective evidence.

Accordingly, 6 of the 8 skills are **read-only over code and docs**: 4 write one artifact each inside `specs/`, `sdlc-preview` writes only disposable files under `.work/tmp/`, and `sdlc-challenge` returns a Decision Block that is distilled into an existing `specs/` or `docs/adr/` slot. Only 2 skills write beyond their own artifact: `sdlc-implement` (code, tests, `plan.md` evidence, and any `docs/` update the approved plan assigns to a milestone) and `sdlc-docs` (`docs/`, `docs/adr/`, and `README.md`, never Go code).

The diagram maps each skill to the paths its `SKILL.md` lets it write: solid arrows are direct writes, and dotted arrows are writes that depend on a caller or on the plan.

```mermaid
%%{init: {'flowchart': {'nodeSpacing': 44, 'rankSpacing': 80, 'padding': 8, 'subGraphTitleMargin': {'top': 0, 'bottom': 4}}}}%%
flowchart LR
  subgraph SG_RO["Read-Only (Code and Docs)"]
    PREV["sdlc-preview (optional)"]
    SPEC["sdlc-specify"]
    RES["sdlc-research"]
    PLAN["sdlc-plan"]
    REV["sdlc-review"]
    CHAL["sdlc-challenge (optional)"]
  end

  subgraph SG_WR["Write Skills"]
    IMP["sdlc-implement"]
    DOCS["sdlc-docs"]
  end

  subgraph SG_TARGETS["Write Targets"]
    T_PREV[".work/tmp/previews/<br/>(disposable HTML)"]
    T_SPECS["specs/{YYYY-MM}/{DD}-{slug}/<br/>spec.md, research.md,<br/>plan.md, review.md"]
    T_CODE["Code and tests"]
    T_DOCS["docs/, docs/assets/,<br/>docs/adr/, README.md"]
  end

  PREV -->|"offline preview"| T_PREV
  SPEC -->|"spec.md"| T_SPECS
  RES -->|"research.md"| T_SPECS
  PLAN -->|"plan.md"| T_SPECS
  REV -->|"review.md"| T_SPECS
  CHAL -.->|"decision block"| T_SPECS
  IMP -->|"updates checkboxes"| T_SPECS
  IMP -->|"code, tests"| T_CODE
  IMP -.->|"planned docs tasks"| T_DOCS
  DOCS -->|"living docs"| T_DOCS

  classDef readonly fill:#0f766e,stroke:#2dd4bf,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#4338ca,stroke:#818cf8,color:#f8fafc,stroke-width:1.5px
  classDef domain fill:#047857,stroke:#34d399,color:#f8fafc,stroke-width:1.5px
  classDef neutral fill:#334155,stroke:#94a3b8,color:#f8fafc,stroke-width:1.5px

  class SPEC,RES,PLAN,REV,PREV,CHAL readonly
  class IMP,DOCS core
  class T_SPECS,T_CODE,T_DOCS domain
  class T_PREV neutral
```

*Outside gitignored `.work/` scratch, each skill writes only the paths drawn for it; these scopes are `SKILL.md` instructions, backed mechanically only by `specs-no-binaries` and `check-preview.sh`. `sdlc-challenge` edits no versioned file: the invoking skill or a human distills its Decision Block into `spec.md`, `research.md`, `plan.md`, or an ADR. Legend: teal = read-only skill, indigo = write skill, green = versioned target, slate = disposable target. Omitted: gitignored scratch under `.work/` (reference clones, gate logs, challenge notes, preview screenshots).*

> **Enforcement model:** these write scopes are instructions in each `SKILL.md`; `faber` does not sandbox agents or restrict file access. Two mechanical checks back the costliest rules. `faber check` fails the `specs-no-binaries` [base invariant](/reference/audit-and-makefile.md#base-invariants) when a file under `specs/` has a blocked media or HTML extension, such as `.png`, `.pdf`, or `.html`. Generated CI does not run `faber check`; to make the rule blocking, add the steps in [Quickstart: GitHub Actions CI Integration](/getting-started/quickstart.md#github-actions-ci-integration). `sdlc-preview` instructs the agent to run `check-preview.sh`, which rejects a preview outside `.work/tmp/previews/` or without the `non-authoritative` banner. It also rejects content that breaks offline `file://` viewing, such as external scripts or stylesheets, `type="module"`, or `fetch()` calls. For hard limits, pair the skills with your agent runtime's permission settings; see [Operating Model: Why Mechanical Guardrails Beat Prompts](/overview/sdlc-model.md#why-mechanical-guardrails-beat-prompts).

## Authority and evidence

[Resume a session](/overview/sessions.md#resume-without-guessing) with the human decisions for the actual spec and plan revision. Preserve valid authorization. Stop affected work on missing authority or material drift. [Inspect the build before review](/overview/review.md#preserve-the-evidence) to protect tracked output.

The user’s instructions come first, then repository policy, the approved plan and skill defaults. Approval to implement does not grant permission to commit, push, install or deploy. The plan names checks that the repository actually provides. Implementation and review record the revision or working diff, command and result. Evidence from a later phase stays pending until someone verifies it. See the [review example](/overview/sdlc-model.md#record-evidence-by-phase).

## Complete Catalog

Each row gives the write scope that the skill's `SKILL.md` instructs and the artifact the skill produces. Every `specs/` artifact lives in the feature folder `specs/{YYYY-MM}/{DD}-{slug}/`.

| Skill | Mode | Output Artifact |
|---|---|---|
| `sdlc-specify` | Read-only (code/docs) | `spec.md` |
| `sdlc-research` | Read-only (code/docs) | `research.md` |
| `sdlc-plan` | Read-only (code/docs) | `plan.md` |
| `sdlc-implement` | Write (branch or sibling worktree) | Code, tests, explicitly authorized local commits, `plan.md` evidence, and planned `docs/` updates |
| `sdlc-review` | Read-only (code/docs/plan) | `review.md` |
| `sdlc-docs` | Write (docs) | `docs/`, `docs/assets/`, `docs/adr/`, and `README.md` |
| `sdlc-preview` *(optional)* | Read-only (code/docs/specs) | `.work/tmp/previews/<slug>/<view>.html` |
| `sdlc-challenge` *(optional)* | Read-only (code/docs/specs) | Decision Block for an existing `specs/` or `docs/adr/` slot |

Purpose and guardrails:

- **`sdlc-specify`:** Aligns the problem statement, current context, scope, non-goals, requirements (`FR-*`/`NFR-*`), and proportionality track before technical design. Acceptance criteria (`AC-*`) use BDD `Given/When/Then` or EARS (Easy Approach to Requirements Syntax) form. Allows a compact 4-section format for smaller `standard`-track changes.
- **`sdlc-research`:** Compares external references stored under `.work/refs/` (always gitignored under `.work/` and preserved by `make clean`) against local code, avoiding cargo-culting incompatible designs.
- **`sdlc-plan`:** Locks architectural decisions and breaks delivery into milestones (a work breakdown structure with IDs such as `M01.TASK01`, `M01.VAL01`, and `M01.CLOSE01`). Each acceptance criterion (`AC-*`) is cited by at least one validation tag such as `M01.VAL01 (AC-01)` that names the check proving it. Each milestone has a single lean closeout gate that covers `make ci-fast` without redundant checklists and declares its impact on `docs/` and `docs/adr/`.
- **`sdlc-implement`:** Executes the plan milestone by milestone, including the `docs/` updates each milestone assigns, and records evidence in `plan.md`. Stops before branching when the repository has no baseline commit and asks the human to create it. Writes gate logs to `.work/tmp/logs/ci-fast.log` and other disposable output, such as scratch scripts and benchmarks, under `.work/tmp/`. Validates focused Go tests with `scripts/go-test-nonempty.sh` and other checks with the exact command the plan names, applies the Anti-Test-Theater rule, and uses a sibling `git worktree` (`../.worktrees/<repo>/<slug>`, never inside the repo root) only under the 4 triggers in [Operating Model: Git Worktree Policy](/reference/workspace.md#git-worktree-policy). Applies review fixes on the same branch. Both milestone and `fix(review): ...` commits require explicit authorization.
- **`sdlc-review`:** Writes **exclusively** `review.md` (never edits code, docs, or `plan.md`). Reviews tracked and new files. If a build can change tracked files or unrelated edits require isolation, the detached worktree must reproduce the scoped changes, including deletions, or the review records a verification gap. Audits across 6 axes classifying findings as `BLOCKER`, `MAJOR`, `MINOR`, or `SUGGESTION`, records an `AC Traceability` table mapping each `AC-*` to the check that proves it and its result, applies the Anti-Test-Theater rule on Axis 5 (flagging getter-only, mock-mirror, or assertion-free tests, and checks that do not prove the `AC-*` they claim, as `MAJOR`), and appends `## Re-evaluation` on follow-up passes.
- **`sdlc-docs`:** Distills permanent changes into Docsify (with zero dependency on `specs/` or `.work/tmp/previews/`), prefers text-first Mermaid diagrams, stores durable binary visuals strictly under `docs/assets/<topic>/` (never in `specs/`), validates with `make docs-check`, and supports local preview via `make docs-serve`. Never edits Go code.
- **`sdlc-preview`:** Ships `assets/preview-shell.html` and `scripts/check-preview.sh`. Builds a disposable, offline, single-file dark HTML view of `spec.md` or `plan.md` for humans to inspect before Gate #1 or Gate #2. The skill instructs the agent to run `check-preview.sh`, which checks path confinement, the `non-authoritative` banner, and offline-only HTML, then prints a clickable `file://` URL. It also requires Sync-Back (accepted decisions are written back into the Markdown) and forbids `sdlc-implement` from reading previews; `faber check` (`specs-no-binaries`) fails on `.html` under `specs/`. Writes preview copy in `specs_lang`.
- **`sdlc-challenge`:** Stress-tests a pre-implementation decision only when it justifies the overhead: at least one One-Way Door (a decision that is costly to reverse, such as a public CLI/API or persisted data/config schema break) or at least 2 high-tension signals. It skips `fast` fixes and reversible `standard` changes. It uses the strongest isolation the agent runtime offers: parallel isolated reviewers, else a fresh clean session, else a single-context pre-mortem that forbids role-played multi-persona debate. It never creates `debate.md` and returns its Decision Block in `specs_lang` (or `docs_lang` for ADRs) for the caller to distill.

## Language and Locale Contract

The 8 canonical skills stay single-source **English**, so every repository, whatever its locale, shares one SHA-256 baseline per skill file for `faber update` (see [ADR 0006](/adr/0006-english-core-and-project-locales.md)). Every canonical skill reads the target repository's `AGENTS.md` (`Language & Conventions`) and `.faber.json`:

- Write `specs/` artifacts (`spec.md`, `research.md`, `plan.md`, `review.md`) in `project.specs_lang` (default `"en"`), including the `plan.md` evidence that `sdlc-implement` records.
- Write living documentation (`docs/`, `docs/adr/`, `README.md`) in `project.docs_lang` (default `"en"`).
- Keep code, comments, CLI messages, `Makefile` targets, and commit messages in English (`en`).

[Manifest (.faber.json): Fields](/reference/manifest.md#fields) defines both fields, and [CLI Commands: Locale Precedence](/reference/cli.md#locale-precedence) lists the flags and environment variables that set them.

## Using Skills with Your Agent

Each skill is a directory in the open [Agent Skills](https://agentskills.io/specification) format: a `SKILL.md` file with `name` and `description` frontmatter, plus optional `assets/`, `references/`, or `scripts/` where a deterministic template or guard beats prompt prose. The `faber` binary writes the skills only to `.agents/skills/<name>/` and writes nothing to vendor-specific paths such as `.claude/`, `.gemini/`, or `CLAUDE.md`; the opt-in `make skills-link` helper described below runs only when you invoke it. `faber new` also writes a root `AGENTS.md` that points agents to `.agents/skills/`. In an adopted repository, `AGENTS.md` is team-owned, and `faber check` (`agents-md`) checks only that it exists.

Whether an agent loads these files depends on the agent, and vendors change discovery paths between releases, so confirm the paths in your agent's documentation. As of December 2026, the official documentation says:

- **`.agents/skills/` as a project skill location:** listed by [Codex](https://learn.chatgpt.com/docs/build-skills), [GitHub Copilot](https://docs.github.com/en/copilot/how-tos/copilot-on-github/customize-copilot/customize-cloud-agent/add-skills), [Gemini CLI](https://geminicli.com/docs/cli/skills/), [Antigravity](https://antigravity.google/docs/skills), and [OpenCode](https://opencode.ai/docs/skills/).
- **Claude Code:** loads project skills from `.claude/skills/<name>/SKILL.md`, and its documented skill locations do not include `.agents/skills/`. A skill folder there may be a symlink to a directory elsewhere ([Claude Code: Skills](https://code.claude.com/docs/en/skills)). From v2.1.277, it reads a root `AGENTS.md` by default when no `CLAUDE.md`, `.claude/CLAUDE.md`, or `CLAUDE.local.md` exists in the working directory or above it ([Claude Code: AGENTS.md](https://code.claude.com/docs/en/memory#agents-md)). In a repository created by `faber new`, run `make skills-link` to link each skill folder into `.claude/skills/`. Adopted repositories do not get that target, because `faber init` never writes `Makefile`; run the same loop from the repository root instead:

  ```bash
  mkdir -p .claude/skills
  for dir in .agents/skills/*/; do
    [ -d "$dir" ] || continue
    name=$(basename "$dir")
    if [ ! -e ".claude/skills/$name" ] && [ ! -L ".claude/skills/$name" ]; then
      ln -s "../../.agents/skills/$name" ".claude/skills/$name"
    fi
  done
  ```

  Existing entries in `.claude/skills/` (including your own skill directories) are preserved untouched. Run it again after `faber update` adds a skill or after you add one of your own. Commit the relative `.claude/skills/` symlinks if the team shares them in Git (as `faber` itself does), or ignore `.claude/skills/` in `.gitignore` or `.git/info/exclude` to keep them local. Keep the real files in `.agents/skills/`: `faber` refuses symlinked managed paths, so a symlink at `.agents/skills` or at a canonical skill folder fails `faber check` (`sdlc-skills`) and makes `faber update` exit `1`, whereas relative symlinks under `.claude/skills/` pass `faber check`.
- **Gemini CLI context file:** Gemini CLI loads `GEMINI.md` by default. To have it read `AGENTS.md` as well, set `context.fileName` in `.gemini/settings.json` ([Gemini CLI: GEMINI.md Files](https://geminicli.com/docs/cli/gemini-md/)):

  ```json
  {
    "context": { "fileName": ["AGENTS.md", "GEMINI.md"] }
  }
  ```

Example prompt: `"Use sdlc-specify to draft a specification for adding a --timeout flag to the HTTP server."`

## Coexisting with Legacy Skills

A brownfield repository may already have its own skills under `.agents/skills/`, such as `custom-analysis`, `custom-plan`, or domain-specific workflows. `faber` keeps them in place:

- `faber init` and `faber update` write only the [managed harness files](/reference/manifest.md#managed-files) and `.faber.json`, so they never delete or overwrite skills outside the canonical set of 8 `sdlc-*` skills.
- `faber init` lists the other skills in `.agents/skills/` under `legacy_skills` and names them in one `warnings` entry. The warning says that `faber` never manages them and asks you to remove only those that duplicate an `sdlc-*` skill. Keep the rest for team-specific behavior, as [Manifest (.faber.json): Editing Rules](/reference/manifest.md#editing-rules) recommends.
- `faber check` (`sdlc-skills`) validates only the 8 canonical skill names, so extra skills do not fail the audit.

## Safe Evolution Without Drift

Canonical skills are embedded in the `faber` binary, so a repository receives an improved skill only after you upgrade `faber` and run `faber update`. It replaces each managed file that still matches its `.faber.json` baseline hash with the new canonical content; whole files are replaced, never merged (see [CLI Commands: faber update](/reference/cli.md#faber-update)).

A local edit to a managed file is never overwritten without `--force`: `faber update` reports it as a `conflict` and exits `1`, and `faber check` fails `faber-manifest` until the file is reverted or replaced with `faber update --force`. Put team-specific guidance in `AGENTS.md` or in a skill outside the `sdlc-*` set ([Manifest (.faber.json): Editing Rules](/reference/manifest.md#editing-rules)).

To upgrade, follow [Evolving Generated Apps: Keeping the Harness Updated](/guide/evolving-apps.md#keeping-the-harness-updated).

---

Next: [Releasing and Verification](/reference/releasing.md)
