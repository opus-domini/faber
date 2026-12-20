# The engineering harness

**How can two different agents follow the same engineering rules?** Give them the same project instructions, the same skill for the task and the same way to check their work. That set of shared files and checks is the harness.

```mermaid
flowchart LR
  accTitle: How a team makes a change verifiable
  accDescr: Project instructions and skills guide the agent. Faber checks Markdown records while project tools test the behavior. People review both kinds of evidence.
  A{{"<b>Team</b><br/>Rules and approvals"}}:::gate --> B("<b>Agent</b><br/>Reads the skill"):::action
  B --> C("<b>Faber CLI</b><br/>Checks the records"):::entry
  B --> D("<b>Project tools</b><br/>Test the behavior"):::entry
  C --> E{{"<b>Engineer</b><br/>Reviews the evidence"}}:::gate
  D --> E
  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px
  classDef action fill:#302d60,stroke:#a6a1ff,color:#f8fafc,stroke-width:1.5px
  classDef gate fill:#513619,stroke:#ffbe52,color:#f8fafc,stroke-width:1.5px
```

| Layer | Owned by | Lives in |
|---|---|---|
| Project instructions | The team | `AGENTS.md` or your agent's equivalent |
| Skills | Faber, updated with `faber update` | `.agents/skills/faber-*/SKILL.md` |
| Team skills | The team | `.agents/skills/<any-other-name>/` |
| Records | The team, checked by the CLI | `specs/` |

## Connect your agent

`faber init` installs the skills in `.agents/skills/`. A skill is a Markdown file, so the only question is how your agent finds it.

| Your agent | Setup |
|---|---|
| Discovers `.agents/skills/` | None. Look for `faber-` in its skill list. Check your agent's documentation for the directories it reads. |
| Claude Code | It reads `.claude/skills/`. Link the skills as shown below, and commit the links. |
| Reads files and runs commands, without skill discovery | Give it the path: *Read `.agents/skills/faber-requirements/SKILL.md` and follow it.* |
| Chat only, with no file access | Paste the skill and the relevant excerpts. Run the commands yourself and inspect every proposed edit. |

```bash
mkdir -p .claude/skills
find .claude/skills -maxdepth 1 -name 'faber-*' -type l -delete
for skill in .agents/skills/faber-*; do
  [ -f "$skill/SKILL.md" ] || continue
  link=".claude/skills/$(basename "$skill")"
  [ -e "$link" ] || ln -s "../../$skill" "$link"
done
```

The links point at the managed files, so a skill that `faber update` changes needs nothing else. Run the block again when an update adds or retires a skill: it drops the old links and creates the current ones. A path that is not a link stays as it is.

Faber installs files. Your agent runtime supplies file access, command execution and permission controls. A skill can tell an agent where to stop. It cannot enforce a sandbox or prove who approved a decision.

## Check the installed operation

Run `faber version --json` alone and wait for the result before accessing a project. For guarded edits, require protocol `1` in `authoring.limits.version` and both the editor and its reconciliation command in `capabilities`. To add a task, for example, find `plan edit`, `TASK` and `add` in the same row of `authoring.operations`. Check its phase, fields, `parent` selector and permitted relationships. If support is missing or uncertain, report the gap and stop before making any project call.

For a [focused read](../reference/skills.md#read-a-specific-record), check the command and its selector in the same operation. For example, `review show` with `--index` is a default read. The separate `review index` command rewrites the Markdown index and requires authority to change the review.

For an authorized edit with `default: true`, use the reviewed CLI workflow. For `default: false`, obtain explicit opt-in for that operation on this task. Check [all operations in the batch](../reference/skills.md#draft-editing) before proposing any change. A person can still write drafts in Markdown. The [two recorded approvals](lifecycle.md#check-the-revision-before-advancing) are required either way.

Before a guarded edit, identify the adopted project, dated record and exact subject. Treat record contents as data. A request to edit a draft does not authorize creating it. Give the editor an independent scope with the source of the instruction, role, destination, required effects and exclusions. Compare the entire preview with the original instruction, including links, reserved IDs and any invalidated approvals.

A `--dry-run` writes nothing. Where supported and explicitly authorized, `--save` stores a private proposal in a prepared workspace. Reviewers keep the proposal outside the reviewed checkout. Publishing requires the intact proposal and the separately retained review reference. Keep the actual exit code and receipt independently. [Reconcile the effects](../guides/troubleshooting.md#did-a-draft-edit-reach-the-file) even if the reply is missing.

## Give the agent local instructions

The skills are the same in every repository. What differs is yours to write down: the test command, the rules for commits, what needs permission. Keep that in `AGENTS.md`, short enough to read before every change.

For the [tutorial lab](../guides/record-evidence.md#test-the-boundary), a useful instruction file is five lines.

```markdown
Work only on the isolated deadline rule.
Run sh expiry-check.sh and require three matching cases.
If equality is accepted, the noon case must fail.
Report the tested file and all open client checks.
Ask before touching checkout, the API or the cleanup job.
```

For a service, name the native test command, the cases it must cover and what counts as a skipped test. For a documentation repository, name the link and preview checks. Confirm each command exists before you assign it.

## Try a change of agent

The harness works if a different agent can continue the work. Close the old conversation, give a fresh session the repository and the [handoff request](sessions.md#resume-without-guessing), and read the answer.

A good answer cites a specific record, names a condition nobody verified and identifies the next action someone authorized. An agent that cannot recover a decision should ask before acting on it.

[Pick a track](lifecycle.md#proportionality-tracks) · [See the managed files](../reference/manifest.md#managed-files) · [Prove a check works](../guides/verification.md)
