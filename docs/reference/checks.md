# Repository checks

`faber check` answers one question: **is the workflow installed here intact?** It reads files, never runs project code and never judges what a record says.

```console
$ faber check
Faber check · /home/you/faber-lab
  PASS  work-gitignored              root .gitignore protects .work/ (structural check outside Git)
  PASS  ephemeral-artifacts-in-work  no root test/coverage artifacts found
  PASS  specs-no-binaries            no binary files or HTML previews under specs/
  PASS  faber-skills                 all 8 canonical faber-* skills valid
  PASS  specs-contract               found specs/README.md
  PASS  faber-manifest               schema v4 (faber X.Y.Z, 11 managed files verified)
6 passed, 0 failed
```

It exits 0 when every rule passes and 1 otherwise. A failed rule prints a `Hint:` line with the fix. Run it in CI to keep the installation from drifting.

## The six rules

| Rule | What must hold | Typical fix |
|---|---|---|
| `work-gitignored` | The root `.gitignore` ignores `.work/`, and Git tracks nothing inside it. | Run `faber work prepare`, or untrack the files. |
| `ephemeral-artifacts-in-work` | No test result or coverage file at the repository root can reach a commit. One that Git ignores is left alone. | Write those outputs under `.work/tmp/`. |
| `specs-no-binaries` | `specs/` holds text only: no images, video, PDF or HTML, and no binary content under any other name. | Move durable images to `docs/assets/<topic>/`. |
| `faber-skills` | Each shared skill of the installed harness exists, with a name and a description. | Run `faber update`. |
| `specs-contract` | `specs/README.md` exists. | Run `faber update`. |
| `faber-manifest` | Every [managed file](manifest.md#managed-files) matches the digest and the executable bit the manifest records. That covers the portal files of a repository that recorded its portal. | See [Resolve a conflict](../guides/upgrades.md#resolve-a-conflict). |

`faber-skills` and `faber-manifest` compare the repository with the release named in `.faber.json`, in one of two ways.

| The manifest names | What the rules hold it to |
|---|---|
| An earlier release than the binary | What that release installed. The check passes and hints at `faber update --dry-run`, even when the newer release adds or retires a skill. |
| The same release as the binary | Exactly what the binary ships. A skill deleted together with its manifest entry is still missing, and so is any other difference between the two. |

A development build names no release, so a manifest it wrote counts as an earlier one.

## What each check proves

A passing `faber check` says nothing about your feature. Each question has its own check, and each check leaves something to a person.

| Question | Check | Still needs judgment |
|---|---|---|
| Is the workflow installed intact? | `faber check` | Which version the team wants. |
| Are the requirements complete? | `faber requirements check <id>` | Whether they describe the right behavior. |
| Does every criterion have a validation? | `faber plan check <id>` | Whether that validation can catch a bug. |
| Does the code do what the requirements say? | Your own tests. [Prove they can fail](../guides/verification.md#mutate-the-rule). | Which revisions the result covers. |
| Is the review consistent? | `faber review check <id>` | The verdict itself, and permission to proceed. |

Unfinished specs never fail `faber check`. Record checks are [separate commands](cli.md#record-commands), so work in progress and a healthy installation can coexist.

Next: [How Faber works](../internals/architecture.md)
