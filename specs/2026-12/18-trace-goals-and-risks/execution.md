<!-- faber:execution v8 en -->

# Execution — trace goals and risks

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:68108fb1aed8d8be030a99a1d33cd9061a084fedd1a4e812f4b7cd95098daa73
     plan.md sha256:acc5b24026391128222ede569ad29a2b05a3e3c8f3dd1661a0623869200c2249 -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Inspect scope and risk references | 6 of 6 | — |
| M02: Render the approved reading layout | 5 of 5 | — |
| M03: Convert history and document the contract | 5 of 5 | — |
| FINAL: Final Validation | 2 of 2 | — |

### M01: Inspect scope and risk references

- [x] M01.TASK01: Validate optional items, nested responses, typed links and choice targets · [EV-011](#ev-011)
- [x] M01.TASK02: Expose the inspection in status and the read-only UI contract · [EV-009](#ev-009)
- [x] M01.VAL01 (AC-01, AC-02, AC-03, AC-04, AC-06, AC-07, AC-08, AC-09): Exercise both forms, identity and direction · [EV-001](#ev-001)
- [x] M01.VAL02 (AC-10, AC-11, AC-12, AC-19): Exercise invalid links, inert examples and pins · [EV-011](#ev-011)
- [x] M01.VAL03 (AC-13, AC-17): Compare status and API on controlled records · [EV-011](#ev-011)
- [x] M01.CLOSE01: Check the Go tests and generated contract before using the new inspection · [EV-011](#ev-011)

### M02: Render the approved reading layout

- [x] M02.TASK01: Present the declarations, responses and links in Read in both languages · [EV-013](#ev-013)
- [x] M02.TASK02: Verify source, reverse navigation, keyboard focus and long text in both themes · [EV-013](#ev-013)
- [x] M02.VAL01 (AC-14, AC-15): Test Read interaction and layout · [EV-013](#ev-013)
- [x] M02.VAL02 (AC-16): Follow the outage check to its validation and two evaluations · [EV-002](#ev-002)
- [x] M02.CLOSE01: Verify the rendered and source views on the converted records · [EV-013](#ev-013)

### M03: Convert history and document the contract

- [x] M03.TASK01: Compare preserved reports, original pins and unchanged work against every converted record · [EV-012](#ev-012)
- [x] M03.TASK02: Synchronize portable guidance, examples, documentation and ADR · [EV-003](#ev-003)
- [x] M03.VAL01 (AC-20): Confirm historical equivalence · [EV-012](#ev-012)
- [x] M03.VAL02 (AC-05, AC-18): Verify the examples and installation · [EV-003](#ev-003)
- [x] M03.CLOSE01: Account for every historical record and verify guidance against the shipped files · [EV-012](#ev-012)

### FINAL: Final Validation

- [x] FINAL01: Run `make ci-fast` and `make test-ui` on the integrated change · [EV-014](#ev-014)
- [x] FINAL02: Check each record and the final diff, including managed copies and the ADR · [EV-014](#ev-014)

## 2. Evidence

### EV-001

**Optional goals and risks are recognized, and broken links are detected**

- **Recorded** 2026-12-18 on 31d0152, uncommitted
- **Done** M01.TASK01, M01.TASK02
- **Passed** M01.VAL01–VAL03, M01.CLOSE01

Five focused TestScope checks and make test-short passed. Both formats recognize optional declarations. Duplicate IDs, empty responses, invalid targets, misplaced checks and changed execution pins are detected. Moving G-02 above G-01 and renaming it in a copy of the palette record preserved the link from FR-03. The compact tutorial passed with ordinary prose and with one exclusion.

The generated API contract passed. Across 12 specs the status and UI data agree on the scope and links. All 498 goal, exclusion, risk, requirement and criterion anchors matched their source lines. A Portuguese draft with two risks retained its bytes through requirements show. Breaking one check produced the same line 50 in the record check, status and API, with no active scope links.

The working diff was `96bba358ef76`.

### EV-002

**Read shows the records with their links, after a narrow column overflow was fixed**

- **Recorded** 2026-12-18 on 31d0152, uncommitted
- **Done** M02.TASK01, M02.TASK02
- **Passed** M02.VAL01, M02.VAL02, M02.CLOSE01

Read displayed all 12 records with their links and response groups. The web suite passed 314 tests. The browser suite exercised keyboard return, source navigation, both themes and untrusted tags. A long inline hash initially exceeded the narrow response column by 10 pixels. Accounting for both insets fixed the 360 and 1280 pixel checks.

On the local server, RISK-01 of 15-serve-spec-interface opened AC-33 and led to M04.VAL10 and EV-006. The first evaluation still passed the loaded Plan at review.md line 231 and raised REV-001 for a view never loaded at line 235. The second still records resolution at line 480. Neither result sets a status on the risk.

The working diff was `96bba358ef76`.

### EV-003

**Historical records keep their criteria, events and evaluations after the editorial pass**

- **Recorded** 2026-12-18 on 31d0152, uncommitted
- **Done** M03.TASK01, M03.TASK02
- **Passed** M03.VAL01, M03.VAL02, M03.CLOSE01

All 11 historical records matched the preserved inspections. The editorial pass identified 34 goals, 43 exclusions, 48 risks, 49 mitigations and 25 checks. It left the decision challenge as prose. Original pins matched the complete inputs, and deliberately altered inputs were refused before writing. The comparison retained all 150 criteria, 168 events and 43 evaluations including their decisions, findings and unknowns. Only the two verified pins changed in each historical execution. The review bytes were identical.

The installed guide and skills matched the shipped files. The documented compact and full examples passed. The palette record retained NG-01 for the light theme and AC-06 on FR-07 for explicit colors. make docs-check, faber docs check, faber adr check 0016 and make self-check passed.

The working diff was `96bba358ef76`.

### EV-004

**The full gate and 45 browser checks pass with nothing released**

- **Recorded** 2026-12-18 on 31d0152, uncommitted
- **Passed** FINAL01, FINAL02: make ci-fast passed with 92.9% Go coverage and 314 web tests. make test-ui passed all 45 browser checks, including read_scope. All 47 present records passed their own checks. The historical comparison, managed file checks, ADR, shell syntax, ShellCheck and git diff --check passed. The working diff is local. No release or system installation was made.

The working diff was `96bba358ef76`.

### EV-005

**Paragraph validation, declaration detection and response shapes had gaps**

- **Recorded** 2026-12-18 on a3b2f3f
- **Reopened** M01.TASK01, M01.TASK02, M01.VAL02, M01.VAL03 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003), [REV-004](review.md#rev-004), [REV-006](review.md#rev-006)): EVAL-001 found gaps in paragraph validation, declaration detection, response shapes and the rule text supplied to Read.
- **Also reopened** M01.CLOSE01

### EV-006

**Read lost table targets, obscured focus and cut parts of wrapped rules**

- **Recorded** 2026-12-18 on a3b2f3f
- **Reopened** M02.TASK01, M02.TASK02, M02.VAL01 ([REV-004](review.md#rev-004), [REV-005](review.md#rev-005), [REV-006](review.md#rev-006)): Read lost targets on tables, obscured focus and omitted parts of wrapped rules.
- **Also reopened** M02.CLOSE01

### EV-007

**Two retrospective links needed correction against their original judgments**

- **Recorded** 2026-12-18 on a3b2f3f
- **Reopened** M03.TASK01, M03.VAL01 ([REV-007](review.md#rev-007), [REV-008](review.md#rev-008)): Two retrospective relationships require correction against their original judgments and complete execution pins.
- **Also reopened** M03.CLOSE01

### EV-008

**Integration and record checks must run again on the corrected revision**

- **Recorded** 2026-12-18 on a3b2f3f
- **Reopened** FINAL01, FINAL02 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003), [REV-004](review.md#rev-004), [REV-005](review.md#rev-005), [REV-006](review.md#rev-006), [REV-007](review.md#rev-007), [REV-008](review.md#rev-008)): Repeat local integration and all record checks on the corrected revision.

### EV-009

**Wrapped comments, mixed IDs and Setext responses are now caught by the parser**

- **Recorded** 2026-12-18 on a3b2f3f, uncommitted
- **Repairs** [EV-005](#ev-005)
- **Done** M01.TASK01, M01.TASK02 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003), [REV-004](review.md#rev-004), [REV-006](review.md#rev-006))
- **Passed** M01.VAL02, M01.VAL03, M01.CLOSE01

The new regression cases failed on the earlier parser. Wrapped comments now produce incomplete diagnostics, mixed IDs and Setext responses fail at the source, and discussion stays inert. The API supplies complete rule paragraphs and attaches table links to the inspected list marker. Seven TestScope cases, TestScopeStatus, TestRenderedRequirementDeclarations, TestAPIContract, make lint, make test-short and make fuzz FUZZ_TIME=3s passed. In 34 full and compact Portuguese cases, CLI, source bytes and API agreed. Paired copies preserved marks, five events and three evaluation states, rejected stale pins and isolated an invalid plan.

It covers working Go and API diff `580b9d7e682d`.

### EV-010

**Retesting found malformed or detached declarations still escaping the parser**

- **Recorded** 2026-12-18 on a3b2f3f, uncommitted
- **Reopened** M01.TASK01, M01.VAL02, M01.VAL03 ([REV-002](review.md#rev-002), [REV-003](review.md#rev-003)): Independent retesting found that NG 01 without its separator lost the diagnostic. A parenthetical instruction ending with a colon still looked like a response, while a detached Check with an AC target and a missing colon escaped. Recheck intent, placement and source lines before closing the parser work.
- **Also reopened** M01.CLOSE01

It covers working source diff `0dfff59224f1`.

### EV-011

**An independent review confirms the parser agrees across CLI and API, with 520 checks**

- **Recorded** 2026-12-18 on a3b2f3f, uncommitted
- **Repairs** [EV-010](#ev-010)
- **Done** M01.TASK01 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003), [REV-004](review.md#rev-004), [REV-006](review.md#rev-006))
- **Passed** M01.VAL02, M01.VAL03, M01.CLOSE01

The independent Go reviewer passed 520 checks against binary 02f2b0cb. Across compact and full Portuguese records with LF and CRLF, 240 valid, 72 incomplete and 208 invalid results agreed across requirements check, status, show and the UI API. Each of the 280 negative cases pointed to its source and suppressed the scope links.

All 132 malformed IDs were diagnosed, including mixed digits and missing separators. Instructions mentioning UTF-8, risk-based checks and calendar quarters stayed prose. Detached responses with a missing delimiter still failed. The paragraph check distinguished comments from literal code and autolinks, including at FR and NFR destinations. Setext headings that would lose a link now fail at the opener, even on an otherwise unreferenced rule.

Ten focused Go tests, make test-short, lint and all eight fuzz targets at three seconds each passed. An independent comparison found 498 unique declaration anchors and 81 responses across the 12 real specs. A paired API check kept five events, progress and two completed evaluations equal and preserved the pending evaluation. A stale input pin still invalidated execution.

It covers working Go and API diff `42945ddf37b7`.

### EV-012

**Three amended records keep their original wording, events and evaluations**

- **Recorded** 2026-12-18 on a3b2f3f, uncommitted
- **Repairs** [EV-007](#ev-007)
- **Done** M03.TASK01 ([REV-007](review.md#rev-007), [REV-008](review.md#rev-008))
- **Passed** M03.VAL01, M03.CLOSE01

The three amended records distinguish historical wording from the claims a link makes. The dated selector retains FR-01 and AC-01. Example filtering remains independent prose. The server separates FR-02 and NFR-05 with AC-03 from FR-03 with AC-04. A foreign Origin returned 200 without permission, and the 404 check concerns plain or encoded traversal in an API spec ID. The version record distinguishes immediate fixes for every pin from early termination of portal holds. The original wording of the server and both version summaries was checked against Git.

Before writing, I checked both pins against the original and converted records, rejected altered inputs in scratch copies and validated the replacements in a disposable project. Only the three requirements digests changed in historical execution files. For all eleven specs, 31d0152, a3b2f3f and the revised records passed 132 record checks and 132 source comparisons with 66 matching pins in the independent audit. The 168 events, 43 evaluations, 138 findings, 116 choices and 167 Unrecorded markers are preserved. All 31 check targets have validation, evidence and evaluation paths.

A fresh adoption passed all six checks. Both the compact Portuguese fixture and the full example from the installed guide passed requirements check and opened in Read. DEC-01 addressed RISK-02 while RISK-03 stayed unanswered. The palette reorder, tutorial with zero or one optional family, documentation checks and ADR 0016 passed.

It covers working historical diff `7421908aefdc`.

### EV-013

**Table links, hints in tall groups and rule previews work in Read**

- **Recorded** 2026-12-18 on a3b2f3f, uncommitted
- **Repairs** [EV-006](#ev-006)
- **Done** M02.TASK01, M02.TASK02 ([REV-004](review.md#rev-004), [REV-005](review.md#rev-005), [REV-006](review.md#rev-006))
- **Passed** M02.VAL01, M02.CLOSE01

The web checks passed 314 tests. All 46 checks in make test-ui passed, including the new table and keyboard cases. Table headers kept the declaration body once, both mitigation links, both check targets and the reverse path. The NFR preview included the exception on the continuation line and excluded a separate note.

The first retest found a hint outside the viewport in a group taller than the screen. The regression failed on link 28 before the repair. With the hint anchored to the current link in tall groups and space reserved for the second column, 72 browser cases passed across 360 and 1280 pixels, two heights and both themes. Hit testing reached both the link and hint. Page Down and Page Up scrolled a 900-character token. Escape retained focus. The independent reviewer verified identical served assets across the last parser edit and repeated the table, long ID and tall group cases on 02f2b0cb.

Read and Source both located the three corrected historical risks. The server outage check led to AC-33, M04.VAL10 and [EV-006](#ev-006). The review still showed a pass for the loaded Plan at line 231, the unloaded view finding and the separate resolution at line 480.

It covers working source and test diff `18195bca77a2`.

### EV-014

**The repaired revision passes the full web, browser and record checks**

- **Recorded** 2026-12-18 on a3b2f3f, uncommitted
- **Repairs** [EV-008](#ev-008)
- **Passed** FINAL01, FINAL02 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003), [REV-004](review.md#rev-004), [REV-005](review.md#rev-005), [REV-006](review.md#rev-006), [REV-007](review.md#rev-007), [REV-008](review.md#rev-008))

make ci-fast passed on the combined repair. Go coverage was 93.0 percent. All 314 web tests and all 46 browser checks in make test-ui passed. The checks included the 55-target group, a long declaration ID, a long rule preview, table responses, untrusted content and keyboard navigation. ShellCheck passed on both browser scripts.

All twelve specs passed inspection of the present records and a source comparison against the UI API. The eleven historical specs retain all 44 records and 22 verified current input pins. Requirements, plan, execution and the original blocked review passed their structural checks. The harness verified 19 managed files. Documentation, ADR 0016 and git diff --check passed. The revision fingerprint excludes this execution record and the pending assessment.

The working diff was `5e6425c4731f`.
