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
| A skill requests a missing command, action or selector | Run `faber version --json` first. Check `capabilities` and `authoring.operations`. Stop before a project call if support is missing. Compare the installation with the release the team uses. [Check the installation](../getting-started/installation.md#check-the-installation). |
| Installed instructions and binary disagree | Compare their releases. If the binary is ahead of the installed files, inspect [`faber update --dry-run`](upgrades.md) before authorizing an update. An installed action marked `default: false` still needs separate opt-in. |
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
| An approved rule needs changing | Before execution or review, [edit the rule or record an amendment](../project/specs.md#change-an-approved-rule) and approve again. Once either record exists, use a linked spec. |
| A TASK or VAL link fails | TASK addresses active `IMP` declarations. VAL validates declared `AC` criteria. A retired ID cannot receive a link. |
| Removing a source is refused | Read `faber research show <id> --item REF-01 --json`. Inspect every citing record. An unreadable dependency leaves removal unsafe. |
| A preview became stale without edits to its destination | Another writer may have created a previously absent dependency or cited a source. Reinspect the changed path and the original request before preparing a new proposal. |
| `execution record` rejects a stale digest | Run `faber status <slug>` again. Read [the new entries](record-evidence.md#when-evidence-changes) and check which effects already survived. Record only newly verified work. |
| `execution check` reports a stale baseline | The recorded plan or requirements digest differs from the file on disk. Compare both files with the approved revision. Resolve the change with the owner before recording more evidence. A fresh `--expect` alone cannot reconcile the history. |
| `execution record` refuses a closure | Every task and validation of that milestone has to hold first, or in the same entry. See [the operations](../reference/cli.md#faber-execution-record). |
| `execution check` says that the progress differs | Section 1 of `execution.md` is computed, and someone edited it or an entry by hand. Restore the file from the Git history, then record the change as a new entry. |
| `review check` reports a stale index | After saving the draft, get the **review** digest from `faber status <slug>`. Run `faber review index <slug> --expect <digest>`, then repeat `faber review check <slug>`. [Refreshing the index](../reference/cli.md#faber-review-index) leaves the evaluation bodies untouched. |
| A review result stays pending despite an evidence link | Explain why the cited result applies to this phase and revision in the same paragraph. A link alone leaves the claim incomplete. See [record states](../reference/cli.md#record-states). |
| `review check` passes on a blocked review | The check verifies structure. The [verdict](../workflow/review.md#record-a-verdict) is still `BLOCKED`, and the change still needs repairs. |
| An earlier spec disappeared from `faber status` or shows `requirements.md` as `absent` | Look for the original `spec.md` before creating anything. [Check the file name and format](upgrades.md#when-a-release-renames-a-record) and preserve the original decisions. |
| `plan new` or `review new` says the spec has no requirements yet | Look in the directory first. If the spec began from another record and there are no earlier requirements, add the draft with `faber requirements new <slug>`, then complete it. |
| A record shows `unrecognized` | Read the original with `faber <record> show <slug>`. Compare the marker and structure with the [current formats](../reference/cli.md#record-states). For a record of an earlier version, inspect [the conversion procedure](upgrades.md#convert-a-record). A marker edit alone cannot restore traceability. |

### Did a draft edit reach the file?

Stop writing when the [draft editor](../reference/cli.md#faber-requirements-edit) returns a conflict, a broken reply or contradictory results. A timeout can leave the process alive. Report it as pending until you know it exited. A lock refusal means that attempt could not acquire the project lock.

Keep the full proposal returned by the CLI and the independently retained review reference. In the same project, use the reconciliation command belonging to the writer, for example [`requirements reconcile`](../reference/cli.md#faber-requirements-reconcile), `research reconcile` or `plan reconcile`. Supply the saved proposal or its complete JSON on stdin. Pass the observed writer exit and the entire writer response marked `"type":"receipt"`. If reconciliation says `missing`, check whether you passed the receipt before concluding that it never arrived. Use `--writer-status terminated` if the supervisor confirms that the writer ended but its exit code is unavailable. Use `--writer-status unknown` if termination itself is uncertain. A free lock cannot prove the writer has exited. The command reports effects, links and checks at one inspected revision. If the proposal is lost, matching files cannot prove what was reviewed.

Read the effects even on exit 1. A missing receipt or incomplete draft can coexist with a successful save. For example, adding one reference to an empty research draft may yield writer exit 0 and reconciliation exit 1. Verify that the reference and receipt match, then identify the remaining empty sections. Compare the result with the original request. Inspect missing IDs for moves or renames. If the command reports an error instead of observations, preserve the evidence and investigate before proposing another write.

Report the writer's status separately from the receipt and the current file. An empty reply is missing evidence. If you know the process ended but lost its exit code, report both facts. Matching files alone cannot prove who saved them. If the reply names a different draft, stop and ask the owner even when all expected changes are present.

- If all effects survive and the destination is clear, report them and any uncertainty about delivery. Leave unrelated edits alone.
- If only some survive, tell the owner exactly which are present and which are missing. For instance, a rule may still exist without its goal link. The writer could have saved the complete batch and a later edit could have removed the link. The current file cannot tell you when it disappeared. Ask before repairing anything.
- If none survive, confirm the target and authority. A peer might have undone the change deliberately. Ask if in doubt. Only with a clear mandate, reread each target and link at the new digest, review a new proposal and retain its reference.

A successful check says the current document is structurally sound. It cannot identify the last writer.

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
