# Adopt a repository

[Install Faber](installation.md), open the project root and run one command. Starting a new Go or TypeScript repository from scratch instead? [Sator](https://opus-domini.github.io/sator/) generates a working starter with `faber init` built in.

```bash
faber init
```

```text
Faber init · /home/you/service
Installed 8 skills in .agents/skills/ and the records guide at specs/README.md.
Protected .work/ and created .faber.json.
All 6 checks passed. Faber is ready.
Hint: Try `faber spec new expire-stale-reservations --compact`
```

To see the plan without writing anything, run `faber init --dry-run` first.

## What changes?

```text
service/
├── .agents/skills/faber-*/    Eight skills and two preview resources
├── .faber.json                Version, languages and file hashes
├── .gitignore                 One added rule: /.work/
├── .work/                     Local scratch space, ignored by Git
└── specs/README.md            Where the records of each change live
```

| Area | Result | Commit it? |
|---|---|---|
| Shared workflow | The [eleven managed files](../reference/manifest.md#managed-files): skills, preview resources and `specs/README.md` | Yes |
| Project settings | `.faber.json` records the version, the languages and a hash of each managed file | Yes |
| Ignore rule | `/.work/` in the root `.gitignore`, unless a rule already covers it | Yes |
| Local work | `.work/` with [temporary files and references](../project/workspace.md) | No |

Your application code, build and CI are not touched.

## When adoption stops

`init` checks everything before it writes. It stops, and changes nothing, when it finds one of these.

| It found | What to do |
|---|---|
| A file at a managed path with different content | Move or rename your file, then run `faber init` again. |
| Ignore rules that conflict over `.work/` | Read the reported rule and fix it. `init` never rewrites an ambiguous `.gitignore`. |
| Files already in `.work/tmp/` | Move them elsewhere. Faber only cleans a directory it created. |

## Options

| Need | Command |
|---|---|
| Records in another language than the docs | `faber init --docs-lang en --specs-lang pt-BR` |
| Adopt a directory other than the current one | `faber -C ../service init` |

## After adoption

A project is adopted once. Run `faber init` on it again and nothing changes: Faber answers that the project already uses it. Each later need has its own command.

| Need | Command |
|---|---|
| Verify the installation | [`faber check`](../reference/checks.md) |
| Read the languages | `faber config show` |
| Change a language | [`faber config set --docs-lang pt-BR`](../reference/cli.md#faber-config) |
| Move to a newer version of the skills | [`faber update`](../guides/upgrades.md) |
| Start working in a new clone | [`faber work prepare`](../project/workspace.md#prepare-a-new-clone) |

Every one of them finds the project from any subdirectory, the way Git does.

**Next:** [Connect your agent](../workflow/harness.md#connect-your-agent) · [Try the tutorial](quickstart.md) · [Add a documentation portal](../project/documentation.md)
