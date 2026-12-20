<!-- faber:plan v6 -->
# Implementation plan — Verified harness adoption

> Record · en · `specs/2026-12/12-verified-harness-adoption/plan.md`
> Requirements: `specs/2026-12/12-verified-harness-adoption/requirements.md`
> Vocabulary: updated on 2026-12-14 by `specs/2026-12/14-one-word-per-record`. Commands, files and tests carry their current names. Decisions, results, dates and line numbers are as first written.
> Execution: [checklist and history](execution.md), separated on 2026-12-17. Earlier line references refer to the plan at `75cf984`.

## 1. Executive Summary and Target State

Deliver the seven approved milestones on a dedicated branch. One command adopts a directory, protects the local workspace and verifies the result. Verification is local. Commits, installation, publication and remote CI are outside scope.

## 2. Architectural Decisions and Boundaries

### Decisions

#### DEC-02

**Keep writes inside the updater and the selected root**

- **Origin** Historical
- **Decided by** Unrecorded
- **Date** Unrecorded

Cobra selects the directory and renders typed results. The updater plans from one confined root and verifies with the audit package. Workspace policy owns ignore coverage and disposal. The portal and spec services keep their independent scope. No compatibility shims.

## 3. Impact on docs and ADRs

ADR 0004 records the adoption and workspace ownership decision. The adoption, upgrade, troubleshooting, architecture and CLI pages describe the single entry point and its guarantees.

## 4. Execution Strategy and Ordering

Guard destructive paths first, then share planning and verification, then protect the workspace. Exercise real Git checkouts, plain folders and concurrent writers. Finish with the integrated gates and an independent review of the working diff.

## 5. Implementation Milestones

### M01: Guard cleanup and invalid input

#### M01 Tasks

- M01.TASK01: Refuse blank targets, empty arguments and invalid commands before any write.

#### M01 Validations

- M01.VAL01 (AC-04): Run the negative CLI tests for usage errors and exit codes.

#### M01 Closure criteria

- M01.CLOSE01: Inspect the diff and the exit classes.

### M02: Share planning and verification

#### M02 Tasks

- M02.TASK01: Plan adoption and update from one confined root and verify each applied batch with the audit.

#### M02 Validations

- M02.VAL01 (AC-02): Exercise conflicts, partial writes, invalid baselines and version transitions.

#### M02 Closure criteria

- M02.CLOSE01: Inspect the diff and the report of interrupted batches.

### M03: Provision and protect the workspace

#### M03 Tasks

- M03.TASK01: Create and protect `.work/`, restrict ignore edits and confine cleanup.

#### M03 Validations

- M03.VAL01 (AC-03): Exercise real Git checkouts, plain folders, tracked material and concurrent attempts.

#### M03 Closure criteria

- M03.CLOSE01: Inspect the diff and confirm that team rules, notes and references survive.

### M04: Make adoption repeatable

#### M04 Tasks

- M04.TASK01: Make `faber init` the single entry point, with a preview and an idempotent repeat.

#### M04 Validations

- M04.VAL01 (AC-01): Test the first run, the repeat, the preview and explicit languages in an empty directory.

#### M04 Closure criteria

- M04.CLOSE01: Inspect the diff and the installer path.

### M05: Unify targeting, errors and output

#### M05 Tasks

- M05.TASK01: Select the project with `-C` in every command and return typed errors in text and JSON.

#### M05 Validations

- M05.VAL01 (AC-04): Test project selection, the JSON envelope and the human output of each operation.

#### M05 Closure criteria

- M05.CLOSE01: Inspect the diff and the command help.

### M06: Drafts and the optional portal

#### M06 Tasks

- M06.TASK01: Compose draft IDs, recover an interrupted portal installation and verify navigation.

#### M06 Validations

- M06.VAL01 (AC-05): Test draft addressing, template languages, portal recovery and an existing site.

#### M06 Closure criteria

- M06.CLOSE01: Inspect the diff and confirm the portal stays optional.

### M07: Documentation, skills and installer

#### M07 Tasks

- M07.TASK01: Align the examples, skills, installer, architecture documentation and ADR 0004 with the commands.

#### M07 Validations

- M07.VAL01 (AC-06): Run the published walkthrough in a blank directory and the documentation contracts.

#### M07 Closure criteria

- M07.CLOSE01: Inspect the rendered adoption and architecture pages.

## 6. Final Integrated Validation

### Local

- FINAL01: Run `make ci-fast`, `make ci-full` and `make fuzz` on the complete working diff.
- FINAL02: Review the working diff independently and resolve every finding.
