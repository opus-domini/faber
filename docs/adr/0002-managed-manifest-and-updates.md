# ADR 0002: `.faber.json` Manifest & Safe Evolution (`faber update`)

- **Status:** Accepted (extended by [ADR 0003](/adr/0003-brownfield-init.md) for dedicated brownfield adoption via `faber init` and [ADR 0006](/adr/0006-english-core-and-project-locales.md) for explicit `docs_lang`/`specs_lang` fields)
- **Date:** 2026-12-06

## 1. Context

Repositories created or adopted by `faber` must evolve as SDLC skills, guard scripts, and documentation contracts improve. Without metadata persisted in the repository, two opposite failure modes arise:

1. **Blind overwrites:** destroy legitimate local customizations made by the team.
2. **Abandoned upgrades:** without drift visibility or conflict detection, teams avoid upgrading and repositories diverge quickly.

In addition, `faber check` must know which capabilities a project declared (`storage:{sqlite,postgres,mysql,mariadb}`, `web`, `omarchy`) in order to audit capability-specific invariants without relying on fragile heuristics.

## 2. Decision

Adopt a versioned `.faber.json` manifest at each repository root combining:

- `schema_version`, `faber_version`, `project` (`name`, `module`, `author`, `docs_lang`, `specs_lang`, `capabilities`), and `managed_files` (map of paths to `sha256:` digests); Go version stays exclusively in `go.mod` and `mise.toml` (audited directly for parity by `faber check`) to avoid duplicate drift;
- deterministic JSON serialization with zero volatile timestamps (pure stdlib, zero new dependencies, and zero spurious diffs on idempotent runs);
- strict ownership boundary: `faber update` (alias `sync`) manages strictly the **9 canonical harness files** (6 `sdlc-*` skills, `specs/README.md`, `scripts/go-test-nonempty.sh`, `internal/contract/docs_test.go`), never touching business code (`cmd/`, `internal/domain/`, `internal/api/`, `Makefile`, `.golangci.yml`, `.gitignore`);
- two-phase 3-way SHA-256 conflict detection (complete preflight before any write) with `os.OpenRoot` confinement, ancestor/leaf symlink rejection, and atomic writes via `internal/safefs`: files matching the `.faber.json` baseline upgrade automatically, while locally modified files are preserved as `conflict` (exit code `1`), requiring explicit `--force` to overwrite;
- contextual auditing in `faber check`, verifying `.faber.json` integrity, reporting available harness upgrades, and applying rules tailored to declared capabilities.

## 3. Alternatives Considered

- **Blind overwrite without a manifest:** simple, yet destroys local team edits and prevents versioned evolution via `schema_version`.
- **Automatic 3-way merge across the whole repository (Copier/Cruft-style over Go code):** produces frequent conflicts across business code (`cmd/`, `internal/api/`, `Makefile`) and causes teams to abandon updates.
- **TOML format (`.faber.toml`):** would require an external TOML parser in `go.mod`, expanding the dependency surface and adding friction for agents and tooling that consume JSON natively.

## 4. Consequences

- **Positive:** safe multi-repository evolution without overwriting local customizations; capability-aware CI auditing; zero additional external dependencies.
- **Trade-offs:** `faber update` requires `.faber.json` to be committed in the repository; existing brownfield repositories go through dedicated adoption first via `faber init` ([ADR 0003](/adr/0003-brownfield-init.md)).

---

Back to [ADR Index](/adr/) | Related: [faber update](/reference/cli.md#faber-update), [ADR 0003](/adr/0003-brownfield-init.md)
