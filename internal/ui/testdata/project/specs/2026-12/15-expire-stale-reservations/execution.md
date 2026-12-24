<!-- faber:execution v8 en -->

# Execution — expire stale reservations

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:e95f0bb6f6ba7987134328f43f6791af366182fa124cc6ccb78fb5ac6caa526e
     plan.md sha256:9aa05ec893e6ba348df71a66adfa9795779539e8ff840153951c7117c260ec73 -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Release stale seats | 3 of 3 | — |
| M02: Keep confirmed seats | 1 of 3 | M02.VAL01, M02.CLOSE01 |
| FINAL: Final Validation | 0 of 2 | FINAL01, FINAL02 |

- **Limit** M01.VAL01: one time zone. · [EV-003](#ev-003)

### M01: Release stale seats

- [x] M01.TASK01 (IMP-01): Add the sweep · [EV-001](#ev-001)
- [x] M01.VAL01 (AC-01): Run `TestSweepReleases` · [EV-003](#ev-003)
- [x] M01.CLOSE01: Run the fast checks · [EV-003](#ev-003)

### M02: Keep confirmed seats

- [x] M02.TASK01: Skip confirmed reservations · [EV-004](#ev-004)
- [ ] M02.VAL01 (AC-02): Run `TestSweepKeepsConfirmed`
- [ ] M02.CLOSE01: Run the fast checks

### FINAL: Final Validation

- [ ] FINAL01: Verify all criteria against the final revision
- [ ] FINAL02: Recheck documentation and outstanding work for this phase

## 2. Evidence

### EV-001

**The sweep releases a seat that nobody confirmed**

- **Recorded** 2026-12-15 on a1b2c3d
- **Done** M01.TASK01
- **Passed** M01.VAL01: `TestSweepReleases` passed.

### EV-002

**A reservation expires twice when the clock is read twice**

- **Recorded** 2026-12-15 on b2c3d4e
- **Reopened** M01.VAL01: The sweep read the clock twice; see \<script>alert(1)\</script>.

### EV-003

**One reading of the clock decides every reservation**

- **Recorded** 2026-12-15 on c3d4e5f, uncommitted
- **Repairs** [EV-002](#ev-002)
- **Passed** M01.VAL01: `TestSweepReleases` passed on CI.
- **Passed** M01.CLOSE01: The fast checks passed.
- **Limit** M01.VAL01: one time zone.

The clock is read once per sweep:

- the query receives the instant;
- a slow batch keeps it.

### EV-004

**Confirmed reservations are skipped**

- **Recorded** 2026-12-15 on c3d4e5f
- **Done** M02.TASK01: Confirmed reservations stay.

### EV-005

**The final run still needs a clean checkout**

- **Recorded** 2026-12-15 on c3d4e5f
- **Observed** FINAL: The final run still needs a clean checkout.
