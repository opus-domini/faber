<!-- faber:plan v8 en -->
# Implementation plan — expire stale reservations

- **Requirements** [requirements.md](requirements.md)
- **Status** approved
- **Decided by** Ana Lima
- **Date** 2026-12-15
- **Source** Answered at a terminal

<!-- faber:approval
     reviewed sha256:30c4012877cd6e096b8a6e5cd3f0435363e8ac42daf7b41090b4e61e6dea5132
     scope sha256:383a46960c0185eb3687ce13d0c149d840c0ea10197657e57fa208f0c2aa4a2a
     bound sha256:6ce79de7f57196a4f1253353cbe5deed1322da313beceabadae601c2e36596ea -->

## 1. Summary and Goal

A sweep releases stale seats every minute.

## 2. Decisions and Boundaries

The sweep lives in the scheduler and reads one clock.

### Boundaries

- **`internal/scheduler`** — Runs the sweep and owns its clock.
- **Bookings** — Keeps the state of a reservation and decides what releases it.

## 3. Strategy and Order

- **Branch** `expire-stale-reservations`, from `main`

M01 then M02.

### Open risks

- A slow database can delay a release past the next sweep.

## 4. Milestones

### M01: Release stale seats

- **Delivers** A seat nobody confirmed is free again within a minute.

#### M01 Tasks

- M01.TASK01 (IMP-01): Add the sweep.

#### M01 Validations

- M01.VAL01 (AC-01): Run `TestSweepReleases`.

#### M01 Closure criteria

- M01.CLOSE01: Run the fast checks.

### M02: Keep confirmed seats

#### M02 Tasks

- M02.TASK01: Skip confirmed reservations.

#### M02 Validations

- M02.VAL01 (AC-02): Run `TestSweepKeepsConfirmed`.

#### M02 Closure criteria

- M02.CLOSE01: Run the fast checks.

## 5. Final Validation

### Local

- FINAL01: Verify all criteria against the final revision.
- FINAL02: Recheck documentation and outstanding work for this phase.
