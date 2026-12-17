# CLI reference

```text
faber <resource> <action> [id-or-slug] [flags]
```

Every command prints its own help with `--help`. This page lists all of them, then the JSON each one returns.

## Conventions

| Topic | Rule |
|---|---|
| Project | Commands work on the nearest directory, from the current one upwards, that holds `.faber.json`. `-C <dir>` (or `--dir`) names another project. `faber init` adopts exactly the directory it is given. |
| Output | Text by default, in [one layout](#text-output). `--json` prints one JSON document on stdout, also for errors. |
| Dry run | Every command that writes accepts `--dry-run` and then writes nothing. |
| Writes | One command writes to a project at a time. A command that writes waits up to half a second for another one, then fails and asks to be run again. A dry run and a command that only reads never wait. |
| Specs | `<id-or-slug>` is the full spec ID, or the slug alone while only one spec uses it. |

| Exit code | Meaning |
|---|---|
| `0` | The command succeeded. |
| `1` | A check failed, a conflict stopped a write, or an operation failed. |
| `64` | Invalid usage: unknown command, flag or argument. |

## Commands

| Command | Purpose |
|---|---|
| [`faber init`](#faber-init) | Adopt a directory once: install and verify the workflow. |
| [`faber check`](#faber-check) | Verify the installed workflow. |
| [`faber update`](#faber-update) | Bring the managed files to this binary's version. |
| [`faber config`](#faber-config) | Show or change the languages of `docs/` and `specs/`. |
| [`faber status`](#faber-status) | List specs, or show where one stands. |
| [`faber spec new`](#start-a-spec) | Start a spec: one change, with the draft of its requirements. |
| [`faber requirements`](#record-commands) · `research` · `plan` · `review` | List, read and check each record of a spec. Add research, a plan or a review. |
| [`faber plan record`](#faber-plan-record) | Mark plan items done with their evidence, or reopen them. |
| [`faber review reassess`](#faber-review-reassess) | Append a new evaluation to a review. |
| [`faber ui`](#faber-ui) | Serve the specs on `127.0.0.1` in an interface that reads them as they are on disk. |
| [`faber adr`](#faber-adr) | Create, list, read and check architecture decisions. |
| [`faber docs`](#faber-docs) | Set up, check and serve the documentation portal. |
| [`faber preview check`](#faber-preview-check) | Check a disposable HTML mockup. |
| [`faber work`](#faber-work) | Prepare `.work/` in a new clone, or remove `.work/tmp/`. |
| `faber version` · `faber completion <shell>` | Print the version, or a completion script for bash, zsh or fish. |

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
| `--force` | Discard local edits to managed files and take this version: an edited file is replaced, and an edited file that was retired is removed. |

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

A [spec](../project/specs.md) holds up to four records. Each one has a single word, [shared](../project/specs.md#one-word-per-record) by the skill that writes it, the command that acts on it and the file itself. Decision records take the same four actions.

| Record | Create | List | Read | Check |
|---|---|---|---|---|
| `requirements.md` | `faber requirements new` | `faber requirements list` | `faber requirements show` | `faber requirements check` |
| `research.md` | `faber research new` | `faber research list` | `faber research show` | `faber research check` |
| `plan.md` | `faber plan new` | `faber plan list` | `faber plan show` | `faber plan check` |
| `review.md` | `faber review new` | `faber review list` | `faber review show` | `faber review check` |
| ADR | `faber adr new` | `faber adr list` | `faber adr show` | `faber adr check` |

| Action | Argument | Behavior |
|---|---|---|
| `new` | `<id-or-slug>` | Adds the record to a spec that exists, from its template, and prints the spec ID. Never replaces a file. Accepts `--dry-run`. A decision record has no spec: [`faber adr new`](#faber-adr) files it in the catalog. |
| `list` | none | Prints the IDs that have this record, in order. |
| `show` | `<id-or-slug>` | Prints the Markdown as it is on disk. |
| `check` | `<id-or-slug>` | Prints the [state](#record-states), the digest and every issue with its line. Exits 0 only for `recognized`. |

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

A slug is 3 to 6 lowercase words joined by hyphens, such as `expire-stale-reservations`.

Every other `new` adds a record to a spec that exists. A mistyped slug is an error, never a second spec. When two specs share a slug, use the full ID.

| Command | Needs |
|---|---|
| `faber requirements new` | A spec that has no requirements yet. `faber spec new` already wrote the draft for every other one. Takes `--compact` and `--track`. |
| `faber research new` | A spec. |
| `faber plan new`, `faber review new` | A spec whose requirements are `recognized`. |

### Record states

```mermaid
stateDiagram-v2
  accTitle: The states of a record
  accDescr: A record starts absent. Creating it from the template makes it partial. Completing every section makes it recognized. A duplicate ID or a broken reference makes it invalid until the named lines are fixed. A file without the format marker is unrecognized.
  direction LR
  [*] --> absent
  absent --> partial: new
  partial --> recognized: Complete<br/>every section
  recognized --> invalid: Break an ID<br/>or a reference
  invalid --> recognized: Fix the<br/>named lines
  absent --> unrecognized: No format<br/>marker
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
| `unrecognized` | The file lacks the format marker. Faber does not interpret it. Read it directly. |
| `partial` | The structure is there and a section or value still needs content. |
| `invalid` | The structure or a reference is inconsistent. The issues name the lines. |
| `recognized` | Complete and consistent. Open work and a blocked verdict are still possible. |

Keep the generated marker, the numbered sections and the top-level lists. IDs follow fixed shapes: `- FR-01:`, `- NFR-01:` and `- AC-01:` in the requirements, `- REF-01:` in research, `- [ ] M01.TASK01:` in a plan and `### REV-001:` in a review. Examples inside code fences are ignored.

### faber status

```bash
faber status                              # every spec and its files
faber status expire-stale-reservations    # one spec in detail
```

For one spec, `status` prints each record's state and digest, the issues its check would report, the review evaluations and the plan items still open. Start every session with it. The digest it prints is the `--expect` value for the two commands below.

### faber plan record

Checks or unchecks plan items and appends one line under `## Evidence`, at the end of the plan. [See it in the tutorial](../guides/record-evidence.md#record-the-result).

| Flag | Required | Value |
|---|---|---|
| `--done <ids>` | One of the two | Comma-separated items to mark complete, within one milestone. |
| `--reopen <ids>` | One of the two | Comma-separated items to reopen. |
| `--evidence <text>` | Yes | One line: the command and its result, or the reason to reopen. Stored as text, never run. |
| `--expect <digest>` | Yes | The plan digest from `faber status`. A plan edited since then is refused. |
| `--phase <name>` | Yes | Where the verification ran, such as `local` or `ci`. |
| `--revision <text>` | Yes | What was verified: a commit, or `working-diff` for uncommitted work. |
| `--dry-run` | No | Show the edit without writing. |

`record` keeps every word of the phase, the revision and the evidence. It writes the characters that Markdown or HTML would read as markup as character references, such as `&#95;` for an underscore, so the text cannot become a link, a tag or a second item. A middle dot (`·`) separates the fields of the line, so one inside a field is written as `&#183;`. Rendered Markdown and [`faber ui`](#faber-ui) show the characters that were typed.

The final checks in the last section of a plan have no ID. Tick them by hand after the integrated verification.

### faber review reassess

Appends a new evaluation with the verdict `PENDING`, the criteria to trace and every finding still open. Earlier evaluations are never rewritten. [See it in use](../workflow/review.md#close-the-loop).

| Flag | Required | Value |
|---|---|---|
| `--expect <digest>` | Yes | The review digest from `faber status`. |
| `--phase <name>` | Yes | The phase under review. |
| `--revision <text>` | Yes | The revision under review. It must differ from the previous evaluation. |
| `--dry-run` | No | Show the edit without writing. |

### faber ui

```bash
faber ui                              # the list of the specs
faber ui expire-stale-reservations    # one spec, from its Overview
faber ui --port 0                     # a free port
```

`faber ui` serves the **interface** of the specs. Open the printed address. The server listens on `127.0.0.1` alone, on port 3100 unless `--port` names another, and `--port 0` picks a free one. It stops with Ctrl+C. Every page reads the records as they are on disk at that moment, and the server writes nothing, not even under `.work/`. The interface is part of the binary and loads nothing from the network.

The header names the project directory and shows its current Git branch. With a detached HEAD it shows the short commit ID. If Git is unavailable or the project is outside a checkout, only the project name appears.

**Auto** checks the project and the open list or spec every 30 seconds while the tab is visible. Choose 10, 30 or 60 seconds, or **Off** to stop periodic checks. The browser remembers this choice for the same address when local storage is available. **Read again** and returning to the window still refresh the page. The time in the header is the last successful reading of the list or spec.

Refreshing keeps the view, its choices and the address. If the new records lock a view, the page explains why in place. If a reading fails, the page keeps its last data and time. When the server stops answering, a notice gives the command to start it on the same port.

| Address | What it shows |
|---|---|
| `/` | The table of specs, newest first. Sort by title, spec date, number of milestones, plan progress or latest review. Expand a row for the full ID, record states and reviewed revision. Select the title to open the spec. |
| `/specs/<YYYY-MM>/<DD-slug>` | **Overview**: the purpose, the criteria, the milestones and the final checks, the records, the evaluations and the latest evidence. |
| `…/read/<record>` | **Read**: one record with its outline. `?line=<n>` opens it at a line, and `?source=true` shows its Markdown. |
| `…/plan` | **Plan**: the milestones, the checklist of one, and the chosen item with its criteria and its history. `?m=M02`, `?item=M02.VAL02`, and `?filter=open` or `?filter=reopened`. |
| `…/trace` | **Trace**: a criterion, the validations that declare it, their entries, and the result each evaluation gave it. `?ac=AC-02` and `?filter=failing`. |
| `…/evidence` | **Evidence**: the entries in record order under a filter of phase and one of action, with the chosen entry beside them. `?phase=`, `?action=` and `?entry=<line>`. An entry outside the form that `faber plan record` writes is kept whole, under no phase and no action. |
| `…/review` | **Review**: one evaluation at a time, the findings open at it and those it resolved, and the criteria that do not pass. Only `RESOLVED` closes a finding. `?rv=<line>` and `?finding=REV-007`. |
| `/licenses.txt` | The license notices of the code the interface carries: each package of the bundle, and the icons copied into it. |

The table searches for every word of `q` in the title or ID, ignoring case and accents. Combine the search with a month, plan progress and review result, as in `/?q=orders&month=2026-12&plan=in-progress&review=changes`. The date comes from the spec ID. `?dir=asc` starts with the oldest spec. `?sort=progress&dir=desc&page=2&size=25` shows the second page by share of plan items marked. Choose 10, 25 or 50 rows per page. Filtering and sorting happen before pagination. The Faber logo returns to the table with the same selection.

**Approved** uses the last completed evaluation. **Not approved** includes specs that have no approval, even those without a review. A clock beside the verdict means a re-evaluation is pending. Select the clock to open the row details. The previous verdict still applies to the reviewed revision, so a spec can match both **Approved** and **Pending review**.

Every choice is part of the address, so a copied address opens what was on the screen, and Back undoes the choice. On a screen wider than 760 px, a view whose address chooses nothing opens its first row beside the list, in sight: the first open item of the milestone, the first criterion that does not pass, the latest entry. An address that names a spec, a view or a choice that does not exist opens the nearest view that does, with one notice that names what was not found. A view whose record Faber does not recognize is locked and says which record it needs. **Sources** lists the path, state, SHA-256 digest, lines and diagnostics of each record. The labels follow the specs language. Links, images and HTML written in a record are inert. Comments such as the format marker appear only in **Source**.

In **Read**, the **Sections** list follows the current heading or subheading in both **Rendered** and **Source**. Selecting a heading puts its line in the address. Scrolling updates the highlight and leaves the address and browser history unchanged.

The interface draws fenced `mermaid` blocks locally as images in the current theme. Use **+** and **−** to zoom, select the percentage to reset, or expand a diagram and press **Esc** to return. Drag a magnified diagram to pan. If a diagram cannot be drawn, its code stays visible. **Read → Source** shows the original Markdown.

| Refusal | When |
|---|---|
| Exit `1` before it listens | No spec matches the selector, the port is taken (the message names the address of a server that may already serve the project), or the binary was built without the interface: by `go build`, `go install` or `make build-go` where `make build` never built it, or after `make clean`. |
| Exit `64` | More than one selector, a port outside 0 to 65535, or `--json`: the command serves pages and prints one line. |
| `403` | A request names a host other than `127.0.0.1` or `localhost` on the port of the server, or another site sends it anything but the opening of a page. |
| `405` | A request that does not read: anything but `GET` and `HEAD`. |

## Documentation and workspace commands

### faber adr

Decision records live in the catalog that `docs/_sidebar.md` marks with `<!-- adr -->`. Create the portal first with `faber docs init`. See [Give a decision a permanent address](../project/documentation.md#give-a-decision-a-permanent-address).

| Command | Behavior |
|---|---|
| `faber adr new <slug>` | Picks the next four-digit ID, creates the file as Proposed and adds the catalog row. `--title <text>` sets the title. Accepts `--dry-run`. |
| `faber adr list` | Prints ID, title, status and path. |
| `faber adr show <id-or-slug>` | Prints the Markdown. Four digits always select an ID. |
| `faber adr check <id-or-slug>` | Compares title, ID, date and status with the catalog and verifies the four sections. |

### faber docs

| Command | Behavior |
|---|---|
| `faber docs init` | Add a [Docsify portal](../project/documentation.md) under `docs/` in [two parts](../project/documentation.md#know-which-part-is-yours). Your part is `docs/index.html`, the sidebar, the home page and an empty decision catalog: a file that exists is never replaced, and a missing one returns with its defaults. Faber's part is `docs/assets/faber/`, which it records in `.faber.json`. Lists existing pages the sidebar does not link yet. Accepts `--dry-run`. |
| `faber docs check` | Check sidebar links, linked directory indexes and pages nothing links to. |
| `faber docs serve` | Serve `docs/` on `127.0.0.1`. `--port <n>` changes the port from 3000, and `--port 0` picks a free one. It answers a request that names `127.0.0.1` or `localhost` on its port and reads, with `GET` or `HEAD`, and refuses the rest. Stop with Ctrl+C. |
| `faber docs eject` | [Take the portal back](../project/documentation.md#take-the-portal-back): `.faber.json` stops recording the files in `docs/assets/faber/`, and no file is deleted or changed. A binary newer than the harness may eject. An older one and a development build over a release are refused, in a dry run as well. Accepts `--dry-run`. |

`docs init` checks everything before it writes. It stops, and changes nothing, when it finds one of these.

| It found | What to do |
|---|---|
| A `docs/index.html` that is not the file `docs init` creates, in a repository whose manifest records no portal | [Hand the site over](../guides/upgrades.md#hand-an-earlier-portal-to-faber), or keep it as your own. |
| A file in `docs/assets/faber/` that differs from the shipped one and that the manifest does not record | Move it out of that directory, which belongs to Faber. |
| A harness on another release than the binary | Run `faber update` first. An older binary and a development build over a release are refused, in a dry run as well: `docs init` shows no plan that the binary could not apply. |
| A sidebar link that leads nowhere | Fix the link. `faber docs check` lists every one. |
| A directory it may not write to | Make the named directory writable. |

### faber preview check

```bash
faber preview check .work/tmp/previews/<name>.html
```

A **preview** is a disposable HTML mockup under `.work/tmp/previews/`: a person or an agent writes it to show a proposal the records do not hold. To read what the records hold, use [`faber ui`](#faber-ui).

The command checks that a preview lives under `.work/tmp/previews/`, carries the disposable banner, names the record it comes from and loads nothing from the network. It refuses when Git does not ignore `.work/`, so a preview never reaches a commit. It prints the `file://` URL to open. The guard needs `/bin/sh` and standard Unix tools, and it never runs the HTML.

### faber work

[`.work/`](../project/workspace.md) is local and Git never carries it. Both commands work on one checkout and accept `--dry-run`.

| Command | Behavior |
|---|---|
| `faber work prepare` | Creates `.work/tmp/` and `.work/refs/`, and puts the `.gitignore` rule back when it is gone. Run it once in a new clone. It refuses to take over files it did not put there. |
| `faber work clean` | Removes `.work/tmp/` and nothing else. References and notes stay. |

## Languages

A project has two languages: one for living documentation and one for specs. `faber init` chooses them from the first source that has a value. Afterwards [`faber config`](#faber-config) shows and changes them.

| Order | Documentation | Specs |
|---|---|---|
| 1 | `--docs-lang` | `--specs-lang` |
| 2 | `--lang` | `--lang` |
| 3 | `FABER_DOCS_LANG` | `FABER_SPECS_LANG` |
| 4 | `FABER_LANG` | `FABER_LANG` |
| 5 | `en` | `en` |

The environment variables only choose defaults for an adoption. They never change a stored language. Templates have English and Brazilian Portuguese headings. For any other language Faber uses the English headings, and JSON reports both `language` and `template_language`.

## Text output

Every report has the same parts, in the same order.

```text
Faber check · /home/you/faber-lab
  PASS  work-gitignored              root .gitignore protects .work/ (structural check outside Git)
  FAIL  ephemeral-artifacts-in-work  ephemeral test/coverage artifacts at repo root: coverage.out
  PASS  specs-no-binaries            no binary files or HTML previews under specs/
  PASS  faber-skills                 all 8 canonical faber-* skills valid
  PASS  specs-contract               found specs/README.md
  PASS  faber-manifest               schema v4 (faber X.Y.Z, 11 managed files verified)
5 passed, 1 failed
Hint: Remove root artifacts before retrying. Use .work/tmp/ for disposable outputs after adoption
```

| Part | Rule |
|---|---|
| Title | `Faber <command> · <subject>`. The subject is the project directory, a spec ID or a decision ID. |
| Context | Only in a plan for `init` or `update`: the harness version the run would install. A plan for `init` adds the two languages it would store. |
| Rows | Indented two spaces, in columns as wide as their widest cell. Details sit under the row they explain, indented four. `L7` means line 7 of that record. |
| Result | One line without indentation, such as `5 passed, 1 failed` or `Dry run. No files written.` |
| Hint | `Hint:` and the next step, with the command in backticks. |

Three actions print only a value, so a script can capture it: `new` prints the ID, `list` prints one record per line and `show` prints the Markdown or, for `config show`, the settings. An error goes to stderr as `Error:`, followed by `Hint:` when Faber knows the next step.

## JSON output

`--json` prints exactly one document on stdout. Help, completion scripts and `docs serve` have no JSON form.

### Errors

```json
{
  "ok": false,
  "error": {
    "code": "usage_error",
    "message": "usage error: supply --expect, --phase and --revision with single-line values",
    "exit_code": 64,
    "hint": "Run `faber plan record --help` for valid arguments and flags"
  }
}
```

`code` is `usage_error` or `operational_error`. `hint` is present when Faber knows the next step. A failed check is not an error: it prints its normal report and exits 1.

### Records

Every record command returns `kind`, `id` and a project-relative `path`. Keep IDs as strings, so `0006` keeps its zeros.

| Action | Document |
|---|---|
| `new` | One object, plus `dry_run`, `language` and `template_language`. |
| `list` | An array of objects in ID order, or `[]`. |
| `show` | One object, plus the Markdown in `content`. |
| `check` | One object, plus `ok` and `record`. Read `record.state` and `record.diagnostics`. |

### Status

`faber status --json` returns an array of `{id, files}`. `faber status <id> --json` returns `id` and `records`, keyed by `research`, `requirements`, `plan` and `review`.

| Field | Content |
|---|---|
| `records.<kind>.state` | One of the [record states](#record-states). Read it before anything else. |
| `records.<kind>.digest` | `sha256:` digest of the file. The `--expect` value for an edit. |
| `records.<kind>.diagnostics` | Issues, each with `line`, `code` and `message`. |
| `records.requirements.criteria` | The acceptance criteria IDs. |
| `records.plan.items` | Each item has `id`, `text`, `line`, `checked` and, for a validation, `criteria`. |
| `records.plan.final_checks` | The checkboxes of the last section. They have no `id`. |
| `records.review.evaluations` | Each has `phase`, `revision`, `verdict`, `open_findings` and `line`. |

**A successful read can return `unrecognized`.** Missing `items` do not mean the work is complete. Read the Markdown and recover the [decision that covers this revision](../workflow/sessions.md#resume-without-guessing).

### Edits

`plan record` and `review reassess` return `path`, `before`, `after`, `appended` and `dry_run`. `before` and `after` are digests. A checkbox edit also returns `updates`, each with `id`, `line` and `checked`.

### Setup reports

`faber check --json` returns `path`, `passed`, `passed_count`, `failed_count` and one entry in `findings` for each of the six [checks](checks.md).

`faber config show --json` returns `docs_lang` and `specs_lang`. `faber config set --json` returns `path`, `dry_run`, `changed`, and the settings before and after in `previous` and `project`.

`init` and `update` return a larger report.

| Field | Content |
|---|---|
| `ok` | Whether the run succeeded. A dry run without conflicts is `ok`. |
| `project` | Only for `init`: the `docs_lang` and `specs_lang` it stores. |
| `dry_run`, `can_apply` | Whether this was a preview, and whether the plan could be applied. |
| `portal` | Whether the manifest records the portal, so that its files are part of the plan. |
| `planned` | Counts, `workspace` paths, the file `changes` and `manifest_updated`. Each change has `path`, `action` and `reason`. An `action` is `created`, `updated`, `removed`, `unchanged` or `conflict`. |
| `blockers` | Reasons the plan cannot run. |
| `applied` | Paths actually written, including progress before an interruption. |
| `verification` | The final check report, or `null` when it did not run. |
| `next_action` | What to do next, when Faber knows. |

### Documentation and workspace

| Command | Fields |
|---|---|
| `docs init` | `ok`, `dry_run`, `files`, `recorded`, `language`, `template_language` and `unlinked`. `files` are the ones created, `recorded` the portal files the manifest now records, and `unlinked` the existing pages the sidebar does not link yet. |
| `docs eject` | `ok`, `dry_run` and `ejected`: the portal files the manifest stops recording. |
| `docs check` | `ok` and `issues`. |
| `preview check` | `ok`, `path` and the `file://` `url` to open. |
| `work prepare` | `path`, `dry_run` and `prepared`: the paths written, or the ones a dry run would write. A run that stops halfway keeps the paths it wrote in `prepared` and adds `failure`. |
| `work clean` | `path`, `exists_before` and `dry_run`. |

### Version

`faber version --json` returns `version`, `go_version`, `schema_version` and `capabilities`, the list of commands this binary supports. A release build adds `commit`. A script can read the list before relying on a command.
