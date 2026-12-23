# CLI reference

```text
faber <resource> <action> [id-or-slug] [flags]
```

Every command prints its own help with `--help`. Jump to the [command list](#commands), [record states](#record-states), [reviewed edits](#reviewed-edits), [spec interface](#faber-ui) or [JSON output](#json-output).

## Conventions

| Topic | Rule |
|---|---|
| Project | Commands work on the nearest directory, from the current one upwards, that holds `.faber.json`. `-C <dir>` (or `--dir`) names another project. `faber init` adopts exactly the directory it is given. |
| Output | [Text](#text-output) by default. Commands with [JSON output](#json-output) accept `--json` before or after the command. |
| Dry run | Every command that writes accepts `--dry-run` and then writes nothing. |
| Writes | Cooperating writers serialize on the project lock. After half a second of waiting, the command refuses the write. A dry run holds no reservation. Check the previous attempt before taking further action. |
| Specs | `<id-or-slug>` accepts a dated ID or a unique slug. Use a full dated `<id>` such as `2026-12/13-expire-stale-reservations` for guarded record edits and reconciliation. |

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
| [`faber requirements`](#record-commands) · `research` · `plan` · `execution` · `review` | Create, list, read and check each record of a spec. |
| [`faber approve`](#faber-approve) | Record the next decision that waits, on the requirements or on the plan. |
| [`faber requirements edit`](#faber-requirements-edit) | Draft scope and traceability, or [amend an approved rule](#approvals-and-amendments). |
| [`faber research edit`](#faber-research-edit) · [`faber plan edit`](#faber-plan-edit) | Edit sources, design and milestones. |
| [`faber requirements reconcile`](#faber-requirements-reconcile) and the other [reconciliation commands](#reviewed-edits) | Inspect the proposed effects, current files and writer receipt without writing. |
| [`faber execution record`](#faber-execution-record) | Append one entry of evidence and compute the progress again. |
| [`faber review edit`](#faber-review-edit) | Prepare or complete the last pending evaluation. |
| [`faber review index`](#faber-review-index) | Refresh the Markdown index after directly editing a review. |
| [`faber review reassess`](#faber-review-reassess) | Append a new evaluation to a review. |
| [`faber ui`](#faber-ui) | Serve the specs on `127.0.0.1` in an interface that reads them as they are on disk. |
| [`faber adr`](#faber-adr) | Manage decisions, their catalog and relationships. |
| [`faber docs`](#faber-docs) | Set up, check and serve the portal or edit a sidebar link. |
| [`faber preview prepare`](#faber-preview-prepare) · [`faber preview check`](#faber-preview-check) | Prepare or check a disposable HTML mockup. |
| [`faber challenge handoff`](#faber-challenge-handoff) | Return a summary to the owning author without editing a record. |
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
| `new` | `<id-or-slug>` | Adds a record to an existing spec and prints its ID. Never replaces a file. Accepts `--dry-run`. [`faber adr new`](#faber-adr) uses a separate catalog. |
| `list` | none | Prints the IDs that have this record, in order. |
| `show` | `<id-or-slug>` | Prints the Markdown as stored. [Focused reads](#focused-reads) inspect one subject or list available fields. |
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

Each record's `new` command adds it to an existing spec. A mistyped slug is an error. When two specs share a slug, use the full ID.

| Command | Needs |
|---|---|
| `faber requirements new` | A spec that has no requirements, plan, execution or review yet. Restore missing requirements from the original revision if later records exist. `faber spec new` already wrote the draft for every other one. Takes `--compact` and `--track`. |
| `faber research new` | An existing spec before its first review. A pending review blocks both creation and editing. |
| `faber plan new` | Recognized requirements and [scope approval](#approvals-and-amendments) for those exact bytes, before execution or review. Any research record must be recognized or partial. |
| `faber review new` | Recognized requirements. Creating the first pending round closes scope and design changes, approval and research edits, even when the requirements are pending. |
| `faber execution new` | Recognized, [approved requirements and plan](#approvals-and-amendments) for the same scope. Creates the open checklist and immediately pins both inputs. |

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

Keep the first line generated by `new`, such as `<!-- faber:requirements v7 en -->`. It names the record, the format and the language. A plan and an execution use v8 and every other record v7. Older records need [explicit conversion](../guides/upgrades.md#convert-a-record). Neither a read nor `faber update` converts them. Examples inside code fences are inert.

- [Goals, non-goals and risks](../project/specs.md#trace-goals-and-risks) are optional in both formats. FRs and NFRs can name goals. Risk responses can cite rules in `Mitigation` and criteria in `Check`.
- Requirements link each criterion to one or more declared FRs or NFRs. Under `- AC-01 (FR-01, NFR-01): Title`, indent the [scenarios, examples and constraints](../project/specs.md#write-an-acceptance-criterion) by two spaces. Include at least one scenario or constraint. An outline and all its example rows share one AC ID, which validations and review results use. The [`Status` field](../project/specs.md#the-fields-under-each-title) reports the owner's decision. A structural check grants no authorization.
- [Impacts](../project/specs.md#trace-an-expected-impact) belong in full section 8 or compact section 4 before risks or choice groups. Use `- IMP-01 (FR-01): **Docs** — Explain expiry.` with optional source rules and area, or one `- No impacts:` line with a substantive reason. A TASK may address several impacts. Only VAL links to criteria.
- [Choice declarations](../project/specs.md#trace-a-choice) live in requirements section 10 or compact section 4. Plan section 2 can hold technical decisions. Only the plan can answer an explicit delegation to it. Keep exact question and decision anchors.
- A reservation such as `- Retired: IMP-03` in the preamble keeps a removed ID unavailable. It cannot satisfy a link. Preserve retired IDs and never renumber surviving entries.
- Research registers each source in section 2. Replace the `- REF-01: ...` placeholder with its source details. Cite it as `[REF-01](research.md)`.
- [Plan sections 2 and 3](../project/specs.md#the-design-in-a-plan) take a list of boundaries, the branch and a list of open risks. Write `- **Name** — Role` for a boundary and one risk per item. `- **Branch**` comes first in its section.
- A milestone such as `### M01: Release a seat` can open with `- **Delivers**` and one line of text. Then it has three groups. Keep the prefix in `#### M01 Tasks`, `#### M01 Validations` and `#### M01 Closure criteria`. Write a short title after each item ID. Indent any additional instructions. The final section groups `- FINAL01: ...` and subsequent checks by phase under level-three headings.
- [Section 1 of an execution](../project/specs.md#read-a-milestone) is computed: a table of progress, the limits that stand and a checklist whose items link to the entry they stand on. Section 2 holds the entries, each under a heading such as `### EV-001` with a title in bold and one line per result. An `Archived` line records a historical mark whose individual result was unavailable. No command writes one.
- A [review](../workflow/review.md#record-a-verdict) starts with `## EVAL-001`. Each evaluation carries its own date, phase, revision, verdict and five sections. Section 3 gives one result per AC. Section 4 holds new findings under level-four headings such as `#### REV-001: Boundary error [MAJOR]` and one decision per previously open finding.
- To cite proof for a result or decision, link to a recorded entry such as `[EV-003](execution.md#ev-003)` or a previous complete evaluation such as `[EVAL-001](#eval-001)`. Explain why it applies in the same paragraph. A link alone, even with punctuation, leaves a result pending. An archived mark or an entry dated after the evaluation cannot serve as its proof.

### faber status

```bash
faber status                              # every spec and its files
faber status expire-stale-reservations    # one spec in detail
faber status expire-stale-reservations --summary --json
```

For one spec, `status` prints each record's state and digest, diagnostics, review evaluations and open plan items. A successful read can show invalid records. Run the individual [record checks](#record-commands) when the exit code matters.

Before a guarded edit, verify [installed support](#version). Use `status` to locate the spec, then [inspect the target](#focused-reads). A successful status read alone cannot establish eligibility or approval.

With one spec, `--summary --json` returns its ID and the state, path, digest and diagnostics of each record under `records`. Read `open_items` for pending IDs. An empty array means all items are marked. A null value means progress is unavailable. `latest_complete` and `pending` identify separate review rounds. Both can be present. Use the full JSON for evidence, finding decisions and criterion results.

For valid requirements, `uncovered_rules` lists any FR or NFR without an explicit AC link, by ID and source line. Look at the top level of the summary, `records.requirements.uncovered_rules` in full status or `record.uncovered_rules` in `requirements check --json`. Check the record state first. Invalid records omit this list, as do records without gaps. The notice does not fail the check. Read the criterion and its tests to judge actual coverage.

For a recognized requirements record, `faber status <id> --json` includes `records.requirements.scope` when there are declarations. Each item has its ID, kind, line, text and ordered responses. Each response has its own kind, line, text and targets. `scope_links` groups relationships by ID, including reverse references. A link carries the line where it was written. A valid plan can add a technical decision to those references. The UI returns empty collections when there are no links or declarations. A risk has no completion count.

The lines beside open items point to declarations in `plan.md`. Their marks come from `execution.md`. With no execution record, every item starts open. An existing execution record that fails its check makes progress unknown. In that case `status` omits the item lists even if the plan itself is recognized.

Use the digest of the file you are editing as `--expect`. Use the execution digest for `execution record` and the review digest for `review index` or `review reassess`.

Writers hold the project lock and recheck the records after staging each edit. A changed dependency or target stops publication. An editor that ignores the lock can still replace a file between the final check and rename. Avoid simultaneous manual saves while recording results. If a review already cites the next entry ID, fix that reference before recording. A new entry must never turn an unrelated earlier claim into a verified result.

### Focused reads

Check [installed support](#version) first. For a specific question, choose one of these selectors and add `--json`. Use plain `show` to read the complete Markdown. Choose one selector unless a combination is shown.

| Command | Selectors |
|---|---|
| `faber requirements show <id>` | `--index` lists declarations and section names. `--item FR-01` returns a block, source lines, links and protection. Use `--section scope` in a compact draft or `--section problem` in a full draft to read `section.value`. |
| `faber research show <id>` | `--index`, `--item REF-01` or `--section comparison`. Read `item.text`, `item.block`, incoming citations and outgoing links. |
| `faber plan show <id>` | `--index`, `--item M01.VAL01` or `--section strategy`. Check the parent, links and exact text. |
| `faber review show <id>` | `--index`, `--round EVAL-001` or `--round EVAL-001 --item AC-01`. Also accepts a field name or finding ID within the round. |
| `faber adr show 0001` | `--index` includes fields, path, catalog, row and `matches_catalog`. |

Read a known item, section or round directly. Use the index for discovery. Before editing, confirm that the index, target and linked items in the same record share a digest.

- A narrative selector returns the editable prose directly under a heading. A comparison stored under subheadings can have an empty `item.text`. Read the complete record before concluding that content is missing.
- An unknown requirements section reports the available narrative fields. A duplicate challenge group makes the index and section lookup ambiguous. Invalid requirements may still expose diagnostic items. Treat missing relationships and section names as unknown. An empty `no-impacts` at line 0 means no reason was recorded.
- A review lookup requires a recognized or partial review. Missing or invalid records return exit 1. Inspect the original Markdown and run `review check` for diagnostics. `pending` holds proposals, `recorded` holds the selected completed round and `latest_complete` reports the last completed evaluation. The separate `review index` command writes the Markdown index.
- An unlisted ADR can be read by ID. Check `listed` before interpreting `matches_catalog`. A listed ADR can disagree with its row.

Confirm the path, digest, state, diagnostics and any eligibility reasons. Check `complete` and `protected_by` where present. A draft marked ineligible for ordinary edits may still support an [amendment or an approval](#approvals-and-amendments). An unavailable relationship is unknown. A read grants no authority to edit or create.

### Reviewed edits

Use the same protocol for these command pairs. Replace placeholders with single arguments. The destination is a project-relative path. `-C <dir>` selects the adopted project.

| Role | Prepare and publish | Inspect the outcome |
|---|---|---|
| `requirements` | [`faber requirements edit <id>`](#faber-requirements-edit) | `faber requirements reconcile <id>` |
| `research` | [`faber research edit <id>`](#faber-research-edit) | `faber research reconcile <id>` |
| `plan` | [`faber plan edit <id>`](#faber-plan-edit) | `faber plan reconcile <id>` |
| `review` | [`faber review edit <id>`](#faber-review-edit) | `faber review reconcile <id>` |
| `docs` | [`faber adr edit 0001`](#faber-adr) | `faber adr reconcile 0001` |
| `docs` | [`faber docs edit docs/_sidebar.md`](#faber-docs) | `faber docs reconcile docs/_sidebar.md` |
| `preview` | [`faber preview prepare <path>`](#faber-preview-prepare) | `faber preview reconcile <path>` |

**Fix the scope first.** From the owner's instruction, specify an `origin` without private details, `role`, `destination`, nonempty `required` grants, optional `permitted` grants and explicit `exclude` list. Exclude operations, targets, IDs or paths. Exclusions apply to addressed selectors too, including the review round, milestone parent and move anchor. Supply each scalar flag once. Use `[]` for no exclusions. Editing an existing record gives no permission to create another.

Each grant covers one effect. Name `op` and `target`, plus `path` for another file, `selector` for nested keys and `links` for the exact ordered changes. A link has `relation` and `id`. Use separate grants for generated effects such as `retire`, `invalidate` or `index`. Leave those effects out of the operation array. When `version --json` lists `"exact":"new"`, the grant must carry the authorized replacement in `exact`. For example, `{"op":"replace-text","target":"IMP-02","exact":"Print the room name."}` authorizes only those words in `new`. Keep the wording independent of the edit. Use the owner's instruction, the confirmed amendment or a wording decision made under delegated authority.

Faber compares the decoded UTF-8 bytes before returning or saving a proposal and again before publication. A missing value, a changed space or different punctuation rejects the entire batch. JSON escapes for the same character are equivalent. Check the original request separately. The CLI cannot detect the same transcription error in both inputs.

This scope allows one new goal. Pass it as the single `--scope` argument.

```json
{"origin":"Issue 47","role":"requirements","destination":"specs/2026-12/13-expire-stale-reservations/requirements.md","required":[{"op":"add","target":"G"}],"exclude":["create"]}
```

Supply a separate nonempty JSON array on stdin, even for one operation.

```json
[{"op":"add","kind":"G","text":"Keep the deadline visible."}]
```

**Inspect one proposal.** Use `--dry-run` to write nothing. Where authorized, use `--save .work/tmp/expiry/proposal.json` in place of `--dry-run` to save privately in a fresh directory in a prepared workspace. Review edits require stdin throughout and have no `--save`. Keep their proposals outside the reviewed checkout.

```text
faber requirements edit 2026-12/13-expire-stale-reservations --input - --scope '<scope>' --dry-run --json
```

Keep `review` independently. Compare the entire `proposal` with the original instruction, including project, scope, input, dependencies, exact file contents, effects, links, allocated IDs and check. Stop on extra, missing or substituted changes. Inspect the allocated IDs again after publication. The preview holds no reservation.

**Publish once.** After authorization, pass the entire unchanged JSON response on stdin. For an archive, substitute its path for `-` in both `--from` arguments. Preserve the actual process exit and the receipt separately. The complete JSON object marked `"type":"receipt"` is the receipt. Its `review` must match the proposal. Pass the whole object to `--receipt` even after partial publication.

```text
faber requirements edit 2026-12/13-expire-stale-reservations --from - --review <reference> --json
```

The writer regenerates the proposal under the project lock and checks the destinations and dependencies again, including previously absent records. Replacements must preserve owner, group and ordinary permissions. Special mode bits, extended access lists, Linux file capabilities or unverifiable permissions prevent replacement. A new file must also match the owner, group and mode the proposal specified. Dry runs check the nearest existing parent, including inherited permissions. The writer inspects the staged file before publishing.

When a comparison rejects a stale proposal, read `error.field` and the optional `error.changed` array. For example, `["digest","identity"]` means both the contents and the file identity differed at the comparison. Identity includes the device, inode and modification time. A change in time alone can change that identity. A permissions difference covers owner, group or mode. A presence difference means the file appeared or disappeared. Report only the differences the CLI observed. An absent array leaves the cause unspecified.

Each file publishes separately. An interrupted multi-file change may leave only some files saved. Preserve the entire receipt. Its first unsaved entry gives a `reason` such as `stale_dependency`, `permission_check_failed`, `saved_file_changed` or `could_not_publish_destination`. Inspect even a saved file again before planning a repair.

### faber requirements reconcile

For every [command pair](#reviewed-edits), supply the original proposal and independent reference again. Supply the writer’s observed exit code from `0` to `255`. Use `terminated` when the supervisor confirms that the same writer ended but lost its exit code. Use `unknown` when termination is uncertain. A transport failure, a free lock and matching bytes cannot prove that a writer stopped. Omit `--receipt` when no response arrived.

A rejected stale proposal can give you an exit code and no receipt. Keep the exit code, omit `--receipt` and report the current state separately. A usage error before dispatch tells you only that the command line failed. A dry run gives no writer result.

```text
faber requirements reconcile 2026-12/13-expire-stale-reservations --from - --review <reference> --writer-status <exit> --receipt '<receipt>' --json
```

For example, a supervisor waited for the writer but lost the exit code and receipt. Supply the original proposal on stdin. The command still exits 1 even if every requested effect is visible.

```text
faber requirements reconcile 2026-12/13-expire-stale-reservations --from - --review <reference> --writer-status terminated --json
```

| Report | Meaning |
|---|---|
| `writer_status`, `may_still_write` | Both reflect the caller's `--writer-status`. Only `unknown` leaves the attempt outstanding. With `terminated` the caller confirmed that the writer ended but lacks its exit code. Reconciliation does not observe the process. |
| `receipt` | `matches`, `mismatch`, `partial`, `missing` or `unverified`. Here `missing` means that reconciliation received no receipt argument or an empty one. |
| `files`, `changed_dependencies` | Compare the bytes and `permissions_match` at each path with the proposed result. Absence can match the base of a creation. Check for changed inputs. |
| `effects` | Inspect each target and intended link separately. Verify missing IDs against the original instruction. |
| `check`, `check_ok`, `unavailable` | The check on the inspected revision or a gap in the evidence. For a record, `check.state` describes its structure. An ADR also needs a matching catalog row. |
| `evidence_limit` | A short explanation of the caller's report, receipt, current observations and any uncertainty. Use the structured fields above for automation. |

For a requirements section, `effects[].details` gives the same field as `requirements show --section`. Compare its `name`, `value`, `line`, `end_line` and links with the intended passage. Clearing a section leaves the heading in place. The empty value describes the current text. Check the record separately for completeness.

Read each observation in its original context. For example, a different plan cannot prove the effect of an amendment on the reviewed plan. A missing evaluation cannot establish that a finding was withdrawn. If the sidebar points to a different ADR catalog, inspect the original files and the new catalog separately. A matching ID alone cannot confirm the change.

Exit 0 requires writer exit 0, a matching receipt, file contents and permissions, unchanged dependencies, matching effects and a passing check. Invalid usage exits 64. Keep status lines and logs separate from the JSON passed to `--from -`. Matching bytes cannot prove authorship or termination. [Preserve conflicting work](../guides/troubleshooting.md#did-a-draft-edit-reach-the-file) and never replay a lost reply.

For example, an author saves five declarations and leaves other sections empty. The writer exits 0. The receipt, files and all six links match, with unchanged dependencies. Reconciliation exits 1 because the record is still partial. Report the saved IDs and links, then list the unfinished sections from `check`. Leave the saved batch in place.

If the transport loses that same reply, the supervisor might confirm only that the writer ended. Report the matching effects, the unknown writer exit, the missing receipt and the partial record separately. Even a complete record would leave the writer exit and receipt unverified.

### faber approve

```text
faber approve <id-or-slug> [--dry-run] [--by <person>] [--source <place>]
              [--expect <digest>] [--requirements <digest>] [--json]
```

Record the next decision that waits in a spec, first the requirements and then the plan. One run records one decision. This is the only command that records an approval. The [requirements guide](../guides/first-feature.md#approve-the-scope) shows a complete run.

Before any decision the command shows the path, the start of the digest, how many declarations the record has and its open points. If the record had an approval, it also shows each line removed or added since the approved text, under the declaration, section or header that holds it. That includes approval lines that someone edited by hand. Blank lines and line endings that changed next to other lines are left out. A character that a terminal does not draw appears as its code, such as `\u200b`. So does a space at the end of a line, as `\x20`.

For a plan it also lists the open risks and says that the approval covers no commit, push, pull request or release.

The approved text comes from the Git history reachable from `HEAD`. If nobody committed it under this path, if an edit damaged the last approval, or if the clone lacks older commits or versions, the command says so and shows no comparison. It also says so if no approval is left in the record but it had one.

For a plan approved for an earlier scope, the command also shows what changed in the requirements since that scope. The approved text of the plan tells which scope that was. If that text is not at hand, the command uses the scope that `plan.md` names now and says that nothing proves it.

| | At a terminal | Anywhere else, or with `--json` |
|---|---|---|
| **Asks** | One question. Only `y` or `yes` records the decision. | Never. |
| **Person** | `git config user.name`, or `--by` | `--by` |
| **Source** | `Answered at a terminal`, or `--source` | `--source` |
| **Digest** | The text on the screen. `--expect` is optional. | `--expect`, and `--requirements` for a plan |

Faber asks only when its input and its output are both a terminal. Without the options it needs, the command records nothing, prints the complete call and exits 64. The placeholders for the person and the place are refused until you replace them. A digest that names another text is refused first, so a decision on one record never turns into a command for the next. A digest has to be complete, with its `sha256:`. It covers only its record, so read cited research again if it can have changed. `faber requirements check` and `faber plan check` print it. Write the person and the place as one line of plain text without `<` and `>`.

**Faber records the decision. It does not verify the person.** The date is the local day of the run, and no option changes it. An answer covers only the text that was shown, so keys pressed before the question do not count. If the record, the scope under a plan or research that they cite changes while the question waits, or if the command is interrupted before it writes, nothing is recorded. The message names every file that changed and the command that shows it.

The command accepts every state of an existing record except a current approval. It replaces the fields of the earlier approval and keeps one line about it in the comment below them: its seal, date, person and place. An unconfirmed amendment stays unconfirmed. Approving the record keeps the original rule in force.

It exits 1 before asking when a record fails its check, when no decision waits, when `execution.md` or `review.md` exists, and when the file cannot be replaced.

With `--json` the reply has `id`, `kind`, `path`, `digest`, `approval`, `counts`, `open`, `unconfirmed`, `uncovered`, `comparisons` and `dry_run`, plus `requirements` for a plan. `open` includes the questions put off until later, with their `condition`. `open_risks` lists the risks a plan leaves open, each with its `line` and `text`. `after` is the new digest of the file and appears once the decision is recorded.

Each entry of `comparisons` has a `path` and a `result`. If the approval is known, `actor` and `date` name it. `scope` is true for the requirements under a plan, and `unverified` is true if nothing proves that the plan was approved for the scope they are compared with. The list is empty for a record that never had an approval. If Git gives no answer about that, the entry is `unknown`.

| `result` | Meaning |
|---|---|
| `changed` | `changes` lists the lines in `removed` and `added`, with the declaration, section or header in `where`. |
| `same`, `spacing`, `approval lines` | The text is the same, or only spacing or the lines that Faber writes differ. |
| `missing`, `unknown`, `unreadable` | Git does not have the approved text, Git gave no answer, or an edit damaged or removed the approval. For the requirements under a plan, `unreadable` means that nothing tells which scope the plan was approved for. Read the whole record. For `unknown`, `reason` says what Git answered, or that the clone lacks older commits or versions. |

### Approvals and amendments

Read `approval.state` in the requirements and plan indexes separately from the structural check. `approval.reviewed` identifies the draft the person read. The approval changes the file, so its top-level `digest` is new. The `approval.requirements` of a plan is the digest of the approved requirements it follows. `faber plan new` needs the first approval and `faber execution new` needs both, even for handwritten drafts. See [approval states](../workflow/lifecycle.md#check-the-revision-before-advancing).

Check that each field of a reviewed edit has visible text. A label, empty link, formatting character or emphasized placeholder cannot complete a description. Put a literal fragment of markup in a code span. Use a separate `set-area` operation to label an impact after filling its description.

Name the person or authority and cite the decision itself. A complete inline Markdown link to the meeting record can identify the source. Place research citations in the draft before approval. Placeholders such as `Pending`, `Unrecorded`, `TBD` and `N/A` cannot supply either field.

Confirm any draft amendments the owner accepts before the scope is approved. A draft confirmation takes only the `confirm` grant. Approval leaves other draft proposals unconfirmed. To revisit one after approval, start a new amendment against the approved text.

Before execution or review, an approved FR or NFR can [change by hand or with an amendment](../project/specs.md#change-an-approved-rule). Both need a new approval. For an amendment:

1. Submit `amend` alone with one complete rule's before and after values. Grant `amend` on `AMD` with the `Changes` link, then `invalidate` on requirements and any approved plan. The original rule remains in force while `proposed`.
2. After explicit confirmation, submit `confirm` on the AMD followed by `replace-text` on the rule in one new batch. Grant the exact replacement in `exact`. The invalidation grants belong only to the first batch.
3. Run `faber approve` for the scope and then for the plan, which the new scope reopened.

### faber requirements edit

For ordinary draft changes require requirements in readable UTF-8 with the status `pending` and no plan, execution or review. Inspect active decisions, amendments, open questions and deferrals for protections. For research citations in prose, grant `Cites` for added links and `Uncites` for removed ones. [Amendments](#approvals-and-amendments) have distinct rules.

Throughout the tables supply `op` plus the listed fields. Target an existing ID for changes, the family for a new declaration, or the named field for prose. For additions, optional `as` gives a [temporary name](../project/specs.md#add-linked-items) like `expiry`. Refer to it as `@expiry` later in that request and in the corresponding grant links.

| Operation | Fields and rules |
|---|---|
| `add` | `kind` and `text` for G, NG, FR, NFR, IMP or RISK. FR and NFR may supply `goals` (`Supports`). IMP may supply `area` and `sources` (`Sourced from`). AC takes `kind`, `title`, `covers` (`Covers`) and a relative Markdown `body`. Start steps and headings in column one. The writer adds the indentation under the AC. |
| `complete` | `id`, `old` and `new` fill an exact single-line placeholder on G, NG, FR, NFR, RISK or IMP. |
| `replace-text` | `id`, `old`, `new`. Grant the replacement in `exact`. Match one literal in ordinary prose on one line. Preserve identifiers, links and code. For draft corrections, `edit_line` identifies the resulting line. `prose_column` counts UTF-8 bytes from one within the paragraph or clause, excluding IDs, links in the prefix and the impact area. A soft wrap counts as one space. |
| `link`, `unlink` | `id` and `target`. FR or NFR links to G, AC to FR or NFR, IMP to FR or NFR. Use the relation above in either direction of change. |
| `remove` | `id` and exact `old` block, or its single-line value. Grant outgoing links under their original relations, including `Cites`, and grant `retire` separately on that ID. Resolve incoming references first. Remove a risk's responses in an earlier authorized batch. |
| `set-area`, `clear-area` | IMP `id`, `old` area and `new` for a change. Use `""` for an absent area. |
| `move` | IMP `id` and exactly one of `before` or `after` naming another impact. Repeat that key and ID in `selector`. |
| `set-section`, `clear-section` | `field`, exact `old` and `new` for a set. Select only the narrative before the next group or declaration. |
| `set-track` | `old`, `new`. Target `track` on a full draft and choose `standard` or `architectural`. |
| `set-no-impacts`, `clear-no-impacts` | Target `no-impacts` with `old` and, for a set, a visible single-line `new` reason. A reason cannot coexist with active impacts. |

Use `--section` with `problem`, `context`, `goals`, `non-goals`, `functional`, `non-functional`, `criteria`, `impact-context`, `risks` or `choices` in full requirements. Compact prose fields are `scope`, `rules`, `criteria` and `impact-context`. Inspect `track`, `no-impacts` or an existing `challenge` separately. A new challenge group uses `set-section` with `old` set to `""`.

#### Risk and criterion selectors

| Operation | Input and grant selector |
|---|---|
| `add-response` | Risk `id`, `kind` (`Mitigation` or `Check`), `text` and any `targets`. Select `kind`. Mitigations may cite rules. Checks cite criteria. |
| `replace-response`, `remove-response` | Risk `id`, `kind`, exact `old` and `new` for replacement. Select `kind` and `text` equal to the prior wording. For removal grant each `Mitigation` or `Check` link followed by `Uncites` for removed citations. |
| `link-response`, `unlink-response` | Same selector and prior wording. Supply `target` and grant the `Mitigation` or `Check` link. |
| `replace-scenario` | AC `id`, `old` title and `new` title. Select `scenario` with the old title. |
| `replace-step` | AC `id`, `scenario`, `keyword`, `old` and `new`. Select `scenario`, `keyword` and `text` equal to the old step text. |
| `replace-example` | AC `id`, `outline`, `where` and complete `old` and `new` row objects. Select `outline`, `key` and `value`. |
| `replace-cell` | AC `id`, `outline`, `column`, `old` and `new`. Select `outline` and `column`. For a named row, add `where` with one other column and its exact value, and include `key` and `value` in the selector. Omit the row key only for a unique whole value. |

Suppose the answer at noon is wrong **before** any choice protects the criterion. The grant and input below select that row even if the same answer appears elsewhere. In the [completed tutorial draft](../guides/first-feature.md#fill-in-the-requirements), `DEC-01` already protects `AC-01`. Inspect the decision with the owner instead of applying this correction there.

```json
{"op":"replace-cell","target":"AC-01","selector":{"outline":"A reservation expires at noon","column":"decision","key":"time","value":"12:00:00"}}
```

```json
[{"op":"replace-cell","id":"AC-01","outline":"A reservation expires at noon",
  "where":{"time":"12:00:00"},"column":"decision","old":"accept","new":"reject"}]
```

#### Questions, decisions and amendments

Supply the actual `actor`, `date` (`YYYY-MM-DD`) and `source` on every operation. Keep links in the order of the new declaration. Existing choices stay in the record. A partial research register allows unrelated choices. A citation requires a checked register with that source ID.

| Operation | Target and fields |
|---|---|
| `ask` | Requirements only. Target `Q` with `title` and `impact`. Name the respondent in `for` or set `delegated_to` to `Plan`. Optional `suggested` and `affects`. |
| `decide` | Target `DEC`. Supply `title`, `why` and either `scope` or `affects` (`Affects` links). Optional `alternative` names the option that lost and `revisit_when` the fact that would reopen the choice. |
| `answer`, `defer` | Target `DEC` with decision fields. Add `answers` (`Answers`) or `defers` (`Defers`). `defers` requires `revisit_when`. Keep the outcomes separate. In requirements the actor must match the question’s `For` value. The plan can settle only questions delegated to it. |
| `supersede` | Target the prior DEC `id` with decision fields and a `Supersedes` link. Restate any question outcomes in the successor. For decision grants use `Supersedes` first, then `Answers` or `Defers`, then `Affects` and finally `Cites`. Omit absent links. |
| `amend`, `confirm` | Requirements only. Target `AMD` with `title`, `changes` (`Changes` links), `before`, `after`, `why` and `impact`. Confirm separately with the allocated AMD `id` and confirmation provenance. For an approved rule follow [both steps](#approvals-and-amendments). |

### faber research edit

Target `specs/<id>/research.md`. `set-section` and `clear-section` take `field`, the exact `old` prose and `new` for a set. Grant the field by name. Choose `question`, `comparison`, `recommendation` or `challenge`. Use `old` set to `""` for an empty section or to open the challenge group. Edit direct prose only. Leave existing diagrams, code fences and subheadings in place.

- `complete` fills a placeholder such as `REF-01`. `replace` corrects an existing source. Both require `id`, `old` and all four fields, `source`, `revision`, `claim` and `limitation`.
- `add` takes `kind` set to `REF`, those four fields and optional `as`. Target `REF`.
- `remove` takes `id` and `old`. Grant `retire` separately. Citations in research, requirements or plan protect a source, including after execution starts.

A research draft can link to an ID in its own unfinished register. The link does not complete the source. Finish the register and run `faber research check <id>` before citing it from requirements or the plan.

Grant `Uncites` for removed research citations before `Cites` for added ones. Stop on an unknown dependency or an existing review. The editor leaves the original research materials alone.

### faber plan edit

Target `specs/<id>/plan.md` before execution or review, with current scope approval and a pending or stale design. The same [prose operations](#faber-research-edit) apply to `summary`, `decisions`, `strategy` and `risks`. Write `risks` as a list with one item per risk. Use [decision operations](#questions-decisions-and-amendments) for technical choices. A draft plan cannot establish a final answer to a delegated question.

| Operation | Input and grants |
|---|---|
| `add` | Target the `kind` and supply `text` and optional `as`. `M` creates a milestone. For `TASK`, `VAL` or `CLOSE` name its milestone as `parent`. For `FINAL` name a phase. Repeat `parent` in the selector, including an alias like `@docs` for an earlier addition. |
| `set-field`, `clear-field` | One line of the plan. Name `field`, the exact `old` value and `new` for a set. Use `old` set to `""` for a new line. `branch` stands alone. `boundary` takes the part in `name`, and `delivers` the milestone in `parent`. Repeat the name or the parent in the selector. |
| `complete`, `replace` | Give `id`, `old` and `text`. Complete placeholders only. Replace authored text, including prefilled final checks. Preserve existing links. |
| `link`, `unlink` | Name `id` and `target`. TASK addresses an IMP, VAL validates an AC. Keep every VAL linked and every AC covered. |
| `remove` | Give `id` and `old`. Grant outgoing link removals and a separate `retire` effect on the ID. A milestone with children or with `delivers` stays protected. |

On addition, TASK takes optional `impacts` (`Addresses`), VAL requires `criteria` (`Validates`). Grant item links first, then `Uncites` for removed research citations and `Cites` for added ones. For example, this grant and operation add one task under `M01`.

```json
{"op":"add","target":"TASK","selector":{"parent":"M01"},"links":[{"relation":"Addresses","id":"IMP-01"}]}
```

```json
[{"op":"add","kind":"TASK","parent":"M01","text":"Document the cutoff.","impacts":["IMP-01"]}]
```

### faber execution record

After `faber execution new <id>`, append one entry of evidence. The entry can cover several milestones. Faber writes only `execution.md`, where it also computes the progress again. The plan and the requirements must still match their original digests. Preview with `--dry-run`, then repeat the same verified entry without it. [See it in the tutorial](../guides/record-evidence.md#record-the-result).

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

If a reply is lost, establish whether the writer has exited. Read the last entry and the progress before deciding what remains. Never repeat a result merely to recover a receipt.

### faber review edit

Only the independent reviewer edits the last pending round. Inspect it with `faber review show <id> --round EVAL-001 --json`. Keep `pending.fields` separate from `latest_complete` and recorded history. A proposed resolution leaves a finding open.

Supply `round` on every operation and a selector such as `{"round":"EVAL-001"}` on **every** grant. Supply the exact prior `value` as `old`, including `""` for a template slot. Only `add-finding` omits `old`.

| Operation | Target and other fields |
|---|---|
| `set-field` | Target `field` by name. Set `date`, `phase` or `revision` with `text`. Set or clear `summary`, `verification`, `findings` or `next` with narrative `text`. |
| `set-result` | AC `id`, `status` (`PASS`, `FAIL`, `MISSING` or `DEFERRED`) and `evidence`. |
| `set-decision` | Previously open REV `id`, `status` (`RESOLVED`, `PARTIAL` or `OPEN`) and `evidence`. |
| `add-finding`, `set-finding` | Target `REV` for a new finding, its `id` for a change within this draft. Supply `title`, `severity` (`BLOCKER`, `MAJOR`, `MINOR` or `SUGGESTION`) and `evidence`. Keep the title and severity if an existing or proposed link uses the full heading. A reference by ID alone allows a heading change. |
| `withdraw-finding` | Give the `id` of an unreferenced new finding in this draft. Check `incoming` for evidence, reassessments and local Markdown links to the finding heading. Grant `retire` on the same ID. |
| `complete` | Target the EVAL ID with `old` set to the exact `value` of the current `verdict` field (`""` for an empty slot). Supply a [verdict](../workflow/review.md#record-a-verdict) supported by every section, result and decision. An open `BLOCKER` requires `BLOCKED`. Otherwise `CHANGES_REQUESTED` requires an open `MAJOR` or at least two open structural `MINOR` findings. `APPROVED` excludes open `MAJOR` findings and `FAIL` or `MISSING` results. |

For narrative and evidence, `sources` can list recorded EV IDs and earlier complete EVAL IDs. The writer renders their links. Omit those links from `text` and `evidence`. Grant `Uncites` for removed references before `Cites` for requested sources. Authorize a generated `index` effect on the round whenever the index changes. For a worked example, [edit a pending evaluation](../workflow/review.md#edit-a-pending-evaluation-through-the-cli).

### faber review index

Run `faber review index <id> --expect <digest>` after hand-editing the current evaluation. Use the new digest from `faber status <id>`. With `--dry-run` the command prints the proposed index. Only the delimited header changes. It shows the last complete and pending evaluations and a table in reverse order. A long revision is abbreviated there. Read the full identity in the evaluation.

`faber review check <id>` reports a stale index without changing the file. The commands that create the first and subsequent drafts refresh the index automatically.

### faber review reassess

Requires a recognized review. Appends a new evaluation with verdict `PENDING`, the criteria to trace and every finding still open. Earlier evaluation bodies stay intact. Complete the draft, refresh the [index](#faber-review-index) after any direct Markdown edit and run `faber review check <id>`. [See it in use](../workflow/review.md#close-the-loop).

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
| `/specs/<YYYY-MM>/<DD-slug>` | **Overview** opens with the latest complete verdict and what it left open. Below it are what each record holds, the evaluations from the latest to the first, the purpose beside the work that is left and the next step of the review, and the goals. A spec with no recognized record opens in **Read**. |
| `…/read/<record>` | **Read** opens `requirements`, `research`, `plan`, `execution` or `review`. Use `?line=42&source=true` to read the Markdown at line 42 or `?titles=true` to list only the titles of the declarations. |
| `…/plan` | **Plan** shows a milestone (`?m=M02`), the final checks (`?m=final`) or an item with its history (`?item=M02.VAL02`). Use `?filter=open` for unchecked items or `?filter=reopened` for items ever reopened, including those completed again. |
| `…/trace` | Follow a criterion (`?ac=AC-02`) through validations, entries and review results. `?filter=failing` includes criteria without a `PASS` in the latest complete evaluation. `?filter=changed` keeps those whose result changed between evaluations. Open goals with `?group=goals`, risks with `?group=risks` and [impacts](../guides/spec-ui.md#follow-an-expected-impact) with `?group=impacts` or select `?impact=IMP-01` to inspect source rules, choices and responding tasks. |
| `…/evidence` | **Evidence** lists the entries from the newest. Use `?order=oldest` to reverse it. Filter by word (`?action=Reopened`), milestone (`?group=M02`), item (`?item=M02.VAL02`) or finding (`?links=finding`), or open an entry (`?entry=EV-001`). |
| `…/review` | **Review** lists the evaluations from the latest to the first and shows results, open findings and resolutions for one of them. Use `?rv=EVAL-002&finding=REV-007` to read a finding of any round beside that evaluation. By default it opens the latest complete evaluation, or the draft if none is complete. |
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
| `faber adr show <id-or-slug>` | Prints the Markdown. Four digits always select an ID. |
| `faber adr check <id-or-slug>` | Compares title, ID, date and status with the catalog and verifies the four sections. |

#### Edit a decision and its row

Use [reviewed edits](#reviewed-edits) with the `docs` role and a four-digit ID. Inspect the exact document and catalog paths with `faber adr show 0001 --index --json`. A unique document with a missing row can still be inspected. After interruption, preserve any saved document and reconcile the affected paths before repairing the row.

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

### faber preview prepare

For an authorized mockup, select a fresh `.work/tmp/previews/<slug>/<view>.html` in a [prepared workspace](../project/workspace.md#prepare-a-new-clone). Use lowercase kebab-case names. Grant `create` on `mockup` with one `Source` link to the exact dated path of an existing recognized or partial requirements or plan record. Send one operation through [reviewed edits](#reviewed-edits).

```json
[{"op":"create","source":"specs/2026-12/13-expire-stale-reservations/plan.md"}]
```

The offline shell includes the spec ID and source path. It copies no record prose. Customize the disposable copy only after `faber preview reconcile` exits 0 with `ok: true`. A valid source can change after publication. In that case the link may still match and `check_ok` may be true. Stop and inspect `changed_dependencies`.

### faber preview check

```bash
faber preview check .work/tmp/previews/<name>.html
```

A **preview** is a disposable HTML mockup for a proposal. To read the spec, use [`faber ui`](#faber-ui).

Use a protected `.work/` and a nonempty `.html` or `.htm` file under `.work/tmp/previews/`. The marked `<header data-faber-preview="non-authoritative">` must show exactly one existing project-relative spec record path and the visible words `Non-Authoritative Preview` or `Prévia não autoritativa`.

Keep scripts and styles inline. Refer to images by relative paths inside the preview tree. The check rejects missing files, symlinks, remote resources, module scripts and common network calls. It never executes page code and cannot predict dynamic requests. Open the printed `file://` URL to verify the mockup works offline.

### faber challenge handoff

This command is read-only. Name an existing, visible narrative field in dated requirements, research or plan, or `alternatives` or `consequences` in a listed Proposed ADR that matches its catalog row. For example, select the plan's strategy and send a single operation on stdin.

```text
faber challenge handoff specs/2026-12/13-expire-stale-reservations/plan.md --field strategy --input - --json
```

```json
[{"op":"handoff","summary":"Keep a stale reservation in the fixture. An empty table would hide a missing deadline check."}]
```

Check `owner`, `path`, `field`, `line`, `current`, `digest` and `summary`. The returned `command` identifies the author who can consider the suggestion. [A challenge](../workflow/review.md#before-implementing-challenge-a-costly-choice) creates no record or proposal and grants no permission.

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

On success, `new` prints the ID, `list` prints one record per line and `show` prints the Markdown or, for `config show`, the settings. With `--dry-run`, `new` prints a report showing the proposed path. An error goes to stderr as `Error:`, followed by `Hint:` when Faber knows the next step.

## JSON output

`--json` prints one document on stdout, including for errors. Help is text. The commands `ui`, `docs serve` and `completion` reject `--json` with exit code 64.

### Errors

```json
{
  "ok": false,
  "error": {
    "code": "usage_error",
    "message": "usage error: supply --phase and --revision with single-line values",
    "exit_code": 64,
    "hint": "Run `faber review reassess --help` for valid arguments and flags"
  }
}
```

`code` is `usage_error` or `operational_error`. `hint` is present when Faber knows the next step. A failed check prints its normal report and exits 1. An interrupted delivery can leave no usable response. Preserve the writer exit independently.

### Records

The four actions below return `kind`, `id` and a project-relative `path` for each record. ADRs also include `title`, `status` and `date` when present. Keep IDs as strings, so `0006` keeps its zeros. See [edits](#edits) for the other actions.

| Action | Document |
|---|---|
| `new` | One object, plus `dry_run`, `language` and `template_language`. Compact requirements include `compact: true`. The record created by `spec new` has `kind` set to `requirements`. |
| `list` | An array of objects in ID order, or `[]`. |
| `show` | Without selectors, one object with the Markdown in `content`. [Focused reads](#focused-reads) return subject-specific fields. |
| `check` | One object, plus `ok` and `record`. Read `record.state` and `record.diagnostics`. |

### Status

`faber status --json` returns an array of `{id, files}` in ID order. `faber status <id> --json` returns `id` and `records`, keyed by `research`, `requirements`, `plan`, `execution` and `review`. Every record has a project-relative `path` and a `state`. Empty optional fields can be absent.

| Field | Content |
|---|---|
| `records.<kind>.state` | One of the [record states](#record-states). Read it before anything else. |
| `records.<kind>.digest` | `sha256:` digest of the complete file. Direct evidence and review actions take it as `--expect`. |
| `records.<kind>.retired` | Reserved IDs with their source lines, when present. |
| `records.<kind>.diagnostics` | Issues, each with `line`, `code` and `message`. |
| `records.research.references` | Registered source IDs such as `REF-01`. |
| `records.requirements.criteria` | The acceptance criteria IDs. `coverage` maps each to its requirements. |
| `records.requirements.declarations` | Each AC has an `id`, title in `text`, source `line`, `requirements`, `constraints`, `scenarios` and `notes`. Each scenario holds `steps` with the written keyword and inherited phase. An outline also has `examples` with ordered columns and rows. |
| `records.requirements.choices` and `records.plan.choices` | Each entry carries `id`, `title`, `line`, first body boundary `body`, exclusive `end` (zero at EOF), `fields` and directed `links` with a relation, target ID and line. Questions have state `open`, `delegated`, `deferred`, `answered` or `historical`. Decisions are `recorded` or `superseded`. Amendments are `pending`, `confirmed` or `unknown`. `effective` names a disposition or successor and `condition` preserves the reason to return to a deferral. |
| `records.requirements.impacts` | Each impact has `id`, optional `area`, `text`, `line`, `end_line` and `sources`. Follow `scope_links` for source rules, choices and task responses. |
| `records.requirements.no_impacts` | The explicit reason and source line when declared. |
| `records.requirements.impact_plan` | `missing`, `partial`, `invalid`, `unreadable` or `complete`. Only the last state establishes that an impact without a task link has no declared response. |
| `records.plan.items` | Each item has `id`, `text`, `line` and `checked`. Validations include `criteria`. Tasks can include `impacts`, which do not establish coverage or progress. |
| `records.plan.branch`, `boundaries` and `open_risks` | The [design of the plan](../project/specs.md#the-design-in-a-plan), when present. Each entry has `text` and `line`, and a boundary also its `name`. |
| `records.plan.final_checks` | Checks with an `id`, declared `phase`, `text`, `line` and joined `checked` state. |
| `records.execution.events` | The entries in ID order, each with `id`, `line`, `title`, `date`, `revision`, the entries it `repairs`, its `outcomes` and any `text`. An outcome is one line: its `word`, `line`, `ids`, `findings`, `entries` and `text`. |
| `records.execution.limits` | The limits that stand, each with `ids`, `text` and the `entry` that stated it. |
| `records.review.evaluations` | Each has an `id`, `date`, `phase`, `revision`, `verdict`, `complete`, `open_findings` and `line`. Completed rounds include `results` and any `decisions`. When present, `sources` maps each criterion or finding ID to its cited events and evaluations. |
| `records.review.findings` | Findings in declaration order with each ID, title in `text`, severity and source location. Consult the evaluation's `open_findings` for its outcome at that revision. |

Text status lists outstanding questions, deferrals and confirmations by ID and line. It distinguishes uncertain historical outcomes. Always check the record state and diagnostics before interpreting an absent collection. An invalid record contributes no choice conclusions. A broken plan leaves the independent requirements check intact.

**A successful read can return `unrecognized`.** To report progress, require a recognized plan and an execution that is either absent or recognized. A broken execution suppresses `items`, `final_checks` and `events`. To report a verdict, check `complete` and the revision of the evaluation. Recover the [decision that covers this revision](../workflow/sessions.md#resume-without-guessing) before acting.

### Edits

`execution record`, `review index` and `review reassess` return `path`, `before`, `after`, `appended` and `dry_run`. Here `before` and `after` are digests. Review actions also return the generated `index`. A checkbox edit returns `updates` with `id`, `line` and `checked`. `warnings` appears when an earlier milestone is still open.

[Reviewed edits](#reviewed-edits) return `review`, `proposal` and an optional `archive` during preparation. In `proposal.files`, `before` and `after` are complete text. The separate fields `before_digest` and `after_digest` identify those bytes. The `permissions` string gives the owner ID, group ID and octal mode, as in `1000:1000:640`. Inspect `effects`, `dependencies` and `check` too. Publication returns a receipt. [Reconciliation](#faber-requirements-reconcile) compares it with the proposed effects and current files.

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

Run `faber version --json` alone before project access. It returns `version`, `go_version`, `schema_version`, `capabilities` and `authoring`. Stamped builds also include `commit`. The command list excludes help and completion and includes `ui` even in a [build without the interface](../guides/troubleshooting.md#spec-interface).

Verify the exact commands in `capabilities`, including the matching reconciliation command for a reviewed edit. Check `authoring.limits.version` and the specific `role`, `command`, `subject` and `action` together in `authoring.operations`. Inspect `phase`, `fields`, `selector`, `exact`, `relations`, `generated`, `refusal` and `default`. For `replace-text`, require `"exact":"new"`. This names the input field that must match the independently authorized text in the grant. The `generated` list names additional effects that may need grants, such as `retire`, `invalidate` and `index`. Keep them out of the operation array. A trailing `?` marks an optional field or selector. Stop if support is missing or uncertain. A help screen cannot establish support.

Protocol 1 allows 1 MiB of strict UTF-8 JSON input, 128 operations and eight container levels. The scope and receipt limits are 64 KiB each. Proposals and recovery reports each have a 4 MiB limit. A writer checks projected sizes before saving. Later changes can still enlarge a recovery report.

For an authorized edit, `default: true` tells the skill to use the reviewed CLI workflow. `default: false` requires explicit opt-in for that operation. Check [each row in a batch](skills.md#draft-editing) before preparing it. Neither value grants permission to write. No operation approves a record. A person does, with [`faber approve`](#faber-approve).
