# Independent Review: `.faber.json` Manifest and Safe Evolution (`faber update`)

> Target: `specs/2026-12/06-manifest-and-update/review.md`
> References: `spec.md`, `plan.md`
> Audited range: `03621dc..effdf04` (`main..feat/manifest-and-update`)
> Initial verdict (`da1a2bc`): `BLOCKED`
> Final verdict (`effdf04`): `APPROVED`

## 1. Executive Summary

The `internal/manifest` package, the promotion of `internal/contract/docs_test.go` to the 9th managed file, and the replacement of `internal/syncer` with `internal/updater` keep `go.mod` free of new dependencies (`RNF-01`), `golangci-lint` at `0 issues`, and tests passing.

However, the adversarial audit uncovered **1 `BLOCKER`**, **4 `MAJOR`**, **3 `MINOR`**, and **1 `SUGGESTION`** requiring resolution prior to merge:

1. **`REV-001` (`BLOCKER`):** `updater.Update` bumps `faber_version` and writes `.faber.json` (including a partial manifest in brownfield mode) even when conflicts exist without `--force` (exit `1`), and writes files before validating all 9 targets.
2. **`REV-002` (`MAJOR`):** `manifest.Parse` accepts `.faber.json` missing required fields or containing invalid digests/keys; `WriteToRoot` truncates in place rather than writing atomically via rename.
3. **`REV-003` (`MAJOR`):** `audit.Check` reads managed files and capability checks outside `os.OpenRoot`; `updater.Update` does not reject symlinks on intermediate ancestor directories inside the root.
4. **`REV-004` (`MAJOR`):** `faber check` does not require all 9 canonical paths in `managed_files` nor verify on-disk drift against the `.faber.json` baseline.
5. **`REV-005` (`MAJOR`):** test gaps (`RF-02` without checking generated `.faber.json` digests, future `schema_version` in `updater_test.go`, `+x` bit restoration, brownfield without `--force`, `web`/`omarchy` failures in `audit`, parity of `faber`'s own `.faber.json` in `TestSkillsCanonicalSync`).

## 2. Verification Matrix by Axis

| Axis | Status | Evidence / Observation |
| --- | --- | --- |
| Spec Adherence | Fail | Violations in `RF-01`, `RF-03`/`RF-04`, `RF-05`, and `RNF-02` (`REV-001`..`REV-004`). |
| Architecture and Boundaries | Attention | Clean import graph (`0 issues`), missing `internal/doctor` in `manifest-isolation` (`REV-007`). |
| Correctness and Edge Cases | Fail | Mutating `.faber.json` under conflict and partial writes (`REV-001`); non-atomic write (`REV-002`); naive `go.mod` parsing in `InferFromRepo` (`REV-006`). |
| Security | Attention | `audit.Check` outside `os.OpenRoot` and ancestor directory symlinks in `updater` (`REV-003`); `managed_files` key validation (`REV-002`). |
| Test Quality | Fail | Headline coverage `84.6%`, yet direct gaps in `RF-02`, `CA-02`/`CA-03`, future `schema_version`, and capability failure paths (`REV-005`). |
| Documentation | Attention | `TestDocsSidebar` PASS and ADR 0002 complete, with minor text/comment drifts (`REV-008`, `REV-009`). |

## 3. Findings

- **REV-001 [`BLOCKER`]:** `internal/updater/updater.go`: split `Update` into two phases (preflight/plan -> apply), do not bump `faber_version` when conflicts exist, do not write a partial `.faber.json` in brownfield mode when conflicts occur without `--force`, and distinguish the reason message when `manifestFound && baseHash == ""`.
- **REV-002 [`MAJOR`]:** `internal/manifest/manifest.go`: require `faber_version`, `project.name`, `project.module`, clean relative keys, and `^sha256:[0-9a-f]{64}$` values in `Parse`; implement atomic writes in `WriteToRoot` (temp file + `Rename` inside the same `os.Root`).
- **REV-003 [`MAJOR`]:** `internal/audit/checker.go` and `internal/updater/updater.go`: confine all `audit.Check` reads inside a single `os.OpenRoot` rejecting symlinks; reject symlinks along every ancestor path segment in `updater.Update`.
- **REV-004 [`MAJOR`]:** `internal/audit/checker.go`: require all 9 canonical paths in `managed_files`, verify on-disk hash parity against `.faber.json`, and propagate `CanonicalHarnessFiles()` errors.
- **REV-005 [`MAJOR`]:** `render_test.go`, `updater_test.go`, `checker_test.go`, `skills_sync_test.go`: add regression tests covering all missing scenarios and parity of `faber`'s own `.faber.json`.
- **REV-006 [`MINOR`]:** `internal/manifest/manifest.go`: handle `//` comments, tabs, and quoted module paths in `InferFromRepo`.
- **REV-007 [`MINOR`]:** `.golangci.yml` and `docs/architecture/overview.md`: add `internal/doctor` to `manifest-isolation`.
- **REV-008 [`MINOR`]:** align exit code `1` copy (`update` conflict), comment in `render.go:173`, `README.md.tmpl:19` (`.faber.json`), and close Section 6 of `plan.md`.
- **REV-009 [`SUGGESTION`]:** display `.faber.json` status in `printUpdateReport`, cover exit `64` for `update` in `cli_test.go`, and add `UPDATER --> PKG` and `TMPL --> PKG` edges to the architecture diagram.

## 4. Recommended Next Steps

Fix `REV-001`..`REV-009`, revalidate with `make ci-full`, a clean `git worktree --detach`, and `./bin/faber check .`, and update the verdict to `APPROVED`.

## 5. Post-Fix Re-evaluation (`effdf04` -> `APPROVED`)

All 9 findings from the adversarial audit were resolved in commit `effdf04`:

- **`REV-001` (Resolved):** `internal/updater/updater.go` refactored into two strict phases (preflight/planning -> apply), leaves `faber_version` unchanged when `Conflicts > 0`, never writes a partial `.faber.json` on brownfield conflicts without `--force`, and reports distinct messaging for untracked keys (`not tracked in .faber.json baseline`).
- **`REV-002` (Resolved):** `internal/manifest/manifest.go` validates `faber_version`, `project.name`, `project.module`, clean relative keys, and `^sha256:[0-9a-f]{64}$` digests; `WriteToRoot` writes atomically via `.faber.json.tmp` + `Rename` inside `os.Root`.
- **`REV-003` (Resolved):** `internal/audit/checker.go` confines every check inside a single `os.OpenRoot` via `statRegularNoSymlink`/`readRegularNoSymlink`; `internal/updater/updater.go` rejects symlinks in all ancestor directories before any write.
- **`REV-004` (Resolved):** `verifyManifestIntegrity` requires all 9 canonical paths in `managed_files`, checks on-disk hash parity against the baseline, and propagates `CanonicalHarnessFiles()` errors.
- **`REV-005` (Resolved):** regression suites added in `manifest_test.go`, `render_test.go`, `skills_sync_test.go`, `updater_test.go` (including `schema_version: 99`, `+x` restoration, version/baseline preservation, brownfield without `--force`, `CA-03` with `audit.Check`, and two-phase anti-symlink preflight), and `checker_test.go` (`cap-web-embed`, `cap-omarchy-manifest` failures, corrupted/future/incomplete manifests, symlinks, and `outdated` notice).
- **`REV-006` (Resolved):** `parseGoModHeaders` handles `//` comments, tabs, and quoted module paths.
- **`REV-007` (Resolved):** `internal/doctor` added to `manifest-isolation` in `.golangci.yml` and `docs/architecture/overview.md`.
- **`REV-008` and `REV-009` (Resolved):** aligned exit code `1` copy, `render.go`, `README.md.tmpl`, `printUpdateReport` (manifest persistence status), exit `64` tests for `update` in `cli_test.go`, and `UPDATER --> PKG` / `TMPL --> PKG` diagram edges.

### Revalidation Evidence

- `make ci-full`: `0 issues` (`golangci-lint`), `85.5%` coverage (minimum `80%`), 6 golden profiles passing, `TestDocsSidebar` PASS, `govulncheck` clean.
- `git worktree --detach` (`effdf04`): `make ci-fast` green, `./bin/faber check .` (`13 passed, 0 failed`), `./bin/faber update . --dry-run` (`9 unchanged, 0 conflict(s)`).
- Real brownfield verification against a pre-manifest Go service repository (`--dry-run`): `3 unchanged, 6 conflict(s)` with exit code `1` and target working tree intact.

Final verdict: **`APPROVED`** for `--no-ff` merge into `main`.
