# CLI reference

```text
faber <resource> <action> [id-or-slug] [flags]
```

Every command prints its own help with `--help`. Jump to the [command list](#commands), [record states](#record-states), [spec interface](#faber-ui) or [JSON output](#json-output).

## Conventions

| Topic | Rule |
|---|---|
| Project | Commands work on the nearest directory, from the current one upwards, that holds `.faber.json`. `-C <dir>` (or `--dir`) names another project. `faber init` adopts exactly the directory it is given. |
| Output | [Text](#text-output) by default. Commands with [JSON output](#json-output) accept `--json` before or after the command. |
| Dry run | Every command that writes accepts `--dry-run` and then writes nothing. |
| Writes | One command writes at a time, under the project lock. After half a second of waiting, the next one refuses. A dry run reserves nothing. |
| Specs | `<id-or-slug>` accepts a dated ID or a unique slug. |

| Exit code | Meaning |
|---|---|
| `0` | The command succeeded. |
| `1` | A check failed, a conflict stopped a write, or an operation failed. |
| `64` | Invalid usage, including an unknown command, flag or argument. |

## Commands

| Command | Purpose |
|---|---|
| [`faber init`](#faber-init) | Adopt a directory, install and verify the workflow. |
| [`faber check`](#faber-check) | Verify the installed workflow. |
| [`faber update`](#faber-update) | Bring the managed files to this binary's version. |
| [`faber config`](#faber-config) | Show or change the languages of `docs/` and `specs/`. |
| [`faber status`](#faber-status) | List specs, or show where one stands. |
| [`faber spec new`](#start-a-spec) | Start one change with its requirements draft. |
| [`faber requirements`](#record-commands) · `research` · `plan` · `execution` · `review` | Create, read and check each record of a spec. |
| [`faber approve`](#faber-approve) | Record the next decision that waits, on the requirements or on the plan. |
| [`faber execution record`](#faber-execution-record) | Append one entry of evidence and compute the progress again. |
| [`faber review record`](#faber-review-record) | Append a whole evaluation with its verdict, findings and results. |
| [`faber ui`](#faber-ui) | Serve the specs on `127.0.0.1` in an interface that reads them as they are on disk. |
| [`faber adr`](#faber-adr) | Manage architecture decisions, their catalog and relationships. |
| [`faber docs`](#faber-docs) | Set up, check and serve the portal or edit a sidebar link. |
| [`faber preview new`](#faber-preview-new) · [`faber preview check`](#faber-preview-check) | Create or check a disposable HTML mockup. |
| [`faber work`](#faber-work) | Prepare `.work/` in a new clone, or remove `.work/tmp/`. |
| `faber version` · `faber --version` · `faber -v` | Print the version and the commit when available. |
| `faber completion <shell>` · `faber help [command]` | Print a completion script for bash, zsh or fish, or the help for a command. |

## Setup commands

### faber init

Installs the [managed files](manifest.md#managed-files), protects `.work/`, writes `.faber.json` and verifies the result. See [Adopt a repository](../getting-started/adoption.md).

| Flag | Effect |
|---|---|
| `--dry-run` | Show what would change without writing. |
| `--lang <tag>` | Choose both [languages](#languages). |
| `--docs-lang <tag>` | Choose the documentation language. |
| `--specs-lang <tag>` | Choose the language of specs. |

A project is adopted once. On a project that already uses Faber, `init` writes nothing and exits 1. Each later need has its own command.

| Need | Command |
|---|---|
| Move to a newer version of the skills | [`faber update`](#faber-update) |
| Change a language | [`faber config set`](#faber-config) |
| Prepare `.work/` in a new clone | [`faber work prepare`](#faber-work) |

### faber check

Runs the six [repository checks](checks.md) and nothing else. It never runs project code and never judges the content of a record. No flags.

### faber update

Replaces the managed files with the versions shipped in the binary, then verifies the result. See [Upgrade the harness](../guides/upgrades.md).

The managed files are the skills, the records guide and, in a repository where `faber docs init` recorded the portal, the files in `docs/assets/faber/`. All of them move in one batch. The report opens with `Harness and portal` and the version when the portal is part of it, and with `Harness` when it is not.

| Flag | Effect |
|---|---|
| `--dry-run` | Show changes and conflicts without writing. |
| `--force` | Discard local edits to managed files. The update replaces a modified file and removes a retired one. |

A managed file edited locally is a conflict. One conflict stops the whole update before any write.

When a release renames or drops a managed file, `update` [removes the old one](../guides/upgrades.md#when-a-release-retires-a-file) as long as nobody edited it, and names it in its report.

### faber config

A project has two settings, its [languages](#languages). Faber stores them in `.faber.json`, and these two commands are how you read and change them.

| Command | Behavior |
|---|---|
| `faber config show` | Prints `docs-lang` and `specs-lang`, one per line. |
| `faber config set` | Stores a new language. Takes `--lang`, `--docs-lang` and `--specs-lang` as `init` does, and needs at least one. Accepts `--dry-run`. |

```console
$ faber config show
docs-lang   en
specs-lang  en

$ faber config set --specs-lang pt-BR
Faber config set · /home/you/faber-lab
  Updated  specs-lang  en → pt-BR
Saved to .faber.json. Existing pages and records keep their language.
```

A change applies to what is written from then on. Faber translates nothing. `set` writes only the two languages in `.faber.json`, so the commit shows who changed a setting and when.

## Record commands

A [spec](../project/specs.md) holds up to five records. Each one has a single word, [shared](../project/specs.md#one-word-per-record) by the skill that writes it, the command that acts on it and the file itself.

| Record | Create | Read | Check | Write |
|---|---|---|---|---|
| `requirements.md` | `faber requirements new` | `faber requirements show` | `faber requirements check` | By hand |
| `research.md` | `faber research new` | `faber research show` | `faber research check` | By hand |
| `plan.md` | `faber plan new` | `faber plan show` | `faber plan check` | By hand |
| `execution.md` | `faber execution new` | `faber execution show` | `faber execution check` | [`faber execution record`](#faber-execution-record) |
| `review.md` | `faber review new` | `faber review show` | `faber review check` | [`faber review record`](#faber-review-record) |

| Action | Behavior |
|---|---|
| `new <id-or-slug>` | Adds the record to an existing spec and prints its ID. Never replaces a file. Accepts `--dry-run`. |
| `show <id-or-slug>` | Prints the Markdown as stored, or [one part of it](#focused-reads). |
| `check <id-or-slug>` | Prints the [state](#record-states), the digest and every issue with its line. Exits 0 only for `recognized`. |

[`faber status`](#faber-status) lists every spec with the records it has. Architecture decisions live in a [catalog of their own](#faber-adr), with `faber adr new`, `faber adr list`, `faber adr show` and `faber adr check`.

### Start a spec

```bash
faber spec new expire-stale-reservations --compact
```

`faber spec new <slug>` creates the dated directory with the draft of `requirements.md` and prints the spec ID. A spec is created once. When the slug is already in use, the command writes nothing and names the spec that has it.

| Flag | Effect |
|---|---|
| `--compact` | Use the four-section template. Standard track only. |
| `--track <name>` | `standard` (default) or `architectural`, which uses the full template. |
| `--date <YYYY-MM-DD>` | Date the spec on this day instead of today. It is also how a second spec starts under a slug that an earlier one uses. |

A new slug has 3 to 6 words joined by hyphens, such as `expire-stale-reservations`. Use lowercase ASCII letters and digits, up to 200 characters including the hyphens.

Each record's `new` command adds it to an existing spec. A mistyped slug is an error. When two specs share a slug, use the full ID.

| Command | Needs |
|---|---|
| `faber requirements new` | A spec that has no requirements, plan, execution or review yet. Restore missing requirements from the original revision if later records exist. `faber spec new` already wrote the draft for every other one. Takes `--compact` and `--track`. |
| `faber research new` | An existing spec without `review.md`. The new file names today and the commit of the checkout under `Examined`. |
| `faber plan new` | Recognized requirements and [scope approval](#approvals) for those exact bytes, before execution or review. Any research record must be recognized or partial. |
| `faber review new` | Recognized requirements. The new file holds no evaluation. It already closes scope and design changes and approval, even when the requirements are pending. |
| `faber execution new` | Recognized, [approved requirements and plan](#approvals) for the same scope. Creates the open checklist and immediately pins both inputs. |

### Record states

```mermaid
stateDiagram-v2
  accTitle: The states of a record
  accDescr: A record starts absent. A generated execution starts recognized. The other drafts start partial. Completing every section makes it recognized. A duplicate ID or a broken reference makes it invalid until the named lines are fixed. A missing or outdated format marker makes a file unrecognized.
  direction LR
  [*] --> absent
  absent --> partial: New draft
  absent --> recognized: execution new
  partial --> recognized: Complete<br/>every section
  recognized --> invalid: Break an ID<br/>or a reference
  invalid --> recognized: Fix the<br/>named lines
  absent --> unrecognized: Missing or<br/>old marker
  classDef core fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
  classDef gate fill:#513619,stroke:#ffbe52,color:#f8fafc,stroke-width:1.5px
  classDef stop fill:#522137,stroke:#fd8095,color:#f8fafc,stroke-width:1.5px
  classDef data fill:#243448,stroke:#9baec7,color:#f8fafc,stroke-width:1.5px
  class recognized core
  class partial gate
  class invalid stop
  class absent,unrecognized data
```

| State | Meaning |
|---|---|
| `absent` | The file does not exist. Optional records can stay absent. |
| `unrecognized` | The first line lacks the current marker for this record, including when it names an older version. Read the Markdown directly. |
| `partial` | The structure is there and a section or value still needs content. |
| `invalid` | The structure or a reference is inconsistent. The issues name the lines. |
| `recognized` | Complete and consistent. Open work and a blocked verdict are still possible. |

Keep the first line that `new` writes, such as `<!-- faber:requirements v8 en -->`. It names the record, the format and the language. All five records are in format 8. An older one needs an [explicit conversion](../guides/upgrades.md#convert-a-record), and neither a read nor `faber update` makes it.

`specs/README.md` in your project shows each record in full, and [Specs](../project/specs.md#one-form-for-the-five) explains the form that they share. The check refuses these, with the line and what to write instead:

- A title or a numbered heading that differs from the one `new` writes, or a heading without a blank line on each side. Text inside a code fence is inert.
- A code fence or a comment without its own closing mark. Under an item the mark is indented like the opening one.
- A line that opens like an item and is none, such as `- AC 01: title`, and a plain bullet where only items go.
- An ID used twice, a link to an ID that nothing declares, and an item of the wrong family in a section.
- The first line of a criterion, a recommendation, a finding or an item of the plan with more than 100 characters, without its ID and links.
- A section that still has `...`, or a numbered section with nothing in it. Write `None.` when there is nothing to say.
- A criterion without a scenario or a constraint, a validation without a criterion, a criterion that no validation covers, and a plan without a part or without its open risks.
- A computed section that does not agree with the entries or the evaluations below it.

### faber status

```bash
faber status                              # every spec and its files
faber status expire-stale-reservations    # one spec in detail
faber status expire-stale-reservations --summary --json
```

For one spec, `status` prints each record with its state, its digest and where it stands. Below a record come its issues, its evaluations and the items still open. The last two lines are about the whole spec:

```console
$ faber status expire-stale-reservations
Faber status · 2026-12/13-expire-stale-reservations
  research.md      recognized  sha256:367de1b9…
  requirements.md  recognized  sha256:8759499c…  approved by Ana Lima on 2026-12-14
    L65  Q-01  open  Does a payment that started before the deadline count?
  plan.md          recognized  sha256:7c242c0e…  approved by Ana Lima on 2026-12-14
    L80  [ ]  FINAL01  Verify all criteria against the final revision
  execution.md     recognized  sha256:f3a33d32…  5 of 6, 1 limit
  review.md        recognized  sha256:7f22a7d7…  approved in EVAL-002
    L36  EVAL-001  2026-12-15  4c1d9e0  changes requested  open: REV-001
    L67  EVAL-002  2026-12-16  37a1ee3  approved           no open findings
  Stands   Open: FINAL01
  Project  5e0b7a9 sha256:d7d02fda… after EV-003
```

- **Stands** says what the spec waits for. If somebody changed approved requirements, it says that the owner has to approve them again, even while the file still says `approved`.
- **Project** names the commit and the content of the project now. A reviewer takes this line before reading and hands it to [`faber review record`](#faber-review-record) with `--read`. If Git cannot read every file, the line has no digest and a hint gives the reason.

A successful read can show invalid records. Run the [record check](#record-commands) when the exit code matters.

Take a digest from here for `--expect`: the one of `execution.md` for `execution record`, and the one of `review.md` for `review record`.

The lines beside open items point to `plan.md`. Their marks come from `execution.md`. With no execution, every item is open. With an execution that fails its check, the progress is unknown and the items are left out.

`--summary --json` has the same facts without the parsed records. [The fields](#status) are described below.

### Focused reads

`show` prints a whole record. Two flags print a part of it.

| Flag | What it prints |
|---|---|
| `--index` | Every ID with its line, where it stands and its title. |
| `--item <ID>` | One item with its source, what it names, what names it and, in an execution or a review, everything said about it. |

```console
$ faber requirements show expire-stale-reservations --item FR-01
Faber requirements show · 2026-12/13-expire-stale-reservations
  requirements.md  recognized  sha256:8759499c…
  Approval         approved
  FR-01  L34–L35

- FR-01 (G-01, G-02): Checkout and the API refuse a reservation at or after its expiry.
  The database clock decides. This takes up [REC-01](research.md) and [REC-02](research.md).

    Names     G-01     Supports    requirements.md:34
    Names     G-02     Supports    requirements.md:34
    Names     REC-01   Cites       requirements.md:35
    Names     REC-02   Cites       requirements.md:35
    Named by  AC-01    Covers      requirements.md:43
    Named by  IMP-01   Comes from  requirements.md:51
    Named by  RISK-01  Mitigation  requirements.md:56
    Named by  Q-01     Affects     requirements.md:70
    Named by  Q-02     Affects     requirements.md:83
    Named by  DEC-02   Affects     plan.md:34
```

The item can be in one record and the lines that name it in another. An ID that the record does not have exits 1 and says so. The index of a record that fails its check can miss items, so read the issues first. For an ADR, `--index` shows [its row in the catalog](#faber-adr).

### faber approve

```text
faber approve <id-or-slug> [--dry-run] [--by <person>] [--source <place>]
              [--expect <digest>] [--requirements <digest>] [--json]
```

Record the next decision that waits in a spec, first the requirements and then the plan. One run records one decision. This is the only command that records an approval. The [requirements guide](../guides/first-feature.md#approve-the-scope) shows a complete run.

Before any decision the command shows the path, the start of the digest, how many declarations the record has, the questions without an answer and the [points of the research](../project/specs.md#answer-one-question-first) that no item answers. If the record had an approval, it also shows each line removed or added since the approved text, under the declaration, section or header that holds it. That includes approval lines that someone edited by hand. Blank lines and line endings that changed next to other lines are left out. A character that a terminal does not draw appears as its code, such as `\u200b`. So does a space at the end of a line, as `\x20`.

For a plan it also lists the open risks and the impacts that no task answers, and says that the approval covers no commit, push, pull request or release.

The approved text comes from the Git history reachable from `HEAD`. If nobody committed it under this path, if an edit damaged the last approval, or if the clone lacks older commits or versions, the command says so and shows no comparison. It also says so if no approval is left in the record but it had one.

For a plan approved for an earlier scope, the command also shows what changed in the requirements since that scope. The approved text of the plan tells which scope that was. If that text is not at hand, the command uses the scope that `plan.md` names now and says that nothing proves it.

| | At a terminal | Anywhere else, or with `--json` |
|---|---|---|
| **Asks** | One question. Only `y` or `yes` records the decision. | Never. |
| **Person** | `git config user.name`, or `--by` | `--by` |
| **Source** | `Answered at a terminal`, or `--source` | `--source` |
| **Digest** | The text on the screen. `--expect` is optional. | `--expect`, and `--requirements` for a plan |

Faber asks only when its input and its output are both a terminal. Without the options it needs, the command records nothing, prints the complete call and exits 64. The placeholders for the person and the place are refused until you replace them, and so are words such as `Pending` or `TBD`. A digest that names another text is refused first, so a decision on one record never turns into a command for the next. A digest has to be complete, with its `sha256:`. It covers only its record, so read cited research again if it can have changed. `faber requirements check` and `faber plan check` print it. Write the person and the place as one line of plain text without `<` and `>`.

**Faber records the decision. It does not verify the person.** The date is the local day of the run, and no option changes it. An answer covers only the text that was shown, so keys pressed before the question do not count. If the record, the scope under a plan or research that they cite changes while the question waits, or if the command is interrupted before it writes, nothing is recorded. The message names every file that changed and the command that shows it.

The command accepts every state of an existing record except a current approval. It replaces the fields of the earlier approval and keeps one line about it in the comment below them: its seal, date, person and place. 

It exits 1 before asking when a record fails its check, when no decision waits, when `execution.md` or `review.md` exists, and when the file cannot be replaced.

With `--json` the reply has `id`, `kind`, `path`, `digest`, `approval`, `counts`, `open`, `uncovered`, `unanswered`, `comparisons` and `dry_run`, plus `requirements` for a plan. `open` includes the questions put off until later, with their `condition`. For a plan, `open_risks` lists the risks it leaves open and `unaddressed` the impacts that no task answers. `after` is the new digest of the file and appears once the decision is recorded.

Each entry of `comparisons` has a `path` and a `result`. If the approval is known, `actor` and `date` name it. `scope` is true for the requirements under a plan, and `unverified` is true if nothing proves that the plan was approved for the scope they are compared with. The list is empty for a record that never had an approval. If Git gives no answer about that, the entry is `unknown`.

| `result` | Meaning |
|---|---|
| `changed` | `changes` lists the lines in `removed` and `added`, with the declaration, section or header in `where`. |
| `same`, `spacing`, `approval lines` | The text is the same, or only spacing or the lines that Faber writes differ. |
| `missing`, `unknown`, `unreadable` | Git does not have the approved text, Git gave no answer, or an edit damaged or removed the approval. For the requirements under a plan, `unreadable` means that nothing tells which scope the plan was approved for. Read the whole record. For `unknown`, `reason` says what Git answered, or that the clone lacks older commits or versions. |

### Approvals

`faber plan new` needs an approval of the requirements, and `faber execution new` needs one of the requirements and one of the plan. Both compare the digest that the owner decided on with the file as it is now.

| State | Meaning |
|---|---|
| `pending` | Nobody decided yet. |
| `approved` | The decision covers this exact text. The one of a plan also names the requirements that it follows. |
| `reopened` | The text changed after the decision, or the plan follows requirements that changed. |
| `invalid` | The record fails its check, somebody edited the lines that Faber wrote about the approval, or the text changed after the execution began. |
| `unrecorded` | The record comes from before Faber wrote approvals. |

`faber status` and `--index` print the computed state. Before execution or review starts, an approved text can change by hand. The check then lists what is new, changed or gone and what cites it, as in [this example](../project/specs.md#change-an-approved-rule).

The comparison reads the approved text from the Git history. If nobody committed it, the check says so and cannot name the items. With `--json`, `since_approval` holds the same list as the `comparisons` of [`faber approve`](#faber-approve), with the `items` that changed. The difference alone never fails the check. Until the owner decides again, `plan new` and `execution new` refuse.

### faber execution record

After `faber execution new <id>`, append one entry of evidence. The entry can cover several milestones. Faber writes only `execution.md`, where it also computes the progress again. The plan and the requirements must still match their original digests. Preview with `--dry-run`, then repeat the same verified entry without it. If somebody had written in the computed section, the reply shows each line that goes away. [See it in the tutorial](../guides/record-evidence.md#record-the-result).

| Flag | Required | Value |
|---|---|---|
| `--input -` | Yes | One JSON array on stdin, with one `title` and at least one other operation. |
| `--expect <digest>` | Yes | The execution digest from `faber status`. |
| `--dry-run` | No | Show the entry and the progress without writing. |

Each operation other than `title` and `text` becomes one line of the entry. Give one to each separate result or cause.

| Operation | Other fields | What it records |
|---|---|---|
| `title` | `text` | The result in one line of up to 100 characters. It can hold inline code. |
| `done` | `ids` of open tasks, optional `text` | Finished tasks. |
| `pass` | `ids` of checks, `text` | Checks that ran and hold. A closure needs every task and validation of its milestone. A check that already holds can pass again with a newer result. |
| `fail` | `ids` of open checks, `text` | Checks that ran and do not hold. A marked check is reopened instead. |
| `reopen` | `ids` of marked items, `text` | The cause that undid their marks. The closure of the milestone and the marked final checks reopen with them. |
| `observe` | `ids` of items, milestones or `FINAL`, `text` | A fact that changes no mark. |
| `limit` | `ids` of items, `text` | What their evidence does not cover. It stays in the progress. |
| `lift` | one entry in `entries`, `ids`, `text` | Why a limit that this entry stated is gone. |
| `correct` | `entries`, `text` | What an earlier entry says wrong, and what is right. Its text and the marks stay. |
| `text` | `text` | Paragraphs, lists, tables and code that belong to the whole entry. |

Every line about items or entries takes `findings`, the IDs declared in `review.md` that explain it. The reviewer decides whether the repair resolves them. `limit` and `lift` take none.

```json
[
  {"op":"title","text":"The deadline itself is still accepted"},
  {"op":"reopen","ids":["M01.TASK01","M01.VAL01"],"findings":["REV-001"],"text":"the check compares the day and drops the hour."}
]
```

Faber writes the date and, in a Git repository, the commit, with `uncommitted` when files outside `specs/` differ from it. It also links the entries that this one repairs. The text is Markdown and never runs. HTML in it is refused.

Run `faber execution check <id>` to check the entries, the baselines and that the progress agrees with them.

`pass` and `done` warn when an earlier milestone is still open and name its open closure criteria. The entry goes through.

If a reply is lost, send the same call again. `--expect` makes Faber refuse it if the first one was recorded.

### faber review record

After `faber review new <id>`, append one whole evaluation. Faber writes only `review.md`, where it also computes the first section again, under the same rule about lines that somebody wrote there. No earlier evaluation changes. Preview with `--dry-run`, then repeat the same evaluation without it. [See it in use](../workflow/review.md#record-a-verdict).

| Flag | Required | Value |
|---|---|---|
| `--input -` | Yes | One JSON array on stdin, with one `title`, one `verdict`, one `checks` and a result for every criterion. |
| `--expect <digest>` | Yes | The review digest from `faber status`. |
| `--read <text>` | Yes | What you read: the value of `project` in `faber status <id> --summary --json`, taken before you started. |
| `--dry-run` | No | Show the evaluation without writing. |

| Operation | Other fields | What it records |
|---|---|---|
| `title` | `text` | The result in one line of up to 100 characters. |
| `verdict` | `text` | `approved`, `changes requested` or `blocked`. |
| `limit` | `text` | One thing that this evaluation does not cover. |
| `text` | `text` | An opening paragraph. |
| `finding` | `ids` with the next number, `severity`, `title`, `where`, `text`, `fix` | A new problem and its proof. The severity is `blocker`, `major`, `minor` or `suggestion`. |
| `resolve`, `partial`, `open` | `ids` of earlier findings, `text` | How you checked the repair. A finding without a word anywhere in the evaluation stays open, and the reply names it. |
| `pass` | `ids` of criteria, `text` | What you checked now and what you saw. |
| `carry` | `ids` of criteria, `text` | Why an earlier result still holds. Faber names the evaluation that checked each criterion. |
| `fail`, `missing` | `ids` of criteria, `findings`, `text` | A case that fails, or proof that nobody has. Name the open `blocker` or `major` that says what to repair. |
| `defer` | `ids` of criteria, `text` | The later phase and the condition that completes it. |
| `checks` | `text` | How you checked: commands, results and what they prove. |

Faber refuses a verdict that the evaluation contradicts. An open `blocker` requires `blocked`, and `blocked` requires an open `blocker`. `changes requested` needs an open `major` or two open `minor` findings. `approved` excludes an open `major` and any `Failed` or `Missing` criterion. It also refuses to carry a result when a check of that criterion failed or was reopened and nothing shows that the earlier evaluation had read that entry. While `execution.md` breaks its format, no result can be carried.

The evaluation covers what `--read` names. If the project changed while you read, or Faber cannot tell, it writes the evaluation anyway and the reply says so. The text is Markdown and never runs. HTML in it is refused.

If a reply is lost, send the same call again. `--expect` makes Faber refuse it if the first one was recorded.

### faber ui

```bash
faber ui                              # list all specs
faber ui expire-stale-reservations    # start on one spec
faber ui --port 0                     # a free port
```

`faber ui [id-or-slug] [--port <n>]` serves [the spec interface](../guides/spec-ui.md) on `127.0.0.1`. The default port is 3100. Open the printed address and stop the server with Ctrl+C. A selector chooses the starting page. **Every spec in the project remains available on that port.**

The release binary includes the interface and its diagram renderer. It needs no prepared `.work/`, [documentation portal](#faber-docs) or internet connection. The server reads the files on disk for each spec request and writes nothing. For automation, use [`faber status <id> --json`](#status).

The header names the project directory and shows its current Git branch. With a detached HEAD it shows the short commit ID. If Git is unavailable or the project is outside a checkout, only the project name appears.

By default, **Auto** checks the project and the open list or spec every 30 seconds while the tab is visible. Choose 10, 30 or 60 seconds, or **Off** to stop periodic checks. The browser remembers this choice for the same address when local storage is available. **Read again** and returning to the window still refresh the page. The time in the header is the last successful reading of the list or spec.

Refreshing keeps the current view and filters. If the spec list shrinks past the current page, the address moves to the last available page. If the new records lock a view, the page explains why in place. A failed refresh leaves the last data and time visible. When the server stops answering, a notice gives the command to start it on the same port.

#### View addresses

Replace `…` with `/specs/<YYYY-MM>/<DD-slug>`. An address keeps the view, filters and explicit selection. A teammate can open the same path and query on their own server to read their checkout.

| Address | What it shows |
|---|---|
| `/` | The [spec table](#spec-table-filters), newest first. Expand a row for the full ID, record states and reviewed revision. Select the title to open the spec. |
| `/specs/<YYYY-MM>/<DD-slug>` | **Overview** opens with the latest verdict and what is open. Below it are what each record holds, the evaluations from the latest to the first, the purpose beside the work that is left and what nobody checked, and the goals. A spec with no recognized record opens in **Read**. |
| `…/read/<record>` | **Read** opens `requirements`, `research`, `plan`, `execution` or `review`. Use `?line=42&source=true` to read the Markdown at line 42 or `?titles=true` to list only the titles of the declarations. |
| `…/plan` | **Plan** opens at the first milestone with work left. It shows a milestone (`?m=M02`), the final checks (`?m=final`) or an item with its history (`?item=M02.VAL02`). Use `?filter=open` for unchecked items or `?filter=reopened` for items ever reopened, including those completed again. |
| `…/trace` | Follow a criterion (`?ac=AC-02`) through validations, entries and review results. `?filter=failing` includes criteria that did not pass in the latest evaluation. `?filter=changed` keeps those whose result changed between evaluations. Open goals with `?group=goals`, risks with `?group=risks` and [impacts](../guides/spec-ui.md#follow-an-expected-impact) with `?group=impacts` or select `?impact=IMP-01` to inspect source rules, choices and responding tasks. |
| `…/evidence` | **Evidence** lists the entries from the newest. Use `?order=oldest` to reverse it. Filter by word (`?action=Reopened`), milestone (`?group=M02`), item (`?item=M02.VAL02`) or finding (`?links=finding`), or open an entry (`?entry=EV-001`). |
| `…/review` | **Review** lists the evaluations from the latest to the first and shows the verdict, the limits, the findings and the criteria of one of them. By default it opens the latest. Use `?rv=EVAL-002` for another one, `?group=findings` to list every finding, the open ones first, or `?finding=REV-007` to open one of them there. |
| `/licenses.txt` | License notices for the packages and icons in the interface. |

**Sources** lists each record's path and state. For a file that exists it also shows the digest, line count and diagnostics. A locked view identifies the record it needs. See [Troubleshooting](../guides/troubleshooting.md#spec-interface) for missing progress or a view that stays locked.

#### Spec table filters

Combine filters, for example `/?q=orders&month=2026-12&plan=in-progress&review=changes`. The table filters and sorts before pagination. The Faber logo returns to the same list.

| Query | Accepted values |
|---|---|
| `q`, `month` | Every word in `q` must occur in the title or ID, ignoring case and accents. `month` is the `YYYY-MM` of the spec ID. |
| `plan` | `none`, `unavailable`, `not-started`, `in-progress` or `complete`. The count includes tasks, validations and closure criteria across milestones. Final checks have a separate count. |
| `review` | `approved`, `not-approved`, `changes`, `blocked` or `unreviewed`, by the latest evaluation. `not-approved` includes specs without a review. |
| `sort`, `dir` | `title`, `date`, `milestones`, `progress` or `review`. Direction is `asc` or `desc`. Dates default to descending, other columns to ascending. |
| `page`, `size` | Pages start at 1. Show 10 (default), 25 or 50 rows. |

#### Reading records

The labels follow the [specs language](#languages). In **Read**, Faber resolves supported references to records and declarations within the current spec. Other links, images and HTML in Markdown stay inert. Comments such as the format marker appear only in **Source**.

If the record contains invalid UTF-8, **Read** warns you and displays each invalid byte as `�`. The digest covers the original bytes. Use `faber <record> show <id>` without `--json` to capture those bytes.

Selecting an example temporarily fills its outline in the current view. The address, source line and review result stay unchanged. **Show template** or a new requirements revision clears the example.

In **Read**, hover over a link or focus it with Tab to inspect the relationship. Follow an impact to **Trace** even without usable progress when the requirements are recognized and have active impacts. Only a complete plan can establish **No planned response**. A missing, partial, invalid or unreadable plan leaves that question open.

The magnifier beside **Sections** finds an ID or words in the open record and leads to each match. Escape closes it. **Titles only** folds every declaration to its title. The **?** button explains the IDs and arrows the record uses. In a narrow panel these controls are icons that show their names under the pointer.

The **Sections** list follows the current heading or subheading in both **Rendered** and **Source**. Selecting a heading puts its line in the address. Scrolling updates the highlight and leaves the address and browser history unchanged.

The interface draws fenced `mermaid` blocks locally as images in the current theme. Use **+** and **−** to zoom, select the percentage to reset, or expand a diagram and press **Esc** to return. Drag a magnified diagram to pan. If a diagram cannot be drawn, its code stays visible. **Read → Source** shows the original Markdown.

#### Errors and refusals

| Refusal | When |
|---|---|
| Exit `1` before listening | The project cannot be read, the selector matches zero or multiple specs, the port is taken, or the [binary lacks the interface](../guides/troubleshooting.md#spec-interface). |
| Exit `64` | More than one selector, a malformed dated ID, a port outside 0 to 65535, or `--json`. |
| HTTP `403` | A request names a host other than `127.0.0.1` or `localhost` on this port. Requests marked `same-site` or `cross-site` by `Sec-Fetch-Site` are also refused except for top-level navigation outside `/api/` with `GET` or `HEAD`. |
| HTTP `405` | A request passes the host and site checks but uses a method other than `GET` or `HEAD`. |

## Documentation and workspace commands

### faber adr

Decision records live in the catalog that `docs/_sidebar.md` marks with `<!-- adr -->`. Create the portal first with `faber docs init`. See [Give a decision a permanent address](../project/documentation.md#give-a-decision-a-permanent-address).

| Command | Behavior |
|---|---|
| `faber adr new <slug>` | Picks the next four-digit ID, creates the file as Proposed and adds the catalog row. `--title <text>` sets the title. Accepts `--dry-run`. |
| `faber adr list` | Prints ID, title, status and path. |
| `faber adr show <id-or-slug>` | Prints the Markdown. Four digits always select an ID. `--index` adds the path, the catalog row and whether both agree. |
| `faber adr check <id-or-slug>` | Compares title, ID, date and status with the catalog and verifies the four sections. |

#### Edit a decision and its row

Write an ADR by hand, as any other page, and run `faber adr check` to compare it with its row in the catalog. When an agent has to change a decision and its row together and somebody else approves the change first, use [a reviewed edit](#reviewed-edits) with the `docs` role and a four-digit ID. `faber adr show 0001 --index --json` gives the exact paths, the row and `matches_catalog`.

| Operation | Scope and input |
|---|---|
| `set-field` | On a Proposed ADR, target `field` with exact `old` and `new`. Choose `context`, `decision`, `alternatives`, `consequences`, `title`, `date` or `status`. Both the old and the new narrative must consist of ordinary paragraphs or lists. Preserve headings, metadata, tables, code, HTML, links, bare URLs and bracketed references. Use a plain title and `YYYY-MM-DD` date. A change to `Accepted` or `Rejected` requires a complete record and the owner's explicit decision with `source`. |
| `catalog` | Use one operation and grant when the resulting title, date or status differs from the row, or when the row is missing. Omit both when the row already matches the requested result. Target the owning ID at the catalog path. Supply the full `old` row or `""` if missing. Verify every change in the generated row against the request. |
| `link`, `unlink` | For a Proposed ADR, target the owning ID at the catalog path. Supply `relation` (`Extends`, `Amends` or `Supersedes`) and the earlier listed decision's `id`. Grant that exact link. Change a given relationship to a given ID once per batch. Preserve grouped relationships and stop on ambiguous or unrelated prose in the cell. |

A relationship edit and a final status change require separate decisions. A partial write could leave the ADR finalized before the relationship is saved. If asked for both in one batch, stop before publishing either. With separate authorization, edit the relationships while the ADR is Proposed, reconcile them, then inspect the new base before proposing the decision.

When both files change, set the document as `destination` and name the catalog in each catalog grant's `path`. For a catalog-only change, use the catalog as `destination`. Each file has a separate outcome. After a partial write, inspect the first unsaved file's `reason` and both current paths. Preserve the saved work and obtain a decision before proposing the remaining repair.

**Check the document and its row separately.** An unfinished Proposed ADR can show `check.state: partial` in the index and reconciliation. If its title differs from the catalog, `matches_catalog` is false in the index and `adr check` reports `record.state: invalid`. Confirm which title the owner authorized. After a successful catalog repair, `adr check` can still report `partial` and reconciliation can exit 1 because sections remain empty. Report the saved row and the unfinished sections separately.

### faber docs

| Command | Behavior |
|---|---|
| `faber docs init` | Add a [Docsify portal](../project/documentation.md) under `docs/` in [two parts](../project/documentation.md#know-which-part-is-yours). Faber creates missing starter files for your team, including `docs/index.html`, the sidebar, the home page and an empty decision catalog. It records the assets under `docs/assets/faber/` in `.faber.json` and lists existing pages the sidebar does not link yet. Accepts `--dry-run`. |
| `faber docs check` | Check sidebar links, linked directory indexes and pages nothing links to. |
| `faber docs serve` | Serve `docs/` on `127.0.0.1`. `--port <n>` changes the port from 3000, and `--port 0` picks a free one. It answers a request that names `127.0.0.1` or `localhost` on its port and reads, with `GET` or `HEAD`, and refuses the rest. Stop with Ctrl+C. |
| `faber docs eject` | [Take the portal back](../project/documentation.md#take-the-portal-back). The manifest stops recording portal files. Everything in `docs/` stays in place. A binary newer than the harness may eject. An older binary and a development build over a release are refused even in a dry run. Accepts `--dry-run`. |

For an authorized [sidebar edit](../project/documentation.md#check-the-navigation) use `faber docs edit docs/_sidebar.md` with role `docs` and that exact destination. Target the label with `set-link`. Supply `name` and the `old` and `new` local Markdown paths. Empty `old` adds a link. Empty `new` removes it. When replacing, grant `Unlinks` to the old path before `Links` to the new one. Keep the marked decision directory and reachable pages intact.

Choose a unique list entry. Removing a parent could move its children under another page, so the command refuses that change. For local resources such as an image linked from a directory index, the proposal checks presence, identity and permissions without copying the binary contents.

`docs init` checks everything before it writes. It stops, and changes nothing, when it finds one of these.

| It found | What to do |
|---|---|
| A `docs/index.html` that is not the file `docs init` creates, in a repository whose manifest records no portal | [Hand the site over](../guides/upgrades.md#hand-an-earlier-portal-to-faber), or keep it as your own. |
| A file in `docs/assets/faber/` that differs from the shipped one and that the manifest does not record | Move it out of that directory, which belongs to Faber. |
| A harness on another release than the binary | Run `faber update` first. An older binary and a development build over a release are refused even in a dry run. `docs init` shows only plans the binary could apply. |
| A sidebar link that leads nowhere | Fix the link. `faber docs check` lists every one. |
| A directory it may not write to | Make the named directory writable. |

### faber preview new

```bash
faber preview new .work/tmp/previews/expiry-boundary/timeline.html --source specs/2026-12/13-expire-stale-reservations/plan.md
```

Copies an offline HTML template to a new file and prints its `file://` URL. The notice in it names the source, the requirements or the plan of a spec, and no text of the record goes into the file. Use lowercase kebab-case names, in a workspace that [`faber work prepare`](#faber-work) protects. An existing file is refused. `--dry-run` checks the path and the source without writing.

### faber preview check

```bash
faber preview check .work/tmp/previews/<name>.html
```

A **preview** is a disposable HTML mockup for a proposal. To read the spec, use [`faber ui`](#faber-ui).

Use a protected `.work/` and a nonempty `.html` or `.htm` file under `.work/tmp/previews/`. The marked `<header data-faber-preview="non-authoritative">` must show exactly one existing project-relative spec record path and the visible words `Non-Authoritative Preview` or `Prévia não autoritativa`.

Keep scripts and styles inline. Refer to images by relative paths inside the preview tree. The check rejects missing files, symlinks, remote resources, module scripts and common network calls. It never executes page code and cannot predict dynamic requests. Open the printed `file://` URL to verify the mockup works offline.

### Reviewed edits

Two commands publish a change that somebody reviews first: `faber adr edit 0001` and `faber docs edit docs/_sidebar.md`. Both work the same way, and each has a `reconcile` beside it.

**Say what the change may do.** `--scope` holds the owner's instruction as one JSON object: an `origin` without private details, the `role` (`docs`), the `destination`, the `required` effects, any `permitted` ones and an `exclude` list, which can be empty. An effect names `op` and `target`, plus `path` for another file and `links` for the exact relations.

```json
{"origin":"Issue 47","role":"docs","destination":"docs/_sidebar.md","required":[{"op":"set-link","target":"Expiry","links":[{"relation":"Links","id":"/booking.md"}]}],"exclude":["create"]}
```

**Prepare it.** Send the operations as one JSON array on stdin, and read the whole proposal. `--dry-run` writes nothing. `--save .work/tmp/expiry/proposal.json` keeps the proposal in a fresh private directory.

```json
[{"op":"set-link","name":"Expiry","old":"","new":"/booking.md"}]
```

```text
faber docs edit docs/_sidebar.md --input - --scope '<scope>' --dry-run --json
```

**Publish it once.** Send the unchanged reply on stdin, or name the saved file in `--from`, with the reference that `review` gave you.

```text
faber docs edit docs/_sidebar.md --from - --review <reference> --json
```

Under the project lock, Faber builds the proposal again and compares it, the files and everything it depends on. A difference stops the write, and `error.changed` names what moved: `digest`, `identity`, `permissions` or `presence`. A file with special mode bits, an access list or Linux capabilities is not replaced.

Each file publishes separately. An interrupted change can leave only some of them saved. The receipt, the object with `"type":"receipt"`, says which, and its first unsaved file gives a `reason`.

#### Reconcile

If the reply is lost, compare the proposal with what is on disk before you do anything else. This writes nothing.

```text
faber docs reconcile docs/_sidebar.md --from - --review <reference> --writer-status <exit> --receipt '<receipt>' --json
```

Give the exit code of the writer, `terminated` if it ended and the code is lost, or `unknown` if it may still be running. Leave `--receipt` out when none arrived.

| Report | Meaning |
|---|---|
| `writer_status`, `may_still_write` | What you said about the writer. Only `unknown` leaves the attempt open. |
| `receipt` | `matches`, `mismatch`, `partial`, `missing` or `unverified`. |
| `files`, `changed_dependencies` | Each path compared with the proposal, and the inputs that changed since. |
| `effects` | Each effect and link that the scope asked for, checked one by one. |
| `check`, `check_ok`, `unavailable` | The check of the result, or why there is none. |
| `evidence_limit` | What this comparison cannot tell, in one sentence. |

Exit 0 requires a writer that exited 0, a matching receipt, the expected files and effects, unchanged inputs and a passing check. Matching bytes do not say who wrote them. [Preserve what you find](../guides/troubleshooting.md#did-an-edit-reach-the-file) and never send a lost edit again before this answer.

### faber work

[`.work/`](../project/workspace.md) is local and Git never carries it. Both commands work on one checkout and accept `--dry-run`.

| Command | Behavior |
|---|---|
| `faber work prepare` | Creates `.work/tmp/` and `.work/refs/`, and puts the `.gitignore` rule back when it is gone. Run it once in a new clone. It refuses to take over files it did not put there. |
| `faber work clean` | Removes `.work/tmp/` and nothing else. References and notes stay. |

## Languages

A project sets languages separately for living documentation and specs. `faber init` chooses them from the first source that has a value. Afterwards [`faber config`](#faber-config) shows and changes them.

| Order | Documentation | Specs |
|---|---|---|
| 1 | `--docs-lang` | `--specs-lang` |
| 2 | `--lang` | `--lang` |
| 3 | `FABER_DOCS_LANG` | `FABER_SPECS_LANG` |
| 4 | `FABER_LANG` | `FABER_LANG` |
| 5 | `en` | `en` |

The environment variables only choose defaults for an adoption. They never change a stored language. Templates have English and Brazilian Portuguese headings. For any other language Faber uses the English headings, and JSON reports both `language` and `template_language`.

## Text output

Reports use the following layout, skipping parts that do not apply.

```text
Faber check · /home/you/faber-lab
  PASS  work-gitignored              root .gitignore protects .work/ (structural check outside Git)
  FAIL  ephemeral-artifacts-in-work  ephemeral test/coverage artifacts at repo root: coverage.out
  PASS  specs-no-binaries            no binary files or HTML previews under specs/
  PASS  faber-skills                 all 8 canonical faber-* skills valid
  PASS  specs-contract               found specs/README.md
  PASS  faber-manifest               schema v4 (faber X.Y.Z, 10 managed files verified)
5 passed, 1 failed
Hint: Remove root artifacts before retrying. Use .work/tmp/ for disposable outputs after adoption
```

| Part | Rule |
|---|---|
| Title | `Faber <command> · <subject>`. The subject is the project directory, a spec ID or a decision ID. |
| Context | A plan for `init` or `update` shows the harness version it would install. A plan for `init` adds the two languages it would store. |
| Rows | Indented two spaces, in columns as wide as their widest cell. Details sit under the row they explain, indented four. `L7` means line 7 of that record. |
| Result | One line without indentation, such as `5 passed, 1 failed` or `Dry run. No files written.` |
| Hint | `Hint:` and the next step, with the command in backticks. |

On success, `new` prints the ID, `adr list` prints one decision per line and `show` prints the Markdown or, for `config show`, the settings. With `--dry-run`, `new` prints a report showing the proposed path. An error goes to stderr as `Error:`, followed by `Hint:` when Faber knows the next step.

## JSON output

`--json` prints one document on stdout, including for errors. Help is text. The commands `ui`, `docs serve` and `completion` reject `--json` with exit code 64.

### Errors

```json
{
  "ok": false,
  "error": {
    "code": "usage_error",
    "message": "usage error: expected show \u003cid-or-slug\u003e",
    "exit_code": 64,
    "hint": "Run `faber review show --help` for valid arguments and flags"
  }
}
```

`code` is `usage_error` or `operational_error`. `hint` is present when Faber knows the next step. A failed check prints its normal report and exits 1. An interrupted delivery can leave no usable response. Preserve the writer exit independently.

### Records

These actions return `kind`, `id` and a project-relative `path`. ADRs also include `title`, `status` and `date` when present. Keep IDs as strings, so `0006` keeps its zeros.

| Action | Document |
|---|---|
| `new` | One object, plus `dry_run`, `language` and `template_language`. Compact requirements include `compact: true`. The record created by `spec new` has `kind` set to `requirements`. |
| `show` | One object with the Markdown in `content`. |
| `show --index` | `state`, `digest`, the computed `approval` and `items`, each with `id`, `line`, `end_line`, `text` and, where it applies, `state`, `severity` and `in`, the entry or evaluation it stands on. |
| `show --item` | The same fields and `item`, with its `source`, its `links`, the `incoming` ones and the `statements` made about it. |
| `check` | One object, plus `ok`, `record` and, when an approved text changed, `since_approval`. Read `record.state` and `record.diagnostics`. |
| `adr list` | An array of objects in ID order, or `[]`. |

### Status

`faber status --json` returns an array of `{id, files}` in ID order. `faber status <id> --json` returns `id` and `records`, keyed by `research`, `requirements`, `plan`, `execution` and `review`, then `approvals`, `stands` and `project`. Every record has a project-relative `path` and a `state`. Empty optional fields can be absent.

| Field | Content |
|---|---|
| `approvals.requirements`, `approvals.plan` | The computed [state](#approvals), with `actor`, `date`, `source`, the digest `reviewed` and, for a plan, the `requirements` it follows. |
| `stands` | What the spec waits for, in one sentence. |
| `project` | The commit and content of the project now, for `--read`. `project_unread` says why it has no digest. |
| `records.<kind>.state` | One of the [record states](#record-states). Read it before anything else. |
| `records.<kind>.digest` | `sha256:` digest of the complete file. `execution record` and `review record` take it as `--expect`. |
| `records.<kind>.diagnostics` | Issues, each with `line`, `code` and `message`. |
| `records.research.answer` | The `question`, the `date` and `revision` that the author examined and any `limits`. |
| `records.research.recommendations` | Each point has an `id`, a `word`, a `title`, its `line`, the `sources` it rests on and the items that cite it in `answered_by`. |
| `records.research.references` | The sources, each with `id`, `line` and `text`. |
| `records.requirements.unanswered` and `records.plan.unanswered` | The points to fix, adopt or settle that no item answers, while that record waits for a decision. |
| `records.plan.unaddressed` | The impacts that no task answers, while the plan waits for a decision. |
| `records.requirements.uncovered_rules` | Each FR or NFR that no criterion covers. |
| `records.requirements.unread_research` and `records.plan.unread_research` | The state of a research that fails its check, so its points could not be compared. |
| `records.requirements.criteria` | The acceptance criteria IDs. `coverage` maps each to its requirements. |
| `records.requirements.declarations` | Each AC has an `id`, title in `text`, source `line`, `requirements`, `constraints`, `scenarios` and `notes`. Each scenario holds `steps` with the written keyword and inherited phase. An outline also has `examples` with ordered columns and rows. |
| `records.requirements.scope` | The goals, non-goals, rules, guarantees and risks, each with `id`, `kind`, `line`, `text` and any `responses`. `scope_links` groups the relations by ID, in both directions. |
| `records.requirements.choices` and `records.plan.choices` | Each question or decision has an `id`, `title`, `line`, `fields` and `links` with a relation, a target and a line. A question is `open`, `delegated`, `deferred`, `answered` or `historical`. A decision is `recorded` or `superseded`. `effective` names the decision that answers or replaces it, and `condition` when to return to a deferral. |
| `records.requirements.impacts` | Each impact has `id`, optional `area`, `text`, `line`, `end_line` and `sources`. Follow `scope_links` for source rules, choices and task responses. |
| `records.requirements.no_impacts` | The explicit reason and source line when declared. |
| `records.requirements.impact_plan` | `missing`, `partial`, `invalid`, `unreadable` or `complete`. Only the last state establishes that an impact without a task link has no declared response. |
| `records.plan.items` | Each item has `id`, `text`, `line` and `checked`. Validations include `criteria`. Tasks can include `impacts`, which do not establish coverage or progress. |
| `records.plan.branch`, `parts` and `open_risks` | The [design of the plan](../project/specs.md#the-design-in-a-plan). Each entry has `text` and `line`, and a part also its `name`. |
| `records.plan.final_checks` | Checks with an `id`, declared `phase`, `text`, `line` and joined `checked` state. |
| `records.execution.events` | The entries in ID order, each with `id`, `line`, `title`, `date`, `revision`, the entries it `repairs`, its `outcomes` and any `text`. An outcome is one line: its `word`, `line`, `ids`, `findings`, `entries` and `text`. |
| `records.execution.limits` | The limits that stand, each with `ids`, `text` and the `entry` that stated it. |
| `records.review.evaluations` | Each has an `id`, `line`, `title`, `verdict`, `date`, `revision` and `open_findings`, with any `limits`, `text` and `checks`. `content` and `after` name what the reviewer read. `decisions` and `results` hold one line each, with a `word`, `ids`, `text` and `line`. A carried result adds `from`, and a failed one its `findings`. |
| `records.review.findings` | Findings in ID order with `title`, `severity`, `where`, `text`, `fix` and source lines. `raised` names the evaluation that found it. `word` and `evaluation` give the last word on it. |

With `--summary`, each record keeps only its `state`, `path`, `digest` and `diagnostics`, and `uncovered_rules` moves to the top. Three fields are its own. `open_items` lists the items still open, and null means that the progress is unknown. `latest_evaluation` is the last one without its text. `next_finding` is the number that a new finding gets.

Read the state and the diagnostics before you conclude something from a field that is absent.

**A successful read can return `unrecognized`.** To report progress, require a recognized plan and an execution that is either absent or recognized. A broken execution suppresses `items`, `final_checks` and `events`. To report a verdict, give its revision and its limits with it. Recover the [decision that covers this revision](../workflow/sessions.md#resume-without-guessing) before acting.

### Edits

`execution record` and `review record` return `path`, `before`, `after`, `appended` and `dry_run`. Here `before` and `after` are digests. `updates` lists the marks that change, each with `id`, `line` and `checked`. `dropped` lists the lines that somebody had written in the computed section and that go away. `warnings` holds what the edit leaves behind: an earlier milestone that is still open, a finding that nobody mentioned, or a project that changed while the reviewer read.

A [reviewed edit](#reviewed-edits) returns `review`, `proposal` and an optional `archive` while it is prepared, and a receipt once it is published. In `proposal.files`, `before` and `after` are the complete text and `permissions` gives owner, group and mode, as in `1000:1000:640`.

### Setup reports

`faber check --json` returns `path`, `passed`, `passed_count`, `failed_count` and one entry in `findings` for each of the six [checks](checks.md).

`faber config show --json` returns `docs_lang` and `specs_lang`. `faber config set --json` returns `path`, `dry_run`, `changed`, and the settings before and after in `previous` and `project`.

`init` and `update` return a larger report.

| Field | Content |
|---|---|
| `ok` | Whether the run succeeded. A dry run can fail on conflicts or other blockers. |
| `path`, `target_version`, `previous_version` | The project, the binary's version and the previous harness version when one exists. |
| `project`, `custom_skills` | For `init`, the `docs_lang` and `specs_lang` to store and any team skills found. |
| `dry_run`, `can_apply` | Whether this was a preview, and whether the plan could be applied. |
| `portal` | Whether the manifest records the portal, so that its files are part of the plan. |
| `planned` | Counts, `workspace` paths, file `changes` and `manifest_updated`. Each change has `path`, `action` and an optional `reason`. An `action` is `created`, `updated`, `removed`, `unchanged` or `conflict`. |
| `blockers` | Reasons the plan cannot run. |
| `applied`, `failure` | Paths actually written, including progress before an interruption, and the failure message when present. |
| `verification` | The final check report, or `null` when it did not run. |
| `next_action` | What to do next, when Faber knows. |

### Documentation and workspace

| Command | Fields |
|---|---|
| `docs init` | `ok`, `dry_run`, `files`, `recorded`, `language`, `template_language` and `unlinked`. `files` lists created paths, `recorded` the portal assets added to the manifest and `unlinked` the existing pages the sidebar does not link yet. An interrupted write reports the files created so far and a `failure` message. |
| `docs eject` | `ok`, `dry_run` and `ejected`. The last field lists the portal files the manifest stops recording. |
| `docs check` | `ok` and `issues`. |
| `preview check` | `ok`, `path` and the `file://` `url` to open. |
| `work prepare` | `path`, `dry_run` and `prepared`. Read `prepared` for the paths written or planned. A run that stops halfway reports the completed paths and adds `failure`. |
| `work clean` | `path`, `exists_before` and `dry_run`. |

### Version

`faber version --json` returns `version`, `go_version`, `schema_version`, `capabilities` and `authoring`. Stamped builds also include `commit`. `capabilities` lists every command except help and completion, and includes `ui` even in a [build without the interface](../guides/troubleshooting.md#spec-interface).

`authoring` describes the [reviewed edits](#reviewed-edits) of ADRs and documentation. Each entry of `operations` joins a `role`, a `command`, a `subject` and an `action` with its `phase`, `fields`, `relations` and what it refuses. A trailing `?` marks an optional field. `limits` gives the protocol version and the sizes that a request can have. An operation in the list is supported. It does not say that anybody allowed it.
