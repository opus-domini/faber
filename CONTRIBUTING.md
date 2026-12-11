# Contributing to Faber

Thank you for your interest in contributing to **Faber**. This guide explains how to set up your environment, run the quality gates, and follow the repository workflow.

## Prerequisites

Activate the pinned toolchain defined in `mise.toml` (Go, Node.js, `golangci-lint` and `govulncheck`):

```bash
mise install
```

If you do not use `mise`, install the exact versions listed in `mise.toml` manually along with `git`, `make`, and `python3` (used by `make docs-serve`). Verify your environment with:

```bash
make build
./bin/faber doctor
```

The complete suite needs a full Git checkout with the historical release commits, npm, Bash, a C compiler for race tests, and access to dependency registries on a cold cache. A shallow checkout cannot reproduce the historical builds.

## Choose the right proof

| Change | What to demonstrate |
|---|---|
| Audit rule | A failing example, a passing example and a hint that a maintainer can act on. Keep inspection read-only. |
| Managed file | Update the embedded source, sync the local copy, then exercise a conflicting edit and a second upgrade. |
| Generated starter | Build it as a user would and check a representative failure. |
| Public guide | Follow the commands in a disposable directory. Check the expected failure as well as the recovery. Preview at desktop and phone widths with `make docs-serve`. |

When proposing a breaking change, include migration guidance for existing repositories. [The upgrade guide](docs/guide/upgrades.md) shows how to separate automatic file changes from work that belongs to a team.

## Quality Gates

Local development and GitHub Actions share the same `Makefile` targets:

```bash
make test-short     # Fast Go test loop (-short -race -shuffle=on, skips slow golden matrix)
make test           # Full Go tests with -race and -shuffle=on (includes Fuzz* regression corpora)
make fuzz           # Run native Go Fuzz* targets (FUZZ_TIME=15s by default)
make fix            # Format Go code (golangci-lint fmt) and tidy go.mod/go.sum
make docs-check     # Check docs links, anchors, orphan pages, cited test names, and the managed-file table
make self-check     # Build bin/faber and audit this repository against every base invariant
make ci-fast        # Pull request gate: tidy-check, fmt-check, vet, lint, test-coverage, docs-check, build, self-check
make test-generated # Full builds for three generated applications, including web
make test-upgrade   # Historical releases, conflicts, repeat runs and downgrade refusal
make ci-full        # ci-fast + test-generated + test-upgrade + govulncheck
```

Before opening a pull request, ensure `make ci-fast` (and `make ci-full` when changing dependencies or tooling) passes.

## Workflow & Proportionality Tracks

This repository follows the same Pragmatic SDD harness it generates. Read [`AGENTS.md`](AGENTS.md) and [`specs/README.md`](specs/README.md) before starting substantial changes, and choose the track proportional to your change:

- **Fast track:** isolated bugfix, copy tweak, or low-risk configuration change. Branch, add regression tests, run `make ci-fast`, and open a pull request.
- **Standard track:** new feature, CLI flag, template capability, or multi-package refactor. Write a specification (`specs/{YYYY-MM}/{DD}-{slug}/spec.md`) and implementation plan (`plan.md`), implement milestone by milestone, perform a review, and update living docs in `docs/`.
- **Architectural track:** boundary changes, new storage engines, manifest schema changes, or contract breaks. Follow the standard track with a Full Format specification and a permanent ADR under `docs/adr/`, optionally adding external research (`.work/refs/`, gitignored).

### Workspace & Artifact Hygiene

- **Local scratch and references:** keep disposable logs, test results, coverage profiles, benchmarks, and previews under `.work/tmp/` (cleaned by `make clean`), never at the repository root, and external reference clones under `.work/refs/` (preserved by `make clean`). Never commit files from `.work/`. `faber check` (`ephemeral-artifacts-in-work`) fails only on the root coverage and test-result names that `make clean` removes.
- **No binaries in `specs/`:** keep `specs/` to text and Markdown. `faber check` (`specs-no-binaries`) rejects binary media and HTML previews (`.png`, `.jpg`, `.jpeg`, `.gif`, `.webp`, `.webm`, `.mp4`, `.pdf`, `.html`, `.htm`) inside `specs/`. Place durable diagrams (prefer Mermaid text-first) or visual assets in `docs/assets/<topic>/` and link them from `docs/`.
- **Managed harness sync:** the 13 files under `internal/templates/assets/harness/` are the single source of truth for this repository's 13 [managed harness files](docs/reference/manifest.md#managed-files). They cover every file under `.agents/skills/sdlc-*/` (8 skills, including `sdlc-preview`'s `assets/preview-shell.html` and `scripts/check-preview.sh`), `specs/README.md`, `scripts/go-test-nonempty.sh`, and `internal/contract/docs_test.go`. Edit the templates, not the repository copies, then rebuild with `make build` and sync this repository with `./bin/faber update .` so `TestSkillsCanonicalSync` and `make self-check` stay green. Keep that text portable: `faber init` ships it to adopted repositories driven by any agent, and `TestHarnessPortableText` fails on `faber`-only or vendor-only phrases such as `faber new`, `make self-check`, or `.claude`. This repository also commits the relative `.claude/skills/<name>` symlinks that `make skills-link` creates, so Claude Code loads the same canonical skills; run `make skills-link` again when a skill is added.
- **Docs asset mirror:** `docs/assets/css/theme.css` and the scripts in `docs/assets/js/` must stay byte-identical with their copies under `internal/templates/assets/base/docs/assets/`. `TestDocsAssetsSync` (`internal/contract/skills_sync_test.go`) enforces this for every pair it lists, so edit both copies in the same commit. To add an asset, also add its pair to that test, its entry to `internal/templates/render.go` (so `faber new` writes it), and its `<link>` or `<script>` tag to both `docs/index.html` and `internal/templates/assets/base/docs/index.html.tmpl`. Generated repositories receive these assets only through new scaffolds; `faber update` does not touch them.
- **Language:** all code, comments, CLI messages, documentation, ADRs, canonical skills, and specifications in `faber` itself are written in English.

## Commit Style

Use [Conventional Commits](https://www.conventionalcommits.org/) in English with clear, atomic scopes:

- `feat(cli): add --lang, --docs-lang, and --specs-lang flags`
- `fix(updater): reject symlinked manifest targets during preflight`
- `docs(adr): add ADR 0006 for English core and project locales`
- `test(manifest): cover default en fallback for legacy v1 manifests`
- `chore(deps): bump golangci-lint to v2.15.0`

## Pull Request Checklist

Every change reaches `main` through a pull request: the `Main Restrictions` ruleset rejects direct pushes and requires a passing `Fast CI Gate (PR)` check.

- [ ] `make ci-fast` passes with zero lint or test failures.
- [ ] New or changed behavior includes black-box tests (no test theater; negative proofs where invariants apply).
- [ ] Public behavior changes are reflected in `docs/` (and `docs/_sidebar.md` for new pages).
- [ ] Architectural decisions are recorded in `docs/adr/`.
- [ ] No binary media or HTML previews were added under `specs/` (`specs-no-binaries`), and no files from `.work/` were committed.

## Releases

Releases are automated through [Release Please](.github/workflows/release-pr.yml) and [GoReleaser](.github/workflows/release.yml) and are never published manually from developer workstations:

1. Merging Conventional Commits to `main` triggers `.github/workflows/release-pr.yml`, which opens or updates the Release Please pull request (`CHANGELOG.md` and `.github/.release-please-manifest.json`).
2. Merging that Release Please pull request (a repository admin merges it with `gh pr merge <number> --squash --admin`, because it has no `Fast CI Gate (PR)` run) triggers `.github/workflows/release.yml`, which verifies the exact merge commit SHA, waits for the mainline `ci.yml` push run on that SHA to pass, creates the `vX.Y.Z` tag and GitHub Release, and runs GoReleaser to build static binaries, generate SPDX JSON SBOMs, compute SHA-256 checksums, and sign the checksums manifest with keyless `cosign` via GitHub Actions OIDC.
3. To validate packaging locally without publishing, run `make release-check` or `make release-snapshot` (clean up with `make clean`). See [Releasing and Verification](docs/reference/releasing.md) for recovery procedures and signature verification.
