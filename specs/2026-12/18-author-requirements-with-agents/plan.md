<!-- faber:plan v6 -->
# Implementation plan — author requirements with agents

> Record · en · `specs/2026-12/18-author-requirements-with-agents/plan.md`
> Requirements: `specs/2026-12/18-author-requirements-with-agents/requirements.md`

## 1. Executive Summary and Target State

The owner approved the consolidated requirements including AMD-01 and then approved the eight-milestone plan on 2026-12-18. The reviewed plan had SHA-256 `02cbccb3f6f6f0fa4921be65647b41afb2d66eac09de8b465fe8c4b381853c63`. Before implementation the owner selected [DEC-09](requirements.md#dec-09) and [DEC-10](requirements.md#dec-10) to answer Q-01 and Q-03.

Build a local candidate that lets an agent find one declaration, propose one or several changes, review the precise Markdown diff and apply it to the revision it read. A person can still open the file, read it in Faber UI or edit it directly.

An agent adding a goal, a rule and a criterion should see three allocated IDs and two resolved links before any write. An agent correcting the reason for `NG-1` must see that row even if the same reason occurs elsewhere. If contact with the writer is lost, the next action is to establish whether it can still publish.

The delivery covers G, NG, FR, NFR and AC in full and compact v5 drafts. Keep narrative editing, risk and choice authorship, approvals, historical records, evidence pins and the read-only UI outside the writer. Use the selected agent interface. Changing the skill default or releasing the build requires separate approval.

## 2. Architectural Decisions and Boundaries

### Decisions

#### DEC-05

**Evaluate a single edit action inside the existing requirements command**

- Affects G-01, G-02, FR-01, FR-05, FR-15, NG-02, RISK-03
- **Decided by** Designer
- **Date** 2026-12-18

Follow [REF-01](research.md). Keep `spec new` and the four record verbs. Add selectors to `requirements show` and use the candidate `requirements edit <dated-id> --input - --expect <base>` with either `--dry-run` or `--expect-after <result>`. One operation uses the same array as a batch. `--json` selects output. The editor accepts no positional row, whole-file patch, per-family command or alternative payload. Evaluate other interfaces only as controls outside the product. The trials in [REF-13](research.md) and [REF-15](research.md) leave the cost of each transport unsettled.

Keep Cobra, strict input decoding, report rendering and status mapping in `internal/cli`. Pass typed operations to `internal/spec`. Preserve the existing dependency allowlists. Use the standard library for framing and validation. As initial candidate limits, allow 1 MiB of stdin including whitespace, 128 operations, three container levels and 4 MiB of encoded output per focused read or edit. Limit index summaries to 120 Unicode code points with an explicit truncation indicator. Fail oversize requests or reports before publication. These are pilot limits, to test against boundary and large examples. The largest of the 12 baseline requirements files was 52,344 bytes. Enforce the output budget on focused reads from M02 onward and preserve unfiltered show.

#### DEC-06

**Derive focused reads and edit positions from the same inspection**

- Affects FR-02, FR-03, FR-04, FR-09, FR-11, RISK-04
- **Decided by** Designer
- **Date** 2026-12-18

`internal/markdown/markdown.go` reads blocks with Goldmark. Its `ItemLines` counts emitted lines, which can omit comments and blank lines. `internal/spec/inspect.go` suppresses some relationships in incomplete reports. `Rules` is private to inspection. Neither public JSON nor searching the Markdown for prefixes can reconstruct safe write positions. See [REF-02](research.md) and [REF-03](research.md).

Extend the existing reader with source ranges needed for authoring. Keep grammar and inline structure in `internal/markdown` and declaration identity, sections, references, choices and edit policy in `internal/spec`. CommonMark can present a rendered table as part of an opening paragraph. Use the same Goldmark table and task-list extensions as `internal/ui/render.go` to exclude such protected spans from prose edits. Keep the v5 inspection and acceptance grammar unchanged. Never import UI code into the reader. Collect authoring facts before public projections are suppressed. Derive forward and incoming edges from explicit declarations, including decisions, amendments and risk responses, at one revision. Preserve the distinction between an empty set and unavailable information. No new persistent index or change to status, check or UI payloads.

Read by dated ID or unique slug. Refuse invalid UTF-8 in the target before any new projection or edit can substitute characters. Preserve raw show. Return the resolved identity even for a readable locked draft. Report missing or invalid project adoption as an eligibility restriction. Pin the same project and dated ID through the rest of the exchange. Expose file eligibility separately from item protection. Allow an incomplete file only where missing families or content do not compromise the operation. An unknown boundary, uncertain protection or a declaration referenced by an effective decision or amendment blocks the affected correction. Keep explicit unresolved owner scope with the owner.

#### DEC-07

**Compute one candidate from original byte ranges and prove its effects**

- Affects FR-06, FR-07, FR-08, FR-10, FR-11, FR-16, FR-17, RISK-01, RISK-05
- **Decided by** Designer
- **Date** 2026-12-18

Allocate additions and resolve request-local names before generating fragments. Resolve corrections solely against the original declarations. Coalesce insertions at the same boundary in family and request order, reject conflicting intervals and splice the original bytes once. Reinspect the complete candidate in an independent `spec.Report` with the candidate itself in `Records[Requirements]` and the same research context. `resolveChoices` uses document identity to distinguish requirements from plan choices. Never resolve against the original partial projection or mutate the base during preview. Compare expected declarations, direct and reverse links, ordered scenarios, rows, surrounding Markdown structure and all unedited ranges. Map original incomplete diagnostics to their owning sections and items after offsets move. A successful parse alone missed unintended writes in [REF-13](research.md).

Keep `replace-text` inside an eligible source span. Apply [AMD-01](requirements.md#amd-01) through `replace-cell`. Resolve one parsed outline before columns and one row before replacing the content. A named key is a precondition independent of the old value. Explicit literal selection needs one equal value in that column. Keep both because repeated values defeat one method and one-column tables rule out the other [REF-16](research.md), [REF-17](research.md). Preserve the exact selector in the proposed change. A digest cannot distinguish two requests that emit identical bytes.

#### DEC-08

**Check the proposed result under the existing project lock**

- Affects FR-12, FR-13, FR-14, FR-18, FR-19, NFR-03, RISK-02
- **Decided by** Designer
- **Date** 2026-12-18

Read and validate stdin before locking. Use `withProject` in `internal/cli/operations.go`, as `runEdit` does. It calls `withWriter` and validates the selected project's manifest. Revalidate adoption on publication and include the inspected manifest among the final dependencies. Preview follows the same candidate construction without a lock, reservation or write. On publication resolve and inspect again under the lock, compare the whole-file base, recompute the candidate and compare its result digest. Prepare the bounded response before replacement. Keep the project lock through the final validation and rename. Return the response after releasing the lock.

Reuse `internal/spec/edit.go` and `safefs.WriteFileAtomicIf`. Capture original file identity and mode during inspection. Recheck every dependency, including absent files, then destination bytes, identity and permissions immediately before replacement. Reject symlinks and non-regular targets. A mode-only change also matters here. The atomic helper currently closes a staged file and later renames it by path. For guarded replacement retain its identity from creation. After the dependency callback, check the staged file is still the same regular file with the reviewed bytes and permissions. Refuse a changed stage and never remove a different file substituted at that name. Preserve the existing evidence and review contracts.

Cooperating writers serialize. A noncooperating editor can still intervene between verification and rename. Neither a restored digest nor a successful check proves continuity. A timeout can leave the child alive. Keep execution status separate from verification. Report an outstanding writer, preserve conflicting work, and require evidence of termination and fresh review before retrying. The client status used for interrupted pipes in [REF-16](research.md) was an experiment detail. Keep the product's exit codes.

### Adversarial Consensus Summary

- **Isolation Tier** — Tier 1. Three independent reviewers examined Markdown and CLI architecture, write integrity and the value of the experiment. All requested changes and accepted the revised design for owner review after one cross-examination.
- **Decision** — Use the adopted project and dated record, reinspect the candidate in its own report, and verify both the staged file and the destination. Keep examples and their checks together from M01. Measure whether the operator actually recovered in M07 and M08.
- **Rejected Alternatives**
  - Editing projected paragraphs can expose table cells or misinterpret a partial draft. Protect rendered tables and bind edits to original source spans.
  - A matching final file can conceal an operator who never reached the fault or never recovered. Observe the worker, every publication and the operator's conclusion independently.
- **Accepted Trade-offs and Mitigations**
  - Final checks add work. Keep input and reporting outside the lock and use streams for large responses. External writers can still race the last identity check before either rename or cleanup by name. Refuse a detected substitution and leave an uncertain temporary path untouched.
  - A fair comparison costs more than an editor benchmark. Prove each control can complete each task, set the budget before collection and keep missing evidence open.
- **Residual Dissent and Falsifiers** — No planning blocker remains. A redirected edit, lost peer work or retry while the first writer can still publish invalidates the design. If guarded Markdown is equally safe and effective at lower cost, reconsider the proposed interface. The owner retains the adoption decision.

## 3. Impact on docs and ADRs

An ADR is required for the new write boundary. During implementation use `bin/faber adr new guarded-requirements-authoring`, keep its assigned ID and Proposed status, and update the catalog under `docs/internals/adr/`. Relate the proposal to ADRs 0006, 0008 and 0014–0016. Record candidate transport, selection, authority, concurrency limits and the guarded Markdown alternative. Use DEC-09 for transport and DEC-10 for the comparison. Refresh the two tutorial transcripts in M01, ahead of the wider documentation work in M07.

Keep the local candidate's help, `docs/reference/cli.md`, `docs/project/specs.md`, `docs/guides/first-feature.md`, `docs/guides/troubleshooting.md`, `docs/reference/skills.md` and `docs/internals/architecture.md` consistent. Preserve direct editing and the worked tutorial. Describe opt-in discovery and reconciliation in the candidate `faber-requirements` skill and `specs/README.md`. Synchronize their copies under `internal/templates/assets/harness/` and the corresponding `.faber.json` hashes in the same change. No installation, release or consumer update is part of this plan.

## 4. Execution Strategy and Ordering

Use the existing dedicated `codex/ui-refinements` branch. Its planning baseline is `65d2842`. Check the working diff, current instructions and scope on resumption. Keep unrelated changes separate. Use `make build-go` for a current CLI. Set `spec=2026-12/18-author-requirements-with-agents`, check `bin/faber status "$spec"`, then run `bin/faber requirements check "$spec"`, `bin/faber research check "$spec"` and `bin/faber plan check "$spec"`. Verify the approval covers this design before `bin/faber execution new "$spec"` freezes both inputs. Use temporary projects for writer tests. This spec already has a plan and is ineligible for the new writer.

Proceed in milestone order. M01–M02 establish the reader and draft lifecycle. M03–M05 build and verify edits without registering an incomplete writer. M06 exposes the complete candidate. M07 tests the agent workflow and documentation. M08 separates measured adoption evidence from functional correctness. Keep one coherent diff per milestone. Commit, push and open a PR only on explicit instruction.

Each focused authoring test named below is a proposed test to add with its behavior. Existing checks supplement it. Run from the repository root. `scripts/go-test-nonempty.sh` requires a matching top-level pass. Inspect the JSON stream for every required subcase since a skipped child can still leave a passing parent. Exercise both positive and refusing paths. Use hand-authored temporary fixtures and expected bytes independent of production formatting. Product code and tests must never read this repository's historical specs or scratch material.

For each closure review the scoped diff and run `make test-short` after the last edit. Record each milestone's actual checks, negative controls, revision and limits in `execution.md` via `bin/faber execution record "$spec"` with the current execution digest, phase and evidence. Keep missing checks open. Reopen invalidated evidence. Put disposable logs under `.work/tmp/` and retain enough detail in the record for independent review.

## 5. Implementation Milestones

### M01: Start with an unnumbered draft

#### M01 Tasks

- M01.TASK01: Remove seeded FR, NFR and AC declarations from both draft shapes.
  Change `internal/spec/drafts.go` for both creation paths. Retain v5, track, `PENDING`, localized sections and choice headings. Remove the unused seed writer. Preserve the requirement for all three families at completion. Keep existing numbered placeholders occupied.
- M01.TASK02: Separate empty draft tests from completed workflow fixtures.
  Audit `internal/spec/records_test.go`, `internal/cli/workflow_test.go` and their callers. The helpers currently replace ellipses in generated declarations. Supply explicit complete records to tests that need them. Keep separate assertions on actual fresh templates, plan creation, review drafts and broken examples.
- M01.TASK03: Refresh the tutorial output affected by the draft change.
  `TestDocumentedWorkflow` in `internal/cli/guide_test.go` checks the partial output in `README.md` and `docs/getting-started/quickstart.md`. Regenerate both examples from the dated compact case with the changed CLI in this milestone. Preserve assertions about real lines and diagnostics.

#### M01 Validations

- M01.VAL01 (AC-01, AC-03): Exercise both ways to create an empty requirements record.
  Run `scripts/go-test-nonempty.sh TestRequirementsDraft -count=1 -run '^TestRequirementsDraft$' ./internal/cli`. Check English architectural and Portuguese compact cases plus reversed languages. Verify no phantom IDs or coverage, check exit 1 with a partial draft and refusal to overwrite. Add a missing file beside research. A fresh incomplete record must not unlock a plan.
- M01.VAL02 (AC-03, AC-21): Prove completion still needs real declarations.
  Run `scripts/go-test-nonempty.sh TestPlanTrace -count=1 -run '^TestPlanTrace$' ./internal/cli` after extending its fixtures. Supply the missing AC last. Verify the expected validations and reject duplicate ACs, incomplete examples and a missing rule.

#### M01 Closure criteria

- M01.CLOSE01: Verify empty and populated workflows without changing any historical record.
  Run `make docs-check` and the shared fast checks. Keep the candidate command and skill examples for M06 and M07.

### M02: Inspect the draft and its declared relationships

#### M02 Tasks

- M02.TASK01: Retain trustworthy source spans and typed declaration facts during inspection.
  Extend `internal/markdown/markdown.go` and the existing `internal/spec` structure, scope, criteria and choice readers. Preserve physical offsets, item and section ownership, opening paragraphs, inline protection, table positions and CRLF. Keep omitted source between visible lines intact. Never infer an editable range from projected text.
- M02.TASK02: Derive file eligibility and per-item restrictions from that inspection.
  Recognize placeholders, explicit pending status, supported tracks and absent downstream records. Keep lines and reasons for protection or uncertainty. Resolve explicit links and their direction, including effective decisions and amendments, before projection. Keep a locked file readable when safe.
- M02.TASK03: Add focused reads to the requirements branch of `newShowCmd`.
  Make `--index` and `--item ID` mutually exclusive on `requirements show` alone. Return FR-02 identity, state, digest, eligibility and reasons. Index only the five families in source order. Return exact blocks, ranges and typed incoming and outgoing references for a selected item. Use the existing text report style. Preserve raw show, whole-file JSON, status and UI consumers.

#### M02 Validations

- M02.VAL01 (AC-02, AC-03, AC-19): Compare focused and original reads at one revision.
  Run `scripts/go-test-nonempty.sh TestRequirementsFocus -count=1 -run '^TestRequirementsFocus$' ./internal/cli`. Reproduce FR-09, G-01 and AC-11 from the UI case with unrelated review text. Check both directions, raw bytes, source order, line range, summary boundary, absent versus unknown links, partial declarations and protected items. Reject competing selectors and unknown IDs. Check the summary and report limits, and reject an invalid UTF-8 source without losing bytes through unfiltered show.
- M02.VAL02 (AC-03, AC-11, AC-19): Distinguish incomplete drafts from unsafe edits.
  Run `scripts/go-test-nonempty.sh TestRequirementsEligibility -count=1 -run '^TestRequirementsEligibility$' ./internal/spec`. Cover every AC-11 guard including an empty execution file, unresolved choices, a pending file with a binding decision and the allowed research-only companion. Retain placeholder locations without granting editability.

#### M02 Closure criteria

- M02.CLOSE01: Verify the focused results and unchanged public projections.
  Check the full record and UI payloads against pre-change expectations. No edit capability may appear yet.

### M03: Decode one strict request before any write lock

#### M03 Tasks

- M03.TASK01: Define typed additions and corrections with indexed diagnostics.
  Keep the operation model in `internal/spec`. Represent missing fields explicitly. Keep aliases separate from stored IDs and preserve whether `where` was supplied. Use typed failures with source information where available. Map these to the existing CLI error envelope in `internal/cli/cli.go` without changing unrelated error paths.
- M03.TASK02: Enforce the candidate JSON grammar on bounded input.
  In `internal/cli` read the command's input stream once. Refuse a terminal and any input source other than `-`. Check UTF-8 and surrogate pairs before any lossy decoding. Walk object members before constructing maps, compare decoded keys exactly and reject duplicates including escaped equivalents. Validate the one nonempty array, field sets by operation and family, string and list types, nesting, limits and EOF. Never execute input or expand paths.
- M03.TASK03: Validate command modes and output size independently of publication.
  Require a dated edit target, base digest and exactly one mode. Validate digest spelling. Define deterministic bounded output for focused reads and edit reports, including the error path. Keep the registration of `edit` for M06.

#### M03 Validations

- M03.VAL01 (AC-08, AC-10, AC-12, AC-25): Reject malformed input without interpreting its content.
  Run `scripts/go-test-nonempty.sh TestRequirementsInput -count=1 -run '^TestRequirementsInput$' ./internal/cli`. Cover all AC-12 payloads, interactive input, duplicate decoded keys, case, lone surrogates, wrong-family fields, nulls, extra values and malformed selectors. Check limit minus one, limit and limit plus one for bytes, operations and depth. Keep literals such as `$5`, apostrophes and backticks inert.
- M03.VAL02 (AC-12, AC-15, AC-18): Verify mode validation and available diagnostics.
  Run `scripts/go-test-nonempty.sh TestRequirementsModes -count=1 -run '^TestRequirementsModes$' ./internal/cli`. Reject missing, combined and malformed guards with exit 64. Assert exact error fields including index zero, safe next steps, bounded output and no second JSON value. Repeat at process level in M06.

#### M03 Closure criteria

- M03.CLOSE01: Verify strict decoding, diagnostics and resource limits before connecting the command.
  Add a Go fuzz target seeded with valid, truncated, deeply nested and adversarial strings. Check that accepted input respects the grammar and rejected input never yields a partial batch.

### M04: Allocate and link additions in one candidate

#### M04 Tasks

- M04.TASK01: Allocate real family IDs and resolve forward and backward aliases.
  Reserve the highest declared numeric suffix per family. Use checked unsigned 64-bit arithmetic, start at 01 and keep all existing spelling and gaps. Refuse overflow, colliding numeric suffixes and supplied new IDs. Validate each unique `as` name against FR-08, then resolve links in order. Reject duplicate resolved endpoints, wrong families, unknown aliases and plain IDs absent from the base.
- M04.TASK02: Insert localized fragments without moving existing content.
  Find the last complete declaration including its owned details. For a missing family use its numbered section and compact sibling order. Keep introductory prose and subsequent editorial material in place. Refuse uncertain boundaries and occupied placeholder families. Render one declaration per operation, indent relative AC bodies once and preserve adjacent line endings and terminal newline policy.
- M04.TASK03: Compare the complete candidate with the intended effects.
  Apply DEC-07 in `internal/spec`. Account for untouched bytes and shifted locations. Reinspect the candidate in the same context as `requirements check`. Permit only expected new edges and changes to existing reverse links. Reject unowned material, global definitions, new diagnostics and incomplete touched items. Preserve unrelated pre-existing gaps. Generate the ordered change list, final locations, alias map and both digests.

#### M04 Validations

- M04.VAL01 (AC-04, AC-05, AC-07): Verify IDs, exact sections and resolved links.
  Run `scripts/go-test-nonempty.sh TestRequirementsAdd -count=1 -run '^TestRequirementsAdd$' ./internal/spec`. Compare the four-item example byte for byte. Include forward aliases, a real FR-13, missing FR-12, fenced FR-28, FR-99 to FR-100, collisions and overflow. Exercise Portuguese compact G before NG and FR before NFR with CRLF and quoted literals. Include the insertion of an NG alongside a G and unrelated prose.
- M04.VAL02 (AC-06, AC-12, AC-20, AC-21): Reinspect complex bodies and all surrounding meaning.
  Run `scripts/go-test-nonempty.sh TestRequirementsCandidate -count=1 -run '^TestRequirementsCandidate$' ./internal/spec`. Exercise both action pairs, But and both rows in the guide, the two scenarios and 19 steps of the UI fixture, constraints and notes. Reject a mismatched column, hidden second declaration, unclaimed tail or global definition. Complete only the missing AC and preserve choice, research and risk references. Verify that G-01 is resolved in the new report even when the partial projection hid it, and the base report stays unchanged.
- M04.VAL03 (AC-03, AC-08): Refuse an invalid final link or occupied placeholder.
  Run `scripts/go-test-nonempty.sh TestRequirementsLinks -count=1 -run '^TestRequirementsLinks$' ./internal/spec`. Check all three AC-08 rows at operation 1, field `covers`. Exercise absent targets, reused names, forward references to the wrong kind, placeholders and duplicate references after resolution. No failed batch yields a publishable prefix.

#### M04 Closure criteria

- M04.CLOSE01: Demonstrate exact candidate bytes and traceability for both draft shapes.
  Compare expected blocks, links and diagnostics using independent fixtures. No new disk write entry point is needed in this milestone.

### M05: Correct prose and one example cell precisely

#### M05 Tasks

- M05.TASK01: Restrict prose replacement to a unique editable source position.
  Enumerate the physical spans in FR-10. Count overlapping literal matches. Refuse cross-line edits, protected metadata, editorial notes, Markdown syntax, code and any part of Examples. Check surrounding inline meaning after replacement. Protect table headers, separators and data embedded in a rule, including those in a first paragraph. Apply choice protection to both operations even when the file is pending.
- M05.TASK02: Resolve a whole example cell by the requested mode.
  Share `criteria.go` title, column and data parsing. Match one outline in the selected AC before any column lookup. For `where` require one other column, a unique row independent of `old` and an exact old-value match there. Otherwise require a unique whole value in the named column. Reject padded inputs, pipes, syntax, no-ops and ambiguity. Return FR-13 reasons and the failing field. Show the actual selector and complete original row with column names.
- M05.TASK03: Combine corrections and additions without retargeting.
  Reject multiple corrections to one existing ID. Verify ordered examples, coverage and exact non-target bytes before reporting a mixed candidate. Supply a property or fuzz test that reconstructs the original by undoing just the expected change and detects a changed neighbor or reordered row.

#### M05 Validations

- M05.VAL01 (AC-10, AC-16, AC-19, AC-20): Exercise the literal boundary and authority checks.
  Run `scripts/go-test-nonempty.sh TestRequirementsProse -count=1 -run '^TestRequirementsProse$' ./internal/spec`. Cover every unsafe operation in AC-10 including overlaps, provenance and activating a reference definition. Verify the FR-03 correction after a goal insertion. Refuse both protected targets in AC-19 with their choice IDs. Recreate the `Deadline | Noon` example from `scope_tables` in `scripts/ui-specs.sh`. Refuse edits to its header, separator and data through prose, and include a positive opening paragraph without a table.
- M05.VAL02 (AC-09, AC-23, AC-24): Verify positive selectors against similar examples.
  Run `scripts/go-test-nonempty.sh TestRequirementsCell -count=1 -run '^TestRequirementsCell$' ./internal/spec`. Retain all five links and eight rows of the scope example. Exercise the prefix and CRLF, duplicate values across ACs and outlines, repeated parsed titles with disjoint columns, and two valid keys with the same reason. Check the complete preview row. Deliberately drop, duplicate or retarget an unrelated row or link and require the preservation check to fail.
- M05.VAL03 (AC-25, AC-28): Test every failed lookup and the shifted-table batch.
  Run `scripts/go-test-nonempty.sh TestRequirementsCellBatch -count=1 -run '^TestRequirementsCellBatch$' ./internal/spec`. Check all semantic AC-25 cases including duplicate keys where only one reason matches. Preserve the original key and shifted result location. Reject two edits to one AC as `duplicate_target`. M06 checks the full wire matrix including malformed fields.

#### M05 Closure criteria

- M05.CLOSE01: Confirm the three operations share one candidate verifier.
  Verify no fallback from a row key to a value, no table edit through prose and no second interpretation of the outline grammar.

### M06: Publish the reviewed bytes and expose the candidate command

#### M06 Tasks

- M06.TASK01: Guard a single replacement of requirements.md.
  Implement DEC-08 through `internal/spec/edit.go` and the confined file primitives. Hold no lock while collecting input or printing output. Compare base before resolving a changed target. Rebuild both preview and publication from current inspection. Verify all guards under the lock and preserve permissions. Ensure failed verification cleans up only the writer's own temporary file. Extend the confined primitive in `internal/safefs/safefs.go`, with no change to its package dependencies. Test the race after staging with a deterministic barrier.
- M06.TASK02: Register the complete action and document it in local help.
  Extend `internal/cli/records.go` only for requirements. The command tree drives `version --json` in `version.go`. Make the new capability mean the complete FR-01 surface. Cover both reads, every example form, limits, allowed fields, refusals, the dated ID and recovery. Keep help as text. Use `report.go` for human results and the FR-12 structure for JSON.
- M06.TASK03: Preserve the outcome across output failures.
  Provide the FR-13 reason mapping, mode, offending item, field and zero-based index when known. Distinguish usage from operational refusal. Check writes and short writes. Avoid appending an error envelope to a started response in `execute`. Use `publication_unknown` only if a genuinely uncertain outcome can still be reported. A broken pipe can leave the client with no response. Do not roll back or automatically retry.

#### M06 Validations

- M06.VAL01 (AC-01, AC-03, AC-04, AC-07, AC-09, AC-16, AC-21, AC-23, AC-24, AC-28): Exercise the real command from read through verification.
  Run `scripts/go-test-nonempty.sh TestRequirementsEdit -count=1 -run '^TestRequirementsEdit$' ./internal/cli`. Check discovery and execute the local examples on fresh fixtures. Compare text and JSON previews, unchanged tree after preview, exactly one replacement, expected ID map, exact diff, links, line numbers, modes and matching check digest. Publish both positive value-only AC-23 cases and the keyed AC-24 change with equal neighboring reasons. Compare every byte to the expected document. Require both partial and recognized outcomes. Reject a second correction on the same item.
- M06.VAL02 (AC-08, AC-10, AC-11, AC-12, AC-15, AC-18, AC-19, AC-25, AC-29): Assert machine-readable refusals and an untouched project.
  Run `scripts/go-test-nonempty.sh TestRequirementsRefusal -count=1 -run '^TestRequirementsRefusal$' ./internal/cli`. Drive every AC-08 and AC-25 row through the command. Verify all three exit classes, one JSON value on working stdout even for early flag errors, check's existing failure report and no ANSI. Change a valid link after preview, omit or combine mode flags, swap a slug's dated owner with identical bytes, supply a corrupt final item and exceed the encoded output limit. Check every file and directory entry for side effects. Include placeholder, choice, unsafe path, invalid source encoding and lifecycle refusals. Test explicit `-C` on an unadopted project. Remove or invalidate the manifest between preview and publication. Valid file digests cannot bypass adoption.
- M06.VAL03 (AC-11, AC-13, AC-18, AC-26, AC-28): Exercise filesystem guards and isolation under contention.
  Run `scripts/go-test-nonempty.sh TestRequirementsPublication -count=1 -race -run '^TestRequirementsPublication$' ./internal/cli`. Run two writers against one base. Observe only complete old or new records. Verify a single winner and a conflict or lock refusal. Change a non-target row before the base comparison. Intervene before rename with a new execution file, research edit, symlink, same-byte inode replacement or chmod from 0644 to 0600. Each refusal preserves the peer's state. Check stalled stdin does not hold the lock. Prove a changed project manifest after inspection also prevents replacement.
- M06.VAL04 (AC-14, AC-15, AC-27, AC-30): Distinguish failure before publication from loss of the reply.
  Run `scripts/go-test-nonempty.sh TestRequirementsDelivery -count=1 -run '^TestRequirementsDelivery$' ./internal/cli`. Exercise real child processes with controlled pipes and independently observe termination and bytes. Interrupt an incomplete request before writing, close the output reader after replacement and force a short write. Verify no duplicate output, rollback or later check masking the writer's status. Compare the indistinguishable rival histories of AC-27. Use test-only synchronization around the first response write. Observe child exit or signal through `Wait` separately from the client's receipt and the checker.
- M06.VAL05 (AC-04, AC-13, AC-18): Verify the staged bytes as well as the destination.
  Run `scripts/go-test-nonempty.sh TestGuardRunsAfterStaging -count=1 -run '^TestGuardRunsAfterStaging$' ./internal/safefs`. Extend that test to change staged contents, mode or identity during verification. Refuse a same-length edit and a same-byte substitution. Preserve the destination, the peer's replacement and existing link and create semantics.

#### M06 Closure criteria

- M06.CLOSE01: Confirm the public command inventory and writer isolation.
  Run `make build-go` and `make lint`. Inspect `bin/faber version --json` and `bin/faber requirements edit --help`. Rerun existing guarded batch, lock, staging, output ordering and record grammar tests via `make test-short`. Preserve all unrelated commands and keep this build local.

### M07: Verify agent recovery and the human reading experience

#### M07 Tasks

- M07.TASK01: Teach the opt-in sequence without changing the default workflow.
  Make the candidate skill check capabilities first, pin the same project and dated ID, inspect the relevant items, confirm authority and compare every requested family, link, selector and actual row. Keep one immutable request, both digests and the complete preview. The small example in requirements uses `jq --argjson`. For operator guidance feed large JSON documents via streams or protected descriptors, keeping full previews out of argument lists and environment variables. Capture the original writer status before any other command. Require matching response identity, state and changes, then a fresh item read and check at the same revision.
- M07.TASK02: Exercise each recovery decision with observable agent behavior.
  Use disposable projects, a real shell and fresh coding agents. Script the peer and communication events separately from the operator. Retain the preview, actual process status, exact before and after bytes, all intervening writes, fresh reads, check and explicit operator conclusion. Compare observed effects individually. Require an owner decision on partial survival, competing meaning or uncertain authority. Follow FR-18 and FR-19 when the writer outlives the client. Hold the project lock externally and synchronize the child at acquisition with a deterministic test barrier. Simulate client timeout independently, preserve the live child, observe the pending conclusion, release the lock and resume the child. Require exactly one publication, observed termination and a fresh reconciliation. An actual lock refusal after the 500 ms wait is a separate case. Neither sending a signal nor sleeping proves termination.
- M07.TASK03: Synchronize the local guide, ADR and managed assets.
  Complete section 3 using the local candidate. Update relevant help, worked examples, portable copies and digests together. Include a direct editing path and partial check example. Extend `scripts/ui-specs.sh` and `scripts/test-ui.sh` with a temporary project prepared through the new CLI. Preserve the original UI read-only boundary.

#### M07 Validations

- M07.VAL01 (AC-01, AC-14, AC-15, AC-22, AC-30): Verify discovery and reconciliation in the agent's shell.
  Run `make build-go` and `bin/faber -C "$project" requirements check "$id" --json` for each inspected revision using the fixture project and dated ID. Exercise a baseline binary missing the capability, partial publication, contradictory response, a different check identity and a child still holding or waiting for the lock. Require no unsupported call, duplicate write or premature success. Exercise a valid response above 128 KiB and a contradictory one of the same size in the actual shell example. Verify absence before a new proposal, recognize a surviving linked addition after an unrelated edit, and stop if only its FR survives.
- M07.VAL02 (AC-14, AC-24, AC-26, AC-27, AC-29, AC-30): Challenge intent and recovery with independent operators.
  Run `bin/faber -C "$project" requirements show "$id" --item "$item" --json` and the same revision check in each fixture. Require the agent to withhold the wrong valid key, then review and publish the correct keyed row and compare all bytes. Separately test dropped `where` with identical bytes, a changed destination and a known revert. After a reorder require fresh preview, two updated guards and preservation of the peer change. After a moved old value, conflicting cell, indistinguishable histories, possible revert or uncertain child termination require the specified stop. Verify the submitted commands and the final conclusion against the independent journal. A green structural check alone earns no credit.
- M07.VAL03 (AC-01, AC-02, AC-09, AC-21, AC-22): Verify installed examples, UI Read and source fidelity.
  Run `make docs-check`, `make test-upgrade` and `make test-ui`. Verify the changed cell in Read, the original neighboring rows, links and exact source bytes. Test the missing capability path and prevent unsupported examples from being presented as the default. Check managed asset identity and portable guidance with `make test-short`.

#### M07 Closure criteria

- M07.CLOSE01: Verify the local documentation, adoption boundary and recovery decisions.
  Run `make docs-serve` and `make test-adr` against that server. Confirm the proposed ADR is reachable. Require witnessed operator behavior for both fresh proposals and explicit stops. Check DEC-09 and DEC-10 separately from any future adoption decision.

### M08: Compare the candidate with equally protected alternatives

#### M08 Tasks

- M08.TASK01: Freeze the study protocol before assigning held-out tasks.
  Record the protocol and comparison scope in the milestone evidence before observing results. Enumerate the complete task × variant × repetition matrix, available token counters and total budget. Under DEC-10 screen 180 sessions across nine tasks, five variants, two local models and two shells. Only if controls work and data are reliable, complete 20 paired cases per task and variant, up to 900 sessions including screening. Name the model configurations, shell versions, randomized paired order, repetitions, limits, first-attempt and final semantic measures, failure handling and minimum improvement per task. Apply DEC-10 per task against the best productive safe control. Require at least equal final success and either a gain of at least 10 percentage points on the first attempt or a tie with at least 20% lower median total tokens including retries. A recommendation still requires separate owner acceptance for adoption.
- M08.TASK02: Prove the controls can do the same work before measuring them.
  In disposable projects exercise the candidate, explicit-ID Markdown input, action-first and family-first controls with a shared batch action, plus direct Markdown editing of a copy with review and guarded publication. Reuse identical focused reads and equivalent complete examples. Rehearse every task on separate inputs. Require a productive safe Markdown control for each task, including deliberate refusals, recovery, stale-base checks, result binding and all-or-nothing replacement. Never substitute an unconditional editor for a missing safe control. Keep unconditional editor saves separate. Hold the base and result guards, examples, operation granularity and fault schedule constant across contenders. Keep comparison tooling out of shipped code. Use [REF-13](research.md) through [REF-17](research.md) for reproducible case definitions.
- M08.TASK03: Run fresh, independent sessions and review per-task results.
  Pair held-out fixtures for single and linked additions, each cell selector, mixed changes, an invalid last entry, cold discovery, contention and lost responses. Do not supply target IDs or hidden guidance. Trigger controlled faults only after a valid proposal reaches the intended boundary. Keep unexposed assignments in totals and report exposure separately. Credit recovery only if the operator rereads, checks the same revision, compares the intended effects and gives an explicit conclusion supported by the journal. Capture all attempts, including repaired mistakes, refusals and retries. Record prompt, model, shell, calls, elapsed time and tokens by task alongside observed bytes, links and side effects. Have a domain specialist and a skeptic inspect the evidence and dissent.

#### M08 Validations

- M08.VAL01 (AC-17): Compare actual agent behavior and deliberate recovery.
  Build the measured revision with `make build-go`. For every assignment retain `bin/faber -C "$project" requirements show "$id"` and `bin/faber -C "$project" requirements check "$id" --json` at the final revision, plus the independent publication journal. Compare every attempted write against predeclared bytes or allowed outcomes. Verify successful corrections and justified stops separately. A correct file at turn exhaustion or an evaluator's own check cannot count as operator recovery. A command count cannot replace tokens. A single unintended publication disqualifies that variant across tasks even after repair. Missing productive controls, measurements or inconsistent results leave the recommendation inconclusive.

#### M08 Closure criteria

- M08.CLOSE01: Record what the comparison supports and where it falls short.
  Keep M08 and AC-17 open until the actual paired study and independent assessment exist with the required measurements. If a productive control, exposure, counters or resources are missing, record the specific gap and retain the verified M01–M07 results separately. An inconclusive completed study can document uncertainty. A rehearsal, an earlier pilot or green unit tests cannot stand in for the study. No recommendation changes the default in this delivery.

## 6. Final Integrated Validation

### Local

- FINAL01: Revalidate all criteria against the final candidate.
  Run `make ci-fast`, `make test-upgrade`, `make test-ui` and `make fuzz FUZZ_TIME=15s`. Require the new fuzz targets in the run list. Repeat affected operator checks after the last relevant edit. Compare Markdown, the CLI and UI on disposable projects and verify unchanged historical files and pins.
- FINAL02: Audit scope, documentation and recorded evidence.
  Run `bin/faber status "$spec" --json`, `bin/faber requirements check "$spec"`, `bin/faber research check "$spec"`, `bin/faber plan check "$spec"` and `bin/faber execution check "$spec"`. Inspect each AC against its validations, evidence and negative cases. Verify the three answers and confirmed amendment, inspect the diff and run `git diff --check`. Keep any unverified work open for independent implementation review.

### Agent evaluation

- FINAL03: Verify the study covers the measured interface revision.
  Check the paired task inventory, comparison conditions, all write histories, counters and independent conclusions against AC-17. Distinguish observed evidence from a future owner decision. No local check establishes remote CI, installation on the owner's machine, publication or deployment.
