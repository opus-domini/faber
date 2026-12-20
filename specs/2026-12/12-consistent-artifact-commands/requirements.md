<!-- faber:requirements v6 -->
# Requirements — Consistent artifact commands

> Record · en · `specs/2026-12/12-consistent-artifact-commands/requirements.md`
> Destination: `specs/2026-12/12-consistent-artifact-commands/requirements.md`
> Track: architectural
> Decision: The user approved the command grammar and the explicit-date rule.
> Vocabulary: updated on 2026-12-14 by `specs/2026-12/14-one-word-per-record`. Commands, files and tests carry their current names. Decisions, results, dates and line numbers are as first written.
> Scope references added on 2026-12-18. The original decisions, evidence and line citations describe the records at the time of the work.

## 1. Summary and Problem

An engineer who learns one kind of record should be able to create, find, read and check any of the five. A new session must preserve the date of work already in progress.

## 2. Current Context (Repository Evidence)

The CLI already creates, reads and checks records, but six of the twenty kind-and-action combinations are missing. Repeating a research slug on a later date creates a second spec. ADR creation prints a path and wraps its JSON under `decision`.

## 3. Goals

- G-01: Keep a single resource-first grammar and stable identifiers across human and machine interfaces.

## 4. Out of Scope (Non-Goals)

- NG-01: No automatic approvals, command aliases, new workflow engine, rewriting of existing records, installation or publication.

## 5. Functional Requirements

- FR-01 (G-01): Resolve shared spec identity before selecting a record. Preserve an explicit date as a deliberate choice.
- FR-02 (G-01): Offer new, list, show and check for requirements, research, plan, review and adr with a common JSON contract.
- FR-03 (G-01): Keep domain-specific operations and teach the grammar through help, skills and living documentation.

## 6. Non-Functional Requirements and Invariants

- NFR-01: Use confined I/O, exclusive creation and the existing write lock. Dry runs and reads must never mutate.
- NFR-02: Keep existing records readable and separate structural validity from authority.

## 7. Acceptance Criteria

- AC-01 (FR-01): Resolve the right dated spec

  #### Scenario: One matching spec

  - Given one dated spec
  - When I create another record by slug on another day
  - Then it reuses that spec

  #### Scenario Outline: Disambiguate a shared slug

  - Given more than one dated spec with the same slug
  - When I create a record by slug
  - Then it fails before writing
  - When I retry with the intended spec's `<selector>`
  - Then the command selects that spec

  ##### Examples:

  | selector |
  | --- |
  | explicit date |
  | dated ID |

- AC-02 (FR-02): Identify and retrieve every resource
  - Constraint: For each resource, the JSON from new, list, show and check exposes the same identifying fields (`kind`, `id` and `path`).
  - Given any of the five resources
  - When I create it
  - Then I receive a usable ID
  - When I list the resources
  - Then the list filters by kind
  - When I show the resource
  - Then I receive the original bytes

- AC-03 (FR-02, NFR-02): Check research and decisions in both languages
  - Given incomplete or contradictory research and ADR records
  - When I check them
  - Then the checks fail with actionable diagnostics
  - When I check completed English and Portuguese documents
  - Then the checks pass
  - But approval is never implicit

- AC-04 (FR-03): Update the harness in place
  - Given an adopted repository
  - When I apply an update
  - Then help, skills and docs match the command tree
  - But unrelated files stay intact

## 8. Expected Impacts (Architecture, Contracts, CLI/API, Docs)

- IMP-01: Update record resolution, CLI output, Markdown diagnostics, the marked ADR catalog and adopter guidance.
- IMP-02: Record the public command contract in ADR 0006.

## 9. Risks and Mitigations

- RISK-01: Silent retargeting is worse than an explicit conflict.
  - Mitigation (FR-01): Surface all candidate IDs.
  - Check (AC-01): Resolve a dated ID when a slug has several candidates.

Use structure-aware parsing to exclude code samples from validation.

## 10. Decisions and Open Questions

### Decisions

#### DEC-01

**Use the approved command grammar and explicit dates**

- Affects FR-01
- **Origin** Historical
- **Decided by** User
- **Date** Unrecorded

The user approved the grammar and the explicit-date rule. Keep setup, site initialization, evidence edits and reassessments distinct.
