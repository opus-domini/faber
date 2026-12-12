# Audit Rules and Makefile

Reference for every rule `faber check` runs and every `Makefile` target: use it to fix a failed rule, work through the `faber init` residual checklist, or look up a target. Each failing finding prints a one-line `hint`; the rows below state what each rule actually matches. Flags, JSON output, and exit codes are covered in [CLI Commands: faber check](/reference/cli.md#faber-check).

## Base Invariants

`faber check [path]` runs these 15 base invariants on every audit. Each one is a static check of files on disk, read through `os.OpenRoot` with symlinks rejected; `faber check` makes no write calls and does not run `golangci-lint`, `make`, or Git. A pass shows that a guardrail is declared, not that it works: `golangci-depguard` passes when `depguard` is configured but missing from `linters.enable`, while `make lint` is what enforces the boundaries.

| ID | Category | What it verifies |
|---|---|---|
| `go-mod` | `toolchain` | Presence of `go.mod` at repository root |
| `mise-toml` | `toolchain` | Pinned Go version (`go =`) in `mise.toml` aligned with `go.mod` |
| `golangci-depguard` | `quality` | The lines of `.golangci.yml` that are not `#` comments contain `version: "2"` (or `'2'`, `2`) and the text `depguard` |
| `makefile-gates` | `quality` | Literal `ci-fast`, `ci-full` and `docs-check` targets with prerequisites or a recipe. Bare labels and commented examples fail. The check cannot evaluate included Makefiles, variables or what the commands do. |
| `nonempty-test-script` | `quality` | `scripts/go-test-nonempty.sh` present, non-empty, and executable (`+x`) |
| `ci-workflow` | `ci` | `.github/workflows/ci.yml` has `make` followed by `ci-fast` on one non-comment line (as in `run: make ci-fast`) and contains `persist-credentials: false`, or delegates to a reusable workflow pinned to a 40-character commit SHA and declares `permissions: contents: read` |
| `agents-md` | `harness` | Presence of `AGENTS.md` at repository root |
| `sdlc-skills` | `harness` | Presence and valid YAML frontmatter (`name:` equal to the skill directory name, and a non-empty `description:`) for all 8 `sdlc-*` skills under `.agents/skills/` |
| `specs-contract` | `harness` | Presence of `specs/README.md` |
| `specs-no-binaries` | `harness` | Rejects binary media and HTML previews (`.png`, `.jpg`, `.jpeg`, `.gif`, `.webp`, `.webm`, `.mp4`, `.pdf`, `.html`, `.htm`, in any letter case) anywhere under `specs/` on disk, whether tracked or gitignored; a symlink under `specs/` also fails, and a missing `specs/` passes |
| `work-gitignored` | `harness` | `.work/` ignored in `.gitignore` (accepts explicit entry or allowlist `*` without `!.work`), plus brownfield leak guard: if legacy `.refs/` or `.tmp/` exists on disk, confirms it is also ignored |
| `ephemeral-artifacts-in-work` | `harness` | No `test-results`, `coverage.txt`, `coverage.out`, `cover.out`, or `coverage.html` file or directory exists at the repository root on disk, whether tracked or gitignored. These are exactly the root names `make clean` removes; other root files, such as a stray log, are not checked, and `Makefile` is not read |
| `faber-manifest` | `harness` | `.faber.json` exists, passes strict schema validation, and tracks all 13 [managed harness files](/reference/manifest.md#managed-files); each file on disk matches its recorded SHA-256 and keeps `+x` where required. A numbered release older than the recorded version fails the rule. A `schema_version` newer than the running binary supports fails with a hint to upgrade `faber`. A local edit to a managed file is never overwritten without `--force`: `faber update` reports it as a `conflict` and exits `1`, and `faber check` fails `faber-manifest` until the file is reverted or replaced with `faber update --force` ([Manifest (.faber.json): Editing Rules](/reference/manifest.md#editing-rules)). |
| `docs-docsify` | `docs` | Presence of `docs/.nojekyll`, `docs/index.html`, and `docs/_sidebar.md` |
| `docs-contract-test` | `docs` | Presence of `func TestDocsSidebar` under `internal/contract/*_test.go` |

The audit uses the templates embedded in the running binary. New required files or skills can fail an earlier project. If only the content changed upstream and the recorded hashes still match disk, the audit can pass with an update notice. An older numbered binary with these guards fails the manifest rule. A development build can audit and preview a released baseline. See [Choose the binary](/guide/upgrades.md#choose-the-binary).

[ADR 0001](/adr/0001-golden-path-harness.md) records the Golden Path these rules audit, and [ADR 0005](/adr/0005-ephemeral-zones-artifacts-and-agentic-testing.md) records the reasons for `work-gitignored`, `ephemeral-artifacts-in-work`, and `specs-no-binaries`.

## Reading the assessment

A passing `makefile-gates` finding can coexist with `assessment.advice` about a direct `TestDocsSidebar` filter. Inspect the recipe. Faber only flags a visible direct invocation on one line. Custom wrappers may already enforce the same behavior. Use the [failure exercise](/guide/verification.md) to check.

## Capability-Specific Rules

The capabilities recorded in `.faber.json` turn on the matching rules below (7 in total), all reported in category `quality`; the `cli`, `api`, and `daemon` tokens turn on none (see [Manifest (.faber.json): Fields](/reference/manifest.md#fields)). Capability rules run only when `.faber.json` parses: a missing or invalid manifest fails `faber-manifest` and skips every capability rule, while drifted managed files do not skip them.

| ID | What it verifies |
|---|---|
| `cap-sqlite-depguard` | With `storage:sqlite`, `.golangci.yml` has a `deny` entry for `modernc.org/sqlite` under its `depguard` settings |
| `cap-postgres-depguard` | With `storage:postgres`, `.golangci.yml` has a `deny` entry for `github.com/jackc/pgx/v5` under its `depguard` settings |
| `cap-mysql-depguard` | With `storage:mysql`, `.golangci.yml` has a `deny` entry for `github.com/go-sql-driver/mysql` under its `depguard` settings |
| `cap-mariadb-depguard` | With `storage:mariadb`, `.golangci.yml` has a `deny` entry for `github.com/go-sql-driver/mysql` under its `depguard` settings |
| `cap-web-embed` | With `web`, requires `internal/ui/embed.go` |
| `cap-web-package` | With `web`, requires `web/package.json` or `frontend/package.json` (greenfield uses `web/`; brownfield repos may keep `frontend/`) |
| `cap-omarchy-manifest` | With `omarchy`, requires `internal/omarchy/plugin/manifest.json` (canonical embedded layout) or `packaging/omarchy/manifest.json` (legacy brownfield layout) |

The storage rules accept any `depguard` rule name for that `deny` entry; the canonical name is `<engine>-adapter-boundary`, such as `sqlite-adapter-boundary`. Like `golangci-depguard`, they do not check that `depguard` is enabled.

## Makefile Targets Reference

The GNU `Makefile` is the single development and CI interface for humans, AI agents, and GitHub Actions, and bare `make` runs `make help`. Rows follow the `make help` order. Every target exists in `faber` and in every repository created by `faber new`, unless its Notes begin with a scope: `faber` only, or capability flags such as `--web` only for generated repositories with that capability.

| Target | Behavior | Notes |
|---|---|---|
| `make docs-serve` | `[blocking]` Serves `docs/` via `python3 -m http.server --bind $(DOCS_HOST) -d docs $(DOCS_PORT)` | Defaults to `DOCS_HOST ?= 127.0.0.1`, `DOCS_PORT ?= 3000`; fails clearly if `python3` is missing; intentionally has no `docs` alias so agents do not invoke a blocking server by mistake. |
| `make run` | Runs `go run ./cmd/<name>`, where `<name>` is the project name; with `--cli`, it adds the `daemon` subcommand when `--daemon` is set, otherwise `serve` | `--api`, `--web`, or `--daemon` only. Flags and environment variables are covered in [Evolving Generated Apps: Run the Service Locally](/guide/evolving-apps.md#run-the-service-locally). |
| `make dev-web` | `[blocking]` Runs the Vite dev server on `127.0.0.1`, running `make web-install` first when `web/node_modules` is missing | `--web` only. |
| `make web-install` | Runs `npm ci` in `web/`, or `npm install` when `web/package-lock.json` is missing | `--web` only. |
| `make build-web` / `make test-web` | Runs `web-install`, then `npm run build` into `internal/ui/dist/` / `npm run test` (Vitest) | `--web` only; `make build` depends on `build-web`, and `make ci-fast` runs both. |
| `make build` | Runs `CGO_ENABLED=0 go build -trimpath` into `bin/<name>`, stamping `VERSION ?= dev` and the short Git commit through `-ldflags` | With `--web`, depends on `build-web`, so each build embeds a freshly built SPA. |
| `make test` | Runs `go test -race -shuffle=on ./...` | Also runs the seed corpus of each `Fuzz*` target as a regular test. |
| `make test-short` | Runs `go test -short -race -shuffle=on ./...` | Fast dev and agent loop. In `faber`, `-short` skips the end-to-end golden tests (`internal/scaffold/golden_test.go`); generated test templates have no `testing.Short()` guards. |
| `make test-coverage` | Writes `COVERAGE_PROFILE ?= .work/tmp/coverage.out` (creating `.work/tmp/` on demand) and fails when total coverage is below `COVERAGE_MIN` | `COVERAGE_MIN ?= 75` in `faber`, `?= 65` in generated repositories; packages under `cmd/` are left out of the measured set unless `COVERAGE_PKGS` overrides it. In CI, `ci.yml` steps (not the target) publish the total to `$GITHUB_STEP_SUMMARY` and upload the profile for 7 days. |
| `make coverage-html` | Generates `.work/tmp/coverage.html` from the coverage profile (running `test-coverage` first when the profile is missing) and prints a `file://` URL | Never opens a browser automatically (safe in headless shells and agent runs). |
| `make fuzz` | Runs each native `Fuzz*` target for `FUZZ_TIME ?= 15s` | In `faber`: `FuzzCleanRel`, `FuzzParse`, `FuzzValidate`, `FuzzNormalizeArgs`, and `FuzzParseGolangciVersion`. Generated repositories start with none, so the target prints `No Fuzz* targets found.` |
| `make fmt` / `make fmt-check` | Formats and verifies Go code via `golangci-lint fmt` (explicitly enforcing an empty `--diff` output) | Covers the whole module while ignoring dotdirs (`.work/`) and `web/node_modules/`. |
| `make vet` / `make lint` | Runs `go vet ./...` / `golangci-lint run ./...` | `lint`, `fmt`, and `fmt-check` first fail with an install hint when `golangci-lint` is not on `PATH`. `lint` runs the `depguard` rules in `.golangci.yml` when `depguard` is listed in `linters.enable` (as in `faber` and generated repositories), so a boundary violation fails `make ci-fast`. A `golangci-lint` built with an older Go minor version than the `go` directive in `go.mod` refuses to load its config; see [Evolving Generated Apps: Common Failure Modes and Fixes](/guide/troubleshooting.md#common-failure-modes-and-fixes). |
| `make tidy` / `make tidy-check` | Runs `go mod tidy` / `go mod tidy -diff` | Run `make tidy` once after `faber new` (required to create `go.sum` with `--cli` or `--storage`); `tidy-check` runs in `ci-fast`. |
| `make fix` | Runs `fmt` then `tidy` | Convenience target to format code and synchronize `go.mod`/`go.sum`. |
| `make docs-check` | Requires a fresh top-level pass for `TestDocsSidebar` via [the guarded recipe](/guide/upgrades.md#wire-the-documentation-test) | Validates every internal link in `docs/_sidebar.md` and linked directory indexes (such as `docs/adr/README.md`), failing if any Markdown page under `docs/` is orphaned. Links on other pages and `#` anchors are not checked. In `faber`, the target also runs `TestDocsReferences`, which checks them, cited test names, and the managed-file table. |
| `make vuln` | Runs `govulncheck -db "$(GOVULNCHECK_DB)" ./...` | `GOVULNCHECK_DB ?= https://vuln.go.dev`; part of `ci-full`. |
| `make self-check` | Builds `bin/faber`, then runs `bin/faber check .` | `faber` only; the last step of its `ci-fast`. Generated CI does not run `faber check`. |
| `make ci-fast` | Pull-request gate: `tidy-check`, `fmt-check`, `vet`, `lint`, `test-coverage`, `docs-check`, `build`, plus `self-check` in `faber` | With `--web`, also runs `test-web build-web` before `test-coverage`, so `ci.yml` needs no separate npm steps. |
| `make example` / `make test-example` | Faber only. Keep the [lesson](/guide/first-feature.md) for exploration or verify it in a disposable directory including a forbidden import. | CI runs `test-example` in `lifecycle`. |
| `make test-generated` / `make test-upgrade` | Faber only. Run three generated builds including the web UI, then exercise upgrades from pinned source revisions. | Need Node, npm and full Git history. CI runs these in the `lifecycle` job on pull requests and main. |
| `make ci-full` / `make ci` | `ci-fast` plus `vuln`. Faber itself also runs `test-generated`, `test-example` and `test-upgrade`. | `ci` is an alias. CI splits work across jobs, with `vuln` on mainline pushes. |
| `make install` | Runs `build`, then installs the binary to `$(BINDIR)` with `mkdir -p` and `install -m 755` | `BINDIR` defaults to `~/.local/bin` (`PREFIX ?= $(HOME)/.local`); portable across Linux and macOS BSD `install`. |
| `make install-omarchy` / `make uninstall-omarchy` | Runs `install`, then copies `internal/omarchy/plugin/*` into `<plugin-id>/` under `$(XDG_CONFIG_HOME)/omarchy/plugins/`, replacing `@APP_BIN@` with the installed binary path / deletes that directory | `--omarchy` only; `<plugin-id>` is `<org>.<name>`, where `<org>` is the lowercased second-to-last segment of the module path (`acme.demo` for project `demo` with module `github.com/acme/svc`), or `local.<name>` when the module path has fewer than 3 segments. Both rescan plugins with `omarchy-shell` when it is installed. |
| `make release-check` / `make release-snapshot` | Validates `.goreleaser.yaml` / builds snapshot release artifacts in `dist/` without publishing or signing | `faber` only; real releases are published through `.github/workflows/release.yml`, and `make release` intentionally exits non-zero (see [Releasing and Verification](/reference/releasing.md)). |
| `make skills-link` | Creates relative symlinks `.claude/skills/<name>` -> `../../.agents/skills/<name>` for every skill directory under `.agents/skills/` | Opt-in, for Claude Code; idempotent, and never overwrites existing entries in `.claude/skills/`. Re-run after `faber update` adds a skill. The `faber` binary never writes under `.claude/` ([SDLC Skills Catalog: Using Skills with Your Agent](/reference/skills.md#using-skills-with-your-agent)). |
| `make clean` | Runs `go clean` (does not purge the Go build cache) and removes `bin/`, `dist/`, `.work/tmp/`, and the root `coverage.txt`, `cover.out`, `coverage.out`, `coverage.html`, and `test-results/` that `ephemeral-artifacts-in-work` rejects | Inside `.work/`, only `.work/tmp/` is deleted; `.work/refs/` and `.work/notes/` are preserved. |
| `make help` | Prints every target that has a `##` description, grouped by section | ANSI colors only on a TTY, and not when `NO_COLOR` is set, `CLICOLOR=0`, or `TERM=dumb`. |

For the tests behind the gates of the `faber` repository and where each gate runs in CI, see [Faber CLI Internals: How Faber Verifies Itself](/architecture/overview.md#how-faber-verifies-itself).

### Serving Documentation Locally

Preview the Docsify portal locally on loopback, at `http://127.0.0.1:3000` by default:

```bash
make docs-serve
# Override host or port when needed:
DOCS_PORT=4000 make docs-serve
```

---

Next: [SDLC Skills Catalog](/reference/skills.md)
