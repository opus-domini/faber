<div align="center">
    <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/assets/images/logo.png" />
        <source media="(prefers-color-scheme: light)" srcset="docs/assets/images/logo-light.png" />
        <img src="docs/assets/images/logo.png" alt="Faber logo" width="320" />
    </picture>
    <hr />
    <p><strong>Craft Go repositories with guardrails that fail the build, not just prompts. Built for humans and AI agents.</strong></p>
    <p>
        <a href="https://pkg.go.dev/github.com/opus-domini/faber"><img src="https://pkg.go.dev/badge/github.com/opus-domini/faber.svg" alt="Go Package Docs Badge"></a>
        <a href="https://github.com/opus-domini/faber/actions/workflows/ci.yml"><img src="https://github.com/opus-domini/faber/actions/workflows/ci.yml/badge.svg" alt="CI Badge"></a>
        <a href="https://github.com/opus-domini/faber/blob/main/LICENSE"><img src="https://img.shields.io/github/license/opus-domini/faber.svg" alt="License Badge"></a>
        <a href="https://github.com/opus-domini/faber/releases"><img src="https://img.shields.io/github/v/release/opus-domini/faber" alt="Release Badge"></a>
    </p>
</div>

Conventions written only in prose, such as `AGENTS.md` or review comments, drift as people and AI coding agents change a Go codebase; a check that fails in CI does not. `faber` is a single static Go binary for Go teams that let agents change their code: `faber new` scaffolds a repository with `depguard` package boundaries, a `make ci-fast` gate, and `sdlc-*` agent skills (composing optional `--cli`, `--api`, `--storage`, `--web`, `--daemon`, and `--omarchy` capabilities), `faber init` adopts an existing Go repository, and `faber check` audits both.

Apart from the one-time `faber new` scaffold, `faber` stays out of your application code: `faber init` and `faber update` write only `.faber.json` and the [managed harness files](https://opus-domini.github.io/faber/#/reference/manifest). They replace whole files instead of merging edits and keep a locally edited file as a `conflict` unless you pass `--force`. `faber check` is static: it verifies that required files, targets, and settings exist, not that they work.

<p align="center">
  <a href="https://opus-domini.github.io/faber/">Documentation</a> &bull;
  <a href="https://github.com/opus-domini/faber/releases">Releases</a> &bull;
  <a href="#try-it">Try It</a>
</p>

## Try It

Install `faber`, check your toolchain, scaffold a service, run its local CI gate, and audit it:

```bash
curl -fsSL https://raw.githubusercontent.com/opus-domini/faber/main/install.sh | bash
faber doctor
faber new my-api --cli --api --storage
cd my-api && mise install
make tidy && make ci-fast
faber check .
```

If `~/.local/bin` is not on your `PATH`, the installer prints the `export PATH=...` line to add. If `faber doctor` reports `golangci-lint` missing or older than v2, continue: `mise install` inside the generated project provisions the pinned version; activate mise in your shell, or prefix the `make` commands with `mise exec --`, so the pinned tools are on your `PATH`. The [Quickstart](https://opus-domini.github.io/faber/#/getting-started/quickstart) covers prerequisites, installer options, setups without mise, running the service, and adopting an existing repository with `faber init`.

## Documentation

The portal at [opus-domini.github.io/faber](https://opus-domini.github.io/faber/) lists these pages in sidebar order. To read them locally from a clone, run `make docs-serve`; it blocks and serves `docs/` on `http://127.0.0.1:3000` by default.

| Page | What you find there |
|---|---|
| [Overview](https://opus-domini.github.io/faber/#/) | What `faber` is, its capability flags and design choices, its scope and limits, and the repository lifecycle |
| [Quickstart](https://opus-domini.github.io/faber/#/getting-started/quickstart) | Install `faber`, create and run a repository, adopt an existing one, and keep the harness current |
| [Generated App Blueprint](https://opus-domini.github.io/faber/#/guide/project-blueprint) | The layers, `depguard` boundaries, design choices, and testing baseline of a generated application |
| [Evolving Generated Apps](https://opus-domini.github.io/faber/#/guide/evolving-apps) | Recipes that keep `depguard` green, the daily verification loop, common failures and fixes, and harness upgrades |
| [Operating Model](https://opus-domini.github.io/faber/#/overview/sdlc-model) | How a change moves from request to merged pull request: proportionality tracks, the skill at each step, artifact zones, and the verification pyramid |
| [CLI Commands](https://opus-domini.github.io/faber/#/reference/cli) | Every command with its flags, defaults, environment variables, exit codes, and JSON contract |
| [Manifest (.faber.json)](https://opus-domini.github.io/faber/#/reference/manifest) | The manifest's fields, the managed harness files it tracks, and the rules for editing both |
| [Audit Rules and Makefile](https://opus-domini.github.io/faber/#/reference/audit-and-makefile) | What each `faber check` rule matches and what each `Makefile` target does |
| [SDLC Skills Catalog](https://opus-domini.github.io/faber/#/reference/skills) | What each `sdlc-*` skill may write and produce, how locales apply, and how to load the skills in your agent |
| [Releasing and Verification](https://opus-domini.github.io/faber/#/reference/releasing) | The published release artifacts, how to verify a download, and the maintainer release pipeline |
| [Faber CLI Internals](https://opus-domini.github.io/faber/#/architecture/overview) | How `faber` itself is built: package layers, `depguard` rules, how it verifies its own claims, and its limitations |
| [Decisions (ADRs)](https://opus-domini.github.io/faber/#/adr/) | The architecture decision records behind `faber`, each with its context, decision, rejected alternatives, and trade-offs |

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for prerequisites, quality gates, the workflow and proportionality tracks, commit style, and the pull request checklist.

## Security

See [SECURITY.md](SECURITY.md) for the security model, supported versions, and how to report a vulnerability privately.

## License

`faber` is released under the [MIT License](LICENSE).
