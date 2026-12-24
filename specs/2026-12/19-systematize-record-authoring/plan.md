<!-- faber:plan v8 en -->

# Plan — systematize record authoring

- **Requirements** [requirements.md](requirements.md)
- **Status** unrecorded

## 1. Summary and Goal

The owner approved the scope at `a6945d6` on 2026-12-19, including [the complete conversion](requirements.md#dec-03) and [the adoption rule](requirements.md#dec-04). The scope digest is `sha256:e391334a67005c68c9e5d9803369e8872bf819f8fb27fdf8bf9c885720e0318b`. This plan has a separate design gate before execution. The conversion in M01 is the sole exception to the frozen byte representation. Preserve the approved revisions for comparison.

A person can open a Markdown file, see what a change affects and follow its links. An agent can inspect a specific field, propose a typed change within the original request, submit the reviewed proposal and establish what survived an interruption. Each installed skill explains the calls within its authority. Changing a skill’s default requires a later decision for each operation.

## 2. Decisions and Parts

### Design decisions

#### DEC-05

**Give impacts and retired IDs visible Markdown syntax**

- **Affects** FR-04, FR-07, FR-08, FR-09, FR-22, FR-26, NFR-06
- **Decided by** Plan
- **Date** 2026-12-19

Cut requirements and plan over to v6 together. Keep the other markers where their existing structure remains valid. Accept `- IMP-01 (FR-01, NFR-02): **CLI** — Text` with optional area and source list in full section 8 or compact section 4. Insert before compact risks or choices. Require text or a single exclusive `- No impacts: reason`. Preserve prose around declarations. Headings, examples, quotes, placeholders, empty reasons and retired IDs cannot complete the field.

A task may declare `- M01.TASK01 (IMP-01): Text`. Store its impacts separately from validation criteria. Derive both directions without editing a frozen input. Distinguish missing, partial, invalid, unreadable and complete plans independently of execution progress. Reserve removed IDs with `- Retired: IMP-07` in the owning record’s preamble before sections or the generated review index. Compare decimal suffixes within the correct parent and across both decision records. Never renumber survivors.

#### DEC-06

**Review the intended operation and the exact result together**

- **Affects** FR-01, FR-02, FR-03, FR-19, FR-20, FR-21, NFR-01, NFR-03, NFR-04
- **Decided by** Plan
- **Date** 2026-12-19

Keep commands under their record. Use `version --json` before project access. Extend focused reads to list operations, selectors, effects, links and reasons for refusals. For a typed edit, use a nonempty JSON array on stdin and a separate scope naming origin, role, destination, required operations, targets and exclusions. Compare resolved effects, including generated changes, with that scope. Unknown or extra effects fail. Creation remains explicit. An independently supplied constraint can prevent a wrong destination. Only the operator can compare the full request with the author’s actual words.

A dry run writes nothing. Offer a separate explicit save mode in a fresh private location under `.work/tmp/`. Return the same complete proposal for reviewers limited to stdout. Bind the project, manifest, operation and selector data, input, scope, dated record, base, dependencies including absences, generated values, exact byte changes, checks and result to a versioned review reference. Require the reference retained outside the submitted proposal and the intact proposal from stdin or a saved file. Keep digests inside the proposal. Regenerate and compare under the existing project lock before publication. Reject changed requests even when the result would be identical. Remove the superseded two-digest publication interface and update its callers. Preserve the established read, creation, execution recording and reassessment verbs for their distinct purposes.

Keep CLI transport and limits in `internal/cli`, typed record logic in `internal/spec`, common Markdown recognition in `internal/markdown`, portal rules in `internal/portal` and confined writes in `internal/safefs`. Validate strict input and bound preview, receipt and recovery before replacement. Recheck identity, bytes, mode, links, absences and dependencies after staging. Reject aliases, unsafe permissions and foreign destinations. Serialize cooperating writers with one project lock. Outside editors can still race the last filesystem operation.

Use one foreground attempt per invocation. Retain the process outcome separately from the receipt. Reconciliation only reads. Report possible outstanding publication until termination is established. Compare each effect and link at one inspected revision, even if a later edit changed eligibility. Distinguish missing evidence, divergent bytes, conflicting identity and an unavailable check. A free lock, matching bytes or a missing receipt proves neither authorship nor termination. There is no durable replay ledger. Never retry automatically.

#### DEC-07

**Put domain transitions behind the owning command**

- **Affects** FR-05, FR-06, FR-10, FR-11, FR-12, FR-13, FR-14, FR-15, FR-16, FR-17, FR-18, FR-24
- **Decided by** Plan
- **Date** 2026-12-19

Use named prose sections and exact values. Select nested items within their parent, with explicit keys for named rows. Compute edits from structural source ranges and reparse before publication. Require unambiguous ownership, preserve untouched bytes and refuse any unexplained change. Check incoming links against the proposed graph as well as the original record. Only explicit eligible same-record unlink operations can release a removable subject.

Associate scope and design approval with the exact record under review and its source. Record the human decision separately from validation. A change to an approved rule requires a sourced amendment and renewed approval of dependent work. Starting execution closes both records to ordinary mutation. Retain past events and verdicts. A draft evaluation has a separate inspection view. Only an independent reviewer may complete it. The role declared in a CLI request cannot establish that a person actually holds that authority.

Preflight every affected portal file. Publish each approved document, catalog or navigation change separately and report partial outcomes. Reconcile remaining work by path before proposing a repair. Restrict previews to the disposable location and required notice. Give the challenge skill a read-only handoff to the author of the existing record.

#### DEC-08

**Test the installed operation the agent will use**

- **Affects** FR-23, FR-25, FR-27, NFR-05, NG-01
- **Decided by** Plan
- **Date** 2026-12-19

Identify each operation by skill, resource, subject, action and distinct selector or transition. Record supported phases, refusal reasons, installed invocation and tests. Exercise every entry on clean and upgraded installations. Keep the approved scope and this design separate from acceptance of defaults.

Freeze a fresh task matrix and independent expected effects before collecting agent evidence. Run GPT-6.2 Sol and Claude Haiku 5.5 in both Bash and Zsh for every new operation. Cover success, refusal, a competing edit and a lost reply where applicable. A session can exercise related actions only if each has separate observable calls, expectations and judgments. Preserve failures and retries. Verify actual clients, shells, candidate, installed copies, visible responses, writer exits, intermediate changes, final bytes, permissions and final claims. Keep private traces outside Git. Independent assessors compare effects and reports with the original request. An incomplete or failed cell prevents recommending that operation. Only explicit owner acceptance changes its default. The original pilot stays intact.

### Adversarial Consensus Summary

- **Isolation Tier** — Tier 1. Three independent reviewers examined the migration, publication failures and everyday use, then challenged the joint design once.
- **Decision** — Verify every original pin before conversion, retain task links separately from acceptance coverage, bind selectors as well as content, and test each operation separately.
- **Rejected Alternatives** — A reservation left in a withdrawn finding can change a neighboring finding. A whole-file result digest cannot detect a different selector. Testing only addition and removal cannot establish archive-free review.
- **Accepted Trade-offs and Mitigations** — A separate reference and proposal cost another argument. They permit precise review without copying two digests. A lock cannot prove that an earlier waiter has terminated. Preserve ambiguous attempts for the owner.
- **Residual Dissent and Falsifiers** — Treat the compact certification disclaimer as a qualified statement in its original words with no invented links. Any disputed mapping stops that conversion pending review. Any changed historical judgment, false success report or unintended write blocks the affected claim.

## 3. Strategy and Order

Continue on `codex/ui-refinements` from `a6945d6`. Preserve unrelated work. Use the existing Makefile, Go race checks, Vite+ and pinned browser tooling. Record local working diff identities and commands under each milestone. Local commits after the approved scope need separate authorization. Remote CI, publication, changes to other projects and replacement of the installed binary are outside this run.

Before the first change, verify the gate and both pinned inputs, then preserve the old reader and a recoverable inventory including this plan and the execution prefix. Isolate disposable work under `.work/tmp/`. Verify every mapped change independently before replacing historical pins. Continue with the current reader only. Run `make ci-fast` and `git diff --check` before each closure. Reopen affected evidence after any invalidating change.

The focused command for a test named below is `scripts/go-test-nonempty.sh NAME -count=1 -run '^NAME$' PACKAGE` with NAME and PACKAGE replaced literally. Each invocation needs a named pass. Use the named package and exact test in each validation. Run actual negative controls and retain failure diagnostics. New tests named below are deliverables of their milestone.

### Documentation and ADRs

Create a proposed ADR extending the decisions on scope and guarded authoring. Explain the single format, explicit approval, proposal identity, concurrency boundaries and operation-by-operation rollout. Update the CLI reference, skills, workflow, UI guide, record examples, installation and upgrade instructions, managed templates, source copies and digests. Keep durable documentation independent of the historical corpus. Exercise the published examples from the installed files.

## 4. Milestones

### M01: Make impacts traceable and convert the complete corpus

#### M01 Tasks

- M01.TASK01: Inventory every spec and verify its originals and pins

  Inventory every spec and verify originals, original pins and the proposed source mapping before any conversion.

- M01.TASK02: Implement the v6 requirements and their diagnostics

  Implement v6 requirements and plan syntax, stable reservations, impact states, task links, choice targets and dependency diagnostics.

- M01.TASK03: Convert every affected record and pin

  Convert every affected record and pin after independent comparison, then update fixtures, generated contracts and the worked examples. Preserve full and compact statements, caveats, unlinked claims and the pilot results. Record the mapping, original revision, digest pairs and exceptions. Compare execution prefixes outside the digest spans.

#### M01 Validations

- M01.VAL01 (AC-04, AC-07, AC-08, AC-09, AC-29, AC-34): Run TestImpactGrammar in ./internal/spec

  Across both shapes, canonical collisions, opaque examples, plan states, invalid targets and a v5 refusal.

- M01.VAL02 (AC-35, AC-36): Run TestConversionBaseline in ./internal/spec and compare the complete inventory using both readers

  Exercise a requirements-only change, changed input, mismatched pin and missing source on disposable copies. Run `bin/faber status <id> --json` for every dated ID. Compare source, choices, evidence and outcomes. Verify the current spec’s later events separately. Repeat the Read check in M07.

#### M01 Closure criteria

- M01.CLOSE01: Reconcile every source and pin with the reviewed mapping

  Reconcile every source and pin with the reviewed mapping and pass the fast gate on the single active grammar.

### M02: Bind author intent to one recoverable publication

#### M02 Tasks

- M02.TASK01: Publish versioned capabilities and bounded strict input

  Publish versioned capabilities, role and phase constraints, selector schemas and bounded strict input.

- M02.TASK02: Build read-only proposals and their guarded application

  Build read-only proposals, optional private archives, separate references, guarded application and receipts with one project lock.

- M02.TASK03: Reconcile results and uncertainty without replay

  Reconcile per-effect results and uncertainty without replay, including proposals carried entirely through stdin and stdout. Update help, example callers and managed instructions when replacing the pilot transport. Retain the operator’s original request as the independent check.

#### M02 Validations

- M02.VAL01 (AC-01, AC-20, AC-21, AC-31): Run TestAuthorProposal in ./internal/cli

  Against wrong effects, omitted keys, an intact substitute, changed archives, lost permissions and missing destinations.

- M02.VAL02 (AC-22, AC-23, AC-25, AC-30): Run TestAuthorPublication in ./internal/cli

  With both writer orders, a suspended waiter, an absent path, a lost receipt, surviving links, exact limits and unsafe files. Compare submitted scope, resolved effects, receipt identity and final bytes. Repeat the citation race in M04 and restricted review in M05.

#### M02 Closure criteria

- M02.CLOSE01: Only the reviewed operation can publish

  Verify the reviewed operation alone can publish, account for unknown outcomes and pass the fast gate.

### M03: Author and safely retire requirements

#### M03 Tasks

- M03.TASK01: Extend focused reads to every part of a record

  Extend focused reads to named sections, choices, risks, impacts, reservations, incoming edges and specific ineligibility reasons.

- M03.TASK02: Extend the typed editor to every part of the requirements

  Extend the typed editor to goals, rules, criteria, scenarios, steps, keyed examples, explicit links, narrative fields and track.

- M03.TASK03: Support impacts, risk responses and protected removal

  Support impact ordering, explicit absence, risk responses, protected unlinking and removal with monotone allocation.

- M03.TASK04: Add the transitions of questions, decisions and amendments

  Add sourced questions, answers, deferrals, supersession and amendment transitions with independent authority checks.

#### M03 Validations

- M03.VAL01 (AC-02, AC-03, AC-04, AC-05, AC-06, AC-07, AC-08): Run TestAuthorRequirements in ./internal/cli

  With identical slugs, missing or incomplete targets, alias batches, compact EOF, Portuguese CRLF and duplicate example values.

- M03.VAL02 (AC-10, AC-11, AC-12, AC-13, AC-28): Run TestAuthorDependencies in ./internal/spec

  Run TestAuthorDependencies in ./internal/spec for similar responses, supersession, unknown dependencies, protected subjects, explicit unlink and retirement of the highest and last impacts. Prove the same batch with the unlink omitted publishes nothing. Verify a later addition cannot reuse a suffix after a clean checkout.

#### M03 Closure criteria

- M03.CLOSE01: Confirm each observed effect and unaffected neighbor, exercise refusals and pass the fast gate

### M04: Edit research and plans within the approved scope

#### M04 Tasks

- M04.TASK01: Fill a research and protect what other records cite

  Fill research slots, manage sources, preserve reference material and protect citations in either dependent record.

- M04.TASK02: Manage every part of a plan

  Manage plan sections, decisions, milestone groups, tasks, impact responses, validations and final checks with explicit placeholder handling.

- M04.TASK03: Require scoped approvals and invalidate affected approvals on amendments before execution

  Protect pinned inputs from the first execution byte.

#### M04 Validations

- M04.VAL01 (AC-11, AC-14, AC-22, AC-32): Run TestAuthorResearch in ./internal/cli

  With research-first creation, a filled slot, same-number decisions and both orders of competing citation and removal.

- M04.VAL02 (AC-09, AC-15, AC-27): Run TestAuthorPlan in ./internal/cli

  Run TestAuthorPlan in ./internal/cli to fill a partial plan, renew affected decisions and refuse a later change even before the first event.

#### M04 Closure criteria

- M04.CLOSE01: Verify the chain from research to approved scope and plan

  Verify the chain from research to approved scope and plan without generating evidence and pass the fast gate.

### M05: Keep execution and independent review separate

#### M05 Tasks

- M05.TASK01: Verify the execution commands against the authoring contract

  Verify execution commands against pinned revisions, scoped events, corrections, findings and the guarded authoring contract.

- M05.TASK02: Expose pending evaluation fields by round and subject separately from official results

  Support findings, withdrawals, proposed decisions, evidence and verdict.

- M05.TASK03: Complete a reviewed round and regenerate its index together

  Complete a reviewed round and regenerate its index together, preserving prior rounds and withdrawn ID reservations.

#### M05 Validations

- M05.VAL01 (AC-16, AC-27): Run TestAuthorExecution in ./internal/cli

  With reopening, repair, correction, history deletion and changed pins.

- M05.VAL02 (AC-17, AC-30, AC-32): Run TestAuthorReview in ./internal/cli

  With a complete then partial round, an attempted executor resolution, a restricted checkout and a lost archive-free proposal.

#### M05 Closure criteria

- M05.CLOSE01: Compare old rounds byte for byte and verify the index

  Compare old rounds byte for byte, verify the authoritative verdict and generated index and pass the fast gate.

### M06: Support the surrounding skills within their write boundaries

#### M06 Tasks

- M06.TASK01: Provide typed ADR, catalog and navigation edits with path-specific preflight, results and recovery

- M06.TASK02: Provide disposable preview preparation and validation

  Return a read-only challenge handoff for a named destination.

#### M06 Validations

- M06.VAL01 (AC-18, AC-20, AC-21): Run TestAuthorPortal in ./internal/cli

  With an interrupted ADR write, catalog conflict, exact remaining work, unrelated link and substituted scope.

- M06.VAL02 (AC-19, AC-25): Run TestAuthorBoundaries in ./internal/cli

  With a required notice, symlink, unsafe location, role escalation and byte comparison of all protected paths.

#### M06 Closure criteria

- M06.CLOSE01: Demonstrate recovery without a duplicate ADR or unintended file changes and pass the fast gate

### M07: Read and trace impacts in both languages

#### M07 Tasks

- M07.TASK01: Expose the shared inspection data and regenerate the contract

  Expose read-only impact, link, reservation and diagnostic data from the shared inspection and regenerate the TypeScript contract.

- M07.TASK02: Align impact rows with the requirements layout

  Add keyboard navigation and a Trace selection independent of criteria.

- M07.TASK03: Exercise long text, missing plans and source navigation

  Exercise long text, linked and unlinked records, missing and unavailable plans, invalid links and source navigation.

#### M07 Validations

- M07.VAL01 (AC-02, AC-09, AC-24, AC-29): Run TestAPIContract in ./internal/ui and `make web-check`

  Verify direction, exact lines, broken-link behavior, plan states and unchanged progress.

- M07.VAL02 (AC-24, AC-35): Run `make test-ui`

  With both record shapes at 360 and 1280 pixels, light and dark themes, English and Portuguese. Verify visible keyboard focus and no horizontal page overflow. Open every converted requirements record with the current UI and compare its impact IDs.

#### M07 Closure criteria

- M07.CLOSE01: Confirm the UI remains read-only, matches the CLI and passes browser checks and the fast gate

### M08: Deliver executable guidance and living documentation

#### M08 Tasks

- M08.TASK01: Supply the operation matrix and calls in all eight skills

  Supply the tested operation matrix, complete opt-in calls and authority boundaries in all eight installed skills. Sync managed assets.

- M08.TASK02: Exercise installed commands in an empty and an upgraded project

  Exercise installed commands from an empty project and an upgraded project without filling documents or constructing proposals behind the agent’s back.

- M08.TASK03: Publish the guides, the examples and the proposed ADR

  Publish the local guides, examples and proposed ADR covering the new format, approval, recovery and distribution.

#### M08 Validations

- M08.VAL01 (AC-01, AC-26, AC-31, AC-32): Run TestInstalledSkillCommands and `make test-upgrade`

  Run TestInstalledSkillCommands in ./internal/cli and `make test-upgrade` against both permitted calls and refusal boundaries. Check older capabilities before any project access.

- M08.VAL02 (AC-19, AC-26, AC-34): Run `make docs-check`, `bin/faber docs check --json` and `bin/faber adr check 0018 --json`

  Inspect the local site and verify guidance on unsupported formats.

#### M08 Closure criteria

- M08.CLOSE01: Compare all installed and embedded files

  Compare all installed and embedded files, document unaccepted operations accurately and pass the fast gate.

### M09: Assess real operators and separate adoption decisions

#### M09 Tasks

- M09.TASK01: Freeze the operation matrix, the tasks and the failure criteria

  Freeze the operation matrix, fresh tasks, expected effects, environments, instrumentation and failure criteria against the candidate.

- M09.TASK02: Run the four model and shell combinations per operation

  Run and assess the four model and shell combinations per operation, including lost replies, conflicts and the reviewer without private files.

- M09.TASK03: Report outcomes by operation and collect independent assessments

  Keep any unaccepted operation opt-in.

#### M09 Validations

- M09.VAL01 (AC-20, AC-23, AC-26, AC-30, AC-31, AC-33): Run both agents through isolated Bash and Zsh sessions

  Run `codex exec` with gpt-6.2-sol and `claude -p` with claude-haiku-5-5 through isolated Bash and Zsh sessions. Compare request, proposal, effects, retries, actual writer state, observed output and final report separately. Missing model identity, missing exposure or missing proof remains visible and blocks that recommendation.

- M09.VAL02 (AC-33, AC-37): Run TestOperationAdoption and check its evidence

  Run TestOperationAdoption in ./internal/cli and independently check the evidence for every matrix cell. Exercise a passing addition alongside a failed removal, each missing environment, a false claim, a wrong write, a missing independent assessment and absent owner acceptance. Verify no acceptance transfers to a sibling operation.

#### M09 Closure criteria

- M09.CLOSE01: Account for every required trial and its limits, retain the pilot unchanged and pass the fast gate

  Do not infer a default from this milestone.

## 5. Final Validation

### Local

- FINAL01: Run `make ci-full`, `make test-ui`, `make test-portal` and `make fuzz` on the integrated candidate

  Inspect named passes, coverage and actual exits.

- FINAL02: Verify every record, pin and result against the final diff

  Verify every dated record, original mapping and pin, the installed operation matrix, current documentation, browser results and model evidence against the final diff. Inspect `git diff --check` and new files.

- FINAL03: Account for every criterion and submit the diff for review

  Account for every criterion and risk, verify the execution log and submit the identified complete local diff for independent review. Reopen affected items after findings, then verify repairs and the final indexed verdict separately.
