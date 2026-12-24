<!-- faber:requirements v8 en -->

# Requirements — expire stale reservations

- **Track** standard (compact)
- **Status** approved
- **Decided by** Ana Lima
- **Date** 2026-12-15
- **Source** [Planning notes](https://example.com/notes/15)

<!-- faber:approval
     reviewed sha256:eb55e2f4a4fd8ec9a75747f8aac7e2d088e9b2c42874512adc68cea85a18f82b
     bound sha256:052b09c567df6a094a72db2b88433b4f213be00d40468b0f1f4044ab2c789c2d -->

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

- IMP-01 (FR-01, NFR-01): **Scheduler** — The sweep runs every minute. A slow database delays it.
- IMP-02: A reservation may expire during checkout.

#### Q-01

**How often should we check the clock?**

- **For** Owner
- **Affects** FR-01

**Impact** Long delays hold seats.

**Suggested** Check every minute.

#### DEC-01

**Sweep every minute**

- **Answers** [Q-01](#q-01)
- **Affects** FR-01, AC-01, IMP-01
- **Decided by** Owner
- **Date** 2026-12-15

A daily sweep would hold seats too long.
