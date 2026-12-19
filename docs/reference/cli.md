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
| [`faber requirements`](#record-commands) · `research` · `plan` · `execution` · `review` | Create, list, read and check each record of a spec. |
| [`faber requirements edit`](#faber-requirements-edit) | Preview or publish changes to a pending draft. |
| [`faber requirements reconcile`](#faber-requirements-reconcile) | Verify a saved proposal and inspect the current draft without writing. |
| [`faber execution record`](#faber-execution-record) | Complete or reopen items, record an observation or correct earlier evidence. |
| [`faber review index`](#faber-review-index) | Refresh the Markdown index after editing a review. |
| [`faber review reassess`](#faber-review-reassess) | Append a new evaluation to a review. |
| [`faber ui`](#faber-ui) | Serve the specs on `127.0.0.1` in an interface that reads them as they are on disk. |
| [`faber adr`](#faber-adr) | Create, list, read and check architecture decisions. |
| [`faber docs`](#faber-docs) | Set up, check and serve the documentation portal. |
| [`faber preview check`](#faber-preview-check) | Check a disposable HTML mockup. |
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

A [spec](../project/specs.md) holds up to five records. Each one has a single word, [shared](../project/specs.md#one-word-per-record) by the skill that writes it, the command that acts on it and the file itself. Decision records take the same four actions.

| Record | Create | List | Read | Check |
|---|---|---|---|---|
| `requirements.md` | `faber requirements new` | `faber requirements list` | `faber requirements show` | `faber requirements check` |
| `research.md` | `faber research new` | `faber research list` | `faber research show` | `faber research check` |
| `plan.md` | `faber plan new` | `faber plan list` | `faber plan show` | `faber plan check` |
| `execution.md` | `faber execution new` | `faber execution list` | `faber execution show` | `faber execution check` |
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

A new slug has 3 to 6 words joined by hyphens, such as `expire-stale-reservations`. Use lowercase ASCII letters and digits, up to 200 characters including the hyphens.

Every other `new` adds a record to a spec that exists. A mistyped slug is an error, never a second spec. When two specs share a slug, use the full ID.

| Command | Needs |
|---|---|
| `faber requirements new` | A spec that has no requirements yet. `faber spec new` already wrote the draft for every other one. Takes `--compact` and `--track`. |
| `faber research new` | A spec. |
| `faber plan new`, `faber review new` | A spec whose requirements are `recognized`. |
| `faber execution new` | A recognized plan and requirements. Creates the initial checklist with all items open. |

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

Keep the first line generated by `new`, such as `<!-- faber:requirements v5 -->`. Requirements and plan use v5. Research, execution and review use v2. An earlier format needs [explicit conversion](../guides/upgrades.md#when-a-release-renames-a-record). Faber ignores examples inside code fences.

- [Goals, non-goals and risks](../project/specs.md#trace-goals-and-risks) are optional in both formats. FRs and NFRs can name goals. Risk responses can cite rules in `Mitigation` and criteria in `Check`.
- Requirements link each criterion to one or more declared FRs or NFRs. Under `- AC-01 (FR-01, NFR-01): Title`, indent the [scenarios, examples and constraints](../project/specs.md#write-an-acceptance-criterion) by two spaces. Include at least one scenario or constraint. An outline and all its example rows share one AC ID, which validations and review results use. The `Decision` header reports the owner's decision. A structural check grants no authorization.
- The [choice declarations](../project/specs.md#trace-a-choice) live in requirements section 10 or compact section 4. Plan section 2 can hold technical decisions. Only the plan can answer an explicit delegation to it. Use exact Markdown anchors for questions and decisions. Keep approval in the header separate.
- Research registers `- REF-01: ...` in section 2. Requirements and plans can cite `[REF-01](research.md)`.
- A milestone such as `### M01: Release a seat` has three groups. Keep the prefix in `#### M01 Tasks`, `#### M01 Validations` and `#### M01 Closure criteria`. Write a short title after each item ID. Indent any additional instructions. The final section groups `- FINAL01: ...` and subsequent checks by phase under level-three headings.
- Each execution group has a checklist generated from these titles and links. Each result has a heading such as `#### EV-001`. An `Archived` entry records a historical mark whose individual result was unavailable. New runs cannot use the reserved `archive` phase.
- A [review](../workflow/review.md#record-a-verdict) starts with `## EVAL-001`. Each evaluation carries its own date, phase, revision, verdict and five sections. Section 3 gives one result per AC. Section 4 holds new findings under level-four headings such as `#### REV-001: Boundary error [MAJOR]` and one decision per previously open finding.
- To cite proof for a result or decision, link to a recorded event such as `[EV-003](execution.md#ev-003)` or a previous complete evaluation such as `[EVAL-001](#eval-001)`. Explain why it applies in the same paragraph. A link alone, even with punctuation, leaves a result pending. An archived mark or an event dated after the evaluation cannot serve as its proof.

### faber status

```bash
faber status                              # every spec and its files
faber status expire-stale-reservations    # one spec in detail
faber status expire-stale-reservations --summary --json
```

For one spec, `status` prints each record's state and digest, diagnostics, review evaluations and open plan items. A successful read can show invalid records. Run the individual [record checks](#record-commands) when the exit code matters.

For a guarded requirements edit, run `faber version --json` first. Check for both `requirements edit` and `requirements reconcile` in the capability list before inspecting the project. If either entry is missing, stop. An older binary might print the parent command's help for an unavailable action. With both entries present, use `faber status <id>` for discovery. Some installations with both commands lack `--summary`.

With one spec, `--summary --json` returns its ID and the state, path, digest and diagnostics of each record under `records`. Read `open_items` for pending IDs. An empty array means all items are marked. A null value means progress is unavailable. `latest_complete` and `pending` identify separate review rounds. Both can be present. Use the full JSON for evidence, finding decisions and criterion results.

For valid requirements, `uncovered_rules` lists any FR or NFR without an explicit AC link, by ID and source line. Look at the top level of the summary, `records.requirements.uncovered_rules` in full status or `record.uncovered_rules` in `requirements check --json`. Check the record state first. Invalid records omit this list, as do records without gaps. The notice does not fail the check. Read the criterion and its tests to judge actual coverage.

For a recognized requirements record, `faber status <id> --json` includes `records.requirements.scope` when there are declarations. Each item has its ID, kind, line, text and ordered responses. Each response has its own kind, line, text and targets. `scope_links` groups relationships by ID, including reverse references. A link carries the line where it was written. A valid plan can add a technical decision to those references. The UI returns empty collections when there are no links or declarations. A risk has no completion count.

The lines beside open items point to declarations in `plan.md`. Their marks come from `execution.md`. With no execution record, every item starts open. An existing execution record that fails its check makes progress unknown. In that case `status` omits the item lists even if the plan itself is recognized.

Use the digest of the file you are editing as `--expect`. Use the execution digest for `execution record` and the review digest for `review index` or `review reassess`.

Writers hold the project lock and recheck the records after staging each edit. A changed dependency or target stops publication. An editor that ignores the lock can still replace a file between the final check and rename. Avoid simultaneous manual saves while recording results. If a review already cites the next event ID, fix that reference before recording. A new event must never turn an unrelated earlier claim into a verified result.

### faber requirements edit

Use this optional command to change items in a **pending draft**. Direct Markdown editing remains the default.

Confirm the project, draft and scope before writing. If the owner requests one goal, add only that goal, even if the draft remains incomplete. Ask when the destination is unclear. Creating a new spec with `faber spec new` or adding a missing draft with `faber requirements new` requires separate authority.

Check `faber version --json` for `requirements edit` and `requirements reconcile` before starting this workflow. Read `requirements show <spec> --index --json` for the dated ID, path, state, digest, eligibility and item summaries. Use `--item FR-01` instead of `--index` for a full block, lines, outgoing and incoming links. Use `--item` only for IDs in the requirements index. For a `Cites` link, read the REF entry in `faber research show <spec>`. Check `complete` and `protected_by` on the requirement. An unavailable relationship is unknown. An empty list means none were found.

The writer requires an adopted project, the dated ID, a UTF-8 v5 draft without NUL bytes, a single `PENDING` decision and no plan, execution or review. Finish numbered placeholders by hand. Decisions, amendments and unresolved questions can protect an item. Deferring a question keeps its protection in place.

The replacement must retain the owner, group and ordinary mode bits. Special mode bits, extended access lists, Linux file capabilities or an inability to verify access permissions prevent replacement. A preview can catch existing restrictions. The writer also checks the actual temporary file before publication.

Supply one UTF-8 JSON array through `--input -`, up to 1 MiB, 128 operations and three container levels. The original draft, JSON receipt and recovery report each have a 4 MiB limit. Before accepting a preview or publishing a change, the editor checks that recovery fits both the original draft and the reviewed result. Two small edits far apart can produce a large difference if the draft stays unchanged. A later edit by another writer can still enlarge the report. `--json` controls the response.

| Operation | Fields beyond `op` |
|---|---|
| `add` | `kind` and `text` for G, NG, FR or NFR. FR and NFR can give `goals`. For AC use `kind`, `title`, `covers` and a Markdown `body`. An optional `as` gives an addition a [temporary name](../project/specs.md#add-linked-items) like `expiry`. Link to it with `@expiry`. |
| `replace-text` | `id`, `old` and `new`. Match one literal in ordinary prose on one line. Identifiers, code and links are protected. |
| `replace-cell` | AC `id`, `outline` title, `column`, `old` and `new`. For a named row include `where` with one other column and its exact value. Omit it only when the author chose a unique whole value in the target column. |

For instance, change only the noon answer. The same answer at 11:59 stays intact.

```json
[{"op":"replace-cell","id":"AC-01","outline":"Pay at the boundary",
  "where":{"time":"12:00"},"column":"result","old":"accepted","new":"rejected"}]
```

**Preview one goal.** Use a fresh private directory under `.work/tmp/` in the selected project. Save the output of `faber requirements show <dated-id>` as `base.md`. Use the digest from the index as `<base>`. Keep this array as `request.json`.

```json
[{"op":"add","kind":"G","text":"Keep the deadline visible."}]
```

Send the file on standard input to `faber requirements edit <dated-id> --input - --expect <base> --dry-run --json`. Save the complete response as `preview.json`. Compare every proposed operation, target, link and value with the original request. Stop on any extra, missing or substituted effect. Preview reserves nothing.

**Publish once.** With authority, use the identical input and project for `faber requirements edit <dated-id> --input - --expect <base> --expect-after <reviewed> --json`. Use the preview's `after` digest as `<reviewed>`. Capture the writer's exit status separately and retain its response as `receipt.json` if available.

Both edit modes report `id`, `kind`, `path`, `before`, `after`, `dry_run`, `state`, `aliases` and ordered `changes`. Each change identifies its input index, operation, family, ID, links, location and exact replacement. A cell also returns the outline, selector and row.

In each change, `offset` counts bytes from zero in the original Markdown. The fields `line`, `end_line` and `edit_line` count lines from one in the result of the entire batch. For example, adding a goal before a table moves an edit on line 32 to line 33 if the goal adds one line.

Input errors exit 64. File and operational failures exit 1. Inspect `error.reason`, `hint` and any operation index, field, ID or line. A lost reply can follow a successful write. [Reconcile the current draft](../guides/troubleshooting.md#did-a-draft-edit-reach-the-file) before proposing anything else.

### faber requirements reconcile

Wait for the writer to exit. In the same project, verify the saved edit with one read-only command. Here the four files from the [edit workflow](#faber-requirements-edit) are in `.work/tmp/expiry`.

```text
faber requirements reconcile 2026-12/13-expire-stale-reservations --from .work/tmp/expiry --json
```

Use a project-relative directory. Faber rejects symlinks. The input limit is 1 MiB for `request.json` and 4 MiB each for `base.md`, `preview.json` and the optional `receipt.json`. The report limit is 4 MiB. Keep these files private until verification ends.

Faber reconstructs the proposal from the base and request in memory. The saved preview must match every field, including the spec ID, both digests, change order and example selectors. An invalid preview stops inspection. If research links no longer resolve, preserve the files for review.

| Report | Meaning |
|---|---|
| `receipt` | `matches` if the reply agrees with the preview except for `dry_run`. An absent or zero-byte file gives `missing`. A nonempty damaged or contradictory reply gives `mismatch`. |
| `evidence_limit` | Explains why the current draft cannot establish writer status, authorship or whether the original write was partial. |
| `matches_base` and `matches_reviewed_result` | Compare the complete current file with the original and proposed bytes. |
| `effects` | In request order, compare the full declaration and outgoing links at each reviewed ID. Each status is `matches`, `different`, `missing_from_index` or `unknown`. Inspect missing IDs for moves and unknown results for structural issues. |
| `difference` | When the file differs from the proposal, the first differing line and the reviewed and current text through the last difference. This includes unrelated edits. |
| `check_ok`, `state` and `diagnostics` | The structural check of the same revision as the effects. A fresh draft can still be `partial` after the goal was saved. |

Exit 0 and `ok: true` require a matching receipt, exact reviewed bytes and a passing structural check. Exit 1 can accompany a complete observation with `ok: false` or an operational error. Invalid input exits 64. An error without effects leaves the outcome unresolved. Even matching files alone cannot establish who wrote them or whether the original writer finished. [Handle interrupted edits](../guides/troubleshooting.md#did-a-draft-edit-reach-the-file) without repeating a write.

### faber execution record

After `faber execution new <id>`, record one action under a milestone or the final checks. The edit writes only `execution.md`. Its history and checklist must agree, and the plan and requirements must still match their original digests. [See it in the tutorial](../guides/record-evidence.md#record-the-result).

| Flag | Required | Value |
|---|---|---|
| `--done <ids>` | Choose one action | Distinct open IDs from one milestone or the final checks, separated by commas. To mark a closure criterion, complete every task and validation in that milestone first or in this same edit. |
| `--reopen <ids>` | Choose one action | Checked IDs to reopen. Include all marked closure criteria if a task or validation reopens. |
| `--observe <group,...>` | Choose one action | Observe a milestone, several milestones (`M01,M02`) or `FINAL` without changing marks. A shared observation appears once under the first milestone and names every milestone it covers. |
| `--correct <event>` | Choose one action | Add a correction to an earlier event such as `EV-001`. The original and the marks remain intact. |
| `--finding <ids>` | No | Comma-separated, distinct finding IDs declared in `review.md` that motivated this event. The reviewer decides whether the repair resolves them. |
| `--evidence <text>` | Yes | The command and result, reason or observation. Multiple lines and paragraph breaks are allowed. Faber never runs this text. |
| `--expect <digest>` | Yes | The execution digest from `faber status`. |
| `--phase <name>` | Yes | Where the verification ran, such as `local` or `ci`. |
| `--revision <text>` | Yes | What was verified: a commit, or `working-diff` for uncommitted work. |
| `--dry-run` | No | Show the edit without writing. |

`record` keeps every word of the phase, the revision and the evidence. Quotes and names like `FUZZ_TIME` remain readable in the Markdown source. The writer escapes markup so the text cannot become a link, a tag or a second item. A middle dot (`·`) separates the metadata fields, so one inside a phase or revision is written as `&#183;`. Rendered Markdown and [`faber ui`](#faber-ui) show the characters that were typed.

Record final checks separately, for example with `--done FINAL01` after integrated verification. Reopening a milestone leaves the final checks untouched. Reopen any affected final checks in their own edit.

Run `faber execution check <id>` to check the descriptions, baselines, event order, item transitions and marks. The file groups evidence by milestone. [Status JSON](#status) returns events in `EV-` order across all groups, even when a later event appears earlier in the file.

### faber review index

Run `faber review index <id> --expect <digest>` after hand-editing the current evaluation. Use the new digest from `faber status <id>`. With `--dry-run` the command prints the proposed index. Only the delimited header changes. It shows the last complete and pending evaluations and a table in reverse order. A long revision is abbreviated there. Read the full identity in the evaluation.

`faber review check <id>` reports a stale index without changing the file. The commands that create the first and subsequent drafts refresh the index automatically.

### faber review reassess

Requires a recognized review. Appends a new evaluation with the verdict `PENDING`, the criteria to trace and every finding still open. Earlier evaluation bodies stay intact. Complete the draft, refresh the [index](#faber-review-index) with the current digest and run `faber review check <id>`. [See it in use](../workflow/review.md#close-the-loop).

While the draft is incomplete, its proposed results and decisions remain in the Markdown. The last complete verdict still applies to its own revision. Only a completed evaluation with a `RESOLVED` decision closes a prior finding.

| Flag | Required | Value |
|---|---|---|
| `--expect <digest>` | Yes | The review digest from `faber status`. |
| `--phase <name>` | Yes | The phase under review. |
| `--revision <text>` | Yes | The revision under review. The phase and revision pair must be new. |
| `--dry-run` | No | Show the edit without writing. |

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
| `/specs/<YYYY-MM>/<DD-slug>` | **Overview** shows purpose, criteria, milestones, final checks, records, evaluations and recent evidence. A spec with no recognized record opens in **Read**. |
| `…/read/<record>` | **Read** opens `requirements`, `research`, `plan`, `execution` or `review`. Use `?line=42&source=true` to read the Markdown at line 42. |
| `…/plan` | **Plan** shows a milestone (`?m=M02`), the final checks (`?m=final`) or an item with its history (`?item=M02.VAL02`). Use `?filter=open` for unchecked items or `?filter=reopened` for items ever reopened, including those completed again. |
| `…/trace` | **Trace** follows a criterion (`?ac=AC-02`) through validations, events and review results. `?filter=failing` includes every criterion without a `PASS` in the latest complete evaluation, even those still awaiting review. |
| `…/evidence` | **Evidence** lists events in ID order. Filter by phase and action (`?phase=local&action=Reopened`) or link to an event (`?entry=EV-001`). The ID stays stable when earlier milestones gain evidence. |
| `…/review` | **Review** shows results, open findings and resolutions for one evaluation. Use `?rv=EVAL-002&finding=REV-007` to select a finding in that round. By default it opens the latest complete evaluation, or the draft if none is complete. |
| `/licenses.txt` | License notices for the packages and icons in the interface. |

**Sources** lists each record's path and state. For a file that exists it also shows the digest, line count and diagnostics. A locked view identifies the record it needs. See [Troubleshooting](../guides/troubleshooting.md#spec-interface) for missing progress or a view that stays locked.

#### Spec table filters

Combine filters, for example `/?q=orders&month=2026-12&plan=in-progress&review=changes`. The table filters and sorts before pagination. The Faber logo returns to the same list.

| Query | Accepted values |
|---|---|
| `q`, `month` | Every word in `q` must occur in the title or ID, ignoring case and accents. `month` is the `YYYY-MM` of the spec ID. |
| `plan` | `none`, `unavailable`, `not-started`, `in-progress` or `complete`. The count includes tasks, validations and closure criteria across milestones. Final checks have a separate count. |
| `review` | `approved`, `not-approved`, `changes`, `blocked`, `pending` or `unreviewed`. The last complete verdict and a pending evaluation can both match the same spec. `not-approved` includes specs without a review. |
| `sort`, `dir` | `title`, `date`, `milestones`, `progress` or `review`. Direction is `asc` or `desc`. Dates default to descending, other columns to ascending. |
| `page`, `size` | Pages start at 1. Show 10 (default), 25 or 50 rows. |

#### Reading records

The labels follow the [specs language](#languages). In **Read**, Faber resolves supported references to records and declarations within the current spec. Other links, images and HTML in Markdown stay inert. Comments such as the format marker appear only in **Source**.

If the record contains invalid UTF-8, **Read** warns you and displays each invalid byte as `�`. The digest covers the original bytes. Use `faber <record> show <id>` without `--json` to capture those bytes.

Selecting an example temporarily fills its outline in the current view. The address, source line and review result stay unchanged. **Show template** or a new requirements revision clears the example.

In **Read**, the **Sections** list follows the current heading or subheading in both **Rendered** and **Source**. Selecting a heading puts its line in the address. Scrolling updates the highlight and leaves the address and browser history unchanged.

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
| `faber adr show <id-or-slug>` | Prints the Markdown. Four digits always select an ID. |
| `faber adr check <id-or-slug>` | Compares title, ID, date and status with the catalog and verifies the four sections. |

### faber docs

| Command | Behavior |
|---|---|
| `faber docs init` | Add a [Docsify portal](../project/documentation.md) under `docs/` in [two parts](../project/documentation.md#know-which-part-is-yours). Faber creates missing starter files for your team, including `docs/index.html`, the sidebar, the home page and an empty decision catalog. It records the assets under `docs/assets/faber/` in `.faber.json` and lists existing pages the sidebar does not link yet. Accepts `--dry-run`. |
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

The command requires a protected `.work/` and a nonempty `.html` or `.htm` file under `.work/tmp/previews/`. The CLI parses the HTML in Go. Name the existing project-relative Markdown record in the text of a `<header data-faber-preview="non-authoritative">`. Keep scripts and styles inline. Refer to images by relative paths inside the preview tree. The check rejects missing files, symlinks, remote resources, module scripts and common network calls. It never executes page code and cannot predict dynamic requests. Open the printed `file://` URL to verify the mockup works offline.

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
| Context | Only in a plan for `init` or `update`: the harness version the run would install. A plan for `init` adds the two languages it would store. |
| Rows | Indented two spaces, in columns as wide as their widest cell. Details sit under the row they explain, indented four. `L7` means line 7 of that record. |
| Result | One line without indentation, such as `5 passed, 1 failed` or `Dry run. No files written.` |
| Hint | `Hint:` and the next step, with the command in backticks. |

On success, `new` prints the ID, `list` prints one record per line and `show` prints the Markdown or, for `config show`, the settings. With `--dry-run`, `new` prints a report showing the proposed path. An error goes to stderr as `Error:`, followed by `Hint:` when Faber knows the next step.

## JSON output

`--json` prints one document on stdout, including for errors. Help is text. The commands `ui`, `docs serve` and `completion` reject `--json` with exit code 64.

### Errors

```json
{
  "ok": false,
  "error": {
    "code": "usage_error",
    "message": "usage error: supply --expect, --phase and --revision with single-line values",
    "exit_code": 64,
    "hint": "Run `faber execution record --help` for valid arguments and flags"
  }
}
```

`code` is `usage_error` or `operational_error`. `hint` is present when Faber knows the next step. A failed check is not an error: it prints its normal report and exits 1.

### Records

The four actions below return `kind`, `id` and a project-relative `path` for each record. ADRs also include `title`, `status` and `date` when present. Keep IDs as strings, so `0006` keeps its zeros. See [edits](#edits) for the other actions.

| Action | Document |
|---|---|
| `new` | One object, plus `dry_run`, `language` and `template_language`. Compact requirements include `compact: true`. The record created by `spec new` has `kind` set to `requirements`. |
| `list` | An array of objects in ID order, or `[]`. |
| `show` | One object, plus the Markdown in `content`. |
| `check` | One object, plus `ok` and `record`. Read `record.state` and `record.diagnostics`. |

### Status

`faber status --json` returns an array of `{id, files}` in ID order. `faber status <id> --json` returns `id` and `records`, keyed by `research`, `requirements`, `plan`, `execution` and `review`. Every record has a project-relative `path` and a `state`. Empty optional fields can be absent.

| Field | Content |
|---|---|
| `records.<kind>.state` | One of the [record states](#record-states). Read it before anything else. |
| `records.<kind>.digest` | `sha256:` digest of the file. The `--expect` value for an edit. |
| `records.<kind>.diagnostics` | Issues, each with `line`, `code` and `message`. |
| `records.research.references` | Registered source IDs such as `REF-01`. |
| `records.requirements.criteria` | The acceptance criteria IDs. `coverage` maps each to its requirements. `decision` preserves the header as written. |
| `records.requirements.declarations` | Each AC has an `id`, title in `text`, source `line`, `requirements`, `constraints`, `scenarios` and `notes`. Each scenario holds `steps` with the written keyword and inherited phase. An outline also has `examples` with ordered columns and rows. |
| `records.requirements.choices` and `records.plan.choices` | Each entry carries `id`, `title`, `line`, first body boundary `body`, exclusive `end` (zero at EOF), `fields` and directed `links` with a relation, target ID and line. Questions have state `open`, `delegated`, `deferred`, `answered` or `historical`. Decisions are `recorded` or `superseded`. Amendments are `pending`, `confirmed` or `unknown`. `effective` names a disposition or successor and `condition` preserves the reason to return to a deferral. |
| `records.plan.items` | Each item has `id`, `text`, `line`, `checked` and, for a validation, `criteria`. |
| `records.plan.final_checks` | Checks with an `id`, declared `phase`, `text`, `line` and joined `checked` state. |
| `records.execution.events` | Events in ID order with `id`, `group`, `line`, `action`, affected `ids`, `date`, `phase`, `revision`, evidence in `text` and applicable `findings` or `corrects`. Shared observations and their corrections also include `milestones`. |
| `records.review.evaluations` | Each has an `id`, `date`, `phase`, `revision`, `verdict`, `complete`, `open_findings` and `line`. Completed rounds include `results` and any `decisions`. When present, `sources` maps each criterion or finding ID to its cited events and evaluations. |
| `records.review.findings` | Findings in declaration order with each ID, title in `text`, severity and source location. Consult the evaluation's `open_findings` for its outcome at that revision. |

Text status lists outstanding questions, deferrals and confirmations by ID and line. It distinguishes uncertain historical outcomes. Always check the record state and diagnostics before interpreting an absent collection. An invalid record contributes no choice conclusions. A broken plan leaves the independent requirements check intact.

**A successful read can return `unrecognized`.** To report progress, require a recognized plan and an execution that is either absent or recognized. A broken execution suppresses `items`, `final_checks` and `events`. To report a verdict, check `complete` and the revision of the evaluation. Recover the [decision that covers this revision](../workflow/sessions.md#resume-without-guessing) before acting.

### Edits

`execution record`, `review index` and `review reassess` return `path`, `before`, `after`, `appended` and `dry_run`. `before` and `after` are digests. Review edits also return the generated `index`. A checkbox edit also returns `updates`, each with `id`, `line` and `checked`.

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
| `docs eject` | `ok`, `dry_run` and `ejected`: the portal files the manifest stops recording. |
| `docs check` | `ok` and `issues`. |
| `preview check` | `ok`, `path` and the `file://` `url` to open. |
| `work prepare` | `path`, `dry_run` and `prepared`: the paths written, or the ones a dry run would write. A run that stops halfway keeps the paths it wrote in `prepared` and adds `failure`. |
| `work clean` | `path`, `exists_before` and `dry_run`. |

### Version

`faber version --json` returns `version`, `go_version`, `schema_version` and `capabilities`. Builds stamped with a commit also return `commit`. The list of capabilities names registered commands except help and completion. It includes `ui` even in a [build without the interface](../guides/troubleshooting.md#spec-interface).
