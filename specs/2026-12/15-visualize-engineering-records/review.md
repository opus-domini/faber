<!-- faber:review v2 -->
# Independent review — visualize engineering records

> Record · en · `specs/2026-12/15-visualize-engineering-records/review.md`
> Requirements: `specs/2026-12/15-visualize-engineering-records/requirements.md`

<!-- faber:index -->
**Last complete** · [EVAL-006](#eval-006) · **Pending** · —

| Evaluation | Date | Phase | Revision | Verdict | Open |
| --- | --- | --- | --- | --- | ---: |
| [EVAL-006](#eval-006) | 2026-12-15 | local | 79781b9 on codex/visualize-engi… | APPROVED | 2 |
| [EVAL-005](#eval-005) | 2026-12-15 | local | 8fc6872 on codex/visualize-engi… | APPROVED | 6 |
| [EVAL-004](#eval-004) | 2026-12-15 | local | 69a869e on codex/visualize-engi… | CHANGES_REQUESTED | 5 |
| [EVAL-003](#eval-003) | 2026-12-15 | local | a55d3f2 on codex/visualize-engi… | CHANGES_REQUESTED | 16 |
| [EVAL-002](#eval-002) | 2026-12-15 | local | Working diff b5868b25a5ad over … | APPROVED | 0 |
| [EVAL-001](#eval-001) | Unrecorded | local | 0c84b18ae18411276fb6deb4142f975… | BLOCKED | 8 |
<!-- /faber:index -->

## EVAL-001

> Date: Unrecorded
> Phase: local
> Revision: 0c84b18ae18411276fb6deb4142f975715f6778e on codex/visualize-engineering-records, five commits over main at 1d8e565ad690eabfca191901933849dd2a960f90
> Verdict: BLOCKED

### 1. Executive Summary

Five blockers and three major findings remain open. A reader can see an approval attached to the base of a change, an approval with no recorded revision, or the wrong revision for evidence written by Faber itself. These are sufficient reasons to withhold integration. The other findings concern missing diagnostics, lost navigation context and the fidelity of the embedded records.

The two historical desktop examples worked at both requested sizes. The long history remained legible, each reopening opened its own passage, and selecting the lower branch stopped the highlight there. The findings below can be addressed within this design.

### 2. Verification by Axis

**Scope and method.** Reviewed `git diff 1d8e565...0c84b18`, 42 files, 4,144 additions and 112 deletions. The branch was clean and matched the pushed ref before the audit. The same HEAD, clean index, clean working tree and diff size were confirmed again before creating this report. I inspected the Make targets and scripts, ran `make ci-fast test-preview test-upgrade` on that checkout and exercised the built binary in a disposable project under `.work/tmp/`. Only copies of historical records and synthetic records were edited in that project. This is a local verification of the pushed commit. Remote CI, a release and an installation on the user's machine were outside this evaluation.

**Requirements.** FR-01 through FR-04, FR-06, FR-10 and FR-13 through FR-15 worked in the exercised scenarios. FR-05 and FR-09 lose diagnostics, FR-07 can misstate evidence metadata, FR-08 and FR-11 lose review scope, and FR-11, FR-12 and FR-16 have navigation gaps. NFR-01, NFR-04 and NFR-05 held in the checks below. NFR-02, NFR-03 and NFR-06 need fixes. No catalog, server, automatic refresh or record editing was introduced by the renderer.

**Architecture.** The CLI owns selection and output. The renderer consumes the inspected documents and uses the existing workspace and atomic write paths. The dependency rules pass. Reconstructing a revision from a free-form string and locating declarations by rendered list text both bypass information already available in the records.

**Correctness.** Slug resolution, refusal paths, prediction, refresh, separate final checks and the ordinary same-day review sequence passed. The findings exercise values accepted by the real writer, incomplete input and browser interactions outside the scripted path.

**Security and supply chain.** The patch uses the existing Markdown library and embeds the assets. I checked the inert node renderer, script hash, confined paths, symlink refusals, prepared workspace and mode `0600` for the output file. The copied snapshot worked offline. Hostile examples stayed readable and inert. No new external runtime, dependency pin, credential or binary in specs was found.

**Tests.** Fast checks passed with zero lint issues, 92.3% Go statement coverage under the race detector and 6/6 repository checks. The browser and upgrade suites passed. Additional checks used `agent-browser` over `file://` and compared decoded records with `show` and SHA-256. The script at `scripts/test-preview.sh:20-23` focuses elements directly before pressing Enter. This tests activation but can hide missing focus and lost scroll position. The malformed-plan test at lines 265–277 checks the tile and reader without using the diagnostic buttons.

**Documentation and operation.** Help, advertised capabilities, the managed skill, records guide, workspace guide, CLI reference, workflow and ADRs describe a complete, disposable file. The managed files matched their embedded copies. ADR 0011 remains Proposed. The promises about revision scope, original bytes and malformed inputs are stronger than the behavior observed below.

### 3. AC Traceability

- AC-01: PASS — `TestPreviewRender` selected the same dated file by slug from a subdirectory and by ID with `-C`, with consistent JSON and an encoded space and hash in the URL.
- AC-02: PASS — `TestPreviewRender` checked ambiguous and unknown selectors, usage errors, error documents, preserved output and separate dated paths.
- AC-03: PASS — `TestPreviewRender` checked dry runs before and after publication, missing URL, unchanged output and blocked destinations in both modes.
- AC-04: PASS — `TestSnapshot`, `make test-preview` and the offline draft and four-record runs covered absent stages, research alone, all five fragments, reader formatting and the review ending. All four UTF-8 sources matched `show` byte for byte.
- AC-05: PASS — The two-milestone browser case showed 4/6 marked, two open and two other open final checks. The fenced item was ignored. Open only showed M02.VAL01 in its group and the source opened line 28.
- AC-06: FAIL — `TestPreviewFacts` and the browser kept the normal batch at lines 158, 159 and 169, both AC links and the prose-only exclusion. A legal phase shifted the recorded revision into the explanation and an example gained a duplicate trace target. See REV-003 and REV-008.
- AC-07: PASS — `TestPreviewFacts` and `make test-preview` kept first, second and third in order with APPROVED, CHANGES_REQUESTED and PENDING. Both completed results opened their own explanations. REV-002 covers a different partial state.
- AC-08: PASS — The palette snapshot showed 25/25, 4/4, local approval at 8456290 and REV-009 open at review. The correction at plan line 175 remained separate.
- AC-09: FAIL — The browser agreed with `status` on partial, invalid and unrecognized plans and withheld totals. The plan panel replaced the diagnostic at line 140 or 1 with object text. See REV-004.
- AC-10: FAIL — `TestSnapshot`, `TestPreviewFacts` and the browser refresh test passed for UTF-8. The embedded source of an unrecognized record failed to reproduce the advertised digest in REV-007.
- AC-11: PASS — `TestSnapshot`, `TestEmbeddedPreview` and `make test-preview` covered inert examples, rejected remote prototypes, isolated file navigation offline and zero additional resource entries.
- AC-12: PASS — `TestPreviewRender`, `TestPreparedWorkspace` and the safe filesystem tests covered preparation, policy, tracking, linked input and output, preserved previous output and unchanged status after cleanup. Publication uses a closed temporary file and atomic replacement.
- AC-13: FAIL — Both widths and both languages ran. A keyboard user lost focus on return from the plan at both widths, and chapter selection moved focus outside the desktop viewport. See REV-005.
- AC-14: PASS — `make test-upgrade` and contract checks verified the installed skill and update. The skill separates `#plan` from checked mockups. Help, capabilities and the existing workflow checks passed.
- AC-15: FAIL — A four-record overview gave the base as the reviewed revision. A clean approval omitted the revision and a partial evaluation could claim approval without one. See REV-001 and REV-002.
- AC-16: FAIL — Title search, all 19 choices, filtering, the selected validation and stale-target handling worked. The compact selector reset to the beginning after the return trip in REV-006.
- AC-17: PASS — In latest-stable-versions, diagram and text showed M04.VAL03 and M05.VAL03. Only the latter reopened. At f0254f2 the AC-08 result was PASS and the verdict was CHANGES_REQUESTED.
- AC-18: PASS — Keyboard selection of System, Light, Dark and System again with both device preferences changed the palette only in System. M19.VAL06, Open only, the diagram, source and return focus survived.
- AC-19: PASS — `make test-preview` checked 8/9, 4/6 and 0/4, waiting closures, all four closure passages, the last validation and the separate 2/4 closure case at M17.
- AC-20: PASS — At 1117 × 1279 and 1366 × 768, M05.VAL03 showed its history and reason at line 263. The source and AC-08 round trip restored focus. Repeated with filtered M19.VAL06 at line 171 and AC-01.
- AC-21: PASS — `make test-preview` followed a marked item outside Open only and returned to the filtered rows. M01.CLOSE01 displayed both absences and no validation diagram.
- AC-22: PASS — At both desktop sizes all seven M02.TASK03 events fit, the initial reason was line 173, and lines 139 and 175 were individually selectable. The last selection survived resizing.
- AC-23: PASS — Both desktop sizes kept AC-12's one-event and five-event branches distinct. Lines 151 and 165 led to separate reasons. Text mode and the plan retained line 165. Three PASS results appeared alongside two change requests and one approval.

### 4. Findings

#### REV-001: The overview can attribute approval to the base commit [BLOCKER]

`internal/preview/records.js:241-243` takes the first hexadecimal word from the free-form revision. `internal/preview/app.js:297-303,333-350` uses it as the exclusive scope of the verdict when findings remain. `internal/preview/trace.js:143-155` repeats the shortened value.

A four-record case with a recognized review, `Revision: base 1111111 to head 2222222`, APPROVED and one open MINOR showed “The verdict applies only to revision 1111111”. Trace also labeled the approval `1111111`. The full review correctly retained the range. With no open findings, the actual latest-stable-versions overview showed Approved and local without `69872f5`. A person presenting the summary can cite the wrong revision.

Show the declared revision with the phase on every overview. Abbreviate only an unambiguous standalone identifier. Preserve the meaning of a range and make the whole description available. Assert the overview and Trace with a range and a clean approval.

#### REV-002: An unfinished evaluation appears approved without a revision [BLOCKER]

`internal/preview/render.go:111-117` includes every evaluation in a partial review. `internal/preview/records.js:247-264,291-309` and `internal/preview/app.js:297-303` treat the verdict token as sufficient to show a completed decision.

In a review with an APPROVED token, no Revision line and AC-02 still PENDING, `review check` reported a partial record with missing revision and result at lines 2 and 12. The overview and review detail said Approved and 0 open at review. Trace showed APPROVED with a blank revision. A separate partial-record notice did not identify which evaluation was incomplete.

Carry completeness per evaluation from inspection. Keep the original tokens readable, label the incomplete evaluation as such and withhold its derived summary. Test a missing revision and an unfinished result alongside an earlier complete decision. Preserve the ordinary pending re-evaluation case.

#### REV-003: Writer-accepted metadata changes the meaning of evidence [BLOCKER]

`internal/spec/edit.go:34-41` accepts a single-line phase or revision containing ` · `. `internal/spec/record.go:86,121-123` writes that separator literally. The new parser at `internal/spec/passages.go:70-90` splits at the first four separators.

On the dense fixture, `plan record` accepted `--done M19.VAL06 --phase 'local · integration' --revision abc1234 --evidence 'repeat only'` with the current digest. In the rendered event at line 173, phase was `local`, revision was `integration` and the explanation was `abc1234 · repeat only`. The association survived but a developer reading the evidence lost the actual revision.

Encode the separator in metadata when writing, using the existing literal encoding, and decode after splitting. Keep separators in the explanation intact. Add a round-trip test from the actual writer through the renderer for each field and their combination. Avoid assigning guessed metadata to ambiguous historical text.

#### REV-004: Unavailable views replace diagnostic links with object text [BLOCKER]

`internal/preview/records.js:60-81` nests an array of diagnostic buttons inside a second array. `internal/preview/app.js:66-70` flattens one level, then the browser converts the remaining array to text.

Open `#plan` for the dense fixture after replacing TASK09's text with a placeholder, duplicating M19.TASK08, or dropping the format marker. The three cases showed `[object HTMLButtonElement]` after Read record and zero diagnostic buttons inside the view. The expected lines were 140, 140 and 1. Sources retained the diagnostics, so the failure is specific to the unavailable view.

Spread the diagnostic nodes into the list of children. In each malformed case, compare the panel text and line with `status`, activate the button and check the highlighted source. Include a record with several diagnostics.

#### REV-005: Keyboard return loses the active passage [BLOCKER]

`internal/preview/records.js:204-235` rebuilds disclosure state from `state.ev` alone. A manually opened entry is absent from the state saved by `internal/preview/app.js:142-180`. The chapter handler at `internal/preview/records.js:151-154` also scrolls to the top after focus restoration.

At both 360 and 1440 pixels in the palette example, open Evidence, expand line 139, Tab to M02.TASK03, press Enter and use the page's return control. The disclosure closed, focus landed on BODY and the next Tab went to Read plan. At 1440 × 900 in Requirements, Tab from chapter 9 to 10 and press Enter. The focused control moved from y=577 to y=983, outside the viewport.

Restore expanded entries before focusing their links. Keep the selected chapter visible or focus its visible heading. Test actual Tab and Enter sequences, active element and bounding rectangles after the return, without re-focusing the expected destination in the test.

#### REV-006: Reopening the compact milestone selector loses its position [MAJOR]

`internal/preview/plan.js:28-33,125-130` rebuilds the picker on every open. `internal/preview/app.js:142-149` tracks scroll positions only inside the main element. The modal list is outside it.

At 360 × 900, use Open only and Tab from the search field to M19. The list scrolled to 781 px. Select M19, inspect VAL06, follow AC-01, return and reopen the index. M19 was still selected, but the list was back at 0 and its selected row started at y=1461, below the list bottom at y=749. Resuming near the end requires searching again.

Retain picker position while the query is unchanged and bring the current milestone into view on first open. Extend `scripts/test-preview.sh:191-201` to reopen the selector after the trace round trip and check the selected row against the visible list bounds.

#### REV-007: Invalid UTF-8 silently breaks the source digest [MAJOR]

`internal/spec/passages.go:11-12` returns the inspected bytes as a Go string. `internal/preview/render.go:97-102,131` serializes the string through JSON, which replaces invalid UTF-8 before the outer base64 encoding.

For a legacy requirements file containing `Old plan, caf` followed by bytes `e9 0a`, `requirements show` and the advertised digest agreed on `934ce16d75cd192f61600c97fa7ddc896fa2afae97fb6348207d98e1212bfd1d`. The successfully rendered source ended in `ef bf bd 0a` and hashed to `3f5414a7e7b66aa9c01f04cca63ab6995c60b0aa4e0e5c8386f68c12dd95ee72`. The snapshot cannot supply the original bytes it claims to contain.

Preserve source bytes losslessly through serialization, make decoding problems explicit in the reader and test the decoded source against `show` for malformed input. Keep independent records accessible.

#### REV-008: Example prose can steal the return link of a declared criterion [MAJOR]

`internal/preview/records.js:168-176` matches rendered list text and ignores the declaration location known to `internal/spec/structure.go:63-89`.

Add `- **AC-01**: Example only.` under Purpose, keeping `- AC-01: One batch.` under Criteria. The requirements and plan were both recognized. The reader produced two `read-AC-01` IDs. Opening Trace from the actual criterion and returning focused the example under Purpose.

Use the inspected declaration's source location to identify the rendered item. Only that item should receive a trace button. Assert one unique target and keyboard return to the declaration in the presence of formatted examples.

### 5. Recommended Next Steps

Correct review scope and the writer-to-reader round trip first. Cover malformed records and navigation with failing cases that exercise the visible controls. Then rerun the fast gate, browser and upgrade suites and the two historical desktop checks. Reassess a distinct revision against all eight findings before integration.

## EVAL-002

> Date: 2026-12-15
> Phase: local
> Revision: Working diff b5868b25a5ad over 0c84b18
> Verdict: APPROVED

### 1. Executive Summary

Criteria · 23 pass. Findings · 8 resolved · 0 open.

### 2. Verification by Axis

#### Local verification

All eight findings are resolved. All 23 criteria passed. No new findings were identified in the reviewed changes.

The starting point was `0c84b18` on `codex/visualize-engineering-records`. I reviewed the uncommitted fixes, tests and plan evidence in `git diff --no-ext-diff --binary HEAD` with SHA-256 `b5868b25a5ad88d41f2c7f2b2e08e0c115d0e4a129933c27a9d474e026e8218d`. The product and test portion under `internal/` and `scripts/` had digest `e04f97eaacebf01e2decb2cf3e7d54aa5d8640e88fc8640bbd695a702376cb8f`. The only untracked file was this report. Its original digest was `64f8dda9cd53ea343095592e7f478a9bd1a61461dac9629a27dfb0655bee19de`. The starting status, diff and original report were unchanged when verification finished.

`make ci-fast test-preview test-upgrade fuzz FUZZ_TIME=2s` passed. The race-enabled Go suite measured 92.4% coverage. Lint reported zero issues, all six repository checks passed and all seven fuzz targets ran. I also checked the changed shell script with ShellCheck and the embedded JavaScript with `node --check`. I replayed the historical cases and additional synthetic cases in an offline browser against freshly generated files.

The domain inspector owns evaluation completeness and evidence boundaries. The renderer uses inspected locations, preserves the original bytes and keeps the public status fields unchanged. The offline, confined output path and inert reader still passed their checks. Help and documentation agree with the exercised workflow. This verdict covers the local working diff. Remote CI, publishing and installation were outside this review.

### 3. AC Traceability

- AC-01: PASS — `TestPreviewRender` checked a subdirectory, `-C`, slug, dated ID, JSON and the encoded file URL with spaces and a hash.
- AC-02: PASS — `TestPreviewRender` exercised ambiguous, unknown, missing and unsafe selectors, distinct outputs and failure documents.
- AC-03: PASS — `TestPreviewRender` checked both dry-run states and refused blocked destinations without changing prior output.
- AC-04: PASS — The draft, research-only and four-record cases covered absent stages and all five fragments. The four embedded sources matched `show`. The table, quotation, Mermaid source and final review paragraph remained readable.
- AC-05: PASS — The two-milestone run showed 4/6 marked and two separate open final checks. Open only isolated M02.VAL01 in its group. Its source opened at L28. The fenced checkbox was excluded.
- AC-06: PASS — `TestPreviewFacts` and browser navigation covered a shared validation, two branches, three ordered events in two sections and the prose-only exclusion. REV-003 and REV-008 now pass.
- AC-07: PASS — The same-day approval, request for changes and draft retained their own scope, results and explanations. REV-002 also covers premature approval.
- AC-08: PASS — The palette example kept 25/25, 4/4 and approval at 8456290 with REV-009 open. The L175 correction remained a plan event.
- AC-09: PASS — All three unreliable plan states kept source text, omitted derived totals and provided the diagnostic links verified in REV-004.
- AC-10: PASS — `TestSnapshot` and `TestPreviewFacts` checked time-only differences and replacement after inspection. Browser reload and regeneration preserved the expected revision. All four byte streams matched disk, `show` and `status` digests, including REV-007.
- AC-11: PASS — `TestEmbeddedPreview` refused remote prototypes. The copied snapshot passed the guard and ran offline with inert markup and no extra resource entries.
- AC-12: PASS — `TestPreparedWorkspace`, `TestPreviewRender` and filesystem tests passed preparation, Git policy, symlink, atomic output and cleanup checks.
- AC-13: PASS — The keyboard and viewport regressions in REV-005 passed alongside the 360 and 1440 px browser suite. English and Brazilian Portuguese navigation preserved the original record language.
- AC-14: PASS — `make test-upgrade`, managed file checks, command help, version capabilities and the documented workflow verified the installed guidance and CLI contracts.
- AC-15: PASS — The four-record summary exposed purpose, stages, separate outstanding counts and the scope in REV-001. The chapter, focused plan and absent-stage cases passed.
- AC-16: PASS — The 19-milestone case covered M17 title search, keyboard access to M19, filtering, focus, return position and a removed item. REV-006 verified the compact list.
- AC-17: PASS — AC-08 had two branches, only M05.VAL03 reopened, and the text view agreed. The first evaluation kept PASS separate from CHANGES_REQUESTED at f0254f2.
- AC-18: PASS — At both widths the keyboard cycled through the three themes under both device preferences. Only System followed changes. The diagram, source, filtered item and focus remained accessible.
- AC-19: PASS — The dense milestone preserved 8/9, 4/6 and 0/4 under filtering, identified waiting closures and opened each passage. M17 retained its independent 2/4 closure state.
- AC-20: PASS — At 1117 × 1279 and 1366 × 768 the M05.VAL03 reason and source at L263 were visible. The diagram returned to the original selection. The filtered M19.VAL06 round trip also passed.
- AC-21: PASS — A marked validation outside Open only was identified and the filter restored. M01.CLOSE01 had neither inferred evidence nor a stale criterion diagram.
- AC-22: PASS — Both desktop sizes fit all seven events of M02.TASK03. L173 remained the initial reason and keyboard selection of L139 and L175 survived the tested resize.
- AC-23: PASS — AC-12 retained separate one-event and five-event branches and three evaluation scopes. The highlight stopped at the selected branch. L151 and L165 remained distinct, and L165 reopened in the plan after the text toggle.

### 4. Findings

- REV-001: RESOLVED — The summary, notice and Trace kept both ends of `base 1111111 to head 2222222` visible at 360, 1117, 1366 and 1440 px. The clean historical approval still showed 69872f5. [EV-009](execution.md#ev-009)
- REV-002: RESOLVED — `TestPreviewFacts` isolated incomplete evaluations by missing revision, pending result and empty evidence. The browser retained the earlier approval, marked the unfinished evaluation Partial and withheld its verdict and totals. Both original tokens remained readable. [EV-008](execution.md#ev-008) [EV-009](execution.md#ev-009)
- REV-003: RESOLVED — `TestEvidenceFieldBoundaries` and the real CLI round trip preserved literal separators. The decoded event retained phase `local · integration`, revision `abc1234` and text `repeat only`. The old ambiguous line kept its whole passage with no inferred revision. [EV-008](execution.md#ev-008) [EV-009](execution.md#ev-009)
- REV-004: RESOLVED — `make test-preview` compared all diagnostic buttons against `status --json` for partial, duplicate and unknown formats, including multiple errors. Tab and Enter opened the highlighted line. [EV-009](execution.md#ev-009)
- REV-005: RESOLVED — At 360 and 1440 px the palette example returned to the focused M02.TASK03 link in the expanded L139 entry. Tabbing from chapter 9 to 10 and pressing Enter focused a visible heading. [EV-009](execution.md#ev-009)
- REV-006: RESOLVED — After 19 Tab presses in the compact list, M19 retained the same scroll offset and stayed inside the picker on return from Trace. A direct M19.VAL06 URL also placed the active milestone in view on first open. [EV-009](execution.md#ev-009)
- REV-007: RESOLVED — The legacy sample ending in `e9 0a` reproduced digest `934ce16d75cd192f61600c97fa7ddc896fa2afae97fb6348207d98e1212bfd1d` from the embedded bytes. The reader and source view explained invalid UTF-8 and exposed the original bytes. Other records remained usable. [EV-009](execution.md#ev-009)
- REV-008: RESOLVED — `TestSnapshot` verified the marker on the inspected declaration. With a formatted example in Purpose the browser found exactly one AC-01 target and restored keyboard focus there after Trace. [EV-009](execution.md#ev-009)

### 5. Recommended Next Steps

No open findings remain at this evaluation.

## EVAL-003

> Date: 2026-12-15
> Phase: local
> Revision: a55d3f2 on codex/visualize-engineering-records, eight commits over main at 1d8e565
> Verdict: CHANGES_REQUESTED

### 1. Executive Summary

Criteria · 23 pass. Findings · 0 resolved · 16 open.

### 2. Verification by Axis

#### Independent verification

A second reader evaluated the committed tip. The approval above names a working diff, and three commits followed it. No criterion fails and nothing blocks the delivery. One finding hides what a reviewer left open, fourteen are small defects of wording, layout and records, and two are suggestions that need a decision of their own.

`make ci-fast` exited 0 with 0 lint issues and 6 repository checks. `make test-preview` passed offline at 1440 and 360 px. `make test-upgrade` passed. Three dated specs of this repository were rendered in a prepared copy and read in a browser at 1440 × 900, 1366 × 768, 1117 × 1279 and 390 × 844, in both themes. A spec with fourteen attempts to run markup, links and scripts, and with 400-character tokens, executed nothing, requested nothing and did not overflow, and `faber preview check` accepted its page. A Portuguese spec of another local project was rendered in that project.

Outside this change: the nine specs of this repository hold 27 recognized records, and the 44 records of the five other local projects that keep specs predate the format, so their pages are readers of Markdown. The page degrades as FR-09 asks.

### 3. AC Traceability

- AC-01: PASS — `TestPreviewRender` passed within `make ci-fast`. By hand, a relative `-C`, a subdirectory, a slug and a dated ID printed one absolute URL.
- AC-02: PASS — `TestPreviewRender` passed within `make ci-fast`.
- AC-03: PASS — `TestPreviewRender` passed within `make ci-fast`, and a dry run printed the project-relative path alone.
- AC-04: PASS — `make test-preview` passed. A draft written by `faber spec new` opened on the reader with the three other records named absent.
- AC-05: PASS — `make test-preview` passed.
- AC-06: PASS — `TestPreviewFacts` and `make test-preview` passed.
- AC-07: PASS — `make test-preview` passed. The three evaluations of `2026-12/14-latest-stable-versions` kept their own revisions and results.
- AC-08: PASS — The palette example showed 25 of 25, 4 of 4, the local approval at 8456290 and REV-009 open at that review.
- AC-09: PASS — `make test-preview` passed for the partial, invalid and unrecognized plans.
- AC-10: PASS — `TestSnapshot` and `make test-preview` passed. The digests on the three real pages equalled those of `faber status`.
- AC-11: PASS — `make test-preview` passed. The hostile spec left `window.pwned` undefined, created no link, image or frame, and listed no resource entry.
- AC-12: PASS — `TestPreparedWorkspace` and `TestPreviewRender` passed. A checkout that never ran `faber work prepare` refused with the diagnostic that names the command.
- AC-13: PASS — `make test-preview` passed. Every view of three real pages stayed inside 1440 and 360 px. See REV-017 for two defects at phone width that overflow nothing.
- AC-14: PASS — `make test-upgrade` passed. `faber version --json` lists `preview render`.
- AC-15: PASS — The overview of each real page named the purpose, the records, the open counts and the scope of the last review.
- AC-16: PASS — `make test-preview` passed.
- AC-17: PASS — AC-08 showed M04.VAL03 with one event and M05.VAL03 with a reopening, and PASS beside CHANGES&#95;REQUESTED at f0254f2.
- AC-18: PASS — `make test-preview` passed. The dark palette was read at 1440 and 390 px.
- AC-19: PASS — `make test-preview` passed.
- AC-20: PASS — At 1117 × 1279 and 1366 × 768 the three events of M05.VAL03 and the reason at L263 were visible without scrolling the page.
- AC-21: PASS — `make test-preview` passed.
- AC-22: PASS — At both desktop sizes the seven events of M02.TASK03 from L139 to L175 were visible in order with the reason at L173.
- AC-23: PASS — AC-12 kept one event for M02.VAL03 and five for M04.VAL03, the reopenings at L151 and L165, and three results beside three verdicts.

### 4. Findings

#### REV-009: The review view names open findings by ID alone [MAJOR]

`internal/preview/records.js:336-337` prints `selected.open_findings.join(" · ")`. The first evaluation of `2026-12/14-latest-stable-versions` shows `REV-001 · REV-002 · … · REV-008` with no title, no severity and no source link. FR-08 keeps the findings with their evaluation, and Goal 3 asks which findings remained open. A reader has to open the whole Markdown and search for each ID.

Expose the inspected title, severity and line of every finding. List the open ones under their evaluation, each leading to its passage.

#### REV-010: A snapshot fails while another Faber command writes [MINOR]

`internal/safefs/safefs.go:62-72` takes an exclusive lock without waiting, and `faber preview render` is a writer. Two loops of forty renders against one project lost 67 of 80 with `cannot lock project for writing: resource temporarily unavailable`. One render holds the lock for about 22 ms, so a person and an agent rarely meet, but that is the reading Section 1 describes, and the message names no next step.

Wait briefly for a writer that holds the lock for milliseconds, and say what happened when the wait ends.

#### REV-011: Inline code shows its backticks outside the reader [MINOR]

The reader formats `make ci-fast` as code. Plan rows, item detail, evidence, criteria and review results print the backticks, as in M01.TASK01 of `2026-12/14-latest-stable-versions`.

Format a balanced pair of backticks as code wherever the page prints a passage as text.

#### REV-012: The page title comes from the slug [MINOR]

`internal/preview/app.js:280-283` rebuilds the title from the ID. A record headed `CI da main sob carga` is titled `Ci sob carga`, and a slug without accents yields a title without them.

Take the title from the first heading of the first record present, and keep the slug as the fallback.

#### REV-013: An unrecognized spec repeats its state, and the Portuguese word misleads [MINOR]

With four unrecognized records the overview prints the state eight times above the tabs. In Portuguese the state reads `Desconhecido`, which a reader takes for an unknown plan. The diagnostic lines stay in English because they are the lines of `faber status`, but the page does not mark their language.

Say once what the reader can do with such a spec, name the state `Não reconhecido`, and mark the diagnostic text as English.

#### REV-014: The reader repeats the labels of two views [MINOR]

Under Read, the record switch shows `Plan` and `Review` a few pixels below the tabs `Plan` and `Review`. One pair opens the structured view and the other the Markdown.

Name the records in the switch by their files.

#### REV-015: The Focus control changes its name when pressed [MINOR]

`internal/preview/app.js:377-383` shows `Focus` when off and a pressed `Overview` when on. A pressed control named Overview reads as the current state and as the action at once.

Keep one name and let the pressed state say whether it is on.

#### REV-016: Evidence and review passages run the full width [MINOR]

At 1440 px an evidence entry is 1,340 px wide, about 190 characters a line. The reader holds a record to about 630 px.

Give long passages outside the reader a measure.

#### REV-017: At phone width a label breaks inside a word and the checklist cuts rows [MINOR]

At 390 px the summary card prints `Revie` and `w` on two lines. The checklist becomes an inner scroll about 220 px tall that cuts the first visible row.

Keep the label whole and let the checklist grow with the page at that width.

#### REV-018: The page asks for a typeface it does not carry and steps off its own scale [MINOR]

`internal/preview/style.css:36` starts the stack with Inter, which the offline file cannot load, so each system shows another face. The sheet uses nine sizes between 12 and 18 px, among them 12.5 and 14.5, and corner radii of 8 and 9 px side by side. The evidence heading of an item carries the Trace icon.

Name the system typeface the page really uses, bring the odd sizes and radii to the neighbouring step, and give the heading its own icon.

#### REV-019: The shipped text gives the output four names [MINOR]

Help, guides and the skill call the output an offline snapshot, an offline page, an offline HTML file and an offline view. `preview` names the snapshot of existing records and the mockup of a proposal without saying how the three words relate.

Define the three words once and use one name for each thing.

#### REV-020: ADR 0011 is still proposed [MINOR]

`docs/internals/adr/0011-offline-spec-snapshots.md` and its catalog row say `Proposed`, while the change implements the decision. The ten other records are accepted.

The owner accepted the decision on 2026-12-15. Record it.

#### REV-021: The escape of the field separator is undocumented [MINOR]

`internal/spec/record.go:110-113` now writes a middle dot of a phase, a revision or an evidence text as `&#183;`. No guide or reference says so, and a reader of the raw Markdown meets the entity unexplained.

Describe the escape where `faber plan record` is documented.

#### REV-022: The records use a retired word [MINOR]

`requirements.md` says "initiative" ten times and `plan.md` twice, and `internal/preview/style.css:291` once. The project retired the word on 2026-12-14 in favour of "spec".

Use "spec" in the records and the comment.

#### REV-023: The browser suite runs on no pull request [SUGGESTION]

`make test-preview` needs `agent-browser`, which no workflow installs. About 1,300 lines of script and 1,450 of style are verified on a developer's machine alone. The same holds for the portal checks, so the answer belongs to the repository and not to this change.

Decide in a spec of its own whether a workflow runs the browser suites.

#### REV-024: Three layout choices deserve a design round [SUGGESTION]

The overview holds about 300 px of every view until Focus is pressed, which leaves less than half of a 1366 × 768 screen for the work. The Diagram and Text modes of Trace differ by a connector and by the labels the Diagram drops. Selection has four different looks across the index, the group cards, the rows and the events.

The owner ordered a redesign to review before choosing a direction. Leave these three to it.

### 5. Recommended Next Steps

Open at this revision · `REV-009`, `REV-010`, `REV-011`, `REV-012`, `REV-013`, `REV-014`, `REV-015`, `REV-016`, `REV-017`, `REV-018`, `REV-019`, `REV-020`, `REV-021`, `REV-022`, `REV-023`, `REV-024`.

## EVAL-004

> Date: 2026-12-15
> Phase: local
> Revision: 69a869e on codex/visualize-engineering-records, eight commits over a55d3f2
> Verdict: CHANGES_REQUESTED

### 1. Executive Summary

Criteria · 22 pass · 1 fail. Findings · 14 resolved · 5 open.

### 2. Verification by Axis

#### Independent verification

A third reader, who wrote none of these changes, evaluated the tip. Fourteen of the sixteen findings are resolved and the two suggestions stay open. One fix brought a regression that fails AC-13, and two fixes left a small defect each.

The checkout was clean at `69a869e`, the tip of `origin/codex/visualize-engineering-records`, before the checks and held this report alone after them. I read `git diff a55d3f2..HEAD` in full: 35 files, 643 additions and 119 deletions. The last commit adds evidence lines to `plan.md` and nothing else, so `14086a0` and `69a869e` build the same code.

`mise exec -- make ci-fast` exited 0 with 0 lint issues, 92.4% coverage and 6 of 6 repository checks. `mise exec -- make test-preview` exited 0 at 1440 and 360 px. `mise exec -- make test-upgrade` exited 0. `git diff --check a55d3f2..HEAD` exited 0. Eleven focused Go tests of the changed packages each passed once through `scripts/go-test-nonempty.sh`.

To learn whether the new checks can fail, I built `a55d3f2` from `git archive` outside the repository and ran the browser script of `69a869e` against it with a `check` that reports and goes on. 17 of the 76 checks failed there, in 27 of 140 runs. The same harness passed 140 of 140 on `69a869e`. Six mutations of a copy of `69a869e` each failed the Go test written for that behavior: no finding kept, no finding sent to the page, no wait, an endless wait, the old lock message and a title that keeps the form name.

I rendered specs in scratch projects outside the repository and read them offline with `agent-browser` between 360 × 640 and 1920 × 900: three dated specs of this repository, one with eleven attempts to run markup, two Portuguese specs in the old format, one Portuguese spec copied from another local project and seven whose headings test the title.

Every figure in the evidence lines of `14086a0` was reproduced, with two notes. The plan does not name its Portuguese spec of another project, so I used `2026-11/27-governanca-arquitetural` of Zadok in a scratch copy: four pages, six views and two widths gave 48 of 48 without overflow, resource entry or stray backtick. The plan counts 67 lost renders of 80 before the fix and I counted 68, a figure that depends on timing.

This verdict covers the local tip. Remote CI, publication and installation were outside this evaluation. The palettes of AC-18 were verified by the suite and not by eye.

### 3. AC Traceability

- AC-01: PASS — `TestPreviewRender` passed. In a project at `space dir #1`, a dated ID from a subdirectory and with `-C` printed one URL with `%20` and `%23`, and the JSON carried the same ID and path.
- AC-02: PASS — `TestPreviewRender` passed. The slug `orders` on two dates exited 1 and named both IDs, an unknown ID exited 1 with one error document, and a traversal and a missing selector exited 64.
- AC-03: PASS — `TestPreviewRender` passed. `--dry-run --json` reported `dry_run: true` with no `url` and created no directory.
- AC-04: PASS — `make test-preview` passed. The embedded bytes of 16 records on five pages equalled `faber <record> show`, the file on disk and the digest of `faber status`.
- AC-05: PASS — `make test-preview` passed, and its 76 checks passed 140 of 140 runs under a harness that does not stop at the first failure.
- AC-06: PASS — `TestPreviewFacts` and `make test-preview` passed.
- AC-07: PASS — `make test-preview` passed. With this evaluation written, the page of a scratch copy listed four evaluations with their own revisions, verdicts and open findings, and a pending fifth showed as a draft beside them.
- AC-08: PASS — At 1117 × 1279 the palette page showed 25 of 25 marked, 4 of 4 marked, `Approved`, `REV-009 open at review` and revision 8456290.
- AC-09: PASS — `make test-preview` passed for the partial plan, the plan with duplicate IDs and the plan without a format marker.
- AC-10: PASS — `TestSnapshot` passed. Two renders one second apart differed in `data-time` alone, and the checks of the suite for a frozen and a refreshed digest passed.
- AC-11: PASS — `faber preview check` accepted seven generated pages and refused a mockup with a remote script, exit 1. A spec with eleven attempts to run markup left `window.pwned` undefined, created no image, link, frame or second script, and listed no resource entry.
- AC-12: PASS — `TestPreparedWorkspace` and `TestPreviewRender` passed. A copy without `.work/` refused with a diagnostic that names `faber work prepare`, and rendered after it. A linked destination file, output directory and record each exited 1 and left the previous page and the sources as they were. `faber status` printed the same after `faber work clean`.
- AC-13: FAIL — The suite passed at 1440 and 360 px and in both languages. At 360 px, choosing a row of an opened milestone with the keyboard moves the focused row out of the viewport. See REV-025.
- AC-14: PASS — `make test-upgrade` passed. The skill that `faber init` installs equals the shipped file and sends a request for the plan to `faber preview render` and `#plan`. `faber version --json` lists `preview render`, and `faber status --json` matches that of `a55d3f2` byte for byte.
- AC-15: PASS — At five widths the overview of this spec named the purpose, the records, the open counts and the revision of the last review.
- AC-16: PASS — `make test-preview` passed at 1440 × 900 and 360 × 900. The suite inspects the last validation, which stays beside the detail. REV-025 covers the other rows.
- AC-17: PASS — At both desktop sizes AC-08 showed one event for M04.VAL03 and three for M05.VAL03, in the diagram and in text, and each of the three evaluations kept its own result beside its verdict.
- AC-18: PASS — `make test-preview` passed.
- AC-19: PASS — `make test-preview` passed.
- AC-20: PASS — At 1117 × 1279 and 1366 × 768 the mark, the three events of M05.VAL03 and the reason at L263 were inside the viewport with the page at the top. The source opened at line 263, and the return from the AC-08 diagram restored the item, the event and the focus.
- AC-21: PASS — `make test-preview` passed.
- AC-22: PASS — At both desktop sizes the seven events of M02.TASK03 from L139 to L175 were inside the viewport with the reason at L173, and Enter on the first and on the last kept each in view.
- AC-23: PASS — AC-12 kept one event for M02.VAL03 and five for M04.VAL03. L151 and L165 opened their own reasons, the text mode kept L165 selected, and the plan opened M04.VAL03 at L165 with the way back to Trace. Three `PASS` results stood beside two `CHANGES_REQUESTED` and one `APPROVED`.

### 4. Findings

- REV-009: RESOLVED — At `#review` the third evaluation of this spec lists its 16 open findings and the first lists 8, each with its ID, severity, title and source line, such as `review.md · L195` for REV-009. Enter on `finding-REV-017` opened that chapter alone, and `← Review` returned the focus to the same link. `TestReviewFindingsKeepTheirPassage` passed, and failed once the inspection stopped keeping findings. `faber status --json` of `a55d3f2` and of `69a869e` was byte-identical on nine queries. [EV-013](execution.md#ev-013) [EV-014](execution.md#ev-014)
- REV-010: RESOLVED — Two loops of 40 renders on one project lost 0 of 80 and four loops lost 0 of 160, where `a55d3f2` lost 68 of 80. With `flock -x <project> -c 'sleep 3'` holding the directory, `faber preview render` exited 1 after 506 ms with `another faber command is writing to it. Run this command again`, `--json` printed one error document, `--dry-run` exited 0 in 11 ms and `faber status` in 3 ms. A holder that left after 250 ms let the render finish in 238 ms. `docs/reference/cli.md:277` states the wait under `faber preview render` alone, although every writing command shares it. [EV-014](execution.md#ev-014)
- REV-011: RESOLVED — A scan of 676 states of the plan, trace, evidence and review views of three real pages found no backtick and no character reference outside the reader, where the pages of `a55d3f2` showed 316 such passages. A criterion that mixes two code spans, a span in double backticks and a lone backtick gave the same three spans as the reader. Two cases stay as text: a named reference outside the five of XML, so `&rarr;` prints as typed, and a code span in an evidence entry written by hand, which no entry of the nine specs here holds and `faber plan record` cannot write. [EV-014](execution.md#ev-014)
- REV-012: RESOLVED — A record headed `# CI da main sob carga` is titled `CI da main sob carga`, this spec is titled from its requirements, and a record without a first-level heading leaves the folder name. `TestRecordTitle` passed its twelve cases, and failed when the form name was kept. REV-026 covers the first letter. [EV-013](execution.md#ev-013) [EV-014](execution.md#ev-014)
- REV-013: RESOLVED — At 1440 and 360 px a Portuguese spec with four old records says once that Faber does not recognize the format, shows no summary card, names the state `Não reconhecido` and marks each diagnostic `lang="en"` under `Diagnósticos do faber status, em inglês:`. A spec with one current record beside three old ones keeps the general overview and prints the state seven times. [EV-014](execution.md#ev-014)
- REV-014: RESOLVED — The switch under Read shows `requirements.md`, `research.md`, `plan.md` and `review.md`, and the tabs keep `Plan` and `Review`. At 360 px the four names fit on two rows. [EV-014](execution.md#ev-014)
- REV-015: RESOLVED — The control reads `Focus` with `aria-pressed` false and then true. The check `Focus keeps its name when pressed` passed on `69a869e` and failed on `a55d3f2`. [EV-014](execution.md#ev-014)
- REV-016: RESOLVED — At 1440 and 1920 px the passages of Evidence and of Review are 651 px wide, beside 597 px in the reader. The suite measures the evidence alone. [EV-014](execution.md#ev-014)
- REV-017: RESOLVED — At 390 and 360 px the label of each summary card is one line, in English and in Portuguese, and the checklist has no scroll of its own. The scroll that came with this fix is REV-025. [EV-014](execution.md#ev-014)
- REV-018: RESOLVED — The body asks for `system-ui` first and no longer for Inter. The computed sizes across the six views are 11, 12, 13, 14, 15, 16, 18, 19, 22 and 30 px, the 9 px corners of the cards became 8 px, and the evidence heading of an item carries the Evidence icon. [EV-014](execution.md#ev-014)
- REV-019: RESOLVED — `faber preview --help`, `docs/reference/cli.md`, the skill and ADR 0011 each define preview, snapshot and mockup. `grep -rIi` outside `specs/` and the changelog finds no `offline page`, no `offline view` and no `prototype` beyond `Object.prototype` in `adr.js`. [EV-015](execution.md#ev-015)
- REV-020: RESOLVED — `docs/internals/adr/0011-offline-spec-snapshots.md` and its catalog row say `Accepted`, and `faber adr check 0011` recognized the record. [EV-015](execution.md#ev-015)
- REV-021: RESOLVED — `docs/reference/cli.md:205` explains `&#183;` under `faber plan record`. The real writer stored the phase `local · ci` as `local &#183; ci`, and the page showed what was typed. The paragraph opens by saying the fields are stored as typed, which its next sentence contradicts. [EV-015](execution.md#ev-015)
- REV-022: RESOLVED — `grep -rIil initiative` names ADR 0008, the changelog, two records of the spec that retired the word, this review and the plan, where one evidence line reports the removal. REV-027 covers the digest the edit left behind. [EV-015](execution.md#ev-015)
- REV-023: OPEN — `.github/workflows/` holds `ci.yml`, `release-pr.yml`, `release.yml` and `versions.yml`, and none names `agent-browser` or `test-preview`. The suggestion stands and blocks nothing.
- REV-024: OPEN — None of the eight commits changes the three layout choices. At 1366 × 768 the view still starts 293 px down the page. It waits for the redesign and blocks nothing.

#### REV-025: Selecting a row at phone width moves the keyboard focus out of view [MAJOR]

`internal/preview/plan.js:199-204` scrolls the detail into view after a row is chosen when the page has one column. The focus stays on the row, and the row leaves the viewport. NFR-06 asks for visible focus on narrow screens, and AC-13 asks that focus stays visible at 360 px.

Open `#plan?m=M02&group=VAL` of `2026-12/14-latest-stable-versions` at 360 × 900, press Tab until `VAL01` has the focus and press Enter. The focused row ends between y = -93 and y = 0, and the next Tab jumps the page back up to `VAL02`. Opening `#plan?item=<id>` for each of the 52 items, focusing its row and pressing Enter leaves 4 focused rows partly outside the viewport at 360 × 900. At 360 × 640 it leaves 33, and 20 of them are entirely outside. `a55d3f2` leaves none at either size. In the fixture of the suite at 360 × 640, `row-M19.TASK01` ends between y = -253 and y = -180, and the `visible_focus` test of the suite is false.

The check added with the fix, at `scripts/test-preview.sh:258`, asserts that the detail is on screen and never reads the focused element. The rows and the detail of the fixture are short enough to share 900 px.

Keep in view the row a keyboard user chose, or move the focus to the detail as the chapter list of the reader does. Assert `visible_focus` after choosing the first row of a long group at a phone height.

#### REV-026: The title of the page departs from the heading the record wrote [MINOR]

`internal/preview/app.js:299-301` puts the first character of the title in upper case, whether the title came from the folder name or from a heading. `# Requisitos — eBPF nos nós` is titled `EBPF nos nós`, and a heading `npm cache for CI` is titled `Npm cache for CI`. `internal/spec/passages.go:21` removes the opening mark of a heading alone, so `# Requirements — macOS runners ##` is titled `MacOS runners ##` where the reader shows `macOS runners`. Emphasis and link marks in a heading are printed as typed.

Capitalize the folder name only, and take the text of the heading without its closing sequence.

#### REV-027: The plan names a requirements digest that no file has [MINOR]

`specs/2026-12/15-visualize-engineering-records/plan.md:13` scopes the plan to the requirements with digest `8da2b58b4c17…`. Commit `14086a0` replaced a word in `requirements.md` for REV-022, and `faber status` now reports `sha256:cab5ec683895…`. `git show a55d3f2:specs/2026-12/15-visualize-engineering-records/requirements.md | sha256sum` prints the digest the plan names. A reader who checks the scope finds two digests and cannot tell a change of wording from a change of scope.

Say in the plan which commit the digest belongs to, or record that `14086a0` changed the retired word alone.

### 5. Recommended Next Steps

Open at this revision · `REV-023`, `REV-024`, `REV-025`, `REV-026`, `REV-027`.

## EVAL-005

> Date: 2026-12-15
> Phase: local
> Revision: 8fc6872 on codex/visualize-engineering-records, four commits over 69a869e
> Verdict: APPROVED

### 1. Executive Summary

Criteria · 23 pass. Findings · 3 resolved · 6 open.

### 2. Verification by Axis

#### Independent verification

A fourth reader, who wrote none of these changes, evaluated the tip. The three findings of the last evaluation are resolved and the two suggestions stay open. No criterion fails. Four small findings are new: a sentence of the reference, the ring of the focus on the head of the detail, three conditions without a test, and a scroll of the Trace view that predates these commits.

The checkout was clean at `8fc6872`, the tip of `origin/codex/visualize-engineering-records`, before the checks and held this report alone after them. I read `git diff 69a869e..HEAD` in full: 8 files, 176 additions and 24 deletions, of which 89 lines are the last evaluation. `bd76f32` changes the page, the title and the suite. `08ef336` changes `docs/reference/cli.md` alone and `8fc6872` changes `plan.md` alone, so `bd76f32`, `08ef336` and `8fc6872` build the same code.

`mise exec -- make ci-fast` exited 0 with 0 lint issues, 92.4% coverage and 6 of 6 repository checks. `mise exec -- make test-preview` exited 0 at 1440 and 360 px. `mise exec -- make test-upgrade` exited 0. `git diff --check 69a869e..HEAD` exited 0. Six focused Go tests each passed once through `scripts/go-test-nonempty.sh`: `TestRecordTitle`, `TestPreviewFacts` and `TestReviewFindingsKeepTheirPassage` in `./internal/spec`, `TestPreviewRender` in `./internal/cli`, `TestSnapshot` in `./internal/preview` and `TestPreparedWorkspace` in `./internal/workspace`.

To learn whether the new checks can fail, I built `69a869e` from `git archive` outside the repository and ran the browser script of the tip against it with a `check` that reports and goes on. 5 of the 80 checks failed there, in 6 of 144 runs: the title letter for letter, the visible focus on `#item-head`, the focus on the chosen item, the visible focus on `#item-line`, and the Portuguese title at both widths. The same harness passed 144 of 144 on the tip. Nine mutations of `Title` and `heading` in a copy outside the repository gave six failures of `TestRecordTitle` and three survivors, which REV-030 describes.

I rendered specs in scratch projects outside the repository, one configured for `en` and one for `pt-BR`, and read them offline with `agent-browser` between 360 × 640 and 1440 × 900: three dated specs of this repository, the fixture of the suite and twelve specs whose headings test the title.

Every figure in the evidence lines of `8fc6872` was reproduced, with two notes. The plan ran its negative control against `14086a0` and I ran mine against `69a869e`, which builds the same code. The plan says that `14086a0` replaced the retired word in ten lines and changed nothing else: `git diff --numstat` counts ten lines, and two of them also turn "initiative overview" into "overview of the spec".

The reference was checked against the code and by running the commands. While another process held the lock of a scratch project, the 16 writing commands each exited 1 after 509 to 518 ms with the message that asks to run the command again, and `faber preview render --json` printed one error document. The same 16 with `--dry-run` returned in 5 to 24 ms and 16 reading commands in 4 to 23 ms, none with that message. `internal/cli/operations.go:35`, `internal/updater/run.go:37` and `internal/workspace/workspace.go:334` and `:360` skip the lock for a dry run, and no reading command calls it. `faber plan record` stored two spaces in a row, a tag, a link, emphasis, a backtick, a backslash and a middle dot word for word, with character references for the marks, and refused a second line and outer spaces with exit 64. The two notes that the last evaluation wrote under REV-010 and REV-021 are answered: the wait is stated once, for every command, and the paragraph on stored fields no longer contradicts itself. REV-028 covers the new sentence on the title.

This verdict covers the local tip. Remote CI, publication and installation were outside this evaluation. The palettes of AC-18 were verified by the suite and not by eye, and Chromium was the only browser used.

### 3. AC Traceability

- AC-01: PASS — `TestPreviewRender` passed. The slug `latest-stable-versions` from a subdirectory and the dated ID with a relative `-C` each exited 0 and printed the same URL, and `--json` carried the same ID and path.
- AC-02: PASS — `TestPreviewRender` passed. An unknown slug exited 1, and a traversal and a missing selector exited 64.
- AC-03: PASS — `TestPreviewRender` passed. `--dry-run --json` reported `dry_run: true` with no `url` and created no directory, and a dry run without `.work/` was refused like a real run.
- AC-04: PASS — `make test-preview` passed.
- AC-05: PASS — `make test-preview` passed, and its 80 checks passed 144 of 144 runs under a harness that does not stop at the first failure.
- AC-06: PASS — `TestPreviewFacts` and `make test-preview` passed.
- AC-07: PASS — `make test-preview` passed. The page of a scratch copy of this spec listed its four evaluations with their own revisions and verdicts, and the five findings that the last one left open.
- AC-08: PASS — At 1117 × 1279 and 1366 × 768 the palette page showed 25 of 25 marked, 4 of 4 marked, `Approved`, `REV-009 open at review` and revision 8456290.
- AC-09: PASS — `make test-preview` passed for the partial plan, the plan with duplicate IDs and the plan without a format marker.
- AC-10: PASS — `TestSnapshot` passed. Two renders one second apart differed in `data-time` alone, the three digests of `faber status` equalled `sha256sum` of the records, and the checks of the suite for a frozen and a refreshed digest passed.
- AC-11: PASS — `faber preview check` accepted 16 generated pages and a mockup with its banner, and refused the same mockup with a remote script, exit 1. A heading that holds an image, a script and a link left `window.pwned` undefined and listed no resource entry.
- AC-12: PASS — `TestPreparedWorkspace` and `TestPreviewRender` passed. A copy without `.work/` refused a render and a dry run with a diagnostic that names `faber work prepare`, and rendered after it. A linked destination file exited 1 and stayed as it was.
- AC-13: PASS — The suite passed at 1440 and 360 px and in both languages. At 360 × 900 and 360 × 640, choosing a row with the keyboard left the focus visible on the head of the detail in 57 of 57 cases in each language. See REV-025.
- AC-14: PASS — `make test-upgrade` passed. The skill that `faber init` installs equals the shipped file and names `faber preview render`, `#plan` and `faber preview check`. `faber version --json` lists `preview render`, and `faber status --json` of `69a869e` and of the tip was byte-identical on two queries.
- AC-15: PASS — At five widths from 1440 to 360 px the overview of this spec named the purpose, the records, the open counts and the revision of the last review.
- AC-16: PASS — `make test-preview` passed at 1440 × 900 and 360 × 900, and it now chooses the first of nine rows at 360 × 640.
- AC-17: PASS — At 1366 × 768 AC-08 of the first example showed one event for M04.VAL03 and three for M05.VAL03, in the diagram and in text, and `PASS` beside `CHANGES_REQUESTED` at f0254f2.
- AC-18: PASS — `make test-preview` passed.
- AC-19: PASS — `make test-preview` passed.
- AC-20: PASS — At 1117 × 1279 and 1366 × 768 the mark, the three events of M05.VAL03 and the reason at L263 were inside the viewport with the page at the top. The source opened at line 263 and Escape returned the focus to its link. The return from the AC-08 diagram restored the item and the focus.
- AC-21: PASS — `make test-preview` passed. At 360 × 640 a marked item reached from Trace under the filter of open items showed its notice above the focused head.
- AC-22: PASS — At both desktop sizes the seven events of M02.TASK03 from L139 to L175 were inside the viewport with the reason at L173. Enter on the first and on the last kept each in view, and the last stayed selected through a resize to 900 px.
- AC-23: PASS — AC-12 kept one event for M02.VAL03 and five for M04.VAL03. L151 and L165 opened their own reasons, the text mode kept L165 selected, and the plan opened M04.VAL03 at L165 with the way back to Trace. Three `PASS` results stood beside two `CHANGES_REQUESTED` and one `APPROVED`.

### 4. Findings

- REV-023: OPEN — `.github/workflows/` holds `ci.yml`, `release-pr.yml`, `release.yml` and `versions.yml`, and none names `agent-browser` or `test-preview`. The suggestion stands and blocks nothing.
- REV-024: OPEN — None of the four commits touches `internal/preview/style.css`. At 1366 × 768 the view still starts 293 px down the page. It waits for the redesign and blocks nothing.
- REV-025: RESOLVED — On a page built from `69a869e`, Enter on `VAL01` of `#plan?m=M02&group=VAL` in `2026-12/14-latest-stable-versions` leaves the focused row between y = -93 and y = 0 at 360 × 900 and between y = -353 and y = -260 at 360 × 640. On the tip the focus goes to `#item-head`, which names the item and shows the ring, between y = 287 and y = 318 and between y = 27 and y = 58. Tab then reaches `#item-line`, and Shift+Tab reaches the last row of the group, which the browser brings into view. Enter on the row of each of the 52 items and of the 5 final checks left the head focused, inside the screen and uncovered in 57 of 57 cases at 360 × 900 and at 360 × 640, in English and in Portuguese. The page of `69a869e` left 4 and 33 of the 52 focused rows outside. At 760 × 900 the focus goes to the head in 57 of 57 cases, and at 761 × 900, 1366 × 768 and 1440 × 900 it stays on the row, visible, in 57 of 57. A mouse click at 360 px moves the focus to the head without a ring and brings the detail to the screen. The filter of open items, a marked item outside that filter, a stale item, the milestone picker, the pressed Focus control, a resize to 1440 px and the way to Trace and back each kept a visible focus. REV-029 covers the ring. [EV-021](execution.md#ev-021)
- REV-026: RESOLVED — `TestRecordTitle` passed its twenty cases. Fifty-four headings read through `Title` in a copy outside the repository and twelve rendered pages follow the CommonMark rules for the opening sign, the closing run, tabs, CRLF endings, three spaces of indentation, an empty heading and a heading underlined with equals signs. `# Requirements — macOS runners ##` is titled `macOS runners`, `# npm cache for CI` keeps its lower case, and a record without a first-level heading is titled `No heading here` from its folder. Three cases stay as typed or short, and the finding asked for none of them: `# Notes on C\#` keeps its backslash, emphasis and link marks are printed, and a heading of two lines above its underline gives its first line alone. [EV-020](execution.md#ev-020) [EV-021](execution.md#ev-021)
- REV-027: RESOLVED — `git show a55d3f2:specs/2026-12/15-visualize-engineering-records/requirements.md | sha256sum` prints `8da2b58b4c17…`. The same command for `14086a0`, `69a869e` and `8fc6872` prints `cab5ec683895…`, which `sha256sum` of the file and `faber status` repeat. `plan.md:13` names each digest with its commit, and `git log --follow` lists `14086a0` as the only commit that changed the file after its first one. [EV-022](execution.md#ev-022)

#### REV-028: The reference says the title is the heading as written, and the page drops the form name [MINOR]

`docs/reference/cli.md:274` says that the title of the page is the first heading of the first record, as written. `internal/spec/passages.go:22-28` removes the form name in front of it. The page of this spec is titled `visualize engineering records`, and its record is headed `# Requirements — visualize engineering records`. The nine specs of this repository all open with the form name, so the page of none is titled as written.

The sentence also leaves out what the code does in two other cases. Only a first-level heading counts, and a record without one leaves the folder name with a capital letter. The tab of the browser shows the ID, as `<title>` holds `2026-12/14-latest-stable-versions · Faber`, and a reader may take that for the title of the page.

Say that the title is the first first-level heading of the first record without the form name, and that the folder name stands in for a record without one.

#### REV-029: The ring of the focus covers the first letter of the item it marks [MINOR]

`internal/preview/style.css:77-85` draws the ring of every `[tabindex]` target 3 px inside its box. `internal/preview/plan.js:203-205` gives the focus to `#item-head`, a row without padding whose ID starts at its left edge. At 360 px the ring is painted over 3 of the 7.6 px of the first character, so `M02.VAL01` shows half of its `M`, and the arrow of the source link touches the ring on the right.

The headings that the chapter list of the reader focuses, at `internal/preview/records.js:176-177`, lose the edge of their first letter in the same way. That predates these commits.

Draw the ring of a text target outside its box, or give the target room for it.

#### REV-030: Three conditions of the heading have no test that needs them [MINOR]

`internal/spec/passages.go:45-47` returns an empty title for a heading made of number signs alone. `markdown.Parse` emits no line for an empty heading, so `Title` never reaches the branch. The coverage profile of `go test ./...` counts 0 for it, and the case `"# #\n\nText.\n"` at `internal/spec/passages_test.go:198` still passes when the branch returns the text.

`TestRecordTitle` also passes when the tab is removed from the test of the opening sign at `passages.go:39`, and when it is removed from the test of the closing run at `passages.go:48`. Both conditions behave correctly: `#\tTabbed title\t##\t` is titled `Tabbed title`.

Remove the branch that no input reaches, and add a heading written with tabs to the cases.

#### REV-031: At 360 × 900 the Trace view scrolls short of the passage it follows [MINOR]

`internal/preview/trace.js:12-16` scrolls the head of the inspector into view when a node is chosen in one column. `internal/preview/records.js:121` adds the `Read more` control of a clamped passage one frame later, and the control of the criterion text moves everything below it 29 px down.

Enter on the first node of each of the 21 criteria of `2026-12/14-latest-stable-versions` at 360 × 900 leaves the head of the inspector between y = 882 and y = 929, under the edge of the screen. Of the 62 nodes and events, 41 end with the head inside. At 360 × 640 all 62 do. The focus stays on the chosen node, inside the screen, in 62 of 62 cases at both sizes, so AC-13 holds. Neither file changed in these four commits.

Scroll after the clamped passages have measured themselves, or keep the height of the control from the start.

### 5. Recommended Next Steps

Open at this revision · `REV-023`, `REV-024`, `REV-028`, `REV-029`, `REV-030`, `REV-031`.

## EVAL-006

> Date: 2026-12-15
> Phase: local
> Revision: 79781b9 on codex/visualize-engineering-records, five commits over 8fc6872
> Verdict: APPROVED

### 1. Executive Summary

Criteria · 23 pass. Findings · 4 resolved · 2 open.

### 2. Verification by Axis

#### Independent verification

A fifth reader, who wrote none of these changes, evaluated the tip. The four findings of the last evaluation are resolved, the two suggestions stay open, no criterion fails and no finding is new. Three notes that ask for no change are written where they belong: under REV-029, under REV-030 and in the paragraph on the plan below.

The checkout was clean on a detached HEAD at `79781b9`, the tip of `origin/codex/visualize-engineering-records`, before the checks and held this report alone after them. I read `git diff 8fc6872..HEAD` in full: 8 files, 129 additions and 6 deletions, of which 90 lines are the last evaluation and 16 are the plan. `a112c70` changes the style, the Trace script and the suite. `debbca1` changes the heading and its test, `e9e2c17` one sentence of `docs/reference/cli.md` and `79781b9` the plan alone, so `e9e2c17` and `79781b9` build the same code.

`mise exec -- make ci-fast` exited 0 with 0 lint issues, 92.4% coverage and 6 of 6 repository checks. `mise exec -- make test-preview` exited 0 at 1440 and 360 px. `mise exec -- make test-upgrade` exited 0. `git diff --check 8fc6872..HEAD` exited 0. Six focused Go tests each passed once through `scripts/go-test-nonempty.sh`: `TestRecordTitle`, `TestPreviewFacts` and `TestReviewFindingsKeepTheirPassage` in `./internal/spec`, `TestPreviewRender` in `./internal/cli`, `TestSnapshot` in `./internal/preview` and `TestPreparedWorkspace` in `./internal/workspace`.

To learn whether the new checks can fail, I built `8fc6872` from `git archive` outside the repository and ran the browser script of the tip against it with a `check` that reports and goes on. 3 of the 84 checks failed there, in 4 of 149 runs: the ring on a chapter heading at both widths, the ring on the head of an item at 360 px, and the inspected passage under a long criterion at 360 px. The fourth new check states that the long criterion is clamped and that its inspector starts below the screen, and it passed on both binaries. The same harness passed 149 of 149 on the tip. With a probe added to the script, the head of the inspector ended at y = 929.1 of 900 on `8fc6872` and at 900.1 on the tip.

I rendered specs in scratch projects outside the repository, one configured for `en` and one for `pt-BR`, each with a binary of `8fc6872` and with one of the tip, and read the pages offline with `agent-browser` between 360 × 640 and 1440 × 900: three dated specs of this repository, a copy of one with two short criteria, and nine specs whose headings test the title or the focus.

Every figure in the evidence lines of `79781b9` was reproduced, with two notes. The plan ran its negative control against `08ef336` and I ran mine against `8fc6872`, which builds the same code. Section 2 of the plan now says that `14086a0` reworded two of its ten lines and changed nothing else: `git show --word-diff 14086a0` shows three, since line 21 of `requirements.md` also turns "single initiative view" into "single view of the spec".

This verdict covers the local tip. Remote CI, publication and installation were outside this evaluation, and Chromium was the only browser used.

### 3. AC Traceability

- AC-01: PASS — `TestPreviewRender` passed. The dated ID with `-C` wrote the 28 pages of the four scratch projects, and no render failed.
- AC-02: PASS — `TestPreviewRender` passed.
- AC-03: PASS — `TestPreviewRender` passed.
- AC-04: PASS — `make test-preview` passed.
- AC-05: PASS — `make test-preview` passed, and its 84 checks passed 149 of 149 runs under a harness that does not stop at the first failure.
- AC-06: PASS — `TestPreviewFacts` and `make test-preview` passed.
- AC-07: PASS — `make test-preview` passed. The page of a scratch copy of this spec, rendered while this evaluation was still pending, listed six evaluations in order with their own revisions: `BLOCKED`, `APPROVED`, two `CHANGES_REQUESTED`, `APPROVED` and `PENDING`. Its overview read `Pending` and `Draft` beside `79781b9` and did not repeat the approval of `8fc6872`.
- AC-08: PASS — At 1117 × 1279 and 1366 × 768 the palette page showed 25 of 25 marked, 4 of 4 marked, `Approved`, `REV-009 open at review` and revision 8456290.
- AC-09: PASS — `make test-preview` passed for the partial plan, the plan with duplicate IDs and the plan without a format marker.
- AC-10: PASS — `TestSnapshot` passed, and the checks of the suite for a frozen and a refreshed digest passed.
- AC-11: PASS — `faber preview check` accepted 12 generated pages and a mockup with its banner, and refused the same mockup with a remote script, exit 1. The check of the suite named `Inert reader` passed at both widths.
- AC-12: PASS — `TestPreparedWorkspace` and `TestPreviewRender` passed.
- AC-13: PASS — The suite passed at 1440 and 360 px and in both languages. At 360 px, choosing a row with the keyboard left the focus visible on the head of the detail in 57 of 57 cases, and choosing a node of Trace left it visible on the node in 62 of 62, in each language, with no horizontal scroll. See REV-029 and REV-031.
- AC-14: PASS — `make test-upgrade` passed. The skill that `faber init` installs equals the shipped file and names `faber preview render`, `#plan` and `faber preview check`, and `faber version --json` lists `preview render`.
- AC-15: PASS — `make test-preview` passed. At 1366 × 768 the overview of this spec named the purpose, 23 criteria, the absent research, 15 of 15 and 2 of 2 marked, and the pending review of `79781b9`.
- AC-16: PASS — `make test-preview` passed at 1440 × 900, 360 × 900 and 360 × 640.
- AC-17: PASS — At 1117 × 1279 and 1366 × 768, AC-08 of the first example showed one event for M04.VAL03 and three for M05.VAL03, in the diagram and in text, and `PASS` beside `CHANGES_REQUESTED` at f0254f2.
- AC-18: PASS — `make test-preview` passed. The ring of the focus was read in both palettes at 360 and 1440 px.
- AC-19: PASS — `make test-preview` passed.
- AC-20: PASS — At 1117 × 1279 and 1366 × 768 the mark, the three events of M05.VAL03 and the reason at L263 were inside the viewport with the page at the top. Enter on the source link opened line 263 and Escape returned the focus to the link. The AC-08 diagram opened at M05.VAL03 and L263, and the return restored the milestone, the group, the item, the event and the focus.
- AC-21: PASS — `make test-preview` passed.
- AC-22: PASS — At both desktop sizes the seven events of M02.TASK03 from L139 to L175 were inside the viewport with the reason at L173. Enter on the first and on the last kept each selected and in view, and the last stayed selected through a resize to 900 px, with no horizontal scroll.
- AC-23: PASS — At both desktop sizes AC-12 kept one event for M02.VAL03 and five for M04.VAL03. L151 and L165 opened their own reasons, the text mode kept L165 selected, and the plan opened M04.VAL03 at L165 with the way back to Trace. Three `PASS` results stood beside two `CHANGES_REQUESTED` and one `APPROVED`.

### 4. Findings

- REV-023: OPEN — `.github/workflows/` holds `ci.yml`, `release-pr.yml`, `release.yml` and `versions.yml`, and none names `agent-browser` or `test-preview`. The suggestion stands and blocks nothing.
- REV-024: OPEN — `a112c70` adds six lines to `internal/preview/style.css`, all for the ring of the focus, and changes none of the three choices. At 1366 × 768 the view of this spec still starts 293 px down the page. It waits for the redesign and blocks nothing.
- REV-028: RESOLVED — `docs/reference/cli.md:274` now says what `Title` at `internal/spec/passages.go:16-32` and the page at `internal/preview/app.js:299-304` do. Nine of ten pages read as the sentence says. The record that `faber spec new` created, headed `# Requirements — check the form name`, is titled `check the form name`. A requirements record headed with the Portuguese form name of a plan is titled `fila de Pedidos`, with its capital. A first-level heading that follows a second-level one gives the title. A record without one is titled `No heading here` from its folder `20-no-heading-here`, and so is a spec whose second record alone has one. The tenth is a heading that holds the form name and nothing after it, which stays `Requirements —`. The tab of the browser still shows the ID, which the remedy left alone. [EV-028](execution.md#ev-028)
- REV-029: RESOLVED — At 360 × 640, Enter on `VAL01` of `#plan?m=M02&group=VAL` in `2026-12/14-latest-stable-versions` puts the focus on a head whose box runs from x = 17.8 to 342.2, with the ID starting at 23.8 and the arrow of the source link ending at 336.2. On a page built from `8fc6872` both distances are 0. Enter on the row of each of the 52 items and of the 5 final checks left the head focused, inside the screen, 6 px clear at each end, inside the panel that holds it and with no horizontal scroll, in 57 of 57 cases at 360 × 640, 360 × 900 and 760 × 900, and at 360 × 640 in Portuguese. A chapter heading of the reader has the same 6 px at 360, 760, 761 and 1440 px. Nothing moves when the focus arrives: of the 180 elements of the plan view the box of the head alone differs with and without the focus, and the same holds for the heading in 12 cases of the reader, at two widths, in three records and for two chapters, with the same scroll, the same height of the page and a heading of two lines that stays on two lines. Screenshots in the light and the dark theme show the ring clear of the first letter at 360 and at 1440 px. At 761 and 1440 px the focus stays on the row. One case is as it was on `8fc6872`: in a record without a heading of the first three levels, the chapter list gives the focus to the whole text, and at 360 px the ring still lies over the first 3 px of every line, while at 1440 px the text starts 10 px inside. Every record that Faber creates has headings, so this asks for no change now. [EV-027](execution.md#ev-027)
- REV-030: RESOLVED — `TestRecordTitle` passed its 22 cases. Of eleven mutations of `Title` and `heading` in a copy outside the repository, ten failed it. Without the tab in the test of the opening sign, `#\tTabbed title` kept its sign and its tab. Without the tab in the test of the closing run, `# Closed after a tab\t##` kept the run. The mutation that survived puts the removed branch back, so no case tells the two versions apart. I looked for an input that does, with the old function beside the new one over 4,000,000 generated sources. With the space and the tab as the only blanks, 110,849 sources gave a first-level heading and none got a different title. With the six blanks that Go trims and CommonMark keeps, such as the non-breaking space, 1,028 of 69,873 did: a heading made of number signs and such a blank was titled by its folder and is now titled by its signs. The page of `# #` followed by a non-breaking space was titled `Nbsp number sign` on `8fc6872` and is titled `#` on the tip. That is the heading letter for letter, as the reference now says, so the branch was not unreachable, and removing it was still right. [EV-026](execution.md#ev-026)
- REV-031: RESOLVED — On a page built from `8fc6872`, Enter on each of the 62 nodes and events of the 21 criteria of `2026-12/14-latest-stable-versions` at 360 × 900 left the head of the inspector inside the screen in 41 cases and, in the other 21, with its lower edge between y = 928.7 and y = 929.5 of 900. On the tip it is inside in 62 of 62, at most half a pixel past the edge in 9 of them, since the browser scrolls by whole pixels. At 360 × 640 it is inside in 62 of 62 on both. The focus stayed on the chosen node, visible and inside the screen, in every case. The same holds for 62 of 62 on the Portuguese page at 360 × 900 and for the 222 nodes and events of the 23 criteria of this spec at 360 × 900 and at 360 × 640. I tried to break it. A criterion of one line and one of three lines, which are not clamped, scroll to the same pixel on both binaries. Two choices made before any frame leave the head of the second at y = 900.2. Leaving the view in the same frame as a choice, by the tab of the plan, by the link to the plan, by a revision or by the tab of the reader, ends at the same address, scroll and focus as leaving without a choice. The text mode, a criterion opened by `Read more` and a mouse click each end with the head inside. At 760 × 900 the page scrolls, and at 761 × 900, 1366 × 768 and 1440 × 900 it does not move. Changing the criterion in the same frame as a choice moves the page 285 px and keeps the focused selector on the screen, which takes two presses within one frame. [EV-027](execution.md#ev-027)

### 5. Recommended Next Steps

Open at this revision · `REV-023`, `REV-024`.
