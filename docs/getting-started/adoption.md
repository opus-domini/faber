# Adopt an existing Go repository

You have a working service. The first decision is whether Faber’s shared files and conventions fit the project. Start with a preview. You can stop there and keep using your existing tooling.

**Check the prerequisites first.** The managed documentation test uses `os.Root.ReadFile`, which needs a Go 1.25 or newer toolchain. It expects at least one linked page in `docs/_sidebar.md`. The test runner uses Bash, `awk`, `tee` and `mktemp`. Adoption leaves `go.mod` and your CI toolchain unchanged, so review both before installing the test.

## Read the proposed changes

[Install Faber](/getting-started/quickstart.md#_1-install-faber), then run the following from a repository with a root `go.mod`. If `.faber.json` already exists, use the [upgrade guide](/guide/upgrades.md).

```bash
faber init . --dry-run
faber init . --dry-run --json
```

Read the report in this order.

1. **Project.** Compare the module, languages and capabilities to the service you operate. A custom directory can hide a capability from inference. Preview explicit choices with `faber init . --dry-run --api --storage postgres --docs-lang en`. Use the same flags when applying.
2. **Changes.** Inspect every `conflict`. Exit `1` with conflicts means no files were written. A common collision is an existing `internal/contract/docs_test.go`. Keep useful team tests in another file and check for a duplicate `TestDocsSidebar` before continuing.
3. **Warnings.** Check which paths Git will track, especially in repositories using an allowlist. Keep your own agent skills outside the managed set.
4. **Checklist.** These items describe work the team owns. A preview can exit `0` with `audit_passed: false`. That means the files can be installed while structural issues remain.

## Try a small example

From a spare directory, create a minimal Go module to see the difference between successful adoption and a passing audit.

```bash
mkdir ledger && cd ledger
go mod init example.com/ledger
faber init . --dry-run
faber init .
faber check .
```

Expect `init` to create [13 managed files](/reference/manifest.md#managed-files) and `.faber.json`. Expect `check` to exit `1`. This module lacks CI, documentation, a Makefile and other conventions. Read the hint beside each failure.

One concrete issue affects the next test run. The new documentation test expects at least one linked page. In this **empty example only**, create a page and point the sidebar to it.

```bash
mkdir docs
printf '# Ledger\n' > docs/README.md
printf '%s\n' '- [Overview](/README.md)' > docs/_sidebar.md
./scripts/go-test-nonempty.sh TestDocsSidebar -count=1 -run '^TestDocsSidebar$' ./internal/contract
```

Now the sidebar test passes. The `docs-docsify` audit rule still needs `docs/index.html` and `docs/.nojekyll`. The test checked the links, while the audit looked for the files needed to serve the site.

## Apply the parts your team owns

For a real service, work on a reviewable branch and start from the preview you agreed on. Run `faber init .` with your chosen flags and inspect `git status --short`, including new files. Avoid `--force` while you are deciding what to keep.

| Area | What to review |
|---|---|
| Documentation | Link existing pages from `docs/_sidebar.md` or a linked directory index. A bare `/` alone does not exercise a page. Check for orphaned pages. |
| Build | [Wire the named test](/guide/upgrades.md#wire-the-documentation-test) into `docs-check`. Confirm that `ci-fast` runs it and `ci-full` includes your mainline checks. |
| CI and lint | Reconcile `.github/workflows/ci.yml`, `.golangci.yml` and tool pins with your actual packages. Use [the rule descriptions](/reference/audit-and-makefile.md) to interpret findings. |
| Team policy | Write local instructions in `AGENTS.md`, ignore `.work/` and track the manifest alongside the shared files. |

To compare with a working example, generate a reference **outside** your repository. Use the same module path and capabilities. Choose a fresh directory.

```bash
faber new ledger --dir ../ledger-example --module example.com/ledger --git-init=false
```

Review the differences individually. Copying the entire starter over a working repository can replace your application. Once the team has wired the checks, run `faber check .` and `make ci-fast`. Review the evidence from both before merging.

**Next exercise** — [Break a documentation link and repair it](/guide/verification.md).
