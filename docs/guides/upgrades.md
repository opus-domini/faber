# Upgrade the harness

A Faber release ships new versions of the skills. Upgrading a repository takes two steps: install the new binary, then update the files it manages.

```bash
curl -fsSL https://raw.githubusercontent.com/opus-domini/faber/main/install.sh | bash
faber update --dry-run     # read the plan
faber update               # apply it and verify
```

`faber update` touches only the [eleven managed files](../reference/manifest.md#managed-files) and `.faber.json`. Your code, your `AGENTS.md`, your team skills, your records and your documentation stay as they are.

```mermaid
flowchart LR
  accTitle: Preview first, then apply or resolve
  accDescr: A dry run shows the plan. With no local edit to a managed file, the update applies and the checks run. A local edit is a conflict that stops the update before any write. Resolve it and preview again.
  P("<b>faber update --dry-run</b><br/>Read the plan"):::entry --> Q{{"A managed file<br/>edited locally?"}}:::gate
  Q -->|No| A("<b>faber update</b><br/>Replaces the managed files"):::action --> V("<b>Verified</b><br/>The six checks ran"):::core
  Q -->|Yes| C("<b>Conflict</b><br/>Nothing is written"):::stop --> R("<b>Resolve it</b><br/>Three steps below"):::action
  R -.->|Preview again| P
  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px
  classDef action fill:#302d60,stroke:#a6a1ff,color:#f8fafc,stroke-width:1.5px
  classDef gate fill:#513619,stroke:#ffbe52,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
  classDef stop fill:#522137,stroke:#fd8095,color:#f8fafc,stroke-width:1.5px
```

## Resolve a conflict

A conflict means someone edited a file that Faber manages. One conflict stops the whole update before any write.

```console
$ faber update
Faber update · /home/you/service
Harness X.Y.Z · Docs en · Specs en
  Would create  .agents/skills/faber-docs/SKILL.md
  Conflict      .agents/skills/faber-plan/SKILL.md  locally modified
Stopped before writing. No files changed.
Hint: Keep local edits in a team skill or the team's instructions, then run `faber update --force`
```

The hint is the short version of these three steps.

1. **Read the edit.** `git log -p .agents/skills/faber-plan/SKILL.md` shows who changed the file and why.
2. **Keep what the team needs.** Move the rule to `AGENTS.md` or to a [team skill](../reference/skills.md#add-your-own-skills). Faber never touches either.
3. **Take the shipped version.** `--force` replaces the edited file.

```console
$ faber update --force --dry-run
Faber update · /home/you/service
Harness X.Y.Z · Docs en · Specs en
  Would create  .agents/skills/faber-docs/SKILL.md
  Would update  .agents/skills/faber-plan/SKILL.md  overwritten with --force
Dry run. No files written.
Hint: Run `faber update --force` to apply
```

`--force` only replaces files recorded in the manifest. It never bypasses a version check, and it never takes over a file Faber did not install.

## Version rules

| Situation | Result |
|---|---|
| The binary is newer than the harness | The update applies. Until then `faber check` passes and hints at `faber update --dry-run`. |
| The binary is older | Refused. Faber never downgrades a repository. |
| The manifest has a newer `schema_version` | Refused. Install a newer Faber. |
| The binary is a development build and the repository is on a release | Preview only. Install that release or a newer one to apply. |

`faber version` names the binary you are running. `faber check` names the harness a repository is on.

## Roll out to several repositories

Start with one representative repository, then repeat.

1. Run `faber update --dry-run` and read the plan.
2. Apply, then review the diff like any other change. It contains only managed files.
3. Open a pull request. `faber check` in CI confirms the result on every later change.

Repositories can sit on different versions for a while. Each one records its own in `.faber.json`, and each one passes `faber check` against its own baseline.

Next: [Troubleshooting](troubleshooting.md)
