<!-- faber:plan v7 en -->
# Implementation plan — expire stale reservations

- **Requirements** [requirements.md](requirements.md)
- **Status** approved
- **Decided by** Ana Lima
- **Date** 2026-12-15
- **Source** Answered at a terminal

<!-- faber:approval
     reviewed sha256:30c4012877cd6e096b8a6e5cd3f0435363e8ac42daf7b41090b4e61e6dea5132
     scope sha256:383a46960c0185eb3687ce13d0c149d840c0ea10197657e57fa208f0c2aa4a2a
     bound sha256:c2c8df04682b20b81eb8b4f485951bffbd97cbe6fe6d0d9766e3e9d5760a6fe9 -->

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
