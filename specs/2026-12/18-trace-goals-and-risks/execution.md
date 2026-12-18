<!-- faber:execution v2 -->
# Execution — trace goals and risks

[Plan](plan.md) · [Requirements](requirements.md)

<!-- plan.md sha256:b18ad64bbe6526cc36a8cc1ef732b10d766a3ae64fa77baccdf68b634a50eecf
     requirements.md sha256:90b7e66e19f69014e604b47b70b9ecd43132794e7ec7bdd99351e83fc216889e -->

## M01: Inspect scope and risk references

### Tasks

- [x] [M01.TASK01](plan.md#m01-tasks) Validate optional items, nested responses, typed links and choice targets.
- [x] [M01.TASK02](plan.md#m01-tasks) Expose the inspection in status and the read-only UI contract.

### Validations

- [x] [M01.VAL01](plan.md#m01-validations) Exercise both forms, identity and direction. (AC-01, AC-02, AC-03, AC-04, AC-06, AC-07, AC-08, AC-09)
- [x] [M01.VAL02](plan.md#m01-validations) Exercise invalid links, inert examples and pins. (AC-10, AC-11, AC-12, AC-19)
- [x] [M01.VAL03](plan.md#m01-validations) Compare status and API on controlled records. (AC-13, AC-17)

### Closure criteria

- [x] [M01.CLOSE01](plan.md#m01-closure-criteria) Check the Go tests and generated contract before using the new inspection.

### Evidence

#### EV-001

**Completed** `M01.TASK01`, `M01.TASK02`, `M01.VAL01`, `M01.VAL02`, `M01.VAL03`, `M01.CLOSE01`

_2026-12-18 · local · working diff 96bba358ef76 over 31d0152_

Five focused TestScope checks and make test-short passed. Both formats recognize optional declarations. Duplicate IDs, empty responses, invalid targets, misplaced checks and changed execution pins are detected. Moving G-02 above G-01 and renaming it in a copy of the palette record preserved the link from FR-03. The compact tutorial passed with ordinary prose and with one exclusion.

The generated API contract passed. Across 12 specs the status and UI data agree on the scope and links. All 498 goal, exclusion, risk, requirement and criterion anchors matched their source lines. A Portuguese draft with two risks retained its bytes through requirements show. Breaking one check produced the same line 50 in the record check, status and API, with no active scope links.

## M02: Render the approved reading layout

### Tasks

- [x] [M02.TASK01](plan.md#m02-tasks) Present the declarations, responses and links in Read in both languages.
- [x] [M02.TASK02](plan.md#m02-tasks) Verify source, reverse navigation, keyboard focus and long text in both themes.

### Validations

- [x] [M02.VAL01](plan.md#m02-validations) Test Read interaction and layout. (AC-14, AC-15)
- [x] [M02.VAL02](plan.md#m02-validations) Follow the outage check to its validation and two evaluations. (AC-16)

### Closure criteria

- [x] [M02.CLOSE01](plan.md#m02-closure-criteria) Verify the rendered and source views on the converted records.

### Evidence

#### EV-002

**Completed** `M02.TASK01`, `M02.TASK02`, `M02.VAL01`, `M02.VAL02`, `M02.CLOSE01`

_2026-12-18 · local · working diff 96bba358ef76 over 31d0152_

Read displayed all 12 records with their links and response groups. The web suite passed 314 tests. The browser suite exercised keyboard return, source navigation, both themes and untrusted tags. A long inline hash initially exceeded the narrow response column by 10 pixels. Accounting for both insets fixed the 360 and 1280 pixel checks.

On the local server, RISK-01 of 15-serve-spec-interface opened AC-33 and led to M04.VAL10 and EV-006. The first evaluation still passed the loaded Plan at review.md line 231 and raised REV-001 for a view never loaded at line 235. The second still records resolution at line 480. Neither result sets a status on the risk.

## M03: Convert history and document the contract

### Tasks

- [x] [M03.TASK01](plan.md#m03-tasks) Compare preserved reports, original pins and unchanged work against every converted record.
- [x] [M03.TASK02](plan.md#m03-tasks) Synchronize portable guidance, examples, documentation and ADR.

### Validations

- [x] [M03.VAL01](plan.md#m03-validations) Confirm historical equivalence. (AC-20)
- [x] [M03.VAL02](plan.md#m03-validations) Verify the examples and installation. (AC-05, AC-18)

### Closure criteria

- [x] [M03.CLOSE01](plan.md#m03-closure-criteria) Account for every historical record and verify guidance against the shipped files.

### Evidence

#### EV-003

**Completed** `M03.TASK01`, `M03.TASK02`, `M03.VAL01`, `M03.VAL02`, `M03.CLOSE01`

_2026-12-18 · local · working diff 96bba358ef76 over 31d0152_

All 11 historical records matched the preserved inspections. The editorial pass identified 34 goals, 43 exclusions, 48 risks, 49 mitigations and 25 checks. It left the decision challenge as prose. Original pins matched the complete inputs, and deliberately altered inputs were refused before writing. The comparison retained all 150 criteria, 168 events and 43 evaluations including their decisions, findings and unknowns. Only the two verified pins changed in each historical execution. The review bytes were identical.

The installed guide and skills matched the shipped files. The documented compact and full examples passed. The palette record retained NG-01 for the light theme and AC-06 on FR-07 for explicit colors. make docs-check, faber docs check, faber adr check 0016 and make self-check passed.

## FINAL: Final Integrated Validation

### Local

- [x] [FINAL01](plan.md#local) Run `make ci-fast` and `make test-ui` on the integrated change.
- [x] [FINAL02](plan.md#local) Check each record and the final diff, including managed copies and the ADR.

### Evidence

#### EV-004

**Completed** `FINAL01`, `FINAL02`

_2026-12-18 · local · working diff 96bba358ef76 over 31d0152_

make ci-fast passed with 92.9% Go coverage and 314 web tests. make test-ui passed all 45 browser checks, including read_scope. All 47 present records passed their own checks. The historical comparison, managed file checks, ADR, shell syntax, ShellCheck and git diff --check passed. The working diff is local. No release or system installation was made.
