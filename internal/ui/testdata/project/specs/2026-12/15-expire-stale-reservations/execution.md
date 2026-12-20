<!-- faber:execution v2 -->
# Execution — expire stale reservations

[Plan](plan.md) · [Requirements](requirements.md)

<!-- plan.md sha256:7e67941d8a24f177d4992faef21a7d52bd56a0dc1df0da0c92ab623c00a7d914
     requirements.md sha256:17b7ecbfb6de6e824f488181c56db4bd59ad867fd8ab8c582d8a09bda812061d -->

## M01: Release stale seats

### Tasks

- [x] [M01.TASK01](plan.md#m01-tasks) Add the sweep.

### Validations

- [x] [M01.VAL01](plan.md#m01-validations) Run `TestSweepReleases`. (AC-01)

### Closure criteria

- [x] [M01.CLOSE01](plan.md#m01-closure-criteria) Run the fast checks.

### Evidence

#### EV-001

**Completed** `M01.TASK01`, `M01.VAL01`

_2026-12-15 · local · a1b2c3d_

TestSweepReleases passed

#### EV-002

**Reopened** `M01.VAL01`

_2026-12-15 · local · b2c3d4e_

The sweep read the clock twice; see &lt;script&gt;alert(1)&lt;/script&gt;

#### EV-003

**Completed** `M01.VAL01`, `M01.CLOSE01`

_2026-12-15 · ci · c3d4e5f_

TestSweepReleases passed on CI

## M02: Keep confirmed seats

### Tasks

- [x] [M02.TASK01](plan.md#m02-tasks) Skip confirmed reservations.

### Validations

- [ ] [M02.VAL01](plan.md#m02-validations) Run `TestSweepKeepsConfirmed`. (AC-02)

### Closure criteria

- [ ] [M02.CLOSE01](plan.md#m02-closure-criteria) Run the fast checks.

### Evidence

#### EV-004

**Completed** `M02.TASK01`

_2026-12-15 · local · c3d4e5f_

Confirmed reservations skipped

## FINAL: Final Integrated Validation

### Local

- [ ] [FINAL01](plan.md#local) Verify all criteria against the final revision.
- [ ] [FINAL02](plan.md#local) Recheck documentation and outstanding work for this phase.

### Evidence

#### EV-005

**Observed**

_2026-12-15 · local · c3d4e5f_

The final run still needs a clean checkout.
