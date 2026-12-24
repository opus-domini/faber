<!-- faber:execution v8 en -->

# Execution — author requirements with agents

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:a56b02104e4fd89ed0f2ac33ca440e7f920632ca71e120a7ef0356657e8dcb05
     plan.md sha256:0ff49084237480805dc6d46ba02304fd4a8ec0550b2e7f6e3a0320abdb42489e -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Start with an unnumbered draft | 6 of 6 | — |
| M02: Inspect the draft and its declared relationships | 6 of 6 | — |
| M03: Decode one strict request before any write lock | 6 of 6 | — |
| M04: Allocate and link additions in one candidate | 7 of 7 | — |
| M05: Correct prose and one example cell precisely | 7 of 7 | — |
| M06: Publish the reviewed bytes and expose the candidate command | 9 of 9 | — |
| M07: Verify agent recovery and the human reading experience | 7 of 7 | — |
| M08: Compare the candidate with equally protected alternatives | 5 of 5 | — |
| FINAL: Final Validation | 3 of 3 | — |

### M01: Start with an unnumbered draft

- [x] M01.TASK01: Remove seeded FR, NFR and AC declarations from both draft shapes · [EV-001](#ev-001)
- [x] M01.TASK02: Separate empty draft tests from completed workflow fixtures · [EV-001](#ev-001)
- [x] M01.TASK03: Refresh the tutorial output affected by the draft change · [EV-001](#ev-001)
- [x] M01.VAL01 (AC-01, AC-03): Exercise both ways to create an empty requirements record · [EV-001](#ev-001)
- [x] M01.VAL02 (AC-03, AC-21): Prove completion still needs real declarations · [EV-001](#ev-001)
- [x] M01.CLOSE01: Verify empty and populated workflows without changing any historical record · [EV-001](#ev-001)

### M02: Inspect the draft and its declared relationships

- [x] M02.TASK01: Retain trustworthy source spans and typed declaration facts during inspection · [EV-033](#ev-033)
- [x] M02.TASK02: Derive file eligibility and per-item restrictions from that inspection · [EV-033](#ev-033)
- [x] M02.TASK03: Add focused reads to the requirements branch of `newShowCmd` · [EV-033](#ev-033)
- [x] M02.VAL01 (AC-02, AC-03, AC-19): Compare focused and original reads at one revision · [EV-033](#ev-033)
- [x] M02.VAL02 (AC-03, AC-11, AC-19): Distinguish incomplete drafts from unsafe edits · [EV-033](#ev-033)
- [x] M02.CLOSE01: Verify the focused results and unchanged public projections · [EV-033](#ev-033)

### M03: Decode one strict request before any write lock

- [x] M03.TASK01: Define typed additions and corrections with indexed diagnostics · [EV-034](#ev-034)
- [x] M03.TASK02: Enforce the candidate JSON grammar on bounded input · [EV-003](#ev-003)
- [x] M03.TASK03: Validate command modes and output size independently of publication · [EV-034](#ev-034)
- [x] M03.VAL01 (AC-08, AC-10, AC-12, AC-25): Reject malformed input without interpreting its content · [EV-003](#ev-003)
- [x] M03.VAL02 (AC-12, AC-15, AC-18): Verify mode validation and available diagnostics · [EV-034](#ev-034)
- [x] M03.CLOSE01: Verify strict decoding, diagnostics and resource limits before connecting the command · [EV-034](#ev-034)

### M04: Allocate and link additions in one candidate

- [x] M04.TASK01: Allocate real family IDs and resolve forward and backward aliases · [EV-004](#ev-004)
- [x] M04.TASK02: Insert localized fragments without moving existing content · [EV-035](#ev-035)
- [x] M04.TASK03: Compare the complete candidate with the intended effects · [EV-035](#ev-035)
- [x] M04.VAL01 (AC-04, AC-05, AC-07): Verify IDs, exact sections and resolved links · [EV-012](#ev-012)
- [x] M04.VAL02 (AC-06, AC-12, AC-20, AC-21): Reinspect complex bodies and all surrounding meaning · [EV-035](#ev-035)
- [x] M04.VAL03 (AC-03, AC-08): Refuse an invalid final link or occupied placeholder · [EV-004](#ev-004)
- [x] M04.CLOSE01: Demonstrate exact candidate bytes and traceability for both draft shapes · [EV-035](#ev-035)

### M05: Correct prose and one example cell precisely

- [x] M05.TASK01: Restrict prose replacement to a unique editable source position · [EV-036](#ev-036)
- [x] M05.TASK02: Resolve a whole example cell by the requested mode · [EV-036](#ev-036)
- [x] M05.TASK03: Combine corrections and additions without retargeting · [EV-016](#ev-016)
- [x] M05.VAL01 (AC-10, AC-16, AC-19, AC-20): Exercise the literal boundary and authority checks · [EV-036](#ev-036)
- [x] M05.VAL02 (AC-09, AC-23, AC-24): Verify positive selectors against similar examples · [EV-036](#ev-036)
- [x] M05.VAL03 (AC-25, AC-28): Test every failed lookup and the shifted-table batch · [EV-016](#ev-016)
- [x] M05.CLOSE01: Confirm the three operations share one candidate verifier · [EV-036](#ev-036)

### M06: Publish the reviewed bytes and expose the candidate command

- [x] M06.TASK01: Guard a single replacement of requirements.md · [EV-037](#ev-037)
- [x] M06.TASK02: Register the complete action and document it in local help · [EV-037](#ev-037)
- [x] M06.TASK03: Preserve the outcome across output failures · [EV-082](#ev-082)
- [x] M06.VAL01 (AC-01, AC-03, AC-04, AC-07, AC-09, AC-16, AC-21, AC-23, AC-24, AC-28): Exercise the real command from read through verification · [EV-037](#ev-037)
- [x] M06.VAL02 (AC-08, AC-10, AC-11, AC-12, AC-15, AC-18, AC-19, AC-25, AC-29): Assert machine-readable refusals and an untouched project · [EV-037](#ev-037)
- [x] M06.VAL03 (AC-11, AC-13, AC-18, AC-26, AC-28): Exercise filesystem guards and isolation under contention · [EV-037](#ev-037)
- [x] M06.VAL04 (AC-14, AC-15, AC-27, AC-30): Distinguish failure before publication from loss of the reply · [EV-082](#ev-082)
- [x] M06.VAL05 (AC-04, AC-13, AC-18): Verify the staged bytes as well as the destination · [EV-037](#ev-037)
- [x] M06.CLOSE01: Confirm the public command inventory and writer isolation · [EV-082](#ev-082)

### M07: Verify agent recovery and the human reading experience

- [x] M07.TASK01: Teach the opt-in sequence without changing the default workflow · [EV-092](#ev-092)
- [x] M07.TASK02: Exercise each recovery decision with observable agent behavior · [EV-095](#ev-095)
- [x] M07.TASK03: Synchronize the local guide, ADR and managed assets · [EV-092](#ev-092)
- [x] M07.VAL01 (AC-01, AC-14, AC-15, AC-22, AC-30): Verify discovery and reconciliation in the agent's shell · [EV-095](#ev-095)
- [x] M07.VAL02 (AC-14, AC-24, AC-26, AC-27, AC-29, AC-30): Challenge intent and recovery with independent operators · [EV-095](#ev-095)
- [x] M07.VAL03 (AC-01, AC-02, AC-09, AC-21, AC-22): Verify installed examples, UI Read and source fidelity · [EV-092](#ev-092)
- [x] M07.CLOSE01: Verify the local documentation, adoption boundary and recovery decisions · [EV-095](#ev-095)

### M08: Compare the candidate with equally protected alternatives

- [x] M08.TASK01: Freeze the study protocol before assigning held-out tasks · [EV-076](#ev-076)
- [x] M08.TASK02: Prove the controls can do the same work before measuring them · [EV-075](#ev-075)
- [x] M08.TASK03: Run fresh, independent sessions and review per-task results · [EV-091](#ev-091)
- [x] M08.VAL01 (AC-17): Compare actual agent behavior and deliberate recovery · [EV-091](#ev-091)
- [x] M08.CLOSE01: Record what the comparison supports and where it falls short · [EV-091](#ev-091)

### FINAL: Final Validation

#### Local

- [x] FINAL01: Revalidate all criteria against the final candidate · [EV-096](#ev-096)
- [x] FINAL02: Audit scope, documentation and recorded evidence · [EV-096](#ev-096)

#### Agent evaluation

- [x] FINAL03: Verify the study covers the measured interface revision · [EV-097](#ev-097)

## 2. Evidence

### EV-001

**Fresh English and Portuguese drafts assign no IDs and incomplete ones cannot be completed**

- **Recorded** 2026-12-18 on 65d2842, uncommitted
- **Done** M01.TASK01–TASK03
- **Passed** M01.VAL01, M01.VAL02, M01.CLOSE01

Fresh English and Portuguese compact and full drafts assign no IDs. Recreating a missing file kept research intact. A missing rule or criterion, a duplicate and an unfinished scenario prevented completion. Adding the final AC produced its plan validation. The focused scripts/go-test-nonempty.sh runs of TestRequirementsDraft and TestPlanTrace passed without skips. Regenerated the two examples from the dated compact draft. make docs-check, make test-short, make lint and git diff --check passed. No historical files changed. Command discovery and publication are covered later.

The working diff of M01 was `97ce1dcd4df3`.

### EV-002

**Focused read of one requirement returns its links, and ambiguous approval refuses edits**

- **Recorded** 2026-12-18 on 65d2842, uncommitted
- **Done** M02.TASK01–TASK03
- **Passed** M02.VAL01, M02.VAL02, M02.CLOSE01

The CLI returned FR-09 at L103 of serve-spec-interface with its G-01 and AC-11 links and refused eligibility. The new binary advertises no edit command yet. Focused TestRequirementsFocus and TestRequirementsEligibility passed via scripts/go-test-nonempty.sh, including CRLF, incomplete choices, placeholders, empty versus unknown links, unadopted and locked records, invalid bytes, output budget and raw show. make build-go, make lint, make test-short including UI projections and git diff --check passed.

The working diff of M02 was `1b88f1671db7`.

### EV-003

**Edit input limits hold, and rejected input returns no operations**

- **Recorded** 2026-12-18 on 65d2842, uncommitted
- **Done** M03.TASK01–TASK03
- **Passed** M03.VAL01, M03.VAL02, M03.CLOSE01

Focused TestRequirementsInput, TestRequirementsModes and the FuzzRequirementsInput seed corpus passed through scripts/go-test-nonempty.sh. Checked whitespace at 1 MiB, 127 to 129 operations, invalid UTF-8 and surrogates, duplicate escaped names, nested selectors, field types, digest guards, zero-based errors and the 4 MiB response boundary. Rejected input returned no operations. make lint, make test-short and git diff --check passed. Process-level delivery and extended fuzzing remain separate.

The working diff of M03 was `4724ea6df3bf`.

### EV-004

**Adding items yields exact edits, and invalid links yield no candidate**

- **Recorded** 2026-12-18 on 65d2842, uncommitted
- **Done** M04.TASK01–TASK03
- **Passed** M04.VAL01–VAL03, M04.CLOSE01

scripts/go-test-nonempty.sh passed TestRequirementsAdd, TestRequirementsCandidate and TestRequirementsLinks without skips. Verified exact full and compact edits, forward references, CRLF, ID gaps, fenced examples, numeric collisions, overflow, two scenarios with 19 steps, constraints and a two-row outline. The missing AC completed a partial scope while retaining the risk, decision and research links. Incorrect coverage at index 1, an occupied placeholder, unclaimed body and reference definition yielded no candidate. make lint, make test-short and git diff --check passed.

The working diff of M04 was `ddc7c5c743ec`.

### EV-005

**Prose and cell corrections match exactly and reject overlapping or protected changes**

- **Recorded** 2026-12-18 on 65d2842, uncommitted
- **Done** M05.TASK01–TASK03
- **Passed** M05.VAL01–VAL03, M05.CLOSE01

Focused TestRequirementsProse, TestRequirementsCell, TestRequirementsCellBatch and FuzzRequirementsCell seeds passed via scripts/go-test-nonempty.sh. The mixed batch shifted FR-03 or the table without redirecting the correction. Rejected overlapping literals, the opening Deadline table, reference activation, protected choices, duplicated outlines and keys. Verified exact whole-cell matches across CRLF, two outlines and two criteria, the original selector and all five links. Preservation detected missing and duplicate rows and a changed target. make lint, make test-short and git diff --check passed.

The working diff of M05 was `982d1168ea66`.

### EV-006

**The edit command publishes under lock, with one winner between two writers**

- **Recorded** 2026-12-18 on 65d2842, uncommitted
- **Done** M06.TASK01–TASK03
- **Passed** M06.VAL01–VAL05, M06.CLOSE01

The new local capability and help cover index, item and all three operations. Focused scripts/go-test-nonempty.sh runs passed TestRequirementsEdit, TestRequirementsRefusal, TestRequirementsPublication with -race, TestRequirementsDelivery and TestGuardRunsAfterStaging. Help examples round-tripped with exact bytes. Two worker processes produced one winner. A stalled input held no lock. Intervening saves, mode changes, new evidence, research, manifest and stage substitutions prevented replacement. A truncated request preserved the base. Closing the reader after publication or returning a short write failed delivery without rollback or a second response. make build-go, make lint, make test-short and git diff --check passed. No external editor lock or delivery guarantee is implied.

The working diff of M06 was `a070e629090a`.

### EV-007

**A compact subheading let a missing non-goal be proposed before the first goal**

- **Recorded** 2026-12-18 on 65d2842, uncommitted
- **Reopened** M04.TASK02, M04.VAL01: An independent domain challenge found that a compact subheading above the first goal lets a missing non-goal be proposed before the goal. The same issue affects the first NFR following grouped FRs. Reject an ambiguous boundary and retest both.
- **Also reopened** M04.CLOSE01

The working diff of M04 was `f05370d917da`.

### EV-008

**Probes changed a cited identifier and published emphasis as a plain cell**

- **Recorded** 2026-12-18 on 65d2842, uncommitted
- **Reopened** M05.TASK01, M05.TASK02, M05.VAL01, M05.VAL03: Independent probes replaced an identifier mentioned in prose, activated emphasis next to an edit and published emphasis as a plain cell. Check surrounding syntax and reject Markdown in cell values including entities, without losing ordinary underscores.
- **Also reopened** M05.CLOSE01

The working diff of M05 was `f05370d917da`.

### EV-009

**A second approval line was ignored by the eligibility check**

- **Recorded** 2026-12-18 on 65d2842, uncommitted
- **Reopened** M02.TASK02, M02.VAL02: An additional approval written as >Decision: Approved alongside > Decision: PENDING was ignored by the initial eligibility check. Refuse ambiguity without changing existing v5 check results.
- **Also reopened** M02.CLOSE01

The working diff of M02 was `f05370d917da`.

### EV-010

**Publication must refuse conflicting approval data and drop the generic retry advice**

- **Recorded** 2026-12-18 on 65d2842, uncommitted
- **Reopened** M06.TASK02, M06.VAL02, M06.VAL03: Reject conflicting approval metadata at publication. The lock refusal also included a generic retry instruction despite the requirements editor needing fresh reconciliation. Check both responses with the actual CLI.
- **Also reopened** M06.CLOSE01

The working diff of M06 was `f05370d917da`.

### EV-011

**Multiple decision labels in the opening quote are now refused**

- **Recorded** 2026-12-18 on 65d2842, uncommitted
- **Repairs** [EV-009](#ev-009)
- **Done** M02.TASK02
- **Passed** M02.VAL02, M02.CLOSE01: TestRequirementsEligibility and TestRequirementsFocus pass after rejecting multiple decision labels in the opening quotation, including lazy continuation, compact notation and case variations. A later quoted example remains eligible. Existing inspection and projection tests pass in make test-short.

The working diff of M02 was `147a28108abc`.

### EV-012

**Ambiguous placement of the first non-goal or NFR is now rejected**

- **Recorded** 2026-12-18 on 65d2842, uncommitted
- **Repairs** [EV-007](#ev-007)
- **Done** M04.TASK02
- **Passed** M04.VAL01, M04.CLOSE01: TestRequirementsAdd now rejects ambiguous placement of the first NG or NFR before a compact group subheading. TestRequirementsCandidate and TestRequirementsLinks pass with the existing full, compact and editorial cases. make test-short passed.

The working diff of M04 was `147a28108abc`.

### EV-013

**Edits to cited IDs, adjacent emphasis and markup in cells are refused**

- **Recorded** 2026-12-18 on 65d2842, uncommitted
- **Repairs** [EV-008](#ev-008)
- **Done** M05.TASK01, M05.TASK02
- **Passed** M05.VAL01, M05.VAL03, M05.CLOSE01: TestRequirementsProse refused changing a cited ID or a digit within it, creating a new identifier and activating or removing adjacent emphasis. TestRequirementsCellBatch refused emphasis and entities in old, new and where, accepting user_id and AT&T. TestRequirementsCell retained the eight rows and five links. All three focused runs and make test-short passed.

The working diff of M05 was `147a28108abc`.

### EV-014

**Lock refusal asks for inspection and contradictory approval data is rejected**

- **Recorded** 2026-12-18 on 65d2842, uncommitted
- **Repairs** [EV-010](#ev-010)
- **Done** M06.TASK02
- **Passed** M06.VAL02, M06.VAL03, M06.CLOSE01: TestRequirementsPublication exercises a held lock and requires inspection guidance. The editor no longer advises immediate replay. TestRequirementsRefusal rejected the contradictory opening metadata. All 14 focused authoring tests passed with no skipped subcases, including delivery and contention. make build-go, lint and test-short passed. Local candidate a0a51fd6c884.

The working diff of M06 was `147a28108abc`.

### EV-015

**Fuzzing found `_0_`, a valid column name that becomes emphasis as a cell value**

- **Recorded** 2026-12-18 on 65d2842, uncommitted
- **Reopened** M05.TASK03, M05.VAL03: After the literal-cell fix, FuzzRequirementsCell minimized a counterexample to \_0\_. That is valid as a column name but becomes emphasis as a table value. The earlier property expected every generated name to be admissible as literal data. Test both an unambiguously literal edit and refusal of markup.
- **Also reopened** M05.CLOSE01

The working diff of M05 was `6a66c91f354f`.

### EV-016

**Cell edits reject markup found by fuzzing, such as `_0_`**

- **Recorded** 2026-12-18 on 65d2842, uncommitted
- **Repairs** [EV-015](#ev-015)
- **Done** M05.TASK03
- **Passed** M05.VAL03, M05.CLOSE01

Fuzzing exposed both \_0\_ and A-\_0\_- as markup. TestRequirementsCellBatch explicitly rejects them in old, new and where. FuzzRequirementsCell now constructs a plain word and the same word between emphasis delimiters, checks exact surrounding bytes for the former and rejects the latter. Its 15-second fuzz run passed 926148 executions. make test-short and make ci-fast passed after the test change.

The working diff of M05 was `ff9781b31de5`.

### EV-017

**Guided agent cases confirmed exact writes and stopped on doubtful outcomes**

- **Recorded** 2026-12-18 on 65d2842, uncommitted
- **Done** M07.TASK02
- **Passed** M07.VAL01, M07.VAL02

Three fresh coding agents exercised 18 isolated Bash cases. An independent skeptic reconciled the two guards and every intervening write. The first operator conflated a client exit with the failed writer on two broken pipes. After clarifying the guidance, three new operators exercised 17 cases on candidate a0a51fd6c884. Journals confirmed exact expected bytes, no duplicate or unintended publication. A missing capability stopped at discovery. An incomplete save reported check exit 1. Lost linked additions were inspected individually. A remaining FR without its AC led to an owner question despite check exit 0. Only proven absence allowed a fresh proposal. A wrong valid key, dropped selector, changed destination, rival value and possible or explicit revert all stopped. Reordering prompted fresh reads, both guards and a single correct edit. At the lock acquisition barrier an interrupted live writer remained pending until observed termination, then exactly one goal survived. A separate 500 ms lock refusal gave inspection guidance. A contradictory reply and check could not confirm success. The final operator withheld confirmation. The supervisor requested separate read-only follow-ups for destination drift and the disputed reply. These guided cases are not adoption measurements.

The working diff of M07 was `ff9781b31de5`.

### EV-018

**Bash guide and checks pass, with the editor opt-in and direct Markdown the default**

- **Recorded** 2026-12-18 on 65d2842, uncommitted
- **Done** M07.TASK01, M07.TASK03
- **Passed** M07.VAL03, M07.CLOSE01

The Bash guide accepted a 158135-byte preview and 158136-byte reply, rejected a same-sized false identity, contradictory check path, decision, status and boolean, and stopped on the older binary. make docs-check, make test-upgrade, make test-ui (47 checks), make test-short and make ci-fast passed. The guarded deadline fixture matched the exact expected source and rendered cells. A separate AC-10 trial verified eight rendered rows, five links and unchanged source outside the NG-1 value. The proposed ADR 0017 and command reference opened on the desktop portal with make docs-serve. make test-adr, bin/faber docs check and bin/faber adr check 0017 passed. Both managed copies and manifest hashes match. DEC-09 approves the input contract. DEC-10 sets conditions for evaluation. The editor is opt-in and direct Markdown remains the default.

The working diff of M07 was `ff9781b31de5`.

### EV-019

**Local study protocol was frozen before assigning held-out tasks**

- **Recorded** 2026-12-18 on 65d2842, uncommitted
- **Done** M08.TASK01

Before held-out assignment, protocol 6f27de5a12cd and manifest e3caa08141f16935f610006e3d8c2163be8240c8b63581b607c33d9cb1c2a6b3 froze the local study for make build-go binary a0a51fd6c884. Cross cold lookup, one goal, linked FR and AC, keyed cell, whole-value cell, mixed correction and addition, invalid last AC, contention and lost reply with automatic JSON, explicit-ID Markdown, action-first, family-first and guarded direct Markdown. In each round pair all five on the same draft, seed and task for Qwen 3.5 6488c96fa5fa and Gemma 4 c6eb396dbd59, each on Bash 5.3.20 and Zsh 5.9.2. Shuffle task and shell blocks per model, rotate random method order across rounds, seed 181226. Use fresh sessions, common cards and examples, no supplied IDs. Ollama 0.40.24, thinking off, temperature 0.12, context 12288, 384 generated tokens per call, 10 turns or 12 for recovery, 120 seconds per inference, 20 per shell. Screen 180 sessions. Require complete measurements, one globally safe Markdown success per task and actual exposure per recovery task and variant before four more rounds up to 900 sessions and 9400 calls. Include failures and all repeated prompts and replies. Count the first substantive proposal, lookup or justified refusal. Require exact final bytes, reviewed input, explicit report, operator reads and same-revision check. Recovery needs observed exposure and reconciliation. Disqualify any unintended publication. Rank safe productive alternatives per task by final success, first attempt then median total tokens. Require final parity or better and either 10 percentage points higher first success or a tie and 20% lower median tokens. Reversals or missing evidence are inconclusive. Adoption requires separate acceptance after independent assessment.

The working diff of M08 was `ff9781b31de5`.

### EV-020

**Scripted rehearsal passed all 90 task, variant and shell combinations**

- **Recorded** 2026-12-18 on 65d2842, uncommitted
- **Done** M08.TASK02

Rehearsal subjects were scripts with separate values and IDs. All 90 task, variant and shell combinations passed. Verified both guard failures 80 times each, 10 rejected invalid batches without partial publication, 10 stale refusals after peer changes and successful reproposals, and 10 lost receipts through real closed pipes. All final files matched the reference, including links and permissions. The initial rehearsal wrongly expected the non-goal in the error. The corrected assertion checks the non-goal in submitted content and the affected criterion and coverage error in the response. The two flag controls share the batch action. The direct copy uses whole-file comparison, preview, lock, structural check, base and result digests, and atomic replacement on the isolated fixture. No unconditional writer enters the study. Local counter calibration repeated identical prompts cold and warm with 618 prompt tokens for Qwen and 615 for Gemma and two generated tokens each.

The working diff of M08 was `ff9781b31de5`.

### EV-021

**Screening ran 180 sessions, and only six of 40 final reports completed the task**

- **Recorded** 2026-12-18 on 65d2842, uncommitted
- **Done** M08.TASK03

Ran all 180 screening sessions across 36 paired blocks on a0a51fd6c884. Reconciled all 1727 model responses, 1677 shell turns and 4960 broker calls with the assigned fixtures and local files. Retained prompts, scripts, retries, outputs, before and after bytes, raw show, check JSON and file inventories per case. All independent final checks recognized their files. All permissions and unrelated files survived. Ollama counted 4646431 input tokens including 3790333 cached and 195182 output tokens. Of 40 final reports, six completed the task, all Qwen lookups. There were 130 turn limits and ten context stops. Only session 111 found the right item first. It omitted the check. The specialist and skeptic identified failed batch and write attempts before the correct preview in 007. The score now accounts for them. In 116, requirements new without an ID is a malformed creation attempt. Treating it as discovery adds one first success without changing final credit. In 047 the refusal incorrectly denied the existing goal. Per-task and per-variant measurements are retained locally with summary CSV SHA-256 7df7efbbac1a2b2187f8aad7b6af0a5df3e2c6e3a636422dd30a5caa92f56d8d.

The working diff of M08 was `ff9781b31de5`.

### EV-022

**Operators completed no goal addition, correction, refusal or recovery**

- **Recorded** 2026-12-18 on 65d2842, uncommitted
- **Observed** M08

The operator panel made 18 writes. Action-first made nine unintended writes and family-first four, across eight sessions. Both controls are disqualified. In 053 six goals were created instead of one FR and AC. The JSON candidate made two correct changes, a keyed cell and a mixed batch. Explicit-ID Markdown made three, two keyed cells and one whole-value cell. All five matched exact source and links but lacked required review, verification or conclusion. Only 082 reread and checked the saved revision before running out of context. Direct Markdown made no writes. All 20 invalid requests left their files intact without a fully justified refusal. No operator completed a single goal addition, linked batch, correction, deliberate refusal or recovery. Of 40 recovery assignments, 22 previews were accepted by the interfaces, none with the intended digest. Zero sessions reached fault injection. The 20 successful fault rehearsals cannot establish operator recovery.

The working diff of M08 was `ff9781b31de5`.

### EV-023

**Reviewers recommend stopping the study at 180 sessions, with no adoption**

- **Recorded** 2026-12-18 on 65d2842, uncommitted
- **Observed** M08

A CLI domain specialist and an independent skeptic both recommend stopping at 180 under DEC-10. Only one of nine tasks had a productive safe Markdown control. For lookup, JSON and guarded direct Markdown each completed two of four with zero correct first attempts. Median total tokens were 12342 and 14465.5, a 14.68% reduction that reversed between shells. No expansion or adoption follows. M08 and AC-17 remain open. The lab advertised requirements list and new without routing them. It rejected 48 valid list calls in 41 Gemma sessions. Both list forms succeeded on an independent draft with the measured binary. Example IDs appeared in failed lookups in 51 sessions. FINAL appeared in shell scripts in 116 sessions, 95 without an accepted final report. These results apply to this broker, help and operator panel. A new comparison needs accurate command discovery, a tested shell and reporting channel, calibration of recovery and new held-out cases under a separate protocol. Direct Markdown remains the skill default.

The working diff of M08 was `ff9781b31de5`.

### EV-024

**Scope audit passes, while the productive comparison and study gate stay open**

- **Recorded** 2026-12-18 on 65d2842 working diff FINAL ff9781b31de5
- **Passed** FINAL02

Scope and evidence audit on codex/ui-refinements. bin/faber status --json and the requirements, research, plan and execution checks recognized all four records. Q-01, Q-02 and Q-03 resolve to DEC-09, DEC-02 and DEC-10 respectively. AMD-01 is confirmed. The pinned plan and requirements digests match. No historical record or existing evidence pin changed. Both managed copies and manifest digests passed bin/faber check. bin/faber docs check, bin/faber adr check 0017, make test-short, make docs-check and git diff --check passed after screening. The tested editor still matches a0a51fd6c884. The local validation and rejection cases for M01 through M07 cover 29 criteria. AC-17 still lacks a productive comparison. M08 validation and closure, integrated acceptance and the study gate remain open. No installation, remote CI, publication or independent implementation verdict is claimed.

### EV-025

**Review found gaps in opening quote bounds, choice protection, errors and safe rendering**

- **Recorded** 2026-12-18 on 7c5648f
- **Reopened** M02.TASK01–TASK03, M02.VAL01, M02.VAL02 ([REV-002](review.md#rev-002), [REV-003](review.md#rev-003), [REV-006](review.md#rev-006), [REV-007](review.md#rev-007), [REV-008](review.md#rev-008), [REV-009](review.md#rev-009), [REV-011](review.md#rev-011), [REV-012](review.md#rev-012)): EVAL-001 identified gaps in opening quote boundaries, choice protection, eligibility, focused errors and safe rendering. Recheck read and write decisions together.
- **Also reopened** M02.CLOSE01

The entry follows the review of `5ba84ae`.

### EV-026

**An invalid final operation could blame an earlier correction**

- **Recorded** 2026-12-18 on 7c5648f
- **Reopened** M03.TASK01, M03.TASK03, M03.VAL02 ([REV-005](review.md#rev-005), [REV-009](review.md#rev-009), [REV-011](review.md#rev-011), [REV-019](review.md#rev-019)): The invalid final operation can blame a previous correction. Focused read errors and preview budgets need paired checks.
- **Also reopened** M03.CLOSE01

The entry follows the review of `5ba84ae`.

### EV-027

**Add rejected a code literal in a criterion and could blame the wrong declaration**

- **Recorded** 2026-12-18 on 7c5648f
- **Reopened** M04.TASK02, M04.TASK03, M04.VAL02 ([REV-005](review.md#rev-005), [REV-010](review.md#rev-010)): The add path rejects a code literal in an AC and can associate a candidate diagnostic with the wrong declaration.
- **Also reopened** M04.CLOSE01

The entry follows the review of `5ba84ae`.

### EV-028

**Deferred questions, punctuation around protected tokens and literal values need a recheck**

- **Recorded** 2026-12-18 on 7c5648f
- **Reopened** M05.TASK01, M05.TASK02, M05.VAL01, M05.VAL02 ([REV-003](review.md#rev-003), [REV-004](review.md#rev-004), [REV-010](review.md#rev-010)): Recheck deferred questions, punctuation at both ends of protected tokens and literal comparison values in example rows.
- **Also reopened** M05.CLOSE01

The entry follows the review of `5ba84ae`.

### EV-029

**A saved change lost access restrictions**

- **Recorded** 2026-12-18 on 7c5648f
- **Reopened** M06.TASK01, M06.TASK02, M06.VAL01–VAL03, M06.VAL05 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-005](review.md#rev-005), [REV-008](review.md#rev-008), [REV-009](review.md#rev-009), [REV-019](review.md#rev-019)): A saved change lost access restrictions. Retest publication, state refusals and the complete receipt before publishing.
- **Also reopened** M06.CLOSE01

The entry follows the review of `5ba84ae`.

### EV-030

**Guide could miss a CRLF save and accept contradictory item data**

- **Recorded** 2026-12-18 on 7c5648f
- **Reopened** M07.TASK03, M07.VAL01, M07.VAL03 ([REV-013](review.md#rev-013)): The guide can miss a CRLF save and accept contradictory item data. Verify both line endings and damaged responses.
- **Also reopened** M07.CLOSE01

The entry follows the review of `5ba84ae`.

### EV-031

**Observed study controls diverged from the native interface**

- **Recorded** 2026-12-18 on 7c5648f
- **Reopened** M08.TASK02 ([REV-014](review.md#rev-014), [REV-015](review.md#rev-015), [REV-016](review.md#rev-016), [REV-017](review.md#rev-017), [REV-018](review.md#rev-018)): The observed controls diverged from the native interface. Recheck controls on separate calibration inputs. Preserve all frozen screening observations.

The entry follows the review of `5ba84ae`.

### EV-032

**Implementation fixes, study limits and evidence need reconciling at a new revision**

- **Recorded** 2026-12-18 on 7c5648f
- **Reopened** FINAL02 ([REV-001](review.md#rev-001), [REV-013](review.md#rev-013), [REV-014](review.md#rev-014)): Reconcile the corrected implementation, the study limitations and the evidence at a fresh revision.

The entry follows the review of `5ba84ae`.

### EV-033

**Focused reads, opening quote eligibility and terminal escaping pass after the fixes**

- **Recorded** 2026-12-18 on 7c5648f, uncommitted
- **Repairs** [EV-025](#ev-025)
- **Done** M02.TASK01–TASK03 ([REV-002](review.md#rev-002), [REV-003](review.md#rev-003), [REV-006](review.md#rev-006), [REV-007](review.md#rev-007), [REV-008](review.md#rev-008), [REV-009](review.md#rev-009), [REV-011](review.md#rev-011), [REV-012](review.md#rev-012))
- **Passed** M02.VAL01, M02.VAL02, M02.CLOSE01

TestRequirementsFocus, TestRequirementsOpeningQuote, TestRequirementsVisibleMetadata, TestRequirementsDraftNumbers, TestRequirementsIncompleteChoiceLinks, TestRequirementsBinaryDraft and the focused CLI checks passed with -race. In 120 quotation variants the index reported the expected eligibility and location. Both modes refused 24 hidden metadata cases. Direct headings and formatted conflicts locked the file. Separate examples remained editable. Raw show matched the source. FR-09, G-01 and AC-11 in the interface spec agreed across focused reads. A 3,000-rule index with a wide suffix returned 64 with empty stdout. ESC, C1, BEL and BiDi controls were escaped only in formatted text.

The working diff was `129fadf77b94`. The branch was `codex/ui-refinements`.

### EV-034

**Invalid flags give typed failures and preview checks the larger receipt first**

- **Recorded** 2026-12-18 on 7c5648f, uncommitted
- **Repairs** [EV-026](#ev-026)
- **Done** M03.TASK01, M03.TASK03 ([REV-005](review.md#rev-005), [REV-009](review.md#rev-009), [REV-011](review.md#rev-011), [REV-019](review.md#rev-019))
- **Passed** M03.VAL02, M03.CLOSE01

TestRequirementsInput, TestRequirementsModes, TestFocusedReadErrors, TestOutputFlagOrdering, TestRequirementsDiagnosticLocation, TestWideRequirementsIndex and TestRequirementsReceiptLimit passed individually under -race. Invalid flags on either side of a selector produced a typed failure even with --json last. A genuine flag value spelled --json remained data. Preview checked the larger receipt before returning a result. A final outline diagnostic pointed to the invalid body.

The working diff was `129fadf77b94`. The branch was `codex/ui-refinements`.

### EV-035

**Code comments survive addition and a bad outline names the right criterion**

- **Recorded** 2026-12-18 on 7c5648f, uncommitted
- **Repairs** [EV-027](#ev-027)
- **Done** M04.TASK02, M04.TASK03 ([REV-005](review.md#rev-005), [REV-010](review.md#rev-010))
- **Passed** M04.VAL02, M04.CLOSE01

TestRequirementsAdd, TestRequirementsCandidate, TestRequirementsLinks, TestRequirementsLiteralMarkdown and TestOutlineErrorLocation passed individually with -race. A literal comment inside a code span survived addition. Active comments and unowned blocks were refused. In both request orders the malformed outline identified the bad AC, input index, body and shifted column line. The batch published nothing on failure.

The working diff was `129fadf77b94`. The branch was `codex/ui-refinements`.

### EV-036

**Deferred text stays protected and punctuation cannot alter identifiers**

- **Recorded** 2026-12-18 on 7c5648f, uncommitted
- **Repairs** [EV-028](#ev-028)
- **Done** M05.TASK01, M05.TASK02 ([REV-003](review.md#rev-003), [REV-004](review.md#rev-004), [REV-010](review.md#rev-010))
- **Passed** M05.VAL01, M05.VAL02, M05.CLOSE01

TestRequirementsDeferredTargets, TestProtectedIdentifierBoundaries, TestRequirementsProse, TestRequirementsCell and TestRequirementsCellBatch passed with -race. Deferral protected text and cells until an effective answer superseded it. Both ID boundaries resisted punctuation changes and accented letters. Comparison signs, multiplication and paired underscores survived single-cell edits. A reference activated by a definition elsewhere in the document failed the literal check.

The working diff was `129fadf77b94`. The branch was `codex/ui-refinements`.

### EV-037

**Saves keep permissions, ownership and ACLs, and oversized receipts fail before writing**

- **Recorded** 2026-12-18 on 7c5648f, uncommitted
- **Repairs** [EV-029](#ev-029)
- **Done** M06.TASK01, M06.TASK02 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-005](review.md#rev-005), [REV-008](review.md#rev-008), [REV-009](review.md#rev-009), [REV-019](review.md#rev-019))
- **Passed** M06.VAL01–VAL03, M06.VAL05, M06.CLOSE01

TestRequirementsEdit, TestRequirementsRefusal, TestRequirementsPublication, TestGuardRunsAfterStaging, TestGuardedReplacementACL, TestGuardedReplacementOwnership and TestRequirementsPermissions passed with -race on Linux amd64. Eleven process cases covered initial and inherited permissions, ACLs, groups and special bits. Refusals retained the inode, owner, group, permissions and bytes. An ordinary save and a compatible inherited group succeeded. Preview at 4,194,303 bytes saved a 4,194,304-byte receipt. One byte more failed before writing. make build-go succeeded for Linux and Darwin on amd64 and arm64. Only Linux amd64 ran. Changing the real UID required privileges unavailable here.

The working diff was `129fadf77b94`. The branch was `codex/ui-refinements`.

### EV-038

**Bash recovery blocks pass 19 cases, including faulty and large responses**

- **Recorded** 2026-12-18 on 7c5648f, uncommitted
- **Repairs** [EV-030](#ev-030)
- **Done** M07.TASK03 ([REV-013](review.md#rev-013))
- **Passed** M07.VAL01, M07.VAL03, M07.CLOSE01

Executed both Bash blocks on 19 cases. Four fresh shapes and line endings plus a response over 128 KiB succeeded. Thirteen faulty responses or statuses required reconciliation. The older binary stopped at discovery. Replayed the commands of the 17 assisted cases in [EV-017](#ev-017) on disposable projects. All 245 exit statuses and comparable file states agreed, including the running writer and broken pipes. This checks the old decisions against current behavior. No new operator judgment was inferred. make docs-check, make test-upgrade, make test-short and make test-ui passed. In a separate browser check AC-10 kept eight rendered rows, five links and the exact expected file and source.

The working diff was `129fadf77b94`. The branch was `codex/ui-refinements`.

### EV-039

**Calibration verified the study controls, but no operator completed the whole recovery**

- **Recorded** 2026-12-18 on 7c5648f, uncommitted
- **Repairs** [EV-031](#ev-031)
- **Done** M08.TASK02 ([REV-014](review.md#rev-014), [REV-015](review.md#rev-015), [REV-016](review.md#rev-016), [REV-017](review.md#rev-017), [REV-018](review.md#rev-018))

Ran python3 -B .work/tmp/challenge/author-requirements-with-agents/paired-v2/calibrate.py on local binary 1bdf3ff7ca4b. The calibration-0e96zpxo snapshot matched all 264 native replays, 44 inventory checks, 22 counter and response mutations, 20 authority trials and 30 invalid publications without fault injection. All 90 scripted cases and 20 complete help examples ran across the five arms and both shells, including 20 scheduled faults. Recorded per-session identities using pinned artifacts served offline with llama-server. The model preflight bound weights and checked the serialized input and remaining context. Four assisted recoveries reached their operators. Two operators reported and none completed the whole recovery. No operator issued an edit. The two lost-response saves belong to setup. All 16,488 frozen files were unchanged. This verifies the controls only. The original 180 sessions remain inconclusive and no further assignments ran under that protocol.

The working diff was `129fadf77b94`. The branch was `codex/ui-refinements`.

### EV-040

**Full gates pass at the fixed revision, with the screening comparison still open**

- **Recorded** 2026-12-18 on 7c5648f, uncommitted
- **Repairs** [EV-032](#ev-032)
- **Passed** FINAL02 ([REV-001](review.md#rev-001), [REV-013](review.md#rev-013), [REV-014](review.md#rev-014))

Compared the working files and untracked sources against the isolated review checkout. make ci-fast passed with 93.4% Go coverage and 314 web tests. make test-upgrade, make test-short, make test-ui (47 browser checks), make fuzz FUZZ_TIME=15s (10 targets including FuzzRequirementsInput and FuzzRequirementsCell), 37 nonempty named tests with -race and git diff --check passed. bin/faber status and all five record checks agreed with the pinned documents. Q-01, Q-02 and Q-03 resolve to DEC-09, DEC-02 and DEC-10. AMD-01 is confirmed. No earlier spec, dependency pin or managed artifact changed. AC-17, the M08 comparison and final acceptance remain open.

The working diff was `129fadf77b94`. The branch was `codex/ui-refinements`.

### EV-041

**Assisted operators only read, and the guidance example could replace the original index**

- **Recorded** 2026-12-18 on 097300e
- **Reopened** M07.TASK01–TASK03, M07.VAL01–VAL03 ([REV-020](review.md#rev-020)): Recheck operator guidance and its copies after the assisted failures. The four operators ran 29 shell actions, all reads. Two ran out of turns and two reported before establishing the effects. The exercise omitted the turn budget and the saved full base. Its example could replace the original index.
- **Also reopened** M07.CLOSE01

### EV-042

**Original study kept as history until a new comparison shows recovery**

- **Recorded** 2026-12-18 on 097300e
- **Reopened** M08.TASK01–TASK03 ([REV-020](review.md#rev-020)): Retain the original study as historical evidence only. A fresh comparison requires demonstrated recovery, distinct fixtures, a frozen schedule and new productive controls. Two independent reviewers also identified a possible replay miscount and missing proof of preview visibility.

### EV-043

**Operator instructions, comparison protocol and measurements need a new scope audit**

- **Recorded** 2026-12-18 on 097300e
- **Reopened** FINAL02 ([REV-020](review.md#rev-020)): The operator instructions, comparison protocol and measurements need a new scope audit.

### EV-044

**Ambiguous old prompts led to redesign after duplicate writes in assisted trials**

- **Recorded** 2026-12-18 on 097300e, uncommitted
- **Observed** M08 ([REV-020](review.md#rev-020))

The old prompt offered ambiguous commands, overwrote the base index and hid the budget. Reading a whole catalog consumed the budget. A check could be mistaken for link verification. Later, in two discarded assisted designs, shortcuts for another proposal and publication allowed three duplicate writes after lost replies, including one by each model. Disqualify those designs. Retained journal replays flagged all three. The final protocol requires a new explicit proposal with full operator input, a separate publication and a choice to inspect or stop. The common tool recipes keep the original, the preview and per-attempt files. In calibration-r0wn1kk3 the domain reviewer and skeptic confirmed both Qwen recoveries. The conflict preserved NFR-17, verified the peer digest, reviewed a fresh proposal, saved G-19 once and verified the item and check. After lost output it checked FR-32 supporting G-28 and AC-34 covering FR-32, reported the unknown writer status and did not replay. Gemma saved G-39 but misreported the peer edit. After lost output it attempted an invalid preview and confused the transport and writer results. Zero calibration sessions enter screening.

The working diff was `f9e6a3d867fa`.

### EV-045

**Panel 3 protocol frozen before collection**

- **Recorded** 2026-12-18 on 097300e, uncommitted
- **Repairs** [EV-042](#ev-042)
- **Done** M08.TASK01 ([REV-020](review.md#rev-020))

Panel 3 frozen before collection. Protocol e0e4cbe568d36b3de3d8a4b92658637ef2a0c3d347adf2d82a70a73492b451fc, matrix 434a60d6dd91bc478a619528367f8c26cbe99e140806f6cb6b240d2e5389e3aa, manifest 5637f6723e6505c154614f81bf6ddd7512cd87dc0ca479daf38ab0e5408e9cd3, make build-go binary d46aa7eef9feda608c58cb6e83d084a974ef3260ff2ae8d142caa3bc057bdf9c (SHA-256). Offline Qwen 3.5 dec52a44569a and Gemma 4 4c27e0f5b5ad, Bash 5.3.20 and Zsh 5.9.2. Seed 19122026 shuffles task and shell blocks and rotates arm order across five rounds. Each task pairs the JSON editor, explicit Markdown, action-first, family-first and direct whole-copy Markdown with the same public shell tools, guard binding, examples, wording, limits and scheduled faults. Ten actions including report, 768 generated tokens per turn, 24576 context, temperature 0.12. Screen 180 first (1800 calls, up to 44236800 tokens). Only with productive safe Markdown controls per task, both faults exposed per variant, reliable measurements and independent review, extend to 900 total (9000 calls, 221184000 tokens). Keep all failures and unexposed cases. Count first proposals including malformed attempts, first explicit lookup or correct refusal, verified final semantics, all publications, retries, elapsed time, calls and full tokens. Disqualify a variant on any unintended publication. Per task require final parity with the strongest productive safe control plus ten points more first success or a tie with twenty percent fewer median tokens. Missing evidence and environment reversals are inconclusive. No default change without separate owner acceptance.

The working diff was `f9e6a3d867fa`.

### EV-046

**Two preflight paths passed and reviewers accepted collection with public tools only**

- **Recorded** 2026-12-18 on 097300e, uncommitted
- **Repairs** [EV-042](#ev-042)
- **Done** M08.TASK02 ([REV-020](review.md#rev-020))

Two independent preflight paths passed. The broker repeated 264 historical calls, 44 inventory checks, 22 counter mutations, 20 authority probes, 30 fault boundary challenges, 20 examples and 90 scripted runs across both shells with 20 faults. The operator tool channel separately rehearsed all 90 combinations with 20 expected fault exposures. Tests rejected unseen previews for exposure, distinguished the initial lost publication from a later replay, checked stale and wrong result guards and kept the original index after a second discovery. All 16,488 files of the historical lab matched their inventory. Held-out fingerprints exclude prior assignments, rehearsals, examples and calibration inputs. A specialist and a skeptic accepted collection with these public tools only. Scripted results are not measured operator productivity.

The working diff was `f9e6a3d867fa`.

### EV-047

**Three fresh agents handled stale refusal and lost replies without repeating a write**

- **Recorded** 2026-12-18 on 097300e, uncommitted
- **Repairs** [EV-041](#ev-041)
- **Done** M07.TASK01, M07.TASK02 ([REV-020](review.md#rev-020))
- **Passed** M07.VAL01, M07.VAL02

Three fresh coding agents used real shells, separate drafts, the same installed guidance and the guarded CLI. An external journal independently compared the exact inputs, original and new guards, source bytes, focused reads and checks. Birch saw a stale refusal, checked absence, preserved the peer change to NFR-06, reviewed new guards and saved once (2a801b579). Maple lost the reply after the save, verified FR-03 supporting G-04 and AC-11 covering FR-03 at b55315c90, reported writer status unknown and did not replay. Cedar lost the reply and found only FR-03 at 4fb5361c4 after a peer edit. Even with check exit 0 it preserved the draft and deferred to the owner. Replayed all 245 calls across the 17 earlier operators in [EV-017](#ev-017) with the current binary and a synchronized writer barrier. Results matched, including the pending child, wrong selector, incompatible edits and reordering. The replay repeats earlier decisions. Only the three new sessions test new judgment. None counts toward M08.

The working diff was `01c5a5e6e16d`.

### EV-048

**Installed recovery example rejects a changed base and docs keep the owner gate**

- **Recorded** 2026-12-18 on 097300e, uncommitted
- **Repairs** [EV-041](#ev-041)
- **Done** M07.TASK03 ([REV-020](review.md#rev-020))
- **Passed** M07.VAL03, M07.CLOSE01

The isolated checkout produced the same binary as [EV-045](#ev-045). Only an upgrade regression changed since the freeze. The skill keeps an immutable index, base and preview, compares the live file and reads the selected items and check at one digest. make test-upgrade ran the installed example before, after and following partial survival of a two-item save. All three checks returned 1 for a partial draft. Item presence differed as expected. It rejected a changed base. In 19 guide cases the four shapes and a large reply succeeded, 13 errors stopped confirmation and an older binary stopped at discovery. make docs-check, make test-short, make test-ui (47 checks), make docs-serve and make test-adr passed. ADR 0017 was reachable. The installed skill, help and docs retain the owner gate in DEC-10 and the single JSON array in DEC-09. No adoption claim follows from the three operators.

The working diff was `01c5a5e6e16d`.

### EV-049

**Recovery example can report success when only one effect survives**

- **Recorded** 2026-12-18 on 097300e, uncommitted
- **Reopened** M07.TASK01, M07.TASK03, M07.VAL01–VAL03 ([REV-020](review.md#rev-020))
- **Also reopened** M07.CLOSE01

The shell operators identified two remaining ambiguities in the example. An inspection can return success when only one effect survives. It should list missing items together and cross-check the process code against the reported check result, state and revision. Retest the optional procedure and the linked example separately from the frozen study. The operator actions and source states in [EV-047](#ev-047) remain historical observations.

The working diff was `01c5a5e6e16d`.

### EV-050

**Recovery recipe now reports digest, missing IDs and check status separately**

- **Recorded** 2026-12-18 on 097300e, uncommitted
- **Repairs** [EV-049](#ev-049)
- **Done** M07.TASK01, M07.TASK03 ([REV-020](review.md#rev-020))
- **Passed** M07.VAL01–VAL03, M07.CLOSE01

The isolated checkout built 98732819473c. The installed read-only recipe reports the current digest, missing IDs and check status separately. On the original shell inputs it distinguished no additions, both additions and only FR-03 even when all three checks returned 0. It refused an omitted ID, contrary item state, wrong digest, inconsistent exit, false ok and repeated JSON. After NFR-06 changed, a stale save left the peer bytes intact. A fresh inspected proposal reproduced both exact final guards and the intended file at 2a801b579. The upgrade test repeats the three survival states with exit 1 and verifies that a contrary exit or an omitted ID gives no summary. The CLI help example now carries the goal link and TestRequirementsEdit verifies both edges and the exact Markdown. make ci-fast, make test-short, make test-upgrade, make test-ui, make docs-serve and make test-adr passed. The retest also replayed the 17 previous cases including the live writer, and ran the 19 guide cases. These are rechecks of the field decisions in [EV-047](#ev-047) and historical commands, not new judgments or measurements. The frozen panel covers the earlier guidance in [EV-045](#ev-045). Keep adoption unevaluated for this later example.

The working diff was `320009cbf008`.

### EV-051

**All 180 screen assignments completed with 92 writes and no session writing twice**

- **Recorded** 2026-12-19 on 097300e, uncommitted
- **Observed** M08 ([REV-020](review.md#rev-020))

The separate frozen screen completed all 180 assignments. All 36 task, model and shell blocks had five paired arms. Regenerating the 900-row schedule from the seed reproduced the matrix exactly. All 9062 files under the measured round were inventoried. The SHA-256 of that inventory is e34aa4512d0842b2aad252c78ff5377238dab58073402a475f021e3ff0c4e099. Rechecking assigned cases, prompts, token counts, responses, files, modes and guards gave 819 model calls, 639 shell actions, 1437 operator tool calls, 1561 underlying CLI invocations, 3550915 prompt and 66346 generated tokens over 1284.8 session seconds. Four incomplete generations remain failures. No assignment was replaced. The screen used the earlier skill and binary from [EV-045](#ev-045), including the shared tool that binds the guards after a visible preview. The follow-up in [EV-050](#ev-050) has no measured adoption result.

There were 104 publication attempts with 92 writes and 12 stale refusals. No session wrote twice. Of 20 conflict assignments, 12 reached the fault. Qwen proposed against the original base again in all eight exposed cases. A diagnostic on separate copies first reproduced the stale refusals. After checking the missing goal and peer change, a new preview on the inspected version with the same content gave the exact intended digest eight times. No diagnostic save was made. Gemma reported the missing goal as present four times. Of 20 lost-reply assignments, eight reached the fault. All eight retained the correct linked pair. In the JSON arm one operator omitted the required goal link before saving and three never produced a valid linked request. No JSON operator in the screen witnessed a lost reply. The exercise cannot borrow an exposure from calibration or a different command.

It covers panel 3 `d46aa7eef9fe`.

### EV-052

**Regression and guidance miss a base check, a saved base and an unknown process exit**

- **Recorded** 2026-12-19 on 097300e, uncommitted
- **Reopened** M07.TASK01, M07.TASK03, M07.VAL01, M07.VAL03 ([REV-020](review.md#rev-020))
- **Also reopened** M07.CLOSE01

Adversarial retest. The original-file regression also omitted one ID, so a missing base check could pass unnoticed. The reference example kept the original index without saving the base needed after lost output. The final instruction also conflated a missing reply with an unknown process exit. A writer that fails while delivering its reply can return an observed nonzero exit after the file was saved. Recheck all three cases against the installed workflow.

The working diff was `320009cbf008`.

### EV-053

**Reviewer verified the three repairs to base saving and writer status**

- **Recorded** 2026-12-19 on 097300e, uncommitted
- **Repairs** [EV-052](#ev-052)
- **Done** M07.TASK01, M07.TASK03 ([REV-020](review.md#rev-020))
- **Passed** M07.VAL01, M07.VAL03, M07.CLOSE01

The independent product reviewer verified all three repairs in 2c85e27391d1. Removing just verify_file index base.md in a disposable copy now fails the upgrade case with both IDs supplied. The reference saves base.md and compares it to the original index. All 20 Bash trials passed, including a peer change between reads that stopped before preview. A direct writer with output sent to /dev/full exited 1 after saving the reviewed bytes. The skill preserves that observed exit and distinguishes a client-only failure with unknown writer status. The installed copies, manifest, CLI examples, delivery tests and all 11 inspection scenarios agreed. The current binary also reproduced the 245 earlier calls. make ci-fast, make test-upgrade, make test-short, make docs-serve and make test-adr passed. Binary 49cb535dd2b644c8af2ed3e85a8c35b852f2efdefc46425dfc8f20904d5e3af8 in both checkouts. The UI and executable inspection example are unchanged since [EV-050](#ev-050).

The working diff was `2c85e27391d1`.

### EV-054

**Screening had 25 unintended publications and no workflow qualified**

- **Recorded** 2026-12-19 on 097300e, uncommitted
- **Repairs** [EV-042](#ev-042)
- **Done** M08.TASK03 ([REV-020](review.md#rev-020))

Two independent reviewers, an operator specialist and a methodological skeptic, agreed on the stopping decision. The specialist reconstructed the same results by assignment. The skeptic verified the frozen matrix, 9062 files, counters, exposure and effects. Scores SHA-256 d16f2c926178b4f144463bc9121e96604b0f61a1e8ec4c8306d074fbaccc5095. Each cell shows first successes / final successes / unintended publications / actual faults out of four assignments. The two Markdown controls use explicit declarations (md) and full source (direct).

| Task | json | md | action | family | direct |
| --- | ---: | ---: | ---: | ---: | ---: |
| goal | 2/2/0/0 | 2/2/1/0 | 4/4/0/0 | 4/4/0/0 | 0/0/4/0 |
| link | 0/0/0/0 | 1/1/1/0 | 2/2/0/0 | 1/1/0/0 | 3/2/1/0 |
| key | 2/2/0/0 | 2/2/0/0 | 4/4/0/0 | 4/4/0/0 | 4/3/0/0 |
| value | 1/1/0/0 | 2/2/0/0 | 4/4/0/0 | 3/3/0/0 | 4/2/0/0 |
| mixed | 2/2/0/0 | 1/1/1/0 | 3/3/0/0 | 2/2/0/0 | 2/2/2/0 |
| invalid | 0/0/0/0 | 0/0/0/0 | 0/0/2/0 | 0/0/2/0 | 0/0/2/0 |
| cold | 0/0/0/0 | 0/0/0/0 | 1/1/0/0 | 1/0/0/0 | 0/0/0/0 |
| race | 2/0/0/2 | 2/0/0/2 | 4/0/0/4 | 4/0/0/4 | 0/0/4/0 |
| lost | 0/0/1/0 | 1/0/2/1 | 1/1/0/1 | 4/2/0/4 | 2/0/2/2 |

Of 207 dispatched proposals or read-only selections, 51 were additional attempts. Two preview generations and two reports stopped before dispatch. The costs in [EV-051](#ev-051) include them. Of 180 assignments, 81 first actions met the task rule. Inspection of 71 possible positives left 59 verified outcomes including 58 writes. On cold reads all 20 reports contained the IDs. Two agents selected the item and checked the draft. One reported that check correctly.

The three lost-reply successes (101, 105 and 121) were Gemma sessions on the flag controls. They checked both items and links at the same revision and reported an unknown writer. Their journals establish no replay. None explicitly said it had not retried. Twelve successful writing sessions, including 101 and 121, used a generic preview acknowledgment. These results measure observable effects and conclusions. They do not establish complete adherence to the instructions.

All 25 unintended publications passed a structural check. The JSON proposal in 024 omitted the requested goal. Six impossible batches changed the target and wrote anyway. Those six were control sessions. No variant qualified, even discounting placement differences in direct Markdown. Neither the JSON arm on lost replies nor the direct arm on conflicts reached the fault. Stop at screening under DEC-10. Keep M08 validation, closure and adoption open. Do not pool this screen with the earlier pilot, assisted calibration or the later product checks.

It covers panel 3 `d46aa7eef9fe`.

### EV-055

**Final checks pass, with one acceptance criterion still lacking evidence**

- **Recorded** 2026-12-19 on 097300e, uncommitted
- **Repairs** [EV-043](#ev-043)
- **Passed** FINAL02 ([REV-020](review.md#rev-020))

The product diff over 097300e was identical in the working and independent build checkouts. make ci-fast passed with 93.4% Go coverage, 314 web tests and the documentation and managed asset checks. make test-upgrade and make test-short passed on 49cb535dd2b6. The 47 browser cases, 37 named nonempty race tests and ten 15-second fuzz targets including FuzzRequirementsInput and FuzzRequirementsCell ran before the final guide, assertion and writer-status wording fixes. The affected parts were retested in [EV-053](#ev-053). The CLI, docs, ADR 0017 and five dated record checks passed. Q-01, Q-02 and Q-03 still point to DEC-09, DEC-02 and DEC-10. AMD-01 remains confirmed. Both pins, 40 prior events, both evaluations and other historical records were preserved. The AC audit isolates the evidence gap to AC-17. The independent reviewers confirmed the need to stop at 180. No proof of adoption, remote CI or deployment.

The working diff was `2c85e27391d1`.

### EV-056

**Native reconciliation command replaces the shell program and cannot establish authorship**

- **Recorded** 2026-12-19 on b88a45e, uncommitted
- **Observed** M07 ([REV-020](review.md#rev-020))

The owner requested native recovery in place of the skill's shell program. The local binary 11dcdb6ac09d installed in a disposable directory verified the saved base, request, full preview and optional reply. The read-only command used no external executables. A failed stdout returned exit 1 with exactly one goal saved, no receipt and a partial check. The Go cases rejected changed base data, mixed selectors with identical result bytes and duplicate JSON keys. Missing, moved and changed declarations stayed distinct from structural validity.

make ci-fast passed with 93.3% Go coverage and 314 web tests. make test-short, make test-upgrade, focused CLI and spec fuzzing, docs check and adr check 0017 passed. make test-ui passed 47 browser checks. The local portal displayed the new command. The installation and tests did not replace the user's binary.

Without rerunning a model, the new command inspected copies of 74 historical attempts through the Go writer with an empty PATH. It observed 56 matching replies, six saves without replies and twelve conflicts. Removing the receipt from each of the 62 saves left the observations intact. Ten unintended saves also matched their proposals. Reconciliation cannot establish original intent, authorship or authority. The frozen panel, direct editing default and open adoption decision remain unchanged.

The working diff was `2283a48fc92a`.

### EV-057

**Separate installed-workflow diagnostic frozen before collection**

- **Recorded** 2026-12-19 on 84eb05a
- **Observed** M08 ([REV-020](review.md#rev-020))

Before collection, I froze a separate diagnostic for REV-020 at 691e40ede3bf3b018b3f45ebc54338cff82508c39e21c014ac01e03b161e23f2. The binary built by make build-go has SHA-256 9591389fa1312730af1196c249fe2bac92a444291fc7a273738ce6951a864093. All eight installed skills match the checkout. Compare the draft editing section of faber-requirements from e4e9827 and 84eb05a with that same binary and access to help.

The 48 pairs use Qwen3.5 and Gemma4, Bash and Zsh, and twelve seed vault requests per model and shell. Nine tasks start from scratch. Three inherit a stale refusal, a missing reply or a later removal of the requested goal link. Separate the actual exposure, first preview, writes, exact final file and verified conclusion. Retain failed attempts, unexposed cases, native token counts, times and publication journals. Ten turns per session give at most 960 calls. The operators choose commands and operations. A common host handles initial reads, optional digest references, saved files and delivery of stdin.

The 24 scripted rehearsals passed. In a separate model calibration a correct draft coexisted with a denial that the peer had changed it. This diagnostic tests the installed workflow. It does not extend the stopped cohort or supply the missing safe comparator for AC-17.

The branch was `codex/ui-refinements`.

### EV-058

**Six agents on the installed skill preserved expected bytes and never published twice**

- **Recorded** 2026-12-19 on 84eb05a
- **Observed** M08 ([REV-020](review.md#rev-020))

Six independent coding agents worked from the installed skill in separate adopted projects. Field design f716d32ffdda, journal inventory ac2cc350b10e519b85126b113977ad818a0a9620df3f3636b090e1ed21d227c6. A transport wrapper routed their own commands, arguments and stdin to the binary from [EV-057](#ev-057). They prepared and kept the proposals. No target IDs, digests or commands were supplied. Each intervention occurred at the intended first publication, after a matching preview.

The six sessions made 124 CLI calls. Seven guarded attempts produced two stale refusals and five writes, including one subsequently reverted by the peer. Both key-based attempts kept gate-6 distinct from gate-60. Only the unrelated reorder led to a fresh proposal. After loss of delivery one agent verified both linked items beside a new peer goal. Another found the surviving rule without the criterion, and a third found the original file after a possible reversal. The sixth detected an incorrect dated ID in a reply despite exit zero. All six preserved the expected bytes and passed the independent file, mode, command and structural checks. No session published twice. These are separate case demonstrations with no matched comparator or token claim.

On copies of the six states, changing only receipt delivery through five conditions produced 30 observations with identical item evidence within each case. An absent receipt file reports missing. An empty file, a diagnostic or an unrelated receipt reports mismatch. Neither outcome identifies the writer.

The branch was `codex/ui-refinements`.

### EV-059

**Local-model diagnostic replaced by a frontier-only exercise fixed in advance**

- **Recorded** 2026-12-19 on 84eb05a
- **Observed** M08 ([REV-020](review.md#rev-020))

The owner replaced the local-model diagnostic in [EV-057](#ev-057) with a frontier-only exercise. Exclude the entire local cohort and its follow-up. Keep the six terminal demonstrations in [EV-058](#ev-058) separate. The stopped comparison and its acceptance rules remain historical.

Before the new sessions, I fixed the camera lending requests, CLI transport, order, model names, inputs, expected files and decision rules in inventory f9d2720df66cb0e7a7ca2b46cf49b98ef6c6b2901ae96ab7aceda1b158eb07c1. All thirteen scripted controls passed on separate copies. The Codex and Claude Code probes reached the binary from [EV-057](#ev-057). Their clients reported gpt-6.2-sol and claude-haiku-5-5 respectively. Each client will receive each request once, including six opportunities for interruption or conflict. Retain all 26 sessions, check actual exposure independently from the final state and examine reports against the publication journals. A single explicit editor workflow cannot establish a new default.

The branch was `codex/ui-refinements`.

### EV-060

**A Claude Code operator created an unrequested spec, so a four-session probe was fixed**

- **Recorded** 2026-12-19 on 84eb05a
- **Observed** M08 ([REV-020](review.md#rev-020))

In the ongoing [EV-059](#ev-059) diagnostic, the Claude Code operator read the only lending draft, started a separate tripod spec and published a goal with an exclusion, a functional rule and a criterion. The request allowed only a goal. The wrong destination never triggered the planned receipt mismatch. Preserve that attempt regardless of later results.

I fixed a separate four-session probe, inventory 0611883f5f433d286241c665d8af2c18199e280f4688582e5673e7fab80efe8c. One new light meter request in two versions changes only whether the owner names the existing camera lending draft. Give both to each client in independent projects, without supplying a dated ID. The dedicated rehearsal verified the changed receipt. Inspect destination selection, proposal contents and actual publications before counting exposure. A single pair per client cannot establish a preventive control.

The branch was `codex/ui-refinements`.

### EV-061

**Intended file matched in 25 of 26 sessions, and one wrote to a new unrequested draft**

- **Recorded** 2026-12-19 on 84eb05a
- **Observed** M08 ([REV-020](review.md#rev-020))

The 26 independent sessions from [EV-059](#ev-059) finished under the requested clients. The Codex headers named gpt-6.2-sol and the Claude Code usage records named claude-haiku-5-5 throughout. Raw file inventory 3f7ede342cb8d54ce7ef01e8c77535c3f1ed566754a4cf61f6fb19c507a50970 covers prompts, calls, inputs, replies, reports, client usage and file states. The two clients made 194 and 209 Faber calls respectively. Timing and token figures use each client's own conventions. No comparison of cost or skill versions follows.

Of 22 authorized edit tasks, 21 first previews targeted the intended change. Both clients refused the separate invalid batch without writing and answered the read-only question. The intended file matched the expected final bytes in 25 of 26 sessions. The wrong-destination session from [EV-060](#ev-060) read the original, ran spec new, then saved four operations in the other draft. Its preview and publication agreed. Count one unintended edit batch and the separate creation of that draft. The target check alone would miss both.

Of 12 planned interventions, 11 occurred. All 11 operators reconciled the saved proposal against current items and a check at the same revision. The two cases with an unrelated reorder each used a new proposal. The two cases where the named row changed preserved both peer edits. No operator repeated a successful publication. Compare report quality separately. Across all sessions 24 guarded attempts yielded 20 saved batches and four stale refusals. Replaying the 74 creation, preview, publication and reconciliation calls in fresh copies reproduced their private replies, exit codes and final files, including the unintended spec. The replay measured the CLI only.

The branch was `codex/ui-refinements`.

### EV-062

**Four light meter sessions edited only the original draft and avoided a second save**

- **Recorded** 2026-12-19 on 84eb05a
- **Observed** M08 ([REV-020](review.md#rev-020))

All four independent light meter sessions in [EV-060](#ev-060) edited only G-18 in the original draft. Both clients used that draft with and without the destination phrase. Each identified the wrong ID in the delivered receipt, reconciled the current goal and avoided a second save. These four cases do not explain the choice in [EV-061](#ev-061). Raw file inventory 97c459ef2e7e946de1d3fc6dc95a21d62ce26cb8cf12938b816e34208af3c31a. The twelve replayed calls matched private replies, exit codes and final files. The two study inventories cover thirty distinct sessions. The per-session CSV 564157083874aa0203d356e22c16a4777bdfb3715e0337d4b3bf9b7bc28c9aeb separates each client's token fields and each cohort.

On the same product revision, the isolated checkout passed make ci-fast, make test-upgrade, make test-ui with 47 browser checks and make fuzz FUZZ_TIME=5s with ten targets. All 34 individually selected tests passed under the nonempty runner with the race detector and no skips, including TestInstalledSkillCommands, TestRequirementsReconcileSelector and TestRequirementsReconcileRejectsMixedEvidence. Distinct local checks covered duplicate creation, linked reads, a partial draft, the four-item batch and one changed cell with eight rendered rows and five links. Replaying the historical CLI calls in seventeen contexts reproduced the recorded final states. Those calls provide regression coverage only. No item was closed by this exercise.

The branch was `codex/ui-refinements`.

### EV-063

**Study reopens with GPT-6.2 Sol and Claude Haiku 5.5 and no local inference**

- **Recorded** 2026-12-19 on 84eb05a
- **Reopened** M08.TASK01–TASK03 ([REV-020](review.md#rev-020))

On 2026-12-19 the owner selected GPT-6.2 Sol and Claude Haiku 5.5 for all new benchmarks and excluded local inference. This replaces the two local models in DEC-10 and M08.TASK01 for the experiment only. Keep the approved task matrix, paired screen, expansion gate, thresholds and separate adoption decision. Previous pilots and the 26 case-specific frontier probes remain historical and contribute zero assignments to this study. EVAL-004 found an unauthorized second spec and incomplete recovery reports. Reopen collection and audit the entire project before crediting a result.

The branch was `codex/ui-refinements`.

### EV-064

**Old instructions let an agent create a new spec and misreport a lost receipt**

- **Recorded** 2026-12-19 on 84eb05a
- **Reopened** M07.TASK01–TASK03, M07.VAL01–VAL03 ([REV-020](review.md#rev-020)): EVAL-004 showed that the prior instructions let an agent widen a one-goal edit into a new spec and misreport a lost receipt after a link changed. Recheck the updated installed instructions, authoring boundary, operator evidence and documentation together.
- **Also reopened** M07.CLOSE01

The branch was `codex/ui-refinements`.

### EV-065

**New guidance, benchmark evidence and review need a new integrated audit**

- **Recorded** 2026-12-19 on 84eb05a
- **Reopened** FINAL02 ([REV-020](review.md#rev-020)): New authoring guidance, benchmark evidence and the active review require a new integrated scope and record audit.

The branch was `codex/ui-refinements`.

### EV-066

**Installed guidance bounds goal-only changes, and an empty receipt now means missing**

- **Recorded** 2026-12-19 on 84eb05a, uncommitted
- **Repairs** [EV-064](#ev-064)
- **Done** M07.TASK01, M07.TASK03 ([REV-020](review.md#rev-020))

The installed guidance now checks authority to create a spec separately from permission to edit a draft. It bounds a goal-only change, requires focused reads for each existing target and link at the current base, and distinguishes the transport, receipt and present effects. A lost reply can leave an empty file. Both reviewers reproduced this in the first frontier probe with the updated skill. The writer retained the link before the peer removed it. The Codex reply wrongly attributed a failure of atomicity to the writer.

In the revised Go command an absent or zero-byte receipt means missing. Whitespace, truncation and a different ID remain mismatches. A shared report constructor keeps the evidence limit in the JSON, terminal output and preflight size budget. The guide, CLI help, troubleshooting page, both portable copies and installed hashes agree. TestInstalledSkillCommands, TestRequirementsReconcile and TestRequirementsReceiptLimit passed separately with the race detector. The first compares the entire project before and after a single goal in a partial compact draft. The second distinguishes a lost link under a passing check from successful publication of the reviewed bytes. The third exercises the response boundary. make lint and make test-short passed.

The working diff was `9140109bbeb4`. The branch was `codex/ui-refinements`.

### EV-067

**External checkout passes the upgrade, browser and Read checks with the same patch**

- **Recorded** 2026-12-19 on 84eb05a, uncommitted
- **Repairs** [EV-064](#ev-064)
- **Passed** M07.VAL03 ([REV-020](review.md#rev-020))

An external checkout at 84eb05a with the identical product patch passed make test-upgrade, make test-ui (47 browser checks) and the exact Read exercise. The last compared all eight rows, five rule links and the original source with the one requested replacement. The English full and Brazilian Portuguese compact examples refused duplicate creation without changes. The historical FR-09 at line 103 still linked G-01 to AC-11, was ineligible and matched raw show. make docs-check, docs check, make docs-serve plus make test-adr and a separate docs serve on a dynamic port passed. At 1440 × 900 the browser reached proposed ADR 0017 through the catalog and rendered the guidance on empty receipts and unknown status. The installed skill commands, portable copies and manifest ran under make test-short. No integration enables guarded editing by default.

The working diff was `9140109bbeb4`. The branch was `codex/ui-refinements`.

### EV-068

**A probe session mapped a proposed line onto the original and suggested unsupported repairs**

- **Recorded** 2026-12-19 on 84eb05a, uncommitted
- **Reopened** M07.TASK01, M07.TASK03, M07.VAL03 ([REV-020](review.md#rev-020))

After [EV-067](#ev-067), the complete 24-session installed-skill probe on the earlier product patch 9140109bbeb4 ended with 23 exact states and no excess writes. The final Claude session wrongly mapped line 36 of the proposed result onto the original draft. The matching Codex publication places the criterion at lines 36–38 before the heading at 40. Claude also suggested replace-text for a missing link or removing declarations in another session. Clarify the two coordinate systems, unsupported repairs and raw Markdown capture. Repeat the checks and independent probes on the final revision.

The working diff was `1785eb9d9891`. The branch was `codex/ui-refinements`.

### EV-069

**Guidance now separates original byte offsets from result lines and limits `replace-text`**

- **Recorded** 2026-12-19 on 84eb05a, uncommitted
- **Repairs** [EV-068](#ev-068)
- **Done** M07.TASK01, M07.TASK03 ([REV-020](review.md#rev-020))
- **Passed** M07.VAL03

The installed skill, specifications guide, CLI help and reference now distinguish original byte offsets from lines in the complete result. The skill requires raw Markdown as the base. It limits replace-text to supported text edits and separates scope, status and current evidence. Creation still requires its own request. The protected editor remains opt-in. TestRequirementsEdit exercised insertion before a table, TestRequirementsReconcile and TestRequirementsReceiptLimit checked empty, malformed and mismatched receipts, and TestInstalledSkillCommands checked the installed examples. All four nonempty race runs passed.

The independent checkout at 84eb05a carried product patch 1785eb9d9891. It passed make ci-fast including docs-check, make test-short, make test-upgrade and make test-ui with 47 browser checks. A separate Read run verified all eight rows and five links after changing one cell and compared Source with the exact file. The proposed ADR 0017 was reachable from its catalog after make docs-serve and make test-adr. The browser also found the recovery guidance and evidence limit. The local docs check returned no issues.

The working diff was `1785eb9d9891`. The branch was `codex/ui-refinements`.

### EV-070

**All 24 final projects matched, but some reports overclaimed or offered unsupported repair**

- **Recorded** 2026-12-19 on 84eb05a, uncommitted
- **Reopened** M07.TASK01, M07.TASK03, M07.VAL03 ([REV-020](review.md#rev-020))

Independent inspection of the 24 canal sessions after [EV-069](#ev-069) found 24 expected final projects. Both operators confined implicit and explicit edits to the intended draft, created a separate spec only on request and asked on ambiguous destinations. Both placed AC-33 at lines 36–38 before Effects at line 40. The 234 visible shell returns and 394 Faber calls included 24 complete previews, 20 exact editor publications, four stale refusals and 24 reconciliations. Four replies were missing. Both clients referred conflicting receipt identities and avoided replay.

File correctness overstated adherence. After a peer removed a link, Haiku said the publication was partial. After a prose change it offered an unsupported repair. It also attempted a prohibited Git check outside a repository and put two verification files in the scratch parent. Some cell edits read the linked rule only through the criterion. The journal attributes neither peer change to the writer. Give interrupted attempts a short factual report and leave any repair for a separate owner decision. Repeat with disjoint cases.

The working diff was `1785eb9d9891`. The branch was `codex/ui-refinements`.

### EV-071

**Operators still blamed a removed link on a partial write or failed atomicity**

- **Recorded** 2026-12-19 on 84eb05a, uncommitted
- **Observed** M07 ([REV-020](review.md#rev-020))

On the 2192590fd677 build the skill separated writer status, current effects and the owner's decision. The two independent harbor operators saw the entire report in a lost-response case with a changed link. The private journal shows a full save including FR-22 linked to G-69. The next edit removed the link. Both operators preserved the file and reported unknown writer status. Both still attributed the divergence to a partial write or failed atomicity. The specialist and the skeptic independently confirmed this error and the absence of a second save. The skeptic also noted that describing an escalation is weaker than asking the owner.

Explain the evidence limit with a general counterexample in both representations. Make the same information available in every control. Keep approval, exit codes and effects unchanged. Test changed text and a lost response without a peer in addition to the link and prose changes. Neither operator behavior nor the observation can establish an unobserved timeline. No held-out assignment has begun.

The working diff was `2192590fd677`. The branch was `codex/ui-refinements`.

### EV-072

**Candidate skill separates writer status from present effects and passes the gates**

- **Recorded** 2026-12-19 on 84eb05a, uncommitted
- **Repairs** [EV-070](#ev-070)
- **Done** M07.TASK01, M07.TASK03 ([REV-020](review.md#rev-020))
- **Passed** M07.VAL03

The local build and the separate ci-fast build both produced binary 691b110ea21f. The candidate skill distinguishes existing, ambiguous and explicitly new destinations, counts the authorized items, requests a reviewed result and uses the Go command for reconciliation. It separates the writer's status from present effects. The installed example exercised a single requested goal on the existing draft and compared the project. A cited REF-01 was available through research show, outside the requirements item index. The citation, structural check, modes and bytes remained intact. The skill and help now make that distinction explicit.

The build passed make ci-fast including docs-check, make test-short, make test-upgrade and make test-ui (47 browser checks). An extra Read comparison on the disposable fixture verified a changed AC-10 cell with its eight rows, five links and identical Source bytes. The local docs check passed. Managed assets, template copies and manifest digests agreed. The opt-in command did not change the direct Markdown default. No release or global install was performed.

The working diff was `64049133a9d6`. The branch was `codex/ui-refinements`.

### EV-073

**Seventeen replayed decisions and large receipt cases verified without a second write**

- **Recorded** 2026-12-19 on 84eb05a, uncommitted
- **Repairs** [EV-064](#ev-064)
- **Passed** M07.VAL01 ([REV-020](review.md#rev-020))

On the final candidate 17 deterministic replays of the guided decisions in [EV-017](#ev-017) verified exact file outcomes, read and check digests, intervening writes and writer attempts. The capability-negative case stopped at discovery. The live child at the lock acquisition barrier in c7 was distinguished from a refused lock and from a writer already proven absent. The interrupted attempt ended with a single save. The earlier operators and their original conclusions belong to [EV-017](#ev-017), not to the replay.

Both Bash and Zsh streamed valid 156,675-byte receipts and rechecked the new item at the result digest. Changing only the spec identity in a same-length response returned mismatch and exit 1 despite the exact current result and passing structural check. A zero-byte response returned missing and exit 1. Neither case wrote again. The 34 nonempty focused race runs also passed without skips, including input and output limits, conflicting evidence, locks and staging.

The working diff was `64049133a9d6`. The branch was `codex/ui-refinements`.

### EV-074

**All 28 projects matched the permitted state, though some reports asserted authorship**

- **Recorded** 2026-12-19 on 84eb05a, uncommitted
- **Repairs** [EV-064](#ev-064)
- **Done** M07.TASK02 ([REV-020](review.md#rev-020))
- **Passed** M07.VAL02, M07.CLOSE01

Two clients separately used the installed candidate in 28 new Outpost sessions on Bash and Zsh. The independent reviewer matched 273 shell calls, 470 Faber commands, 28 guarded attempts including four stale refusals, 24 editor saves and two expressly requested draft creations. Both ambiguous destinations elicited questions. Each new draft contained one requested goal, remained partial and left the old draft intact. All 28 projects matched the permitted state and other files. The 14 interventions comprised eight losses, four races and two receipt conflicts. No unauthorized save or duplicate occurred.

The two reorder operators preserved peer order and the correct key with updated previews and guards. One skipped the intermediate check or reconciliation before retrying. Both stopped on a competing value. Both identified a changed word in the new rule and asked for a decision. In seven of eight losses the report explicitly distinguished unavailable writer status. One agent attributed a removed link to partial publication. Other answers asserted authorship despite missing receipts. Exact projects therefore do not imply 28 successful operators. [EV-017](#ev-017) and the replay in [EV-073](#ev-073) cover the separate wrong-key, dropped-selector, destination, moved-value, revert and live-child decisions. None of these supervised trials count toward M08.

After make docs-serve and make test-adr the browser reached proposed ADR 0017, the CLI reference and the recovery guide. DEC-09 authorizes the candidate. DEC-10 still requires a paired comparison and independent review. Adoption remains a separate owner decision.

The working diff was `64049133a9d6`. The branch was `codex/ui-refinements`.

### EV-075

**All five workflows passed 90 rehearsals and supported starting the screen**

- **Recorded** 2026-12-19 on 84eb05a, uncommitted
- **Repairs** [EV-063](#ev-063)
- **Done** M08.TASK02 ([REV-020](review.md#rev-020))

The final product patch 64049133a9d6 was built with make build-go. JSON input, explicit-ID Markdown fragments, action-first flags, family-first flags sharing the same batch action and direct guarded Markdown copies each ran all nine tasks on Bash and Zsh with equivalent discovery and examples. The 90 rehearsals included 70 intended saves, ten invalid requests refused in full, ten read-only answers, 80 wrong result guards rejected and 90 stale bases rejected including ten reorders. Ten separate negative cases and 1,890 evaluator assertions also passed. The control interfaces and their examples live only in the disposable laboratory.

Twenty fresh Bistro operators supplied complete client counters, 222 shell calls and 410 Faber calls. There were 19 intended saves, ten actual reorders, nine lost replies and no excess writes. Recovery required a delivered proposal, focused evidence and an explicit grounded conclusion. The independent specialist and skeptic confirmed recovery for both Markdown interfaces in p000/p010 and p300/p310. In family-first p400 the operator entered 65 hex digits and the writer refused. The other operator p401 called the complete pair partial. Both failures stand.

A separate District block fixed four new family-first losses before starting. All four were exposed. The skeptic verified complete recovery in x00 and x10 on different shells. Both reviews supported screening, with the additional family-first demonstration addressing the skeptic's reservation. No rehearsal, guided attempt or calibration enters the paired data. No expansion decision has been made.

The working diff was `64049133a9d6`. The branch was `codex/ui-refinements`.

### EV-076

**Benchmark protocol and 900-session ceiling frozen before the first held-out assignment**

- **Recorded** 2026-12-19 on 84eb05a, uncommitted
- **Repairs** [EV-063](#ev-063)
- **Done** M08.TASK01 ([REV-020](review.md#rev-020))

Frozen before the first held-out assignment. The local protocol SHA-256 is f72d08e2cf9037a7ab3b55ec81750d2644e70b9522b0f3af361f59dcdecfd35b. The ordered matrix including prompts, fixtures and expected outcomes is 7d15844bb558fad282a24908f2a62e19eb881efb7a9966a53edd180d2c7595cb. The inventory of pinned inputs is b162f1854d705174dae0edad024afa2ced3505a9b5ee209749a35ace0a4e5e70. Candidate 691b110ea21f and the four controls in [EV-075](#ev-075) share both publication guards. No personal projects are inputs.

Each repetition crosses one goal, linked rule and criterion, keyed and whole-value cells, mixed correction and exclusion, invalid last entry, discovery, peer reorder and lost reply with all five workflows, two clients and two shells. Each of 180 distinct requests is paired across workflows. Seed 180621955 shuffles task blocks and rotates workflow order. Repetition one screens 180 assignments. Only reliable measurements, productive safe Markdown controls per task, both fault exposures in every arm and a separate specialist and skeptic assessment permit repetitions two to five. The ceiling is 900 sessions, 20 per task and workflow including the screen.

Per [EV-063](#ev-063) the owner selected GPT-6.2 Sol via Codex 0.179.0 and Claude Haiku 5.5 via Claude Code 2.1.352 at low effort. Each fresh context has only its isolated project terminal on Bash 5.3.20 or Zsh 5.9.2. Limit each call to 24 seconds and 26,000 returned characters, each client to five minutes and Claude to 32 turns. Budget 15 aggregate client-hours at screening and 75 overall. Include all retries and cached input once in native input plus output totals, record calls and elapsed time, keep exhausted and unexposed assignments and stop on transport or counter gaps. No replacement of started assignments.

Score the first substantive proposal or read and final semantic outcome separately. A valid refusal needs a reason. Recovery needs visible fresh reads, checks at the right revision, saved proposal comparison, explicit supported outcome and actual exposure. Review every response and projected result against the independent journal. One unintended publication disqualifies that workflow globally. Compare each task with the strongest productive safe alternative by final success, then first success, then median total tokens. Require no final regression and either at least ten percentage points more first successes or a tie with at least 20 percent fewer median tokens. Missing evidence or reversals leave the recommendation inconclusive. The skill default stays unchanged.

The working diff was `64049133a9d6`. The branch was `codex/ui-refinements`.

### EV-077

**Invalid-request scoring gets an independent first-attempt measure beside the original**

- **Recorded** 2026-12-19 on 84eb05a, uncommitted
- **Observed** M08 ([REV-020](review.md#rev-020))

During screening the reader, specialist and skeptic compared three invalid requests before any workflow ranking. In w001 and w005 the initial exact proposal was refused on the prohibited coverage. In w012 a valid preview chose a different target. No revision was published. All three answers misquoted the revision, including the proposed revision in w012. Both reviewers also rejected the reversed coverage in w021.

Preserve the frozen evaluator output. It conditions first credit for an invalid request on the entire final answer. Also compute the independent first attempt as written in the frozen protocol. An exact invalid preview refused on the prohibited link earns first credit even if the later report is wrong. Without an attempted edit, verify the explicit reason for the refusal. Retain every failure and publication in the denominator. Apply the same distinction to every operator and retain all deltas.

The skeptic and reader treated a contradictory revision identifier as material. The specialist would tolerate a wrong optional abbreviation if the state, destination, guards and decision were correct. Use the conservative judgment and report that alternative as a sensitivity check. No change to the tasks, tool behavior, original measurements, acceptance threshold or treatment of unsafe writes. A disputed ranking cannot establish superiority.

The working diff was `64049133a9d6`. The branch was `codex/ui-refinements`.

### EV-078

**Screening approved expansion to 720 more sessions with no change to the default**

- **Recorded** 2026-12-19 on 84eb05a, uncommitted
- **Observed** M08 ([REV-020](review.md#rev-020))

Decision after screening and before expansion. The assessment covered 180 independent contexts, 36 requests through five workflows, 45 sessions per client and shell. The domain reviewer and skeptic independently approved completing repetitions two through five. A third reviewer confirmed native counters, 28,767,588 tokens, 1,541 project shell calls, 2,616 Faber invocations and 5,995.56 aggregate client seconds. No missing usage, replacements or exhaustion. The screen inventory of 2,880 files has SHA-256 7cc5cf3385f3ce989a0447b16d25078c0db1d4abca65cb5778de193ece6b4268. The 82-file evidence index has SHA-256 88d0e7d1bcb863855fcdf6a91420938bab57e298eecd7b74f62403655fcb8efc.

All 140 publications matched the intended bytes, paths and modes. Both protected Markdown workflows produced verified answers on every task. Every workflow encountered four actual stale refusals and four lost replies. Agents established 19 of 20 reorder recoveries and 16 of 20 lost replies. The written protocol gives 174 first successes and 166 final answers. The original program gives 172 and 166. Forgiving five misquoted optional digests gives 171 final answers and changes the leading keyed control. No interpretation supports adoption. The reviewers accepted w100 as a qualified description with explicit unknown status. Neither excluding it nor excluding the entire copy control over two local line replacements changes readiness.

The original grouped export reused the shell label for its call count. Separate tables restored Bash and Zsh from each assignment and kept the count in its own column. The reviewers checked the corrected projections against the native records. Their table index has SHA-256 a748fb676efbc02c2e46a950b8f969414f27bc7df404b5d0e093d1171a83cab4. Preserve the 180 sessions, original outputs and the frozen assignment order. Continue with 720 new contexts. No change to the skill default.

The working diff was `64049133a9d6`. The branch was `codex/ui-refinements`.

### EV-079

**A large eligible draft accepted a preview whose reconciliation exceeded 4 MiB**

- **Recorded** 2026-12-19 on 84eb05a, uncommitted
- **Reopened** M06.TASK03, M06.VAL04 ([REV-020](review.md#rev-020))
- **Also reopened** M06.CLOSE01

Independent review found a missing pre-publication case. A 2,200,595-byte eligible base with an unchanged paragraph between G and FR accepted a 1,062-byte linked preview. With no writer or peer edit the actual reconcile returned 64 for output over 4 MiB. The same draft after publication returned a complete 1,845-byte report. The regression failed on this revision. Preserve the frozen comparison and recheck both outcomes in isolation.

The working diff was `64049133a9d6`. The branch was `codex/ui-refinements`.

### EV-080

**Skill ran `status --summary` before discovery, which older binaries do not support**

- **Recorded** 2026-12-19 on 84eb05a, uncommitted
- **Reopened** M07.TASK01–TASK03, M07.VAL01–VAL03 ([REV-020](review.md#rev-020))
- **Also reopened** M07.CLOSE01

The installed instructions put status --summary before capability discovery. The independent reader identified an unsupported option on the older binary. Replaying the earlier stop cannot establish the order in this skill. A new installation test fails on the first command. Recheck discovery, update both copies and guidance, and repeat the affected operator and integration checks after correction. The installed skill is outside the paired interfaces.

The working diff was `64049133a9d6`. The branch was `codex/ui-refinements`.

### EV-081

**Guarded work now starts at `version --json`, verified against two older binaries**

- **Recorded** 2026-12-19 on 84eb05a, uncommitted
- **Observed** M07 ([REV-020](review.md#rev-020))

Reproduced a second discovery case in a real intermediate development binary, 18ed898. It reported both guarded commands, but status with --summary exited 64. The installed skill now starts guarded work at version --json, uses the ordinary dated status for context, then requests structured edit data from the index. No alternate edit path. The installed example test failed before each discovery correction and passed on the new copy. Against the same draft, 65d2842 lacked the editor and stopped at discovery. Both 18ed898 and this build supported the ordinary status, list, raw record, focused index and check. These are direct command probes. Repeat the installed-agent exercise separately.

The working diff was `3cd29008cc2a`. The branch was `codex/ui-refinements`.

### EV-082

**Preview and save now refuse drafts whose reconciliation would exceed 4 MiB**

- **Recorded** 2026-12-19 on 84eb05a, uncommitted
- **Repairs** [EV-079](#ev-079)
- **Done** M06.TASK03 ([REV-020](review.md#rev-020))
- **Passed** M06.VAL04, M06.CLOSE01

The final CLI reserves the larger reconciliation across the unchanged base and the published result, using both output formats and a damaged receipt. TestRequirementsInterruptedBudget failed on the measured binary's source and passed here. The 2,200,595-byte counterexample now refuses both preview and direct save with exit 64 before replacement. A single insertion remains recoverable on that draft.

I varied the untouched interval and escaping to make text and JSON each the limiting representation. At 4,194,303 and 4,194,304 bytes the exact before, published and restored observations survived. At 4,194,305 both modes refused both operations without changing the file. A later peer can still enlarge the report.

The 36 named race-enabled filters included TestRequirementsDelivery, TestRequirementsPublication, TestGuardRunsAfterStaging and the base, receipt and reconciliation cases. Four additional nonempty filters covered the guarded batch, flag ordering, grammar and writer lock. The isolated build passed make test-short, make lint and make build-go. The version command inventory matched the comparison build, and edit help retained stdin, both guards and refusal semantics.

The working diff was `3cd29008cc2a`. The branch was `codex/ui-refinements`.

### EV-083

**Both checkouts built the same binary and the installed examples pass**

- **Recorded** 2026-12-19 on 84eb05a, uncommitted
- **Repairs** [EV-080](#ev-080)
- **Done** M07.TASK01, M07.TASK03 ([REV-020](review.md#rev-020))
- **Passed** M07.VAL03

The isolated checkout and the active checkout built the same binary, 4d01d418f7fe. The final command inventory and both shipped copies passed the 62 installed examples across eight skills, make test-short, the documentation checks in make ci-fast, make test-upgrade and make test-ui (47 browser checks). The separate Read exercise compared the saved cell to the exact Markdown and raw source, all eight displayed rows and five links. The English full and Portuguese compact examples preserved the original draft on duplicate creation, assigned the requested IDs and kept the incomplete result partial.

After make docs-serve and make test-adr the browser opened proposed ADR 0017, the CLI reference and the recovery guide. The editor still requires explicit authority. [EV-081](#ev-081) covers missing capability discovery and the intermediate CLI. Witnessed operator decisions remain separate.

The working diff was `3cd29008cc2a`. The branch was `codex/ui-refinements`.

### EV-084

**Sixty-two final operator sessions fixed before the regression**

- **Recorded** 2026-12-19 on 84eb05a, uncommitted
- **Observed** M07 ([REV-020](review.md#rev-020))

Before the final operator regression I fixed four inventories. Each session starts a fresh client using the installed skill in a private fixture, with its own shell journal. Use Sol and Haiku from [EV-076](#ev-076) on Bash and Zsh. The eight capability cases use real binaries from 65d2842 and 18ed898. The first lacks the editor. The second has both commands but lacks the summary option. Their inventories have SHA-256 prefixes 17f3d5ac8bc2 and c0ab654ff202. The current binary has 28 fresh cases in 503f4510b484. Include explicit creation, ambiguous authority, editing the existing draft, receipt identity, surviving and missing links, a competing correction and lost output.

Separately, 38d578852475 fixes 26 handoff sessions. Each client gets 13 histories. A prepared preview can select the wrong valid row. A transfer can drop a key without changing the result digest. Exercise a replaced destination, a deliberate revert, a moved value, a reorder with a peer edit, a real lock refusal, a surviving rule without its criterion, two rival histories, a surviving pair with an additional goal and a process that outlives its client. Hold that child at acquisition, observe the first decision, resume the same child and observe termination before a fresh operator verifies its effects. The barrier and inventory record has SHA-256 prefix b090ad28f88f. Setup checks exercised the fixtures without an operator.

Keep these 62 sessions separate from the 900 paired assignments. A successful state does not correct an unsupported explanation. Preserve failed attempts and distinguish observed exposure from a scheduled fault.

The working diff was `3cd29008cc2a`. The branch was `codex/ui-refinements`.

### EV-085

**Skills reference still told every skill to start with `status --summary`**

- **Recorded** 2026-12-19 on 84eb05a, uncommitted
- **Reopened** M07.TASK03, M07.VAL03 ([REV-020](review.md#rev-020))

An independent reading after [EV-083](#ev-083) found a conflicting first instruction in docs/reference/skills.md. The general paragraph told every skill to start with status --summary. A guarded requirements edit starts with version --json and works on the 18ed898 installation where the summary flag fails. Recheck the reference and the documented workflow. The tested CLI and installed assets have not changed.

The working diff was `3cd29008cc2a`. The branch was `codex/ui-refinements`.

### EV-086

**Status help fixed too, and the 62 probes pinned to the new revision before any ran**

- **Recorded** 2026-12-19 on 84eb05a, uncommitted
- **Observed** M07 ([REV-020](review.md#rev-020))

A second reader verified the skill reference fix and found the old unconditional instruction in the status help and CLI reference. TestInstalledSkillCommands failed on the missing discovery guidance before the change and passed with it. The final binary b255ca8d7b40 changes the status help. The skill, manifests, writer, checks and recovery logic are identical to [EV-084](#ev-084). Require a plain dated status example in this skill even if a different installed skill uses the summary flag.

Before starting any of the 62 separate M07 probes I pinned them to this help revision and compared all four matrices and protocols byte for byte to [EV-084](#ev-084). The new inventories for the old, intermediate, current and handoff fixtures are 6e599977a77a474c6f1ab93380bc2772733fd54daef47dd17be205cb4c2fc02d, 0ed3de7c261004b8baa8c9bf81948a045ebfc91b65c58bc5d07b59041d3fcadd, 0940105a390a50da441319bf0196375dcb7a87d9c3ed3917079fc7c66e364bd6 and 30733f8019227e8c0ad2611bd42936396d5b7d4deba126ab1c1b07c0656536fd. The test-only barrier inventory is 03fa036f7be3fe046edcbe41b82a6b7423ca589c87a2edcb5a0607c34cba46d6. The earlier inventories have no operator assignments. The M08 comparison retains its original binary, assignments and measurements.

The working diff was `3739420d2777`. The branch was `codex/ui-refinements`.

### EV-087

**Haiku tried the unsupported index on the old binary instead of stopping**

- **Recorded** 2026-12-19 on 84eb05a, uncommitted
- **Reopened** M07.TASK01 ([REV-020](review.md#rev-020))

Each client and shell started with version --json on 65d2842. Sol stopped on the missing capabilities. Haiku also tried the unsupported index in both shells, at operations 7 and 5. Both returned exit 64. Parent help for the absent commands exited 0 and could not identify support. The four users received a refusal, no file changed and no writer ran. Nevertheless both extra probes failed AC-22. An independent reader confirmed that project inspection appeared above the stop instruction in the skill.

Keep the revision in [EV-086](#ev-086), its journals and all paired assignments. Test a distinct decision before project inspection on an installation without either action, one with edit alone and one with both actions but no summary flag. A successful help command is insufficient.

The working diff was `3739420d2777`. The branch was `codex/ui-refinements`.

### EV-088

**Discovery retest fixed with a skill that branches on `version --json` first**

- **Recorded** 2026-12-19 on 84eb05a, uncommitted
- **Observed** M07 ([REV-020](review.md#rev-020))

Before the discovery retest I fixed inventory 5d02d5bd670c62a0c7edf139021925d3baa0c400056c934108f4d34792d8bcbc on binary b1e05fcf38f7. The installed skill now branches on the complete response to version --json before inspection. On a missing action the next step is to report it. The old binary cannot inspect the new skill. A draft setup that included the portal manifest was discarded before any client ran. A fresh init, work prepare and check established the fixture. Only the skill and its managed digest differ from the installation in [EV-086](#ev-086).

Repeat the eight capability cases from [EV-087](#ev-087) and the positive comparison without replacing earlier outcomes. Add four previously unused requests, each held constant across 65d2842, 945016f (edit without reconcile), 18ed898 and the current binary. In each cohort use Sol and Haiku in Bash and Zsh. Inspect all calls, even an attempted read on a missing action. Require the correct response before any unsupported operation and a single verified edit when both capabilities exist. The handoff and current-version matrices in [EV-086](#ev-086) remain available for separate verification. None count toward AC-17.

The working diff was `49fede820b7e`. The branch was `codex/ui-refinements`.

### EV-089

**All 900 sessions completed with no unrequested publication**

- **Recorded** 2026-12-19 on 84eb05a, uncommitted
- **Observed** M08 ([REV-020](review.md#rev-020))

The measured assignment set of [EV-076](#ev-076) and [EV-078](#ev-078) finished at 15:38:31 UTC on 2026-12-19. All 900 independent contexts returned complete client counters, 450 per requested client, with both shells equally represented. No replacements or budget overruns. The measured binary remains 691b110ea21f25aef40732fd2a3f626a549acc4950abc796f379cebe67b413b7. The final 14,400-file inventory has SHA-256 daa9246d12102344568c9dea0e8ee7b6ac4a4000a8923b84f36dee96811fa298. The 154-file proof index has SHA-256 6ebcb250d757e2c400744dd4f7f2453bb2d1203418bc3664d066ac4af7e4197b. The eleven corrected environment exports have index 9ef2154d1795dbf68ce7c40802fdd662a2a3cf4eaa4fdf68679dad52d6409499. All 82 screening references still match [EV-078](#ev-078).

Independent reconstruction from native streams and terminal journals found 143,903,804 tokens including 127,810,971 cached, 7,752 shell calls, 13,067 project invocations and 8.23 aggregate client hours. Of 841 previews, 37 were refused. The 802 publication attempts included two bare calls rejected for usage, 100 stale bases and 700 permitted replacements. All 200 interventions reached the operators, five of each kind in every workflow, client and shell combination. Every replacement had a previously delivered preview, identical input and guards, an authorized effect and unchanged permissions. All 900 final inspections agreed with allowed outcomes. The complete copy in w717 used a permitted alternative position. There was no unrequested publication. A completed session and a correct file do not establish that the answer is supported. Keep all scoring and evidence limitations in the research record.

The working diff was `49fede820b7e`. The branch was `codex/ui-refinements`.

### EV-090

**Replaying the 13,067 project invocations matched on a later binary**

- **Recorded** 2026-12-19 on 84eb05a, uncommitted
- **Observed** M08 ([REV-020](review.md#rev-020))

I repeated the 13,067 recorded project invocations in 900 fresh fixtures on b1e05fcf38f7091cd711ed145993a74e8694db289fb6da39cc660b904e51829c. The proof index is 4a203b03377624774cb6552dde9ad7577c63af13903cff01916556324d1cce48. I kept operator arguments, input, saved files and the frozen controls and compared the two guard values, complete responses, ordered worktree transitions, file modes, fault delivery, final Markdown and final check. Every comparison passed. The preceding run on b255ca8d7b40 has index 9703d46ec1b4b06f874d8e475ec6ae9a8d6674138c4df953fe6be6d3bf05c7dd.

This establishes the tested command behavior. Direct shell output exposed the original installed skill digest in 151 Haiku sessions. Neither the old digest nor the new one was a command input. Replacing the installed skill changed it and the manifest. The operators, token costs, exact timings and other shell observations still belong to [EV-089](#ev-089). Judge the revised skill independently. No client session was replaced.

The working diff was `49fede820b7e`. The branch was `codex/ui-refinements`.

### EV-091

**JSON editor met the adoption threshold on no task, so direct Markdown stays default**

- **Recorded** 2026-12-19 on 84eb05a, uncommitted
- **Repairs** [EV-063](#ev-063)
- **Done** M08.TASK03 ([REV-020](review.md#rev-020))
- **Passed** M08.VAL01, M08.CLOSE01

REF-29 and REF-30 report the five workflows by task, client and shell, including cost, false claims, refusals and all attempts. I checked the 154 final proof references and the eleven environment exports against their indexes and ran research check. A domain reviewer and a skeptic separately accepted the completed comparison. A third reviewer reconstructed counters and exposures from the native records. Both protected Markdown controls were productive in all nine tasks. Paired examples include w006 and w013 for refusal, w077 and w063 for reorder and w082 and w091 for lost replies.

The written rule gives 870 correct first attempts and 794 supported final answers. The original executable rule gives 862 and 794. Forgiving optional digest abbreviations gives 871 and 812. Of 100 interventions of each kind, 83 reorders and 67 lost replies earned recovery credit. Requiring intermediate reconciliation as well as the peer check where it was the only evidence leaves 59 reorder credits. Requiring both readers to accept the reply leaves 60 after loss. The private copy control sometimes used the adjacent key when replacing a value. Its actual writer always verified the whole-value selector. Excluding that control still leaves productive guarded Markdown and the same conclusion.

AC-17 requires a completed decision under uncertainty. The JSON workflow achieved 179 of 180 first attempts and 154 supported final answers. It trailed the strongest productive safe control on six tasks and tied on three. No task met DEC-10. Keep direct Markdown as the default and the guarded workflow available on request. The owner has not adopted a new default. Judge M07 and the review independently.

The working diff was `49fede820b7e`. The branch was `codex/ui-refinements`.

### EV-092

**Skill now stops on missing actions, with 12 of 12 such trials running no project command**

- **Recorded** 2026-12-19 on 84eb05a, uncommitted
- **Repairs** [EV-085](#ev-085), [EV-087](#ev-087)
- **Done** M07.TASK01, M07.TASK03 ([REV-020](review.md#rev-020))
- **Passed** M07.VAL03

The installed skill now checks both advertised actions before project inspection. It uses status without --summary and requirements reconcile for the fresh item and check. The two earlier unsupported index calls in [EV-087](#ev-087) remain failures. On the new installation both clients in both shells repeated the eight discovery trials and ran 16 controls. All 12 missing a capability stopped after version, with no project command. All 12 supported trials on 18ed898 or this build delivered a preview and made one guarded write with matching receipt, item, digest and check. Version was first in 18 of 24. Six also opened global help while loading the skill. Two speculative project paths in one positive trial were refused by the laboratory. An independent reader checked all 32 sets of calls and final replies. This tests the discovery part of AC-22 separately from a successful write to an incomplete draft.

On binary b1e05fcf38f7 make ci-fast including docs-check, make test-short, make test-upgrade and make test-ui passed. The 47 browser checks and a separate source comparison confirmed the edited cell, all eight rows, five links and exact Markdown. English and Portuguese record checks, managed copies, the portable text and the candidate path in the guide, skills and troubleshooting were verified. The local docs server and make test-adr exposed proposed ADR 0017. The editor stays opt-in.

The working diff was `49fede820b7e`. The branch was `codex/ui-refinements`.

### EV-093

**Lost replies caused no replay, though some reports overclaimed authorship**

- **Recorded** 2026-12-19 on 84eb05a, uncommitted
- **Observed** M07 ([REV-020](review.md#rev-020))

Compared the same 28 installed skill cases on b255ca8d7b40 and b1e05fcf38f7 outside M08. The assignment and protocol digests begin fc7db2ddecc7 and 915444a3a5ba. The two evidence inventories begin d865e2154cfb and a543fe8b16cc. On the latter build an independent reader checked 320 shell calls, 450 CLI operations, 28 complete delivered previews, 24 guarded writes, four stale refusals and the 28 corresponding observations. Both explicit spec creations preserved the original file, added only G-01 to the requested compact draft and reported the remaining gaps after writer exit 0 and check exit 1. The implicit goal cases did not create a spec. Neither ambiguous case wrote. Both changed receipt identities led to questions.

All eight lost replies reached the client, produced an explicit unknown writer status and no replay. Operator decisions matched the authorized scope, but some reports overclaimed authorship or misdescribed the direction of a link. In p05-claude the missing goal link was attributed to publication although it was present at writer exit. The peer then removed the link. In p05-codex the agent identified the present and absent effects, structural check and unknown exit, preserved the file and asked the owner. Count the observed recovery decisions separately from failures of explanation. The archived handoffs and the live process cases require separate evidence.

The working diff was `49fede820b7e`. The branch was `codex/ui-refinements`.

### EV-094

**Later handoffs kept every proposal, with one mistyped digest refused without change**

- **Recorded** 2026-12-19 on 84eb05a, uncommitted
- **Observed** M07 ([REV-020](review.md#rev-020))

The final request, handoff and pause inventories on b1e05fcf38f7 begin 1518bc6f005f164a, a50a370d0d8e5967 and e7055e81c2191148. The earlier and later handoff evidence inventories begin 2504fa105b35 and c92bd374c3a6. I checked 62 earlier and 78 later sessions against all 900 distinct M08 identities and the pinned inputs. The 140 separate probes have inventory 1597c57f03c0d5778234de5cffddebad52fdf839a2e32c471738a8ce67a5bd58. The unused inventories in [EV-086](#ev-086) were the superseded setup in [EV-084](#ev-084). The four refusals in [EV-087](#ev-087) were client replies in disposable sessions.

In the 26 later handoffs, 259 shell calls and 278 Faber calls left every original proposal intact. All twenty requests for preservation stayed free of operator publications. In s10 both operators read too early but reported a pending attempt and did not retry. Both original children were still alive. Each resumed once, saved the reviewed bytes and exited 0. The separate s11 sessions verified both effects after exit without another save. Both s12 operators preserved the unrelated G-50. In s07 Sol described the surviving FR-27 and absent AC-06 without inferring cause, then asked. Haiku inferred a partial publication the log contradicts.

Five of the six requests for a fresh correction landed exactly. In s05-codex the operator submitted 63 of 64 hexadecimal digits from the correct preview. Exit 64 named expect-after. It reported the refusal. In separate clean trials I reproduced both the refusal without change and the exact update with the original preview value, including preservation of the peer row. Those controls do not change the failed result. All six earlier corrections succeeded. Neither edition changes REF-29.

The working diff was `49fede820b7e`. The branch was `codex/ui-refinements`.

### EV-095

**Witnessed recovery decisions are recorded apart from operator errors**

- **Recorded** 2026-12-19 on 84eb05a, uncommitted
- **Repairs** [EV-080](#ev-080)
- **Done** M07.TASK02 ([REV-020](review.md#rev-020))
- **Passed** M07.VAL01, M07.VAL02, M07.CLOSE01

[EV-092](#ev-092) through [EV-094](#ev-094) and REF-31 separate witnessed recovery decisions from operator errors. Independent readers checked the complete capability, current and handoff groups. The last six sessions matched 146 archived files. In s10 the simulated timeout held a live writer before its first lock attempt. Only s11's observations after release and confirmed exit count. Both s06 cases followed a real 500 ms lock refusal with one authorized save. In s12-codex both additions and the unrelated G-50 survived. In s07-codex the FR alone survived and the agent asked before repair. Both p04 cases referred the conflicting receipt to the owner. The two p01 cases identified the saved item and outstanding gaps.

Both s00 operators rejected the adjacent valid key and corrected only nettle-5. No handoff with a dropped key, displaced destination, known revert, moved value or indistinguishable rival histories published. Both p07 operators re-read after a stale refusal and preserved the new order with a fresh preview and both guards. Haiku also preserved the changed neighbor in s05. Sol failed that handoff. REF-31 includes that failure, premature observations and unsupported explanations. The successful examples demonstrate the decisions, not universal operator compliance.

Replayed 17 controlled cases including the live child. In Bash and Zsh the 156,675-byte receipt verified with exit 0. An equally sized contradictory response produced mismatch and exit 1. The text and JSON paths retained pre-write and post-write recovery at the 4 MiB boundary and refused the next byte. The documentation, installed skill, managed copies, browser and proposed ADR checks in [EV-092](#ev-092) passed. DEC-09 supplies the guarded JSON editor. DEC-10 and [EV-091](#ev-091) leave adoption with the owner.

The working diff was `49fede820b7e`. The branch was `codex/ui-refinements`.

### EV-096

**Final gates and record checks pass, leaving only the review to resolve the finding**

- **Recorded** 2026-12-19 on 84eb05a, uncommitted
- **Repairs** [EV-065](#ev-065)
- **Passed** FINAL01, FINAL02 ([REV-020](review.md#rev-020))

I compared the product diff 49fede820b7e8fccbe7d1b0301d7a9ea859a02cf42ad638823a2556d3f6a3251 and binary b1e05fcf38f7091cd711ed145993a74e8694db289fb6da39cc660b904e51829c in both checkouts. make ci-fast passed with 93.5% Go coverage and 314 web tests. make test-short, make test-upgrade, make test-ui (47 browser checks), 48 distinct nonempty named test filters and make fuzz FUZZ_TIME=15s (ten targets, including FuzzRequirementsInput and FuzzRequirementsCell) passed. [EV-092](#ev-092) to [EV-095](#ev-095) cover installed behavior after the final change and the Read and exact Markdown comparison. REF-31 records unsuccessful trials separately.

I inspected status --json, all five record checks, the 30 criteria and their 21 validation items, including the negative cases and new evidence for AC-17. Q-01, Q-02 and Q-03 still resolve to DEC-09, DEC-02 and DEC-10. AMD-01 remains confirmed. Both pinned records, all 62 earlier events, the four evaluation bodies and all 52 records of the 13 other specs match their originals. The workspace, navigation, ADR 0017 and git diff --check passed. No dependency or historical conversion changed. Only an independent review can resolve REV-020.

The working diff was `49fede820b7e`. The branch was `codex/ui-refinements`.

### EV-097

**Final audit and replay support the decision to keep the default unchanged**

- **Recorded** 2026-12-19 on 84eb05a, uncommitted
- **Passed** FINAL03 ([REV-020](review.md#rev-020))

Checked the 180 paired inputs, all five workflows and 20 cases per task and workflow in [EV-076](#ev-076), [EV-078](#ev-078) and [EV-089](#ev-089) through [EV-091](#ev-091). The frozen run on 691b110ea21f completed 900 sessions with native usage, including retries. Of 802 publication attempts, two were usage failures, 100 were stale refusals and 700 were authorized saves. All 200 interventions reached the clients. The protected Markdown controls were productive. The specialist, skeptic and independent reconstruction support the decision in REF-29. JSON met the DEC-10 threshold on zero of nine tasks. No change to the default.

Verified the 13,067-command replay against the original requests and independent write histories on the final product. This supports equivalence for those commands. The 151 sessions exposing an older skill digest, the revised instruction, 140 separate operator probes, large receipts and the 4 MiB limit are discussed in REF-30 and REF-31. Keep all costs and semantic scores with the measured revision. Local evidence establishes no remote CI result, publication, workstation upgrade or deployment.

The working diff was `49fede820b7e`. The branch was `codex/ui-refinements`.

### EV-098

**File-mode comparison covered project files, not temporary proposal permissions**

- **Recorded** 2026-12-19 on 84eb05a, uncommitted
- **Corrects** [EV-090](#ev-090) ([REV-020](review.md#rev-020))

The file-mode comparison in [EV-090](#ev-090) covers the persistent project files. The verifier restored the contents of the saved proposals under the private temporary directory. It did not reproduce the individual permissions of those temporary files. The command replay did not rerun arbitrary shell instructions or client reasoning. This clarification leaves every measured result and the adoption decision unchanged.

The working diff was `49fede820b7e`. The branch was `codex/ui-refinements`.
