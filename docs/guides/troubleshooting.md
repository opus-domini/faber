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
| A skill names a command that your binary does not have | `faber version --json` lists every command in `capabilities`. Compare your installation with the release the team uses. [Check the installation](../getting-started/installation.md#check-the-installation). |
| Installed instructions and binary disagree | Compare their releases. If the binary is ahead of the installed files, inspect [`faber update --dry-run`](upgrades.md) before authorizing an update. |
| A slug matches two specs | Run `faber status` and use the full ID, such as `2026-12/13-expire-stale-reservations`. |
| `faber check` passes and `faber requirements check` fails | They answer [different questions](../reference/checks.md#what-each-check-proves). Read the line each issue names and [fill in the section](first-feature.md#check-the-structure). |
| `requirements check` flags a detached step or an invalid example | Indent the entire [criterion body](../project/specs.md#write-an-acceptance-criterion) by two spaces under its AC. For an outline, match each placeholder to one distinct column and supply a value in every cell. |
| `plan check` reports an unknown criterion | A validation cites an `AC-` ID the requirements do not declare. Compare with `faber requirements show <slug>`. |
| `plan new` fails after a passing requirements check | The scope has no approval, or the file changed after it. The owner reads the requirements and runs [`faber approve <id>`](first-feature.md#approve-the-scope). |
| `execution new` fails after a passing plan check | Check [both approvals](../workflow/lifecycle.md#check-the-revision-before-advancing). A changed scope also reopens the plan. A handwritten `approved` cannot establish the reviewed bytes. `faber approve <id>` takes the first decision that waits. |
| `faber approve` asks nothing and prints a longer command | It asks only when its input and output are both a terminal and `--json` is absent. An agent, a pipe and a CI job get the complete command. Fill in the person and the place where they decided. |
| `faber approve` shows the wrong name | It reads `git config user.name`. Pass `--by "Ana Lima"`. |
| `faber approve` says Git does not have the approved text | Nobody committed the file while it was approved, or the directory of the spec got another name since. The commit can also be missing from the history of this branch, as after a squash merge. Read the whole record before deciding. Commit each approval before the next edit. |
| `faber approve` could not search the whole Git history | This clone lacks older commits or versions, or Git failed for the reason in the message. In a shallow clone, run `git fetch --unshallow`. In a partial clone, run `git fetch --refetch --no-filter`. Then run `faber approve <id>` again. |
| `faber approve` says that an edit damaged or removed the last approval | Someone changed, moved or deleted the comment under the fields, so the record no longer tells which text was approved. Restore those lines from the Git history, or read the whole record before deciding. |
| An approved rule needs changing | Before execution or review, [edit the rule](../project/specs.md#change-an-approved-rule) and approve again. Once either record exists, use a linked spec. |
| A link of a task or a validation fails | A task answers an `IMP` and a validation proves an `AC`, and the requirements have to declare both. |
| A check says that a line looks like an item | It opens like one and differs from the form, as in `- AC 01: title`. The message shows the line to write. If you meant prose, take the ID out of the start of the line. |
| A check lists items under an approved record | [The text changed after the approval](../project/specs.md#change-an-approved-rule). Undo the edit, or ask the owner to approve again. |
| A check lists points of the research under the record | No item cites them yet, or the item that does has another ID. Add `[REC-01](research.md)` to the rule, decision, non-goal or task that [answers each one](../project/specs.md#answer-one-question-first). The list does not fail the check. |
| `execution record` rejects a stale digest | Run `faber status <slug>` again. Read [the new entries](record-evidence.md#when-evidence-changes) and check which effects already survived. Record only newly verified work. |
| `execution check` reports a stale baseline | The recorded plan or requirements digest differs from the file on disk. Compare both files with the approved revision. Resolve the change with the owner before recording more evidence. A fresh `--expect` alone cannot reconcile the history. |
| `execution record` refuses a closure | Every task and validation of that milestone has to hold first, or in the same entry. See [the operations](../reference/cli.md#faber-execution-record). |
| `execution check` says that the progress differs | Section 1 of `execution.md` is computed, and someone edited it or an entry by hand. Restore the file from the Git history, then record the change as a new entry. |
| `review check` says that the verdict section differs | Section 1 of `review.md` is computed, and someone edited it or an evaluation by hand. Restore the file from the Git history. A correction goes in a new evaluation. |
| `review record` refuses to carry a criterion | A check of it failed or was reopened and the evaluation that passed it does not show that it had read that entry, `execution.md` breaks its format, or the criterion never passed. Check it now and record `pass`, `fail` or `missing`. See [the operations](../reference/cli.md#faber-review-record). |
| `review check` passes on a blocked review | The check verifies structure. The [verdict](../workflow/review.md#record-a-verdict) is still `blocked`, and the change still needs repairs. |
| An earlier spec disappeared from `faber status` or shows `requirements.md` as `absent` | Look for the original `spec.md` before creating anything. [Check the file name and format](upgrades.md#when-a-release-renames-a-record) and preserve the original decisions. |
| `plan new` or `review new` says the spec has no requirements yet | Look in the directory first. If the spec began from another record and there are no earlier requirements, add the draft with `faber requirements new <slug>`, then complete it. |
| A record shows `unrecognized` | Read the original with `faber <record> show <slug>`. Compare the marker and structure with the [current formats](../reference/cli.md#record-states). For a record of an earlier version, inspect [the conversion procedure](upgrades.md#convert-a-record). A marker edit alone cannot restore traceability. |

### Did an edit reach the file?

A command that ran out of time or lost its reply may still have written. Do not send it again before you know.

1. **Make sure that it ended.** A process that is still running can write after you look. A free lock does not prove that it ended.
2. **Look for your text.** For evidence, read the last entry with `faber execution show <id> --index`. For an evaluation, use `faber review show <id> --index`. For an approval, use `faber status <id>`.
3. **Send only what is not there.** `execution record` and `review record` refuse a digest that is no longer current, so a second copy of the same call cannot write twice.

For a [reviewed edit](../reference/cli.md#reviewed-edits) of an ADR, a sidebar or a mockup, [reconcile](../reference/cli.md#reconcile) the proposal that you kept. It compares each effect with the files as they are now. If only some effects survived, tell the owner which ones before repairing anything: somebody may have undone the rest on purpose. A matching file does not say who wrote it.

## Spec interface

Start [`faber ui`](spec-ui.md) in the checkout you want to read. The page shows that checkout's files as of its last successful reading.

| Symptom | What to do |
|---|---|
| `this faber was built without the interface` | [Install the release](../getting-started/installation.md) or run `make build` in a clone of Faber and use `bin/faber`. A Go-only build from a clean checkout lacks the web bundle. Running `faber docs init` or `faber update` cannot add it to a binary. |
| Port 3100 is in use | If you already started Faber for this project, reuse its address. Otherwise run `faber ui --port 0` and open the new address it prints. |
| An open page cannot refresh | Check the project and port. Restart `faber ui --port <n>` on the **same** port in the same checkout, then choose **Read again**. The time in the header stays at the last successful reading until the request succeeds. |
| The spec opens in **Read** or a view is locked | Open **Sources** and follow a diagnostic to its line. **Overview** needs a recognized record. **Review** needs an evaluation. **Evidence** needs a recognized execution. See the [view addresses](../reference/cli.md#view-addresses). |
| The plan or its marks are unavailable | If `execution.md` exists, run `faber execution check <slug>`. A broken history makes progress unknown. Read the declarations at their source. Recognized requirements can still support [impact tracing](spec-ui.md#follow-an-expected-impact) when progress is unavailable. |
| A plan says **Complete** while `status` lists open checks | The table counts milestone items. Open **Plan** and select **Final checks** to inspect the separate list. |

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
