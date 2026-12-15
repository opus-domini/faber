<!-- faber:plan v1 -->
# Implementation plan — visualize engineering records

> Draft · en · `specs/2026-12/15-visualize-engineering-records/plan.md`
> Requirements: `specs/2026-12/15-visualize-engineering-records/requirements.md`

## 1. Executive Summary and Target State

Implement the approved first version of the snapshot of a spec. One invocation of `faber preview render <id-or-slug>` replaces one disposable page. A browser opens it directly. No portal, server, agent, live updates or separate exports are required.

## 2. Architectural Decisions and Boundaries

The scope is the working requirements with digest `8da2b58b4c17db51312e25ff9a2a550c84c2415673df76d0d36c1390d1b2be59`. The owner approved the unified desktop direction and requested implementation. Reuse spec resolution and inspection, the project language, writer lock, workspace protection and confined atomic writes. Keep status JSON stable. Expose locations, explicit evidence and per-evaluation results from the inspected bytes. A pending review may follow completed evaluations. Do not build graphs from ambiguous declarations.

Introduce `internal/preview` as a consumer of these facts. Embed its own presentation assets. Keep the optional documentation portal independent. Use the existing Markdown parser for reading, with inert links, literal HTML and code. Encode the entire data payload separately from executable resources so that quoted network calls cannot fool the static guard. Restrict browser resource loading. No project scripts or templates run. The protected workspace marker is mandatory even on dry runs. Reuse the guard without weakening checks for prototypes.

Keep the approved order Read, Plan, Trace, Evidence and Review, with one overview and System, Light and Dark choices. Use a searchable index, checklist grouped by task, validation and closure, and adjacent item detail. Collapse the index before crowding evidence. Preserve denominators while filtering. Show long histories vertically with an adjacent explanation, short histories inline when space permits. In Trace, show a criterion with one branch per validation, highlight only the path to the selected node, and keep the selected passage beside the tree. Give revision verdicts their own area. Switching to text or following an event to the plan preserves its identity. Use the latest reopening when there is no explicit selection. Show source lines, diagnostics and a return path. Avoid colored left-edge stripes.

## 3. Impact on docs and ADRs

Record the snapshot boundary in ADR 0011 and amend ADR 0008. Update the shared preview skill and records guide, managed digests, repository guidance, README, command reference, workflow and workspace documentation. Explain the privacy scope of the complete file and the difference between an offline snapshot and a custom prototype.

## 4. Execution Strategy and Ordering

Work locally on `codex/visualize-engineering-records` from main. The original checkout at 3965f2b was six commits behind, including a Goldmark update. The record shapes and example plans are unchanged. Keep changes uncommitted. Run each named focused test through `scripts/go-test-nonempty.sh <name> -count=1 -run '^<name>$' <package>`, requiring a matching pass. Run `make ci-fast` after each increment, inspect the diff and record local evidence. Test the actual file in a browser offline. Publication, installation, and remote CI are outside this delivery.

## 5. Implementation Milestones

### M01: Share observed records and protect disposable output

- [x] M01.TASK01: Extend internal/spec inspection with source locations, results and explicit evidence while preserving status and check behavior.
- [x] M01.TASK02: Share the workspace ownership check for protected temporary output.
- [x] M01.VAL01 (AC-06, AC-07, AC-09, AC-10): Run TestPreviewFacts in ./internal/spec with multiple evidence sections, batched IDs, misleading prose, a pending re-evaluation, invalid input and a source replaced after inspection. Verify locations and digests.
- [x] M01.VAL02 (AC-12): Run TestPreparedWorkspace in ./internal/workspace. A missing or changed marker must fail and cleanup must remain possible after preparation.
- [x] M01.CLOSE01: Review the source boundaries and run make ci-fast before recording M01.

### M02: Publish the snapshot of one spec

- [x] M02.TASK01: Build the independent renderer, inert record reader and localized interactive views in internal/preview. Register the package boundary in depguard.
- [x] M02.TASK02: Wire the command, JSON, help, dry run and stable dated destination into internal/cli.
- [x] M02.VAL01 (AC-01, AC-02, AC-03, AC-09, AC-10, AC-12): Run TestPreviewRender in ./internal/cli. Verify exact targets, refresh, error documents, no-write predictions, path conflicts, unsafe sources and workspace cleanup.
- [x] M02.VAL02 (AC-04, AC-11, AC-15): Run TestSnapshot in ./internal/preview and make test-preview. Exercise source fidelity, isolated execution, rejected remote prototypes, partial records, absent stages and navigation.
- [x] M02.VAL03 (AC-05, AC-13, AC-16, AC-18, AC-19, AC-21): Run make test-preview with a dense 19-milestone plan at phone and desktop widths. Check focus, themes, filters, cross-links, counts, closure rules, stale links and both languages.
- [x] M02.VAL04 (AC-06, AC-07, AC-08, AC-17, AC-20, AC-22, AC-23): Run make test-preview and open the two dated Faber examples with agent-browser at 1117 × 1279 and 1366 × 768. Check the branches, selected passages, review history and return from Trace. Verify the highlighted connection ends at the selected card.
- [x] M02.CLOSE01: Verify offline operation of the actual generated file, inspect the diff and run make ci-fast. Synchronize installed guidance in M03.

### M03: Ship the workflow and document the boundary

- [x] M03.TASK01: Update the shared skill, records guide and managed copies. Document the command, privacy model, cleanup and ADR.
- [x] M03.VAL01 (AC-14): Run make docs-check, make test-upgrade and make ci-fast. Check help, version capabilities and the skill in initialized and updated projects. Confirm the existing record commands still work.
- [x] M03.CLOSE01: Review docs, ADR catalog, working tree and checks. Record the local result.

## 6. Final Integrated Validation

- [x] Run make ci-fast and make test-preview against the final code and inspect git diff --check.
- [x] Recheck the acceptance mapping, documentation and generated pages with the local binary. Leave unrelated files, installed tools and published releases untouched.

On 2026-12-15 the integrated working diff passed `make ci-fast test-preview` with zero lint issues, 92.3% Go coverage and both offline browser widths. `git diff --check` passed. All 23 criteria have declared validations. For the two historical examples and this spec, the generated pages passed `preview check` and each included record matched `show` byte for byte and `status` by path, digest, diagnostics and state. This is local evidence. Independent review, publication and installation are separate.

After the second review, commit `14086a0` passed `make ci-fast test-preview test-upgrade` on 2026-12-15 with zero lint issues, 92.4% Go coverage and both offline browser widths, and `git diff --check` passed. The pages of the two historical examples and of this spec were generated again with that binary and passed `preview check`. This is local evidence too.

## Evidence

- 2026-12-15 · Completed M01.TASK01, M01.TASK02, M01.VAL01, M01.VAL02, M01.CLOSE01 · local · working-diff · TestPreviewFacts and TestPreparedWorkspace each passed once. A replaced plan preserved its inspected digest and text. Only explicit batches linked across sections. Pending reviews kept earlier results. A missing or changed marker failed, and a clean kept workspace ownership. Restored the existing cleanup diagnostic after TestWorkPrepare caught a wording change. make ci-fast passed with 0 lint issues and 6 repository checks. git diff --check passed.

- 2026-12-15 · Completed M02.TASK01, M02.TASK02, M02.VAL01, M02.VAL02, M02.VAL03, M02.VAL04, M02.CLOSE01 · local · working-diff · TestPreviewRender and TestSnapshot passed. make test-preview passed offline at 360 and 1440 px on a copied file, 19 milestones, 9 tasks, 6 validations, 4 closure checks, keyboard navigation, both languages, partial and ambiguous records and regeneration. Fixed the test to reload after a new render when only the URL fragment changed. Checked both real examples with agent-browser at 1117 × 1279 and 1366 × 768. All seven events of M02.TASK03 fit after tightening the short desktop layout. The selected connection stopped at the chosen branch of AC-12, L151 and L165 stayed distinct, and L165 opened in the plan. M05.VAL03 retained L263 and focus on return. AC-08 passed at f0254f2 with CHANGES&#95;REQUESTED for the revision. make ci-fast passed, 0 lint issues, coverage 92.3%, 6 repository checks. ShellCheck and git diff --check passed.

- 2026-12-15 · Reopened M02.TASK01, M02.VAL03, M02.VAL04, M02.CLOSE01 · local · working-diff · The added long-tree case in make test-preview reproduced a missing detail panel at desktop width. Selecting the last of 24 validations left its passage above the viewport. Keep the passage reachable at the selected branch and recheck both widths.

- 2026-12-15 · Completed M02.TASK01, M02.VAL03, M02.VAL04, M02.CLOSE01 · local · working-diff · make test-preview passed at 1440 and 360 px after anchoring the passage on desktop and constraining the tree on phones. With the footer visible the first fix still cut off the passage heading, so the regression checks both edges at M19.VAL06. Both historical examples passed the keyboard, branch color, source and return checks at 1117 × 1279 and 1366 × 768. make ci-fast passed, 0 issues, coverage 92.3%.

- 2026-12-15 · Completed M03.TASK01, M03.VAL01, M03.CLOSE01 · local · working-diff · make docs-check passed after giving each test package a separate row in the architecture table. The portal rendered the new command reference, skills and architecture diagrams and ADR 0011 as Proposed. faber docs check, faber adr check 0011, make test-adr DOCS&#95;PORT=3176, make test-upgrade, ShellCheck and make ci-fast passed. The installed skill in temporary projects referenced preview render and #plan after init and matched the shipped file after update. The command appeared in help and version --json capabilities. Status, show and record checks passed in the workflow tests. make fuzz FUZZ&#95;TIME=2s passed all seven targets.

- 2026-12-15 · Reopened M01.TASK01, M01.VAL01, M01.CLOSE01 · local · 0c84b18 · REV-002 and REV-003 exposed incomplete evaluations presented as decisions and plan record fields split at a literal separator. Recheck the inspected facts and the writer together.

- 2026-12-15 · Reopened M02.TASK01, M02.VAL01, M02.VAL02, M02.VAL03, M02.VAL04, M02.CLOSE01 · local · 0c84b18 · REV-001 through REV-008 require a new snapshot check for review scope, incomplete records, evidence metadata, diagnostic links, keyboard focus, the milestone picker, byte fidelity and criterion targets.

- 2026-12-15 · Completed M01.TASK01, M01.VAL01, M01.CLOSE01 · local · working diff over 0c84b18 · REV-002 and REV-003. TestEvidenceFieldBoundaries reproduced the shifted phase and revision before the fix. It now passes together with TestPreviewFacts and TestPreparedWorkspace. Per-evaluation completeness stays out of status JSON. Ambiguous entries keep the full text after the ID list. make ci-fast passed with zero issues and 92.4% coverage. make fuzz FUZZ&#95;TIME=2s passed seven targets. git diff --check passed.

- 2026-12-15 · Completed M02.TASK01, M02.VAL01, M02.VAL02, M02.VAL03, M02.VAL04, M02.CLOSE01 · local · working diff e04f97eaaceb over 0c84b18 · REV-001 through REV-008. TestSnapshot caught the changed bytes and missing declaration target before the fix. TestSnapshot and TestPreviewRender now pass. make ci-fast test-preview test-upgrade passed with 92.4% coverage. The offline checks used the real writer, scoped approvals, partial evaluations, diagnostic links, keyboard returns, M19 and byte comparison with show. Both historical examples and M19.VAL06 passed at 1117 x 1279 and 1366 x 768. ShellCheck, node --check and git diff --check passed.

- 2026-12-15 · Reopened M01.TASK01, M01.VAL01, M01.CLOSE01 · local · a55d3f2 · REV-009 and REV-012: the inspection kept neither the passage of a finding nor the heading of a record, so the snapshot named open findings by ID alone and took its title from the folder name.

- 2026-12-15 · Reopened M02.TASK01, M02.TASK02, M02.VAL01, M02.VAL02, M02.VAL03, M02.VAL04, M02.CLOSE01 · local · a55d3f2 · REV-009 to REV-018: a render failed at once while another command wrote, and the page printed backticks outside the reader, repeated two labels and the unrecognized state, renamed Focus when pressed, ran passages to the full width, broke a label and cut the checklist at phone width, and asked for a typeface it does not carry.

- 2026-12-15 · Reopened M03.TASK01, M03.VAL01, M03.CLOSE01 · local · a55d3f2 · REV-019 to REV-022: the shipped text gave the output four names, ADR 0011 was still proposed, the escape of the field separator was undocumented and the records used a retired word.

- 2026-12-15 · Completed M01.TASK01, M01.VAL01, M01.CLOSE01 · local · 14086a0 · REV-009 and REV-012. scripts/go-test-nonempty.sh, 1 passed each: TestReviewFindingsKeepTheirPassage, TestRecordTitle, TestPreviewFacts, TestEvidenceFieldBoundaries. A finding keeps its ID, title, severity and line, a heading inside a fence or with an unknown severity adds none, and the JSON of status carries no new field. A title drops the form name in both template languages and is empty without a first-level heading. make ci-fast: exit 0, 0 lint issues, coverage 92.4%, 6 checks passed.

- 2026-12-15 · Completed M02.TASK01, M02.TASK02, M02.VAL01, M02.VAL02, M02.VAL03, M02.VAL04, M02.CLOSE01 · local · 14086a0 · REV-009 to REV-018. 1 passed each: TestLockWaitsForAnotherWriter, TestWriterLock, TestPreviewRender, TestSnapshot, TestUnreliableSnapshotLinks. make test-preview: exit 0 at 1440 and 360 px with 21 new checks; against a binary built from a55d3f2, 17 of them fail and the 4 that guard kept behavior pass. Two concurrent loops of 40 renders on one project: 0 of 80 failed, 67 before; with the project held by another process a render failed after 506 ms and said to run it again. Three dated specs of this repository and a Portuguese spec of another project, six views each at 1440 and 360 px with the network off: 48 of 48 without overflow, resource entry or backtick outside evidence text, and each page passed preview check. At 1117 x 1279 and 1366 x 768 the palette example showed the seven events of M02.TASK03 with the reason at L173, AC-12 kept one event for M02.VAL03 and five for M04.VAL03 with reopenings at L151 and L165, the L165 event opened in the plan and returned to Trace, and M05.VAL03 of the versions example showed its reason at L263 without scrolling. make ci-fast: exit 0.

- 2026-12-15 · Completed M03.TASK01, M03.VAL01, M03.CLOSE01 · local · 14086a0 · REV-019 to REV-022. make docs-check passed inside make ci-fast: exit 0. make test-upgrade: exit 0. faber update synced three managed skills and their digests, and faber check passed 6 of 6. faber adr check 0011 recognized the accepted record. Help of faber preview defines preview, snapshot and mockup once. No shipped text outside ADR 0008 and the changelog says initiative, and none says prototype.

- 2026-12-15 · Correction to the line above · local · 14086a0 · The word prototype remains once outside specs: Object.prototype of JavaScript in docs/assets/faber/adr.js and its embedded copy. No shipped text uses it as a name for a mockup.
