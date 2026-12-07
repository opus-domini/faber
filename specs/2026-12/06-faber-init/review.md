# Independent Review: Safe Brownfield Adoption (`faber init`)

> Target: `specs/2026-12/06-faber-init/review.md`
> References: `specs/2026-12/06-faber-init/spec.md`, `specs/2026-12/06-faber-init/plan.md`
> Audited range: `main..feat/faber-init`
> Verdict: `APPROVED`

## 1. Executive Summary

Independent adversarial audit completed for `faber init [path]` (alias `adopt`), strict 3-verb lifecycle separation (`new`, `init`, `update`), centralized filesystem safety in `internal/safefs`, tightened `depguard` rules in `.golangci.yml`, dogfooding (`make self-check`), canonical harness alignment, and the living documentation modernization (`docs/`, `README.md`, `ADR 0003`, and Docsify Mermaid diagrams).

Two `MINOR` literal-parity findings were spotted in JSON examples inside `docs/reference/cli.md`, promptly fixed, and revalidated. Final result: **0 BLOCKER, 0 MAJOR, 0 MINOR open**.

## 2. Verification Matrix by Axis

| Axis | Status | Evidence / Observation |
| --- | --- | --- |
| Spec Adherence | OK | All `RF-01`..`RF-07`, `RNF-01`..`RNF-04`, and `CA-01`..`CA-04` verified via automated tests and brownfield smoke tests. |
| Architecture and Boundaries | OK | `golangci-lint run ./...` with 0 issues; 8 `depguard` rules active (`cmd-layer`, `pkg-no-internal`, `safefs-is-leaf`, `spec-is-leaf`, `manifest-isolation`, `templates-isolation`, `core-no-cli`, `audit-no-mutators`). |
| Correctness and Edge Cases | OK | Exit codes `0`/`1`/`64`, all-or-nothing on brownfield conflicts, normalized `faber init --storage <path>`, allowlist `.gitignore` (`*`), `internal/omarchy/plugin/manifest.json`, and `update` rejection without `.faber.json`. |
| Security | OK | `os.OpenRoot`, ancestor and leaf symlink rejection (`RejectAncestorSymlinks`, `StatRegularNoSymlink`, `ReadRegularNoSymlink`), atomic writes via unique `O_CREATE|O_EXCL` temp file + `Chmod` + `Rename`, and `govulncheck` with 0 vulnerabilities. |
| Test Quality | OK | `make ci-full` green with `-race -shuffle=on`, 87.4% coverage (>= 80%), 9 golden profiles, `TestDocsSidebar`, and `TestSkillsCanonicalSync` verified uncached (`-count=1`) via `scripts/go-test-nonempty.sh`. |
| Documentation and Operability | OK | 1:1 parity between code and `docs/reference/cli.md`, `ADR 0003`, Docsify + synchronous Mermaid v11 (`theme: 'base'`) with 0 headless browser errors, 0 em-dashes, and clean `shellcheck install.sh`. |

## 3. Findings

### REV-001: Literal parity in `--storage` error message inside `docs/reference/cli.md` [`MINOR` - FIXED]
- **Location:** `docs/reference/cli.md:29`
- **Evidence:** The JSON example read `"usage error: invalid storage engine \"mongodb\""`, whereas `internal/spec/config.go` emits `"usage error: unsupported storage \"mongodb\" (supported: none, sqlite, postgres, mysql, mariadb)"`.
- **Impact:** Minor documentation mismatch against actual CLI output.
- **Action taken:** Updated `docs/reference/cli.md` to match the literal CLI output and revalidated with `TestDocsSidebar`.

### REV-002: Full suffix in legacy-skill warning inside `docs/reference/cli.md` [`MINOR` - FIXED]
- **Location:** `docs/reference/cli.md:138`
- **Evidence:** The JSON `warnings` example omitted the suffix `" (review and remove manually after migrating to sdlc-*)"` emitted by `internal/updater/init.go`.
- **Impact:** Abbreviated JSON example compared to real output.
- **Action taken:** Updated `docs/reference/cli.md` to match exact runtime output and revalidated.

## 4. Executed Verification Evidence

- `make ci-full`: PASS (`go mod tidy -diff`, `fmt-check`, `go vet ./...`, `golangci-lint run ./...` 0 issues, `go test -race -shuffle=on` across all 11 packages at 87.4% coverage, 9 golden profiles, `TestDocsSidebar`, `TestSkillsCanonicalSync`, `build`, `make self-check` 13/13 PASS, `govulncheck` 0 vulnerabilities).
- `bash -n install.sh` and `shellcheck install.sh`: PASS (0 warnings/errors).
- Brownfield smoke tests (read-only dry-runs on intact reference repositories plus full apply on an isolated copy in `/tmp`):
  - `faber init --omarchy --dry-run --json` on an allowlist-gitignore (`*`) brownfield Go repository with an embedded Omarchy layout (`internal/omarchy/plugin/manifest.json`) and legacy skills: exit `0`, 9 planned files, 2 warnings, 1 residual manual item (`ci-workflow`), `refs-gitignored` and `cap-omarchy-manifest` passing.
  - Full apply on an isolated copy in `/tmp`: exit `0`, `.faber.json` created, legacy skills preserved, re-running `init` without `--force` exits `1` suggesting `faber update`, `update --dry-run` exits `0` with 9 `unchanged`, and `go test ./internal/contract/...` (`TestDocsSidebar`) passes.
  - `faber init --dry-run --json` on a pre-manifest Go service repository with conflicts: exit `1`, 7 conflicts / 2 `unchanged`, `manifest_written: false`, zero disk mutations.
  - `faber update` without `.faber.json`: exit `1` directing to `faber init`.
- Style and hygiene audit: 0 em-dashes (`U+2014`) and 0 forbidden jargon occurrences across `README.md`, `AGENTS.md`, `docs/`, `internal/templates/assets/`, `.agents/skills/`, `specs/README.md`, and `specs/2026-12/06-faber-init/`.

## 5. Recommended Next Steps

Initiative ready for `--no-ff` merge into `main`, push, and local binary refresh via `./install.sh`.
