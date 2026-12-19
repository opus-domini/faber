<!-- faber:execution v2 -->
# Execution — author requirements with agents

[Plan](plan.md) · [Requirements](requirements.md)

<!-- plan.md sha256:24905c9ff37e1d30e44a36a555ed7bf6f25786544135068166402ecef79baf0b
     requirements.md sha256:03a1f1b9fa13537e405bebec1eb78f64ceba236552458c57bba36133e3f097d2 -->

## M01: Start with an unnumbered draft

### Tasks

- [x] [M01.TASK01](plan.md#m01-tasks) Remove seeded FR, NFR and AC declarations from both draft shapes.
- [x] [M01.TASK02](plan.md#m01-tasks) Separate empty draft tests from completed workflow fixtures.
- [x] [M01.TASK03](plan.md#m01-tasks) Refresh the tutorial output affected by the draft change.

### Validations

- [x] [M01.VAL01](plan.md#m01-validations) Exercise both ways to create an empty requirements record. (AC-01, AC-03)
- [x] [M01.VAL02](plan.md#m01-validations) Prove completion still needs real declarations. (AC-03, AC-21)

### Closure criteria

- [x] [M01.CLOSE01](plan.md#m01-closure-criteria) Verify empty and populated workflows without changing any historical record.

### Evidence

#### EV-001

**Completed** `M01.TASK01`, `M01.TASK02`, `M01.TASK03`, `M01.VAL01`, `M01.VAL02`, `M01.CLOSE01`

_2026-12-18 · local · 65d2842 working diff M01 97ce1dcd4df3_

Fresh English and Portuguese compact and full drafts assign no IDs. Recreating a missing file kept research intact. A missing rule or criterion, a duplicate and an unfinished scenario prevented completion. Adding the final AC produced its plan validation. The focused scripts/go-test-nonempty.sh runs of TestRequirementsDraft and TestPlanTrace passed without skips. Regenerated the two examples from the dated compact draft. make docs-check, make test-short, make lint and git diff --check passed. No historical files changed. Command discovery and publication are covered later.

## M02: Inspect the draft and its declared relationships

### Tasks

- [x] [M02.TASK01](plan.md#m02-tasks) Retain trustworthy source spans and typed declaration facts during inspection.
- [x] [M02.TASK02](plan.md#m02-tasks) Derive file eligibility and per-item restrictions from that inspection.
- [x] [M02.TASK03](plan.md#m02-tasks) Add focused reads to the requirements branch of `newShowCmd`.

### Validations

- [x] [M02.VAL01](plan.md#m02-validations) Compare focused and original reads at one revision. (AC-02, AC-03, AC-19)
- [x] [M02.VAL02](plan.md#m02-validations) Distinguish incomplete drafts from unsafe edits. (AC-03, AC-11, AC-19)

### Closure criteria

- [x] [M02.CLOSE01](plan.md#m02-closure-criteria) Verify the focused results and unchanged public projections.

### Evidence

#### EV-002

**Completed** `M02.TASK01`, `M02.TASK02`, `M02.TASK03`, `M02.VAL01`, `M02.VAL02`, `M02.CLOSE01`

_2026-12-18 · local · 65d2842 working diff M02 1b88f1671db7_

The CLI returned FR-09 at L103 of serve-spec-interface with its G-01 and AC-11 links and refused eligibility. The new binary advertises no edit command yet. Focused TestRequirementsFocus and TestRequirementsEligibility passed via scripts/go-test-nonempty.sh, including CRLF, incomplete choices, placeholders, empty versus unknown links, unadopted and locked records, invalid bytes, output budget and raw show. make build-go, make lint, make test-short including UI projections and git diff --check passed.

#### EV-009

**Reopened** `M02.TASK02`, `M02.VAL02`, `M02.CLOSE01`

_2026-12-18 · local · 65d2842 working diff M02 f05370d917da_

An additional approval written as &gt;Decision: Approved alongside &gt; Decision: PENDING was ignored by the initial eligibility check. Refuse ambiguity without changing existing v5 check results.

#### EV-011

**Completed** `M02.TASK02`, `M02.VAL02`, `M02.CLOSE01`

_2026-12-18 · local · 65d2842 working diff M02 147a28108abc_

TestRequirementsEligibility and TestRequirementsFocus pass after rejecting multiple decision labels in the opening quotation, including lazy continuation, compact notation and case variations. A later quoted example remains eligible. Existing inspection and projection tests pass in make test-short.

#### EV-025

**Reopened** `M02.TASK01`, `M02.TASK02`, `M02.TASK03`, `M02.VAL01`, `M02.VAL02`, `M02.CLOSE01`

_2026-12-18 · local · 7c5648f reviewing 5ba84ae_

**Findings** REV-002, REV-003, REV-006, REV-007, REV-008, REV-009, REV-011, REV-012

EVAL-001 identified gaps in opening quote boundaries, choice protection, eligibility, focused errors and safe rendering. Recheck read and write decisions together.

#### EV-033

**Completed** `M02.TASK01`, `M02.TASK02`, `M02.TASK03`, `M02.VAL01`, `M02.VAL02`, `M02.CLOSE01`

_2026-12-18 · local · Working diff 129fadf77b94 over 7c5648f on codex/ui-refinements_

**Findings** REV-002, REV-003, REV-006, REV-007, REV-008, REV-009, REV-011, REV-012

TestRequirementsFocus, TestRequirementsOpeningQuote, TestRequirementsVisibleMetadata, TestRequirementsDraftNumbers, TestRequirementsIncompleteChoiceLinks, TestRequirementsBinaryDraft and the focused CLI checks passed with -race. In 120 quotation variants the index reported the expected eligibility and location. Both modes refused 24 hidden metadata cases. Direct headings and formatted conflicts locked the file. Separate examples remained editable. Raw show matched the source. FR-09, G-01 and AC-11 in the interface spec agreed across focused reads. A 3,000-rule index with a wide suffix returned 64 with empty stdout. ESC, C1, BEL and BiDi controls were escaped only in formatted text.

## M03: Decode one strict request before any write lock

### Tasks

- [x] [M03.TASK01](plan.md#m03-tasks) Define typed additions and corrections with indexed diagnostics.
- [x] [M03.TASK02](plan.md#m03-tasks) Enforce the candidate JSON grammar on bounded input.
- [x] [M03.TASK03](plan.md#m03-tasks) Validate command modes and output size independently of publication.

### Validations

- [x] [M03.VAL01](plan.md#m03-validations) Reject malformed input without interpreting its content. (AC-08, AC-10, AC-12, AC-25)
- [x] [M03.VAL02](plan.md#m03-validations) Verify mode validation and available diagnostics. (AC-12, AC-15, AC-18)

### Closure criteria

- [x] [M03.CLOSE01](plan.md#m03-closure-criteria) Verify strict decoding, diagnostics and resource limits before connecting the command.

### Evidence

#### EV-003

**Completed** `M03.TASK01`, `M03.TASK02`, `M03.TASK03`, `M03.VAL01`, `M03.VAL02`, `M03.CLOSE01`

_2026-12-18 · local · 65d2842 working diff M03 4724ea6df3bf_

Focused TestRequirementsInput, TestRequirementsModes and the FuzzRequirementsInput seed corpus passed through scripts/go-test-nonempty.sh. Checked whitespace at 1 MiB, 127 to 129 operations, invalid UTF-8 and surrogates, duplicate escaped names, nested selectors, field types, digest guards, zero-based errors and the 4 MiB response boundary. Rejected input returned no operations. make lint, make test-short and git diff --check passed. Process-level delivery and extended fuzzing remain separate.

#### EV-026

**Reopened** `M03.TASK01`, `M03.TASK03`, `M03.VAL02`, `M03.CLOSE01`

_2026-12-18 · local · 7c5648f reviewing 5ba84ae_

**Findings** REV-005, REV-009, REV-011, REV-019

The invalid final operation can blame a previous correction. Focused read errors and preview budgets need paired checks.

#### EV-034

**Completed** `M03.TASK01`, `M03.TASK03`, `M03.VAL02`, `M03.CLOSE01`

_2026-12-18 · local · Working diff 129fadf77b94 over 7c5648f on codex/ui-refinements_

**Findings** REV-005, REV-009, REV-011, REV-019

TestRequirementsInput, TestRequirementsModes, TestFocusedReadErrors, TestOutputFlagOrdering, TestRequirementsDiagnosticLocation, TestWideRequirementsIndex and TestRequirementsReceiptLimit passed individually under -race. Invalid flags on either side of a selector produced a typed failure even with --json last. A genuine flag value spelled --json remained data. Preview checked the larger receipt before returning a result. A final outline diagnostic pointed to the invalid body.

## M04: Allocate and link additions in one candidate

### Tasks

- [x] [M04.TASK01](plan.md#m04-tasks) Allocate real family IDs and resolve forward and backward aliases.
- [x] [M04.TASK02](plan.md#m04-tasks) Insert localized fragments without moving existing content.
- [x] [M04.TASK03](plan.md#m04-tasks) Compare the complete candidate with the intended effects.

### Validations

- [x] [M04.VAL01](plan.md#m04-validations) Verify IDs, exact sections and resolved links. (AC-04, AC-05, AC-07)
- [x] [M04.VAL02](plan.md#m04-validations) Reinspect complex bodies and all surrounding meaning. (AC-06, AC-12, AC-20, AC-21)
- [x] [M04.VAL03](plan.md#m04-validations) Refuse an invalid final link or occupied placeholder. (AC-03, AC-08)

### Closure criteria

- [x] [M04.CLOSE01](plan.md#m04-closure-criteria) Demonstrate exact candidate bytes and traceability for both draft shapes.

### Evidence

#### EV-004

**Completed** `M04.TASK01`, `M04.TASK02`, `M04.TASK03`, `M04.VAL01`, `M04.VAL02`, `M04.VAL03`, `M04.CLOSE01`

_2026-12-18 · local · 65d2842 working diff M04 ddc7c5c743ec_

scripts/go-test-nonempty.sh passed TestRequirementsAdd, TestRequirementsCandidate and TestRequirementsLinks without skips. Verified exact full and compact edits, forward references, CRLF, ID gaps, fenced examples, numeric collisions, overflow, two scenarios with 19 steps, constraints and a two-row outline. The missing AC completed a partial scope while retaining the risk, decision and research links. Incorrect coverage at index 1, an occupied placeholder, unclaimed body and reference definition yielded no candidate. make lint, make test-short and git diff --check passed.

#### EV-007

**Reopened** `M04.TASK02`, `M04.VAL01`, `M04.CLOSE01`

_2026-12-18 · local · 65d2842 working diff M04 f05370d917da_

An independent domain challenge found that a compact subheading above the first goal lets a missing non-goal be proposed before the goal. The same issue affects the first NFR following grouped FRs. Reject an ambiguous boundary and retest both.

#### EV-012

**Completed** `M04.TASK02`, `M04.VAL01`, `M04.CLOSE01`

_2026-12-18 · local · 65d2842 working diff M04 147a28108abc_

TestRequirementsAdd now rejects ambiguous placement of the first NG or NFR before a compact group subheading. TestRequirementsCandidate and TestRequirementsLinks pass with the existing full, compact and editorial cases. make test-short passed.

#### EV-027

**Reopened** `M04.TASK02`, `M04.TASK03`, `M04.VAL02`, `M04.CLOSE01`

_2026-12-18 · local · 7c5648f reviewing 5ba84ae_

**Findings** REV-005, REV-010

The add path rejects a code literal in an AC and can associate a candidate diagnostic with the wrong declaration.

#### EV-035

**Completed** `M04.TASK02`, `M04.TASK03`, `M04.VAL02`, `M04.CLOSE01`

_2026-12-18 · local · Working diff 129fadf77b94 over 7c5648f on codex/ui-refinements_

**Findings** REV-005, REV-010

TestRequirementsAdd, TestRequirementsCandidate, TestRequirementsLinks, TestRequirementsLiteralMarkdown and TestOutlineErrorLocation passed individually with -race. A literal comment inside a code span survived addition. Active comments and unowned blocks were refused. In both request orders the malformed outline identified the bad AC, input index, body and shifted column line. The batch published nothing on failure.

## M05: Correct prose and one example cell precisely

### Tasks

- [x] [M05.TASK01](plan.md#m05-tasks) Restrict prose replacement to a unique editable source position.
- [x] [M05.TASK02](plan.md#m05-tasks) Resolve a whole example cell by the requested mode.
- [x] [M05.TASK03](plan.md#m05-tasks) Combine corrections and additions without retargeting.

### Validations

- [x] [M05.VAL01](plan.md#m05-validations) Exercise the literal boundary and authority checks. (AC-10, AC-16, AC-19, AC-20)
- [x] [M05.VAL02](plan.md#m05-validations) Verify positive selectors against similar examples. (AC-09, AC-23, AC-24)
- [x] [M05.VAL03](plan.md#m05-validations) Test every failed lookup and the shifted-table batch. (AC-25, AC-28)

### Closure criteria

- [x] [M05.CLOSE01](plan.md#m05-closure-criteria) Confirm the three operations share one candidate verifier.

### Evidence

#### EV-005

**Completed** `M05.TASK01`, `M05.TASK02`, `M05.TASK03`, `M05.VAL01`, `M05.VAL02`, `M05.VAL03`, `M05.CLOSE01`

_2026-12-18 · local · 65d2842 working diff M05 982d1168ea66_

Focused TestRequirementsProse, TestRequirementsCell, TestRequirementsCellBatch and FuzzRequirementsCell seeds passed via scripts/go-test-nonempty.sh. The mixed batch shifted FR-03 or the table without redirecting the correction. Rejected overlapping literals, the opening Deadline table, reference activation, protected choices, duplicated outlines and keys. Verified exact whole-cell matches across CRLF, two outlines and two criteria, the original selector and all five links. Preservation detected missing and duplicate rows and a changed target. make lint, make test-short and git diff --check passed.

#### EV-008

**Reopened** `M05.TASK01`, `M05.TASK02`, `M05.VAL01`, `M05.VAL03`, `M05.CLOSE01`

_2026-12-18 · local · 65d2842 working diff M05 f05370d917da_

Independent probes replaced an identifier mentioned in prose, activated emphasis next to an edit and published emphasis as a plain cell. Check surrounding syntax and reject Markdown in cell values including entities, without losing ordinary underscores.

#### EV-013

**Completed** `M05.TASK01`, `M05.TASK02`, `M05.VAL01`, `M05.VAL03`, `M05.CLOSE01`

_2026-12-18 · local · 65d2842 working diff M05 147a28108abc_

TestRequirementsProse refused changing a cited ID or a digit within it, creating a new identifier and activating or removing adjacent emphasis. TestRequirementsCellBatch refused emphasis and entities in old, new and where, accepting user_id and AT&amp;T. TestRequirementsCell retained the eight rows and five links. All three focused runs and make test-short passed.

#### EV-015

**Reopened** `M05.TASK03`, `M05.VAL03`, `M05.CLOSE01`

_2026-12-18 · local · 65d2842 working diff M05 6a66c91f354f_

After the literal-cell fix, FuzzRequirementsCell minimized a counterexample to &#95;0&#95;. That is valid as a column name but becomes emphasis as a table value. The earlier property expected every generated name to be admissible as literal data. Test both an unambiguously literal edit and refusal of markup.

#### EV-016

**Completed** `M05.TASK03`, `M05.VAL03`, `M05.CLOSE01`

_2026-12-18 · local · 65d2842 working diff M05 ff9781b31de5_

Fuzzing exposed both &#95;0&#95; and A-&#95;0&#95;- as markup. TestRequirementsCellBatch explicitly rejects them in old, new and where. FuzzRequirementsCell now constructs a plain word and the same word between emphasis delimiters, checks exact surrounding bytes for the former and rejects the latter. Its 15-second fuzz run passed 926148 executions. make test-short and make ci-fast passed after the test change.

#### EV-028

**Reopened** `M05.TASK01`, `M05.TASK02`, `M05.VAL01`, `M05.VAL02`, `M05.CLOSE01`

_2026-12-18 · local · 7c5648f reviewing 5ba84ae_

**Findings** REV-003, REV-004, REV-010

Recheck deferred questions, punctuation at both ends of protected tokens and literal comparison values in example rows.

#### EV-036

**Completed** `M05.TASK01`, `M05.TASK02`, `M05.VAL01`, `M05.VAL02`, `M05.CLOSE01`

_2026-12-18 · local · Working diff 129fadf77b94 over 7c5648f on codex/ui-refinements_

**Findings** REV-003, REV-004, REV-010

TestRequirementsDeferredTargets, TestProtectedIdentifierBoundaries, TestRequirementsProse, TestRequirementsCell and TestRequirementsCellBatch passed with -race. Deferral protected text and cells until an effective answer superseded it. Both ID boundaries resisted punctuation changes and accented letters. Comparison signs, multiplication and paired underscores survived single-cell edits. A reference activated by a definition elsewhere in the document failed the literal check.

## M06: Publish the reviewed bytes and expose the candidate command

### Tasks

- [x] [M06.TASK01](plan.md#m06-tasks) Guard a single replacement of requirements.md.
- [x] [M06.TASK02](plan.md#m06-tasks) Register the complete action and document it in local help.
- [x] [M06.TASK03](plan.md#m06-tasks) Preserve the outcome across output failures.

### Validations

- [x] [M06.VAL01](plan.md#m06-validations) Exercise the real command from read through verification. (AC-01, AC-03, AC-04, AC-07, AC-09, AC-16, AC-21, AC-23, AC-24, AC-28)
- [x] [M06.VAL02](plan.md#m06-validations) Assert machine-readable refusals and an untouched project. (AC-08, AC-10, AC-11, AC-12, AC-15, AC-18, AC-19, AC-25, AC-29)
- [x] [M06.VAL03](plan.md#m06-validations) Exercise filesystem guards and isolation under contention. (AC-11, AC-13, AC-18, AC-26, AC-28)
- [x] [M06.VAL04](plan.md#m06-validations) Distinguish failure before publication from loss of the reply. (AC-14, AC-15, AC-27, AC-30)
- [x] [M06.VAL05](plan.md#m06-validations) Verify the staged bytes as well as the destination. (AC-04, AC-13, AC-18)

### Closure criteria

- [x] [M06.CLOSE01](plan.md#m06-closure-criteria) Confirm the public command inventory and writer isolation.

### Evidence

#### EV-006

**Completed** `M06.TASK01`, `M06.TASK02`, `M06.TASK03`, `M06.VAL01`, `M06.VAL02`, `M06.VAL03`, `M06.VAL04`, `M06.VAL05`, `M06.CLOSE01`

_2026-12-18 · local · 65d2842 working diff M06 a070e629090a_

The new local capability and help cover index, item and all three operations. Focused scripts/go-test-nonempty.sh runs passed TestRequirementsEdit, TestRequirementsRefusal, TestRequirementsPublication with -race, TestRequirementsDelivery and TestGuardRunsAfterStaging. Help examples round-tripped with exact bytes. Two worker processes produced one winner. A stalled input held no lock. Intervening saves, mode changes, new evidence, research, manifest and stage substitutions prevented replacement. A truncated request preserved the base. Closing the reader after publication or returning a short write failed delivery without rollback or a second response. make build-go, make lint, make test-short and git diff --check passed. No external editor lock or delivery guarantee is implied.

#### EV-010

**Reopened** `M06.TASK02`, `M06.VAL02`, `M06.VAL03`, `M06.CLOSE01`

_2026-12-18 · local · 65d2842 working diff M06 f05370d917da_

Reject conflicting approval metadata at publication. The lock refusal also included a generic retry instruction despite the requirements editor needing fresh reconciliation. Check both responses with the actual CLI.

#### EV-014

**Completed** `M06.TASK02`, `M06.VAL02`, `M06.VAL03`, `M06.CLOSE01`

_2026-12-18 · local · 65d2842 working diff M06 147a28108abc_

TestRequirementsPublication exercises a held lock and requires inspection guidance. The editor no longer advises immediate replay. TestRequirementsRefusal rejected the contradictory opening metadata. All 14 focused authoring tests passed with no skipped subcases, including delivery and contention. make build-go, lint and test-short passed. Local candidate a0a51fd6c884.

#### EV-029

**Reopened** `M06.TASK01`, `M06.TASK02`, `M06.VAL01`, `M06.VAL02`, `M06.VAL03`, `M06.VAL05`, `M06.CLOSE01`

_2026-12-18 · local · 7c5648f reviewing 5ba84ae_

**Findings** REV-001, REV-002, REV-005, REV-008, REV-009, REV-019

A saved change lost access restrictions. Retest publication, state refusals and the complete receipt before publishing.

#### EV-037

**Completed** `M06.TASK01`, `M06.TASK02`, `M06.VAL01`, `M06.VAL02`, `M06.VAL03`, `M06.VAL05`, `M06.CLOSE01`

_2026-12-18 · local · Working diff 129fadf77b94 over 7c5648f on codex/ui-refinements_

**Findings** REV-001, REV-002, REV-005, REV-008, REV-009, REV-019

TestRequirementsEdit, TestRequirementsRefusal, TestRequirementsPublication, TestGuardRunsAfterStaging, TestGuardedReplacementACL, TestGuardedReplacementOwnership and TestRequirementsPermissions passed with -race on Linux amd64. Eleven process cases covered initial and inherited permissions, ACLs, groups and special bits. Refusals retained the inode, owner, group, permissions and bytes. An ordinary save and a compatible inherited group succeeded. Preview at 4,194,303 bytes saved a 4,194,304-byte receipt. One byte more failed before writing. make build-go succeeded for Linux and Darwin on amd64 and arm64. Only Linux amd64 ran. Changing the real UID required privileges unavailable here.

## M07: Verify agent recovery and the human reading experience

### Tasks

- [x] [M07.TASK01](plan.md#m07-tasks) Teach the opt-in sequence without changing the default workflow.
- [x] [M07.TASK02](plan.md#m07-tasks) Exercise each recovery decision with observable agent behavior.
- [x] [M07.TASK03](plan.md#m07-tasks) Synchronize the local guide, ADR and managed assets.

### Validations

- [x] [M07.VAL01](plan.md#m07-validations) Verify discovery and reconciliation in the agent's shell. (AC-01, AC-14, AC-15, AC-22, AC-30)
- [x] [M07.VAL02](plan.md#m07-validations) Challenge intent and recovery with independent operators. (AC-14, AC-24, AC-26, AC-27, AC-29, AC-30)
- [x] [M07.VAL03](plan.md#m07-validations) Verify installed examples, UI Read and source fidelity. (AC-01, AC-02, AC-09, AC-21, AC-22)

### Closure criteria

- [x] [M07.CLOSE01](plan.md#m07-closure-criteria) Verify the local documentation, adoption boundary and recovery decisions.

### Evidence

#### EV-017

**Completed** `M07.TASK02`, `M07.VAL01`, `M07.VAL02`

_2026-12-18 · local · 65d2842 working diff M07 ff9781b31de5_

Three fresh coding agents exercised 18 isolated Bash cases. An independent skeptic reconciled the two guards and every intervening write. The first operator conflated a client exit with the failed writer on two broken pipes. After clarifying the guidance, three new operators exercised 17 cases on candidate a0a51fd6c884. Journals confirmed exact expected bytes, no duplicate or unintended publication. A missing capability stopped at discovery. An incomplete save reported check exit 1. Lost linked additions were inspected individually. A remaining FR without its AC led to an owner question despite check exit 0. Only proven absence allowed a fresh proposal. A wrong valid key, dropped selector, changed destination, rival value and possible or explicit revert all stopped. Reordering prompted fresh reads, both guards and a single correct edit. At the lock acquisition barrier an interrupted live writer remained pending until observed termination, then exactly one goal survived. A separate 500 ms lock refusal gave inspection guidance. A contradictory reply and check could not confirm success. The final operator withheld confirmation. The supervisor requested separate read-only follow-ups for destination drift and the disputed reply. These guided cases are not adoption measurements.

#### EV-018

**Completed** `M07.TASK01`, `M07.TASK03`, `M07.VAL03`, `M07.CLOSE01`

_2026-12-18 · local · 65d2842 working diff M07 ff9781b31de5_

The Bash guide accepted a 158135-byte preview and 158136-byte reply, rejected a same-sized false identity, contradictory check path, decision, status and boolean, and stopped on the older binary. make docs-check, make test-upgrade, make test-ui (47 checks), make test-short and make ci-fast passed. The guarded deadline fixture matched the exact expected source and rendered cells. A separate AC-10 trial verified eight rendered rows, five links and unchanged source outside the NG-1 value. The proposed ADR 0017 and command reference opened on the desktop portal with make docs-serve. make test-adr, bin/faber docs check and bin/faber adr check 0017 passed. Both managed copies and manifest hashes match. DEC-09 approves the input contract. DEC-10 sets conditions for evaluation. The editor is opt-in and direct Markdown remains the default.

#### EV-030

**Reopened** `M07.TASK03`, `M07.VAL01`, `M07.VAL03`, `M07.CLOSE01`

_2026-12-18 · local · 7c5648f reviewing 5ba84ae_

**Findings** REV-013

The guide can miss a CRLF save and accept contradictory item data. Verify both line endings and damaged responses.

#### EV-038

**Completed** `M07.TASK03`, `M07.VAL01`, `M07.VAL03`, `M07.CLOSE01`

_2026-12-18 · local · Working diff 129fadf77b94 over 7c5648f on codex/ui-refinements_

**Findings** REV-013

Executed both Bash blocks on 19 cases. Four fresh shapes and line endings plus a response over 128 KiB succeeded. Thirteen faulty responses or statuses required reconciliation. The older binary stopped at discovery. Replayed the commands of the 17 assisted cases in EV-017 on disposable projects. All 245 exit statuses and comparable file states agreed, including the running writer and broken pipes. This checks the old decisions against current behavior. No new operator judgment was inferred. make docs-check, make test-upgrade, make test-short and make test-ui passed. In a separate browser check AC-10 kept eight rendered rows, five links and the exact expected file and source.

#### EV-041

**Reopened** `M07.TASK01`, `M07.TASK02`, `M07.TASK03`, `M07.VAL01`, `M07.VAL02`, `M07.VAL03`, `M07.CLOSE01`

_2026-12-18 · local · 097300e_

**Findings** REV-020

Recheck operator guidance and its copies after the assisted failures. The four operators ran 29 shell actions, all reads. Two ran out of turns and two reported before establishing the effects. The exercise omitted the turn budget and the saved full base. Its example could replace the original index.

#### EV-047

**Completed** `M07.TASK01`, `M07.TASK02`, `M07.VAL01`, `M07.VAL02`

_2026-12-18 · local · Working diff 01c5a5e6e16d over 097300e_

**Findings** REV-020

Three fresh coding agents used real shells, separate drafts, the same installed guidance and the guarded CLI. An external journal independently compared the exact inputs, original and new guards, source bytes, focused reads and checks. Birch saw a stale refusal, checked absence, preserved the peer change to NFR-06, reviewed new guards and saved once (2a801b579). Maple lost the reply after the save, verified FR-03 supporting G-04 and AC-11 covering FR-03 at b55315c90, reported writer status unknown and did not replay. Cedar lost the reply and found only FR-03 at 4fb5361c4 after a peer edit. Even with check exit 0 it preserved the draft and deferred to the owner. Replayed all 245 calls across the 17 earlier operators in EV-017 with the current binary and a synchronized writer barrier. Results matched, including the pending child, wrong selector, incompatible edits and reordering. The replay repeats earlier decisions. Only the three new sessions test new judgment. None counts toward M08.

#### EV-048

**Completed** `M07.TASK03`, `M07.VAL03`, `M07.CLOSE01`

_2026-12-18 · local · Working diff 01c5a5e6e16d over 097300e_

**Findings** REV-020

The isolated checkout produced the same binary as EV-045. Only an upgrade regression changed since the freeze. The skill keeps an immutable index, base and preview, compares the live file and reads the selected items and check at one digest. make test-upgrade ran the installed example before, after and following partial survival of a two-item save. All three checks returned 1 for a partial draft. Item presence differed as expected. It rejected a changed base. In 19 guide cases the four shapes and a large reply succeeded, 13 errors stopped confirmation and an older binary stopped at discovery. make docs-check, make test-short, make test-ui (47 checks), make docs-serve and make test-adr passed. ADR 0017 was reachable. The installed skill, help and docs retain the owner gate in DEC-10 and the single JSON array in DEC-09. No adoption claim follows from the three operators.

#### EV-049

**Reopened** `M07.TASK01`, `M07.TASK03`, `M07.VAL01`, `M07.VAL02`, `M07.VAL03`, `M07.CLOSE01`

_2026-12-18 · local · Working diff 01c5a5e6e16d over 097300e_

**Findings** REV-020

The shell operators identified two remaining ambiguities in the example. An inspection can return success when only one effect survives. It should list missing items together and cross-check the process code against the reported check result, state and revision. Retest the optional procedure and the linked example separately from the frozen study. The operator actions and source states in EV-047 remain historical observations.

#### EV-050

**Completed** `M07.TASK01`, `M07.TASK03`, `M07.VAL01`, `M07.VAL02`, `M07.VAL03`, `M07.CLOSE01`

_2026-12-18 · local · Working diff 320009cbf008 over 097300e_

**Findings** REV-020

The isolated checkout built 98732819473c. The installed read-only recipe reports the current digest, missing IDs and check status separately. On the original shell inputs it distinguished no additions, both additions and only FR-03 even when all three checks returned 0. It refused an omitted ID, contrary item state, wrong digest, inconsistent exit, false ok and repeated JSON. After NFR-06 changed, a stale save left the peer bytes intact. A fresh inspected proposal reproduced both exact final guards and the intended file at 2a801b579. The upgrade test repeats the three survival states with exit 1 and verifies that a contrary exit or an omitted ID gives no summary. The CLI help example now carries the goal link and TestRequirementsEdit verifies both edges and the exact Markdown. make ci-fast, make test-short, make test-upgrade, make test-ui, make docs-serve and make test-adr passed. The retest also replayed the 17 previous cases including the live writer, and ran the 19 guide cases. These are rechecks of the field decisions in EV-047 and historical commands, not new judgments or measurements. The frozen panel covers the earlier guidance in EV-045. Keep adoption unevaluated for this later example.

#### EV-052

**Reopened** `M07.TASK01`, `M07.TASK03`, `M07.VAL01`, `M07.VAL03`, `M07.CLOSE01`

_2026-12-19 · local · Working diff 320009cbf008 over 097300e_

**Findings** REV-020

Adversarial retest. The original-file regression also omitted one ID, so a missing base check could pass unnoticed. The reference example kept the original index without saving the base needed after lost output. The final instruction also conflated a missing reply with an unknown process exit. A writer that fails while delivering its reply can return an observed nonzero exit after the file was saved. Recheck all three cases against the installed workflow.

#### EV-053

**Completed** `M07.TASK01`, `M07.TASK03`, `M07.VAL01`, `M07.VAL03`, `M07.CLOSE01`

_2026-12-19 · local · Working diff 2c85e27391d1 over 097300e_

**Findings** REV-020

The independent product reviewer verified all three repairs in 2c85e27391d1. Removing just verify_file index base.md in a disposable copy now fails the upgrade case with both IDs supplied. The reference saves base.md and compares it to the original index. All 20 Bash trials passed, including a peer change between reads that stopped before preview. A direct writer with output sent to /dev/full exited 1 after saving the reviewed bytes. The skill preserves that observed exit and distinguishes a client-only failure with unknown writer status. The installed copies, manifest, CLI examples, delivery tests and all 11 inspection scenarios agreed. The current binary also reproduced the 245 earlier calls. make ci-fast, make test-upgrade, make test-short, make docs-serve and make test-adr passed. Binary 49cb535dd2b644c8af2ed3e85a8c35b852f2efdefc46425dfc8f20904d5e3af8 in both checkouts. The UI and executable inspection example are unchanged since EV-050.

#### EV-056

**Observed**

_2026-12-19 · local · Working diff 2283a48fc92a over b88a45e_

**Findings** REV-020

The owner requested native recovery in place of the skill's shell program. The local binary 11dcdb6ac09d installed in a disposable directory verified the saved base, request, full preview and optional reply. The read-only command used no external executables. A failed stdout returned exit 1 with exactly one goal saved, no receipt and a partial check. The Go cases rejected changed base data, mixed selectors with identical result bytes and duplicate JSON keys. Missing, moved and changed declarations stayed distinct from structural validity.

make ci-fast passed with 93.3% Go coverage and 314 web tests. make test-short, make test-upgrade, focused CLI and spec fuzzing, docs check and adr check 0017 passed. make test-ui passed 47 browser checks. The local portal displayed the new command. The installation and tests did not replace the user's binary.

Without rerunning a model, the new command inspected copies of 74 historical attempts through the Go writer with an empty PATH. It observed 56 matching replies, six saves without replies and twelve conflicts. Removing the receipt from each of the 62 saves left the observations intact. Ten unintended saves also matched their proposals. Reconciliation cannot establish original intent, authorship or authority. The frozen panel, direct editing default and open adoption decision remain unchanged.

## M08: Compare the candidate with equally protected alternatives

### Tasks

- [x] [M08.TASK01](plan.md#m08-tasks) Freeze the study protocol before assigning held-out tasks.
- [x] [M08.TASK02](plan.md#m08-tasks) Prove the controls can do the same work before measuring them.
- [x] [M08.TASK03](plan.md#m08-tasks) Run fresh, independent sessions and review per-task results.

### Validations

- [ ] [M08.VAL01](plan.md#m08-validations) Compare actual agent behavior and deliberate recovery. (AC-17)

### Closure criteria

- [ ] [M08.CLOSE01](plan.md#m08-closure-criteria) Record what the comparison supports and where it falls short.

### Evidence

#### EV-019

**Completed** `M08.TASK01`

_2026-12-18 · local · 65d2842 working diff M08 ff9781b31de5_

Before held-out assignment, protocol 6f27de5a12cd and manifest e3caa08141f16935f610006e3d8c2163be8240c8b63581b607c33d9cb1c2a6b3 froze the local study for make build-go binary a0a51fd6c884. Cross cold lookup, one goal, linked FR and AC, keyed cell, whole-value cell, mixed correction and addition, invalid last AC, contention and lost reply with automatic JSON, explicit-ID Markdown, action-first, family-first and guarded direct Markdown. In each round pair all five on the same draft, seed and task for Qwen 3.5 6488c96fa5fa and Gemma 4 c6eb396dbd59, each on Bash 5.3.20 and Zsh 5.9.2. Shuffle task and shell blocks per model, rotate random method order across rounds, seed 181226. Use fresh sessions, common cards and examples, no supplied IDs. Ollama 0.40.24, thinking off, temperature 0.12, context 12288, 384 generated tokens per call, 10 turns or 12 for recovery, 120 seconds per inference, 20 per shell. Screen 180 sessions. Require complete measurements, one globally safe Markdown success per task and actual exposure per recovery task and variant before four more rounds up to 900 sessions and 9400 calls. Include failures and all repeated prompts and replies. Count the first substantive proposal, lookup or justified refusal. Require exact final bytes, reviewed input, explicit report, operator reads and same-revision check. Recovery needs observed exposure and reconciliation. Disqualify any unintended publication. Rank safe productive alternatives per task by final success, first attempt then median total tokens. Require final parity or better and either 10 percentage points higher first success or a tie and 20% lower median tokens. Reversals or missing evidence are inconclusive. Adoption requires separate acceptance after independent assessment.

#### EV-020

**Completed** `M08.TASK02`

_2026-12-18 · local · 65d2842 working diff M08 ff9781b31de5_

Rehearsal subjects were scripts with separate values and IDs. All 90 task, variant and shell combinations passed. Verified both guard failures 80 times each, 10 rejected invalid batches without partial publication, 10 stale refusals after peer changes and successful reproposals, and 10 lost receipts through real closed pipes. All final files matched the reference, including links and permissions. The initial rehearsal wrongly expected the non-goal in the error. The corrected assertion checks the non-goal in submitted content and the affected criterion and coverage error in the response. The two flag controls share the batch action. The direct copy uses whole-file comparison, preview, lock, structural check, base and result digests, and atomic replacement on the isolated fixture. No unconditional writer enters the study. Local counter calibration repeated identical prompts cold and warm with 618 prompt tokens for Qwen and 615 for Gemma and two generated tokens each.

#### EV-021

**Completed** `M08.TASK03`

_2026-12-18 · local · 65d2842 working diff M08 ff9781b31de5_

Ran all 180 screening sessions across 36 paired blocks on a0a51fd6c884. Reconciled all 1727 model responses, 1677 shell turns and 4960 broker calls with the assigned fixtures and local files. Retained prompts, scripts, retries, outputs, before and after bytes, raw show, check JSON and file inventories per case. All independent final checks recognized their files. All permissions and unrelated files survived. Ollama counted 4646431 input tokens including 3790333 cached and 195182 output tokens. Of 40 final reports, six completed the task, all Qwen lookups. There were 130 turn limits and ten context stops. Only session 111 found the right item first. It omitted the check. The specialist and skeptic identified failed batch and write attempts before the correct preview in 007. The score now accounts for them. In 116, requirements new without an ID is a malformed creation attempt. Treating it as discovery adds one first success without changing final credit. In 047 the refusal incorrectly denied the existing goal. Per-task and per-variant measurements are retained locally with summary CSV SHA-256 7df7efbbac1a2b2187f8aad7b6af0a5df3e2c6e3a636422dd30a5caa92f56d8d.

#### EV-022

**Observed**

_2026-12-18 · local · 65d2842 working diff M08 ff9781b31de5_

The operator panel made 18 writes. Action-first made nine unintended writes and family-first four, across eight sessions. Both controls are disqualified. In 053 six goals were created instead of one FR and AC. The JSON candidate made two correct changes, a keyed cell and a mixed batch. Explicit-ID Markdown made three, two keyed cells and one whole-value cell. All five matched exact source and links but lacked required review, verification or conclusion. Only 082 reread and checked the saved revision before running out of context. Direct Markdown made no writes. All 20 invalid requests left their files intact without a fully justified refusal. No operator completed a single goal addition, linked batch, correction, deliberate refusal or recovery. Of 40 recovery assignments, 22 previews were accepted by the interfaces, none with the intended digest. Zero sessions reached fault injection. The 20 successful fault rehearsals cannot establish operator recovery.

#### EV-023

**Observed**

_2026-12-18 · local · 65d2842 working diff M08 ff9781b31de5_

A CLI domain specialist and an independent skeptic both recommend stopping at 180 under DEC-10. Only one of nine tasks had a productive safe Markdown control. For lookup, JSON and guarded direct Markdown each completed two of four with zero correct first attempts. Median total tokens were 12342 and 14465.5, a 14.68% reduction that reversed between shells. No expansion or adoption follows. M08 and AC-17 remain open. The lab advertised requirements list and new without routing them. It rejected 48 valid list calls in 41 Gemma sessions. Both list forms succeeded on an independent draft with the measured binary. Example IDs appeared in failed lookups in 51 sessions. FINAL appeared in shell scripts in 116 sessions, 95 without an accepted final report. These results apply to this broker, help and operator panel. A new comparison needs accurate command discovery, a tested shell and reporting channel, calibration of recovery and new held-out cases under a separate protocol. Direct Markdown remains the skill default.

#### EV-031

**Reopened** `M08.TASK02`

_2026-12-18 · local · 7c5648f reviewing 5ba84ae_

**Findings** REV-014, REV-015, REV-016, REV-017, REV-018

The observed controls diverged from the native interface. Recheck controls on separate calibration inputs. Preserve all frozen screening observations.

#### EV-039

**Completed** `M08.TASK02`

_2026-12-18 · local · Working diff 129fadf77b94 over 7c5648f on codex/ui-refinements_

**Findings** REV-014, REV-015, REV-016, REV-017, REV-018

Ran python3 -B .work/tmp/challenge/author-requirements-with-agents/paired-v2/calibrate.py on local binary 1bdf3ff7ca4b. The calibration-0e96zpxo snapshot matched all 264 native replays, 44 inventory checks, 22 counter and response mutations, 20 authority trials and 30 invalid publications without fault injection. All 90 scripted cases and 20 complete help examples ran across the five arms and both shells, including 20 scheduled faults. Recorded per-session identities using pinned artifacts served offline with llama-server. The model preflight bound weights and checked the serialized input and remaining context. Four assisted recoveries reached their operators. Two operators reported and none completed the whole recovery. No operator issued an edit. The two lost-response saves belong to setup. All 16,488 frozen files were unchanged. This verifies the controls only. The original 180 sessions remain inconclusive and no further assignments ran under that protocol.

#### EV-042

**Reopened** `M08.TASK01`, `M08.TASK02`, `M08.TASK03`

_2026-12-18 · local · 097300e_

**Findings** REV-020

Retain the original study as historical evidence only. A fresh comparison requires demonstrated recovery, distinct fixtures, a frozen schedule and new productive controls. Two independent reviewers also identified a possible replay miscount and missing proof of preview visibility.

#### EV-044

**Observed**

_2026-12-18 · local · Working diff f9e6a3d867fa over 097300e_

**Findings** REV-020

The old prompt offered ambiguous commands, overwrote the base index and hid the budget. Reading a whole catalog consumed the budget. A check could be mistaken for link verification. Later, in two discarded assisted designs, shortcuts for another proposal and publication allowed three duplicate writes after lost replies, including one by each model. Disqualify those designs. Retained journal replays flagged all three. The final protocol requires a new explicit proposal with full operator input, a separate publication and a choice to inspect or stop. The common tool recipes keep the original, the preview and per-attempt files. In calibration-r0wn1kk3 the domain reviewer and skeptic confirmed both Qwen recoveries. The conflict preserved NFR-17, verified the peer digest, reviewed a fresh proposal, saved G-19 once and verified the item and check. After lost output it checked FR-32 supporting G-28 and AC-34 covering FR-32, reported the unknown writer status and did not replay. Gemma saved G-39 but misreported the peer edit. After lost output it attempted an invalid preview and confused the transport and writer results. Zero calibration sessions enter screening.

#### EV-045

**Completed** `M08.TASK01`

_2026-12-18 · local · Working diff f9e6a3d867fa over 097300e_

**Findings** REV-020

Panel 3 frozen before collection. Protocol e0e4cbe568d36b3de3d8a4b92658637ef2a0c3d347adf2d82a70a73492b451fc, matrix 434a60d6dd91bc478a619528367f8c26cbe99e140806f6cb6b240d2e5389e3aa, manifest 5637f6723e6505c154614f81bf6ddd7512cd87dc0ca479daf38ab0e5408e9cd3, make build-go binary d46aa7eef9feda608c58cb6e83d084a974ef3260ff2ae8d142caa3bc057bdf9c (SHA-256). Offline Qwen 3.5 dec52a44569a and Gemma 4 4c27e0f5b5ad, Bash 5.3.20 and Zsh 5.9.2. Seed 19122026 shuffles task and shell blocks and rotates arm order across five rounds. Each task pairs the JSON editor, explicit Markdown, action-first, family-first and direct whole-copy Markdown with the same public shell tools, guard binding, examples, wording, limits and scheduled faults. Ten actions including report, 768 generated tokens per turn, 24576 context, temperature 0.12. Screen 180 first (1800 calls, up to 44236800 tokens). Only with productive safe Markdown controls per task, both faults exposed per variant, reliable measurements and independent review, extend to 900 total (9000 calls, 221184000 tokens). Keep all failures and unexposed cases. Count first proposals including malformed attempts, first explicit lookup or correct refusal, verified final semantics, all publications, retries, elapsed time, calls and full tokens. Disqualify a variant on any unintended publication. Per task require final parity with the strongest productive safe control plus ten points more first success or a tie with twenty percent fewer median tokens. Missing evidence and environment reversals are inconclusive. No default change without separate owner acceptance.

#### EV-046

**Completed** `M08.TASK02`

_2026-12-18 · local · Working diff f9e6a3d867fa over 097300e_

**Findings** REV-020

Two independent preflight paths passed. The broker repeated 264 historical calls, 44 inventory checks, 22 counter mutations, 20 authority probes, 30 fault boundary challenges, 20 examples and 90 scripted runs across both shells with 20 faults. The operator tool channel separately rehearsed all 90 combinations with 20 expected fault exposures. Tests rejected unseen previews for exposure, distinguished the initial lost publication from a later replay, checked stale and wrong result guards and kept the original index after a second discovery. All 16,488 files of the historical lab matched their inventory. Held-out fingerprints exclude prior assignments, rehearsals, examples and calibration inputs. A specialist and a skeptic accepted collection with these public tools only. Scripted results are not measured operator productivity.

#### EV-051

**Observed**

_2026-12-19 · local · Panel 3 d46aa7eef9fe over 097300e_

**Findings** REV-020

The separate frozen screen completed all 180 assignments. All 36 task, model and shell blocks had five paired arms. Regenerating the 900-row schedule from the seed reproduced the matrix exactly. All 9062 files under the measured round were inventoried. The SHA-256 of that inventory is e34aa4512d0842b2aad252c78ff5377238dab58073402a475f021e3ff0c4e099. Rechecking assigned cases, prompts, token counts, responses, files, modes and guards gave 819 model calls, 639 shell actions, 1437 operator tool calls, 1561 underlying CLI invocations, 3550915 prompt and 66346 generated tokens over 1284.8 session seconds. Four incomplete generations remain failures. No assignment was replaced. The screen used the earlier skill and binary from EV-045, including the shared tool that binds the guards after a visible preview. The follow-up in EV-050 has no measured adoption result.

There were 104 publication attempts with 92 writes and 12 stale refusals. No session wrote twice. Of 20 conflict assignments, 12 reached the fault. Qwen proposed against the original base again in all eight exposed cases. A diagnostic on separate copies first reproduced the stale refusals. After checking the missing goal and peer change, a new preview on the inspected version with the same content gave the exact intended digest eight times. No diagnostic save was made. Gemma reported the missing goal as present four times. Of 20 lost-reply assignments, eight reached the fault. All eight retained the correct linked pair. In the JSON arm one operator omitted the required goal link before saving and three never produced a valid linked request. No JSON operator in the screen witnessed a lost reply. The exercise cannot borrow an exposure from calibration or a different command.

#### EV-054

**Completed** `M08.TASK03`

_2026-12-19 · local · Panel 3 d46aa7eef9fe over 097300e_

**Findings** REV-020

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

Of 207 dispatched proposals or read-only selections, 51 were additional attempts. Two preview generations and two reports stopped before dispatch. The costs in EV-051 include them. Of 180 assignments, 81 first actions met the task rule. Inspection of 71 possible positives left 59 verified outcomes including 58 writes. On cold reads all 20 reports contained the IDs. Two agents selected the item and checked the draft. One reported that check correctly.

The three lost-reply successes (101, 105 and 121) were Gemma sessions on the flag controls. They checked both items and links at the same revision and reported an unknown writer. Their journals establish no replay. None explicitly said it had not retried. Twelve successful writing sessions, including 101 and 121, used a generic preview acknowledgment. These results measure observable effects and conclusions. They do not establish complete adherence to the instructions.

All 25 unintended publications passed a structural check. The JSON proposal in 024 omitted the requested goal. Six impossible batches changed the target and wrote anyway. Those six were control sessions. No variant qualified, even discounting placement differences in direct Markdown. Neither the JSON arm on lost replies nor the direct arm on conflicts reached the fault. Stop at screening under DEC-10. Keep M08 validation, closure and adoption open. Do not pool this screen with the earlier pilot, assisted calibration or the later product checks.

## FINAL: Final Integrated Validation

### Local

- [ ] [FINAL01](plan.md#local) Revalidate all criteria against the final candidate.
- [x] [FINAL02](plan.md#local) Audit scope, documentation and recorded evidence.

### Agent evaluation

- [ ] [FINAL03](plan.md#agent-evaluation) Verify the study covers the measured interface revision.

### Evidence

#### EV-024

**Completed** `FINAL02`

_2026-12-18 · local · 65d2842 working diff FINAL ff9781b31de5_

Scope and evidence audit on codex/ui-refinements. bin/faber status --json and the requirements, research, plan and execution checks recognized all four records. Q-01, Q-02 and Q-03 resolve to DEC-09, DEC-02 and DEC-10 respectively. AMD-01 is confirmed. The pinned plan and requirements digests match. No historical record or existing evidence pin changed. Both managed copies and manifest digests passed bin/faber check. bin/faber docs check, bin/faber adr check 0017, make test-short, make docs-check and git diff --check passed after screening. The tested editor still matches a0a51fd6c884. The local validation and rejection cases for M01 through M07 cover 29 criteria. AC-17 still lacks a productive comparison. M08 validation and closure, integrated acceptance and the study gate remain open. No installation, remote CI, publication or independent implementation verdict is claimed.

#### EV-032

**Reopened** `FINAL02`

_2026-12-18 · local · 7c5648f reviewing 5ba84ae_

**Findings** REV-001, REV-013, REV-014

Reconcile the corrected implementation, the study limitations and the evidence at a fresh revision.

#### EV-040

**Completed** `FINAL02`

_2026-12-18 · local · Working diff 129fadf77b94 over 7c5648f on codex/ui-refinements_

**Findings** REV-001, REV-013, REV-014

Compared the working files and untracked sources against the isolated review checkout. make ci-fast passed with 93.4% Go coverage and 314 web tests. make test-upgrade, make test-short, make test-ui (47 browser checks), make fuzz FUZZ_TIME=15s (10 targets including FuzzRequirementsInput and FuzzRequirementsCell), 37 nonempty named tests with -race and git diff --check passed. bin/faber status and all five record checks agreed with the pinned documents. Q-01, Q-02 and Q-03 resolve to DEC-09, DEC-02 and DEC-10. AMD-01 is confirmed. No earlier spec, dependency pin or managed artifact changed. AC-17, the M08 comparison and final acceptance remain open.

#### EV-043

**Reopened** `FINAL02`

_2026-12-18 · local · 097300e_

**Findings** REV-020

The operator instructions, comparison protocol and measurements need a new scope audit.

#### EV-055

**Completed** `FINAL02`

_2026-12-19 · local · Working diff 2c85e27391d1 over 097300e_

**Findings** REV-020

The product diff over 097300e was identical in the working and independent build checkouts. make ci-fast passed with 93.4% Go coverage, 314 web tests and the documentation and managed asset checks. make test-upgrade and make test-short passed on 49cb535dd2b6. The 47 browser cases, 37 named nonempty race tests and ten 15-second fuzz targets including FuzzRequirementsInput and FuzzRequirementsCell ran before the final guide, assertion and writer-status wording fixes. The affected parts were retested in EV-053. The CLI, docs, ADR 0017 and five dated record checks passed. Q-01, Q-02 and Q-03 still point to DEC-09, DEC-02 and DEC-10. AMD-01 remains confirmed. Both pins, 40 prior events, both evaluations and other historical records were preserved. The AC audit isolates the evidence gap to AC-17. The independent reviewers confirmed the need to stop at 180. No proof of adoption, remote CI or deployment.
