# Independent Review: Faber v1 (Golden Path CLI & AI-Ready SDLC Harness)

> Target: `specs/2026-12/06-faber-v1/review.md`
> References: `spec.md`, `plan.md`
> Audited range: `9142525..448ee99` (`main..feat/faber-v1`)
> Verdict: `BLOCKED`

## 1. Executive Summary

The `faber` v1 implementation provides a clean, well-structured architectural foundation: packages honor the `depguard` boundaries in `.golangci.yml`, local gates currently pass (`go mod tidy -diff`, `gofmt`, `go vet`, `golangci-lint` with 0 issues, `go test -race -shuffle=on ./...`, and self-audit `./bin/faber check .`), reported coverage stands at `83.2%`, and canonical skill parity (`TestSkillsCanonicalSync`) and Docsify sidebar validation (`TestDocsSidebar`) are mechanically active.

However, adversarial auditing identified **3 real blockers** that prevent approval prior to remediation:

1. **Guaranteed CI / clean-clone failure (`REV-001`):** `.gitignore:3` (`dist/`) silently ignored `internal/templates/assets/web/ui/dist/index.html.tmpl`, which **does not exist in any commit on the branch**. Tests only pass locally because the file sits untracked/ignored in the local worktree; any clean checkout (GitHub Actions) breaks `TestRenderProjectFullCapabilities`, `TestGoldenGeneratedProjectsCompileTestAndLint/full-capabilities`, and `faber new --web`. The same unanchored `dist/` pattern is replicated in `gitignore.tmpl`, breaking `//go:embed all:dist` in CI for generated `--web` projects.
2. **Templates without `--cli` break `golangci-lint` on initial scaffold (`REV-002`):** every non-CLI branch in `cmd/main.go.tmpl` (`--api`, `--daemon`, `--web`, `--storage sqlite`) contains `errcheck` and `gocritic` (`exitAfterDefer`, skipping `defer store.Close()`) violations, and `daemon.go.tmpl` without HTTP/SQLite has an unused `cfg` field (`unused`). None of those profiles were covered by `golden_test.go`.
3. **Code/syntax injection via unescaped `--description` (`REV-003`):** `[[.Description]]` is interpolated verbatim without escaping into Go (`cli.go.tmpl`), JSON (`manifest.json.tmpl`), HTML (`docs/index.html.tmpl`, `ui/dist/index.html.tmpl`), and JSX (`App.tsx.tmpl`), allowing quotes/braces to break generation or inject arbitrary Go code into the generated binary.

Beyond the blockers, **7 `MAJOR` findings** were raised (wizard diverging from RF-02 and corrupting `--json`, wrong `govulncheck` version parsing plus missing probe timeout in `doctor`, data race in `cobra.AddTemplateFunc`, symlink traversal in `sync`/`--force` plus `chmod` regression under `--force`, exit code `1` instead of `64` for unknown commands and args in generated CLIs, host coupling in `TestCLIDoctorJSON` plus 0% coverage on `printDoctorReport`, and `--omarchy` incompatibility without `--cli` plus omitted `make tidy` in generated docs).

## 2. Verification Matrix by Axis

| Axis | Status | Evidence / Observation |
| --- | --- | --- |
| Spec Adherence | Fail | Breaks Goal #2 on non-CLI profiles (`REV-002`); breaks CA-02/RNF-01 in clean checkout (`REV-001`); wizard diverges from RF-02 (`REV-004`); incomplete exit code `64` (`REV-008`); Section 6 of `plan.md` still pending (`REV-013`). |
| Architecture and Boundaries | Attention | `depguard` boundaries in `faber` respected (`golangci-lint run ./...`: 0 issues; `pkg/faber` has no `internal/`, `spec` is leaf, core has no `cobra`). However, unsynchronized global state mutation exists in `applyHelpStyle` (`REV-006`) and implicit `--omarchy` -> `--cli` coupling is unmodeled in `spec` (`REV-010`). |
| Correctness and Edge Cases | Fail | `index.html.tmpl` missing from Git (`REV-001`); `errcheck`/`exitAfterDefer`/`unused` in non-CLI templates and skipped `store.Close()` on error (`REV-002`); `govulncheck` reports `"Go: go1.27.4"` in `doctor` with no timeout (`REV-005`); data race in `applyHelpStyle` (`REV-006`); `--force` fails to restore `+x` bit (`REV-007`); `faber bogus` exits `1` (`REV-008`). |
| Security | Fail | Go/JSON/HTML/JSX injection via unescaped `--description` (`REV-003`); symlink traversal in `faber sync` and `faber new --force` risking writes/chmod outside repo root (`REV-007`); permissive validation of `internal`/`vendor` and dot segments in `spec` (`REV-011`). No secrets found in diff. |
| Test Quality | Attention | `go test -race -shuffle=on ./...` passes locally (`83.2%`), but `TestCLIDoctorJSON` breaks hermeticity by depending on host `golangci-lint`; `printDoctorReport` has 0.0% coverage; `golden_test.go` omits non-CLI profiles and skips `golangci-lint` silently (`REV-009`); `server_test.go.tmpl` uses `time.Sleep` and `App.test.tsx.tmpl` is near-tautological (`REV-013`). |
| Documentation | Attention | `faber` Docsify portal passes `TestDocsSidebar` and ADRs follow the contract, but generated `README.md.tmpl` and `quickstart.md.tmpl` omit `make tidy` before `make ci-fast` (`REV-010`), `plan.md` mentions nonexistent M06 (`REV-013`), `0001-initial-architecture.md.tmpl` hardcodes date `2026-12-06`, and `mermaid.initialize` omits default `theme: 'dark'` (`REV-013`). |

## 3. Findings

### REV-001: `--web` template ignored by `.gitignore` (`dist/`) is untracked and breaks clean-clone builds [`BLOCKER`]
- **Location:** `.gitignore:3`, `internal/templates/render.go:128`, `internal/templates/assets/base/gitignore.tmpl:3`, `internal/templates/assets/base/ci.yml.tmpl:30-45`
- **Evidence:** `.gitignore:3` has unanchored `dist/`, ignoring `internal/templates/assets/web/ui/dist/index.html.tmpl` so it was never committed; the same pattern in `gitignore.tmpl` ignores `internal/ui/dist/index.html` in generated `--web` projects.
- **Impact:** Guaranteed CI / clean-checkout failure in `faber` and in every generated `--web` project.
- **Recommended action:** Anchor `/dist/` in `.gitignore` and `gitignore.tmpl`, commit `index.html.tmpl`, and validate in a clean worktree.

### REV-002: Generated profiles without `--cli` (`--api`, `--daemon`, `--web`, `--storage sqlite`) fail `golangci-lint` and skip `store.Close()` [`BLOCKER`]
- **Location:** `internal/templates/assets/base/cmd/main.go.tmpl:33-38,58-83,108-114`, `internal/templates/assets/daemon/daemon.go.tmpl:37-65`
- **Evidence:** Non-CLI branches in `cmd/main.go.tmpl` trigger `errcheck` on `fmt.Fprintf` and `gocritic: exitAfterDefer`; `daemon.go.tmpl` without HTTP/SQLite leaves `cfg` unused (`unused`).
- **Impact:** Non-CLI generated projects fail their very first `make lint` and leak the SQLite handle on error paths.
- **Recommended action:** Delegate to `run(ctx) error` in `cmd/main.go.tmpl`, guard `cfg` conditionally in `daemon.go.tmpl`, and cover all non-CLI profiles in `golden_test.go`.

### REV-003: Code/syntax injection in templates via unescaped `--description` interpolation [`BLOCKER`]
- **Location:** `internal/templates/assets/cli/cli.go.tmpl:74`, `internal/templates/assets/omarchy/manifest.json.tmpl:7,18`, `internal/templates/assets/base/docs/index.html.tmpl:7`, `internal/templates/assets/web/ui/dist/index.html.tmpl:11`, `internal/templates/assets/web/frontend/src/App.tsx.tmpl:23`, `internal/templates/render.go:228`
- **Evidence:** `Description` is interpolated verbatim into Go, JSON, HTML, and JSX without contextual escaping or control-character validation.
- **Impact:** Go/JSON/HTML/JSX code injection and broken scaffolding on quotes or braces.
- **Recommended action:** Add a `template.FuncMap` with `goQuote`, `jsonQuote`, and `htmlEscape` in `render.go`, and reject control characters in `spec.Validate()`.

### REV-004: Interactive wizard diverges from RF-02, lacks TTY detection, and corrupts `--json` output [`MAJOR`]
- **Location:** `internal/cli/new.go:88-98,108-112,115-169`
- **Evidence:** `faber new demo` without flags in a TTY does not trigger the wizard; no TTY detection exists; prompts write to `stdout` corrupting `--json`.
- **Impact:** Divergence from RF-02 and corrupted JSON output.
- **Recommended action:** Add injectable TTY detection, send wizard prompts to `stderr`, and reject `--interactive` combined with `--json`.

### REV-005: `faber doctor` reports wrong `govulncheck` version, lacks probe timeout, and ignores required probe errors [`MAJOR`]
- **Location:** `internal/doctor/doctor.go:39-48,64,100-113`
- **Evidence:** `govulncheck -version` prints `Go: go1.27.4` on line 1 and `Scanner: govulncheck@v1.10.0` on line 2; no per-probe timeout; a failing version probe on a required tool leaves `Healthy: true`.
- **Impact:** Misleading diagnostics, potential hang, and false-positive health status.
- **Recommended action:** Parse the `Scanner:` line for `govulncheck`, enforce a per-probe timeout (`5s`), and set `Healthy = false` when a required tool probe fails.

### REV-006: Data race in `applyHelpStyle` from concurrent writes to Cobra's global template func map [`MAJOR`]
- **Location:** `internal/cli/help.go:33-36`, `internal/templates/assets/cli/help.go.tmpl:33-36`
- **Evidence:** `cobra.AddTemplateFunc` runs on every `newRoot()` call, mutating a global map without synchronization.
- **Impact:** Data race under parallel execution in `faber` and generated CLIs.
- **Recommended action:** Guard registration with `sync.Once` in `help.go` and `help.go.tmpl`.

### REV-007: Symlink traversal in `faber sync` and `faber new --force`, plus executable bit regression under `--force` [`MAJOR`]
- **Location:** `internal/syncer/syncer.go:95-135`, `internal/scaffold/generator.go:111-134`
- **Evidence:** Missing symlink confinement (`os.OpenRoot`) during writes/chmod; `writeRenderedFile` does not call `Chmod` when overwriting under `--force`.
- **Impact:** Risk of writing/chmodding outside the repository root via malicious symlinks, and executable scripts losing `+x` under `--force`.
- **Recommended action:** Use `os.OpenRoot` (Go 1.27) for confined writes and ensure `Chmod` sets executable bits in `writeRenderedFile`.

### REV-008: Exit code `64` (`EX_USAGE`) not applied to unknown subcommands or args in generated CLIs [`MAJOR`]
- **Location:** `internal/cli/cli.go:54-80`, `internal/templates/assets/cli/*.tmpl`
- **Evidence:** `./bin/faber bogus` exits with `1`; `--cli` templates use `cobra.NoArgs`/`cobra.ExactArgs` without wrapping `ErrUsage`.
- **Impact:** Breaks the stable exit code contract (`0`/`1`/`64`).
- **Recommended action:** Map Cobra unknown-command errors to `ErrUsage` and use `noArgs`/`exactArgs` wrappers in `--cli` templates.

### REV-009: Host coupling in `TestCLIDoctorJSON`, 0% coverage on `printDoctorReport`, and golden tests missing non-CLI profiles [`MAJOR`]
- **Location:** `internal/cli/cli_test.go:182-195`, `internal/cli/doctor.go:38-60`, `internal/scaffold/golden_test.go:21-94`
- **Evidence:** `TestCLIDoctorJSON` relies on real `golangci-lint` in `$PATH`; `printDoctorReport` has 0% coverage; `golden_test.go` omits non-CLI profiles.
- **Impact:** Non-hermetic tests and coverage blind spots that hid `REV-002`.
- **Recommended action:** Inject `doctor.Runner` into the CLI for hermetic tests (including text output), expand `golden_test.go` with `api-sqlite`, `daemon-only`, and `web-only`, and test `CA-03` through the CLI.

### REV-010: `--omarchy` incompatibility without `--cli` and omitted `make tidy` in generated docs [`MAJOR`]
- **Location:** `internal/templates/assets/omarchy/Service.qml.tmpl:13`, `internal/templates/assets/base/README.md.tmpl:9-15`, `internal/templates/assets/base/docs/getting-started/quickstart.md.tmpl:13-20`
- **Evidence:** `Service.qml.tmpl` runs `[root.appBin, "version"]`, which fails without `--cli`; `README.md.tmpl` and `quickstart.md.tmpl` omit `make tidy` before `make ci-fast`.
- **Impact:** Broken Omarchy plugin without `--cli` and immediate failure on the first `make ci-fast` when following the generated README.
- **Recommended action:** Make `--omarchy` imply `--cli` in `spec.Normalize()` (documented in CLI/docs) and include `make tidy` in generated guides.

### REV-011: Permissive validation of reserved Go names (`internal`, `vendor`, `testdata`) and dot segments in module paths [`MINOR`]
- **Location:** `internal/spec/config.go:115-146`
- **Evidence:** Accepts `internal`/`vendor`/`testdata` as project names and leading/trailing dot segments in module paths.
- **Impact:** Can scaffold invalid Go packages.
- **Recommended action:** Reject reserved Go names and leading/trailing dot segments in `spec.Validate()`.

### REV-012: `faber check` does not detect empty/outdated `sdlc-*` skills and searches literals without ignoring comments [`MINOR`]
- **Location:** `internal/audit/checker.go:68,74,155-179`
- **Evidence:** `checkSDLCSkills` only checks file existence; `checkFileContains` does not skip commented lines or `.refs` variants.
- **Impact:** False negatives for harness drift during ongoing maintenance.
- **Recommended action:** Validate skills and `go-test-nonempty.sh` content/frontmatter against canonical assets and ignore commented lines.

### REV-013: Minor template/docs drift and `time.Sleep` in `server_test.go.tmpl` [`MINOR`]
- **Location:** `0001-initial-architecture.md.tmpl:4`, `plan.md:31,219-225`, `docs/index.html:49`, `server_test.go.tmpl:83`, `App.test.tsx.tmpl:4-8`
- **Evidence:** Hardcoded `2026-12-06` date in generated ADR; stale reference to M06 in `plan.md`; `mermaid.initialize` missing `theme: 'dark'` and protocol-relative URLs; `time.Sleep` in `TestServerGracefulShutdown`.
- **Impact:** Minor documentation drift and potential test flakiness.
- **Recommended action:** Inject the current date into the ADR template, reconcile `plan.md`, use `https://` + `theme: 'dark'` in Docsify, and synchronize `TestServerGracefulShutdown` via a real `/healthz` HTTP probe.

### REV-014: Integrate frontend validation into `ci-fast` for `--web` and adopt `os.OpenRoot` [`SUGGESTION`]
- **Location:** `Makefile.tmpl`, `ci.yml.tmpl`, `generator.go`, `syncer.go`
- **Evidence:** `--web` projects install Node in CI without running `test-frontend` in the gate; `os.OpenRoot` eliminates whole classes of symlink bugs.
- **Impact:** Stronger full-stack validation and safe-by-construction filesystem I/O.
- **Recommended action:** Adopt `os.OpenRoot` (addressing `REV-007`) and evaluate/document `test-frontend` in `--web` CI.

## 4. Recommended Next Steps

Fix all `BLOCKER` (`REV-001`..`REV-003`), `MAJOR` (`REV-004`..`REV-010`), and `MINOR` (`REV-011`..`REV-013`) findings, add regression tests covering a clean worktree and non-CLI profiles, run `make ci-full` + `./bin/faber check .`, and submit for re-evaluation.

---

## 5. Post-Fix Re-evaluation (Commit `db021ce`)

> Updated verdict: `APPROVED`

All 13 actionable findings from round 1 (`REV-001`..`REV-013`) were fixed in commit `db021ce` and verified with objective evidence:

- **`REV-001` (BLOCKER):** `/dist/` anchored in `.gitignore` and `gitignore.tmpl`; `internal/templates/assets/web/ui/dist/index.html.tmpl` committed; **`make ci-fast` + `./bin/faber check .` validated in a clean `git worktree --detach`** (`12 passed, 0 failed`, `85.1%` coverage).
- **`REV-002` (BLOCKER):** `cmd/main.go.tmpl` refactored with `run() error` and `daemon.go.tmpl` fixed; **6 golden profiles** (`base`, `api-sqlite-no-cli`, `daemon-only`, `web-only`, `cli-api-sqlite`, `full-capabilities`) validated with `gofmt`, `go vet`, `go test -race`, and `golangci-lint run`.
- **`REV-003` (BLOCKER):** contextual escaping (`goQuote`, `jsonQuote`, `htmlEscape`) added in `render.go` + control-character validation in `spec.Validate()` + `TestRenderProjectEscapesSpecialDescription`.
- **`REV-004`..`REV-010` (MAJOR):** TTY detection + prompts on `stderr` + `--interactive --json` rejection; `Scanner:` parser for `govulncheck` + 5s timeout + required probe failure handling in `doctor`; `sync.Once` in `applyHelpStyle`; `os.OpenRoot` confinement + `Chmod` under `--force` + anti-symlink tests; exit code `64` for unknown commands and args in `faber` and generated CLIs; hermetic `doctor` tests (`printDoctorReport` covered); `--omarchy` implies `--cli` and `make tidy` included in generated guides.
- **`REV-011`..`REV-013` (MINOR):** rejected `internal`/`vendor`/`testdata` and dot segments; `audit.Check` ignores comments and validates skill content/frontmatter; dynamically dated ADR, Docsify with `https://` + `theme: 'dark'`, and `TestServerGracefulShutdown` synchronized via a real HTTP probe.
