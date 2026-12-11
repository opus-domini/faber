# Verifiable engineering standards for Go

Faber is a standalone CLI for Go teams. It helps people and AI agents apply the same rules for package boundaries, tests and documentation, from the first build through later upgrades.

## Where are you starting?

<nav class="learning-paths" aria-label="Getting started">

- [**Build a Go service** Generate an HTTP service with SQLite and make your first request.](/getting-started/quickstart.md)
- [**Adopt an existing repo** Preview the files Faber would add and fit them into your build.](/getting-started/adoption.md)
- [**Upgrade safely** Protect local edits and identify the work your team still owns.](/guide/upgrades.md)

</nav>

## What does a green check prove?

Someone renames a Go test. The old filter selects nothing and the package still passes. Faber ships a script that requires a passing test by name. [Reproduce the failure and fix it](/guide/verification.md) in a disposable project.

| Question | Command | What you learn |
|---|---|---|
| Is the rule in place? | `faber check .` | Which files, settings and declared capabilities match structural rules. |
| Does it catch a mistake? | `make docs-check` | Whether the named test catches a broken sidebar link. |
| Will this change build? | `make ci-fast` | Whether the code you tested passes the local build and quality checks. |

Each command has a different scope. A successful local build leaves remote CI, release and runtime behavior to be verified separately. [Lead a change](/overview/sdlc-model.md) shows how to record those distinctions.

## What stays in your hands

`faber new` writes a complete starter once. After that, the team owns application code, dependencies, Make targets, CI and living documentation. `faber init` and `faber update` manage [13 files and a manifest](/reference/manifest.md), including the documentation test, the test runner and the agent instructions. We call this set the **harness**.

Your project can run its checks without installing Faber in CI. If you already maintain a different build system or documentation format, preview the [audit rules](/reference/audit-and-makefile.md) before adopting the full convention.

## Explore the design

Follow a request through the [generated application](/guide/project-blueprint.md), see how [Faber tests its own promises](/architecture/overview.md), or read [why upgrades stop on conflicts](/adr/0007-ownership-and-evidence.md). Each decision record includes the alternatives considered and the costs of the choice.
