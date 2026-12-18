<!-- faber:review v2 -->
# Independent review — trace spec decisions

> Record · en · `specs/2026-12/18-trace-spec-decisions/review.md`
> Requirements: `specs/2026-12/18-trace-spec-decisions/requirements.md`

<!-- faber:index -->
**Last complete** · [EVAL-002](#eval-002) · **Pending** · —

| Evaluation | Date | Phase | Revision | Verdict | Open |
| --- | --- | --- | --- | --- | ---: |
| [EVAL-002](#eval-002) | 2026-12-18 | local | Working diff 8f94e25cc9d3 over … | APPROVED | 0 |
| [EVAL-001](#eval-001) | 2026-12-18 | local | e825799a6df716ff8adbc7ad5075545… | BLOCKED | 13 |
<!-- /faber:index -->

## EVAL-001

> Date: 2026-12-18
> Phase: local
> Revision: e825799a6df716ff8adbc7ad50755454c0fc7bf6 on codex/ui-refinements, four commits over 828a2e9
> Verdict: BLOCKED

### 1. Executive Summary

Hold integration. Seven blockers and six major findings remain open. An unrecorded actor can confirm an amendment, a wrapped condition can lose half its meaning and the reader can present several decisions under the same effective label. The conversion also changes the reported scope of an earlier amendment.

Three independent reviewers examined the Go inspector, the reader and the historical conversion. All three recommended blocking integration. The scope header records the owner's approval of the pattern, the interface and the conversion. The plan records the reviewed design and the local execution boundary. The review covers this change alone. It grants no approval for publication or installation.

### 2. Verification by Axis

**Scope and reproduction.** The checkout was clean after the four commits. Reviewed `git diff 828a2e9...e825799` across 87 files. The detached worktree had the same commit and byte-identical binary diff. Built the earlier CLI with `make build-go` in a second detached worktree. Both binaries reported the expected commit. `faber execution check` recognized the new record, including the clarification of the two test names in [EV-004](execution.md#ev-004). The following checks were run again on the committed code.

**Architecture and input handling.** The inspector owns choice resolution. CLI and API use that inspection. The UI remains a read-only consumer. No new package dependency, external service or write path was added. ADR 0015 reserves the interpretation of a technical delegation for a person. Different `Affects` lists alone do not prove an unauthorized answer. The inspector still needs to distinguish missing authority from known authority.

**Correctness and security.** In disposable projects, varied one field or relationship at a time and compared `requirements check`, `plan check`, text and JSON status, the API and rendered records. Control cases used the compact expiry example and full historical specs. Tested the reader at 360 and 1309 CSS pixels in dark, light and system modes. Literal image markup produced no image request. The normal navigation chain and the failures below were checked with keyboard input. The scope quotation defect also reproduced on the base revision.

**Test quality and documentation.** `make ci-fast` passed, with zero lint issues, 92.6% Go coverage, 308 web tests and six harness checks. `make test-short` and all 43 checks of `make test-ui` passed. Ran each of the five `TestChoice*` tests, `TestStatusChoices`, `TestAPIContract` and `TestDocumentedChoices` through the nonempty test runner. `faber docs check` and `faber adr check 0015` passed. Existing tests check links by address and page width, but miss the meaning of the group labels, focus after activation and clipping inside a panel. All results are local.

**Historical comparison.** Verified all 20 old and 20 new input hashes. Substituting the two hashes in each original execution produced its exact converted bytes. All ten review files, the 133 criterion blocks and sections 3 through 6 of each plan were unchanged. The two CLIs agreed on 305 marks, 151 events, 41 evaluations and 125 findings. Compared the 87 historical decisions, 14 draft questions and six amendments against their sources. Four amendments have recorded confirmation. Separate confirmation remains unknown for the portal directory rule and for FR-28 and AC-33 of the interface. Across all eleven specs, CLI and API entries matched for 115 declarations in 22 records. These checks cannot establish that a newly worded summary faithfully represents the source.

### 3. AC Traceability

- AC-01: PASS — Reordered two decisions and retitled the linked target in full English and compact Portuguese examples. The same ID resolved to the new title and line. Both formats accepted direct choices without amendments.
- AC-02: PASS — The suggested layout stayed open until an explicit answer. The answer preserved the suggestion, author, date and pending scope header. TestChoiceHistory also kept the header unchanged.
- AC-03: PASS — A direct decision appeared beside its rule with zero declared questions. The ELK choice in 14-latest-stable-versions retained the dagre alternative.
- AC-04: FAIL — TestChoiceAuthority demonstrated the correct handoff and unchanged digest, but a plan with an unrecorded actor could settle the question in the whitespace variant of REV-001.
- AC-05: PASS — TestChoiceAuthority rejected the mixed owner and delegated answer at Q-01, left the requirements valid and applied neither outcome. A missing rule also invalidated the plan.
- AC-06: FAIL — TestChoiceHistory resolved two replacements in either order. The wrapped deferral lost its second condition and Read grouped older decisions with the current one. See REV-002 and REV-005.
- AC-07: PASS — The portal directory rule appears once at NFR-02. AMD-01 preserves the earlier fixed list and rationale. The pending example surfaced the need to revisit approval. The separate FR-08 omission is covered by AC-16.
- AC-08: FAIL — The palette record correctly separates the December 14 change, the review action and December 15 confirmation. REV-001 showed the inspector can report confirmation without a known actor.
- AC-09: FAIL — TestChoiceBoundaries and all 14 draft questions preserved historical uncertainty. A quoted scope decision inside a question can still supply the approval header as shown in REV-004.
- AC-10: FAIL — The duplicate ID, missing question, mismatched fragment, missing condition, competing answers, cycle and missing rule cases were rejected. Complete amendment blocks with near-miss IDs escaped diagnostics in REV-003.
- AC-11: FAIL — Text, JSON and Read identified the same four outstanding entries at lines 39, 50, 61 and 106 in the control. The wrapped condition, missing entry and translated actor cases failed fidelity checks in REV-002, REV-003 and REV-008.
- AC-12: FAIL — The ELK route from DEC-03 through FR-05, AC-11 and Trace reached M05.VAL01 and its evidence. Three returns and Source worked. Direct criterion activation and the return from a delegated answer lost focus or position in REV-006 and REV-007.
- AC-13: FAIL — The long amendment and literal markup passed at both sizes and in all themes. A long revision in the open attention panel was clipped at 360 pixels in all themes, violating the shared reading constraint in REV-009.
- AC-14: PASS — TestChoicesFreezeWithExecution changed each pinned input independently before the first event. Each change produced stale diagnostics, withheld progress and left execution bytes intact.
- AC-15: PASS — In a disposable copy of 14-update-docs-portal a scoped observation added one event. Requirements, plan, marks and all seven evaluations remained unchanged. The installed guidance directs a changed baseline to a linked spec.
- AC-16: FAIL — All three pre-release confirmation bounds survived, as did the original evidence and verdicts. REV-010 through REV-013 identify changed meaning, missing choices and gaps in the conversion of known provenance.
- AC-17: PASS — TestDocumentedChoices checked both draft formats, the shipped examples, deferral, delegation, direct decision and separate confirmation. The installed skills distinguish validation from authorization and explain subsequent observations.

### 4. Findings

#### REV-001: An unknown actor can confirm an amendment or answer a question [BLOCKER]

`internal/spec/choices.go:134-140,295-312` stores raw field bytes and compares them literally. `internal/spec/choice_links.go:87-98` uses the same test. In an otherwise valid pending amendment, supply a confirmation date, a source and `- **Confirmed by** Unrecorded` with two trailing spaces. The plain token was rejected. The padded value passed and Read showed both “Confirmed” and “Confirmed by Unrecorded”. A comment after the source token had the same effect. A plan with the padded actor also answered a delegated question.

Validate the visible, normalized metadata or reject ambiguous markup before checking authority. Preserve the original source and legitimate links. Test the same variants in direct confirmation, referenced authorization and delegated answers.

#### REV-002: The outstanding question loses part of its deferral condition [BLOCKER]

`internal/spec/choices.go:107-120` skips continuation lines while retaining just the first raw line of each named paragraph. Write `**Revisit when** The pilot ends` followed on the next line by `and both clients sign off.` The check passed. The decision showed the entire paragraph, but the question, text status and JSON omitted the second prerequisite. The same field reader handles impact, suggestions, before, after and rationale.

Preserve the complete paragraph in the inspected value or reject the unsupported form with a line diagnostic. Compare the rendered decision, the question and both reports in a regression test.

#### REV-003: An almost valid amendment ID silently drops pending work [MAJOR]

`internal/spec/choices.go:51-56,73-85` only checks a heading after an exact prefix match. Change the heading of a valid pending amendment from `#### AMD-01` to `#### amd-01`, `#### AMD01` or an ID with an en dash. The record still passed and the pending confirmation disappeared. A single-digit ID with the proper prefix did trigger a diagnostic.

Diagnose likely declaration typos when the heading and following metadata form a choice. Preserve ordinary prose, unrelated headings, examples and quoted material. Assert a nonzero check and an exact line for malformed entries in both formats.

#### REV-004: A quoted answer can supply the scope decision [BLOCKER]

`internal/spec/structure.go:26-48` scans every top-level quotation. Remove the header decision and put `> Decision: Approved by a guest` in Q-01. Both the base and reviewed CLI accepted the file and exposed that text as the scope decision. With a real pending header the body quote instead caused a duplicate diagnostic and replaced its value in JSON.

This defect predates v4 and directly affects the new separation of scope from the answers in the body. Read the scope and track fields only in the metadata header. Test a missing and a pending header with a decision quoted in the last section.

#### REV-005: Read groups superseded decisions under the effective label [BLOCKER]

`web/src/views/read/record-choices.tsx:163-208` emits the current link followed by unlabeled backlinks. Defer Q-01 with DEC-01, then supersede it with DEC-02 answering Q-01. The API named DEC-02 alone. The reader showed “Effective / DEC-02 / DEC-01” under one label. With two replacements all three appeared there. A backlink from an amendment also appeared under the preceding direct “Affects” label.

Give the current disposition its own group and identify prior decisions and reverse relationships explicitly. Check labels and membership as well as link addresses in `record-choices.test.tsx`.

#### REV-006: Following an amendment to a criterion leaves keyboard focus behind [BLOCKER]

Open `14-portal-diagram-palette/read/requirements?line=242`, press Tab to reach AC-04 in AMD-01 and activate it. The URL moved to line 91 but focus stayed on the originating link, 4,971 pixels down in the 1,309-pixel-wide window. Tab returned to the amendment's source link. The same failure occurred at 360 pixels.

`web/src/views/read/use-record-position.ts:128-143` scrolls to the criterion but only moves focus to choices and requirements. Focus the readable criterion anchor as well. Test Enter, the next Tab, Trace and Back starting from the real amendment.

#### REV-007: Returning from a plan loses the outstanding question [BLOCKER]

Expand Needs attention with four entries. Activate a delegated deferral, follow the effective decision in the plan and go Back twice. The first return collapsed the panel while retaining the old scroll offset. At 360 pixels the focused link was 215 pixels above the viewport. The second return focused the view title. Selecting an already active question from the panel after scrolling up also left the target below the viewport.

`web/src/views/read/record-choices.tsx:63-95` uses an uncontrolled disclosure. `web/src/navigation/focus.ts:37-45` cannot focus a link inside the closed panel. Restore the disclosure before restoring position and focus. Handle repeated activation at the current address. Exercise both paths with a real history stack.

#### REV-008: Localization changes free-text identities [MAJOR]

`web/src/views/read/record-choices.tsx:97-130` translates values through a shared dictionary without considering the field. In Portuguese, two different `For` values, `Plan` and `Plano`, both appeared as “Para Plano”. The same substitution affects author, scope and source fields. Readers cannot reliably tell who can answer.

Translate reserved values only in the fields that define them. Preserve literal names and citations. Test both names beside a real `Delegated to` value in Portuguese.

#### REV-009: A revision in the attention panel is clipped on a phone [MAJOR]

Put `sha256:` followed by 64 hexadecimal digits in a deferral condition and expand Needs attention at 360 pixels. The document width remained 360 but the 334-pixel panel contained 568 pixels in the English reproduction. The end of the condition vanished in the clipped section. The Portuguese case reproduced in all three themes.

Allow the condition in `web/src/views/read/record-choices.tsx:86-90` to shrink and wrap inside `record-body.tsx:40`. Extend `scripts/test-ui.sh:505-530` to expand the panel and check each child's bounds. The existing document width assertion misses inner clipping.

#### REV-010: AMD-03 reduces twelve historical records to four [BLOCKER]

In `14-one-word-per-record/requirements.md:191-200` the new After text says four prior records and the rationale joins “specs of” into “specsof”. The original `requirements.md:44,116,136` and both revisions of `review.md:357,363,399` establish four specs and twelve records. All twelve vocabulary notes date the change to 2026-12-14. The new fields lose that known date by using the confirmation bound for the change too.

Restore the original wording, distinguish four specs from twelve records and set the date of the change to December 14. Keep the confirmation bounded by release. Verify both fields independently and renew the affected execution pin only through the checked conversion.

#### REV-011: The final portal font choice remains hidden behind the earlier design [MAJOR]

In `14-update-docs-portal` the original plan at line 28 became DEC-09 in `plan.md:47-55`. It still instructs the theme to import the fonts. The later owner decision survives only as a note under FR-08 in `requirements.md:57-58`. The sole amendment at lines 289-305 covers NFR-02. `execution.md:226,265` and `review.md:355,452` establish that the loader took over and that teams could turn off the requests with `portal.fonts: false`.

Make the FR-08 change addressable and retain the former approach as historical. Distinguish the owner's choice from the implementation and only date what the source establishes. Follow FR-08 in Read to verify the current behavior and its basis.

#### REV-012: Two technical decisions hide provenance already in the record [MAJOR]

In `14-latest-stable-versions/plan.md:232-240` DEC-22 marks the layout actor and date unrecorded. Line 293 and `requirements.md:349-358` explicitly record that the owner kept ELK on December 14. Distinguish that choice from its technical application and point to DEC-03 and FR-05. Keep measurements separate from owner approval.

In `14-portal-diagram-palette/plan.md:96-105` DEC-08 marks the date unknown. Its own rationale dates the switch away from canvas to December 14, as in the earlier plan at line 60. Separate the dated switch from the initial design. Preserve the unknown actor. Compare the displayed fields with the dated text after conversion.

#### REV-013: The vocabulary amendments misstate the earlier behavior [MAJOR]

`14-one-word-per-record/requirements.md:147-183` maps two fixes to AC-03 and NFR-02 and calls the former handling of `spec.md` unspecified. The first three reviews predated the written requirements, as `review.md:32,138` records. The guide had promised record preservation. Evaluation 1 found that status instead lost the old file and that rename instructions were absent. Lines 73 and 164 describe this failure and the owner's later decision.

Preserve the useful ID links and state that the declarations documented the decisions retrospectively. Describe the prior promise, the observed failure and the adopted rename guidance separately. Keep the limits of the original confirmation dates.

### 5. Recommended Next Steps

Correct authority and field handling first. Exercise the negative cases alongside ordinary examples. Repair the reader's relationship labels, focus and clipping. Reconvert only the affected historical inputs against verified originals, with an independent check of the new wording and the original event and review bytes.

Record the relevant findings when reopening affected work and final checks. Repeat the focused tests, the two-version comparison, `make ci-fast` and `make test-ui`. Request an independent second evaluation on the repaired revision. Preserve this evaluation and the original ten reviews.

## EVAL-002

> Date: 2026-12-18
> Phase: local
> Revision: Working diff 8f94e25cc9d3 over e825799
> Verdict: APPROVED

### 1. Executive Summary

Approve the local repair. Three independent reviewers rechecked the inspector and CLI, the Read interface and the conversion of ten historical specs. All seven blockers and six major findings from [EVAL-001](#eval-001) are resolved. All 17 criteria passed. The first verdict still describes the earlier revision.

### 2. Verification by Axis

**Scope and reproduction.** The SHA-256 of `git diff --binary HEAD` on `codex/ui-refinements` was `8f94e25cc9d36a20d1df0334d59c1dcfb4774d863349b50f3d05fdd7d2565729`. Reproduced the patch in a detached checkout of `e825799`. Copied the untracked first evaluation separately and verified its digest, `8b8aeb995a44e30009594bf90b02deb4535037345963583a2d85a29f4acf3431`. Status, patch and changed file bytes agreed before verification. Both checkouts built the identical binary `ec15c26cbf6b`. The execution log is the only difference between the reviewed patch and the product patch in [EV-017](execution.md#ev-017).

**Architecture and security.** The inspector still resolves authority and preserves the source. The server marks permitted references. Read builds internal routes from inspected targets. A prose citation opens the relevant line without creating a formal relationship. Contradictory IDs, unknown destinations and external URLs remained inert. No dependency, write API or compatibility path was added. The human reviewer remains responsible for checking real authority and the meaning of a delegation under ADR 0015.

**Correctness and test quality.** Ran `make ci-fast` and `make test-short` on both copies. The fast gate reported zero lint issues, 92.8% Go coverage, 313 web tests and six harness checks. All 12 focused tests ran through the nonempty runner, covering choices, status, diagnostics, citations, the API and the worked examples. The targeted regressions reproduced before repair. During rechecking, the reviewers also reproduced ID collisions in local citations and lost focus after reactivation. Both cases now have regression tests and passed on the final reader.

**Reading and navigation.** Reused the 44 checks of `make test-ui` on the identical product and binary from [EV-017](execution.md#ev-017). Independently followed the real records at 360 and 1309 CSS pixels. Checked the relation and title before activation, the target color, source line and keyboard return. The three themes were covered by the browser suite. Touch and drag were checked in emulated Chromium during the reader review. This does not establish physical device support.

**Conversion and documentation.** Compared each original at `828a2e9` with the first conversion at `e825799` and the repaired files. Verified 20 pinned inputs at each revision. All ten prior reviews matched byte for byte. Substituting just the verified digests in the original executions reproduced the current bytes. The comparison covered 133 criteria, 305 marks, 151 events, 41 evaluations and 125 findings. Checked 108 historical declarations, 364 fields, 43 formal links and 13 working citations. CLI and API agreed on all 116 declarations including the active spec. `faber docs check` and `faber adr check 0015` passed.

### 3. AC Traceability

- AC-01: PASS — Reordering and retitling DEC-01 in the full English draft moved it from line 57 to 67. The compact Portuguese draft moved it from 36 to 46. Q-01 still resolved by ID in each case without an amendment.
- AC-02: PASS — The CLI kept the dagre suggestion open. The ELK answer retained the suggestion, reason, actor and date. The scope header stayed pending.
- AC-03: PASS — The direct decision control declared no questions. In the versions spec FR-05 linked to the ELK decision and its dagre alternative.
- AC-04: PASS — The keyboard access example went from delegated to answered by the native controls decision in the plan. The line and unchanged requirements digest agreed with `TestChoiceAuthority`. An unknown actor left the question delegated.
- AC-05: PASS — A single plan answer to an owner question and a delegated question failed at Q-01. Requirements passed independently. Neither answer took effect.
- AC-06: PASS — The inspector kept both parts of the condition through a line break. Later prose left it deferred. Replacing it explicitly retained the old decision. Read separated the effective answer from both predecessors.
- AC-07: PASS — In the portal spec NFR-02 gives the directory rule once. AMD-01 preserves the fixed list, rationale, impact and unknown confirmation. The pending control calls for another approval check.
- AC-08: PASS — The palette record distinguishes the December 14 change, the resolution of REV-003 and the December 15 confirmation. Without a recorded authority the control yielded no confirmation.
- AC-09: PASS — All 14 historical questions remained outside the current counts. Fences, comments, quotations and dissent produced no entries. A quoted answer outside the header could not supply approval.
- AC-10: PASS — The negative cases located the duplicate ID, missing question, mismatched target, missing condition, competing outcomes, replacement cycle and incomplete amendment. Each withheld the disputed result. Malformed IDs also failed at the heading in both formats.
- AC-11: PASS — The same compact record gave four outstanding entries in text, JSON and Read. Q-01 was open at line 25, Q-02 awaited a plan at 36, Q-03 was deferred at 47 and AMD-01 awaited confirmation at 93. The answer for Q-04 remained available outside the list. The file digest did not change.
- AC-12: PASS — At 360 and 1309 pixels the keyboard previews led from DEC-03 to FR-05, AC-11 and Trace. M05.VAL01 linked to EV-007 at execution line 250. Three returns restored visible focus and Source opened DEC-03 at line 349. The amendment and delegated answer routes also passed.
- AC-13: PASS — In all three themes at both widths the checks measured the expanded panel and its children, followed multiple targets and checked the labels independently of color. Literal markup stayed inert. The browser suite reported no off-origin request or policy violation.
- AC-14: PASS — `TestChoicesFreezeWithExecution` altered each input before any event. Both stale cases withheld progress and kept the execution bytes intact.
- AC-15: PASS — A disposable copy of the portal spec refused an observation with either input stale. With both digests correct it added one event and preserved both inputs, marks and seven evaluations. The guidance sends scope changes to a dated follow-up.
- AC-16: PASS — The history comparison retained all three pre-release confirmation bounds and checked the scope and chronology against earlier records. One-byte changes to pinned inputs failed the stale controls. All ten execution histories and review files matched the originals apart from the verified input hashes in execution.
- AC-17: PASS — `TestDocumentedChoices` passed for the shipped full and compact drafts, direct choice, delegation, deferral and later confirmation. The installed instructions keep the human approval step separate from structural checks.

### 4. Findings

- REV-001: RESOLVED — [EV-014](execution.md#ev-014). The authority matrix rejected 130 negative cases. Invisible characters, comments and split link text did not make an unknown actor or source valid. Legitimate links with punctuation survived.
- REV-002: RESOLVED — [EV-010](execution.md#ev-010). The two-part pilot condition reached the decision, the question, both CLI formats and Read intact. Omitting the condition invalidated the decision.
- REV-003: RESOLVED — [EV-014](execution.md#ev-014). All six metadata orders accepted the canonical amendment and rejected the transposed prefix in both formats. Copies of the four historical requirements with amendments reported lines 147, 242, 288 and 770.
- REV-004: RESOLVED — [EV-014](execution.md#ev-014). Independent preamble and body quotations left a pending header pending. With no header decision the CLI reported a partial record at line 1.
- REV-005: RESOLVED — [EV-011](execution.md#ev-011) and [EV-015](execution.md#ev-015). Accessible groups and link previews identified the sole effective answer, its predecessors and the amending record. Only linked IDs appear in the right column.
- REV-006: RESOLVED — [EV-015](execution.md#ev-015). In the palette record AMD-01 led to AC-04 at line 91. Tab reached FR-04, the amendment and Trace. Both returns restored visible focus at both widths.
- REV-007: RESOLVED — [EV-015](execution.md#ev-015). With four outstanding entries the delegated plan route survived Back twice, Forward and reactivation. Reopening each local history citation after a 400-pixel scroll refocused the target without duplicating history.
- REV-008: RESOLVED — [EV-011](execution.md#ev-011). Portuguese labels preserved the two literal names Plan and Plano. Only the delegated destination translated to Plano.
- REV-009: RESOLVED — [EV-015](execution.md#ev-015). The entire SHA-256 and both clauses fit the expanded attention panel. Checked child bounds in all three themes at both widths.
- REV-010: RESOLVED — [EV-016](execution.md#ev-016). In the vocabulary spec AMD-03 now agrees with the twelve notes across four specs. The change is dated December 14 and the confirmation remains bounded by release.
- REV-011: RESOLVED — [EV-016](execution.md#ev-016). The portal's AMD-02 connects FR-08 and DEC-09. The approved loader and the `portal.fonts: false` option are distinct from the earlier import. The approval falls between evaluations 3 and 4. EV-008 records implementation.
- REV-012: RESOLVED — [EV-016](execution.md#ev-016). DEC-22 in the versions plan cites DEC-03 and FR-05 for the owner's December 14 ELK choice. The measurements remain separate. The palette plan dates the sRGB change and keeps the actor unknown.
- REV-013: RESOLVED — [EV-016](execution.md#ev-016). The vocabulary amendments distinguish the original promise, the missing path for a research-only spec, the recognition failure and the manual rename with its marker change. AC-03 and NFR-02 are identified as retrospective.

No new findings remain open.

### 5. Recommended Next Steps

Keep the two historical confirmations marked unknown unless source evidence establishes them. Review any subsequent product changes on their own revision. This verdict covers local verification only.
