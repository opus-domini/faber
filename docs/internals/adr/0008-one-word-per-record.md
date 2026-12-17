# ADR 0008 — One word for each record

- **Status:** Accepted
- **Date:** 2026-12-14

> [ADR 0013](0013-separate-execution-record.md) adds the execution record and moves progress and evidence out of the plan.

## 1. Context

“Spec” named three things: the `specs/` directory, the file `spec.md` and the command `faber spec`. The unit of work had a fourth name, “initiative”, that nobody says aloud. People say they will write a spec for a screen. The skill `faber-specify` wrote `spec.md` through `faber spec new`, so a newcomer could not tell whether it created the unit or one file inside it.

Creation was loose as well. Any record could open a directory, so a mistyped slug started a second unit without a word.

## 2. Decision

A **spec** is the unit of work: one change, in one dated directory under `specs/`. `faber spec new` creates it once, together with the draft of its requirements.

Each record of a spec has one word. The skill that writes it, the command that acts on it and the file all carry that word.

| Record | Skill | Command | File |
|---|---|---|---|
| Requirements | `faber-requirements` | `faber requirements` | `requirements.md` |
| Research | `faber-research` | `faber research` | `research.md` |
| Plan | `faber-plan` | `faber plan` | `plan.md` |
| Review | `faber-review` | `faber review` | `review.md` |

Every record keeps the four actions of [ADR 0006](0006-consistent-artifact-commands.md). Its `new` adds the record to a spec that exists and never starts one. `faber spec new` already writes the draft of the requirements, so `faber requirements new` serves a spec that has none. `faber status` reads a spec as a whole for terminal and JSON output. [ADR 0011](0011-offline-spec-snapshots.md) describes the snapshot, a second reading of the same inspection.

A skill that writes no record keeps the name of its activity: `faber-implement`, `faber-docs`, `faber-preview` and `faber-challenge`.

This amends two earlier records. In ADR 0006, `new` on any record could start a directory, and commands were kept apart from the names of skills. In [ADR 0007](0007-skill-namespace.md), every skill was named after an activity.

## 3. Alternatives considered

| Alternative | Why not |
|---|---|
| Keep “initiative” for the unit and `spec.md` for its first file | “Spec” keeps three meanings, and the unit keeps a name heavier than a small change deserves. |
| Rename the directory to `initiatives/` | It removes the overlap, but a `specs/` directory is the one convention that tools for this kind of work share. |
| Keep the skill `faber-specify` | The verb points back at the unit. The skill would seem to create a spec instead of its requirements. |
| Create an `overview.md` with the directory | A file with no job of its own. `faber status` says where a spec stands, and the requirements open with the problem. |
| Leave `faber requirements` without `new`, because the spec writes that draft | A spec that began from research, or lost the file, would have no command to get its requirements. One record would also break the grammar the other three follow. |

## 4. Consequences

- What people say and what they type agree. “Write the requirements of this spec” names the skill, the command and the file.
- A mistyped slug is an error instead of a second directory.
- A skill and a command share a word and stay different things, which is the confusion ADR 0007 wanted to avoid. `faber-review` audits a change, and `faber review check` checks the structure of its report. [Skills](../../reference/skills.md#the-eight-skills) states the difference.
- The change breaks repositories adopted earlier. `faber update` [removes the retired skill](../../guides/upgrades.md#when-a-release-retires-a-file). It never edits a record, so each `spec.md` is [renamed by hand](../../guides/upgrades.md#when-a-release-renames-a-record) or stops being read. The rest of its text may keep the words of its day, or take the new ones under a dated note.
- Two commands can write the draft of the requirements. They never compete: one needs a spec that does not exist, the other a spec that has no requirements.
- `TestOneWordPerRecord` fails the build when a record, its skill and its command stop sharing a word.

[ADR Index](./)
