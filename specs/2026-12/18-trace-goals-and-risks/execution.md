<!-- faber:execution v7 en -->
# Execution — trace goals and risks

- **Plan** [plan.md](plan.md)
- **Requirements** [requirements.md](requirements.md)

<!-- faber:baseline
     plan.md sha256:8535adc48a4bd9fa2332734c09fa0d0d49057d2aa1016f702362fba14fa332b1
     requirements.md sha256:54f70fa1d77366d195b3bd6798994cc3f5b7377650244cb073dc0381e4736b99 -->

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

#### EV-005

**Reopened** `M01.TASK01`, `M01.TASK02`, `M01.VAL02`, `M01.VAL03`, `M01.CLOSE01`

_2026-12-18 · local · a3b2f3f_

**Findings** REV-001, REV-002, REV-003, REV-004, REV-006

EVAL-001 found gaps in paragraph validation, declaration detection, response shapes and the rule text supplied to Read.

#### EV-009

**Completed** `M01.TASK01`, `M01.TASK02`, `M01.VAL02`, `M01.VAL03`, `M01.CLOSE01`

_2026-12-18 · local · working Go and API diff 580b9d7e682d over a3b2f3f_

**Findings** REV-001, REV-002, REV-003, REV-004, REV-006

The new regression cases failed on the earlier parser. Wrapped comments now produce incomplete diagnostics, mixed IDs and Setext responses fail at the source, and discussion stays inert. The API supplies complete rule paragraphs and attaches table links to the inspected list marker. Seven TestScope cases, TestScopeStatus, TestRenderedRequirementDeclarations, TestAPIContract, make lint, make test-short and make fuzz FUZZ_TIME=3s passed. In 34 full and compact Portuguese cases, CLI, source bytes and API agreed. Paired copies preserved marks, five events and three evaluation states, rejected stale pins and isolated an invalid plan.

#### EV-010

**Reopened** `M01.TASK01`, `M01.VAL02`, `M01.VAL03`, `M01.CLOSE01`

_2026-12-18 · local · working source diff 0dfff59224f1 over a3b2f3f_

**Findings** REV-002, REV-003

Independent retesting found that NG 01 without its separator lost the diagnostic. A parenthetical instruction ending with a colon still looked like a response, while a detached Check with an AC target and a missing colon escaped. Recheck intent, placement and source lines before closing the parser work.

#### EV-011

**Completed** `M01.TASK01`, `M01.VAL02`, `M01.VAL03`, `M01.CLOSE01`

_2026-12-18 · local · working Go and API diff 42945ddf37b7 over a3b2f3f_

**Findings** REV-001, REV-002, REV-003, REV-004, REV-006

The independent Go reviewer passed 520 checks against binary 02f2b0cb. Across compact and full Portuguese records with LF and CRLF, 240 valid, 72 incomplete and 208 invalid results agreed across requirements check, status, show and the UI API. Each of the 280 negative cases pointed to its source and suppressed the scope links.

All 132 malformed IDs were diagnosed, including mixed digits and missing separators. Instructions mentioning UTF-8, risk-based checks and calendar quarters stayed prose. Detached responses with a missing delimiter still failed. The paragraph check distinguished comments from literal code and autolinks, including at FR and NFR destinations. Setext headings that would lose a link now fail at the opener, even on an otherwise unreferenced rule.

Ten focused Go tests, make test-short, lint and all eight fuzz targets at three seconds each passed. An independent comparison found 498 unique declaration anchors and 81 responses across the 12 real specs. A paired API check kept five events, progress and two completed evaluations equal and preserved the pending evaluation. A stale input pin still invalidated execution.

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

#### EV-006

**Reopened** `M02.TASK01`, `M02.TASK02`, `M02.VAL01`, `M02.CLOSE01`

_2026-12-18 · local · a3b2f3f_

**Findings** REV-004, REV-005, REV-006

Read lost targets on tables, obscured focus and omitted parts of wrapped rules.

#### EV-013

**Completed** `M02.TASK01`, `M02.TASK02`, `M02.VAL01`, `M02.CLOSE01`

_2026-12-18 · local · working source and test diff 18195bca77a2 over a3b2f3f_

**Findings** REV-004, REV-005, REV-006

The web checks passed 314 tests. All 46 checks in make test-ui passed, including the new table and keyboard cases. Table headers kept the declaration body once, both mitigation links, both check targets and the reverse path. The NFR preview included the exception on the continuation line and excluded a separate note.

The first retest found a hint outside the viewport in a group taller than the screen. The regression failed on link 28 before the repair. With the hint anchored to the current link in tall groups and space reserved for the second column, 72 browser cases passed across 360 and 1280 pixels, two heights and both themes. Hit testing reached both the link and hint. Page Down and Page Up scrolled a 900-character token. Escape retained focus. The independent reviewer verified identical served assets across the last parser edit and repeated the table, long ID and tall group cases on 02f2b0cb.

Read and Source both located the three corrected historical risks. The server outage check led to AC-33, M04.VAL10 and EV-006. The review still showed a pass for the loaded Plan at line 231, the unloaded view finding and the separate resolution at line 480.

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

#### EV-007

**Reopened** `M03.TASK01`, `M03.VAL01`, `M03.CLOSE01`

_2026-12-18 · local · a3b2f3f_

**Findings** REV-007, REV-008

Two retrospective relationships require correction against their original judgments and complete execution pins.

#### EV-012

**Completed** `M03.TASK01`, `M03.VAL01`, `M03.CLOSE01`

_2026-12-18 · local · working historical diff 7421908aefdc over a3b2f3f_

**Findings** REV-007, REV-008

The three amended records distinguish historical wording from the claims a link makes. The dated selector retains FR-01 and AC-01. Example filtering remains independent prose. The server separates FR-02 and NFR-05 with AC-03 from FR-03 with AC-04. A foreign Origin returned 200 without permission, and the 404 check concerns plain or encoded traversal in an API spec ID. The version record distinguishes immediate fixes for every pin from early termination of portal holds. The original wording of the server and both version summaries was checked against Git.

Before writing, I checked both pins against the original and converted records, rejected altered inputs in scratch copies and validated the replacements in a disposable project. Only the three requirements digests changed in historical execution files. For all eleven specs, 31d0152, a3b2f3f and the revised records passed 132 record checks and 132 source comparisons with 66 matching pins in the independent audit. The 168 events, 43 evaluations, 138 findings, 116 choices and 167 Unrecorded markers are preserved. All 31 check targets have validation, evidence and evaluation paths.

A fresh adoption passed all six checks. Both the compact Portuguese fixture and the full example from the installed guide passed requirements check and opened in Read. DEC-01 addressed RISK-02 while RISK-03 stayed unanswered. The palette reorder, tutorial with zero or one optional family, documentation checks and ADR 0016 passed.

## FINAL: Final Integrated Validation

### Local

- [x] [FINAL01](plan.md#local) Run `make ci-fast` and `make test-ui` on the integrated change.
- [x] [FINAL02](plan.md#local) Check each record and the final diff, including managed copies and the ADR.

### Evidence

#### EV-004

**Completed** `FINAL01`, `FINAL02`

_2026-12-18 · local · working diff 96bba358ef76 over 31d0152_

make ci-fast passed with 92.9% Go coverage and 314 web tests. make test-ui passed all 45 browser checks, including read_scope. All 47 present records passed their own checks. The historical comparison, managed file checks, ADR, shell syntax, ShellCheck and git diff --check passed. The working diff is local. No release or system installation was made.

#### EV-008

**Reopened** `FINAL01`, `FINAL02`

_2026-12-18 · local · a3b2f3f_

**Findings** REV-001, REV-002, REV-003, REV-004, REV-005, REV-006, REV-007, REV-008

Repeat local integration and all record checks on the corrected revision.

#### EV-014

**Completed** `FINAL01`, `FINAL02`

_2026-12-18 · local · working diff 5e6425c4731f over a3b2f3f_

**Findings** REV-001, REV-002, REV-003, REV-004, REV-005, REV-006, REV-007, REV-008

make ci-fast passed on the combined repair. Go coverage was 93.0 percent. All 314 web tests and all 46 browser checks in make test-ui passed. The checks included the 55-target group, a long declaration ID, a long rule preview, table responses, untrusted content and keyboard navigation. ShellCheck passed on both browser scripts.

All twelve specs passed inspection of the present records and a source comparison against the UI API. The eleven historical specs retain all 44 records and 22 verified current input pins. Requirements, plan, execution and the original blocked review passed their structural checks. The harness verified 19 managed files. Documentation, ADR 0016 and git diff --check passed. The revision fingerprint excludes this execution record and the pending assessment.
