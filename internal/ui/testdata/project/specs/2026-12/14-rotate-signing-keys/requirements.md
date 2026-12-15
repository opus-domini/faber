<!-- faber:requirements v1 -->
# Requirements — rotate signing keys

> Draft · en · `specs/2026-12/14-rotate-signing-keys/requirements.md`
> Track: standard (compact)

## 1. Problem and Scope (Including Out of Scope)

A key that never rotates signs forever.

## 2. Requirements (FR / NFR)

- FR-01: Rotate the signing key every ninety days.

- NFR-01: Keep the old key for one day.

## 3. Acceptance Criteria

- AC-01: Given a key ninety days old, when the job runs, then a new key signs.

## 4. Impacts and Risks (Code, Docs, and Open Questions)

Clients cache the public key for a day.
