# Troubleshooting

Start with two commands. They cover most situations.

```bash
faber check              # is the workflow installed intact?
faber status <slug>      # where does this spec stand?
```

## Commands and records

| Symptom | What to do |
|---|---|
| `faber: command not found` | Check that Faber is installed and its directory is on your `PATH`. The installer uses `~/.local/bin` by default. See [Check the installation](../getting-started/installation.md#check-the-installation). |
| `Error: missing .faber.json` | No adopted project here or in any parent directory. Move into one, name it with `-C <dir>`, or run `faber init`. |
| A skill asks for a command your binary lacks | The repository is ahead of your binary. `faber check` fails on `faber-manifest` and names the release to install. [Install it](../getting-started/installation.md). |
| A skill names a command or flag that no longer exists | The skills are older than your binary. `faber check` passes and says so in a hint. Run [`faber update --dry-run`](upgrades.md), read the plan, then apply it. |
| A slug matches two specs | Run `faber status` and use the full ID, such as `2026-12/13-expire-stale-reservations`. |
| `faber check` passes and `faber requirements check` fails | They answer [different questions](../reference/checks.md#what-each-check-proves). Read the line each issue names and [fill in the section](first-feature.md#check-the-structure). |
| `requirements check` flags a detached step or an invalid example | Indent the entire [criterion body](../project/specs.md#write-an-acceptance-criterion) by two spaces under its AC. For an outline, match each placeholder to one distinct column and supply a value in every cell. |
| `plan check` reports an unknown criterion | A validation cites an `AC-` ID the requirements do not declare. Compare with `faber requirements show <slug>`. |
| `execution record` rejects a stale digest | Run `faber status <slug>` again. Read the new entries and [retry with the new execution digest](record-evidence.md#when-evidence-changes). |
| `execution check` reports a stale baseline | The recorded plan or requirements digest differs from the file on disk. Compare both files with the approved revision. Resolve the change with the owner before recording more evidence. A fresh `--expect` alone cannot reconcile the history. |
| `execution record` refuses to reopen a validation | Include every marked closure criterion of that milestone in the same `--reopen` list. Reopen affected final checks separately. See [execution actions](../reference/cli.md#faber-execution-record). |
| `review check` reports a stale index | After saving the draft, get the **review** digest from `faber status <slug>`. Run `faber review index <slug> --expect <digest>`, then repeat `faber review check <slug>`. [Refreshing the index](../reference/cli.md#faber-review-index) leaves the evaluation bodies untouched. |
| A review result stays pending despite an evidence link | Explain why the cited result applies to this phase and revision in the same paragraph. A link alone leaves the claim incomplete. See [record states](../reference/cli.md#record-states). |
| `review check` passes on a blocked review | The check verifies structure. The [verdict](../workflow/review.md#record-a-verdict) is still `BLOCKED`, and the change still needs repairs. |
| An earlier spec disappeared from `faber status` or shows `requirements.md` as `absent` | Look for the original `spec.md` before creating anything. [Check the file name and format](upgrades.md#when-a-release-renames-a-record) and preserve the original decisions. |
| `plan new` or `review new` says the spec has no requirements yet | Look in the directory first. If the spec began from another record and there are no earlier requirements, add the draft with `faber requirements new <slug>`, then complete it. |
| A record shows `unrecognized` | Inspect the first line with `faber <record> show <slug>`. Both a missing marker and a retired format cause this state. Compare the full structure with the [current format](../reference/cli.md#record-states). Changing the marker alone cannot convert an older record. |

### Did a draft edit reach the file?

Stop writing when the [draft editor](../reference/cli.md#faber-requirements-edit) returns a conflict, a broken reply or contradictory results. A timeout can leave the process alive. Report it as pending until you know it exited. A lock refusal means that attempt could not acquire the project lock.

Keep `base.md`, `request.json`, `preview.json` and any `receipt.json` intact. After the writer stops, run [`faber requirements reconcile <dated-id> --from <directory> --json`](../reference/cli.md#faber-requirements-reconcile) in the same project. The command verifies the preview and reports the current declarations, links, differences and structural diagnostics at one digest.

Read the effects even on exit 1. A missing receipt or incomplete draft can coexist with a successful save. Compare the result with the original request. Inspect missing IDs for moves or renames. If the command reports an error instead of observations, preserve the evidence and investigate before proposing another write.

Report the writer's status separately from the receipt and the current file. Redirection can create a zero-byte `receipt.json` before a command starts. Faber reports that as `missing`. If you lost the reply and have no independent exit status, say the writer status is unknown. If the reply names a different draft, stop and ask the owner even when all expected changes are present.

- If all effects survive and the destination is clear, report them and any uncertainty about delivery. Leave unrelated edits alone.
- If only some survive, tell the owner exactly which are present and which are missing. For instance, a rule may still exist without its goal link. The writer could have saved the complete batch and a later edit could have removed the link. The current file cannot tell you when it disappeared. Ask before repairing anything.
- If none survive, confirm the target and authority. A peer might have undone the change deliberately. Ask if in doubt. Only with a clear mandate, reread each target and link at the new digest, prepare a new preview and review both guards.

A successful check says the current document is structurally sound. It cannot identify the last writer.

## Spec interface

Start [`faber ui`](spec-ui.md) in the checkout you want to read. The page shows that checkout's files as of its last successful reading.

| Symptom | What to do |
|---|---|
| `this faber was built without the interface` | [Install the release](../getting-started/installation.md) or run `make build` in a clone of Faber and use `bin/faber`. A Go-only build from a clean checkout lacks the web bundle. Running `faber docs init` or `faber update` cannot add it to a binary. |
| Port 3100 is in use | If you already started Faber for this project, reuse its address. Otherwise run `faber ui --port 0` and open the new address it prints. |
| An open page cannot refresh | Check the project and port. Restart `faber ui --port <n>` on the **same** port in the same checkout, then choose **Read again**. The time in the header stays at the last successful reading until the request succeeds. |
| The spec opens in **Read** or a view is locked | Open **Sources** and follow a diagnostic to its line. **Overview** needs a recognized record. **Review** needs an evaluation. **Evidence** needs a recognized execution. See the [view addresses](../reference/cli.md#view-addresses). |
| **Plan** and **Trace** are locked even though `plan check` passes | Run `faber execution check <slug>` if `execution.md` exists. A broken history makes the marks unknown. With no execution record, items start open. The declarations remain readable in **Read**. |
| A plan says **Complete** while `status` lists open checks | The table counts milestone items. Open **Plan** and select **Final checks** to inspect the separate list. |
| An approval and a pending review appear together | The approval covers the revision of the last complete evaluation. A [reassessment](../reference/cli.md#faber-review-reassess) leaves that verdict visible while the new round is pending. |

## Adoption and updates

| Symptom | What to do |
|---|---|
| Your agent no longer lists a skill after an update | The update added or retired a skill, and the links your agent reads still name the old set. [Create them again](../workflow/harness.md#connect-your-agent). |
| `init` or `update` reports a conflict | Nothing was written. Follow [Resolve a conflict](upgrades.md#resolve-a-conflict). |
| `init` stops on an existing file | A file already sits at a path Faber manages. Move or rename it, then run `faber init --dry-run`. See [When adoption stops](../getting-started/adoption.md#when-adoption-stops). |
| `init` says the project already uses Faber | A project is adopted once. To verify it run `faber check`. To change it, see [After adoption](../getting-started/adoption.md#after-adoption). |
| The manifest schema is unsupported | Compare the [schema](../reference/manifest.md) with the range in the error. For a newer schema, install the release the repository uses or a later one. For an older or missing schema, check the manifest's history before proceeding. Leave the version field intact. |
| `update` refuses a downgrade | Your binary is older than the repository's `faber_version`. Install the newer release. |
| `work-gitignored` fails | Git tracks something under `.work/`, or an ignore rule overrides the root one. Untrack the files with `git rm -r --cached .work`, commit the removal, then run `faber work prepare --dry-run`. |
| A managed file is missing | Run `faber update`. It restores missing managed files. |
| `check` or `update` names a file in `docs/assets/faber/` | Someone edited a portal file, which belongs to Faber. Follow [A conflict in the portal](upgrades.md#a-conflict-in-the-portal). |
| `docs init` says `docs/index.html` is not the file it creates | The site came from an earlier release, or it is your own. [Hand it over](upgrades.md#hand-an-earlier-portal-to-faber) to receive the portal files, or keep maintaining it yourself. |
| `faber check` says `.faber.json` no longer records what Faber installed | The manifest and the binary are on the same release and disagree: an entry was removed, added or changed by hand. Run `faber update --dry-run` to see what it would change, or restore `.faber.json` from Git. |
| `work clean` refuses to run | It only removes a `.work/tmp/` that Git ignores and that Faber created. If `.gitignore` does not protect `.work/`, run `faber work prepare`. If `.work/tmp/` held files before Faber prepared it, as in a new clone, move them out and run `faber work prepare`. |
| `faber check` passes but CI fails | Read the failing command. `faber check` covers the [installation](../reference/checks.md), never your build or tests. |

## Still stuck?

For a command that supports [JSON output](../reference/cli.md#json-output), capture the report or error with `--json`. For `faber ui` and `faber docs serve`, capture the terminal message instead. Remove private paths and project content before [opening an issue](https://github.com/opus-domini/faber/issues) with the diagnostic and `faber version`.

Next: [Workspace and records](../project/workspace.md)
