<!-- faber:requirements v6 -->
# Requirements — rotate signing keys

> Record · en · `specs/2026-12/14-rotate-signing-keys/requirements.md`
> Track: standard (compact)
> Decision: PENDING

- Retired: IMP-04

## 1. Problem and Scope (Including Out of Scope)

A key that never rotates signs forever.

## 2. Requirements (FR / NFR)

- FR-01: Rotate the signing key every ninety days.

- NFR-01: Keep the old key for one day.

## 3. Acceptance Criteria

- AC-01 (FR-01, NFR-01): Rotate an old key
  - Constraint: Keep the previous key for one day.

  #### Scenario Outline: Check the active key

  - Given a key aged `<days>` days
  - When the job runs
  - Then the `<key>` key signs
  - But the previous key cannot sign after the grace period

  ##### Examples:

  | days | key     |
  | ---- | ------- |
  | 89   | current |
  | 90   | new     |

## 4. Impacts and Risks (Code, Docs, and Open Questions)

- IMP-01: Clients cache the public key for a day.
