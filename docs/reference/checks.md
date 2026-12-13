# Repository checks

`faber check` answers one question: **is the workflow installed here intact?** It reads files, never runs project code and never judges what a record says.

```console
$ faber check
Faber check · /home/you/faber-lab
Harness X.Y.Z · Docs en · Specs en
  PASS  work-gitignored              root .gitignore protects .work/ (structural check outside Git)
  PASS  ephemeral-artifacts-in-work  no root test/coverage artifacts found
  PASS  specs-no-binaries            no binary files or HTML previews under specs/
  PASS  faber-skills                 all 8 canonical faber-* skills valid
  PASS  specs-contract               found specs/README.md
  PASS  faber-manifest               schema v3 (faber X.Y.Z, 11 managed files verified)
6 passed, 0 failed
```

The line under the title names the installed harness version and the [languages](cli.md#languages) of `docs/` and `specs/`. It is the place to read them: nobody needs to open `.faber.json`.

It exits 0 when every rule passes and 1 otherwise. A failed rule prints a `Hint:` line with the fix. Run it in CI to keep the installation from drifting.

## The six rules

| Rule | What must hold | Typical fix |
|---|---|---|
| `work-gitignored` | The root `.gitignore` ignores `.work/`, and Git tracks nothing inside it. | Run `faber init`, or untrack the files. |
| `ephemeral-artifacts-in-work` | No test result or coverage file at the repository root can reach a commit. One that Git ignores is left alone. | Write those outputs under `.work/tmp/`. |
| `specs-no-binaries` | `specs/` holds text only: no images, video, PDF or HTML, and no binary content under any other name. | Move durable images to `docs/assets/<topic>/`. |
| `faber-skills` | The eight `faber-*` skills exist, each with a name and a description. | Run `faber update`. |
| `specs-contract` | `specs/README.md` exists. | Run `faber update`. |
| `faber-manifest` | Every [managed file](manifest.md#managed-files) matches its digest and executable bit. | See [Resolve a conflict](../guides/upgrades.md#resolve-a-conflict). |

## What each check proves

A passing `faber check` says nothing about your feature. Each question has its own check, and each check leaves something to a person.

| Question | Check | Still needs judgment |
|---|---|---|
| Is the workflow installed intact? | `faber check` | Which version the team wants. |
| Is the specification complete? | `faber spec check <id>` | Whether it describes the right behavior. |
| Does every criterion have a validation? | `faber plan check <id>` | Whether that validation can catch a bug. |
| Does the code do what was specified? | Your own tests. [Prove they can fail](../guides/verification.md#mutate-the-rule). | Which revisions the result covers. |
| Is the review consistent? | `faber review check <id>` | The verdict itself, and permission to proceed. |

Unfinished initiatives never fail `faber check`. Record checks are [separate commands](cli.md#record-commands), so work in progress and a healthy installation can coexist.

Next: [How Faber works](../internals/architecture.md)
