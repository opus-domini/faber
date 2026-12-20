<!-- faber:requirements v6 -->
# Requirements — Executable engineering workflow

> Record · en · `specs/2026-12/12-executable-engineering-workflow/requirements.md`
> Track: architectural
> Decision: Milestone editing depends on the pilot. The approved stages are in the plan.
> Destination: `specs/2026-12/12-executable-engineering-workflow/requirements.md`
> Vocabulary: updated on 2026-12-14 by `specs/2026-12/14-one-word-per-record`. Commands, files and tests carry their current names. Decisions, results, dates and line numbers are as first written.
> Scope references added on 2026-12-18. The original decisions, evidence and line citations describe the records at the time of the work.

## 1. Summary and Problem
Reduce repeated interpretation of mechanical instructions. People and agents should be able to recover the same facts from the same repository across sessions.

## 2. Current Context (Repository Evidence)
The CLI lists only the directories that contain `requirements.md`. A plan written as free-form milestone checkboxes gives no task a stable identifier. A review can hold two re-evaluations made on one day. Specs can hold research, plans and reviews without requirements.

## 3. Goals
- G-01: Create just the requested record, validate structure, trace acceptance criteria, report uncertainty and preserve prose. Keep native project checks and human gates.

## 4. Out of Scope (Non-Goals)
- NG-01: No orchestration service, database, autonomous approval, automatic execution of document text, publication, installation or migration of existing records. A fast fix can still skip formal records.

## 5. Functional Requirements
- FR-01 (G-01): Discover all four record types. Generate and read dated, localized drafts with stable identities.
- FR-02 (G-01): Check requirements and plans and expose the same diagnostics, source lines and open work in status.
- FR-03 (G-01): Support independent reviews and chronological, scoped re-evaluations.
- FR-04: Evaluate evidence recording and reopening by milestone in a bounded pilot.
- FR-05: Manage optional decision catalogs and check disposable previews. Synchronize skills, CLI capabilities and documentation.

## 6. Non-Functional Requirements and Invariants
- NFR-01 (G-01): Markdown remains authoritative. Never infer consent, successful test execution or permission to publish.
- NFR-02: Preserve confinement, exclusive creation, locking, stale-write detection, read-only inspection and dry runs.
- NFR-03: Preserve project selection, language preferences, JSON output and exit classes. Never let an unfinished record block harness adoption.

## 7. Acceptance Criteria

- AC-01 (FR-01): Discover and reuse the correct dated spec

  #### Scenario: Extend a research-only spec

  - Given a spec with only research
  - When I list specs
  - Then the exact dated directory is visible
  - When I create requirements using that ID
  - Then the requirements share that directory
  - And the original research stays intact

  #### Scenario: Resolve an ambiguous slug

  - Given two dated specs with the same slug and different record types
  - When I request a record by that slug
  - Then the command refuses the ambiguous slug even if only one spec has that record
  - When I use the exact dated ID of the spec with that record
  - Then the command returns the intended record

- AC-02 (FR-02): Locate structural errors
  - Given compact or full requirements and plans
  - When I check the records
  - Then I see duplicate IDs, broken links between criteria and validations, and incomplete structures with their locations
  - But an unrecognized format never implies zero work

- AC-03 (FR-03, NFR-01): Append a review evaluation
  - Given a review
  - When I append an evaluation
  - Then all previous bytes are preserved
  - And the tested revision and phase are recorded
  - And the reviewer must supply findings and a verdict

- AC-04 (FR-04, NFR-02): Record a milestone batch atomically
  - Given a batch of changes to one milestone
  - When an ID or revision is ambiguous
  - Then the whole batch is refused
  - When recording succeeds
  - Then other bytes are preserved
  - And the document revision is distinguished from the tested changes

- AC-05 (FR-05): Register a draft and check offline previews
  - Given a recognized ADR catalog and a preview
  - When I use the CLI to register the new draft and check the preview
  - Then the draft is registered and existing decisions are preserved
  - And structural violations in offline previews are detected

- AC-06 (FR-01, FR-05, NFR-03): Verify installed skills against the CLI
  - Given the installed skills
  - When I exercise the documented commands
  - Then the CLI supports the advertised capabilities
  - And the desktop guide and independent review demonstrate local integration

## 8. Expected Impacts (Architecture, Contracts, CLI/API, Docs)
- IMP-01: Extend the Go CLI and its spec domain.
- IMP-02: Document the workflow in the engineering guides and ADR 0005.
- IMP-03: Keep the harness manifest separate from spec records.

## 9. Risks and Mitigations
- RISK-01: A document can outlive its original tool.
  - Mitigation (FR-01, FR-02): Preserve raw access, make unfamiliar structures explicit and refuse ambiguous edits.

A test result remains a claim tied to a specific scope.

## 10. Decisions and Open Questions

### Decisions

#### DEC-01

**Make milestone editing conditional on the pilot**

- **Origin** Historical
- **Decided by** Unrecorded
- **Date** Unrecorded

Adopt milestone editing only if the pilot reduces repetitive edits without data loss or false completion. Keep controls local to each operation.
