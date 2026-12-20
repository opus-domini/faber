<!-- faber:requirements v6 -->
# Requirements — systematize record authoring

> Record · en · `specs/2026-12/19-systematize-record-authoring/requirements.md`
> Track: architectural
> Decision: The owner approved the scope including DEC-03 and DEC-04 on 2026-12-19.

## 1. Summary and Problem

An engineer asks an agent to add one expected consequence of a change and link it to the affected rule. A teammate reads the spec a week later and wants to know which task addresses that consequence. Today both people have to recognize the same sentence in different parts of the record. Moving a paragraph can break the only useful reference to it.

Give the consequence its own ID. Let the CLI put it in the right section, preserve its neighbors and check its links. Show the result as ordinary Markdown and let the reader follow those same links in Faber UI. Show where the plan still lacks a response. Let readers follow a task to its evidence before calling the work complete.

Apply that division of work throughout the eight skills. A person or agent supplies the content and makes judgments within their authority. Go owns the repeated work of locating, formatting, validating, publishing and reconciling it. Start with requirements, including safe editing and removal. Then apply the same rules to research, planning, execution and independent review. The docs, preview and challenge skills keep their own boundaries.

Convert all existing Faber specs in the first release of the new format. Each operation needs its own approval before a skill can recommend it by default. For example, an agent could use the CLI to add an impact while the team still tests removal.

## 2. Current Context (Repository Evidence)

### What can already be done

At `310393e`, `spec new` creates a dated draft. The [authoring pilot](../18-author-requirements-with-agents/requirements.md) lets an agent add G, NG, FR, NFR and AC declarations and correct exact text or one example cell. In the [pilot comparison](../18-author-requirements-with-agents/research.md#results-of-all-900-sessions), agents using JSON made the right first move on 179 of 180 requests. Only 154 final answers met the evidence standard. The editor remains opt-in. Keep the pilot’s measurements and decision separate from this proposal.

The 14 specs preceding this draft contain 12 full and two compact requirements records, one research report and 14 plans, execution histories and reviews. At that revision all 14 execution histories pin the exact bytes of their requirements and plan. The conversion must account for those 28 references and any others present at the time of conversion. Three examples show why a single insertion rule would fail.

| Existing record | What a reader sees | What a writer must preserve |
| --- | --- | --- |
| [Serve the interface](../15-serve-spec-interface/requirements.md) | Seven areas in section 8, from an ADR to the release | Several consequences for one change |
| [Portal palette](../14-portal-diagram-palette/requirements.md) | What changes and which interfaces stay the same | An explicit statement of stability |
| [Teach the workflow](../13-teach-engineering-workflow/requirements.md) and [verify installed commands](../19-verify-installed-skill-commands/requirements.md) | A risk and a decision in one compact section, or a paragraph ending the file | Existing order and a genuine end-of-file boundary |

`internal/spec/requirements_add.go` derives the next number from the highest current declaration. Removing that declaration would allow the same ID to mean something else. Its section calculation groups compact families in pairs. Appending a sixth family would put impacts in section 3, among the criteria. The focused index also cannot return the risk that the compact workflow already contains.

### What still depends on the author

The installed workflow tests in `internal/cli/skills_test.go` write completed records, proposal files and an ADR directly to exercise later commands. In `internal/spec/review.go` an incomplete evaluation deliberately withholds authoritative decisions and results. A draft editor needs a way to inspect proposed results without changing that rule. Execution already has a useful model in `execution record`, which updates evidence and marks together.

| Skill | What the human or agent supplies | What Go should handle |
| --- | --- | --- |
| Requirements | Outcome, rule, consequence, scope or decision | Typed edits, links, exact placement and safe retirement |
| Research | Question, relevant source, interpretation and limits | REF identity, register, citations and named sections |
| Plan | Design, sequence and how to validate it | Milestones, grouped items, links, final checks and scope pins |
| Execution | What ran, what happened and why work reopened | Ordered events, current marks, evidence and corrections |
| Review | Independent analysis and verdict for this revision | Pending results, finding history, completion and index |
| Docs | Rationale and intended documentation changes | ADR fields and explicit catalog and navigation changes |
| Preview | A disposable design when requested | Safe location, notice and validation |
| Challenge | Dissent, trade-offs and a recommendation | A checked handoff to the author without new write privileges |

A stable ID is useful when another entry can point at the subject. The problem statement needs a named section. An example row needs a key within its outline. A finding needs the same identity across rounds and a separate decision in each round. Assigning an ID to every paragraph would obscure those distinctions.

### Where transcription fails

In [a separate handoff](../18-author-requirements-with-agents/research.md#handing-a-proposal-to-a-new-session) outside the 900-session comparison, a peer reordered two rows and edited the neighboring value. The agent correctly identified the key, checked the new revision and generated the right preview. It then copied 63 of the result digest’s 64 hexadecimal characters. The CLI refused the operation and the requested change was still missing. A second client completed the same task. In separate copies the original argument reproduced the refusal and the reviewed digest produced the exact result.

A person should be able to say “apply the proposal I reviewed.” The CLI must preserve the binding to that review even when another proposal could produce identical Markdown.

### What counts as a match

An owner might authorize one addition in a specified draft and exclude creation of a new spec. Fix that scope separately before the writer prepares its proposal. A caller or a prior human decision can supply those constraints. Show where they came from and carry their identity through review, publication and reconciliation. The CLI can detect a mismatch between the constraints and the proposed effects. It cannot detect two consistent misinterpretations of the same conversation.

In the [UI requirements](../15-serve-spec-interface/requirements.md), `FR-01` adds `faber ui` and `FR-05` retires `faber preview render`. A new draft could describe this change for command users as one impact. [M01.TASK04 and M01.TASK07](../15-serve-spec-interface/plan.md#m01-tasks) would point to it from the command and the skill. [EV-001](../15-serve-spec-interface/execution.md#ev-001) records the work on both. The old files have no such impact ID. The example illustrates the proposed links without changing their history.

A task in the plan can name an impact in approved requirements. Its author writes the forward reference once. A reader can then discover the task from the impact without modifying either the approved text or its execution pin. The examples in section 8 give each impact its source rules.

## 3. Goals

- G-01: Let an agent state the intended change once. Let Go locate the right passage, allocate IDs, format the record and verify the result.

- G-02: Let a person read a coherent document in an ordinary Markdown viewer and follow the same facts in Faber UI.

- G-03: Give each expected consequence a stable address so the team can trace a rule to its impact and a planned response.

- G-04: Protect authorship, existing links, concurrent work, decisions and the distinction between a proposal and evidence.

- G-05: Give each of the eight skills a tested command for every mechanical step within its authority.

## 4. Out of Scope (Non-Goals)

- NG-01: No change to the pilot’s workload, scores or adoption decision. A new command is not evidence of an improvement.

- NG-02: No inference of intent, approval, test results, severity, review verdict or architectural rationale from structure, nearby words or a model.

- NG-03: No general patch language, line-number writes, blind retries, cascading deletes, global renumbering or writes through Faber UI.

- NG-04: No changes to completed records beyond the verified one-time conversion of their format and affected pins. No invented facts, automatic conversion on read, backward compatibility or updates to other repositories.

- NG-05: No background service, database, second source of truth or requirement that a human install Faber to read or edit Markdown.

## 5. Functional Requirements

- FR-01 (G-01, G-05): Keep commands under the record or activity they operate on. Advertise supported operations and selectors through machine-readable capabilities. An installed skill must confirm them before invoking a project action that needs them. Report missing support and stop. Help text alone cannot authorize a call.

- FR-02 (G-02, G-04): Resolve the adopted project and one dated spec before editing. Offer an index and focused reads for items, named sections and fields. Return exact text, location, record identity, digest, incoming and outgoing typed links, edit eligibility and reasons. Distinguish missing, incomplete, ambiguous and protected targets. Show incomplete drafts without treating their contents as settled.

- FR-03 (G-01, G-05): Accept one operation or a batch through the same typed JSON input on stdin. Specify the operation, family, parent, expected old value where applicable, new content and permitted relationships. Resolve local names to generated IDs within the batch. Reject unknown fields, incompatible targets, ambiguous selectors and overlapping changes as a unit.

- FR-04 (G-04, G-02): Keep IDs through corrections and reordering. Compare suffixes numerically. Allocate above every live or retired suffix within its namespace, including decisions shared by requirements and plan. Keep a visible Markdown reservation for each removed public ID. Reservations cannot satisfy a link or count as active work.

- FR-05 (G-01, G-02): Give narrative fields such as problem, context, comparison and rationale stable section names. Set or clear eligible content by name and exact prior value. Let the author set a pending draft’s track after research. Reject hidden declarations, extra headings and edits to generated fields through prose.

- FR-06 (G-01, G-04): Add, correct and remove eligible goals, exclusions, rules and criteria in a pending draft. Manage explicit links by relation and direction. Select an individual scenario, step, example or cell under its criterion unambiguously with the expected value. Keep a named key even if a value happens to be unique.

- FR-07 (G-03, G-02): Give each citable consequence one spec-local IMP ID, optional short area, authored text and optional explicit FR or NFR sources. Support adding, correcting, reordering, linking and retiring impacts. A deliberate statement of stability can be an impact. Allow an explicit reason for no impacts in place of declarations. Leave an empty area incomplete.

- FR-08 (G-03, G-01): Manage impacts in full section 8 and compact section 4. In compact records keep them before the first risk or choice group, including a section ending in prose at end of file. Preserve accompanying prose. Reject real declarations in the wrong location. Ignore examples, quotes, inline references and other fields named Impact.

- FR-09 (G-03, G-02): Allow Affects and Changes to target impacts. A plan task may explicitly address several impacts and multiple tasks may address one impact. Derive reverse links from the declarations. Only a complete valid plan can show a confirmed lack of response. This relation carries no validation, progress, approval or acceptance coverage.

- FR-10 (G-01, G-04): Edit risks and their individual mitigations and checks without replacing sibling responses. Keep the response under its risk, with its own text and type-checked targets. Preserve risks without a response. Distinguish two similar responses or refuse the edit.

- FR-11 (G-04, G-01): Manage questions, answers, deferrals, decisions and amendments with explicit actors, dates, scope and provenance as required by each transition. Preserve prior decisions by supersession. Keep authorization, proposed terms, confirmation and downstream approval effects distinct. Recording a human decision requires an explicit instruction with its source.

- FR-12 (G-04): Before unlinking or removing a draft item inspect all incoming edges, governing choices and phase restrictions. Return every known blocker. Allow explicitly requested unlink and removal together only within the same record when both are permitted. A batch cannot bypass a decision, protected question, historical reference, plan or uncertain dependency.

- FR-13 (G-05, G-01): Manage the research question, reference register, comparison and recommendation. Complete an initial reference slot or allocate a new REF ID. Preserve source, revision or date, claim and limitation. Protect cited sources from removal. Leave materials under the research workspace untouched by record edits.

- FR-14 (G-05, G-03): Let an author fill the plan’s named sections, decisions, milestones, grouped tasks, validations, closure criteria and final checks. Preserve scope, criterion links and separate impact responses. Complete or replace template placeholders deliberately. An initial edit may leave gaps and must report them. Never turn a declaration into a mark.

- FR-15 (G-05, G-04): Use execution commands to start from verified pins and to record completion, reopening, observation and correction. Generate event IDs, checklist state, evidence placement and indexes from each accepted operation. Execution commands must preserve prior events and both pinned baselines. Corrections cite the original event. Preserve finding links across repairs.

- FR-16 (G-05, G-04): Let the reviewer manage pending findings, per-criterion results, decisions, evidence, revision and verdict. Address each result or decision by evaluation and subject. Regenerate the index with the write. An incomplete round cannot close a finding or displace the latest complete verdict. Reassessment preserves earlier rounds.

- FR-17 (G-05, G-02): Give the docs skill commands to maintain explicit ADR fields, relationships, catalog entries and named navigation links in authorized files. Keep the four-digit ADR namespace separate from spec decisions. Preserve team prose and unrelated links. Report each affected path and reconcile any partial multi-file outcome.

- FR-18 (G-05, G-04): Keep the preview skill read-only on records. Let the CLI prepare and verify only a disposable mockup location and its required notice when a mockup is requested. Keep challenge read-only. Return the challenge summary to the authorized author for inclusion through a named field of the existing record or ADR.

- FR-19 (G-01, G-04): Compare proposed effects with a separate scope fixed before preparing the operation. Carry its identity and source, destination, required and permitted effects and exclusions. Reject discrepancies. Preview selectors, IDs, link and text changes, generated material, exact byte differences and expected checks. Return the complete proposal without writing. Save a private copy only on explicit request where authorized.

- FR-20 (G-04): Publish from the exact reviewed proposal without retyping digests or reconstructing input. Bind scope, project, record, dated spec where applicable, selectors, input, base, dependencies and result. Reinspect under the write guard. Refuse changed proposals even when the same bytes would result. Publish at most once per attempt and return an identifiable receipt.

- FR-21 (G-04, G-01): After interruption distinguish known writer status, receipt consistency and current effects. Reconcile from the returned or saved proposal. Report each effect, link and check at one revision. State what cannot be verified when the proposal is lost. Preserve conflicting or uncertain work for a decision. Never replay automatically.

- FR-22 (G-02, G-03): Expose recognized impacts, relationships, explicit absences, retired IDs and diagnostics in the CLI and read-only UI. In Read, align the ID, text and links with the surrounding requirements. Name the relationship on hover and keyboard focus. Show both directions in Trace even for an impact without an acceptance criterion. Keep exact source navigation and explain any unavailable projection.

- FR-23 (G-05): Give all eight installed skills complete, tested invocations for the operations they own. Let the agent supply meaning, examine outcomes and stop at authority boundaries. Let Go handle formatting, saved proposals, validation, reconciliation and generated indexes. Remove manual recipes for supported mechanics as the approved interface takes their place.

- FR-24 (G-04, G-05): Expose allowed operations by role and phase. Require explicit approval of the exact scope and plan before advancing past each gate. Amendments to an approved baseline require authorization and renewed approval of affected work. Creation of `execution.md` freezes both baselines even before the first event. Later scope or design changes need a new spec. Only the one-time format conversion can update a pin for equivalent content.

- FR-25 (G-01, G-05): Maintain a tested operation matrix by skill, record, field and phase. Cover creation, completion, correction, relationship changes, reordering, removal and lifecycle transitions. Give each applicable case a command and each prohibition a reason. Keep computed fields derived. Return a clear diagnostic on formats outside the active contract.

- FR-26 (G-03, G-04): Convert every affected record in this repository to the new grammar in this delivery, including completed specs and this spec. Map explicit consequences to stable impact IDs in both record shapes. Preserve qualifications and uncertainty. Ship only the new grammar. Reject the previous format in normal commands and the UI without interpreting or rewriting it.

- FR-27 (G-05, G-04): Adopt each operation independently. Require zero unintended writes, correct recovery and accurate reports in every tested environment, an independent review and the owner’s explicit acceptance for that operation. A failing or unevaluated operation keeps its previous guidance. Approval never transfers to another operation in the same skill.

## 6. Non-Functional Requirements and Invariants

- NFR-01 (G-04): Reject unsafe paths, aliases and unsupported file modes before publication. Keep project data inside its permitted roots and private proposal data outside version control. Honor workspace exclusions. A failed single-record publication must leave either the original or the exact reviewed file, with permissions preserved.

- NFR-02 (G-02, G-04): Preserve all untouched bytes, including non-ASCII text, line endings, code examples, heading order and neighboring lists. Keep structural keywords stable across content languages. A reader can identify the subject, link direction and unresolved state without color, scripts or hidden metadata.

- NFR-03 (G-04): Serialize cooperating writers in a deterministic order. Recheck all relevant record digests and absent paths before committing. Detect observed outside interference, report the limit of coordination with external editors and never infer authorship from matching bytes.

- NFR-04 (G-01): Expose versioned input, output and recovery limits, and actionable text and JSON diagnostics. Refuse a change whose full review or reconciliation would exceed a limit before writing. Keep untrusted content inert and private content out of unrelated diagnostics.

- NFR-05 (G-05, G-04): Verify portable installed copies and actual commands in disposable repositories. Assess the operator’s decision separately from the resulting file, including failures and retries. Require independent review and explicit owner acceptance before recommending a new default. Keep comparison evidence separate from deterministic contract tests.

- NFR-06 (G-04): Preserve recoverable originals and verify all existing execution pins before conversion. Account for every changed passage, ID and link against its source. Require independent comparison of the mapping before updating affected pins. Keep the original and resulting digests traceable. Never change historical judgments or invent a relationship or reason for absence.

## 7. Acceptance Criteria

- AC-01 (FR-01, FR-23): Stop on an older installation
  - Given the installed version advertises reads and an editor but lacks the requested action
  - When an agent is asked to remove one draft impact
  - Then it reports the missing action before invoking a new selector or writer
  - And the record, installed files and workspace are unchanged

- AC-02 (FR-02): Inspect one impact from either end
  - Given two specs share a slug and only the selected dated spec links a rule to an impact
  - When I inspect that impact by its dated identity
  - Then I see its text, line range, digest, source rule and incoming task, with each relation named
  - When I follow the rule back to the impact
  - Then the ID and record digest match
  - But an ambiguous slug, missing item and incomplete item produce distinct diagnostics

- AC-03 (FR-03, FR-06): Add a linked draft without assigning numbers
  - Given a pending full draft and a pending compact draft
  - When I request a goal, a rule supporting it, a criterion covering the rule and an impact sourced from it in each draft
  - Then each preview assigns four IDs and shows exactly the three declared links
  - When I publish each reviewed proposal
  - Then the four declarations occupy their correct sections and each check reports any remaining gaps
  - But an unknown local name in the last operation prevents the entire batch from being saved

- AC-04 (FR-04, FR-12): Retire the highest ID without leaving a live declaration
  - Given the active impacts are IMP-02 and IMP-07 and the latter is unreferenced and editable
  - When I remove IMP-07 and inspect a checkout without proposal files
  - Then only IMP-02 is active and the reservation for IMP-07 is visible
  - When I add an impact
  - Then it receives IMP-08
  - But IMP-007 collides with the reserved suffix and a link to IMP-07 cannot resolve to a live item

- AC-05 (FR-05, NFR-02): Edit a narrative section as prose
  - Given a Portuguese draft with CRLF line endings, a problem statement and the same phrase inside a code sample
  - When I replace only the problem statement by section name and exact prior text
  - Then the new paragraphs are readable and every unrelated byte survives
  - But a stale old value, an additional real section heading or an attempt to edit the generated index through prose leaves the file unchanged

- AC-06 (FR-06, NFR-02): Keep the intended example
  - Given two scenarios and a table in which the keys NG-1 and NG-10a have the same explanation
  - When I correct only the explanation for NG-1 in the named outline
  - Then the preview and the saved file retain the key, the other row and the other scenario
  - But a repeated key, a conflicting edit to the same cell or a missing parent prevents publication

- AC-07 (FR-07, FR-08, NFR-02): Place an impact without disturbing the document

  #### Scenario Outline: Distinguish the two record shapes

  - Given a pending <shape> record with <neighbor>
  - When I add one impact stating that the CLI stays unchanged
  - Then its ID and statement appear exactly once in <position>
  - And all existing text retains its order and bytes

  ##### Examples:

  | shape | neighbor | position |
  | --- | --- | --- |
  | full | seven area descriptions | section 8 before section 9 |
  | compact | a risk followed by a decision | section 4 before the risk |
  | compact | one paragraph and no trailing newline | section 4 after that paragraph |

- AC-08 (FR-07, FR-08, FR-02): Distinguish absence from a missing answer
  - Given an empty impacts area, a question with an Impact field and a fenced example containing IMP-01
  - When I inspect the draft
  - Then no live impact is reported and the area is incomplete
  - When I record an explicit reason for expecting no impact
  - Then the reason is visible and no ID is invented
  - But mixing that reason with a live impact, duplicating an ID or declaring one in Goals fails the check

- AC-09 (FR-09, FR-11, FR-22): Follow the planned response without manufacturing progress
  - Given a decision affects IMP-03 and a complete plan has two tasks addressing it while IMP-04 has no response
  - When I follow the links from the impact and from each task
  - Then I see both tasks for IMP-03 and no planned response for IMP-04
  - And the approved requirements bytes, coverage counts, validation results and execution marks are unchanged
  - But a validation naming an impact instead of a criterion is rejected

- AC-10 (FR-10, FR-06): Manage one mitigation at a time
  - Given two mitigations point at different rules and a check cites an acceptance criterion under one risk
  - When I correct the first mitigation and explicitly unlink only its rule
  - Then the second mitigation and the check keep their exact text and links
  - But an ambiguous response selector or an attempt to use a goal as a check target publishes nothing

- AC-11 (FR-11, FR-04, FR-12): Preserve decision history across records
  - Given a deferred question with a revisit condition and the highest decision ID in the plan
  - When an authorized author records a superseding decision with its actor, date and source
  - Then the new ID is distinct across both records and the prior decision remains readable
  - And a related amendment stays pending until the owner explicitly confirms it
  - But an edit to a protected target or an attempt to replace a decision in place is refused

- AC-12 (FR-12, FR-02): Explain why the requested deletion is unsafe
  - Given a requirement is covered by a criterion and cited by a governing decision
  - When I request removal of the requirement
  - Then the refusal lists both inbound relations and preserves all records
  - But an unreadable potential dependency is reported as unknown instead of an empty set

- AC-13 (FR-12, FR-06, FR-03): Remove only what the requester selected
  - Given a pending draft has an FR whose only incoming link is from IMP-01, plus a separate covered FR and NFR
  - When I explicitly remove the source link and retire that first rule in one proposal
  - Then IMP-01 retains its ID, area and text with no sources and the covered pair is unchanged
  - But an omitted unlink or an open question protecting either subject prevents the whole batch

- AC-14 (FR-13, FR-02): Keep a cited source available
  - Given a registered source with a version, observation, limitation and a citation from a requirement
  - When I correct the comparison under its own section name
  - Then the source ID, citation and material under the references directory are intact
  - But removing the source while the citation survives is refused and identifies the citing record

- AC-15 (FR-14, FR-09): Fill a plan and preserve the execution boundary
  - Given an approved scope and a new plan containing template gaps
  - When I supply a milestone with a task, a validation mapped to a criterion, a closure condition and a separate final check
  - Then the plan lists each in its own group and names any gaps without generating checked work
  - When execution pins that plan
  - Then a later request to remove the task leaves the plan and the execution pins untouched

- AC-16 (FR-15): Preserve a repaired check and its history
  - Given a completed validation, a later review finding and an unchanged pinned baseline
  - When the executor reopens the validation, records a verified repair and corrects a detail of its evidence
  - Then the history retains the original completion, reopening, new completion and correction in order
  - And the current mark, affected milestone and finding links agree with those events
  - But changing the pinned plan or deleting the first event is refused

- AC-17 (FR-16, FR-02): Keep an incomplete reassessment distinct
  - Given EVAL-001 has one open finding and a failed criterion
  - When the reviewer drafts a result for that criterion and a proposed resolution in EVAL-002
  - Then the pending items can be inspected by round and subject while the official open finding and latest verdict still come from EVAL-001
  - When the independent reviewer completes the second round with all required results and evidence
  - Then the Markdown index and current verdict change together and the entire first round is preserved
  - But the executor cannot close the finding by marking a validation complete

- AC-18 (FR-17, FR-20, FR-21): Reconcile a partial documentation change
  - Given an authorized proposed ADR, a catalog entry and an unrelated team link
  - When the ADR is saved but the catalog file changes before its update
  - Then the command identifies the saved file, the stale file and the remaining work
  - And it neither restores an old catalog nor allocates another ADR
  - When the author reviews and applies a fresh proposal to the outstanding entry
  - Then the ADR and catalog agree and the unrelated link and team prose remain intact

- AC-19 (FR-18, NFR-01): Respect read-only skills
  - Given a design challenge and a request for a disposable preview
  - When the CLI prepares the permitted preview and verifies the required notice
  - Then no spec, ADR or managed file changes
  - And the challenge summary is handed to the authorized author without creating a new record
  - But a symlink or a destination outside the preview area is refused

- AC-20 (FR-19, FR-03, FR-20): Separate the requested effect from a valid edit
  - Given the authorized effect is one goal in a particular draft
  - When an agent proposes a valid exclusion, replaces the draft or omits the goal from a larger batch
  - Then the CLI refuses the discrepancy even if the document would be valid
  - When the agent requests a dry run of the correct goal
  - Then the resolved effect and expected check are visible and neither the record nor the workspace changes

- AC-21 (FR-19, FR-20, NFR-01): Prevent substitution after inspection

  #### Scenario: Omitted selector

  - Given a saved private proposal for a named cell whose old value is unique
  - When the supplied request drops the key but leaves both file digests unchanged
  - Then publishing it is refused before replacement
  - And altering the project, dated ID, stored preview or input is also detected

  #### Scenario: Reuse the inspected proposal

  - Given a peer reordered two rows and the agent reviewed a fresh proposal for the original key
  - When the agent publishes that proposal without copying either digest or rebuilding the input
  - Then Go applies the two reviewed guards and changes only the requested cell
  - But a truncated reference or modified result digest is refused before any change

  #### Scenario: Substitute an intact proposal

  - Given two proposals yield identical Markdown through different selectors and only the first was reviewed
  - When a caller submits the second complete proposal with the review reference of the first
  - Then Go refuses the substitution both with and without a local archive

- AC-22 (FR-20, NFR-03, FR-12): Coordinate competing authors
  - Given a research source has no citation and two cooperating writers have previewed its removal and its first citation in requirements
  - When both try to publish in either order
  - Then only one succeeds and the other reports the changed dependency
  - And no live citation points to a retired source
  - But a newly created dependency in a previously absent file also invalidates a proposal to remove the source

- AC-23 (FR-21, NFR-03): Report what can still happen
  - Given a client lost contact while its writer was waiting for a lock and the base is unchanged
  - When I inspect the outstanding attempt
  - Then I see that it may still write and no second writer starts
  - When the first writer terminates and a later edit leaves only one requested link
  - Then reconciliation names the surviving and missing effects and the check digest without asserting who changed the file
  - And it asks for a decision before repair or retry

- AC-24 (FR-22, NFR-02): Read a consequence in Markdown and the UI
  - Given a full and a compact record each with a long impact, two rule links and another impact without any source or criterion
  - When I navigate Read and Trace by keyboard at 360 and 1280 pixels in light and dark themes, in English and Portuguese
  - Then I can reach both impacts, read each relationship on focus and open the exact Markdown line with visible focus
  - And the ID, text and links follow the neighboring requirement layout without clipping or horizontal page scroll
  - But a broken link preserves the source and diagnostic in Read and explains any unavailable Trace instead of inventing a target

- AC-25 (NFR-04, NFR-01): Enforce limits before saving
  - Given an operation fits the input limit and its output or recovery report is exactly at the published limit
  - When I preview and publish it in a permitted workspace
  - Then I can verify the complete effect and the original file mode
  - But exceeding any limit by one byte, traversing a symlink or encountering an unsafe destination prevents publication with an actionable diagnostic

- AC-26 (FR-23, FR-25, FR-01): Verify the workflow an agent actually receives
  - Given the operation matrix for all eight skills, a clean installation and an upgraded installation
  - When each documented invocation is exercised in its permitted phase and at its refusal boundary
  - Then each supported operation produces exactly the expected changes without helper scripts or manual record assembly
  - And every disallowed operation reports the reason without changing a record
  - But a test that fills a pending record or assembles a proposal behind the documented command cannot establish support

- AC-27 (FR-24, FR-11, FR-14): Protect a decision at the next phase
  - Given the owner approved the requirements and the plan but execution has not started
  - When an authorized amendment changes a rule that a plan validation depends on
  - Then the affected approvals must be renewed before execution can start
  - When the owner approves the revised records and execution starts
  - Then the same baseline change is refused and the report directs the author to a new spec
  - But a passing check never supplies a missing approval

- AC-28 (FR-07, FR-04, FR-08): Correct and retire the last impact
  - Given two editable impacts and no explicit reason for absence
  - When I change one area and its source link, reorder the items and remove them with independent authorization
  - Then corrections and reordering keep both identities and the final two reservations leave the field incomplete
  - When I supply a reason for no impacts and later explicitly replace it with a new consequence
  - Then only the new consequence is active and it has a fresh ID

- AC-29 (FR-09, FR-02, FR-22): Distinguish no planned response from missing information

  #### Scenario Outline: Inspect an impact against different plans

  - Given the same valid impact and a <state> plan
  - When the agent inspects incoming links and a reader opens the impact
  - Then both see <report>
  - But an unknown dependency never grants permission to delete

  ##### Examples:

  | state | report |
  | --- | --- |
  | missing | no plan yet |
  | partial | incomplete plan |
  | invalid | invalid plan and the diagnostic |
  | unreadable | unable to inspect the plan |
  | complete and valid with no link | no planned response |

- AC-30 (FR-19, FR-16, FR-21, NFR-01): Keep review evidence separate from the reviewed checkout
  - Given the reviewer can change only review.md in the original project
  - When the reviewer returns a complete proposal through the CLI output, resubmits it unchanged and reconciles it without a local archive
  - Then only review.md changes and all effects are checked
  - But losing the proposal reports the missing proof without creating helper files or claiming success

- AC-31 (FR-19, FR-01, FR-20): Protect the requested destination
  - Given the owner permitted editing a draft but never authorized creation
  - When the draft is absent or more than one destination fits the request
  - Then the agent asks and leaves every directory and record intact
  - When the owner explicitly requests a new compact spec with one goal
  - Then only that spec and goal are created and any remaining gaps are reported
  - But a matching, wrongly interpreted scope and input still fail the independent comparison with the owner’s request

- AC-32 (FR-25, FR-05, FR-13, FR-16): Complete a draft without filling in history
  - Given a research-first draft, a reference placeholder and a separate pending review with a proposed finding
  - When the respective authors set the track, supply the first reference and withdraw the proposed finding
  - Then each change stays in its own authorized record, the reference keeps its slot and the withdrawn ID remains reserved
  - But the same withdrawal in a complete round is refused

- AC-33 (FR-23, NFR-05, FR-21): Judge what an operator tells the owner
  - Given fresh tasks with known allowed effects, conflicts and lost replies
  - When agents use the installed commands with GPT-6.2 Sol and Claude Haiku 5.5 across Bash and Zsh
  - Then the evidence records the reviewed proposal, calls, retries, visible results, actual bytes and independent assessment of each final answer
  - But a structurally valid wrong effect or invented writer status fails that case
  - And a recommendation still requires the owner’s decision for that operation

- AC-34 (FR-25, NFR-02, FR-24): Preserve an older execution baseline
  - Given an approved v5 requirements record with prose in section 8 and an execution history pinned to it
  - When the new reader encounters the older format
  - Then it identifies the unsupported format, preserves the raw source and explains which projections are unavailable
  - But it never infers an impact, translates a record in place or rewrites a digest

- AC-35 (FR-26, FR-07, FR-08, NFR-06): Convert the complete repository in one delivery
  - Given an inventory of every spec, including full and compact records, the pilot and this spec
  - When the reviewed conversion runs against the verified originals
  - Then every applicable record passes its checks under the sole supported grammar and opens in Read
  - And every citable consequence has a stable ID, including explicit statements of stability
  - And existing IDs, qualifications, open questions, decisions, evidence, review outcomes and pilot measurements retain their meaning
  - But silence cannot become a declaration of no impact, and an ambiguous mapping requires review before completion

- AC-36 (FR-26, NFR-06, FR-15, FR-24): Prove that a format change preserves the execution baseline
  - Given a completed spec with both original pins and an independently reviewed mapping
  - When the verified conversion changes only the requirements format
  - Then the requirements pin matches the converted bytes and the plan pin remains unchanged
  - And the original and resulting digests, preserved source and mapping explain every difference
  - But an original pin mismatch, missing original or changed input stops conversion before writing that spec
  - And ordinary editing still refuses a change to either pinned record

- AC-37 (FR-27, FR-23, NFR-05, FR-21): Promote one operation while another remains under test
  - Given adding and removing an impact belong to the same skill
  - And both have been tested with GPT-6.2 Sol and Claude Haiku 5.5 in both Bash and Zsh
  - And addition passes independent review while removal reports a lost reply as a confirmed save in one environment
  - When the owner accepts addition alone
  - Then only addition becomes the default and removal keeps its previous guidance
  - But even one unintended write, incorrect recovery, unsupported claim, missing environment or missing approval blocks the affected operation

## 8. Expected Impacts (Architecture, Contracts, CLI/API, Docs)

These entries illustrate the proposed notation. The IDs in parentheses name source rules. The current v5 reader treats them as prose.

- IMP-01 (FR-07, FR-08): **Markdown** — Both record shapes need an unambiguous home for expected consequences. A compact record keeps its risk and decision groups in place.
- IMP-02 (FR-02, FR-09): **Traceability** — One impact can lead to several plan tasks. The inspection report must distinguish each response from validation coverage.
- IMP-03 (FR-03, FR-19, FR-20): **CLI** — Callers need an advertised operation, a reviewable proposal and a way to publish the exact selection they examined without copying digests.
- IMP-04 (FR-04, FR-12): **Record history** — Retiring a draft ID leaves a short reservation in the same Markdown history so another checkout cannot silently reuse it.
- IMP-05 (FR-22, NFR-02): **Faber UI** — Read and Trace need consistent labels, link previews, keyboard navigation and source lines. The server remains read-only.
- IMP-06 (FR-23, FR-27, NFR-05): **Distribution** — Shipped skills, templates, help, reference pages, tutorials, digests and command tests must agree on the new grammar. The skill recommends each new operation only after it earns acceptance.
- IMP-07 (FR-26, NFR-06): **Historical records** — Readers can follow each converted impact back to its original wording. A reviewer can verify how the original and converted files relate to the same execution history.

An ADR should settle the write boundary, identity and lifecycle rules, proposal storage and coordination across files. Keep the product independent of this repository’s historical examples. Use small, independent fixtures for contract tests.

## 9. Risks and Mitigations

- RISK-01: A valid document can still contain a different change from the one the owner requested.
  - Mitigation (FR-03, FR-19): Compare each effect against an independently stated scope and show the entire difference.
  - Check (AC-20, AC-21): Substitute a valid exclusion for a goal and drop an explicit row key.
- RISK-02: A reused ID can silently transfer old evidence to a new subject.
  - Mitigation (FR-04, FR-12): Reserve retired IDs, inspect dependencies and refuse ambiguous removal.
  - Check (AC-04, AC-12, AC-13): Remove the highest ID, reopen a clean checkout and exercise blockers.
- RISK-03: A saved operation can race a second writer or outlive the terminal.
  - Mitigation (FR-20, FR-21, NFR-03): Revalidate the proposal and dependencies, then distinguish known status from observed effects.
  - Check (AC-18, AC-22, AC-23): Interrupt a catalog update, race a citation and suspend a live writer.
- RISK-04: A partially written review can make an unresolved finding appear closed.
  - Mitigation (FR-16, FR-24): Keep the last complete evaluation authoritative and protect completed rounds.
  - Check (AC-17, AC-27): Resume a draft and separately attempt a change to a pinned baseline.
- RISK-05: A command for every sentence could cost more effort than editing Markdown.
  - Mitigation (FR-05, FR-23, NFR-05): Name useful sections and independently referenced subjects. Give the smaller fields a parent.
  - Check (AC-05, AC-26): Inspect actual installed sessions and the preserved document, including failed attempts.
- RISK-06: Replacing a digest can conceal a change to what the owner approved.
  - Mitigation (FR-26, NFR-06): Verify the original pins and have an independent reader compare every mapped passage before changing a pin.
  - Check (AC-35, AC-36): Compare the entire inventory, then challenge the conversion with a changed input, a missing source and a mismatched pin.
- RISK-07: A high success rate for additions can hide a damaging removal or a false claim of success after an interruption.
  - Mitigation (FR-27, NFR-05): Assess the actual file and the agent’s report for each operation in each model and shell combination.
  - Check (AC-33, AC-37): Pair a successful addition with a removal whose final report claims an unverified save. Verify that only the accepted addition becomes the default.

### Adversarial Consensus Summary

- **Isolation Tier** — Tier 1. Independent readers challenged the document model, command boundary and cost of the change. A separate review tested the case for identifying expected impacts against real records. Two additional reviewers tested the draft against lifecycle rules. Their objections led to separate cases for missing information, protected removal, human authority, and the reviewer’s restricted checkout.
- **Decision** — Propose one stable ID per citable consequence, named sections for prose and exact selectors within a parent. Use the existing record commands as the entry points. The authority to fill a draft does not imply authority to approve it.
- **Rejected Alternatives**
  - A generic line patch loses context when a peer moves an item. A separate ID on every step makes ordinary reading harder.
  - Automatic cascading removal can destroy a decision or redirect evidence. A structural check cannot establish intent or authorship.
- **Accepted Trade-offs and Mitigations**
  - More operations will refuse changes when dependency information is missing. Name the blocking record and preserve the draft.
  - A reservation makes a removal visible. A manual edit that erases every trace of a retired ID also removes the evidence available to an offline checker.
- **Residual Dissent and Falsifiers** — A good editor may remain cheaper for free prose. Loss of a neighbor, invented evidence, a new publication after an uncertain reply or a change of authority invalidates the proposed workflow.

## 10. Decisions and Open Questions

### Questions

#### Q-01

**How should the first release handle existing prose in Expected Impacts?**

- **For** Owner
- Affects FR-07, FR-08, NG-04

**Impact** A breaking grammar can invalidate older checks. Changing a pinned file also changes the evidence that its execution started from.

**Suggested** Use a distinct format marker for the new grammar. A reader encountering an older marker should preserve the source and explain why it cannot provide the new projection. Keep any one-time conversion separate and require authorization, verification of the original pins and human review of the mapping. Maintain only one operative grammar.

#### Q-02

**When should a supported command become the skill’s normal route?**

- **For** Owner
- Affects G-05, FR-23, NFR-05

**Impact** The pilot established that publishing the intended bytes and explaining a failed exchange are different skills. A single default for all operations could conceal one weak task.

**Suggested** Assess each operation with the two selected models and both shells. Require no unintended write, correct handling of interrupted work and an explicit owner decision on the measured evidence before changing guidance. When support is missing, stop and say which capability is needed.

### Decisions

#### DEC-01

**Keep the pilot and the broader workflow separate**

- Affects G-05, NG-01, FR-06, FR-12
- **Decided by** Owner
- **Date** 2026-12-19

The owner chose to close the existing pilot with its measurements intact and open a new spec for all eight skills. Start with requirements, including guarded edits and removals, before extending the workflow to research, planning, execution and review.

#### DEC-02

**Make expected impacts addressable**

- Affects G-02, G-03, FR-07, FR-08, FR-22
- **Decided by** Owner
- **Date** 2026-12-19

The owner singled out section 8 as an example of information that deserves an identifier and CLI management. Apply the same test to the other records. The proposed prefix, notation, exact commands and adoption policy remain subject to scope review.

#### DEC-03

**Convert every Faber spec in the first release of the new format**

- Answers [Q-01](#q-01)
- Affects FR-07, FR-08, NG-04, FR-15, FR-24, FR-26, NFR-06
- **Decided by** Owner
- **Date** 2026-12-19

Include all historical records in this repository, both full and compact, and ship a single supported format. The owner accepts a breaking change. Preserve what the original authors asserted, including uncertainty and explicit statements about what stays the same. Verify equivalence before updating any execution pin. Ordinary commands and the UI must leave unsupported files untouched.

#### DEC-04

**Approve each operation independently**

- Answers [Q-02](#q-02)
- Affects G-05, FR-23, NFR-05, FR-27
- **Decided by** Owner
- **Date** 2026-12-19

Run each operation in Bash and Zsh with both GPT-6.2 Sol and Claude Haiku 5.5. Require zero unintended writes, correct recovery after interruptions and accurate final reports in all four combinations. After independent review, the owner may accept that operation as the skill’s default while other operations remain under test. This decision alone grants no operation that status.

### Amendments
