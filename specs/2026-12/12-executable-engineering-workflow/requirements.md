<!-- faber:requirements v2 -->
# Requirements — Executable engineering workflow

> Record · en · `specs/2026-12/12-executable-engineering-workflow/requirements.md`
> Track: architectural
> Decision: Milestone editing depends on the pilot. The approved stages are in the plan.
> Destination: `specs/2026-12/12-executable-engineering-workflow/requirements.md`
> Vocabulary: updated on 2026-12-14 by `specs/2026-12/14-one-word-per-record`. Commands, files and tests carry their current names. Decisions, results, dates and line numbers are as first written.

## 1. Summary and Problem
Reduce repeated interpretation of mechanical instructions. People and agents should be able to recover the same facts from the same repository across sessions.

## 2. Current Context (Repository Evidence)
The CLI lists only the directories that contain `requirements.md`. A plan written as free-form milestone checkboxes gives no task a stable identifier. A review can hold two re-evaluations made on one day. Specs can hold research, plans and reviews without requirements.

## 3. Goals
Create just the requested record, validate structure, trace acceptance criteria, report uncertainty and preserve prose. Keep native project checks and human gates.

## 4. Out of Scope (Non-Goals)
No orchestration service, database, autonomous approval, automatic execution of document text, publication, installation or migration of existing records. A fast fix can still skip formal records.

## 5. Functional Requirements
- FR-01: Discover all four record types. Generate and read dated, localized drafts with stable identities.
- FR-02: Check requirements and plans and expose the same diagnostics, source lines and open work in status.
- FR-03: Support independent reviews and chronological, scoped re-evaluations.
- FR-04: Evaluate evidence recording and reopening by milestone in a bounded pilot.
- FR-05: Manage optional decision catalogs and check disposable previews. Synchronize skills, CLI capabilities and documentation.

## 6. Non-Functional Requirements and Invariants
- NFR-01: Markdown remains authoritative. Never infer consent, successful test execution or permission to publish.
- NFR-02: Preserve confinement, exclusive creation, locking, stale-write detection, read-only inspection and dry runs.
- NFR-03: Preserve project selection, language preferences, JSON output and exit classes. Never let an unfinished record block harness adoption.

## 7. Acceptance Criteria
- AC-01 (FR-01): Given only research, when listing specs then the exact dated directory is visible. Reusing the ID preserves prior records and ambiguous slugs are refused.
- AC-02 (FR-02): Given compact or full requirements and plans, when checking then identify duplicated IDs, broken links between criteria and validations and incomplete structures with locations. An unrecognized format never implies zero work.
- AC-03 (FR-03, NFR-01): Given a review, when appending an evaluation then preserve all previous bytes, record the tested revision and phase and require a reviewer to supply findings and a verdict.
- AC-04 (FR-04, NFR-02): Given a batch of changes to one milestone, when an ID or revision is ambiguous then refuse the whole batch. Successful recording preserves other bytes and distinguishes document revision from tested changes.
- AC-05 (FR-05): Given a recognized ADR catalog and a preview, when using the CLI then preserve existing decisions, register the new draft and detect structural violations in offline previews.
- AC-06 (FR-01, FR-05, NFR-03): Given the installed skills, when exercising the documented commands then the CLI supports the advertised capabilities. The desktop guide and independent review demonstrate local integration.

## 8. Expected Impacts (Architecture, Contracts, CLI/API, Docs)
Extend the Go CLI and its spec domain. Document the workflow in the engineering guides and ADR 0005. Keep the harness manifest separate from spec records.

## 9. Risks and Mitigations
A document can outlive its original tool. Preserve raw access, make unfamiliar structures explicit and refuse ambiguous edits. A test result remains a claim tied to a specific scope.

## 10. Decisions and Open Questions

### Decisions

Adopt milestone editing only if the pilot reduces repetitive edits without data loss or false completion. Keep controls local to each operation.
