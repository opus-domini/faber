<!-- faber:plan v8 en -->

# Plan — one word per record

- **Requirements** [requirements.md](requirements.md)
- **Status** unrecorded

Execution: [checklist and history](execution.md), separated on 2026-12-17. Earlier line references refer to the plan at `75cf984`.

## 1. Summary and Goal

A spec is one dated directory, created once by `faber spec new`. Its four records are requirements, research, plan and review, and each word names a skill, a command and a file. `faber update` removes the skill that the rename retires, and `faber check` tells an earlier harness from a damaged one.

## 2. Decisions and Parts

### Decisions

#### DEC-02

**Rename the record package**

- **Origin** historical
- **Decided by** unrecorded
- **Date** unrecorded

The record package becomes `internal/spec` and the language package `internal/lang`, with the `depguard` lists renamed to match. Creating a spec and adding a record are two operations of `internal/spec`: one refuses a name in use, the other refuses a name nobody uses.

#### DEC-03

**Remove retired files through the updater**

- **Origin** historical
- **Decided by** unrecorded
- **Date** unrecorded

Removal lives in the updater, beside replacement, and follows the same three-way comparison. The manifest decides which paths Faber may own, so the limit holds for every command that reads it. The audit compares the release in the manifest with the release of the binary through the normalisation the manifest already uses for precedence.

#### DEC-04

**End support for retired names**

- **Origin** historical
- **Decided by** unrecorded
- **Date** unrecorded

No alias, fallback or migration code is kept for a retired name.

## 3. Strategy and Order

Start with the commands and the packages, because every other change cites them. Add the removal before the skill is renamed in the shipped harness, so the rename never leaves two skills installed. Fix the check last, against harnesses written by the published 0.1.0 binary. Then rewrite skills and documentation, and ask an agent that did not write the change to review the diff.

### Documentation and ADRs

ADR 0008 records the decision. ADR 0006 and ADR 0007 keep their text and gain a note on what 0008 amends. The page about specs, the CLI reference, the skills reference, the guides and the tutorial move to the new words. The upgrade guide gains two sections: what happens to a file a release retires, and what to do with a record a release renames. The comparison page shows what other tools call the same unit.

## 4. Milestones

### M01: Name the unit and its records

#### M01 Tasks

- M01.TASK01: Separate spec creation from adding individual records

  Rename the two packages. Split creation into `faber spec new`, which runs once, and `new` on a record, which joins a spec that exists. Add `faber requirements new` for a spec that has no requirements.

#### M01 Validations

- M01.VAL01 (AC-01): Verify spec identity and duplicate handling

  Run `TestSpecIsCreatedOnce` and `TestSpecFlow`: a slug in use answers with the existing ID, and another date starts a second spec.

- M01.VAL02 (AC-02): Run `TestRecordsNeedAnExistingSpec`

  A slug one letter short fails for all four records and the status listing does not change.

- M01.VAL03 (AC-03): Run `TestRequirementsJoinASpecThatHasNone`

  Every refusal names the next command and the draft is written once.

- M01.VAL04 (AC-04): Run `TestOneWordPerRecord`, `TestArtifactGrammar` and `TestShippedSkillOperations`

#### M01 Closure criteria

- M01.CLOSE01: Read every help page of the record commands and carry the retired skill into M02

### M02: Let an update retire a file

#### M02 Tasks

- M02.TASK01: Remove retired managed files during an update

  Plan and apply the removal of a recorded file the binary no longer ships. Refuse a manifest that names a path outside the files Faber installs. Name each removal in the preview and in the report.

#### M02 Validations

- M02.VAL01 (AC-05): Run the tests of a file that the harness no longer ships

  Run `TestUpdateRemovesWhatTheHarnessNoLongerShips`, `TestUpdateNamesWhatItRemoves` and `TestFileChangedAfterPlanning`.

- M02.VAL02 (AC-06): Run the tests that keep the files of the project

  Run `TestUpdateNeverRemovesAFileOfTheProject`, `TestManagedNamespace` and `TestCheckRefusesAManifestThatClaimsProjectFiles`.

#### M02 Closure criteria

- M02.CLOSE01: Run `make test-upgrade`, which repeats both cases with stamped binaries

### M03: Hold a harness to the release its manifest names

#### M03 Tasks

- M03.TASK01: Count what an earlier release lacks as outdated

  Fail any difference once the manifest names the release of the binary.

#### M03 Validations

- M03.VAL01 (AC-07): Check intact installations of earlier harness versions

  Run `TestCheckAcceptsAHarnessFromAnEarlierRelease` and `TestCheckHoldsAReleaseToItsOwnManifest`, then remove the version gate and confirm both fail.

#### M03 Closure criteria

- M03.CLOSE01: Check a harness of 0.1.0 with a build stamped 0.2.0

  Check a harness written by the published 0.1.0 binary with a build stamped 0.2.0, before and after the update.

### M04: Teach the vocabulary and the upgrade

#### M04 Tasks

- M04.TASK01: Align the skills and documentation with the new vocabulary

  Rewrite the skills, the embedded copies, the records guide, the guides and references, ADR 0008 and the notes in ADR 0006 and ADR 0007.

- M04.TASK02: Apply the new names to all twelve existing records

  Carry the new names through the twelve records of the four earlier specs, change names only, and add a dated note to the header of each (NFR-04). Reword rule 7 of the records guide in both copies to allow it.

#### M04 Validations

- M04.VAL01 (AC-08): Test the upgrade from the published 0.1.0 binary

  Adopt a repository with the published 0.1.0 binary, create a recognized record set, then run the documented upgrade with a build stamped 0.2.0.

#### M04 Closure criteria

- M04.CLOSE01: Run `make ci-full` and the three browser checks, and close the findings of the independent review

## 5. Final Validation

### Local

- FINAL01: Verify all eight acceptance criteria against the final working tree
- FINAL02: Confirm the documentation checks and that no retired word is left outside the upgrade guide
