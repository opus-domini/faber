<!-- faber:requirements v6 -->
# Requirements — Verified harness adoption

> Record · en · `specs/2026-12/12-verified-harness-adoption/requirements.md`
> Track: architectural
> Decision: The plan records approval for seven local milestones.
> Destination: `specs/2026-12/12-verified-harness-adoption/requirements.md`
> Vocabulary: updated on 2026-12-14 by `specs/2026-12/14-one-word-per-record`. Commands, files and tests carry their current names. Decisions, results, dates and line numbers are as first written.
> Scope references added on 2026-12-18. The original decisions, evidence and line citations describe the records at the time of the work.

## 1. Summary and Problem

An engineer should be able to adopt the workflow with one command and trust the outcome.

## 2. Current Context (Repository Evidence)

Installing the shared files is not enough to trust an adoption. `init` can report success before the repository checks pass. A preview can hide pending work. Ignoring `.work/` cannot protect files that Git already tracks. A blank or ambiguous project selector can point cleanup at the wrong checkout.

## 3. Goals

- G-01: Protect existing work, keep the normal path short and give people, agents and scripts the same predictable result.

## 4. Out of Scope (Non-Goals)

- NG-01: Installing toolchains, executing application code, replacing team policy, publishing releases and granting approvals.

## 5. Functional Requirements

- FR-01 (G-01): Adopt an existing folder, protect the local workspace and verify the result with `faber init`. Repeating the command preserves an intact baseline. An explicit language flag changes only the recorded languages.
- FR-02 (G-01): Share planning and final verification between adoption and updates. Keep three-way conflict detection and the release guards. Report the plan, the writes and the check results separately.
- FR-03 (G-01): Restrict automatic ignore edits and cleanup to paths proven safe. Preserve team rules, notes and references. Refuse uncertain ownership, tracked local material and unsafe paths.
- FR-04 (G-01): Select the project the same way in every command, with typed errors and reliable JSON. Offer a preview for every command that writes.
- FR-05: Compose draft IDs, identify the language of each template, recover an interrupted portal installation and verify navigation. Keep the portal optional.
- FR-06: Keep the installer, documentation, skills and tests in agreement with the commands. Record the ownership decision in an ADR.

## 6. Non-Functional Requirements and Invariants

- NFR-01 (G-01): Confine writes to the project, serialize Faber writers, publish files atomically and persist the manifest last. Report interrupted batches.
- NFR-02 (G-01): Keep adoption outside a checkout independent of Git. Inside a checkout, query Git read-only and never edit the index.
- NFR-03 (G-01): Write nothing during a preview, a rejected conflict or discovery. Never substitute the project root silently.

## 7. Acceptance Criteria

- AC-01 (FR-01, NFR-02): Adopt an empty directory
  - Given an empty directory
  - When I preview the operation
  - Then nothing is written
  - When I run init without preparation
  - Then it succeeds and check passes
  - When I repeat init
  - Then it changes nothing

- AC-02 (FR-02, NFR-01, NFR-03): Guard writes and repair safe changes

  #### Scenario: Detect conflicts

  - Given a conflicting path, an invalid baseline or a persistent check failure
  - When I run the operation
  - Then it reports the cause before writing

  #### Scenario: Update safely

  - When I run an update
  - Then it repairs safe changes
  - But it refuses a downgrade

- AC-03 (FR-03, NFR-02): Protect local files and serialize writes
  - Constraint: Complex Git exclusions, an unsafe workspace, tracked local material or a blank target must never lead to unintended edits or removal.
  - Constraint: Team files are preserved and concurrent attempts leave one writer.

- AC-04 (FR-04): Distinguish usage errors from operational failures
  - Constraint: Reports identify the stage that failed. Project selection behaves the same across operations.
  - When I run an invalid command
  - Then it returns 64
  - When I encounter an operational failure
  - Then the command returns 1

- AC-05 (FR-05): Recover installation and preserve local work
  - Constraint: A new draft is addressable by ID.
  - Constraint: An interrupted portal installation can recover.
  - Constraint: Tests cover the real template languages and the preservation of local content.

- AC-06 (FR-06): Follow the published walkthrough
  - Given a blank directory
  - When I follow the published walkthrough verbatim
  - Then every step works as published

## 8. Expected Impacts (Architecture, Contracts, CLI/API, Docs)

- IMP-01: `-C` selects the project in every command.
- IMP-02: Adoption and update share one plan and one verification.
- IMP-03: Workspace policy gets its own package.
- IMP-04: The manifest schema and the version metadata stay as they are.
- IMP-05: ADR 0004 records the decision.

## 9. Risks and Mitigations

- RISK-01: Ambiguous Git rules and concurrent modifications could hide or erase work.
  - Mitigation (FR-03, NFR-01): Refuse inconclusive cases and serialize writers.
  - Check (AC-03): Exercise local file protection and concurrent writes.
- RISK-02: A failed write can leave a partial batch.
  - Mitigation (NFR-01): The report lists the files already applied and the command can be retried.

## 10. Decisions and Open Questions

### Decisions

#### DEC-01

**Separate adoption from upgrade and constrain ignore edits**

- **Origin** Historical
- **Decided by** Challenge panel
- **Date** Unrecorded

A challenge with five independent reviewers selected a single entry point, a distinct upgrade intent, shared checks and constrained ignore edits. Reconsider the automatic ignore edit if a team change could be lost. The human approvals of the workflow stay.
