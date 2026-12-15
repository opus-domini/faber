<!-- faber:review v1 -->
# Independent review — expire stale reservations

> Draft · en · `specs/2026-12/15-expire-stale-reservations/review.md`
> Requirements: `specs/2026-12/15-expire-stale-reservations/requirements.md`
> Phase: local
> Revision: c3d4e5f
> Verdict: CHANGES_REQUESTED

## 1. Executive Summary

The sweep works, and a confirmed seat can still be released.

## 2. Verification by Axis

Tests, then a reading of the scheduler.

## 3. AC Traceability

- AC-01: PASS — `TestSweepReleases` passed.

- AC-02: FAIL — A confirmed reservation lost its seat when it was confirmed during the sweep.

## 4. Findings

### REV-001: A confirmation during the sweep loses its seat [MAJOR]

The sweep reads the reservation, then releases it after the confirmation.
![trace](https://example.invalid/trace.png) and <img src=x onerror="window.ran=1">

#### Reproduction

1. Confirm while the sweep runs.

### REV-002: Name the clock `now` [MINOR]

A clearer name.

## 5. Recommended Next Steps

Hold the row while the sweep decides.

## Re-evaluation (2026-12-16)

> Phase: ci
> Revision: d4e5f6a
> Verdict: APPROVED

- AC-01: PASS — `TestSweepReleases` passed on CI.

- AC-02: PASS — `TestSweepKeepsConfirmed` holds the row.

- REV-001: RESOLVED — The sweep locks the row.

- REV-002: PARTIAL — Renamed in the sweep and not in the tests.

## Re-evaluation (2026-12-17)

> Phase: ci
> Revision: e5f6a7b
> Verdict: PENDING

- AC-01: PENDING — ...

- AC-02: PENDING — ...

- REV-002: OPEN — ...
