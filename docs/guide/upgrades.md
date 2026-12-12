# Upgrade safely

A successful upgrade can still leave work for your team. Faber replaces the shared files. You decide how the project calls them. This guide uses the change from a plain Go test filter to a guarded documentation check as a worked example.

## Existing packages stay with the team

Projects generated with v0.3.0 may have `internal/domain/health.go` and `storage.Store`. New starters use `internal/health` and `health.Pinger`. An update refreshes the shared files and leaves your application, tests, local agent instructions and lint rules in place. Keep your current layout if it works. If you choose the new structure, treat it as a separate code change. Move the callers, tests, import rules and diagrams together. [ADR 0008](/adr/0008-application-boundaries.md) explains the trade-off.

## Choose the binary

Read `faber version --json` and the repository’s `faber_version` in `.faber.json`. Choose the [release](/reference/releasing.md) you want to evaluate. Work from a clean, reviewable branch. The documentation follows the source tree, so older binaries can differ from the behavior described here.

| Recorded baseline | Running binary | Result with these guards |
|---|---|---|
| `dev` | `dev` or a release | Can apply changes. |
| Release | Same or newer release | Can apply changes after preflight. |
| Release | Older release | Audit fails the manifest rule. Update and forced replacement are refused. |
| Release | `dev` | Read-only audit and `update --dry-run` are available. The preview has `preview_only: true`. Applying is blocked. |
| Unsupported schema | Any binary that cannot read it | Install a compatible release. Keep the manifest intact. |

**For projects on v0.2.1 and earlier** — use the newer binary for the preview. Those older tools lack the downgrade guard and can apply non-conflicting changes even when other files conflict. Pin the binary in automation. Installing a new version on one machine cannot constrain older copies elsewhere.

## Read the preview

```bash
faber update . --dry-run
faber update . --dry-run --json
```

Read the report as a list of decisions.

| Field | Decision |
|---|---|
| `previous_version`, `target_version` and `manifest_updated` | Which versions are being compared? Will the manifest change even if the managed files stay the same? |
| `changes` and `conflicts` | Which managed files would change? Review local edits before proceeding. |
| `checklist` | Which structural rules fail outside the managed files? Assign each item to a maintainer. |
| `assessment.advice` | Does the suggested Make change apply to this project? Inspect custom wrappers before editing. |
| `assessment.capabilities` | Compare `declared`, `inferred` and `rules`. An unconventional layout can be intentional. An empty rule list means no capability-specific check ran. |
| `assessment.retired_files` | Which entries are outside the current managed set? Inspect their contents and callers. Regular updates keep both the files and their recorded hashes. |

A preview can exit `0` with a checklist. Exit `1` with `conflicts` means the update is blocked. An [error envelope](/reference/cli.md#json-error-envelope) means the command could not produce the report.

## Resolve a conflict

Suppose `specs/README.md` contains your team’s review policy. Start with `git diff -- specs/README.md`. For changes already committed, compare against the same file from a fresh starter made with the recorded release. Save the local policy in `AGENTS.md` or a separate skill. Once you have accounted for every local change, restore the managed file to the recorded content or the new canonical content and repeat the preview.

With these guards, any conflict stops the entire update before writing. Counts describe the plan in that case. `--force` replaces **all** conflicting managed files, so reserve it for a deliberate decision to discard those differences. Writes are atomic per file. If an I/O failure interrupts application, inspect the diff and preview again before retrying.

## Review the Go pin

The current starter pins Go `1.27.5`. Existing repositories own their toolchain settings. When changing the pin, check `go.mod`, `mise.toml`, `GOTOOLCHAIN` in Make and any independent CI image together. Run `faber doctor`, your tests and `make vuln` with the new toolchain. An upgrade of the shared files leaves all those settings alone.

## Wire the documentation test

For an upgrade from v0.2.1, inspect the `docs-check` target in your **team-owned Makefile**. Updating `scripts/go-test-nonempty.sh` alone cannot change a Make recipe that still calls `go test -run` directly.

After reviewing the preview, apply with the chosen release.

```bash
faber update .
```

Keep your prerequisites and local flags. Replace the direct invocation with a recipe like the one below. The second line starts with a tab. Make turns `$$` into the single end anchor that Go needs.

```makefile
docs-check: check-go
	GOCMD="$(GOCMD)" ./scripts/go-test-nonempty.sh TestDocsSidebar -count=1 -run '^TestDocsSidebar$$' ./internal/contract
```

Use `check-go` only if that target exists. If the old expression selected multiple tests, give **each** required test its own invocation. For example, Faber itself also checks page references. Its second line runs the following command.

```makefile
	GOCMD="$(GOCMD)" ./scripts/go-test-nonempty.sh TestDocsReferences -count=1 -run '^TestDocsReferences$$' ./internal/contract
```

A generated project includes just the sidebar test. Keep the repository’s actual test names. [Prove a check works](/guide/verification.md) demonstrates both failure modes.

## Verify the result

```bash
git status --short
faber update . --dry-run --json
faber check .
make docs-check
make ci-fast
```

On a converged project the second preview shows zero creates, updates and conflicts, with `manifest_updated: false`. Check `previous_version` and `target_version` too. A release can change only the manifest. Inspect the diff, including any workflow version pin. Report what ran locally and link to CI for the reviewed revision when it finishes.

## Compare several repositories

Use Bash and `jq` with an explicit list of paths. This example prints one record per command, preserves the exit code and distinguishes an error envelope from a normal report. It performs no writes to the projects.

```bash
for repo in ../ledger ../orders; do
  for command in check update; do
    args=("$command" "$repo" --json)
    if [[ "$command" == update ]]; then args+=(--dry-run); fi
    status=0
    report=$(faber "${args[@]}") || status=$?
    jq -ce --arg repo "$repo" --arg cmd "$command" --argjson status "$status" '
      {repo: $repo, command: $cmd, exit: $status} +
      if has("error") then {error}
      elif $cmd == "check" then
        {passed, failed: [.findings[] | select(.passed == false) | .id]}
      else
        {previous_version, target_version, preview_only, manifest_updated,
         created, updated, conflicts, checklist: [.checklist[].id],
         review: .assessment.advice, retired: .assessment.retired_files}
      end' <<<"$report" || exit 1
  done
done
```

Use a CLI with the [current JSON fields](/reference/cli.md#json-output-by-command). This is an inventory, so inspect the `exit` field on **every** record. An audit can pass while an upgrade still needs manual review. Keep reports local when they include private paths. Track repeated manual changes before deciding to automate more of the process.
