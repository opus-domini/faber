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
mise install     # Go, Node, golangci-lint, govulncheck and agent-browser at the pinned versions
make build       # builds the interface, then bin/faber
make ci-fast     # the gate every pull request runs
```

Without [mise](https://mise.jdx.dev/), install the Go that `go.mod` names and the Node that the `Makefile` names in `NODE_VERSION`, then `make install-golangci-lint` and `make install-govulncheck`. `make lint`, `make vuln` and the targets that use Node refuse another version and name both. Nothing else is required for `make ci-fast`.

Node builds the interface of `faber ui`, in `web/`, and nothing else. `make build` installs its packages from `web/package-lock.json` with their install scripts off and embeds the bundle in the binary. A plain `go build` needs no Node and embeds the bundle `internal/ui/dist/app/` already holds, as `make build-go` does: in a fresh clone or after `make clean` there is none, and that binary refuses `faber ui` and runs every other command. A package the source of `web/src` imports is under `dependencies` in `web/package.json`, the section the bundle carries, and every other one is under `devDependencies`. Tests (`*.test.ts`, `*.test.tsx`) and the files that support them (`test-*.ts`, `test-*.tsx`) stay out of the bundle, and `TestTheBundleImportsItsDependenciesAlone` names any other file that imports a package of development.

The browser checks drive Chrome with [`agent-browser`](https://github.com/vercel-labs/agent-browser), which comes from npm and so needs Node: `mise install` or `make install-agent-browser` installs the pinned version, and the checks refuse another one. Run `agent-browser install` once to download its Chrome, the stable Chrome for Testing of that day, or name a Chrome you have in `AGENT_BROWSER_EXECUTABLE_PATH`. CI runs `agent-browser install` on each run of `Interface in a browser`, so the suite reads the interface in the latest stable Chrome.

## Work on the interface

Run `bin/faber ui --port 3100` and, in a second terminal, `make web-dev`. Open `http://127.0.0.1:5173` for live edits. The development server forwards API requests to the first process. Use `make test-ui` to check the bundle inside the binary with its actual content policy.

Keep `web/src/main.tsx` small. The other files at that level, `api.gen.ts` and `routeTree.gen.ts`, are generated.

| In `web/src/` | What belongs there |
| --- | --- |
| `app/`, `api/` | App creation, the page frame, theme and shared queries. The root observes the project and the spec frame observes the selected spec. |
| `routes/`, `navigation/` | Route declarations and loaders, URL parsing, history, focus and scroll restoration. Keep linkable selections in the URL. |
| `domain/` | Pure functions over the API records. Keep React and TanStack out of these modules. |
| `components/` | Reusable controls and layout. Pass data and handlers as props. |
| `spec/` | The spec frame, tabs, sources and shared record components. Only `RecordContent` inserts markup prepared by the server. |
| `views/<name>/` | The list and each spec view have their own folder. Keep selectors, hooks and sections local until another view uses them. |
| `styles/`, `i18n/` | Define design tokens for both themes in `styles/tokens.css`. Use semantic roles such as `text-accent` and `bg-warning-ground`. Put translated labels in `i18n/words.ts`. |
| `testing/` | Shared fixtures and test helpers. Keep each test beside the code it exercises. |

`make web-check` checks imports in the domain and shared controls, React hooks, the markup boundary and contrast across themes. It also runs the interface tests with coverage.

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
| `make ci-fast` | Formatting, lint, tests with coverage, documentation checks, the checks of the interface, build and self-check. Run it before every push. |
| `make test` | Go tests with the race detector, in random order. |
| `make lint` | `golangci-lint`, including the import rules between packages. |
| `make fix` | Format the code, the interface included, and tidy `go.mod`. |
| `make web-check` | Format, lint, types and tests with coverage of the interface in `web/`, with Vite+. |
| `make web-dev` | Serve the interface from its sources at `http://127.0.0.1:5173`, reloading on each edit, with `/api` sent to `bin/faber ui --port 3100`. |
| `make docs-check` | Navigation, links, anchors, cited tests, the diagram variables, the worked example and pinned versions. |
| `make docs-serve` | Serve the documentation at `http://127.0.0.1:3000`. |
| `make ci-full` | `ci-fast` plus the upgrade exercises and the vulnerability scan. Needs Bash, Python 3, `jq` and `sha256sum`. |
| `make versions-check` | Compare every pinned version and its advisories with their sources. Reaches the network. |
| `make test-portal` | Create a portal in a temporary repository and use it in a browser, with `agent-browser`. |
| `make test-ui` | Serve the specs of a temporary project with `faber ui` and read them in a browser, with `agent-browser`. |

`make help` lists every target. Disposable output goes under `.work/tmp/`, never at the repository root.

Both `.gitignore` files are allowlists: the root one ignores every path it does not allow, and `web/.gitignore` does the same inside `web/`. A new top-level file or directory, or a new kind of file in `web/`, does not appear in `git status` until you allow it there.

## What a good change looks like

- **Tests that can fail.** Assert observable behavior and include an input that must be rejected. A test that cannot fail proves nothing.
- **Package boundaries.** The [package map](docs/internals/architecture.md#package-map) says what each package owns. `make lint` enforces the import rules.
- **Skills and their copies.** A skill lives in `.agents/skills/` and, byte for byte, in `internal/templates/assets/harness/`. Change both, then run `bin/faber update` to refresh the digests in `.faber.json`. Skills hold judgment. A rule a program can check belongs in the CLI, and a skill asks the CLI instead of reading `.faber.json`: `TestHarnessPortableText` fails otherwise.
- **Documentation with the change.** Update the page that describes the behavior you changed, then look at it with `make docs-serve`. Quote real output only.
- **Conventional Commits.** `feat:`, `fix:`, `docs:` and the others. The changelog and the version number are generated from them.
- **English.** Code, comments, documentation and records in this repository are in English.

## Move a version

Faber ships the latest stable version of every third-party thing it pins, and a release pull request fails while one is behind ([ADR 0010](docs/internals/adr/0010-latest-stable-versions.md)). A scheduled workflow keeps an issue open with what is behind.

1. Run `make versions-check` with a GitHub token, as in `GH_TOKEN="$(gh auth token)" make versions-check`: without one, GitHub answers 60 requests an hour, fewer than a comparison makes. Each row names the file and the line where a version is written, the written version and the one that counts. A release counts seven days after its publication, or at once when it fixes an advisory that affects the written one.
2. Change the version there. A tool's version in the `Makefile` has a copy in `mise.toml`, and `TestCopiesOfAVersionAgree` names both when they differ. An action is pinned by the commit of its release, with the version in a comment. A package of the interface moves in `web/package.json` and then `npm install` in `web/` writes the lockfile: Vite+ chooses the versions of Vite and Vitest that its `overrides` repeat, and `@vitest/coverage-v8` follows Vitest, so those three move with Vite+.
3. For Docsify, Prism or Mermaid, change the address in the shipped template under `internal/templates/assets/`, and its integrity hash where the loader writes one, run `make build` and `bin/faber update`, and read the release notes of the library. Run `make test-portal`, then `make test-mermaid`, `make test-adr` and `make test-comparison` against `make docs-serve`.
4. When a Go module joins or leaves the binary, or its license files change, `TestNoticesCoverWhatTheBinaryLinks` fails: `go test ./internal/versions -run '^TestNoticesCoverWhatTheBinaryLinks$' -update` rewrites `THIRD_PARTY_NOTICES`, the license files every release archive carries. Read the diff before committing it.
5. Run `make ci-fast` and `make versions-check` again.

A version that cannot move yet gets a hold in `internal/versions/inventory.go`, with the reason and the day to look at it again. A file that ships or builds Faber cannot name a version the inventory does not list, nor fetch a package by a tag such as `@latest`, a range or a short version: `TestEveryWrittenVersionIsListed` fails and names it.

## Pull requests

Say what changed and why. List the commands you ran and their results, and name anything you could not verify. Small pull requests get reviewed faster.
