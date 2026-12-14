<!-- faber:plan v1 -->
# Implementation plan — Verified harness adoption

> Requirements: `specs/2026-12/12-verified-harness-adoption/requirements.md`
> Vocabulary: updated on 2026-12-14 by `specs/2026-12/14-one-word-per-record`. Commands, files and tests carry their current names. Decisions, results, dates and line numbers are as first written.

## 1. Executive Summary and Target State

Deliver the seven approved milestones on a dedicated branch. One command adopts a directory, protects the local workspace and verifies the result. Verification is local. Commits, installation, publication and remote CI are outside scope.

## 2. Architectural Decisions and Boundaries

Cobra selects the directory and renders typed results. The updater plans from one confined root and verifies with the audit package. Workspace policy owns ignore coverage and disposal. The portal and spec services keep their independent scope. No compatibility shims.

## 3. Impact on docs and ADRs

ADR 0004 records the adoption and workspace ownership decision. The adoption, upgrade, troubleshooting, architecture and CLI pages describe the single entry point and its guarantees.

## 4. Execution Strategy and Ordering

Guard destructive paths first, then share planning and verification, then protect the workspace. Exercise real Git checkouts, plain folders and concurrent writers. Finish with the integrated gates and an independent review of the working diff.

## 5. Implementation Milestones

### M01: Guard cleanup and invalid input

- [x] M01.TASK01: Refuse blank targets, empty arguments and invalid commands before any write.
- [x] M01.VAL01 (AC-04): Run the negative CLI tests for usage errors and exit codes.
- [x] M01.CLOSE01: Inspect the diff and the exit classes.

### M02: Share planning and verification

- [x] M02.TASK01: Plan adoption and update from one confined root and verify each applied batch with the audit.
- [x] M02.VAL01 (AC-02): Exercise conflicts, partial writes, invalid baselines and version transitions.
- [x] M02.CLOSE01: Inspect the diff and the report of interrupted batches.

### M03: Provision and protect the workspace

- [x] M03.TASK01: Create and protect `.work/`, restrict ignore edits and confine cleanup.
- [x] M03.VAL01 (AC-03): Exercise real Git checkouts, plain folders, tracked material and concurrent attempts.
- [x] M03.CLOSE01: Inspect the diff and confirm that team rules, notes and references survive.

### M04: Make adoption repeatable

- [x] M04.TASK01: Make `faber init` the single entry point, with a preview and an idempotent repeat.
- [x] M04.VAL01 (AC-01): Test the first run, the repeat, the preview and explicit languages in an empty directory.
- [x] M04.CLOSE01: Inspect the diff and the installer path.

### M05: Unify targeting, errors and output

- [x] M05.TASK01: Select the project with `-C` in every command and return typed errors in text and JSON.
- [x] M05.VAL01 (AC-04): Test project selection, the JSON envelope and the human output of each operation.
- [x] M05.CLOSE01: Inspect the diff and the command help.

### M06: Drafts and the optional portal

- [x] M06.TASK01: Compose draft IDs, recover an interrupted portal installation and verify navigation.
- [x] M06.VAL01 (AC-05): Test draft addressing, template languages, portal recovery and an existing site.
- [x] M06.CLOSE01: Inspect the diff and confirm the portal stays optional.

### M07: Documentation, skills and installer

- [x] M07.TASK01: Align the examples, skills, installer, architecture documentation and ADR 0004 with the commands.
- [x] M07.VAL01 (AC-06): Run the published walkthrough in a blank directory and the documentation contracts.
- [x] M07.CLOSE01: Inspect the rendered adoption and architecture pages.

## 6. Final Integrated Validation

- [x] Run `make ci-fast`, `make ci-full` and `make fuzz` on the complete working diff.
- [x] Review the working diff independently and resolve every finding.

## Evidence

- 2026-12-12 · M01 to M05 · local · working diff · `make ci-fast` passed, including `TestWorkClean`, `TestMachineErrors`, `TestInterruptedBatch`, `TestReadOnlyDestination`, `TestAdoptionGitPolicy`, `TestGitMaterial`, `TestConcurrentPolicyEdit`, `TestIndependentAdoption`, `TestInstallerWalkthrough` and `TestUnifiedProjectSelection`.

- 2026-12-12 · M06 · local · working diff · `TestSpecFlow`, `TestOperationReports`, `TestExistingSite` and `TestPortalRecovery` passed. Verified the optional portal with `bin/faber docs check`.

- 2026-12-12 · M07 · local · working diff · The documentation contracts and `make test-adr test-mermaid` passed. Inspected the adoption and architecture pages on desktop. A conflicting specs guide and a root coverage file each stopped adoption with exit 1. After moving the files elsewhere, both retries passed.

- 2026-12-12 · Final validation, first independent review · local · working diff A · The reviewer opened REV-001 through REV-008. After the fixes, `make ci-fast` passed with 86.7% coverage. New checks include `TestPhysicalProjectSelection`, `TestUpdateRestoresExecutableBitAndRejectsAncestorSymlinkTwoPhase`, `TestProtectionChangedBeforeProvisioning`, `TestWriterLock`, `TestGitExclusions`, `TestVersionFormats`, `TestUsageWithoutAdoption` and `TestTargetedHints`.

- 2026-12-12 · Final validation, second independent review · local · working diff B · Seven findings closed. REV-003 also required checking directory-only Git exceptions before the directory exists. The next `make ci-fast` passed with 86.5% coverage, including `TestInheritGitExceptions`, `TestUnrelatedInheritedExclusions` and `TestPreserveCaseInsensitivePolicy`. Preview and application both preserve conflicting policy files and leave the index untouched.

- 2026-12-12 · Final validation, third independent review · local · working diff C · The [independent review](review.md) approved AC-01 through AC-06 after 28 Git policy scenarios. All eight findings are resolved. `make ci-full` passed with 86.5% coverage, the upgrade checks and no reported vulnerabilities. `make fuzz`, `make test-adr test-mermaid` and `bin/faber docs check` passed.

- 2026-12-12 · Final validation, local operation · local · working diff C · In a real monorepo, 12 concurrent processes yielded one writer and 11 lock refusals. Repeating adoption preserved contents, permissions, inodes and modification times. The generated portal served HTTP 200 over loopback and stopped cleanly on SIGINT. Linux amd64 was exercised locally. Linux arm64 and macOS amd64 and arm64 were cross-compiled only.
