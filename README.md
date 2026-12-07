<div align="center">
    <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/assets/images/logo.png" />
        <source media="(prefers-color-scheme: light)" srcset="docs/assets/images/logo-light.png" />
        <img src="docs/assets/images/logo.png" alt="Faber logo" width="320" />
    </picture>
    <hr />
    <p><strong>Craft Go repositories with real guardrails, not just prompts. Built for humans and AI agents.</strong></p>
    <p>
        <a href="https://pkg.go.dev/github.com/opus-domini/faber"><img src="https://pkg.go.dev/badge/github.com/opus-domini/faber.svg" alt="Go Package Docs Badge"></a>
        <a href="https://github.com/opus-domini/faber/actions/workflows/ci.yml"><img src="https://github.com/opus-domini/faber/actions/workflows/ci.yml/badge.svg" alt="CI Badge"></a>
        <a href="https://github.com/opus-domini/faber/blob/main/LICENSE"><img src="https://img.shields.io/github/license/opus-domini/faber.svg" alt="License Badge"></a>
        <a href="https://github.com/opus-domini/faber/releases"><img src="https://img.shields.io/github/v/release/opus-domini/faber" alt="Release Badge"></a>
    </p>
</div>

*Faber* (Latin: artisan, builder) is a standalone, org-agnostic Go CLI compiled as a single static binary (`CGO_ENABLED=0`) for creating structured Go repositories, adopting existing brownfield repositories safely, auditing compliance in CI, and evolving SDLC harness files over time without drift.

<p align="center">
  <a href="https://opus-domini.github.io/faber/">Documentation</a> &bull;
  <a href="https://github.com/opus-domini/faber/releases">Releases</a> &bull;
  <a href="#quickstart">Quickstart</a>
</p>

## Why Faber Exists

When writing code becomes fast and cheap with AI agents, engineering bottlenecks move elsewhere:

1. **Clear intent without heavy ceremony:** chat-only coding loses requirements in ephemeral threads and forces reviewers into diff archaeology, while heavy waterfall processes stall even simple bugfixes. `faber` versions text-only specifications in `specs/` separately from living documentation in `docs/`, with three risk-proportional tracks (`fast`, `standard`, and `architectural`).
2. **Architecture and test invariants enforced by tools, not hope:** instructions in `AGENTS.md` are probabilistic and erode during large refactors. `faber` turns boundaries into deterministic failures via `depguard` (`golangci-lint` v2), `scripts/go-test-nonempty.sh` (preventing `go test -run` false positives that exit `0` after running zero tests), `TestDocsSidebar` (preventing broken links or orphaned docs), `faber check` (14 base invariants, including `.work/` gitignored and zero binary media or HTML previews in `specs/`), and uniform `make ci-fast`/`ci-full` gates.
3. **Testing philosophy hardened against Goodhart's Law:** aggressive line-coverage floors incentivize agents to fabricate test theater. `faber` pairs a modest sanity floor (`75%` in `faber`, `65%` in generated templates) with the **Anti-Test-Theater** rule (`sdlc-review` Axis 5), exit-code and JSON output contracts, negative proofs, a hardened E2E golden matrix, and native Go fuzzing (`Fuzz*`, zero extra dependencies).
4. **Explicit lifecycle, locale control, and unified local workspace (`.work/`):** every repository tracks `.faber.json` with capabilities, explicit `docs_lang` and `specs_lang` locales (defaulting to `"en"`), and SHA-256 digests for the **13 managed harness files** (8 `sdlc-*` skills including `sdlc-preview` assets/guard script and `sdlc-challenge`, `specs/README.md`, `scripts/go-test-nonempty.sh`, and `internal/contract/docs_test.go`). All gitignored local state lives under one `.work/` root: `.work/tmp/` holds disposable outputs (logs, coverage, benchmarks, previews, cleaned by `make clean`), `.work/refs/` preserves external references, CI publishes coverage for 7 days via `upload-artifact`, and durable visuals live in `docs/assets/`.
5. **Agent-First CLI with zero TUI bloat:** rejects `bubbletea`/`lipgloss`/`huh` to preserve 1 direct dependency (`cobra`) and a lean static binary (~6 MB), using zero-dep TTY/`NO_COLOR`-aware ANSI styling (no alt-screen or OSC 10/11 probes), strict PTY guards (`CI`/`FABER_NON_INTERACTIVE`, never ambushing `faber new <name>`), a hardened stdlib wizard with inline retry, `--dry-run`, guaranteed `--json` output even on errors, and semantic exit codes (`0`, `1`, `64`).

## Installation

Install the latest checksum-verified release of `faber` into `~/.local/bin/faber` along with shell completion (`bash`, `zsh`, or `fish`):

```bash
curl -fsSL https://raw.githubusercontent.com/opus-domini/faber/main/install.sh | bash
```

To build and install from a local source checkout instead, run `mise install && ./install.sh --from-source` (or `make install` for the binary only). You can also run `./install.sh --release` inside a checkout to download a prebuilt binary from GitHub Releases.

Every published release includes per-platform archives (`linux`/`darwin`, `amd64`/`arm64`), CycloneDX SBOMs, a SHA-256 checksums manifest (`faber-<version>-checksums.txt`), and a keyless Sigstore `cosign` bundle (`faber-<version>-checksums.txt.bundle`) signed via GitHub Actions OIDC. See [Releasing & Verification](docs/reference/releasing.md) for manual `cosign` verification instructions.

The installer never requires `sudo` and never edits `.bashrc` or `.zshrc`.

## Quickstart

```bash
# 1. Install the latest verified release binary + shell completion
curl -fsSL https://raw.githubusercontent.com/opus-domini/faber/main/install.sh | bash

# 2. Verify your local environment
faber doctor

# 3. Create a new composable Go repository (--storage without a value defaults to sqlite)
faber new flag-service --cli --api --storage
cd flag-service && make tidy && make ci-fast

# 4. Adopt an existing Go repository safely (without touching business code or legacy skills)
faber init ../my-service --dry-run
faber init ../my-service

# 5. Audit compliance locally or in CI
faber check ../my-service --json

# 6. Evolve the 13 managed harness files with 3-way SHA-256 protection
faber update ../my-service --dry-run
```

Optional team defaults and multi-locale examples:

```bash
export FABER_MODULE_PREFIX=github.com/your-org
export FABER_AUTHOR="Your Team"

# PostgreSQL (pgx/v5) + embedded Vite + React + TypeScript SPA in web/
faber new billing-api --cli --api --storage postgres --web

# Localized starter docs/specs (built-in en and pt-BR; any BCP-47 tag supported)
faber new orders-api --cli --api --docs-lang en --specs-lang pt-BR
```

## Composable Capabilities (`faber new` and `faber init`)

| Flag | What it adds / audits |
|---|---|
| *(base)* | `.faber.json` (capabilities, `docs_lang`, `specs_lang`, SHA-256 baseline), `mise.toml`, `.golangci.yml` v2 (`depguard`), `Makefile` (`ci-fast`/`ci-full`/`test-short`/`coverage-html`/`fuzz`/`fix`/`docs-check`/`docs-serve`), single `.work/` workspace (`.work/tmp/` disposable + `.work/refs/` preserved), `scripts/go-test-nonempty.sh`, hardened GitHub Actions (with coverage summary + 7-day artifact upload), Docsify (`docs/` + `TestDocsSidebar`), `AGENTS.md`, 8 `sdlc-*` skills (structured under `.agents/skills/`), `specs/README.md` |
| `--cli` | Grouped Cobra command tree (`doctor`, `version`, `completion` + `serve`/`daemon`) with Agent-First contract (`--json` even on errors and exit codes `0`, `1`, `64`) |
| `--api` | `net/http` server with `/healthz`, `/api/v1/status`, DTOs separated from `internal/domain`, and graceful shutdown |
| `--storage [engine]` | `internal/storage` port + `depguard`-isolated adapter: `sqlite` (default when `--storage` has no value), `postgres` (`pgx/v5`), `mysql`, or `mariadb` (`go-sql-driver/mysql`) |
| `--web` | Vite + React + TypeScript web app in `web/` (idiomatic Go layout with `dev-web`/`build-web`/`test-web` wired into `make build` and `make ci-fast`) embedded via `internal/ui` (`//go:embed`) (enables `--api`) |
| `--daemon` | Lifecycle manager in `internal/daemon/` + user systemd unit |
| `--omarchy` | Embedded Omarchy bar plugin in `internal/omarchy/plugin/` (`//go:embed`) + `Makefile` targets (enables `--cli`; `faber check` also recognizes legacy `packaging/omarchy/manifest.json`) |

Both `faber new` and `faber init` also accept `--lang <bcp47>`, `--docs-lang <bcp47>`, and `--specs-lang <bcp47>` (with `FABER_LANG`, `FABER_DOCS_LANG`, and `FABER_SPECS_LANG` environment defaults) to configure project documentation and specification locales while keeping code, commits, and canonical skills in English.

## Living Documentation (Docsify)

```bash
make docs-serve
```

The `docs-serve` target (`[blocking]`) serves `docs/` on loopback (`http://127.0.0.1:3000` by default, configurable via `DOCS_HOST` and `DOCS_PORT`). Browse the published portal at [opus-domini.github.io/faber](https://opus-domini.github.io/faber/) or read locally from [Quickstart](docs/getting-started/quickstart.md), [Generated App Blueprint](docs/guide/project-blueprint.md), [Evolving Generated Apps](docs/guide/evolving-apps.md), [CLI Commands](docs/reference/cli.md), [Audit Rules & Makefile](docs/reference/audit-and-makefile.md), [SDLC Skills Catalog](docs/reference/skills.md), and [ADRs](docs/adr/README.md).

## Contributing & Security

- Contributions are welcome! See [CONTRIBUTING.md](CONTRIBUTING.md) for prerequisites, quality gates, commit conventions, and the SDLC workflow.
- For security guarantees and private vulnerability reporting, see [SECURITY.md](SECURITY.md).

## License

Released under the [MIT License](LICENSE).
