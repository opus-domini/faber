<!-- faber:execution v7 en -->
# Execution — teach engineering workflow

- **Plan** [plan.md](plan.md)
- **Requirements** [requirements.md](requirements.md)

<!-- faber:baseline
     plan.md sha256:1242399f5a9c93ce17d276f187a35696e45a2f6712d2d6ec8157b8b4a7089ab1
     requirements.md sha256:af9a5fc908e638424a54b71638f1232fdc0ed44a926de74ffa2edae0a168957a -->

## M01: Teach a verifiable workflow

### Tasks

- [x] [M01.TASK01](plan.md#m01-tasks) Replace the circular path with a worked rule, plan, handoff and review.
- [x] [M01.TASK02](plan.md#m01-tasks) Align entry, operations, agent instructions and ownership with the actual CLI.

### Validations

- [x] [M01.VAL01](plan.md#m01-validations) Run the examples, negative controls and the documentation contract tests. (AC-01)
- [x] [M01.VAL02](plan.md#m01-validations) Check the isolated rule and a fresh reader's interpretation of open work. (AC-02)

### Closure criteria

- [x] [M01.CLOSE01](plan.md#m01-closure-criteria) Inspect the resulting reading paths and run make ci-fast.

### Evidence

#### EV-001

**Completed** `M01.TASK01`, `M01.TASK02`, `M01.VAL01`, `M01.VAL02`, `M01.CLOSE01`

_2026-12-13 · local · Workflow guide diff_

make ci-fast passed at 88.9% with TestDocumentedWorkflow. Direct lab run accepted three times, rejected the inclusive mutation at noon, and passed after restoration. A fresh read-only agent identified AC-02 and missing authorization with only the disposable repository. Links and sidebar passed. git diff --check passed.

## M02: Verify the desktop experience

### Tasks

- [x] [M02.TASK01](plan.md#m02-tasks) Make navigation accessible and verify shared assets and routes.

### Validations

- [x] [M02.VAL01](plan.md#m02-validations) Check lesson layout, keyboard handoff and the existing browser exercises. (AC-03)
- [x] [M02.VAL02](plan.md#m02-validations) Run CLI checks, make ci-full and an independent local review. (AC-04)

### Closure criteria

- [x] [M02.CLOSE01](plan.md#m02-closure-criteria) Confirm navigation, tests, tracked files and local documentation.

### Evidence

#### EV-002

**Completed** `M02.TASK01`, `M02.VAL01`

_2026-12-13 · local · Guide diff A_

make test-adr test-mermaid passed with keyboard and desktop controls. 24 article routes passed at 1280 and 1440 with no measured overflow. The source matched the rendered examples. Tested focus and current-page navigation in new English and pt-BR portals. make ci-full passed at 88.9%. Independent review pending.

#### EV-003

**Completed** `M02.VAL02`, `M02.CLOSE01`

_2026-12-13 · local · Guide diff A, final pass_

Independent review APPROVED, four criteria passed and no findings.

Verified local CLI and browser checks, make ci-full, 11 rendered examples, and the guide series against the reviewed files.

Repeated the first isolated fast gate after a transient lint lock, then verified each commit with make ci-fast.

No publication or installation.

## FINAL: Final Integrated Validation

### Local

- [x] [FINAL01](plan.md#local) Review all four criteria and any remediation.
- [x] [FINAL02](plan.md#local) Verify the staged scope, local documentation and final commit series.

### Evidence

#### EV-004

**Archived** `FINAL01`, `FINAL02`

_2026-12-17 · archive · 75cf984_

Transcribed the checked FINAL items from the original plan. No new verification or per-item run is claimed.
