<!-- faber:execution v8 en -->

# Execution — teach engineering workflow

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:b69ac8ce175615c09ced98ffa57e247475bd778da56ffd08ae994c3351f8652f
     plan.md sha256:5f4f6cf4fef95354e5971108d8374d60801a7d16db18c5341426bb778c443997 -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Teach a verifiable workflow | 5 of 5 | — |
| M02: Verify the desktop experience | 4 of 4 | — |
| FINAL: Final Validation | 2 of 2 | — |

### M01: Teach a verifiable workflow

- [x] M01.TASK01: Replace the circular path with a worked rule, plan, handoff and review · [EV-001](#ev-001)
- [x] M01.TASK02: Align entry, operations, agent instructions and ownership with the actual CLI · [EV-001](#ev-001)
- [x] M01.VAL01 (AC-01): Run the examples, negative controls and the documentation contract tests · [EV-001](#ev-001)
- [x] M01.VAL02 (AC-02): Check the isolated rule and a fresh reader's interpretation of open work · [EV-001](#ev-001)
- [x] M01.CLOSE01: Inspect the resulting reading paths and run make ci-fast · [EV-001](#ev-001)

### M02: Verify the desktop experience

- [x] M02.TASK01: Make navigation accessible and verify shared assets and routes · [EV-002](#ev-002)
- [x] M02.VAL01 (AC-03): Check lesson layout, keyboard handoff and the existing browser exercises · [EV-002](#ev-002)
- [x] M02.VAL02 (AC-04): Run CLI checks, make ci-full and an independent local review · [EV-003](#ev-003)
- [x] M02.CLOSE01: Confirm navigation, tests, tracked files and local documentation · [EV-003](#ev-003)

### FINAL: Final Validation

- [x] FINAL01: Review all four criteria and any remediation · [EV-004](#ev-004)
- [x] FINAL02: Verify the staged scope, local documentation and final commit series · [EV-004](#ev-004)

## 2. Evidence

### EV-001

**The lab rejects the planted mutation and a fresh agent spots the missing authorization**

- **Recorded** 2026-12-13 on Workflow guide diff
- **Done** M01.TASK01, M01.TASK02
- **Passed** M01.VAL01, M01.VAL02, M01.CLOSE01: make ci-fast passed at 88.9% with TestDocumentedWorkflow. Direct lab run accepted three times, rejected the inclusive mutation at noon, and passed after restoration. A fresh read-only agent identified AC-02 and missing authorization with only the disposable repository. Links and sidebar passed. git diff --check passed.

### EV-002

**Diagrams and controls pass in the browser and 24 article routes show no overflow**

- **Recorded** 2026-12-13 on Guide diff A
- **Done** M02.TASK01
- **Passed** M02.VAL01: make test-adr test-mermaid passed with keyboard and desktop controls. 24 article routes passed at 1280 and 1440 with no measured overflow. The source matched the rendered examples. Tested focus and current-page navigation in new English and pt-BR portals. make ci-full passed at 88.9%. Independent review pending.

### EV-003

**Independent review approves the guide series with four criteria passed and no findings**

- **Recorded** 2026-12-13 on Guide diff A, final pass
- **Passed** M02.VAL02, M02.CLOSE01

Independent review APPROVED, four criteria passed and no findings.

Verified local CLI and browser checks, make ci-full, 11 rendered examples, and the guide series against the reviewed files.

Repeated the first isolated fast gate after a transient lint lock, then verified each commit with make ci-fast.

No publication or installation.

### EV-004

**Old marks of the final items transcribed from the original plan**

- **Recorded** 2026-12-17 on 75cf984
- **Archived** FINAL01, FINAL02: Transcribed the checked FINAL items from the original plan. No new verification or per-item run is claimed.
