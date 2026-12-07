# ADR 0003: Dedicated Brownfield Adoption (`faber init`)

- **Status:** Accepted (extended by [ADR 0005](/adr/0005-ephemeral-zones-artifacts-and-agentic-testing.md) for `.work/` consolidation and `work-gitignored`, and by [ADR 0006](/adr/0006-english-core-and-project-locales.md) for locale flags)
- **Date:** 2026-12-06

## 1. Context

In the first version of the `.faber.json` manifest ([ADR 0002](/adr/0002-managed-manifest-and-updates.md)), adopting existing Go repositories was overloaded into `faber update`. Testing that model against real brownfield Go repositories exposed four concrete problems:

1. **Ambiguous intent:** running `faber update` in an unadopted directory must not silently create `.faber.json`, and re-initializing an already-adopted repository must not overwrite metadata without explicit confirmation (`--force`).
2. **Heterogeneous legacy layouts:** existing repositories do not always follow the exact scaffold layout (for instance, an Omarchy plugin may live at `internal/omarchy/plugin/manifest.json` rather than `packaging/omarchy/manifest.json`), requiring explicit capability and metadata overrides (`--omarchy`, `--storage`, `--author`, `--module`).
3. **Real brownfield edge cases:** existing brownfield Go repos often contain team-owned skills under `.agents/skills/` (such as `custom-analysis`, `custom-plan`), allowlist-style `.gitignore` files (`*` followed by `!` rules) that would silently hide `.faber.json`/`.agents/`/`specs/`, or no `docs/_sidebar.md` yet (causing `TestDocsSidebar` to fail `go test ./...` immediately after installation).
4. **Actionable residual checklist:** after installing the 9 managed harness files, a brownfield repository typically still needs team-controlled manual adjustments (such as `persist-credentials: false` in `ci.yml` or `depguard` in `.golangci.yml`). The command must report that structured checklist without failing a clean harness adoption.

## 2. Decision

Split the lifecycle explicitly into three mutating verbs and one read-only verb:

- **`faber new [name]`:** greenfield scaffolding for new projects.
- **`faber init [path]` (alias `adopt`):** dedicated brownfield adoption for existing Go repositories:
  - requires `go.mod` at the target root (prevents polluting non-Go directories);
  - refuses to re-initialize if `.faber.json` already exists without `--force` (exit code `1`, suggesting `faber update`); always fails if `.faber.json` is a symlink or directory;
  - operates strictly inside the **9-file managed harness boundary** with **all-or-nothing** semantics on conflict without `--force` (zero partial writes on disk and no partial `.faber.json`);
  - combines conservative repo inference (`manifest.InferFromRepo`) with tri-state override flags (`--cli`, `--api`, `--storage`, `--web`, `--daemon`, `--omarchy`, `--module`, `--author`, `--lang`, `--docs-lang`, `--specs-lang`) and environment precedence (`$FABER_AUTHOR`, `$FABER_LANG`, `$FABER_DOCS_LANG`, `$FABER_SPECS_LANG`);
  - preserves non-canonical skills in `.agents/skills/` and emits structured warnings (`legacy_skills`, plus `warnings` for allowlist `.gitignore` files and missing `docs/_sidebar.md`);
  - runs residual auditing (`audit.CheckResidual` on `--dry-run`, `audit.Check` after apply) to output a manual checklist with `hint` in both text and `--json`;
  - exits `0` when the harness converges without conflicts (even when `audit_passed: false` indicates manual follow-ups), `1` on conflict/precondition/I/O errors, and `64` on usage errors.
- **`faber update [path]` (alias `sync`):** requires an existing `.faber.json`, exiting `1` and directing users to run `faber init` when absent.
- **`faber check [path]`:** remains strictly read-only, suggesting `faber init` when `.faber.json` is absent, supporting allowlist `*` `.gitignore` patterns (now consolidated under `work-gitignored` per [ADR 0005](/adr/0005-ephemeral-zones-artifacts-and-agentic-testing.md)), and accepting both `packaging/omarchy/manifest.json` and `internal/omarchy/plugin/manifest.json` in `cap-omarchy-manifest`.

## 3. Alternatives Considered

- **Keeping implicit adoption inside `faber update`:** mixes two distinct intents (initial onboarding with capability overrides + residual report vs incremental baseline sync), making flags and error messages less predictable for humans and agents.
- **Auto-rewriting `.gitignore`, `.github/workflows/ci.yml`, `.golangci.yml`, and `Makefile` during `faber init`:** would require brittle YAML/Makefile rewriters, break the 9-file ownership boundary, and risk damaging mature CI pipelines.
- **Interactive wizard on `faber init`:** harms determinism in CI and AI agent workflows; explicit flags + `--dry-run` + `--json` serve both humans and automation cleanly.

## 4. Consequences

- **Positive:** crystal-clear lifecycle separation (`new` / `init` / `check` / `update`); safe, inspectable brownfield adoption with `--dry-run`; peaceful coexistence with legacy skills and allowlist `.gitignore` repos; zero new dependencies in `go.mod`.
- **Trade-offs:** adjustments outside the 9 managed files (CI, `.golangci.yml`, `.gitignore`, `docs/_sidebar.md`) remain team-controlled, guided by the residual checklist and subsequently verified by `faber check`.

---

Back to [ADR Index](/adr/) | Related: [faber init](/reference/cli.md#faber-init), [ADR 0002](/adr/0002-managed-manifest-and-updates.md)
