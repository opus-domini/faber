<!-- faber:plan v1 -->
# Implementation plan — one word per record

> Draft · en · `specs/2026-12/14-one-word-per-record/plan.md`
> Requirements: `specs/2026-12/14-one-word-per-record/requirements.md`

## 1. Executive Summary and Target State

A spec is one dated directory, created once by `faber spec new`. Its four records are requirements, research, plan and review, and each word names a skill, a command and a file. `faber update` removes the skill that the rename retires, and `faber check` tells an earlier harness from a damaged one.

## 2. Architectural Decisions and Boundaries

The record package becomes `internal/spec` and the language package `internal/lang`, with the `depguard` lists renamed to match. Creating a spec and adding a record are two operations of `internal/spec`: one refuses a name in use, the other refuses a name nobody uses.

Removal lives in the updater, beside replacement, and follows the same three-way comparison. The manifest decides which paths Faber may own, so the limit holds for every command that reads it. The audit compares the release in the manifest with the release of the binary through the normalisation the manifest already uses for precedence.

No alias, fallback or migration code is kept for a retired name.

## 3. Impact on docs and ADRs

ADR 0008 records the decision. ADR 0006 and ADR 0007 keep their text and gain a note on what 0008 amends. The page about specs, the CLI reference, the skills reference, the guides and the tutorial move to the new words. The upgrade guide gains two sections: what happens to a file a release retires, and what to do with a record a release renames. The comparison page shows what other tools call the same unit.

## 4. Execution Strategy and Ordering

Start with the commands and the packages, because every other change cites them. Add the removal before the skill is renamed in the shipped harness, so the rename never leaves two skills installed. Fix the check last, against harnesses written by the published 0.1.0 binary. Then rewrite skills and documentation, and ask an agent that did not write the change to review the diff.

## 5. Implementation Milestones

### M01: Name the unit and its records

- [x] M01.TASK01: Rename the two packages. Split creation into `faber spec new`, which runs once, and `new` on a record, which joins a spec that exists. Add `faber requirements new` for a spec that has no requirements.
- [x] M01.VAL01 (AC-01): Run `TestSpecIsCreatedOnce` and `TestSpecFlow`: a slug in use answers with the existing ID, and another date starts a second spec.
- [x] M01.VAL02 (AC-02): Run `TestRecordsNeedAnExistingSpec`: a slug one letter short fails for all four records and the status listing does not change.
- [x] M01.VAL03 (AC-03): Run `TestRequirementsJoinASpecThatHasNone`: every refusal names the next command and the draft is written once.
- [x] M01.VAL04 (AC-04): Run `TestOneWordPerRecord`, `TestArtifactGrammar` and `TestShippedSkillOperations`.
- [x] M01.CLOSE01: Read every help page of the record commands and carry the retired skill into M02.

### M02: Let an update retire a file

- [x] M02.TASK01: Plan and apply the removal of a recorded file the binary no longer ships. Refuse a manifest that names a path outside the files Faber installs. Name each removal in the preview and in the report.
- [x] M02.VAL01 (AC-05): Run `TestUpdateRemovesWhatTheHarnessNoLongerShips`, `TestUpdateNamesWhatItRemoves` and `TestFileChangedAfterPlanning`.
- [x] M02.VAL02 (AC-06): Run `TestUpdateNeverRemovesAFileOfTheProject`, `TestManagedNamespace` and `TestCheckRefusesAManifestThatClaimsProjectFiles`.
- [x] M02.CLOSE01: Run `make test-upgrade`, which repeats both cases with stamped binaries.

### M03: Hold a harness to the release its manifest names

- [x] M03.TASK01: Count what an earlier release lacks as outdated, and fail any difference once the manifest names the release of the binary.
- [x] M03.VAL01 (AC-07): Run `TestCheckAcceptsAHarnessFromAnEarlierRelease` and `TestCheckHoldsAReleaseToItsOwnManifest`, then remove the version gate and confirm both fail.
- [x] M03.CLOSE01: Check a harness written by the published 0.1.0 binary with a build stamped 0.2.0, before and after the update.

### M04: Teach the vocabulary and the upgrade

- [x] M04.TASK01: Rewrite the skills, the embedded copies, the records guide, the guides and references, ADR 0008 and the notes in ADR 0006 and ADR 0007.
- [x] M04.TASK02: Carry the new names through the twelve records of the four earlier specs, change names only, and add a dated note to the header of each (NFR-04). Reword rule 7 of the records guide in both copies to allow it.
- [x] M04.VAL01 (AC-08): Adopt a repository with the published 0.1.0 binary, create a recognized record set, then run the documented upgrade with a build stamped 0.2.0.
- [x] M04.CLOSE01: Run `make ci-full` and the three browser checks, and close the findings of the independent review.

## 6. Final Integrated Validation

- [x] Verify all eight acceptance criteria against the final working tree.
- [x] Confirm the documentation checks and that no retired word is left outside the upgrade guide.

## Evidence

- 2026-12-14 · Completed M01.TASK01, M01.VAL01, M01.VAL02, M01.VAL03, M01.VAL04, M01.CLOSE01 · local · working-diff · TestSpecIsCreatedOnce, TestSpecFlow, TestRecordsNeedAnExistingSpec, TestRequirementsJoinASpecThatHasNone, TestOneWordPerRecord, TestArtifactGrammar and TestShippedSkillOperations passed through scripts/go-test-nonempty.sh. Three mutants in creation (the dated ID no longer answering first, the refusal for absent requirements dropped, template options unchecked) each failed a test. Read the help of spec, requirements, research, plan and review.

- 2026-12-14 · Completed M02.TASK01, M02.VAL01, M02.VAL02, M02.CLOSE01 · local · working-diff · TestUpdateRemovesWhatTheHarnessNoLongerShips, TestUpdateNamesWhatItRemoves, TestFileChangedAfterPlanning, TestUpdateNeverRemovesAFileOfTheProject, TestManagedNamespace and TestCheckRefusesAManifestThatClaimsProjectFiles passed through the non-empty runner. A manifest accepting any path failed four tests, and dropping the guard for a file changed after planning failed its test. make test-upgrade passed with binaries stamped 0.0.1 and 0.0.2: the retired file was removed and a manifest claiming AGENTS.md was refused with --force.

- 2026-12-14 · Completed M03.TASK01, M03.VAL01, M03.CLOSE01 · local · working-diff · TestCheckAcceptsAHarnessFromAnEarlierRelease, TestCheckHoldsAReleaseToItsOwnManifest and TestSameRelease passed through the non-empty runner. Five mutants of the version gate (never exact, exact for any release, exact for dev, versions compared as strings, zero skills accepted) each failed a test. A harness written by the published 0.1.0 binary passed faber check from a build stamped 0.2.0 with 11 files to update, passed again after the update with 11 verified, and failed with exit 1 once a skill was deleted with its manifest entry.

- 2026-12-14 · Completed M04.TASK01, M04.VAL01 · local · working-diff · In a repository adopted with the published 0.1.0 binary and three recognized records, the update from a build stamped 0.2.0 removed faber-specify, the documented link block left 8 links and none dangling, and the documented rename returned requirements, plan and review to recognized. Before the rename faber status showed requirements absent and plan and review invalid, as the upgrade guide says. faber check passed before and after.

- 2026-12-14 · Completed M04.TASK02 · local · working-diff · Against d96b230 the twelve records of the four earlier specs differ in 63 lines besides the note, and the 43 distinct word changes are each a renamed term, command, path or test. Each record holds one dated Vocabulary line in its header and faber status reads all twelve as recognized. Two commands that a reviewer ran as spec new, which the first pass had turned into requirements new, are back as typed. No retired word is left in them. Rule 7 of the records guide is the same in both copies: TestSkillsCanonicalSync and TestHarnessPortableText passed, and make docs-check passed.

- 2026-12-14 · Completed M04.CLOSE01 · local · working diff G on d96b230 · make ci-full passed: golangci-lint 0 issues, coverage 91.3% against the 75% gate, make test-upgrade and govulncheck with no vulnerabilities. make test-mermaid, make test-adr and make test-comparison passed against a local documentation server on port 3105, and the comparison and harness pages were read at 1440 px. The independent review ended APPROVED in its seventh evaluation with no open findings: REV-001 to REV-021 are resolved.
