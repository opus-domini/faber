<!-- faber:requirements v6 -->
# Requirements — Teach a portable engineering workflow

> Record · en · `specs/2026-12/13-teach-engineering-workflow/requirements.md`
> Track: standard (compact)
> Decision: The lab covers the isolated boundary. Integration with real callers remains outside the lab.
> Vocabulary: updated on 2026-12-14 by `specs/2026-12/14-one-word-per-record`. Commands, files and tests carry their current names. Decisions, results, dates and line numbers are as first written.
> Scope references added on 2026-12-18. The original decisions, evidence and line citations describe the records at the time of the work.

## 1. Problem and Scope (Including Out of Scope)

The current portal describes a deadline but leaves the requirements blank. The handoff refers to a checkout test that the example plan never identifies. The owner requested an adversarial pass, implementation of the consensus and local commits.

- G-01: Teach a complete decision, a reproducible check and a cold handoff.
- NG-01: Publication, binary installation and changes to the CLI contract are outside scope.

## 2. Requirements (FR / NFR)

- FR-01 (G-01): Teach a human and any capable agent how to discover the installed commands, share Markdown, confirm authority and verify the work.
- FR-02 (G-01): Show requirements with two criteria, a traceable plan, a counterexample, partial evidence, and a separate illustrated review.
- FR-03 (G-01): Distinguish repository, record and behavior checks as well as local, CI and operational evidence.
- NFR-01: Retain a short adoption path, a readable desktop layout, keyboard navigation, and equivalent English and Portuguese controls in the shared portal.

## 3. Acceptance Criteria

- AC-01 (FR-02): Validate the laboratory example

  #### Scenario Outline: Check the example before and after an error

  - Given a new laboratory
  - When I follow the published example
  - Then it creates valid records
  - When I introduce `<error>`
  - Then the checks fail
  - But the harness stays intact

  ##### Examples:

  | error |
  | --- |
  | a duplicate criterion |
  | an unknown reference |

- AC-02 (FR-01, FR-03): Read the handoff independently
  - Given only the handoff
  - When a new reader inspects it
  - Then they can identify the untested consumers, scope of authorization and next check
  - But they do not credit simulated results

- AC-03 (FR-01, NFR-01): Navigate the decision by keyboard
  - Given the desktop site
  - When I use the keyboard
  - Then I can reach the decision, see the three instants and follow the forward link

- AC-04 (FR-02, FR-03): Check the guide against the local revision
  - Constraint: References, shared portal assets, sample commands, review states and stated product boundaries must match the implementation in the local revision.

## 4. Impacts and Risks (Code, Docs, and Open Questions)

- IMP-01: No vendor interoperability certification is implied.

- RISK-01: Readers may have older binaries or no automated skill discovery.
  - Mitigation (FR-01): Check capabilities before writes and teach explicit skill selection.
  - Check (AC-04): Exercise the examples against this revision.

### Decisions

#### DEC-01

**Keep the exercise isolated**

- **Origin** Historical
- **Decided by** Unrecorded
- **Date** Unrecorded

The [plan](plan.md) limits the lab to an isolated rule. The [review](review.md) records which claims were verified.
