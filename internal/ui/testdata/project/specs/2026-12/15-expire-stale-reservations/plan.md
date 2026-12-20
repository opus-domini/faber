<!-- faber:plan v6 -->
# Implementation plan — expire stale reservations

> Record · en · `specs/2026-12/15-expire-stale-reservations/plan.md`
> Requirements: `specs/2026-12/15-expire-stale-reservations/requirements.md`

## 1. Executive Summary and Target State

A sweep releases stale seats every minute.

## 2. Architectural Decisions and Boundaries

The sweep lives in the scheduler and reads one clock.

## 3. Impact on docs and ADRs

None.

## 4. Execution Strategy and Ordering

M01 then M02.

## 5. Implementation Milestones

### M01: Release stale seats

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

## 6. Final Integrated Validation

### Local

- FINAL01: Verify all criteria against the final revision.
- FINAL02: Recheck documentation and outstanding work for this phase.
