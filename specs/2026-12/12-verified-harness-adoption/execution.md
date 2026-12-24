<!-- faber:execution v8 en -->

# Execution — verified harness adoption

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:ae4ba9a1c1b4474cf299036619ab5845b1ccafefa34e091b2faccba21fd1b9d4
     plan.md sha256:0a3631b6998e129b44ceabe54e05360e689dd720295c77e55f8abbbc9486add3 -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Guard cleanup and invalid input | 3 of 3 | — |
| M02: Share planning and verification | 3 of 3 | — |
| M03: Provision and protect the workspace | 3 of 3 | — |
| M04: Make adoption repeatable | 3 of 3 | — |
| M05: Unify targeting, errors and output | 3 of 3 | — |
| M06: Drafts and the optional portal | 3 of 3 | — |
| M07: Documentation, skills and installer | 3 of 3 | — |
| FINAL: Final Validation | 2 of 2 | — |

### M01: Guard cleanup and invalid input

- [x] M01.TASK01: Refuse blank targets, empty arguments and invalid commands before any write · [EV-008](#ev-008)
- [x] M01.VAL01 (AC-04): Run the negative CLI tests for usage errors and exit codes · [EV-008](#ev-008)
- [x] M01.CLOSE01: Inspect the diff and the exit classes · [EV-008](#ev-008)

### M02: Share planning and verification

- [x] M02.TASK01: Plan adoption and update from one confined root and verify each applied batch with the audit · [EV-009](#ev-009)
- [x] M02.VAL01 (AC-02): Exercise conflicts, partial writes, invalid baselines and version transitions · [EV-009](#ev-009)
- [x] M02.CLOSE01: Inspect the diff and the report of interrupted batches · [EV-009](#ev-009)

### M03: Provision and protect the workspace

- [x] M03.TASK01: Create and protect `.work/`, restrict ignore edits and confine cleanup · [EV-010](#ev-010)
- [x] M03.VAL01 (AC-03): Exercise real Git checkouts, plain folders, tracked material and concurrent attempts · [EV-010](#ev-010)
- [x] M03.CLOSE01: Inspect the diff and confirm that team rules, notes and references survive · [EV-010](#ev-010)

### M04: Make adoption repeatable

- [x] M04.TASK01: Make `faber init` the single entry point, with a preview and an idempotent repeat · [EV-011](#ev-011)
- [x] M04.VAL01 (AC-01): Test the first run, the repeat, the preview and explicit languages in an empty directory · [EV-011](#ev-011)
- [x] M04.CLOSE01: Inspect the diff and the installer path · [EV-011](#ev-011)

### M05: Unify targeting, errors and output

- [x] M05.TASK01: Select the project with `-C` in every command and return typed errors in text and JSON · [EV-012](#ev-012)
- [x] M05.VAL01 (AC-04): Test project selection, the JSON envelope and the human output of each operation · [EV-012](#ev-012)
- [x] M05.CLOSE01: Inspect the diff and the command help · [EV-012](#ev-012)

### M06: Drafts and the optional portal

- [x] M06.TASK01: Compose draft IDs, recover an interrupted portal installation and verify navigation · [EV-013](#ev-013)
- [x] M06.VAL01 (AC-05): Test draft addressing, template languages, portal recovery and an existing site · [EV-013](#ev-013)
- [x] M06.CLOSE01: Inspect the diff and confirm the portal stays optional · [EV-013](#ev-013)

### M07: Documentation, skills and installer

- [x] M07.TASK01: Align the examples, skills, installer, architecture documentation and ADR 0004 with the commands · [EV-014](#ev-014)
- [x] M07.VAL01 (AC-06): Run the published walkthrough in a blank directory and the documentation contracts · [EV-014](#ev-014)
- [x] M07.CLOSE01: Inspect the rendered adoption and architecture pages · [EV-014](#ev-014)

### FINAL: Final Validation

- [x] FINAL01: Run `make ci-fast`, `make ci-full` and `make fuzz` on the complete working diff · [EV-015](#ev-015)
- [x] FINAL02: Review the working diff independently and resolve every finding · [EV-015](#ev-015)

## 2. Evidence

### EV-001

**`make ci-fast` passes for the first five milestones**

- **Recorded** 2026-12-12 on an uncommitted diff
- **Observed** M01–M05: M01 to M05: `make ci-fast` passed, including `TestWorkClean`, `TestMachineErrors`, `TestInterruptedBatch`, `TestReadOnlyDestination`, `TestAdoptionGitPolicy`, `TestGitMaterial`, `TestConcurrentPolicyEdit`, `TestIndependentAdoption`, `TestInstallerWalkthrough` and `TestUnifiedProjectSelection`.

### EV-002

**The optional portal is verified with its recovery and report tests**

- **Recorded** 2026-12-12 on an uncommitted diff
- **Observed** M06: M06: `TestSpecFlow`, `TestOperationReports`, `TestExistingSite` and `TestPortalRecovery` passed. Verified the optional portal with `bin/faber docs check`.

### EV-003

**Conflicting files stop adoption, and retries pass once they are moved**

- **Recorded** 2026-12-12 on an uncommitted diff
- **Observed** M07: M07: The documentation contracts and `make test-adr test-mermaid` passed. Inspected the adoption and architecture pages on desktop. A conflicting specs guide and a root coverage file each stopped adoption with exit 1. After moving the files elsewhere, both retries passed.

### EV-004

**The first review's findings are fixed and `make ci-fast` passes**

- **Recorded** 2026-12-12 on working diff A
- **Observed** FINAL ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003), [REV-004](review.md#rev-004), [REV-005](review.md#rev-005), [REV-006](review.md#rev-006), [REV-007](review.md#rev-007), [REV-008](review.md#rev-008))

Final validation, first independent review: The reviewer opened REV-001 through REV-008.

After the fixes, `make ci-fast` passed with 86.7% coverage.

New checks include `TestPhysicalProjectSelection`, `TestUpdateRestoresExecutableBitAndRejectsAncestorSymlinkTwoPhase`, `TestProtectionChangedBeforeProvisioning`, `TestWriterLock`, `TestGitExclusions`, `TestVersionFormats`, `TestUsageWithoutAdoption` and `TestTargetedHints`.

### EV-005

**Seven findings closed, and directory-only Git exceptions are now checked too**

- **Recorded** 2026-12-12 on working diff B
- **Observed** FINAL ([REV-003](review.md#rev-003))

Final validation, second independent review: Seven findings closed. REV-003 also required checking directory-only Git exceptions before the directory exists.

The next `make ci-fast` passed with 86.5% coverage, including `TestInheritGitExceptions`, `TestUnrelatedInheritedExclusions` and `TestPreserveCaseInsensitivePolicy`.

Preview and application both preserve conflicting policy files and leave the index untouched.

### EV-006

**The third independent review approves after all eight findings are resolved**

- **Recorded** 2026-12-12 on working diff C
- **Observed** FINAL

Final validation, third independent review: The [independent review](review.md) approved AC-01 through AC-06 after 28 Git policy scenarios.

All eight findings are resolved. `make ci-full` passed with 86.5% coverage, the upgrade checks and no reported vulnerabilities. `make fuzz`, `make test-adr test-mermaid` and `bin/faber docs check` passed.

### EV-007

**Concurrent and repeated adoption behave safely in a real monorepo**

- **Recorded** 2026-12-12 on working diff C
- **Observed** FINAL

Final validation, local operation: In a real monorepo, 12 concurrent processes yielded one writer and 11 lock refusals.

Repeating adoption preserved contents, permissions, inodes and modification times.

The generated portal served HTTP 200 over loopback and stopped cleanly on SIGINT.

Linux amd64 was exercised locally.

Linux arm64 and macOS amd64 and arm64 were cross-compiled only.

### EV-008

**Old marks of the first milestone transcribed**

- **Recorded** 2026-12-17 on 75cf984
- **Archived** M01.TASK01, M01.VAL01, M01.CLOSE01: Transcribed the checked M01 items from the original plan. [EV-001](#ev-001) covers M01 through M05 together. No new verification or per-item run is claimed.

### EV-009

**Old marks of the second milestone transcribed**

- **Recorded** 2026-12-17 on 75cf984
- **Archived** M02.TASK01, M02.VAL01, M02.CLOSE01: Transcribed the checked M02 items from the original plan. [EV-001](#ev-001) covers M01 through M05 together. No new verification or per-item run is claimed.

### EV-010

**Old marks of the third milestone transcribed**

- **Recorded** 2026-12-17 on 75cf984
- **Archived** M03.TASK01, M03.VAL01, M03.CLOSE01: Transcribed the checked M03 items from the original plan. [EV-001](#ev-001) covers M01 through M05 together. No new verification or per-item run is claimed.

### EV-011

**Old marks of the fourth milestone transcribed**

- **Recorded** 2026-12-17 on 75cf984
- **Archived** M04.TASK01, M04.VAL01, M04.CLOSE01: Transcribed the checked M04 items from the original plan. [EV-001](#ev-001) covers M01 through M05 together. No new verification or per-item run is claimed.

### EV-012

**Old marks of the fifth milestone transcribed**

- **Recorded** 2026-12-17 on 75cf984
- **Archived** M05.TASK01, M05.VAL01, M05.CLOSE01: Transcribed the checked M05 items from the original plan. [EV-001](#ev-001) covers M01 through M05 together. No new verification or per-item run is claimed.

### EV-013

**Old marks of the sixth milestone transcribed**

- **Recorded** 2026-12-17 on 75cf984
- **Archived** M06.TASK01, M06.VAL01, M06.CLOSE01: Transcribed the checked M06 items from the original plan. No new verification or per-item run is claimed.

### EV-014

**Old marks of the seventh milestone transcribed**

- **Recorded** 2026-12-17 on 75cf984
- **Archived** M07.TASK01, M07.VAL01, M07.CLOSE01: Transcribed the checked M07 items from the original plan. No new verification or per-item run is claimed.

### EV-015

**Old marks of final validation transcribed**

- **Recorded** 2026-12-17 on 75cf984
- **Archived** FINAL01, FINAL02: Transcribed the checked FINAL items from the original plan. No new verification or per-item run is claimed.
