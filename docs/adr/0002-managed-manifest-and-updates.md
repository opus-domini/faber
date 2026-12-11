# ADR 0002: `.faber.json` Manifest and Safe Evolution (`faber update`)

- **Status:** Accepted (extended by [ADR 0003](0003-brownfield-init.md) for dedicated brownfield adoption via `faber init` and [ADR 0006](0006-english-core-and-project-locales.md) for explicit `docs_lang`/`specs_lang` fields; amended 2026-12-07: the managed harness grew from 9 to 13 files when the optional `sdlc-preview` skill, with its `assets/preview-shell.html` and `scripts/check-preview.sh`, and the optional `sdlc-challenge` skill were added; the ownership boundary is unchanged). Amended 2026-12-11 by [ADR 0007](0007-ownership-and-evidence.md). Conflicts now stop the batch and upgrades enforce version ordering.
- **Date:** 2026-12-06

## 1. Context

Repositories created or adopted by `faber` must evolve as SDLC skills, guard scripts, and documentation contracts improve. Without metadata persisted in the repository, two opposite failure modes arise:

1. **Blind overwrites:** destroy legitimate local customizations made by the team.
2. **Abandoned upgrades:** without drift visibility or conflict detection, teams avoid upgrading and repositories diverge quickly.

In addition, `faber check` must know which capabilities a project declared (`storage:{sqlite,postgres,mysql,mariadb}`, `web`, `omarchy`) in order to audit capability-specific invariants without relying on fragile heuristics.

## 2. Decision

Adopt a versioned `.faber.json` manifest at each repository root combining:

- `schema_version`, `faber_version`, `project` (`name`, `module`, `author`, `docs_lang`, `specs_lang`, `capabilities`), and `managed_files` (map of paths to `sha256:` digests); the Go version is not stored in `.faber.json`, to avoid another copy that can drift: it lives in `go.mod` and `mise.toml` (kept aligned by the `mise-toml` rule in `faber check`), and the `Makefile` repeats it in `GOTOOLCHAIN`, which no `faber check` rule audits;
- deterministic JSON serialization using only the standard library (fixed field order, sorted map keys, no timestamps), so re-running `faber update` with the same binary leaves `.faber.json` byte-identical;
- strict ownership boundary: `faber update` (alias `sync`) manages strictly the **9 canonical harness files** (6 `sdlc-*` skills, `specs/README.md`, `scripts/go-test-nonempty.sh`, `internal/contract/docs_test.go`), never touching business code (`cmd/`, `internal/domain/`, `internal/api/`, `Makefile`, `.golangci.yml`, `.gitignore`);
- two-phase 3-way SHA-256 conflict detection (complete preflight before any write) with `os.OpenRoot` confinement, ancestor/leaf symlink rejection, and atomic writes via `internal/safefs`: files matching the `.faber.json` baseline upgrade automatically, while locally modified files are preserved as `conflict` (exit code `1`), requiring explicit `--force` to overwrite;
- contextual auditing in `faber check`, verifying `.faber.json` integrity, reporting available harness upgrades, and applying rules tailored to declared capabilities.

## 3. Alternatives Considered

- **Blind overwrite without a manifest:** simple, yet destroys local team edits and prevents versioned evolution via `schema_version`.
- **Automatic 3-way merge across the whole repository (Copier/Cruft-style over Go code):** produces frequent conflicts across business code (`cmd/`, `internal/api/`, `Makefile`) and causes teams to abandon updates.
- **TOML format (`.faber.toml`):** would require an external TOML parser in `go.mod`, expanding the dependency surface and adding friction for agents and tooling that consume JSON natively.

## 4. Consequences

- **Positive:** safe multi-repository evolution that reports local edits as conflicts instead of overwriting them; capability-aware CI auditing; zero additional external dependencies.
- **Trade-offs:**
  - `faber update` requires `.faber.json` at the repository root (commit it so every clone shares the same baselines); existing brownfield repositories go through dedicated adoption first via `faber init` ([ADR 0003](0003-brownfield-init.md)).
  - Managed files are effectively read-only for teams, even when a release leaves their canonical content unchanged. A local edit to a managed file is never overwritten without `--force`: `faber update` reports it as a `conflict` and exits `1`, and `faber check` fails `faber-manifest` until the file is reverted or replaced with `faber update --force`. Put team-specific guidance in `AGENTS.md` or in a skill outside the `sdlc-*` set ([Manifest (.faber.json): Editing Rules](/reference/manifest.md#editing-rules)).
  - A conflict does not abort the run: `faber update` still writes the non-conflicting files and records their digests, but keeps the previous `faber_version` until every managed file converges.

---

Back to [ADR Index](./) | Related: [CLI Commands: faber update](/reference/cli.md#faber-update), [Manifest (.faber.json)](/reference/manifest.md), [ADR 0003](0003-brownfield-init.md)
