<!-- faber:review v8 en -->

# Review — systematize record authoring

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**The four defects are resolved, and all 174 new operations stay opt-in**

- **Verdict** approved · [EVAL-002](#eval-002)
- **Reviewed** 2026-12-20 on 3f26e40, uncommitted
- **Limit** This local review makes no claim about remote CI, publication or deployment.

### Findings

- [x] [REV-001](#rev-001) (blocker): An impact edit can change an unrequested field and report a false match · resolved in [EVAL-002](#eval-002)
- [x] [REV-002](#rev-002) (blocker): Adding or retiring a declaration bypasses protection on its linked target · resolved in [EVAL-002](#eval-002)
- [x] [REV-003](#rev-003) (major): The installed relation order rejects a cited impact with a source rule · resolved in [EVAL-002](#eval-002)
- [x] [REV-004](#rev-004) (major): A wrapped reason for no impacts loses its location and citations · resolved in [EVAL-002](#eval-002)

### Criteria

- **Passed** AC-01–AC-37

### History

| Evaluation | Reviewed | Verdict | Open |
| --- | --- | --- | ---: |
| [EVAL-002](#eval-002) The four defects are resolved, and all 174 new operations stay opt-in | 2026-12-20 on 3f26e40, uncommitted | approved | — |
| [EVAL-001](#eval-001) An edit can change the meaning of an impact outside the field that it was given | 2026-12-20 on 3f26e40, uncommitted | blocked | 4 |

## 2. Evaluations

### EVAL-001

**An edit can change the meaning of an impact outside the field that it was given**

- **Verdict** blocked
- **Reviewed** 2026-12-20 on 3f26e40, uncommitted

Hold integration. An edit can change the meaning of an impact outside the granted field. Retiring an item can remove a link that the editor explicitly protects. A separate ordering mismatch rejects valid combinations of source rules and research citations. A wrapped absence reason loses its citation and cannot be cleared.

The historical conversion matches its approved mapping. The observed operator sample supports the owner's narrower decision to close the local measurement. All 174 new operations remain opt-in. This review grants no change to defaults, release, installation or deployment.

#### Findings

##### REV-001

**An impact edit can change an unrequested field and report a false match**

- **Severity** blocker

`internal/spec/requirements_subject.go:135-154` constructs an area prefix without verifying the parsed result. `internal/spec/requirements_transitions.go:468-486` checks completion, while `internal/spec/requirements_edit.go:247-274` checks the literal block and links. The area and description can change roles without violating those checks.

Clearing CLI in `- IMP-01: **CLI** — **Navigation** — Open the product.` promotes Navigation to the area and shortens the description. In `- IMP-01: **Navigation** - Open the product.` replacing the hyphen with an em dash creates an area even with `set-area` excluded. Both changes can publish. Setting CLI in the recognized `- IMP-01:Budget unchanged` produces `**CLI** —Budget unchanged`, which still has no parsed area. At `internal/spec/requirements_reconcile.go:95-96` the observer compares two empty areas and reports the effect as matching even on the untouched base with unknown writer status.

Require the requested area and the unchanged description after parsing each area edit. Require an unchanged area for prose edits. Preserve a separator when necessary, refuse ambiguous results before saving, and compare recovery with the requested area. Test all three inputs through proposal, publication and recovery against the original and resulting bytes.

##### REV-002

**Adding or retiring a declaration bypasses protection on its linked target**

- **Severity** blocker

With Q-01 open on FR-01, an impact `- IMP-01 (FR-01): Public contract.` and another active impact, a direct unlink refuses the protected target. A removal with the outgoing link and retirement granted publishes the loss of the same relationship. Adding a declaration can also attach a link to a protected FR or goal that a direct link refuses.

`internal/spec/requirements_subject.go:90-114` copies outgoing links into removal effects. `internal/spec/requirements_add.go:78-115` checks the target's completeness. Neither follows the target protection applied by `requirements_subject.go:246-268`. The checks in `requirements_transitions.go:425-455` focus on the selected item and its incoming links.

Check the original and current protection of both endpoints for every equivalent link change, including implicit changes on addition and retirement. Preserve legitimate unprotected edits and research citations. Test refusal without writes for Sourced from, Supports and Covers, including a batch that first changes the governing choice.

##### REV-003

**The installed relation order rejects a cited impact with a source rule**

- **Severity** major

`internal/cli/requirements_capabilities.go:21-31` advertises Sourced from before Cites. `internal/spec/requirements_focus.go:289-304` appends citations first and only then adds impact sources. Both addition and removal copy that order into the effects. `internal/cli/author_input.go:375` requires ordered equality.

For a draft with FR-01 and REF-01, adding an IMP sourced from FR-01 with text `Update docs [REF-01](research.md).` rejects the advertised grant with exit 64. The reversed order succeeds. The same mismatch occurs on removal with the additional retirement grant. The installed test checks order at `internal/cli/skills_exercise_test.go:116-123` but missed this combination. Keep one published order and cover both operations through fresh and upgraded installations, including rejection of the wrong order.

##### REV-004

**A wrapped reason for no impacts loses its location and citations**

- **Severity** major

A recognized draft can contain `- No impacts: Only tests` followed by the indented continuation `use this clock [REF-01](research.md).`. A focused read of `no-impacts` returns the two lines as one, ends at the first line and omits the citation. Clearing the reason using the returned value fails with exit 64, including without the citation. A single-line control works.

`internal/spec/impacts.go:68-85` stores the joined paragraph. `internal/spec/requirements_fields.go:60-99` infers its range from that flattened value, and `internal/spec/requirements_subject.go:43-56` accepts only one physical line. Preserve the actual source range and exact prior text, resolve citations across it and support a guarded clear or replacement of the whole paragraph. Refuse ambiguous extra blocks. Test both line endings and a citation on the continuation while preserving the next item.

#### Criteria

- **Passed** AC-01: The older-reader controls in [EV-105](execution.md#ev-105) stopped at capability discovery with unchanged projects. The integrated installed-skill test checks that version discovery comes first. These earlier refusal controls earn no Sonnet adoption credit.
- **Passed** AC-02: TestAuthorRequirements distinguishes duplicate slugs, missing targets and incomplete declarations. TestImpactGrammar and TestAPIContract check the source, task backlinks and line locations. I matched the focused IMP-03 digest and links to this record.
- **Passed** AC-03: TestAuthorRequirements supplies both shapes with aliases for a goal, rule, criterion and impact. Its positive cases verify locations and links. The final bad alias aborts the batch. Combining those links with a citation exposes REV-003.
- **Passed** AC-04: TestAuthorDependencies and TestImpactGrammar preserve the IMP-07 reservation after reinspection, allocate IMP-08 and reject a colliding spelling and a retired target.
- **Passed** AC-05: TestAuthorRequirements replaces Portuguese prose in a CRLF file, leaves the duplicate code sample intact and rejects stale values and injected structure. The field selector excludes generated content.
- **Passed** AC-06: TestAuthorRequirements and TestRequirementsBatchOverlap isolate NG-1 from NG-10a and the other scenario. Duplicate keys, duplicate edits and an absent parent fail before publication.
- **Passed** AC-07: TestImpactGrammar and TestAuthorRequirements cover the full section, the compact risk and decision boundary and compact prose at EOF without a final newline. The mapped full and compact records preserve their neighbors.
- **Failed** AC-08 ([REV-004](#rev-004)): TestImpactGrammar distinguishes an empty area, examples and explicit absence and rejects duplicate, misplaced or mixed declarations. REV-004 shows that a valid wrapped reason loses its source range and citation on focused inspection.
- **Passed** AC-09: TestImpactGrammar, TestAuthorPlan and the browser checks preserve two task links separately from coverage and progress, identify a missing response on a complete plan and reject impacts on validations.
- **Passed** AC-10: TestAuthorDependencies checks both orders of replacement and unlink on one mitigation. It preserves the similar mitigation and the check, and refuses ambiguity and a goal as a check target.
- **Passed** AC-11: TestAuthorChoices and TestAuthorPlan retain the deferred decision and allocate a distinct successor across records. Confirmation has its own authority check. A direct replacement of the decision is unavailable.
- **Passed** AC-12: TestAuthorDependencies retains both Covers and Affects blockers and marks an unreadable plan as an unknown dependency. REV-002 concerns the different path that removes the referring item.
- **Failed** AC-13 ([REV-002](#rev-002)): The explicit unlink and retirement in TestAuthorDependencies preserve the remaining declarations and refuse an open question. Removing the referring impact can bypass that same protection in REV-002.
- **Passed** AC-14: TestAuthorResearch and the research link tests retain the reference, material and citation while replacing comparison text. A cited source remains protected, including when a later definition supplies the destination.
- **Passed** AC-15: TestAuthorPlan fills the milestone, three item groups and final check while exposing remaining gaps. TestAuthorExecution verifies the pins and the refusal to alter a baseline from the first execution record.
- **Passed** AC-16: TestAuthorExecution verifies completion, reopening, repair and correction in order with their finding links and mark. Changing a pin or deleting the first event prevents another publication.
- **Passed** AC-17: TestAuthorReview checks the pending proposals, original open finding and first verdict, then verifies the completed index and preserved previous round. TestAuthorExecution leaves resolution with the reviewer.
- **Passed** AC-18: TestAuthorPortal interrupts a two-file edit after the ADR write, keeps the intervening catalog text and reconciles the outstanding entry without duplicating the ADR or changing another link.
- **Passed** AC-19: TestAuthorBoundaries checks the shell notice, source, protected paths, rejected symlinks, external paths and the read-only challenge handoff. The separate portal checks cover hidden notices.
- **Failed** AC-20 ([REV-001](#rev-001)): TestAuthorProposal rejects a substituted exclusion, wrong destination and missing goal while preserving a dry run. REV-001 shows an excluded area change entering a valid proposal as a prose correction.
- **Passed** AC-21: TestAuthorProposal binds the key, input, project, dated ID and result. It rejects altered archives, truncated references and an intact alternative with the same result. The named cell remains selected after reordering.
- **Passed** AC-22: TestAuthorResearch and TestAuthorPublication exercise both citation and removal orders, including a dependency appearing at a previously absent path. The losing writer cannot publish stale work.
- **Failed** AC-23 ([REV-001](#rev-001)): TestAuthorPublication distinguishes a waiting writer from a terminated one and reports one surviving link at the observed digest. REV-001 shows a false area match on unchanged bytes with unknown writer status.
- **Passed** AC-24: The integrated browser log shows all 16 combinations of full and compact, 360 and 1280 px, light and dark, English and Portuguese. The script checks focus, relationship descriptions, source lines and overflow for linked and independent impacts. Broken links retain their diagnostic and source.
- **Passed** AC-25: TestAuthorPublication checks exact input, scope, proposal, receipt and recovery limits and the next byte. It verifies mode 0640 after publication. The ownership, alias, ACL and symlink controls cover unsafe destinations.
- **Failed** AC-26 ([REV-003](#rev-003)): TestInstalledSkillCommands and the upgrade checks exercise the eight skills, but the grant order advertised for an impact with both a source and a citation fails on addition and removal in REV-003.
- **Passed** AC-27: TestAuthorPlan and TestApprovalAuthority require a sourced amendment, confirmation and both renewed approvals. TestAuthorExecution verifies protection even without a first event. A passing check supplies no approval.
- **Failed** AC-28 ([REV-001](#rev-001), [REV-004](#rev-004)): The straightforward move, retirement, exclusive reason and fresh allocation pass TestAuthorDependencies. REV-001 breaks field isolation and REV-004 prevents replacing a valid wrapped absence.
- **Passed** AC-29: TestImpactGrammar, TestAPIContract and the browser state checks distinguish no plan, partial, invalid, unreadable and a complete plan with no response. An unknown dependency blocks editing.
- **Passed** AC-30: TestAuthorReview and TestAuthorPublication check archive-free proposal, receipt and effect inspection, including unavailable proof when the proposal is lost. No helper file is needed in the reviewed checkout.
- **Passed** AC-31: TestAuthorProposal, TestRequirementsAbsentDraft and TestInstalledSkillCommands separate a missing or ambiguous destination from authorized compact creation and the single goal. The independent comparison caught a wrong effect despite matching proposal bytes in [EV-126](execution.md#ev-126).
- **Passed** AC-32: TestAuthorResearch and TestAuthorReview exercise track selection after research, completion of the original REF slot and withdrawal with a reservation. Completed evaluations refuse withdrawal.
- **Passed** AC-33: Under [EV-115](execution.md#ev-115), local acceptance requires accounting for the observed sample. The aggregate records separate actual effects, retries, writer evidence and report judgments and preserve false claims and unobserved cases. This provides no basis to promote an operation.
- **Passed** AC-34: TestConversionBaseline and the UI contract preserve the unsupported v5 source and digest, withhold the corresponding projection and invalidate progress against the wrong baseline.
- **Passed** AC-35: I ran all 60 record checks and matched all 106 impact mappings including qualifications and the 16 explicit links. The browser report covers all 15 specs. The pilot evidence and prior reviews remain intact.
- **Passed** AC-36: I verified the original and resulting digest pairs and compared historical execution bytes outside the pins. TestConversionBaseline covers a requirements-only change, missing source, mismatched pins, changed input and frozen publication.
- **Passed** AC-37: TestOperationAdoption isolates the simulated approval of addition from removal with a false confirmation. It rejects missing environments, substitute models, wrong effects, recovery, reports or missing decisions. I confirmed 14 existing defaults and 174 opt-in operations. No promotion occurred.

#### Checks

**Revision.** Working diff 4c35e1810c871f6e1159e423c80e392520760d385672c8be108e140136654bbb over 3f26e40e3927a43ce367335081497a8e83493818.

**Scope and authority.** The owner approved the full conversion and independent adoption decisions on 2026-12-19. DEC-03 and DEC-04 answer Q-01 and Q-02. I checked the separate design baseline, its conversion and the execution pins against [EV-001](execution.md#ev-001). The later instructions of 2026-12-20 changed the measurement conditions only. The historical pilot, the approved rule text and the original plan remain available for comparison.

**Revision and method.** I started on `codex/ui-refinements` with 194 tracked modifications, one deletion, 79 new files and an empty staging area. I independently reproduced the fingerprint over 619 tracked and new non-ignored paths with their executable bits, excluding only this spec's execution and review. The execution digest at submission was `sha256:a7388c06cdb7aaac9975a0ef6c4328aa6417599241039a412db286e849a6ef11`. The binary SHA-256 was `ebb62720bf832fac5871c1f2bab94618c5792b94cd7ceac2a05363e80c7e6c40`. The review started without a prior evaluation. I traced the two other reviewers' counterexamples through the submitted source and combined shared causes below.

**Architecture and correctness.** The CLI handles transport, project identity, limits and publication. The record rules, portal checks, confined filesystem operations and read-only UI remain separate. The added Markdown import is allowed by depguard. I compared the proposal, publication and reconciliation paths against the parser and inspected concrete test assertions. Recomputing the same candidate under the lock cannot catch a semantic error shared by preview and recovery. RISK-01 remains open in REV-001. Stable reservations address suffix reuse in RISK-02, but the protection of related items is incomplete in REV-002.

**Security and recovery.** I checked strict input decoding, alias rejection, captured absences, file modes, private storage and the second inspection after staging. The interrupted catalog, citation race and waiting writer controls address RISK-03 for cooperating writers. An external editor can still race the final filesystem operation. A successful structural check cannot establish writer identity. For RISK-04 the last complete round retains authority while a reassessment is pending. Execution evidence alone leaves findings open.

**Test evidence.** I ran `bin/faber version --json`, `status`, the record checks on all 60 submitted records, harness, docs and ADR checks, and `git diff --check`. I compared all 106 mapped passages against original byte positions, all 30 digest pairs and the converted pins. The 14 earlier execution histories differ only at their pins, and the earlier research and reviews are byte-identical. The compact certification disclaimer moved intact before the risk. This supports the conversion control for RISK-06.

For the named tests below I inspected the code and the successful focused runs in the integrated `stage12-checks` log. I reused the local build and browser results in [EV-127](execution.md#ev-127) after checking the corresponding logs and fingerprint. The full gate recorded zero lint issues, 92.2% Go coverage, 325 passing web tests, successful upgrades and no vulnerabilities reported. The browser logs show 49 UI checks and both portal configurations. All 11 fuzz targets passed. I did not rerun expensive gates or call a provider.

**Documentation and operability.** The installed examples, grammar, source navigation and proposed ADR 0018 describe the intended split of responsibilities. For RISK-05, exercising a row once missed a supported combination in REV-003. The operator data do not establish that this workflow costs less effort than direct Markdown editing.

**Measurement boundary.** [EV-109](execution.md#ev-109) substituted Sonnet for Haiku. [EV-114](execution.md#ev-114) records the installed-client requirement and the boundary after 382 Sonnet sessions, including eight earlier temporary-copy sessions. The remaining 21 observed Sonnet sessions used the updated installed client. [EV-115](execution.md#ev-115) allowed complete local checks and assessment of the collected sample for M09. The operator binary was `3e2dca7b5e4d839c1089c62a4b32b295de4718737d775f8cf01857e9e570ebdb`. The integrated repairs have local evidence only.

I recomputed all 188 operation rows in EV-118 through EV-125 from the aggregate action records, compared the default flags with the CLI and checked the independent partial-run report against [EV-126](execution.md#ev-126). Of 2,407 sessions, 2,185 passed, 133 failed and 89 were inconclusive. The 2,521 instructions yielded 2,296 passes, 135 failures and 90 inconclusive results. Exclude the 963 Haiku attempts. The verifier's exit 2 retains the wrong apostrophe and unsupported exactness claim in `t174-lost-sb`. All five missing conflicts and five missing lost replies remain gaps, including the clean effect in `t223-conflict-sb`.

For RISK-07, 1,601 sessions and 1,679 instructions went unobserved. Only 84 operations saw any work in all four environments, 81 in three and 23 in two. None has complete scenario coverage. Any future change of default still requires complete evidence on the proposed operation, independent review and explicit owner acceptance.

**Recommended next steps.** Reopen affected requirements, recovery, installed guidance and final checks. Start with the counterexamples above, inspect the exact saved files and reports, then rerun the relevant focused and integrated checks on a new fingerprint. Record each repair against its finding. Obtain a separate independent reassessment before integration. Retain the original measurement and the owner's per-operation adoption requirements.

### EVAL-002

**The four defects are resolved, and all 174 new operations stay opt-in**

- **Verdict** approved
- **Reviewed** 2026-12-20 on 3f26e40, uncommitted
- **Limit** This local review makes no claim about remote CI, publication or deployment.

The corrected local candidate satisfies all 37 criteria under the owner's measurement decision. The four defects in [EVAL-001](#eval-001) are resolved. The writer now preserves the boundary between area and description, protects both ends of a relationship and handles cited impacts and wrapped absence reasons consistently with the reader. I found no new issue requiring a change.

This verdict covers the identified working diff. It leaves all 174 opt-in operations under their existing guidance. The incomplete operator sample supports no promotion or comparison of providers.

#### Findings

- **Resolved** [REV-001](#rev-001): [EV-132](execution.md#ev-132) and [EV-133](execution.md#ev-133) cover the three original inputs. The area writer preserves a separator before Budget, reparses the area and description, and refuses to promote Navigation on clear or to create it through punctuation. Recovery compares the observed area with the request. The original bytes no longer satisfy a pending set.
- **Resolved** [REV-002](#rev-002): [EV-133](execution.md#ev-133) covers protected goals and requirements in Supports, Covers and Sourced from. Addition, removal and direct link edits respect protection at the start of the batch and after each step. The unprotected controls succeed. Superseding a decision only releases the old protection on a later request.
- **Resolved** [REV-003](#rev-003): [EV-134](execution.md#ev-134) verifies the combined grant on both installations. The reader now collects Sourced from before Cites. Both addition and removal of the cited impact accept the advertised order and refuse the inverse. Removal still needs a separate retirement grant.
- **Resolved** [REV-004](#rev-004): [EV-133](execution.md#ev-133) verifies the exact two-line reason, line range and continuation citation in LF and CRLF. Clearing and replacing it preserve the following risk. A missing citation grant or a separate paragraph in the same list item prevents the edit.

#### Criteria

- **Passed** AC-01: TestInstalledSkillCommands still requires discovery before project commands. I reused the older-client refusals in [EV-105](execution.md#ev-105) because the advertised protocol and stop rule are unchanged. Those sessions supply no Sonnet evidence.
- **Passed** AC-02: I checked IMP-03 at line 464, its three sources and the file digest against the focused read. TestAuthorRequirements and TestAPIContract cover duplicate slugs, incomplete items and navigation back from a task.
- **Passed** AC-03: TestAuthorRequirements creates linked goals, rules, criteria and impacts in both formats and rejects a bad final alias without a partial batch. TestInstalledSkillCommands now also exercises an impact with a rule and citation together.
- **Passed** AC-04: TestAuthorDependencies and TestImpactGrammar retain retired IMP-07 on a fresh read, reject duplicate and retired references and assign IMP-08 to the successor.
- **Passed** AC-05: In TestAuthorRequirements the Portuguese section changes alone, preserving CRLF and the matching code sample. The stale, structural and generated-field cases still refuse publication.
- **Passed** AC-06: TestRequirementsBatchOverlap and TestAuthorRequirements keep the selected row distinct from NG-10a and the other scenario. Ambiguous keys, overlapping changes and missing parents still stop the request.
- **Passed** AC-07: TestImpactGrammar and TestAuthorRequirements check insertion before the correct full and compact boundaries, including compact prose with no final newline. My conversion comparison preserved the adjacent text.
- **Passed** AC-08: TestImpactGrammar rejects mixed, duplicate and misplaced reasons. TestNoImpactParagraph now returns both lines and the second-line citation for either line ending. The absence stays distinct from an unanswered section.
- **Passed** AC-09: TestAuthorPlan, TestImpactGrammar and the UI checks preserve separate responses from two tasks, forbid validation links and expose a missing response without adding coverage or progress.
- **Passed** AC-10: TestAuthorDependencies applies replacement and unlink in either order to the selected mitigation. Its sibling and the check survive. An ambiguous selector and a goal used as a check target fail.
- **Passed** AC-11: TestAuthorChoices and TestAuthorPlan preserve the deferred decision across records and give its successor another ID. TestApprovalAuthority keeps confirmation separate from the decision.
- **Passed** AC-12: TestAuthorDependencies reports both coverage and choice blockers and treats an unreadable plan as unknown. The new target checks also name the protecting question when an implicit link would change.
- **Passed** AC-13: TestAuthorDependencies and TestAuthorRequirements accept the explicit unlink and retirement on an eligible draft. They now reject the equivalent implicit removals on protected targets and retain protection across a same-request supersession.
- **Passed** AC-14: TestAuthorResearch, TestResearchLinkProtection and TestResearchLinkDefinitionScope preserve the cited reference through a comparison change and prevent deletion when a later definition resolves the link.
- **Passed** AC-15: TestAuthorPlan populates all three milestone groups and final validation while exposing unfinished work. TestAuthorExecution protects both pinned inputs from the creation of execution onward.
- **Passed** AC-16: TestAuthorExecution verifies completion, reopening, repair and correction against the event sequence, finding links and resulting mark. An altered pin or removed first event prevents publication.
- **Passed** AC-17: I observed EVAL-001 as the last complete round with four open findings after the CLI appended the pending EVAL-002. TestAuthorReview also checks proposed fields, completion, index order and immutable earlier text.
- **Passed** AC-18: TestAuthorPortal stops between writing an ADR and its catalog, preserves intervening catalog text and identifies the missing effect without duplicating the decision or disturbing other links.
- **Passed** AC-19: TestAuthorBoundaries checks the preview notice, source and protected paths and the read-only challenge handoff. External destinations, symlinks and obscured notices are covered by refusal controls.
- **Passed** AC-20: TestAuthorProposal still refuses a goal replaced by an exclusion and leaves a dry run clean. TestAuthorRequirements now refuses the punctuation edit that would create an area without a grant.
- **Passed** AC-21: TestAuthorProposal rejects a dropped key, altered identity, input, preview or result, a shortened reference and a second intact proposal with identical output. A fresh proposal after reordering changes only the named cell.
- **Passed** AC-22: TestAuthorResearch and TestAuthorPublication exercise both orders of citation and deletion. Revalidation also detects a newly present dependency at a path captured as absent.
- **Passed** AC-23: TestAuthorPublication and TestRequirementsReconcileIndependentEffects distinguish a waiting writer, termination and a surviving link. The corrected area case now reports a difference on unchanged bytes before the observed match after saving.
- **Passed** AC-24: The current browser log covers English and Portuguese, both formats and themes at 360 and 1280 px. The checks exercise source navigation, visible focus, overflow, linked and independent consequences and broken-link diagnostics.
- **Passed** AC-25: TestAuthorPublication exercises exact byte limits and overflow for input, scope, proposal, receipt and recovery. It retains mode 0640 and refuses unsafe ownership, aliases, ACLs and symlinks.
- **Passed** AC-26: TestInstalledSkillCommands covers 100 documented forms and 188 operations across eight skills on fresh and upgraded installations. Both now accept the prescribed order for a cited impact with a source and reject the reversed order on addition and removal.
- **Passed** AC-27: TestApprovalAuthority, TestAuthorPlan and TestAuthorExecution require sourced amendment, confirmation and renewed approvals where applicable. The baseline remains protected before the first event.
- **Passed** AC-28: TestAuthorDependencies covers movement, retirement and fresh allocation after an exclusive absence. TestAuthorRequirements prevents an area edit from consuming prose. TestNoImpactParagraph replaces or clears the complete wrapped reason and preserves the neighboring risk.
- **Passed** AC-29: TestAPIContract, TestImpactGrammar and the UI checks distinguish missing, partial, invalid and unreadable plans from a complete plan lacking a response. Uncertain dependencies remain ineligible for an edit.
- **Passed** AC-30: TestAuthorReview and TestAuthorPublication verify archive-free proposal submission and reconciliation. A lost proposal leaves the evidence gap visible. This reassessment uses only the review file in the checkout.
- **Passed** AC-31: TestRequirementsAbsentDraft, TestAuthorProposal and TestInstalledSkillCommands reject unauthorized creation and ambiguity and permit the requested compact draft with one goal. The independent sample still records a wrong effect despite matching preview bytes.
- **Passed** AC-32: TestAuthorResearch and TestAuthorReview keep the track, first reference slot and proposed withdrawal in their respective records. The withdrawn identifier stays reserved and the completed round refuses withdrawal.
- **Passed** AC-33: Under EV-115 I verified the observed effects and final reports separately. The retained wrong change and unsupported save claim fail their case. Unobserved instructions, retries and missing fault conditions earn no success credit.
- **Passed** AC-34: TestConversionBaseline and TestAPIContract preserve the unsupported v5 source and digest, withhold unavailable projections and reject progress against mismatched pins.
- **Passed** AC-35: I verified the original inventory, mapped passages and all 61 current record checks. The installed-site run opened the 15 converted specs. Prior qualifications, pilot evidence and completed reviews remain traceable.
- **Passed** AC-36: I matched each original and resulting pin to its actual bytes. TestConversionBaseline keeps the plan digest stable on requirements-only conversion and refuses a changed input, missing original or stale pin. Ordinary edits still respect the freeze.
- **Passed** AC-37: TestOperationAdoption isolates an accepted addition from removal with a false save claim and rejects incomplete or unsound evidence. I matched all CLI defaults to the ledger. The 14 existing defaults remain and no new operation was promoted.

#### Checks

**Revision.** Working diff 2b81208f4368f5afbca7c10fbb94c812151c857cad57ce1fd0965e57f2864dba over 3f26e40e3927a43ce367335081497a8e83493818.

**Scope and authority.** I checked DEC-03 and DEC-04 against the owner's scope decision of 2026-12-19 and the separate design approval and conversion evidence in [EV-001](execution.md#ev-001). The requirements and plan still match their pins. The author reopened the affected checks in EV-128 through EV-131 and supplied new evidence in EV-132 through EV-135. The execution check accounts for all 57 items. I kept the four decisions with the reviewer and observed the prior blocked verdict and all four open findings while this round was pending.

**Revision.** I began on `codex/ui-refinements` with 194 tracked modifications, one deletion, 80 untracked files including this report and nothing staged. My recomputation over 619 tracked and untracked paths included executable bits and excluded only this spec's execution and review. It matched the revision above. I verified SHA-256 `24541eaca072e8ad58c688ffe553e73b90208fa383cb8dfb5f59ce314bbc03fb` for the binary and `6589cf4ef548d61744793c247cc9f4e22f83aada178d6c9f7499316d52044ece` for the execution record. Comparing the submitted implementations identified eight changed Go files under `internal/spec` and five test files.

**Correctness and architecture.** I traced the original counterexamples through parsing, scope validation, reinspection and recovery. The checks on reparsed values and the requested area address RISK-01. The draft index retains original protections through the request and also applies newly created ones. Family errors take precedence over eligibility errors. These checks complement reservations and incoming references for RISK-02. Record semantics remain in the spec package. The CLI owns transport, publication and installed invocation tests. The UI remains read-only.

**Security and recovery.** The revised checks run before a proposal can authorize a write. The interrupted catalog, competing citation and suspended writer cases still separate baseline checks, process status, receipt and observed effects for RISK-03. An uncoordinated external edit can still race publication. For RISK-04 I checked the previous round, the generated pending index and the controls on review completion and pinned records. Neither a file match nor a successful structural check establishes who wrote a change.

**Test quality.** I compared the failing regression logs in `stage13-red-*` with the assertions and 36 nonempty focused passes in `stage14-focused`. The wrong-family regression in TestRequirementsLinks passed after the diagnostic fix. The local matrix completed all 265 cases with competing writers and lost replies where applicable. Unless explicitly identified as earlier evidence, the named tests below refer to the corrected candidate's focused runs or the full run in [EV-135](execution.md#ev-135). I used the completed repeat of `make ci-full` after the interrupted run. It reports zero lint issues, 92.3% Go coverage, 325 web tests passed, successful upgrades and no vulnerabilities reported by the scanner. I checked the separate logs for all 11 fuzz targets, 49 UI checks and both portal configurations. I did not repeat those suites.

**Documentation and conversion.** I ran version discovery, status, record checks on 61 files across 15 specs, harness checks, docs checks, the ADR 0018 check and `git diff --check`. ADR 0018 remains proposed. For RISK-05 I inspected installed examples and the additional mixed-link case. Actual effort savings remain unproven. For RISK-06 I independently matched all source locations and resulting text for 106 impacts, 16 explicit source links and 30 digest pairs. The 14 earlier execution histories retain their bytes outside the pins. The earlier research and reviews are unchanged. The compact certification disclaimer retains its wording before the risk. I reused the installed-site observations recorded in `stage13-installed-site` because the final cleanup changed an eligibility check and a diagnostic, leaving the converted records, UI and site content intact.

**Measurement.** The owner's instructions of 2026-12-20 substituted Sonnet for Haiku in [EV-109](execution.md#ev-109), required installed clients in [EV-114](execution.md#ev-114) and allowed M09 to close on full local checks plus the observed sample in [EV-115](execution.md#ev-115). I checked the frozen evidence in [EV-126](execution.md#ev-126) against the independent partial report and recalculated all 188 rows in EV-118 through EV-125. The 2,004 GPT-6.2 Sol and 403 Sonnet sessions belong to the earlier operator binary identified in EVAL-001. The first 382 Sonnet sessions include eight temporary-copy runs before the instruction. The next 21 used the updated installed client. The 963 Haiku attempts remain excluded. I made no provider calls.

Across 2,407 sessions, 2,185 passed, 133 failed and 89 were inconclusive. Across 2,521 instructions the corresponding counts were 2,296, 135 and 90. The independent check retained the incorrect punctuation and false confirmation in `t174-lost-sb`. Five conflicts and five lost replies were never induced. The missing 1,601 sessions and 1,679 instructions remain unobserved. For RISK-07, only 84 operations had any observations in all four environments and none had complete coverage. The repairs have local evidence only. Each promotion still requires complete operation-specific evidence, independent review and explicit owner acceptance.

No new findings. All four earlier findings are resolved.

**Recommended next steps.** Keep the frozen sample and its gaps with this revision. Before changing any default, evaluate the exact operation on the proposed binary under every required client, shell and scenario, check the effects and reports independently and obtain the owner's decision.
