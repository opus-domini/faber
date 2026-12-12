# Build and evolve Go applications

Faber combines a Go project generator with a way to work with AI agents. Start with a runnable application, decide where a new rule belongs and carry verified improvements from one repository to the next. [Why Faber?](/overview/why.md)

## Where are you starting?

<nav class="learning-paths" aria-label="Getting started">

- [**Build a Go service** Generate an HTTP service with SQLite and make your first request.](/getting-started/quickstart.md)
- [**Adopt an existing repo** Preview the files Faber would add and fit them into your build.](/getting-started/adoption.md)
- [**Upgrade safely** Protect local edits and identify the work your team still owns.](/guide/upgrades.md)

</nav>

## Two ways to learn

<nav class="learning-paths" aria-label="Learning paths">

- [**Application engineering** Follow a request through a Go service. Decide when to add a package, isolate a driver or share a rule between HTTP and the CLI.](/application/architecture.md)
- [**AI-assisted engineering** Lead a change across sessions. Decide what the agent can do, when a person must decide and which test could disprove the result.](/overview/harness.md)

</nav>

Both paths meet in [Build your first feature](/guide/first-feature.md). A flag expires at noon. Should it still work at exactly noon? See how that decision travels from a conversation to a Go test, a SQLite lookup and two clients.

## What does a green check prove?

Someone renames a Go test. The old filter selects nothing and the package still passes. Faber ships a script that requires a passing test by name. [Reproduce the failure and fix it](/guide/verification.md) in a disposable project.

| Question | Command | What you learn |
|---|---|---|
| Is the rule in place? | `faber check .` | Which files, settings and declared capabilities match structural rules. |
| Does it catch a mistake? | `make docs-check` | Whether the named test catches a broken sidebar link. |
| Will this change build? | `make ci-fast` | Whether the code you tested passes the local build and quality checks. |

Each command has a different scope. A successful local build leaves remote CI, release and runtime behavior to be verified separately. [Lead a change](/overview/sdlc-model.md) shows how to record those distinctions.

## What stays in your hands

`faber new` writes a complete starter once. After that, the team owns application code, dependencies, Make targets, CI and living documentation. `faber init` and `faber update` manage [13 files and a manifest](/reference/manifest.md), including the documentation test, the test runner and the shared agent skills. See [how to work with agents](/overview/sessions.md) and [how to review a change](/overview/review.md).

Your project can run its checks without installing Faber in CI. If you already maintain a different build system or documentation format, preview the [audit rules](/reference/audit-and-makefile.md) before adopting the full convention.

## Explore the design

Follow a request through the [generated application](/guide/project-blueprint.md), see how [Faber tests its own promises](/architecture/overview.md), or read [why upgrades stop on conflicts](/adr/0007-ownership-and-evidence.md). Each decision record includes the alternatives considered and the costs of the choice.
