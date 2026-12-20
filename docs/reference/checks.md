# Repository checks

Run `faber check` to verify the installed workflow and workspace. It reads files without running project code. To verify one spec, use the [individual record checks](#what-each-check-proves).

```console
$ faber check
Faber check · /home/you/faber-lab
  PASS  work-gitignored              root .gitignore protects .work/ (structural check outside Git)
  PASS  ephemeral-artifacts-in-work  no root test/coverage artifacts found
  PASS  specs-no-binaries            no binary files or HTML previews under specs/
  PASS  faber-skills                 all 8 canonical faber-* skills valid
  PASS  specs-contract               found specs/README.md
  PASS  faber-manifest               schema v4 (faber X.Y.Z, 10 managed files verified)
6 passed, 0 failed
```

It exits 0 when every rule passes and 1 otherwise. A failed rule prints a `Hint:` line with the fix. Run it in CI to keep the installation from drifting.

## The six rules

| Rule | What must hold | Typical fix |
|---|---|---|
| `work-gitignored` | The root `.gitignore` ignores `.work/`, and Git tracks nothing inside it. | Run `faber work prepare`, or untrack the files. |
| `ephemeral-artifacts-in-work` | At the root, `test-results`, `coverage.txt`, `coverage.out`, `cover.out` and `coverage.html` must be absent or both ignored and untracked by Git. | Write those outputs under `.work/tmp/`. |
| `specs-no-binaries` | Keep text records only. Faber rejects symlinks, non-regular files, known media, PDF and HTML extensions, and files with NUL bytes or invalid UTF-8 in the first 8 KiB. | Move durable images to `docs/assets/<topic>/` and disposable mockups to `.work/tmp/previews/`. |
| `faber-skills` | Each shared skill has a `SKILL.md` with the expected name and a description in its frontmatter. | Run `faber update`. |
| `specs-contract` | `specs/README.md` exists. | Run `faber update`. |
| `faber-manifest` | [Managed files](manifest.md#managed-files) match the digests in the manifest, including any recorded portal assets. | See [Resolve a conflict](../guides/upgrades.md#resolve-a-conflict). |

`faber-skills` and `faber-manifest` use the release named in `.faber.json` to choose the baseline.

| The manifest names | What the rules hold it to |
|---|---|
| An earlier release than the binary | What that release installed. An intact harness passes. When the shipped files differ, the report suggests `faber update --dry-run`, even when the newer release adds or retires a skill. |
| The same release as the binary | Exactly what the binary ships. A skill deleted together with its manifest entry is still missing, and so is any other difference between the two. |
| A newer release than the binary | `faber-manifest` fails. Install the recorded release or a newer one. |

A development build names no release. A manifest it wrote is checked against its recorded digests. A development binary can inspect a released harness and preview an update, but applying the update requires a release binary.

## What each check proves

A passing `faber check` says nothing about your feature. Each question has its own check, and each check leaves something to a person.

| Question | Check | Still needs judgment |
|---|---|---|
| Is the workflow installed intact? | `faber check` | Which version the team wants. |
| Are the research sections and source declarations in place? | `faber research check <id>` | Whether the sources support the recommendation. |
| Are criteria linked to requirements and their examples well formed? | `faber requirements check <id>` | Whether they describe the right behavior. |
| Are the reviewed scope and design current? | [`requirements show` and `plan show` with `--index --json`](cli.md#approvals-and-amendments) | Who decided, what they authorized and whether the source still applies. |
| Does a reviewed edit survive? | [Reconcile](cli.md#faber-requirements-reconcile) with the original proposal, independent reference, observed exit and any receipt. | Whether the proposal fulfilled the request, who wrote the file and whether another change is authorized. |
| Does every criterion have a validation? | `faber plan check <id>` | Whether that validation can catch a bug. [Impact responses](../guides/spec-ui.md#follow-an-expected-impact) are a separate question. |
| Do marks agree with the plan, requirements and execution history? | `faber execution check <id>` | Whether each verification ran and covered the recorded revision. |
| Does the code do what the requirements say? | Your own tests. [Prove they can fail](../guides/verification.md#mutate-the-rule). | Which revisions the result covers. |
| Is the review consistent? | `faber review check <id>` | The verdict itself, the reviewed revision and permission to proceed. |
| Does a mockup pass the offline checks? | [`faber preview check <path>`](cli.md#faber-preview-check) | Whether it works offline in a browser and the examples are clear. |

A draft can coexist with a healthy installation. [Record checks](cli.md#record-commands) exit 0 for a recognized record, even with open items or a `BLOCKED` verdict. Use [`faber status <id>`](cli.md#faber-status) for all five states and [`faber ui <id>`](../guides/spec-ui.md) to trace an item through the records.

[Next · How Faber works](../internals/architecture.md)
