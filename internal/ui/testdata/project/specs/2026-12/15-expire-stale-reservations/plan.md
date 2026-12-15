<!-- faber:plan v1 -->
# Implementation plan — expire stale reservations

> Draft · en · `specs/2026-12/15-expire-stale-reservations/plan.md`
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

- [x] M01.TASK01: Add the sweep.
- [x] M01.VAL01 (AC-01): Run `TestSweepReleases`.
- [x] M01.CLOSE01: Run the fast checks.

### M02: Keep confirmed seats

- [x] M02.TASK01: Skip confirmed reservations.
- [ ] M02.VAL01 (AC-02): Run `TestSweepKeepsConfirmed`.
- [ ] M02.CLOSE01: Run the fast checks.

## 6. Final Integrated Validation

- [ ] Verify all criteria against the final revision.
- [ ] Recheck documentation and outstanding work for this phase.

## Evidence

- 2026-12-15 · Completed M01.TASK01, M01.VAL01 · local · a1b2c3d · TestSweepReleases passed

- 2026-12-15 · Reopened M01.VAL01 · local · b2c3d4e · The sweep read the clock twice; see &lt;script&gt;alert(1)&lt;/script&gt;

- 2026-12-15 · Completed M01.VAL01, M01.CLOSE01 · ci · c3d4e5f · TestSweepReleases passed on CI

- 2026-12-15 · Completed M02.TASK01 · local · c3d4e5f · Confirmed reservations skipped
- 2026-12-15 · A note written by hand, outside the form
