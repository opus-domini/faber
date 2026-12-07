# Specification: `.faber.json` Manifest and Safe Evolution (`faber update`)

> Target: `specs/2026-12/06-manifest-and-update/spec.md`
> Track: `architectural`
> Status: `approved`

## 1. Summary and Problem

Repositories created with `faber` must evolve over time as SDLC skills, verification scripts, and contract tests improve. Without a persistent record of the `faber` version, chosen capabilities, and baseline state (checksums) of managed files, `faber sync` overwrites files blindly, fails to protect local team customizations, and prevents `faber check` from validating capability-specific rules.

This initiative introduces the versioned `.faber.json` manifest at the root of every generated project and evolves `sync` into `faber update` (keeping `sync` as an alias), adding safe 3-way SHA-256 conflict detection and context-aware auditing in `faber check`.

## 2. Current Context (Repository Evidence)

- `internal/templates/render.go`: renders 8 canonical files in `CanonicalHarnessFiles()` (6 `sdlc-*` skills, `specs/README.md`, `scripts/go-test-nonempty.sh`), without `.faber.json` or `internal/contract/docs_test.go` as a managed file.
- `internal/syncer/syncer.go`: overwrites any diverging canonical file without checking whether the team modified it locally.
- `internal/audit/checker.go`: runs 12 fixed checks without reading project capabilities (for example, it does not verify the `sqlite-adapter-boundary` rule even when the project uses SQLite).
- `internal/cli/sync.go`: exposes `faber sync` without `--force` support or conflict detection.

## 3. Goals

1. Automatically generate a deterministic `.faber.json` in every project created by `faber new`, recording `schema_version`, `faber_version`, project metadata/capabilities, and `managed_files` (SHA-256).
2. Promote `internal/contract/docs_test.go` into the set of 9 managed harness files (6 `sdlc-*` skills, `specs/README.md`, `scripts/go-test-nonempty.sh`, and `internal/contract/docs_test.go`), shared by `faber` itself.
3. Implement `faber update [path]` (with alias `sync`, `--dry-run`, `--force`, `--json`) using 3-way SHA-256 conflict detection confined with `os.OpenRoot`:
   - automatically updates managed files whose on-disk hash still matches the baseline recorded in `.faber.json`;
   - preserves local customizations by reporting `conflict` (never overwriting without `--force`);
   - safely adopts existing repositories without `.faber.json` (creating missing files and protecting locally diverging files until `--force`).
4. Make `faber check` aware of `.faber.json`, verifying manifest validity, pending updates, and capability-specific rules (such as `sqlite-adapter-boundary` for `storage:sqlite`, `internal/ui/embed.go` for `web`, and `packaging/omarchy/manifest.json` for `omarchy`).
5. Document the architectural decision in `docs/adr/0002-managed-manifest-and-updates.md` and adopt `.faber.json` in the `faber` repository itself.

## 4. Out of Scope (Non-Goals)

- Applying 3-way merges to business code (`cmd/`, `internal/domain/`, `internal/api/`, customized `Makefile`). Those files belong to the team after `faber new`.
- Downloading binaries or self-updating the `faber` executable over the network.
- Opening Pull Requests automatically across multiple repositories.

## 5. Functional Requirements

- **RF-01 (`.faber.json` manifest):** deterministic JSON structure (no volatile timestamps that create noisy diffs on idempotent runs), validated with `DisallowUnknownFields`, containing `schema_version` (`1`), `faber_version`, `project` (`name`, `module`, `author`, `go_version`, `capabilities`), and `managed_files` (`map[string]string` with `sha256:` prefix).
- **RF-02 (Generation during `faber new`):** every generated project includes `.faber.json` containing exact SHA-256 digests of the 9 managed files.
- **RF-03 (Safe updates via `faber update`):**
  - file missing on disk -> `created` (writes file and records hash);
  - file on disk matches canonical content and mode -> `unchanged`;
  - file on disk matches the baseline hash in `.faber.json` (untouched by the team) but differs from current canonical -> `updated` (writes canonical file and updates hash);
  - file on disk differs from both baseline hash and current canonical (customized by the team):
    - without `--force` -> `conflict` (leaves file untouched, preserves baseline hash, exits with code `1`);
    - with `--force` -> `updated` (overwrites with canonical file and updates baseline hash);
  - `--dry-run`: simulates all actions without writing managed files or `.faber.json`;
  - `schema_version` higher than supported by the binary -> clear error instructing to upgrade `faber`.
- **RF-04 (Brownfield adoption):** when `.faber.json` does not exist in the target repository, `faber update` infers `project` from `go.mod` and the directory, marks missing files as `created`, identical files as `unchanged`, and diverging files as `conflict` (overwriting only with `--force`), persisting `.faber.json` upon apply.
- **RF-05 (Context-aware `faber check`):** validates `.faber.json` (existence, schema, and managed file parity) and runs checks per declared capability (`storage:sqlite`, `web`, `omarchy`).
- **RF-06 (Compatibility alias):** `faber sync` continues to work as an alias of `faber update`.

## 6. Non-Functional Requirements and Invariants

- **RNF-01 (Zero new dependencies):** `.faber.json` serialization/parsing and SHA-256 use Go stdlib (`encoding/json`, `crypto/sha256`).
- **RNF-02 (`os.OpenRoot` confinement):** all reads and writes of `.faber.json` and managed files reject symlinks and cannot escape the repository root.
- **RNF-03 (`depguard` boundaries):** new package `internal/manifest` is a leaf package (importing at most `internal/spec` and `pkg/faber`); `internal/updater` never imports `internal/cli` or `cobra`.
- **RNF-04 (Coverage and contracts):** maintain coverage >= 80%, `0 issues` in `golangci-lint`, `TestSkillsCanonicalSync` covering all 9 managed files, and green `make ci-full`.

## 7. Acceptance Criteria (BDD)

### CA-01: Automatic update of a file untouched by the team
- **Given** a repository with `.faber.json` where `sdlc-plan/SKILL.md` holds an older version whose hash matches `.faber.json`
- **When** I run `faber update <dir>`
- **Then** the file is updated to the current canonical version (`updated`), the new SHA-256 is written to `.faber.json`, and exit code is `0`.

### CA-02: Protection of local customization (conflict) and `--force` override
- **Given** a repository with `.faber.json` where the team manually edited `sdlc-review/SKILL.md` (on-disk hash differs from `.faber.json`)
- **When** I run `faber update <dir>` without `--force`
- **Then** the local edit remains untouched, the report marks `conflict`, and exit code is `1`; running `faber update <dir> --force` updates the file to canonical, updates `.faber.json`, and exits with code `0`.

### CA-03: Brownfield repository adoption without `.faber.json`
- **Given** an existing Go repository without `.faber.json` (containing older diverging skills)
- **When** I run `faber update <dir> --dry-run` followed by `faber update <dir> --force`
- **Then** `--dry-run` leaves disk untouched and reports conflicts; `--force` updates the files, writes `.faber.json`, and makes `faber check <dir>` pass 100%.

### CA-04: Context-aware auditing by capability
- **Given** a project generated with `--storage sqlite` (recorded in `.faber.json`)
- **When** the `sqlite-adapter-boundary` rule is removed from `.golangci.yml` and I run `faber check <dir>`
- **Then** `faber check` fails specifically on the SQLite boundary check.

## 8. Expected Impacts

- New package `internal/manifest/`.
- Replacement of `internal/syncer/` with `internal/updater/` and updated `depguard` rules in `.golangci.yml`.
- Inclusion of `internal/contract/docs_test.go` in `CanonicalHarnessFiles()` and adoption of `.faber.json` in `faber` itself.
- `faber update` command (alias `sync`) in `internal/cli/update.go`.
- Updates to `docs/` (`ADR 0002`, `reference/cli.md`, `architecture/overview.md`, `getting-started/quickstart.md`, `README.md`, `AGENTS.md`).

## 9. Risks and Mitigations

- **Risk:** divergence between `faber`'s own `internal/contract/docs_test.go` and the managed template file.
  - **Mitigation:** keep `TestDocsSidebar` in `internal/contract/docs_test.go` (canonical) and `TestSkillsCanonicalSync` in `internal/contract/skills_sync_test.go`, enforced automatically by `TestSkillsCanonicalSync`.

## 10. Open Questions

No open questions. Scope settled prior to implementation.
