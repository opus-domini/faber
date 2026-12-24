<!-- faber:execution v8 en -->

# Execution — one word per record

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:884665d0c78c659d8a27f80b631241a573f4a62e8888119d63f2b08aa0e320e1
     plan.md sha256:e77f1f5e2270d231910f75566c0a8755cc7653bf1fdda3d4bf0c702cb44f5098 -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Name the unit and its records | 6 of 6 | — |
| M02: Let an update retire a file | 4 of 4 | — |
| M03: Hold a harness to the release its manifest names | 3 of 3 | — |
| M04: Teach the vocabulary and the upgrade | 4 of 4 | — |
| FINAL: Final Validation | 2 of 2 | — |

### M01: Name the unit and its records

- [x] M01.TASK01: Separate spec creation from adding individual records · [EV-001](#ev-001)
- [x] M01.VAL01 (AC-01): Verify spec identity and duplicate handling · [EV-001](#ev-001)
- [x] M01.VAL02 (AC-02): Run `TestRecordsNeedAnExistingSpec` · [EV-001](#ev-001)
- [x] M01.VAL03 (AC-03): Run `TestRequirementsJoinASpecThatHasNone` · [EV-001](#ev-001)
- [x] M01.VAL04 (AC-04): Run `TestOneWordPerRecord`, `TestArtifactGrammar` and `TestShippedSkillOperations` · [EV-001](#ev-001)
- [x] M01.CLOSE01: Read every help page of the record commands and carry the retired skill into M02 · [EV-001](#ev-001)

### M02: Let an update retire a file

- [x] M02.TASK01: Remove retired managed files during an update · [EV-002](#ev-002)
- [x] M02.VAL01 (AC-05): Run the tests of a file that the harness no longer ships · [EV-002](#ev-002)
- [x] M02.VAL02 (AC-06): Run the tests that keep the files of the project · [EV-002](#ev-002)
- [x] M02.CLOSE01: Run `make test-upgrade`, which repeats both cases with stamped binaries · [EV-002](#ev-002)

### M03: Hold a harness to the release its manifest names

- [x] M03.TASK01: Count what an earlier release lacks as outdated · [EV-003](#ev-003)
- [x] M03.VAL01 (AC-07): Check intact installations of earlier harness versions · [EV-003](#ev-003)
- [x] M03.CLOSE01: Check a harness of 0.1.0 with a build stamped 0.2.0 · [EV-003](#ev-003)

### M04: Teach the vocabulary and the upgrade

- [x] M04.TASK01: Align the skills and documentation with the new vocabulary · [EV-004](#ev-004)
- [x] M04.TASK02: Apply the new names to all twelve existing records · [EV-005](#ev-005)
- [x] M04.VAL01 (AC-08): Test the upgrade from the published 0.1.0 binary · [EV-004](#ev-004)
- [x] M04.CLOSE01: Run `make ci-full` and the three browser checks, and close the findings of the independent review · [EV-006](#ev-006)

### FINAL: Final Validation

- [x] FINAL01: Verify all eight acceptance criteria against the final working tree · [EV-007](#ev-007)
- [x] FINAL02: Confirm the documentation checks and that no retired word is left outside the upgrade guide · [EV-007](#ev-007)

## 2. Evidence

### EV-001

**Spec creation tests pass and three planted faults are each caught**

- **Recorded** 2026-12-14 on an uncommitted diff
- **Done** M01.TASK01
- **Passed** M01.VAL01–VAL04, M01.CLOSE01

TestSpecIsCreatedOnce, TestSpecFlow, TestRecordsNeedAnExistingSpec, TestRequirementsJoinASpecThatHasNone, TestOneWordPerRecord, TestArtifactGrammar and TestShippedSkillOperations passed through scripts/go-test-nonempty.sh.

Three mutants in creation (the dated ID no longer answering first, the refusal for absent requirements dropped, template options unchecked) each failed a test.

Read the help of spec, requirements, research, plan and review.

### EV-002

**Updates remove retired harness files and never touch the project's own**

- **Recorded** 2026-12-14 on an uncommitted diff
- **Done** M02.TASK01
- **Passed** M02.VAL01, M02.VAL02, M02.CLOSE01

TestUpdateRemovesWhatTheHarnessNoLongerShips, TestUpdateNamesWhatItRemoves, TestFileChangedAfterPlanning, TestUpdateNeverRemovesAFileOfTheProject, TestManagedNamespace and TestCheckRefusesAManifestThatClaimsProjectFiles passed through the non-empty runner. A manifest accepting any path failed four tests, and dropping the guard for a file changed after planning failed its test.

make test-upgrade passed with binaries stamped 0.0.1 and 0.0.2: the retired file was removed and a manifest claiming AGENTS.md was refused with --force.

### EV-003

**`faber check` accepts a harness written by an earlier release**

- **Recorded** 2026-12-14 on an uncommitted diff
- **Done** M03.TASK01
- **Passed** M03.VAL01, M03.CLOSE01

TestCheckAcceptsAHarnessFromAnEarlierRelease, TestCheckHoldsAReleaseToItsOwnManifest and TestSameRelease passed through the non-empty runner.

Five mutants of the version gate (never exact, exact for any release, exact for dev, versions compared as strings, zero skills accepted) each failed a test. A harness written by the published 0.1.0 binary passed faber check from a build stamped 0.2.0 with 11 files to update, passed again after the update with 11 verified, and failed with exit 1 once a skill was deleted with its manifest entry.

### EV-004

**A repository adopted with 0.1.0 updates and recognizes its records after the rename**

- **Recorded** 2026-12-14 on an uncommitted diff
- **Done** M04.TASK01
- **Passed** M04.VAL01

In a repository adopted with the published 0.1.0 binary and three recognized records, the update from a build stamped 0.2.0 removed faber-specify, the documented link block left 8 links and none dangling, and the documented rename returned requirements, plan and review to recognized.

Before the rename faber status showed requirements absent and plan and review invalid, as the upgrade guide says. faber check passed before and after.

### EV-005

**Earlier records use the new terms, with a vocabulary note in each header**

- **Recorded** 2026-12-14 on an uncommitted diff
- **Done** M04.TASK02

Against d96b230 the twelve records of the four earlier specs differ in 63 lines besides the note, and the 43 distinct word changes are each a renamed term, command, path or test.

Each record holds one dated Vocabulary line in its header and faber status reads all twelve as recognized.

Two commands that a reviewer ran as spec new, which the first pass had turned into requirements new, are back as typed.

No retired word is left in them.

Rule 7 of the records guide is the same in both copies: TestSkillsCanonicalSync and TestHarnessPortableText passed, and make docs-check passed.

### EV-006

**`make ci-full` and browser checks pass and review approves with no open finding**

- **Recorded** 2026-12-14 on working diff G on d96b230
- **Passed** M04.CLOSE01 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003), [REV-004](review.md#rev-004), [REV-005](review.md#rev-005), [REV-006](review.md#rev-006), [REV-007](review.md#rev-007), [REV-008](review.md#rev-008), [REV-009](review.md#rev-009), [REV-010](review.md#rev-010), [REV-011](review.md#rev-011), [REV-012](review.md#rev-012), [REV-013](review.md#rev-013), [REV-014](review.md#rev-014), [REV-015](review.md#rev-015), [REV-016](review.md#rev-016), [REV-017](review.md#rev-017), [REV-018](review.md#rev-018), [REV-019](review.md#rev-019), [REV-020](review.md#rev-020), [REV-021](review.md#rev-021))

make ci-full passed: golangci-lint 0 issues, coverage 91.3% against the 75% gate, make test-upgrade and govulncheck with no vulnerabilities.

make test-mermaid, make test-adr and make test-comparison passed against a local documentation server on port 3105, and the comparison and harness pages were read at 1440 px.

The independent review ended APPROVED in its seventh evaluation with no open findings: REV-001 to REV-021 are resolved.

### EV-007

**Old marks of the final items transcribed from the original plan**

- **Recorded** 2026-12-17 on 75cf984
- **Archived** FINAL01, FINAL02: Transcribed the checked FINAL items from the original plan. No new verification or per-item run is claimed.
