# Workspace and records

Faber gives every file a place, so nobody has to ask whether something should be committed.

```text
your-project/
├── specs/         Committed. One dated spec per change, with its records.
├── docs/          Committed. What is true today.
└── .work/         Never committed. Local to each developer.
    ├── tmp/       Disposable: logs, coverage, previews, scratch scripts.
    ├── refs/      Kept: cloned repositories and source notes for research.
    └── notes/     Kept: your own notes. Skills never read them.
```

`faber init` adds `/.work/` to the root `.gitignore` and creates `tmp/` and `refs/`. `notes/` is yours to create.

## Where does this file go?

| You have… | Put it in… |
|---|---|
| A test log, a coverage profile, a benchmark result | `.work/tmp/` |
| An [offline spec snapshot](../reference/cli.md#faber-preview-render) | `.work/tmp/previews/<YYYY-MM>/<DD-slug>/index.html` |
| An HTML mockup to look at before approving | `.work/tmp/previews/` |
| A repository cloned to compare approaches | `.work/refs/` |
| A to-do list or a private thought | `.work/notes/` |
| A diagram of a design under discussion | Mermaid, inside `requirements.md` or `plan.md` |
| The result of a verification | One evidence line in `plan.md`, through [`faber plan record`](../reference/cli.md#faber-plan-record) |
| A screenshot the user guide needs | `docs/assets/<topic>/`, with any topic but `faber`: [that directory is Faber's](documentation.md#know-which-part-is-yours) |

`specs/` accepts text only. [`faber check`](../reference/checks.md) fails when an image, a PDF or an HTML file lands there, or when a test artifact sits at the repository root.

## Prepare a new clone

Git never carries `.work/`, so a clone or a worktree starts without it. Run one command there, once.

```console
$ faber work prepare
Faber work prepare · /home/you/service
  Prepared  .work
  Prepared  .work/tmp
  Prepared  .work/refs
  Prepared  .work/.faber-tmp
Workspace ready.
```

It also puts the `/.work/` rule back when the root `.gitignore` lost it. It never takes over a `.work/tmp/` that already holds files. Move them elsewhere first: Faber only cleans a directory it prepared.

## Clear disposable files

```bash
faber work clean --dry-run    # shows the directory it would remove
faber work clean
```

`faber work clean` removes `.work/tmp/` and nothing else. References and notes stay.

**Record the evidence before you clean.** A log that existed only on your machine cannot be recovered by the next session. The evidence line in `plan.md` can.

Cleaning runs only in a workspace Faber prepared. It checks its own marker (`.work/.faber-tmp`) and the ignore rule first, and refuses when Git tracks anything under `.work/`. [ADR 0004](../internals/adr/0004-verified-adoption.md) explains why.

## Git worktree policy

Work on one branch in the main checkout. Create a second checkout only for one of four reasons:

| Reason | Example |
|---|---|
| Parallel work | Two agents editing the same repository at once. |
| Baseline comparison | Benchmarking a change against the default branch. |
| Urgent fix with a dirty tree | A hotfix while a feature is half done. |
| Clean verification | A reviewer reproducing the diff without touching your files. |

Place it beside the repository, never inside it:

```bash
git worktree add ../.worktrees/<repo>/<slug> -b <branch> <base>
```

A worktree inside the repository would show up in searches, test discovery and linters.

## Languages

A team can keep its documentation in English and its specs in Portuguese. Choose both when adopting:

```bash
faber init --docs-lang en --specs-lang pt-BR
```

Afterwards `faber config show` prints them and [`faber config set`](../reference/cli.md#faber-config) changes one. A change applies from then on: Faber translates nothing, and what is already written keeps its language. A skill writes each record in the language its draft names.

The skill files themselves stay in English in every repository. See [Languages](../reference/cli.md#languages).

Next: [Specs](specs.md)
