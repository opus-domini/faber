# Troubleshooting

Start with two commands. They cover most situations.

```bash
faber check              # is the workflow installed intact?
faber status <slug>      # where does this spec stand?
```

## Commands and records

| Symptom | What to do |
|---|---|
| `faber: command not found` | `~/.local/bin` is not on your `PATH`. See [Check the installation](../getting-started/installation.md#check-the-installation). |
| `Error: missing .faber.json` | No adopted project here or in any parent directory. Move into one, name it with `-C <dir>`, or run `faber init`. |
| A skill asks for a command your binary lacks | The repository is ahead of your binary. `faber check` fails on `faber-manifest` and names the release to install. [Install it](../getting-started/installation.md). |
| A skill names a command or flag that no longer exists | The skills are older than your binary. `faber check` passes and says so in a hint. Run [`faber update --dry-run`](upgrades.md), read the plan, then apply it. |
| A slug matches two specs | Run `faber status` and use the full ID, such as `2026-12/13-expire-stale-reservations`. |
| `faber check` passes and `faber requirements check` fails | They answer [different questions](../reference/checks.md#what-each-check-proves). Read the line each issue names and [fill in the section](first-feature.md#check-the-structure). |
| `plan check` reports an unknown criterion | A validation cites an `AC-` ID the requirements do not declare. Compare with `faber requirements show <slug>`. |
| `execution record` rejects the digest | Run `faber status <slug>` again. If only the execution changed, read the new entries and [retry with the new digest](record-evidence.md#when-evidence-changes). If the plan or requirements changed, compare them with the execution baseline first. A fresh digest alone cannot reconcile the history. |
| `review check` passes on a blocked review | The check verifies structure. The [verdict](../workflow/review.md#record-a-verdict) is still `BLOCKED`, and the change still needs repairs. |
| A spec from an earlier release left `faber status`, shows `requirements.md` as `absent`, or has a plan that turned `invalid` | Its requirements are still in `spec.md`. [Rename the record](upgrades.md#when-a-release-renames-a-record) before you create anything in that spec. |
| `plan new` or `review new` says the spec has no requirements yet | Look in the directory first. A `spec.md` there is the case above. Otherwise the spec began from another record: add the draft with `faber requirements new <slug>`, then complete it. |
| A record shows `unrecognized` | The file lacks the format marker, so Faber does not interpret it. Read the Markdown directly. See [record states](../reference/cli.md#record-states). |

## Adoption and updates

| Symptom | What to do |
|---|---|
| Your agent no longer lists a skill after an update | The update added or retired a skill, and the links your agent reads still name the old set. [Create them again](../workflow/harness.md#connect-your-agent). |
| `init` or `update` reports a conflict | Nothing was written. Follow [Resolve a conflict](upgrades.md#resolve-a-conflict). |
| `init` stops on an existing file | A file already sits at a path Faber manages. Move or rename it, then run `faber init --dry-run`. See [When adoption stops](../getting-started/adoption.md#when-adoption-stops). |
| `init` says the project already uses Faber | A project is adopted once. To verify it run `faber check`. To change it, see [After adoption](../getting-started/adoption.md#after-adoption). |
| The manifest schema is unsupported | The repository was adopted with a newer Faber. Install that release or a later one. Leave `.faber.json` as it is. |
| `update` refuses a downgrade | Your binary is older than the repository's `faber_version`. Install the newer release. |
| `work-gitignored` fails | Git tracks something under `.work/`, or an ignore rule overrides the root one. Untrack the files with `git rm -r --cached .work`, commit the removal, then run `faber work prepare --dry-run`. |
| A managed file is missing | Run `faber update`. It restores missing managed files. |
| `check` or `update` names a file in `docs/assets/faber/` | Someone edited a portal file, which belongs to Faber. Follow [A conflict in the portal](upgrades.md#a-conflict-in-the-portal). |
| `docs init` says `docs/index.html` is not the file it creates | The site came from an earlier release, or it is your own. [Hand it over](upgrades.md#hand-an-earlier-portal-to-faber) to receive the portal files, or keep maintaining it yourself. |
| `faber check` says `.faber.json` no longer records what Faber installed | The manifest and the binary are on the same release and disagree: an entry was removed, added or changed by hand. Run `faber update --dry-run` to see what it would change, or restore `.faber.json` from Git. |
| `work clean` refuses to run | It only removes a `.work/tmp/` that Git ignores and that Faber created. If `.gitignore` does not protect `.work/`, run `faber work prepare`. If `.work/tmp/` held files before Faber prepared it, as in a new clone, move them out and run `faber work prepare`. |
| `faber check` passes but CI fails | Read the failing command. `faber check` covers the [installation](../reference/checks.md), never your build or tests. |

## Still stuck?

Run the failing command again with `--json`. The error names a `code` and often a `hint`. Then [open an issue](https://github.com/opus-domini/faber/issues) with that output and `faber version`.

Next: [Workspace and records](../project/workspace.md)
