# Repository Guidelines: faber

`faber` is an engineering harness for people and AI agents. Its Go CLI installs shared skills and checks repository structure without requiring any application toolchain.

## Language & Conventions

- **Code, comments, CLI, Makefile, commits:** `en`
- **Living documentation (`docs/`):** `en`
- **Specs (`specs/`):** `en`
- **Canonical Faber skills (`.agents/skills/`):** single-source English instructions; generated artifacts follow the configured `docs/` and `specs/` languages above (also persisted in `.faber.json`).
- Keep deterministic validation, comparison and recovery in the Go CLI. Skills describe when to invoke Faber and which decisions require judgment. Use direct CLI examples and keep shell programs out of `SKILL.md`.

## Architecture & Enforced Boundaries

`depguard` in `.golangci.yml` enforces the boundaries below with one strict allow-list per package. An import that is not listed fails `make lint`, so a new dependency between packages is always an edit to that file.

- `cmd/faber/`: minimal entrypoint; delegates directly to `internal/cli.Execute(ctx)`.
- `pkg/faber/`: public contract (version, commit, and sentinel errors). **Never imports `internal/`.**
- `internal/safefs/`: confined file I/O using `os.OpenRoot`, ancestor and leaf symlink rejection, the check that a planned write could start, and atomic writes. **Stdlib leaf package.**
- `internal/lang/` validates language tags without depending on CLI or execution packages.
- `internal/manifest/` stores schema 4 (and reads schema 3), content languages, release precedence with the same-release rule of the portal, SHA-256 baselines and the rule for which paths Faber may own.
- `internal/templates/` embeds the shared workflow and the optional portal: the files Faber keeps under `docs/assets/faber/` and the starter files a team owns. Keep it independent of CLI and execution packages.
- `internal/audit/` verifies the installed harness and workspace without running project code.
- `internal/updater/` owns every write of `managed_files` in the manifest: it preflights the one-time adoption and later updates, records and ejects the portal, preserves team files and refuses conflicts before writes.
- `internal/workspace/` prepares and protects the checkout, verifies Git policy, reads the committed versions of a file and confines cleanup to declared temporary material.
- `internal/cli/` owns commands, the single layout of text reports (`report.go`: title, aligned rows, result, hints), ANSI styling, exit codes (0, 1, 64) and machine-readable output.
- `internal/markdown/` identifies top-level source lines and validates shared record structure.
- `internal/spec/` creates a spec and inspects its dated Markdown records, checks structural traceability, guards evidence edits and decides which approval waits and what changed since the last one.
- `internal/ui/` serves the interface of `faber ui` on loopback: the bundle the binary embeds and a read-only JSON API over the inspection of the specs, with record content rendered inert. It never writes and is independent of the portal.
- `internal/portal/` creates the team's starter files of the optional site, checks navigation, manages ADR catalogs, checks disposable previews and serves local docs.
- `internal/contract/`: contract tests for Docsify `docs/_sidebar.md` and directory-index integrity (`TestDocsSidebar`); Faber sidebar section paths, links, images, and heading anchors in `docs/` and the root Markdown files, ported from the Docsify the portal loads and verified case by case against it in `make test-portal` (`TestDocsReferencesHeadingIDs`, `TestDocsReferencesLinkTargets`), backticked `Test*`/`Fuzz*` names, and the managed-file table in `docs/reference/manifest.md` (`TestDocsReferences`); the table of diagram variables in `docs/project/documentation.md` against the shipped theme (`TestDocsNameEveryDiagramVariable`); byte-for-byte sync between every managed file of this repository, the skills and its own portal under `docs/assets/faber/`, and the embedded assets, with the digests in `.faber.json` (`TestOwnManagedFilesAreTheShippedOnes`); and a deny-list scan of the shipped harness templates for `faber`-only or vendor-only text and for text that sends an agent to `.faber.json` instead of the CLI (`TestHarnessPortableText`).
- `web/`: the source of the interface that `faber ui` serves (React, TanStack Router and Query, Tailwind), built by Vite+ with the Node the `Makefile` pins. `make build` writes its bundle to `internal/ui/dist/app/`, which is never committed, and Go ignores the directory. A package the source imports is under `dependencies` in `web/package.json`, the section the bundle carries.
- `cmd/versions/` and `internal/versions/`: tooling of this repository, outside the product. The inventory of every third-party version Faber ships or builds with, the offline checks of `make ci-fast` (every written version is listed, copies agree, the portal loads exact versions, `THIRD_PARTY_NOTICES` holds the license files of what the binary links) and the comparison with the sources behind `make versions-check`. No product package imports them, and no release carries them.

## Primary Commands (Single Interface)

Always use `Makefile` targets so local runs match CI identically:

- `make docs-serve`: serve Docsify documentation locally on loopback (`127.0.0.1:3000`) `[blocking]`.
- `make test-comparison`: check the workflow matrix and product filters against a running docs server.
- `make test-adr`: check catalog navigation and search against a running docs server with `agent-browser`.
- `make test-portal`: build the binary, create a portal in a temporary repository and check the default site and a customized one with `agent-browser`. The browser checks refuse an `agent-browser` other than the one the `Makefile` pins (`make install-agent-browser` or `mise install`).
- `make build`: build the interface (`build-web`), then the binary into `bin/faber` (`build-go`). `make build-go` alone embeds the bundle `internal/ui/dist/app/` already holds: in a fresh clone or after `make clean` there is none, and that binary refuses `faber ui` and runs every other command.
- `make web-check`: format, lint, types and tests with coverage of `web/`, with Vite+.
- `make web-dev`: serve the interface from its sources on `127.0.0.1:5173` `[blocking]`, with `/api` sent to `bin/faber ui --port 3100`.
- `make test-ui`: build, serve the specs of a temporary project with `faber ui` and read them with `agent-browser`, under the policy of the server.
- `make test`: run Go tests with `-race -shuffle=on`.
- `make test-short`: run fast Go tests (`-short -race -shuffle=on`).
- `make test-coverage`: run tests with the minimum coverage gate (`COVERAGE_MIN=75`, profile at `.work/tmp/coverage.out`).
- `make coverage-html`: generate HTML coverage report at `.work/tmp/coverage.html` and print its `file://` URL.
- `make fuzz`: run all native Go `Fuzz*` targets (`FUZZ_TIME=15s` per target).
- `make fix`: run `fmt` (`golangci-lint fmt`), `tidy` and `vp check --fix` in `web/`.
- `make lint`: run `golangci-lint run` (including `depguard`).
- `make docs-check`: run `TestDocsSidebar` (links and orphan pages across `docs/_sidebar.md` and linked directory indexes such as `docs/internals/adr/README.md`), `TestDocsReferences` (Faber sidebar section paths, body links and anchors in `docs/` and the root Markdown files, cited test names, and the managed-file table), `TestDocsNameEveryDiagramVariable` (the guide to the portal lists every public `--diagram-*` variable of the shipped theme, and no other), `TestDocumentedWorkflow` (the tutorial's example records stay valid, and the output shown in the README and the guides is what the commands print), and `TestDocsNameNoPinnedVersion` (no page of `docs/` outside the ADRs names the exact version of a pinned library beside its name).
- `make self-check`: run `bin/faber check` against this repository.
- `make ci-fast`: fast Pull Request gate (`tidy-check`, `fmt-check`, `vet`, `lint`, `test-coverage`, `docs-check`, `web-check`, `build`, `self-check`).
- `make test-upgrade` exercises versioned updates and conflicts with locally built binaries, without downloading a release.
- `make ci-full` runs `ci-fast`, `test-upgrade` and `vuln`.
- `make versions-check` compares every pinned version and its advisories with their sources (network) and fails when an entry is behind or a source gave no answer; its last line says which. Built on its own, the command exits 1 for the first and 2 for the second. A release pull request runs it in `Fast CI Gate (PR)`, and `.github/workflows/versions.yml` builds it every week and keeps one issue.
- `make clean`: remove `bin/`, `dist/`, `.work/tmp/`, the bundle under `internal/ui/dist/app/`, and stray root coverage/test files (preserving `.work/refs/` and `.work/notes/`).

## SDLC Workflow & Proportionality

Canonical skills live in `.agents/skills/`:

1. `faber-requirements`: discovery and requirements (`specs/.../requirements.md`, full or 4-section compact format), read-only.
2. `faber-research`: the answer to one question, with recommendations the next records link and their sources (`specs/.../research.md`, references in `.work/refs/`), read-only.
3. `faber-plan`: technical design and milestone declarations grouped into tasks, validations and closure criteria (`specs/.../plan.md`), read-only.
4. `faber-execution`: incremental milestone execution on a feature branch with verified evidence in `execution.md`, post-review `fix(review):` remediation, and local commits only with explicit user authorization.
5. `faber-review`: independent adversarial audit of the diff against requirements, plan, architecture and test quality (writes only `specs/.../review.md`, with one `### EVAL-001` per evaluation and a computed verdict section).
6. `faber-docs`: living documentation sync in `docs/` (Mermaid first, durable images in `docs/assets/<topic>/`) and `docs/internals/adr/`.
7. `faber-preview` *(optional, read-only)*: uses `faber ui` to read a whole spec in a browser. Hypothetical designs stay in separate mockups under `.work/tmp/previews/` and must pass `faber preview check`. Record accepted decisions in Markdown.
8. `faber-challenge` *(optional, read-only)*: bounded adversarial review of a hard-to-reverse decision before implementation, summarized in the existing `specs/` record or ADR.

### Proportionality Tracks

- **Fast track** (simple bugfix or small localized adjustment): issue/context -> branch implementation + `make ci-fast` -> PR.
- **Standard track** (feature or significant change): `faber-requirements` -> *(human gate)* -> `faber-plan` -> *(human gate)* -> `faber-execution` -> `faber-review` -> `faber-docs` -> PR.
- **Architectural track** (new cross-cutting capability or migration): standard track with the Full Format `requirements.md` plus an ADR under `docs/internals/adr/`; `faber-research` (using `.work/refs/`) is optional.

## Non-Negotiable Quality, Zone, and Evidence Rules

- **A checkbox is evidence, never intent:** mark `[x]` only after verification ran after the latest edit.
- **Anti-Test-Theater and non-empty filters:** write tests that prove invariants, contracts, negative cases, edge cases, and `Fuzz*` (never `_ = fn()`, getter-only tests, or implementation-mirroring mocks). Run focused Go tests via `scripts/go-test-nonempty.sh <TestName> -count=1 -run '^<TestName>$' <package>`.
- **Unified local workspace (`.work/`):** `.work/` is always gitignored (`work-gitignored`). Write disposable outputs (logs, test results, coverage, benchmarks, previews) under `.work/tmp/` (cleaned by `make clean`), never at the repository root; `faber check` (`ephemeral-artifacts-in-work`) fails only on root coverage/test-result files. Store external references in `.work/refs/` (preserved by `make clean`).
- **Ignored by allowlist:** the root `.gitignore` ignores every path it does not allow, and `web/.gitignore` does the same inside `web/`. A new file is invisible to `git status` until its path is allowed, so add a new top-level file or directory, or a new kind of file in `web/`, to the allowlist in the same change.
- **Optional personal scratchpad (`.work/notes/`):** preserved by `make clean` and gitignored; strictly for human use, never for formal plans, scripts, or `faber-*` skill input.
- **Strict separation of historical records and living docs:** `specs/` stores point-in-time text/Mermaid records only (binary media and HTML previews are blocked by `specs-no-binaries`); living documentation lives in `docs/` (durable images only under `docs/assets/<topic>/`). Code and `docs/` never depend on `specs/` or `.work/tmp/previews/`.
- **External `git worktree` only (4 triggers):** place worktrees only as siblings outside the repo at `../.worktrees/<repo>/<slug>` (never inside repo root) for parallel execution, baseline comparison, hotfix with a dirty tree, or clean review verification.
- **Safe Git hygiene:** make product changes on a dedicated branch with Conventional Commits; never run `commit`, `push`, `reset --hard`, `checkout --`, or `amend` without explicit authorization.
