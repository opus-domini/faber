<!-- faber:review v8 en -->

# Review — expire stale reservations

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**The sweep keeps a seat that a guest confirms**

- **Verdict** approved · [EVAL-002](#eval-002)
- **Reviewed** 2026-12-16 on d4e5f6a
- **Limit** One region, with `now` fixed.
- **Limit** The mobile client was read and not run. · [EVAL-001](#eval-001)

### Findings

- [ ] [REV-002](#rev-002) (minor): Name the clock `now` · resolved in part in [EVAL-002](#eval-002)
- [x] [REV-001](#rev-001) (major): A confirmation during the sweep loses its seat · resolved in [EVAL-002](#eval-002)

### Criteria

- **Passed** AC-01 · [EVAL-001](#eval-001)
- **Passed** AC-02

### History

| Evaluation | Reviewed | Verdict | Open |
| --- | --- | --- | ---: |
| [EVAL-002](#eval-002) The sweep keeps a seat that a guest confirms | 2026-12-16 on d4e5f6a | approved | 1 |
| [EVAL-001](#eval-001) A confirmed seat can still be released | unrecorded on c3d4e5f, uncommitted | changes requested | 2 |

## 2. Evaluations

### EVAL-001

**A confirmed seat can still be released**

- **Verdict** changes requested
- **Reviewed** unrecorded on c3d4e5f, uncommitted
- **Limit** The mobile client was read and not run.

The sweep works, and a confirmed seat can still be released.

#### Findings

##### REV-001

**A confirmation during the sweep loses its seat**

- **Severity** major
- **Where** `internal/sweep/sweep.go:41`

The sweep reads the reservation, then releases it after the confirmation. \<img src=x onerror="window.ran=1">

- Confirm while the sweep runs.
- **Read** the seat again.

- **Fix** Hold the row while the sweep decides.

##### REV-002

**Name the clock `now`**

- **Severity** minor

A clearer name.

#### Criteria

- **Failed** AC-02 ([REV-001](#rev-001)): A confirmed reservation lost its seat when it was confirmed during the sweep.
- **Passed** AC-01: `TestSweepReleases` passed.

#### Checks

Tests, then a reading of the scheduler.

### EVAL-002

**The sweep keeps a seat that a guest confirms**

- **Verdict** approved
- **Reviewed** 2026-12-16 on d4e5f6a
- **Limit** One region, with `now` fixed.

<!-- faber:reviewed content sha256:1b4f0e9851971998e732078544c96b36c3d01cedf7caa332359d6f1d83567014 after EV-003 -->

#### Findings

- **Resolved** [REV-001](#rev-001): The sweep locks the row, see [EV-003](execution.md#ev-003).
- **Partial** [REV-002](#rev-002): Renamed in the sweep and not in the tests.

#### Criteria

- **Passed** AC-02: `TestSweepKeepsConfirmed` holds the row.
- **Carried** AC-01 from [EVAL-001](#eval-001): `git diff` is empty for the release of a seat.

#### Checks

I ran the sweep twice.

| Run | Seats |
| --- | ---: |
| first | 1 |
