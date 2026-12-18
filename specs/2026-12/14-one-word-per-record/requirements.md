<!-- faber:requirements v4 -->
# Requirements — one word per record

> Record · en · `specs/2026-12/14-one-word-per-record/requirements.md`
> Track: architectural
> Decision: The owner approved the vocabulary and breaking change on 2026-12-14.

## 1. Summary and Problem

An engineer says "I will write a spec for this screen" and means the whole piece of work. Faber gave that word to three other things: the `specs/` directory, the file `spec.md` and the command `faber spec`. The unit itself was an "initiative", a word nobody says aloud. A newcomer could not tell whether the skill `faber-specify`, which wrote `spec.md` through `faber spec new`, created the unit or one file inside it.

Give every thing one word, and let the word people already say name the unit.

## 2. Current Context (Repository Evidence)

At release 0.1.0 the record commands are `faber spec`, `faber research`, `faber plan` and `faber review`, each with `new`, `list`, `show` and `check` (`internal/cli/records.go`). Any `new` opens a dated directory when the slug is unused (`NewDraft` in `internal/initiative/initiative.go`). `faber research new expire-stale-reservation`, one letter short of an existing slug, starts a second unit without a word.

The package that reads records is `internal/initiative`, and `internal/spec` validates language tags. `faber update` replaces and restores managed files and cannot remove one (`internal/updater/updater.go`), so a renamed skill would leave the old one installed beside the new one.

Release 0.1.0 was published on 2026-12-14 and no public adopter is known. A break costs least now.

## 3. Goals

One word for each thing in speech, commands, skills and files. A spec that is created once, on purpose. An upgrade from 0.1.0 that leaves no retired skill behind and tells the adopter what to do with existing records.

## 4. Out of Scope (Non-Goals)

No alias for a retired name. No code that migrates existing records. No rename of the `specs/` directory. No new record such as an overview file. No change to a record format beyond the marker of the renamed one.

## 5. Functional Requirements

- FR-01: Call the unit of work a spec: one dated directory under `specs/`. `faber spec new` creates it once, with the draft of its requirements, and answers a slug in use by naming the spec that has it.
- FR-02: Give each record one word, shared by its skill, its command and its file: requirements, research, plan and review.
- FR-03: Make `new` on a record add it to a spec that exists and never start one. A spec without requirements gets the draft from `faber requirements new`.
- FR-04: Make `faber update` remove a managed file that the release no longer ships, under the conflict rule of a replacement.
- FR-05: Keep `faber check` passing on an intact harness of an earlier release, and failing on a damaged harness of the binary's own release.
- FR-06: Teach the vocabulary in help, skills, living documentation and a decision record, and tell an adopter of 0.1.0 how to upgrade.

## 6. Non-Functional Requirements and Invariants

- NFR-01: An update writes and deletes only files that Faber installs, whatever the manifest lists.
- NFR-02: No command keeps a path for a retired name: no alias, no fallback and no migration code.
- NFR-03: The words "initiative", `faber-specify` and `spec.md` appear in code, skills and living documentation only where the upgrade from 0.1.0 is explained.
- NFR-04: The four specs this repository held before the change carry the new names, each under a dated note in the header of every record. Their decisions, results, verdicts and dates stay as first written.

## 7. Acceptance Criteria

- AC-01 (FR-01): Reserve a slug for a specific day
  - Given a slug in use
  - When `faber spec new` runs with no date or with the date of that spec
  - Then it exits 1 and names the existing ID
  - But it writes nothing
  - When I use another date
  - Then it starts a second spec

- AC-02 (FR-03): Refuse unknown slugs
  - Given a slug that no spec uses
  - When `new` runs for requirements, research, plan or review
  - Then it exits 1 with "no spec matches"
  - And `faber status` prints what it printed before
  - But a slug one letter short must not open a directory

- AC-03 (FR-03): Direct a research-only spec to requirements
  - Given a spec that holds only research
  - When `faber plan new` runs
  - Then the refusal names `faber requirements new` with the ID
  - When I run that command
  - Then it writes the draft with the chosen template exactly once

- AC-04 (FR-02, FR-06): Use one word per record
  - Constraint: For each of the four records, the shipped skill, the command group with `new`, `list`, `show` and `check`, and the file carry the same word.
  - Constraint: No shipped skill names a command the binary lacks.

- AC-05 (FR-04): Remove a retired managed file

  #### Scenario: Untouched file

  - Given a manifest that records a file the binary no longer ships
  - When `faber update` runs
  - Then the untouched file is removed and named in the report

  #### Scenario: Edited file

  - Given an edited file in the manifest that the binary no longer ships
  - When `faber update` runs
  - Then it reports a conflict and writes nothing
  - When I repeat the command with `--force`
  - Then it removes the file

- AC-06 (FR-04, NFR-01): Refuse a manifest outside the managed paths
  - Given a manifest that lists a path outside the skills Faber ships and `specs/README.md`
  - When any command reads it
  - Then the manifest is refused and no file changes, with or without `--force`.

- AC-07 (FR-05): Distinguish a previous release from a damaged installation

  #### Scenario: Earlier release

  - Given an intact harness installed by release 0.1.0
  - When the new release runs `faber check`
  - Then it exits 0 and hints at the update

  #### Scenario: Current release

  - Given a harness on the binary's own release with a skill deleted together with its manifest entry
  - When I run `faber check`
  - Then it exits 1

- AC-08 (FR-04, FR-06): Upgrade the published harness
  - Given a repository adopted with the published 0.1.0 binary
  - When the documented upgrade runs (update, link block, record rename)
  - Then `faber check` passes and the renamed requirements, the plan and the review are recognized.

## 8. Expected Impacts (Architecture, Contracts, CLI/API, Docs)

Rename `internal/initiative` to `internal/spec` and the language package to `internal/lang`. Change the command tree, the record keys in the JSON of `faber status`, the marker of the requirements record, the skill catalog and the validation of the manifest. Record the decision in ADR 0008 and amend ADR 0006 and ADR 0007. Rewrite the guides, the CLI reference, the page about specs and the upgrade guide. Carry the new names through the twelve records of the four earlier specs, and let rule 7 of `specs/README.md` say what such an update may change. The release is breaking: 0.2.0.

## 9. Risks and Mitigations

A removal is the first destructive act of `faber update`. Confine it to the paths Faber owns and refuse a manifest that names anything else.

An adopter of 0.1.0 stops seeing records named `spec.md`. Document the rename and what `faber status` shows until it is done.

Leniency toward an earlier harness could hide damage. Require an exact match once the manifest names the release of the binary.

A skill and a command now share a word. State the difference where the skills are listed.

## 10. Decisions and Open Questions

### Decisions

#### DEC-01

**Adopt one vocabulary and retire the old names**

- Affects FR-01
- **Origin** Historical
- **Decided by** Owner
- **Date** 2026-12-14

None is open. The owner approved the vocabulary and the break on 2026-12-14. This record was written the same day, after the code, from that agreement.

### Amendments

Three decisions came later and the owner confirmed each before the release.

#### AMD-01

**Create requirements for a research-only spec**

- Changes AC-03
- **Origin** Historical
- **Changed** Before release
- **Confirmed by** Owner
- **Confirmed** Before release
- **Source** Owner confirmation recorded in the original amendments

**Before** A research-only directory had no way to start requirements.

**After** Offer `faber requirements new`.

**Why** `faber requirements new` was added when the independent review found the dead end that AC-03 describes.

**Impact** The command must preserve research and cover the new entry point.

#### AMD-02

**Document the old filename without migrating it**

- Changes NFR-02
- **Origin** Historical
- **Changed** Before release
- **Confirmed by** Owner
- **Confirmed** Before release
- **Source** Owner confirmation recorded in the original amendments

**Before** The treatment of existing `spec.md` records was unspecified.

**After** Records named `spec.md` get documentation and no migration code.

**Why** The break removes the retired name from command paths.

**Impact** Upgrade guidance carries the rename. No conversion command is implied.

#### AMD-03

**Rename earlier specs and keep their dated notes**

- Changes NFR-04
- **Origin** Historical
- **Changed** Before release
- **Confirmed by** Owner
- **Confirmed** Before release
- **Source** Owner confirmation recorded in the original amendments

**Before** Earlier specs used the vocabulary of their day.

**After** Use the new names in the four prior records.

**Why** The earlier specsof this repository take the new names (NFR-04): the owner chose one vocabulary across the repository over records that keep the words of their day, and the fourth evaluation of the review objected (REV-019). The dated note and the new wording of rule 7 answer that objection.

**Impact** Rule 7 and the dated notes retain the context for REV-019.
