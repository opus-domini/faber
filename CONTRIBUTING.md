# Contributing to Faber

Thank you for considering a contribution. Faber is a Go CLI and eight Markdown skills, and it is built with its own workflow: every change that needed a decision has a record under [`specs/`](specs/).

## Ways to help

- **Report a bug or a confusing message.** Open an issue with the command, its output and `faber version`.
- **Improve the documentation.** The published site is the [`docs/`](docs/) directory.
- **Propose a change.** For anything beyond a small fix, open an issue first, so the scope is agreed before the code.
- **Report a vulnerability.** Privately, as [SECURITY.md](SECURITY.md) describes.

## Set up

```bash
git clone https://github.com/opus-domini/faber.git
cd faber
mise install     # Go and golangci-lint at the versions pinned in mise.toml
make build       # builds bin/faber
make ci-fast     # the gate every pull request runs
```

Without [mise](https://mise.jdx.dev/), install the versions listed in `mise.toml` yourself. Nothing else is required.

## Choose a track

Faber asks for process in proportion to risk. So does this repository.

| Change | What to do |
|---|---|
| Small, local fix | Branch, change, `make ci-fast`, pull request. |
| Feature or behavior change | Requirements, plan, implementation and review, each recorded in a spec under `specs/`. Use the `faber-*` skills or write the records by hand. |
| Cross-cutting or hard to reverse | The same, plus a decision record under `docs/internals/adr/`. |

[Tracks and approvals](docs/workflow/lifecycle.md#proportionality-tracks) explains how to choose.

## Commands

| Command | Use |
|---|---|
| `make ci-fast` | Formatting, lint, tests with coverage, documentation checks, build and self-check. Run it before every push. |
| `make test` | Go tests with the race detector, in random order. |
| `make lint` | `golangci-lint`, including the import rules between packages. |
| `make fix` | Format the code and tidy `go.mod`. |
| `make docs-check` | Navigation, links, anchors, cited tests and the worked example. |
| `make docs-serve` | Serve the documentation at `http://127.0.0.1:3000`. |
| `make ci-full` | `ci-fast` plus the upgrade exercises and the vulnerability scan. Needs Bash and Python 3. |

`make help` lists every target. Disposable output goes under `.work/tmp/`, never at the repository root.

## What a good change looks like

- **Tests that can fail.** Assert observable behavior and include an input that must be rejected. A test that cannot fail proves nothing.
- **Package boundaries.** The [package map](docs/internals/architecture.md#package-map) says what each package owns. `make lint` enforces the import rules.
- **Skills and their copies.** A skill lives in `.agents/skills/` and, byte for byte, in `internal/templates/assets/harness/`. Change both, then run `bin/faber update` to refresh the digests in `.faber.json`. Skills hold judgment. A rule a program can check belongs in the CLI, and a skill asks the CLI instead of reading `.faber.json`: `TestHarnessPortableText` fails otherwise.
- **Documentation with the change.** Update the page that describes the behavior you changed, then look at it with `make docs-serve`. Quote real output only.
- **Conventional Commits.** `feat:`, `fix:`, `docs:` and the others. The changelog and the version number are generated from them.
- **English.** Code, comments, documentation and records in this repository are in English.

## Pull requests

Say what changed and why. List the commands you ran and their results, and name anything you could not verify. Small pull requests get reviewed faster.
