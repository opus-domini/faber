# Quickstart

This guide covers two entry paths: scaffolding a new Go repository from scratch (**greenfield** with `faber new`) or safely adopting an existing Go repository (**brownfield** with `faber init`), keeping both continuously auditable with `faber check` and upgradeable with `faber update`.

## 1. Set Up the Toolchain and Install into `$PATH`

```bash
mise install
./install.sh
faber doctor
```

`install.sh` builds the binary with embedded version and commit metadata, installs it to `~/.local/bin/faber`, and configures shell completion (`bash`, `zsh`, or `fish`) without editing `.bashrc`/`.zshrc` and without requiring `sudo`. `faber doctor` verifies required workflow tools (`go`, `git`, `make`, and `golangci-lint`) and optional tools (`mise`, `govulncheck`, `node`, `npm`). To compile only inside the checkout, run `make build` (`./bin/faber`).

### Verify a Downloaded Release

To install a prebuilt release binary without building from source, run `./install.sh --release` (or pipe `install.sh` from GitHub). Every release ships `faber-<version>-checksums.txt` covering all archives and CycloneDX SBOMs by SHA-256, plus a keyless Sigstore `cosign` bundle (`faber-<version>-checksums.txt.bundle`). `install.sh` verifies the SHA-256 checksum automatically; when downloading assets manually, verify the signature first:

```bash
VERSION=0.1.0
cosign verify-blob \
  --bundle "faber-${VERSION}-checksums.txt.bundle" \
  --certificate-identity-regexp '^https://github\.com/opus-domini/faber/\.github/workflows/release\.yml@' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  "faber-${VERSION}-checksums.txt"

sha256sum --ignore-missing -c "faber-${VERSION}-checksums.txt"
```

See [Releasing & Verification](/reference/releasing.md) for the complete release pipeline, artifact inventory, and recovery flow.

To avoid repeating flags across multiple repositories for your team or organization, set optional environment defaults:

```bash
export FABER_MODULE_PREFIX=github.com/your-org
export FABER_AUTHOR="Your Team"

# Optional: configure default BCP-47 language for docs/ and specs/ (default: en)
export FABER_LANG=en
# Or split living docs and specifications independently:
# export FABER_DOCS_LANG=en
# export FABER_SPECS_LANG=pt-BR
```

## 2. Path A: Create a New Project (`faber new`)

Non-interactive mode (recommended for automation, CI, and AI agents):

```bash
# CLI + HTTP API + SQLite service (--storage without a value defaults to sqlite)
faber new flag-service \
  --module github.com/acme/flag-service \
  --description "Feature flag service" \
  --cli --api --storage \
  --non-interactive

# PostgreSQL (pgx/v5) + embedded Vite + React + TypeScript SPA in web/
faber new billing-api \
  --module github.com/acme/billing-api \
  --cli --api --storage postgres --web \
  --non-interactive

# Localized project with pt-BR starter docs and specs (or split locales)
faber new orders-api \
  --module github.com/acme/orders-api \
  --cli --api --storage \
  --lang pt-BR \
  --non-interactive

faber new audit-api \
  --module github.com/acme/audit-api \
  --cli --api \
  --docs-lang en --specs-lang pt-BR \
  --non-interactive
```

Add `--dry-run` (and optionally `--json`) to preview the full file plan without writing anything to disk. For guided terminal input, run `faber new` with no arguments (inside a TTY) or pass `faber new --interactive`. When `<name>` is already supplied (`faber new flag-service`), the wizard never opens automatically unless `--interactive` is passed explicitly.

Validate the newly generated repository through the single `Makefile` quality interface:

```bash
cd flag-service
make tidy
make ci-fast
```

### Daily Workflow with the `Makefile`

Both `faber` itself and generated repositories share the same development, verification, and documentation targets:

```bash
make test-short     # Fast test loop (-short -race -shuffle=on, skips slow golden matrix)
make test-coverage  # Coverage in .work/tmp/coverage.out against modest floor (75% faber / 65% templates)
make coverage-html  # Generates .work/tmp/coverage.html and prints a file:// URL (never launches a browser)
make fuzz           # Runs native Go Fuzz* targets (FUZZ_TIME=15s by default)
make fix            # Formats Go code (golangci-lint fmt) and runs go mod tidy
make docs-serve     # [blocking] Serves docs/ at http://127.0.0.1:3000 (DOCS_HOST / DOCS_PORT)
make clean          # Removes bin/, dist/, .work/tmp/, and legacy profiles (preserves .work/refs/)
```

## 3. Path B: Adopt an Existing Go Repository (`faber init`)

In an existing Go repository (with `go.mod` at root and no `.faber.json`), run `faber init` (alias `adopt`). It installs only the **9 managed harness files**, writes `.faber.json` (including explicit `docs_lang` and `specs_lang`, defaulting to `"en"`), preserves business code, CI, `.gitignore`, and legacy skills, and returns an actionable residual checklist for remaining manual tweaks.

```bash
# 1. Preview adoption, warnings (legacy skills, allowlist .gitignore), and manual checklist
faber init ../my-service --dry-run

# 2. Override capabilities or project locales explicitly when needed
faber init ../my-service --cli --omarchy --lang pt-BR --dry-run

# 3. Apply safe adoption (aborts with zero disk writes if any managed file conflicts)
faber init ../my-service

# 4. Overwrite diverging canonical harness files or re-initialize .faber.json explicitly
faber init ../my-service --force
```

After resolving the manual items reported in the checklist (for example, adding `persist-credentials: false` in CI or creating `docs/_sidebar.md`), verify 100% compliance:

```bash
faber check ../my-service
```

## 4. Ongoing Maintenance (`faber check` and `faber update`)

Once `.faber.json` is committed in the repository, continuous maintenance follows a predictable loop:

```bash
# Audit compliance, .faber.json manifest, and capability rules (CI-ready)
faber check ../my-service --json

# Preview upgrades to the 9 managed files and detect local conflicts
faber update ../my-service --dry-run

# Apply safe upgrades (preserves locally customized files; use --force to overwrite)
faber update ../my-service
```

### GitHub Actions CI Integration Example

```yaml
- name: Audit Golden Path compliance
  run: faber check . --json
```

The command exits with code `0` when all invariants pass and `1` on drift, emitting a structured `hint` for every failed check.
