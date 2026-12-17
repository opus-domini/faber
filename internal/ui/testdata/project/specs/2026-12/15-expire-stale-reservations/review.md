<!-- faber:review v2 -->
# Independent review — expire stale reservations

> Record · en · `specs/2026-12/15-expire-stale-reservations/review.md`
> Requirements: `specs/2026-12/15-expire-stale-reservations/requirements.md`

<!-- faber:index -->
**Last complete** · [EVAL-002](#eval-002) · **Pending** · [EVAL-003](#eval-003)

| Evaluation | Date | Phase | Revision | Verdict | Open |
| --- | --- | --- | --- | --- | ---: |
| [EVAL-003](#eval-003) | 2026-12-17 | ci | e5f6a7b | PENDING | — |
| [EVAL-002](#eval-002) | 2026-12-16 | ci | d4e5f6a | APPROVED | 1 |
| [EVAL-001](#eval-001) | Unrecorded | local | c3d4e5f | CHANGES_REQUESTED | 2 |
<!-- /faber:index -->

## EVAL-001

> Date: Unrecorded
> Phase: local
> Revision: c3d4e5f
> Verdict: CHANGES_REQUESTED

### 1. Executive Summary

The sweep works, and a confirmed seat can still be released.

### 2. Verification by Axis

Tests, then a reading of the scheduler.

### 3. AC Traceability

- AC-01: PASS — `TestSweepReleases` passed.

- AC-02: FAIL — A confirmed reservation lost its seat when it was confirmed during the sweep.

### 4. Findings

#### REV-001: A confirmation during the sweep loses its seat [MAJOR]

The sweep reads the reservation, then releases it after the confirmation.
![trace](https://example.invalid/trace.png) and <img src=x onerror="window.ran=1">

##### Reproduction

1. Confirm while the sweep runs.

#### REV-002: Name the clock `now` [MINOR]

A clearer name.

### 5. Recommended Next Steps

Hold the row while the sweep decides.

## EVAL-002

> Date: 2026-12-16
> Phase: ci
> Revision: d4e5f6a
> Verdict: APPROVED

### 1. Executive Summary

Criteria · 2 pass. Findings · 1 resolved · 1 open.

### 2. Verification by Axis

The verification evidence is recorded with the individual results below.

### 3. AC Traceability

- AC-01: PASS — `TestSweepReleases` passed on CI.

- AC-02: PASS — `TestSweepKeepsConfirmed` holds the row.

### 4. Findings

- REV-001: RESOLVED — The sweep locks the row.

- REV-002: PARTIAL — Renamed in the sweep and not in the tests.

### 5. Recommended Next Steps

Open at this revision · `REV-002`.

## EVAL-003

> Date: 2026-12-17
> Phase: ci
> Revision: e5f6a7b
> Verdict: PENDING

### 1. Executive Summary

...

### 2. Verification by Axis

...

### 3. AC Traceability

- AC-01: PENDING — ...

- AC-02: PENDING — ...

### 4. Findings

- REV-002: OPEN — ...

### 5. Recommended Next Steps

...
