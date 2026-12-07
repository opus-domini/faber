# Audit Rules and Makefile

Reference for the deterministic compliance checks executed by `faber check` (see [CLI Commands](/reference/cli.md#faber-check)) and the shared GNU `Makefile` interface used across `faber` and every generated repository.

## Base Invariants (14 Rules)

Every repository audited by `faber check [path]` is inspected strictly read-only (confined via `os.OpenRoot` with symlink rejection) against these 14 baseline rules:

| ID | Category | What it verifies |
|---|---|---|
| `go-mod` | `toolchain` | Presence of `go.mod` at repository root |
| `mise-toml` | `toolchain` | Pinned Go version (`go =`) in `mise.toml` aligned with `go.mod` |
| `golangci-depguard` | `quality` | `.golangci.yml` v2 with `depguard` enabled |
| `makefile-gates` | `quality` | `ci-fast:`, `ci-full:`, and `docs-check:` targets in `Makefile` |
| `nonempty-test-script` | `quality` | `scripts/go-test-nonempty.sh` present, non-empty, and executable (`+x`) |
| `ci-workflow` | `ci` | `.github/workflows/ci.yml` executes `ci-fast` with `persist-credentials: false`, or delegates to a 40-char SHA-pinned reusable workflow with `permissions: contents: read` |
| `agents-md` | `harness` | Presence of `AGENTS.md` at repository root |
| `sdlc-skills` | `harness` | Presence and valid YAML frontmatter (`name:` + non-empty `description:`) for all 8 `sdlc-*` skills under `.agents/skills/` |
| `specs-contract` | `harness` | Presence of `specs/README.md` |
| `specs-no-binaries` | `harness` | Rejects versioned binary media and HTML previews (`.png`, `.jpg`, `.jpeg`, `.gif`, `.webp`, `.webm`, `.mp4`, `.pdf`, `.html`, `.htm`) inside `specs/` |
| `work-gitignored` | `harness` | `.work/` ignored in `.gitignore` (accepts explicit entry or allowlist `*` without `!.work`), plus brownfield leak guard: if legacy `.refs/` or `.tmp/` exists on disk, confirms it is also ignored |
| `faber-manifest` | `harness` | Presence, SHA-256 integrity, and executable (`+x`) permissions of `.faber.json` (including valid BCP-47 `docs_lang`/`specs_lang`, defaulting omitted v1 fields to `"en"`) against the 13 managed files (suggests `faber init` when absent; reports available upgrades via `faber update`) |
| `docs-docsify` | `docs` | Presence of `docs/.nojekyll`, `docs/index.html`, and `docs/_sidebar.md` |
| `docs-contract-test` | `docs` | Presence of `func TestDocsSidebar` under `internal/contract/*_test.go` |

## Capability-Specific Rules

When `.faber.json` declares optional capabilities, `faber check` adds targeted invariants automatically:

| Capability | Rule ID(s) | What it verifies |
|---|---|---|
| `storage:{sqlite,postgres,mysql,mariadb}` | `cap-<engine>-depguard` | Requires a `depguard` `deny` rule isolating the storage driver in `.golangci.yml` (accepts canonical `*-adapter-boundary` or equivalent custom rule names) |
| `web` | `cap-web-embed`, `cap-web-package` | Requires `internal/ui/embed.go` and `web/package.json` or `frontend/package.json` (greenfield uses `web/`; brownfield repos may keep `frontend/`) |
| `omarchy` | `cap-omarchy-manifest` | Requires `internal/omarchy/plugin/manifest.json` (canonical embedded layout) or `packaging/omarchy/manifest.json` (legacy brownfield layout) |

## Makefile Targets Reference

The GNU `Makefile` is the single development and CI interface shared by humans, AI agents, and GitHub Actions in both `faber` itself and every repository created by `faber new`:

| Target | Behavior | Notes |
|---|---|---|
| `make docs-serve` | `[blocking]` Serves `docs/` via `python3 -m http.server --bind $(DOCS_HOST) -d docs $(DOCS_PORT)` | Defaults to `DOCS_HOST ?= 127.0.0.1`, `DOCS_PORT ?= 3000`; fails clearly if `python3` is missing; intentionally has no `docs` alias so agents do not invoke a blocking server by mistake. |
| `make test-short` | Runs `go test -short -race -shuffle=on ./...` | Fast dev and agent loop (skips slow E2E golden matrix). |
| `make test` | Runs `go test -race -shuffle=on ./...` | Includes deterministic seed regression corpora for `Fuzz*` targets. |
| `make test-coverage` | Writes `COVERAGE_PROFILE ?= .work/tmp/coverage.out` (creating `.work/tmp/` on demand) and checks the modest floor | `COVERAGE_MIN ?= 75` in `faber`, `65` in generated templates; in CI, writes summary to `$GITHUB_STEP_SUMMARY` and uploads artifact for 7 days. |
| `make coverage-html` | Generates `.work/tmp/coverage.html` from `.work/tmp/coverage.out` and prints a `file://` URL | Never opens a browser automatically (safe in headless shells and agent runs). |
| `make fuzz` | Runs native `Fuzz*` targets bounded by `FUZZ_TIME ?= 15s` | Zero extra dependencies (`FuzzCleanRel`, `FuzzParse`, `FuzzValidate`, `FuzzNormalizeArgs` in `faber`). |
| `make fmt` / `make fmt-check` | Formats and verifies Go code via `golangci-lint fmt` (explicitly enforcing an empty `--diff` output) | Covers the whole module while ignoring dotdirs (`.work/`) and `web/node_modules/`. |
| `make fix` | Runs `fmt` then `tidy` | Convenience target to format code and synchronize `go.mod`/`go.sum`. |
| `make docs-check` | Runs `go test -v ./internal/contract -run '^TestDocsSidebar$'` | Validates every link in `docs/_sidebar.md` and linked directory indexes (such as `docs/adr/README.md`), failing if any Markdown page under `docs/` is orphaned. |
| `make ci-fast` / `make ci-full` | Pull-request gate (`tidy-check`, `fmt-check`, `vet`, `lint`, `test-coverage`, `docs-check`, `build` + `self-check` in `faber`) and mainline gate (`+ vuln`) | In `--web` projects, `build` depends on `build-web` and `ci-fast` runs `test-web build-web` (zero duplication in `ci.yml`). |
| `make install` | Installs binary to `$(BINDIR)` with `mkdir -p` + `install -m 755` | Portable across Linux and macOS BSD `install`. |
| `make release-check` / `make release-snapshot` | Validates `.goreleaser.yaml` and builds local snapshot release artifacts in `dist/` (without publishing) | Available in `faber`; real releases are published through `.github/workflows/release.yml` (`make release` intentionally exits non-zero). |
| `make clean` | Clears Go cache and removes `bin/`, `dist/`, `.work/tmp/`, `coverage.txt`, and `cover.out` | **Never** deletes `.work/refs/` or any subdirectory outside `.work/tmp/`. |
| `make help` | Prints grouped targets with ANSI accents only on TTY without `NO_COLOR` | Emits clean plain text in pipes or when `NO_COLOR=1`. |

### Serving Documentation Locally

Preview the Docsify portal locally on loopback (`http://127.0.0.1:3000` by default):

```bash
make docs-serve
# Override host or port when needed:
DOCS_PORT=4000 make docs-serve
```

Next: [SDLC Skills Catalog](/reference/skills.md)
