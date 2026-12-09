# Quickstart

Install `faber`, create and run a guarded Go repository, adopt an existing repository without touching its application code, and keep the harness current. Each step ends in a state you can check. The Reference pages list every flag, audit rule, and managed file, starting with [CLI Commands](/reference/cli.md).

## 1. Install Faber

Install the latest release binary to `~/.local/bin/faber`, then check your local toolchain:

```bash
curl -fsSL https://raw.githubusercontent.com/opus-domini/faber/main/install.sh | bash
faber doctor
```

The installer also installs shell completion for your `$SHELL` (bash, zsh, or fish). It runs without `sudo` (it refuses to run as root) and does not edit `.bashrc` or `.zshrc`. If `~/.local/bin` is not on your `PATH`, it prints the `export PATH=...` line to add before `faber doctor` will resolve. Completion loads automatically in fish and in bash with the bash-completion package; for zsh, add `fpath=(~/.local/share/zsh/site-functions $fpath)` to `~/.zshrc` before `compinit`.

`faber doctor` checks required tools (`go`, `git`, `make`, `golangci-lint`) and optional tools (`mise`, `govulncheck`, `node`, `npm`). If it reports `golangci-lint` missing or older than v2 at this point, continue: `mise install` inside the generated project (step 2) provisions the pinned version.

Pass installer options after `bash -s --`. Here `<version>` is a release tag such as `vX.Y.Z`; the leading `v` is optional:

- `--version <version>`: install that release instead of the latest (same as `VERSION=<version>`).
- `--install-dir <dir>`: install into `<dir>` instead of `~/.local/bin` (same as `INSTALL_DIR=<dir>`).
- `--no-completion`: skip shell completion.

The installer verifies the archive's SHA-256 checksum. To also verify the Sigstore `cosign` signature over the checksums file, see [Releasing and Verification: Verify a Downloaded Release](/reference/releasing.md#verify-a-downloaded-release).

**Install from source:** in a clone of the `faber` repository, run:

```bash
mise install
./install.sh --from-source   # or: make build (writes ./bin/faber)
```

## 2. Create a Project

Run `faber new` with a project name and the capabilities you need. Passing a name skips the interactive wizard, and `--storage` without a value selects `sqlite`:

```bash
faber new flag-service --cli --api --storage
cd flag-service
mise install   # pinned toolchain from mise.toml
make tidy
make ci-fast
git add -A && git commit -m "chore: scaffold flag-service with faber"
```

Create that green baseline commit before the first SDLC feature branch: `sdlc-implement` stops when the repository has no commit yet, and with the scaffold committed on `main`, `sdlc-review` (`git diff main...HEAD`) audits only feature changes. `faber new` prints this commit command only when it ran `git init` itself. If you use Claude Code, run `make skills-link` before that commit to include the relative `.claude/skills/` symlinks cleanly (or ignore `.claude/skills/` locally; see [SDLC Skills Catalog: Using Skills with Your Agent](/reference/skills.md#using-skills-with-your-agent)).

`mise install` provisions the Go, `golangci-lint` v2.15.0, and `govulncheck` versions pinned in the generated `mise.toml` (the same next steps `faber new` prints). Activate mise in your shell so the pinned tools are on your `PATH`; otherwise prefix the `make` commands with `mise exec --`. Without mise, install `golangci-lint` v2.15.0 yourself, or `make ci-fast` stops with `golangci-lint v2.15.0 is not installed`. `make ci-fast` also runs the tests with `-race`, which on Linux needs cgo and a C compiler (`gcc` or `clang`); `faber doctor` does not check for one.

Start the service with `make run`. It blocks and serves HTTP on `127.0.0.1:8080`; from another terminal, `curl http://127.0.0.1:8080/healthz` returns `"status":"ok"`. With SQLite storage, `make run` creates `flag-service.db` in the repository root, which the generated `.gitignore` ignores; see [Evolving Generated Apps: Run the Service Locally](/guide/evolving-apps.md#run-the-service-locally).

`faber new` writes 57 files for `--cli --api --storage`. This is the core structure:

```text
flag-service/
├── .faber.json                 # Capabilities, locales, and SHA-256 baseline (13 managed files)
├── .agents/skills/sdlc-*/      # 8 canonical SDLC skills (including structured assets/scripts)
├── .github/workflows/ci.yml    # CI: make ci-fast on PRs, make vuln on main (contents: read)
├── .golangci.yml               # golangci-lint v2 with depguard package boundaries
├── AGENTS.md                   # Repository contract for humans and AI agents
├── Makefile                    # Unified dev, test, fuzz, docs, and CI targets
├── cmd/flag-service/main.go    # Thin entrypoint: signal context -> internal/cli
├── docs/                       # Docsify portal + ADR starter (verified by TestDocsSidebar)
├── internal/{api,cli,domain,storage,contract}/  # Isolated layers + docs contract test
├── mise.toml                   # Pinned Go, golangci-lint, and govulncheck versions
├── scripts/go-test-nonempty.sh # Prevents false-positive empty go test -run runs
└── specs/README.md             # Text-only specification workflow contract
```

Run `faber check .` to audit the Golden Path: the [base invariants](/reference/audit-and-makefile.md#base-invariants) plus the capability rules declared in `.faber.json`. This project also passes `cap-sqlite-depguard`, because `--storage` enables it:

```text
Faber Golden Path Audit: /path/to/flag-service
  [PASS] go-mod                      Go module manifest (found go.mod)
  ...
  [PASS] golangci-depguard           Linter v2 + depguard boundaries (.golangci.yml satisfies all required directives)
  ...
  [PASS] faber-manifest              Faber repository manifest (.faber.json) (schema v1 (faber <version>, 13 managed files verified))
  [PASS] cap-sqlite-depguard         SQLite adapter boundary (depguard) (.golangci.yml enforces sqlite-adapter-boundary for modernc.org/sqlite)
Summary: <n> passed, 0 failed
```

## 3. Adopt an Existing Repository

In any existing Go repository with `go.mod` at its root and no `.faber.json`, run `faber init` (alias `adopt`). It writes only the 13 [managed harness files](/reference/manifest.md#managed-files) and `.faber.json`, and leaves business code, CI, `.golangci.yml`, `Makefile`, `.gitignore`, and your own skills in `.agents/skills/` untouched. Any other Golden Path rule the repository fails is reported as a residual checklist item with a `hint`; `faber` does not write those files for you. [CLI Commands: faber init](/reference/cli.md#faber-init) shows the ownership boundary diagram.

```bash
# Preview adoption, warnings, and the residual checklist without writing to disk
faber init ../my-service --dry-run

# Apply adoption (writes nothing and exits 1 if any managed file conflicts)
faber init ../my-service

# Overwrite conflicting managed files, or re-initialize an existing .faber.json
faber init ../my-service --force
```

> **Heads-up:** one managed file is `internal/contract/docs_test.go`. Its `TestDocsSidebar` fails `go test ./...`, and any CI job that runs it, until `docs/_sidebar.md` links at least one existing page, for example with `- [Overview](/README.md)` (root-relative, so it resolves from every page). A bare `/` link does not count. The test also fails on Markdown pages under `docs/` that neither the sidebar nor a linked directory index links, so link the pages the repository already has. `faber init` prints a `[WARN]` while `docs/_sidebar.md` is missing.

A repository that has only Go code typically gets these checklist items:

- `mise-toml`: a `mise.toml` that pins the Go version from `go.mod`.
- `golangci-depguard`: golangci-lint v2 with `depguard` rules in `.golangci.yml`.
- `makefile-gates`: `ci-fast`, `ci-full`, and `docs-check` targets in `Makefile`.
- `ci-workflow`: a `.github/workflows/ci.yml` that runs `make ci-fast` with `persist-credentials: false`.
- `agents-md`: an `AGENTS.md` at the repository root.
- `work-gitignored`: `.work/` in `.gitignore`.
- `docs-docsify`: `docs/.nojekyll`, `docs/index.html`, and `docs/_sidebar.md` (presence only; `TestDocsSidebar` checks the sidebar links, as the heads-up describes).

Each checklist item prints a `hint`, and [Audit Rules and Makefile](/reference/audit-and-makefile.md) states what every rule matches. To see working versions of the missing files, scaffold a throwaway reference project with the same capabilities and merge from it by hand; never copy it over your repository:

```bash
# Use your repository's name, module path, and capability flags; keep the reference outside your repository
faber new my-service --dir /tmp/my-service-ref --module github.com/your-org/my-service \
  --cli --api --storage postgres --git-init=false --non-interactive
```

After resolving the checklist, verify full compliance:

```bash
faber check ../my-service
```

## 4. Keep the Harness Updated

[Evolving Generated Apps: Keeping the Harness Updated](/guide/evolving-apps.md#keeping-the-harness-updated) has the full upgrade procedure, starting with installing the newer `faber` release. In short, once `.faber.json` is committed, `faber update` evolves the 13 managed harness files with a [3-way SHA-256 check](/reference/cli.md#faber-update): untouched files are upgraded, and locally edited files are kept and reported as conflicts.

```bash
# Audit compliance, .faber.json manifest, and capability rules
faber check ../my-service --json

# Preview harness upgrades and conflicts without writing to disk
faber update ../my-service --dry-run

# Apply upgrades: untouched files converge; locally edited files are kept as conflicts (exit 1) unless --force
faber update ../my-service

# Re-audit: update writes only the 13 managed files and .faber.json, so new base invariants may still need manual fixes
faber check ../my-service
```

### GitHub Actions CI Integration

Generated CI runs `make ci-fast` and a mainline `make vuln` job, not `faber check` (see [Generated App Blueprint](/guide/project-blueprint.md#layers-and-capabilities)). To also run the audit in CI, add the steps below and pin the release you run locally. `faber check` audits against the binary that runs it, so an unpinned install can fail unrelated pull requests when a new release adds managed files or base invariants. `faber check . --json` exits `0` when every rule passes and `1` otherwise, with a `hint` on each failing finding:

```yaml
- name: Install faber
  run: |
    # <version>: keep equal to faber_version in .faber.json; bump it in the same PR as faber update
    curl -fsSL https://raw.githubusercontent.com/opus-domini/faber/main/install.sh \
      | bash -s -- --no-completion --version <version>
    echo "$HOME/.local/bin" >> "$GITHUB_PATH"

- name: Audit Golden Path compliance
  run: faber check . --json
```

## More Options

### Team Defaults via Environment Variables

Set optional environment variables to avoid repeating flags across repositories:

```bash
export FABER_MODULE_PREFIX=github.com/your-org
export FABER_AUTHOR="Your Team"

# Optional default language for docs/ and specs/, as a BCP-47 tag such as en or pt-BR (default: en)
export FABER_LANG=en
# Or configure living docs and specs independently:
# export FABER_DOCS_LANG=en
# export FABER_SPECS_LANG=pt-BR
```

[CLI Commands: Environment Variables](/reference/cli.md#environment-variables) lists every variable, and [CLI Commands: Locale Precedence](/reference/cli.md#locale-precedence) shows how they combine with flags.

### Additional Capabilities, Locales, and Interactive Mode

Run these from the directory that holds your projects (`cd ..` if you are still inside `flag-service/`), so new repositories are created as siblings instead of nested inside `flag-service/`:

```bash
# PostgreSQL (pgx/v5) + embedded Vite + React + TypeScript SPA in web/
faber new billing-api --module github.com/acme/billing-api --cli --api --storage postgres --web

# Localized starter docs (built-in en and pt-BR; other valid BCP-47 tags are recorded but render English)
# specs_lang sets the language sdlc-* skills write specs/ in; the managed specs/README.md stays English
faber new orders-api --cli --api --storage --lang pt-BR
faber new audit-api --cli --api --docs-lang en --specs-lang pt-BR

# Preview the file plan as JSON without writing anything to disk
faber new preview-service --cli --api --storage --dry-run --json

# Launch the guided terminal wizard interactively
faber new --interactive
```

For daily `Makefile` targets such as `make test-short` and `make docs-serve`, see [Audit Rules and Makefile: Makefile Targets Reference](/reference/audit-and-makefile.md#makefile-targets-reference).

## Next Steps

- [Generated App Blueprint](/guide/project-blueprint.md): inspect the generated layers, `depguard` rules, stack trade-offs, and greenfield vs brownfield boundaries.
- [Evolving Generated Apps](/guide/evolving-apps.md): follow concrete vertical-slice recipes, daily verification commands, sharp-edge fixes, and escape hatches.
- [Operating Model](/overview/sdlc-model.md): learn the spec-driven workflow, `.work/` workspace, and Agentic Verification Pyramid.
- [CLI Commands](/reference/cli.md): inspect every command flag, exit code, `faber init` ownership diagram, and `faber update` decision tree.
- [Manifest (.faber.json)](/reference/manifest.md): read the manifest fields, the managed files, and what is safe to edit by hand.
- [Audit Rules and Makefile](/reference/audit-and-makefile.md): review the base invariants, capability rules, and `Makefile` targets.

---

Next: [Generated App Blueprint](/guide/project-blueprint.md)
