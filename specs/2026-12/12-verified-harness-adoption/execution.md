<!-- faber:execution v7 en -->
# Execution — verified harness adoption

- **Plan** [plan.md](plan.md)
- **Requirements** [requirements.md](requirements.md)

<!-- faber:baseline
     plan.md sha256:3efcd75028f26408c544a3a3c2fa92cea25256fc689305f4bad09e260cdc988e
     requirements.md sha256:b640fe686acd383dd018afedfdfbef76e83de485c52ca7d2127d3567339f3bd3 -->

## M01: Guard cleanup and invalid input

### Tasks

- [x] [M01.TASK01](plan.md#m01-tasks) Refuse blank targets, empty arguments and invalid commands before any write.

### Validations

- [x] [M01.VAL01](plan.md#m01-validations) Run the negative CLI tests for usage errors and exit codes. (AC-04)

### Closure criteria

- [x] [M01.CLOSE01](plan.md#m01-closure-criteria) Inspect the diff and the exit classes.

### Evidence

#### EV-001

**Observed** `M01`, `M02`, `M03`, `M04`, `M05`

_2026-12-12 · local · working diff_

M01 to M05: `make ci-fast` passed, including `TestWorkClean`, `TestMachineErrors`, `TestInterruptedBatch`, `TestReadOnlyDestination`, `TestAdoptionGitPolicy`, `TestGitMaterial`, `TestConcurrentPolicyEdit`, `TestIndependentAdoption`, `TestInstallerWalkthrough` and `TestUnifiedProjectSelection`.

#### EV-008

**Archived** `M01.TASK01`, `M01.VAL01`, `M01.CLOSE01`

_2026-12-17 · archive · 75cf984_

Transcribed the checked M01 items from the original plan. [EV-001](execution.md#ev-001) covers M01 through M05 together. No new verification or per-item run is claimed.

## M02: Share planning and verification

### Tasks

- [x] [M02.TASK01](plan.md#m02-tasks) Plan adoption and update from one confined root and verify each applied batch with the audit.

### Validations

- [x] [M02.VAL01](plan.md#m02-validations) Exercise conflicts, partial writes, invalid baselines and version transitions. (AC-02)

### Closure criteria

- [x] [M02.CLOSE01](plan.md#m02-closure-criteria) Inspect the diff and the report of interrupted batches.

### Evidence

#### EV-009

**Archived** `M02.TASK01`, `M02.VAL01`, `M02.CLOSE01`

_2026-12-17 · archive · 75cf984_

Transcribed the checked M02 items from the original plan. [EV-001](execution.md#ev-001) covers M01 through M05 together. No new verification or per-item run is claimed.

## M03: Provision and protect the workspace

### Tasks

- [x] [M03.TASK01](plan.md#m03-tasks) Create and protect `.work/`, restrict ignore edits and confine cleanup.

### Validations

- [x] [M03.VAL01](plan.md#m03-validations) Exercise real Git checkouts, plain folders, tracked material and concurrent attempts. (AC-03)

### Closure criteria

- [x] [M03.CLOSE01](plan.md#m03-closure-criteria) Inspect the diff and confirm that team rules, notes and references survive.

### Evidence

#### EV-010

**Archived** `M03.TASK01`, `M03.VAL01`, `M03.CLOSE01`

_2026-12-17 · archive · 75cf984_

Transcribed the checked M03 items from the original plan. [EV-001](execution.md#ev-001) covers M01 through M05 together. No new verification or per-item run is claimed.

## M04: Make adoption repeatable

### Tasks

- [x] [M04.TASK01](plan.md#m04-tasks) Make `faber init` the single entry point, with a preview and an idempotent repeat.

### Validations

- [x] [M04.VAL01](plan.md#m04-validations) Test the first run, the repeat, the preview and explicit languages in an empty directory. (AC-01)

### Closure criteria

- [x] [M04.CLOSE01](plan.md#m04-closure-criteria) Inspect the diff and the installer path.

### Evidence

#### EV-011

**Archived** `M04.TASK01`, `M04.VAL01`, `M04.CLOSE01`

_2026-12-17 · archive · 75cf984_

Transcribed the checked M04 items from the original plan. [EV-001](execution.md#ev-001) covers M01 through M05 together. No new verification or per-item run is claimed.

## M05: Unify targeting, errors and output

### Tasks

- [x] [M05.TASK01](plan.md#m05-tasks) Select the project with `-C` in every command and return typed errors in text and JSON.

### Validations

- [x] [M05.VAL01](plan.md#m05-validations) Test project selection, the JSON envelope and the human output of each operation. (AC-04)

### Closure criteria

- [x] [M05.CLOSE01](plan.md#m05-closure-criteria) Inspect the diff and the command help.

### Evidence

#### EV-012

**Archived** `M05.TASK01`, `M05.VAL01`, `M05.CLOSE01`

_2026-12-17 · archive · 75cf984_

Transcribed the checked M05 items from the original plan. [EV-001](execution.md#ev-001) covers M01 through M05 together. No new verification or per-item run is claimed.

## M06: Drafts and the optional portal

### Tasks

- [x] [M06.TASK01](plan.md#m06-tasks) Compose draft IDs, recover an interrupted portal installation and verify navigation.

### Validations

- [x] [M06.VAL01](plan.md#m06-validations) Test draft addressing, template languages, portal recovery and an existing site. (AC-05)

### Closure criteria

- [x] [M06.CLOSE01](plan.md#m06-closure-criteria) Inspect the diff and confirm the portal stays optional.

### Evidence

#### EV-002

**Observed**

_2026-12-12 · local · working diff_

M06: `TestSpecFlow`, `TestOperationReports`, `TestExistingSite` and `TestPortalRecovery` passed. Verified the optional portal with `bin/faber docs check`.

#### EV-013

**Archived** `M06.TASK01`, `M06.VAL01`, `M06.CLOSE01`

_2026-12-17 · archive · 75cf984_

Transcribed the checked M06 items from the original plan. No new verification or per-item run is claimed.

## M07: Documentation, skills and installer

### Tasks

- [x] [M07.TASK01](plan.md#m07-tasks) Align the examples, skills, installer, architecture documentation and ADR 0004 with the commands.

### Validations

- [x] [M07.VAL01](plan.md#m07-validations) Run the published walkthrough in a blank directory and the documentation contracts. (AC-06)

### Closure criteria

- [x] [M07.CLOSE01](plan.md#m07-closure-criteria) Inspect the rendered adoption and architecture pages.

### Evidence

#### EV-003

**Observed**

_2026-12-12 · local · working diff_

M07: The documentation contracts and `make test-adr test-mermaid` passed. Inspected the adoption and architecture pages on desktop. A conflicting specs guide and a root coverage file each stopped adoption with exit 1. After moving the files elsewhere, both retries passed.

#### EV-014

**Archived** `M07.TASK01`, `M07.VAL01`, `M07.CLOSE01`

_2026-12-17 · archive · 75cf984_

Transcribed the checked M07 items from the original plan. No new verification or per-item run is claimed.

## FINAL: Final Integrated Validation

### Local

- [x] [FINAL01](plan.md#local) Run `make ci-fast`, `make ci-full` and `make fuzz` on the complete working diff.
- [x] [FINAL02](plan.md#local) Review the working diff independently and resolve every finding.

### Evidence

#### EV-004

**Observed**

_2026-12-12 · local · working diff A_

**Findings** REV-001, REV-002, REV-003, REV-004, REV-005, REV-006, REV-007, REV-008

Final validation, first independent review: The reviewer opened REV-001 through REV-008.

After the fixes, `make ci-fast` passed with 86.7% coverage.

New checks include `TestPhysicalProjectSelection`, `TestUpdateRestoresExecutableBitAndRejectsAncestorSymlinkTwoPhase`, `TestProtectionChangedBeforeProvisioning`, `TestWriterLock`, `TestGitExclusions`, `TestVersionFormats`, `TestUsageWithoutAdoption` and `TestTargetedHints`.

#### EV-005

**Observed**

_2026-12-12 · local · working diff B_

**Findings** REV-003

Final validation, second independent review: Seven findings closed. REV-003 also required checking directory-only Git exceptions before the directory exists.

The next `make ci-fast` passed with 86.5% coverage, including `TestInheritGitExceptions`, `TestUnrelatedInheritedExclusions` and `TestPreserveCaseInsensitivePolicy`.

Preview and application both preserve conflicting policy files and leave the index untouched.

#### EV-006

**Observed**

_2026-12-12 · local · working diff C_

Final validation, third independent review: The [independent review](review.md) approved AC-01 through AC-06 after 28 Git policy scenarios.

All eight findings are resolved. `make ci-full` passed with 86.5% coverage, the upgrade checks and no reported vulnerabilities. `make fuzz`, `make test-adr test-mermaid` and `bin/faber docs check` passed.

#### EV-007

**Observed**

_2026-12-12 · local · working diff C_

Final validation, local operation: In a real monorepo, 12 concurrent processes yielded one writer and 11 lock refusals.

Repeating adoption preserved contents, permissions, inodes and modification times.

The generated portal served HTTP 200 over loopback and stopped cleanly on SIGINT.

Linux amd64 was exercised locally.

Linux arm64 and macOS amd64 and arm64 were cross-compiled only.

#### EV-015

**Archived** `FINAL01`, `FINAL02`

_2026-12-17 · archive · 75cf984_

Transcribed the checked FINAL items from the original plan. No new verification or per-item run is claimed.
