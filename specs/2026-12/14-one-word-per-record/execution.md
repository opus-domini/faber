<!-- faber:execution v7 en -->
# Execution — one word per record

- **Plan** [plan.md](plan.md)
- **Requirements** [requirements.md](requirements.md)

<!-- faber:baseline
     plan.md sha256:3cd871b3ab8d018c3ae47a88df2a2a81b65d33c39323e941ae0a7cba021da7d2
     requirements.md sha256:4c591b94fec270fae7f7a9d564a9ea0b7cf885f2958011be8b45bc3058f0fa1e -->

## M01: Name the unit and its records

### Tasks

- [x] [M01.TASK01](plan.md#m01-tasks) Separate spec creation from adding individual records.

### Validations

- [x] [M01.VAL01](plan.md#m01-validations) Verify spec identity and duplicate handling. (AC-01)
- [x] [M01.VAL02](plan.md#m01-validations) Run `TestRecordsNeedAnExistingSpec`: a slug one letter short fails for all four records and the status listing does not change. (AC-02)
- [x] [M01.VAL03](plan.md#m01-validations) Run `TestRequirementsJoinASpecThatHasNone`: every refusal names the next command and the draft is written once. (AC-03)
- [x] [M01.VAL04](plan.md#m01-validations) Run `TestOneWordPerRecord`, `TestArtifactGrammar` and `TestShippedSkillOperations`. (AC-04)

### Closure criteria

- [x] [M01.CLOSE01](plan.md#m01-closure-criteria) Read every help page of the record commands and carry the retired skill into M02.

### Evidence

#### EV-001

**Completed** `M01.TASK01`, `M01.VAL01`, `M01.VAL02`, `M01.VAL03`, `M01.VAL04`, `M01.CLOSE01`

_2026-12-14 · local · working-diff_

TestSpecIsCreatedOnce, TestSpecFlow, TestRecordsNeedAnExistingSpec, TestRequirementsJoinASpecThatHasNone, TestOneWordPerRecord, TestArtifactGrammar and TestShippedSkillOperations passed through scripts/go-test-nonempty.sh.

Three mutants in creation (the dated ID no longer answering first, the refusal for absent requirements dropped, template options unchecked) each failed a test.

Read the help of spec, requirements, research, plan and review.

## M02: Let an update retire a file

### Tasks

- [x] [M02.TASK01](plan.md#m02-tasks) Remove retired managed files during an update.

### Validations

- [x] [M02.VAL01](plan.md#m02-validations) Run `TestUpdateRemovesWhatTheHarnessNoLongerShips`, `TestUpdateNamesWhatItRemoves` and `TestFileChangedAfterPlanning`. (AC-05)
- [x] [M02.VAL02](plan.md#m02-validations) Run `TestUpdateNeverRemovesAFileOfTheProject`, `TestManagedNamespace` and `TestCheckRefusesAManifestThatClaimsProjectFiles`. (AC-06)

### Closure criteria

- [x] [M02.CLOSE01](plan.md#m02-closure-criteria) Run `make test-upgrade`, which repeats both cases with stamped binaries.

### Evidence

#### EV-002

**Completed** `M02.TASK01`, `M02.VAL01`, `M02.VAL02`, `M02.CLOSE01`

_2026-12-14 · local · working-diff_

TestUpdateRemovesWhatTheHarnessNoLongerShips, TestUpdateNamesWhatItRemoves, TestFileChangedAfterPlanning, TestUpdateNeverRemovesAFileOfTheProject, TestManagedNamespace and TestCheckRefusesAManifestThatClaimsProjectFiles passed through the non-empty runner. A manifest accepting any path failed four tests, and dropping the guard for a file changed after planning failed its test.

make test-upgrade passed with binaries stamped 0.0.1 and 0.0.2: the retired file was removed and a manifest claiming AGENTS.md was refused with --force.

## M03: Hold a harness to the release its manifest names

### Tasks

- [x] [M03.TASK01](plan.md#m03-tasks) Count what an earlier release lacks as outdated, and fail any difference once the manifest names the release of the binary.

### Validations

- [x] [M03.VAL01](plan.md#m03-validations) Check intact installations of earlier harness versions. (AC-07)

### Closure criteria

- [x] [M03.CLOSE01](plan.md#m03-closure-criteria) Check a harness written by the published 0.1.0 binary with a build stamped 0.2.0, before and after the update.

### Evidence

#### EV-003

**Completed** `M03.TASK01`, `M03.VAL01`, `M03.CLOSE01`

_2026-12-14 · local · working-diff_

TestCheckAcceptsAHarnessFromAnEarlierRelease, TestCheckHoldsAReleaseToItsOwnManifest and TestSameRelease passed through the non-empty runner.

Five mutants of the version gate (never exact, exact for any release, exact for dev, versions compared as strings, zero skills accepted) each failed a test. A harness written by the published 0.1.0 binary passed faber check from a build stamped 0.2.0 with 11 files to update, passed again after the update with 11 verified, and failed with exit 1 once a skill was deleted with its manifest entry.

## M04: Teach the vocabulary and the upgrade

### Tasks

- [x] [M04.TASK01](plan.md#m04-tasks) Align the skills and documentation with the new vocabulary.
- [x] [M04.TASK02](plan.md#m04-tasks) Apply the new names to all twelve existing records.

### Validations

- [x] [M04.VAL01](plan.md#m04-validations) Test the upgrade from the published 0.1.0 binary. (AC-08)

### Closure criteria

- [x] [M04.CLOSE01](plan.md#m04-closure-criteria) Run `make ci-full` and the three browser checks, and close the findings of the independent review.

### Evidence

#### EV-004

**Completed** `M04.TASK01`, `M04.VAL01`

_2026-12-14 · local · working-diff_

In a repository adopted with the published 0.1.0 binary and three recognized records, the update from a build stamped 0.2.0 removed faber-specify, the documented link block left 8 links and none dangling, and the documented rename returned requirements, plan and review to recognized.

Before the rename faber status showed requirements absent and plan and review invalid, as the upgrade guide says. faber check passed before and after.

#### EV-005

**Completed** `M04.TASK02`

_2026-12-14 · local · working-diff_

Against d96b230 the twelve records of the four earlier specs differ in 63 lines besides the note, and the 43 distinct word changes are each a renamed term, command, path or test.

Each record holds one dated Vocabulary line in its header and faber status reads all twelve as recognized.

Two commands that a reviewer ran as spec new, which the first pass had turned into requirements new, are back as typed.

No retired word is left in them.

Rule 7 of the records guide is the same in both copies: TestSkillsCanonicalSync and TestHarnessPortableText passed, and make docs-check passed.

#### EV-006

**Completed** `M04.CLOSE01`

_2026-12-14 · local · working diff G on d96b230_

**Findings** REV-001, REV-002, REV-003, REV-004, REV-005, REV-006, REV-007, REV-008, REV-009, REV-010, REV-011, REV-012, REV-013, REV-014, REV-015, REV-016, REV-017, REV-018, REV-019, REV-020, REV-021

make ci-full passed: golangci-lint 0 issues, coverage 91.3% against the 75% gate, make test-upgrade and govulncheck with no vulnerabilities.

make test-mermaid, make test-adr and make test-comparison passed against a local documentation server on port 3105, and the comparison and harness pages were read at 1440 px.

The independent review ended APPROVED in its seventh evaluation with no open findings: REV-001 to REV-021 are resolved.

## FINAL: Final Integrated Validation

### Local

- [x] [FINAL01](plan.md#local) Verify all eight acceptance criteria against the final working tree.
- [x] [FINAL02](plan.md#local) Confirm the documentation checks and that no retired word is left outside the upgrade guide.

### Evidence

#### EV-007

**Archived** `FINAL01`, `FINAL02`

_2026-12-17 · archive · 75cf984_

Transcribed the checked FINAL items from the original plan. No new verification or per-item run is claimed.
