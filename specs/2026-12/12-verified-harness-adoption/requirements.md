<!-- faber:requirements v2 -->
# Requirements — Verified harness adoption

> Record · en · `specs/2026-12/12-verified-harness-adoption/requirements.md`
> Track: architectural
> Decision: The plan records approval for seven local milestones.
> Destination: `specs/2026-12/12-verified-harness-adoption/requirements.md`
> Vocabulary: updated on 2026-12-14 by `specs/2026-12/14-one-word-per-record`. Commands, files and tests carry their current names. Decisions, results, dates and line numbers are as first written.

## 1. Summary and Problem

An engineer should be able to adopt the workflow with one command and trust the outcome.

## 2. Current Context (Repository Evidence)

Installing the shared files is not enough to trust an adoption. `init` can report success before the repository checks pass. A preview can hide pending work. Ignoring `.work/` cannot protect files that Git already tracks. A blank or ambiguous project selector can point cleanup at the wrong checkout.

## 3. Goals

Protect existing work, keep the normal path short and give people, agents and scripts the same predictable result.

## 4. Out of Scope (Non-Goals)

Installing toolchains, executing application code, replacing team policy, publishing releases and granting approvals.

## 5. Functional Requirements

- FR-01: Adopt an existing folder, protect the local workspace and verify the result with `faber init`. Repeating the command preserves an intact baseline. An explicit language flag changes only the recorded languages.
- FR-02: Share planning and final verification between adoption and updates. Keep three-way conflict detection and the release guards. Report the plan, the writes and the check results separately.
- FR-03: Restrict automatic ignore edits and cleanup to paths proven safe. Preserve team rules, notes and references. Refuse uncertain ownership, tracked local material and unsafe paths.
- FR-04: Select the project the same way in every command, with typed errors and reliable JSON. Offer a preview for every command that writes.
- FR-05: Compose draft IDs, identify the language of each template, recover an interrupted portal installation and verify navigation. Keep the portal optional.
- FR-06: Keep the installer, documentation, skills and tests in agreement with the commands. Record the ownership decision in an ADR.

## 6. Non-Functional Requirements and Invariants

- NFR-01: Confine writes to the project, serialize Faber writers, publish files atomically and persist the manifest last. Report interrupted batches.
- NFR-02: Keep adoption outside a checkout independent of Git. Inside a checkout, query Git read-only and never edit the index.
- NFR-03: Write nothing during a preview, a rejected conflict or discovery. Never substitute the project root silently.

## 7. Acceptance Criteria

- AC-01 (FR-01, NFR-02): On an empty directory, init succeeds without preparation, check passes, a repeat is a no-op and a preview writes nothing.
- AC-02 (FR-02, NFR-01, NFR-03): Given a conflicting path, an invalid baseline or a persistent check failure, the operation reports the cause before writing. An update repairs safe changes and refuses a downgrade.
- AC-03 (FR-03, NFR-02): Given complex Git exclusions, an unsafe workspace, tracked local material or a blank target, no unintended edit or removal happens. Team files are preserved and concurrent attempts leave one writer.
- AC-04 (FR-04): Invalid commands return 64 and operational failures return 1. Reports identify the stage that failed. Project selection behaves the same across operations.
- AC-05 (FR-05): A new draft is addressable through its ID. An interrupted portal installation can recover. Tests cover the real template languages and the preservation of local content.
- AC-06 (FR-06): The published walkthrough works verbatim in a blank directory.

## 8. Expected Impacts (Architecture, Contracts, CLI/API, Docs)

`-C` selects the project in every command. Adoption and update share one plan and one verification. Workspace policy gets its own package. The manifest schema and the version metadata stay as they are. ADR 0004 records the decision.

## 9. Risks and Mitigations

Ambiguous Git rules and concurrent modifications could hide or erase work, so inconclusive cases are refused. A failed write can leave a partial batch, so the report lists the files already applied and the command can be retried.

## 10. Decisions and Open Questions

### Decisions

A challenge with five independent reviewers selected a single entry point, a distinct upgrade intent, shared checks and constrained ignore edits. Reconsider the automatic ignore edit if a team change could be lost. The human approvals of the workflow stay.
