# Quickstart

Go from zero to a guarded Go repository in under a minute, or adopt an existing Go repository safely without touching your application code.

## 1. Install Faber

Download the latest checksum-verified release binary to `~/.local/bin/faber` with shell completion (`bash`, `zsh`, or `fish`), then check your local toolchain:

```bash
curl -fsSL https://raw.githubusercontent.com/opus-domini/faber/main/install.sh | bash
faber doctor
```

The installer never requires `sudo` and never edits `.bashrc` or `.zshrc`. `faber doctor` checks required tools (`go`, `git`, `make`, `golangci-lint`) and optional tools (`mise`, `govulncheck`, `node`, `npm`).

For manual Sigstore `cosign` signature verification and SBOM checks, see [Releasing and Verification](/reference/releasing.md).

**Install from source:** inside a cloned checkout of `faber`, activate the pinned toolchain and build locally with `mise install && ./install.sh --from-source` (or `make build` for `./bin/faber`).

## 2. Create a Project

Run `faber new` with a project name and the capabilities you need (`--storage` without a value defaults to `sqlite`; passing `<name>` skips the interactive wizard automatically):

```bash
faber new flag-service --cli --api --storage
cd flag-service
make tidy
make ci-fast
```

Here is the core structure Faber generates (`56` files for `--cli --api --storage`):

```text
flag-service/
├── .faber.json                 # Capabilities, locales, and SHA-256 baseline (13 managed files)
├── .agents/skills/sdlc-*/      # 8 canonical SDLC skills (including structured assets/scripts)
├── .github/workflows/ci.yml    # Hardened CI (ci-fast + 7-day coverage artifact)
├── .golangci.yml               # golangci-lint v2 with depguard package boundaries
├── AGENTS.md                   # Repository contract for humans and AI agents
├── Makefile                    # Unified dev, test, fuzz, docs, and CI targets
├── cmd/flag-service/main.go    # Lean entrypoint wiring CLI, HTTP API, and SQLite
├── docs/                       # Docsify portal + ADR starter (verified by TestDocsSidebar)
├── internal/{api,cli,domain,storage,contract}/  # Isolated layers + docs contract test
├── scripts/go-test-nonempty.sh # Prevents false-positive empty go test -run runs
└── specs/README.md             # Text-only specification workflow contract
```

Run `faber check .` to verify all 14 base invariants plus capability checks:

```text
Faber Golden Path Audit: /path/to/flag-service
  [PASS] go-mod                 Go module manifest (found go.mod)
  [PASS] golangci-depguard      Linter v2 + depguard boundaries (.golangci.yml satisfies all required directives)
  [PASS] faber-manifest         Faber repository manifest (.faber.json) (schema v1 (faber 0.1.0, 13 managed files verified))
  [PASS] cap-sqlite-depguard    SQLite adapter boundary (depguard) (.golangci.yml enforces sqlite-adapter-boundary for modernc.org/sqlite)
  ...
Summary: 15 passed, 0 failed
```

## 3. Adopt an Existing Repository

In any existing Go repository with `go.mod` at root and no `.faber.json`, run `faber init` (alias `adopt`). It installs only the **13 managed harness files** and `.faber.json`, never touches business code, CI, `.golangci.yml`, `Makefile`, `.gitignore`, or legacy skills, and returns a residual checklist for any remaining manual tweaks. See the ownership boundary diagram in [CLI Commands](/reference/cli.md#faber-init).

```bash
# Preview adoption, warnings, and residual checklist without writing to disk
faber init ../my-service --dry-run

# Apply safe adoption (aborts with zero disk writes if any managed file conflicts)
faber init ../my-service

# Overwrite diverging canonical harness files or re-initialize .faber.json explicitly
faber init ../my-service --force
```

After resolving any manual checklist items (for example, adding `persist-credentials: false` in CI or creating `docs/_sidebar.md`), verify full compliance:

```bash
faber check ../my-service
```

## 4. Keep the Harness Updated

Once `.faber.json` is committed, audit compliance in CI and evolve the 13 managed harness files safely with 3-way SHA-256 protection:

```bash
# Audit compliance, .faber.json manifest, and capability rules
faber check ../my-service --json

# Preview harness upgrades and detect local customizations
faber update ../my-service --dry-run

# Apply safe upgrades (preserves locally edited files; pass --force to overwrite)
faber update ../my-service
```

### GitHub Actions CI Integration

Install `faber` in your workflow before running `faber check . --json` (exits `0` when all checks pass and `1` on drift, with a structured `hint` for every failed rule):

```yaml
- name: Install faber
  run: |
    curl -fsSL https://raw.githubusercontent.com/opus-domini/faber/main/install.sh | bash -s -- --no-completion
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

# Optional default BCP-47 language for docs/ and specs/ (default: en)
export FABER_LANG=en
# Or configure living docs and specs independently:
# export FABER_DOCS_LANG=en
# export FABER_SPECS_LANG=pt-BR
```

### Additional Capabilities, Locales, and Interactive Mode

```bash
# PostgreSQL (pgx/v5) + embedded Vite + React + TypeScript SPA in web/
faber new billing-api --module github.com/acme/billing-api --cli --api --storage postgres --web

# Localized starter docs and specs (built-in en and pt-BR; any BCP-47 tag supported)
faber new orders-api --cli --api --storage --lang pt-BR
faber new audit-api --cli --api --docs-lang en --specs-lang pt-BR

# Preview the file plan as JSON without writing anything to disk
faber new flag-service --cli --api --storage --dry-run --json

# Launch the guided terminal wizard interactively
faber new --interactive
```

For daily `Makefile` targets (`make test-short`, `make fuzz`, `make fix`, `make docs-serve`, `make clean`), see [Audit Rules and Makefile](/reference/audit-and-makefile.md).

## Next Steps

- [Generated App Blueprint](/guide/project-blueprint.md): inspect the generated layers, `depguard` rules, stack trade-offs, and greenfield vs brownfield boundaries.
- [Evolving Generated Apps](/guide/evolving-apps.md): follow concrete vertical-slice recipes, daily verification commands, sharp-edge fixes, and escape hatches.
- [Operating Model](/overview/sdlc-model.md): learn the spec-driven workflow, `.work/` workspace, and Agentic Verification Pyramid.
- [CLI Commands](/reference/cli.md): inspect every command flag, exit code, `faber init` ownership diagram, and `faber update` decision tree.
- [Audit Rules and Makefile](/reference/audit-and-makefile.md): review all 14 base invariants, capability rules, and `Makefile` targets.

---

Next: [Generated App Blueprint](/guide/project-blueprint.md)
