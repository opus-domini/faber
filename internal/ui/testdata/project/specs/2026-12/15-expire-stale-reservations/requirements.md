<!-- faber:requirements v3 -->
# Requirements — expire stale reservations

> Record · en · `specs/2026-12/15-expire-stale-reservations/requirements.md`
> Track: standard (compact)
> Decision: PENDING

## 1. Problem and Scope (Including Out of Scope)

A reservation that nobody confirms holds its seat forever. Expire it after
fifteen minutes, and keep the seat of a confirmed one.

| Window | Seats |
| :--- | ---: |
| fifteen minutes | released |

## 2. Requirements (FR / NFR)

- FR-01: Release the seat of a reservation unconfirmed for fifteen minutes.
- FR-02: Keep the seat of a confirmed reservation.

- NFR-01: Read the clock once per sweep.

## 3. Acceptance Criteria

- AC-01 (FR-01, NFR-01): Release stale seats
  - Given a reservation unconfirmed for sixteen minutes
  - When the sweep runs
  - Then its seat is free.
- AC-02 (FR-02, NFR-01): Keep confirmed seats
  - Given a confirmed reservation
  - When the sweep runs
  - Then its seat stays taken.

## 4. Impacts and Risks (Code, Docs, and Open Questions)

The sweep runs every minute. A slow database delays it.
