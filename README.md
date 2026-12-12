<div align="center">
    <picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/assets/images/logo.png" />
        <source media="(prefers-color-scheme: light)" srcset="docs/assets/images/logo-light.png" />
        <img src="docs/assets/images/logo.png" alt="Faber logo" width="320" />
    </picture>
    <hr />
    <p><strong>Build and evolve Go applications with people and AI agents.</strong></p>
    <p>
        <a href="https://pkg.go.dev/github.com/opus-domini/faber"><img src="https://pkg.go.dev/badge/github.com/opus-domini/faber.svg" alt="Go Package Docs Badge"></a>
        <a href="https://github.com/opus-domini/faber/actions/workflows/ci.yml"><img src="https://github.com/opus-domini/faber/actions/workflows/ci.yml/badge.svg" alt="CI Badge"></a>
        <a href="https://github.com/opus-domini/faber/blob/main/LICENSE"><img src="https://img.shields.io/github/license/opus-domini/faber.svg" alt="License Badge"></a>
        <a href="https://github.com/opus-domini/faber/releases"><img src="https://img.shields.io/github/v/release/opus-domini/faber" alt="Release Badge"></a>
    </p>
</div>

Faber grew out of carrying good ideas from one Go project to the next. How do you share a better check across existing repositories? How does a new agent know what a person already approved?

Faber combines a **Go project generator** with a **shared engineering harness**. A single CLI scaffolds applications, adopts existing repositories and previews upgrades. The working method gives people control over scope and design, and gives reviewers concrete evidence to check.

[Why Faber?](https://opus-domini.github.io/faber/#/overview/why) · [Application engineering](https://opus-domini.github.io/faber/#/application/architecture) · [Working with AI agents](https://opus-domini.github.io/faber/#/overview/sessions)

## Try Faber

[Install and verify a release](https://opus-domini.github.io/faber/#/getting-started/quickstart) and run `faber version --json`. To build this checkout locally, run `make build` and then `export PATH="$PWD/bin:$PATH"`.

**Upgrading from v0.2.1 or earlier?** Older binaries can apply changes despite conflicts. Use the [upgrade guide](https://opus-domini.github.io/faber/#/guide/upgrades) to choose a binary and update your documentation test recipe.

### Start a new service

```bash
faber new flag-service --cli --api --storage
cd flag-service
mise install
make tidy && make ci-fast
faber check .
```

You get a Go HTTP service, SQLite storage, a Cobra CLI and a CI workflow. [The walkthrough](https://opus-domini.github.io/faber/#/getting-started/quickstart) covers prerequisites, working without mise and the first request to `/healthz`. Start smaller with `faber new my-tool` or [explore the optional capabilities](https://opus-domini.github.io/faber/#/guide/project-blueprint).

### Evaluate an existing repository

```bash
faber init ../my-service --dry-run
```

This preview lists proposed changes, conflicts and work for the team. An already adopted project uses `faber update ../my-service --dry-run`. Both previews leave the repository untouched.

## What Faber manages

- **The team owns the application.** After creation, code, dependencies, CI, Makefile, linter configuration and living documentation stay under your control.
- **Faber maintains a small shared set.** Adoption and updates cover [13 files](https://opus-domini.github.io/faber/#/reference/manifest) and `.faber.json`. They include agent skills, a documentation test and a test runner. A conflict stops the entire write before it starts. Review any local edits before using `--force`.
- **You choose what runs.** `faber check` reads files and reports structural findings. `make ci-fast` runs the repository’s checks. The generated CI workflow works without the Faber binary.

## Learn by doing

In a Faber checkout, run `make example` to [build the first feature](https://opus-domini.github.io/faber/#/guide/first-feature). Test one expiry rule through both CLI and HTTP using real SQLite records. The starter itself stays free of demonstration business logic.

| If you want to… | Start here |
|---|---|
| Evaluate the cost of adoption | [Adopt an existing repository](https://opus-domini.github.io/faber/#/getting-started/adoption) |
| Interpret a preview and resolve conflicts | [Upgrade safely](https://opus-domini.github.io/faber/#/guide/upgrades) |
| Understand the shared working environment | [The engineering harness](https://opus-domini.github.io/faber/#/overview/harness) |
| Review work across people and agents | [Lead a change](https://opus-domini.github.io/faber/#/overview/sdlc-model) |
| Automate a read-only audit | [CLI and JSON](https://opus-domini.github.io/faber/#/reference/cli) |
| Understand the engineering trade-offs | [Architecture](https://opus-domini.github.io/faber/#/architecture/overview) · [Decision records](https://opus-domini.github.io/faber/#/adr/) |

Browse the [documentation](https://opus-domini.github.io/faber/) or run `make docs-serve` in a clone and open `http://127.0.0.1:3000`.

## Contribute

See [CONTRIBUTING.md](CONTRIBUTING.md) for the development workflow. Use [SECURITY.md](SECURITY.md) for private reports. Faber is available under the [MIT License](LICENSE).
