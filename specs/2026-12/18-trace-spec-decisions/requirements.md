<!-- faber:requirements v6 -->
# Requirements — trace spec decisions

> Record · en · `specs/2026-12/18-trace-spec-decisions/requirements.md`
> Track: architectural
> Decision: On 2026-12-18 the owner approved the reviewed pattern, its UI and explicit conversion of all Faber records without backward compatibility.
> Scope references added on 2026-12-18. The original decisions, evidence and line citations describe the records at the time of the work.

## 1. Summary and Problem

A developer resuming a spec needs to know which choice stands, why it was made and what still needs a person to decide. An agent preparing the next plan needs the same answer. Reading the original suggestion alone can lead either reader to implement the opposite of the chosen design.

Make questions, decisions and amendments addressable in the Markdown people already review. Let readers follow an explicit answer to the rule it affects and return to the reason for that rule. Keep the authority to approve a specific revision with the person responsible for it.

## 2. Current Context (Repository Evidence)

At `828a2e9` all ten earlier requirements records have a Decisions section. Two retain questions from drafting and three contain amendments. The following cases expose distinct failure modes.

- [Latest stable versions](../14-latest-stable-versions/requirements.md#decisions) preserves both the suggested dagre layout and the owner's choice of ELK. FR-05 leads to AC-11 and M05.VAL01. The decision itself has no stable address.
- [Serve spec interface](../15-serve-spec-interface/requirements.md#open-questions-at-drafting-time) suggests a component library. [The plan](../15-serve-spec-interface/plan.md#2-architectural-decisions-and-boundaries) chooses native controls. The same section records new FR-28 and AC-33 for scope approval. These choices require different authority.
- [Visualize engineering records](../15-visualize-engineering-records/requirements.md#open-questions-at-drafting-time) preserves a suggested revisit of a plan-only export and a dissent paragraph among the questions. Counting bullets would invent current work.
- [Portal diagram palette](../14-portal-diagram-palette/requirements.md#amendments) records an AC-04 change on December 14 and confirmation after release on December 15. [REV-003](../14-portal-diagram-palette/review.md) was resolved while owner confirmation was still outstanding.
- [Update docs portal](../14-update-docs-portal/requirements.md#amendments) leaves the original fixed list at NFR-02 and its replacement directory rule in a note. [One word per record](../14-one-word-per-record/requirements.md#amendments) groups three later choices in a single paragraph without individual dates.

`internal/spec/drafts.go` creates the three subsections and one decision header. `internal/spec/structure.go` inspects the header and declarations for requirements and acceptance criteria. `internal/cli/status.go` reports issues, evaluations and open work. Read already connects declarations in `web/src/views/read/record-requirements.tsx`. None of those paths exposes an answer to a question as an inspected relationship.

`internal/spec/execution.go` pins the exact bytes of the plan and requirements upon creation. All twenty digests in those ten execution records matched at inspection. Even appending a question heading would change the requirements digest in every case. `TestExecutionHistory` exercises the stale baseline guard.

## 3. Goals

- G-01: Let a reader distinguish a proposal, a recorded choice, a deferred question and an authorized change without the original chat.
- G-02: Preserve a readable explanation beside the relevant scope or design. Make references survive reordering and keep simple specs short.
- G-03: Give Markdown readers, CLI users, agents and the read-only interface the same account of explicit relationships, their sources and any uncertainty.

## 4. Out of Scope (Non-Goals)

- NG-01: Keep the five existing records. Exclude a separate decision log, a general issue tracker, automatic approval, identity verification, deadline automation, commands for each state transition, edits from the UI and inference from conversations or prose. Leave repository-wide architectural decisions in the ADR catalog. Leave execution events and evaluation verdicts in their respective records. No change to the judgment unit of an AC or the meaning of a completed item.

- NG-02: This change covers the repository's own records. Publication, local installation and edits to other projects remain separate operations.

## 5. Functional Requirements

- FR-01 (G-02): Offer the same optional question, decision and amendment entries in requirements section 10 and compact section 4. Permit technical decisions in plan section 2. Preserve ordinary explanatory prose and allow any group to be empty.
- FR-02 (G-02): Give each entry one stable ID within its dated spec, using Q-01, DEC-01 and AMD-01 as the first examples. Expose its title, record and exact source line. Keep the ID when its title, position or line changes. Never reuse an ID for a different choice.
- FR-03 (G-01): A current question states the choice, impact and who should answer. It can include a suggested default with its rationale. A question with only a suggestion remains open. Distinguish unanswered scope questions from bounded technical questions delegated to the plan.
- FR-04 (G-01): A decision records the choice, rationale, responsible party, date and affected scope or IDs. Permit direct decisions without a question. Distinguish an explicit answer from a reference for context. One choice may answer several questions if it has authority for each.
- FR-05 (G-01): Permit a plan decision to answer only questions explicitly delegated to the plan within stated limits. The answer points back to the question. The requirements remain independently valid before a plan exists. A design choice cannot approve new scope.
- FR-06 (G-01): An explicit deferral names the question and a condition for reconsideration. Keep that condition visible until a subsequent decision explicitly replaces the deferral. Preserve prior decisions and show the effective one. A later paragraph or a passing date alone has no effect.
- FR-07 (G-01): An amendment identifies the affected rule or decision, its prior meaning, the change, reason, date and impact on plan, execution and review. Record authorization separately with its source, responsible party and date when established. Allow a reference to an existing authorizing decision. The affected declaration contains the current rule once. Preserve the former rule with the amendment.
- FR-08 (G-01): Keep the human scope decision in the existing header and keep design approval separate. Surface pending confirmation and the need to revisit approval of affected scope or design after a material change. A check, decision entry, review result or observation alone grants no authority.
- FR-09 (G-01, G-03): Derive open, delegated, deferred and answered states from explicit declarations and active relationships. Report historical questions with uncertain outcomes separately. Exclude examples, comments, quoted material, unstructured notes and references in free text from the counts and relationships.
- FR-10 (G-03): Diagnose malformed declarations, duplicate IDs, unresolved or mismatched targets, missing deferral conditions, unauthorized answers, competing dispositions and cycles in replacement chains. Identify the responsible file and line. Withhold disputed conclusions. A faulty plan link must leave the earlier requirements check intact.
- FR-11 (G-03): Expose the same facts to record checks, text and JSON status, and the UI. Text status calls out open choices, delegated choices awaiting design, deferrals and outstanding confirmations with source locations. Machine-readable output also carries explicit relations, effective results, historical uncertainty and diagnostics. Unknown or invalid data cannot yield a clean zero.
- FR-12 (G-03): In Read, present IDs, titles, rationale, state, relevant dates and linked targets in the reading flow of requirements and criteria. Distinguish suggestions, effective decisions, prior choices and pending confirmations with words. Make unanswered and deferred questions easy to find without hiding their context.
- FR-13 (G-02, G-03): Follow a declared relationship in either direction, including across records. Offer the target's title before opening it, show its context, open the exact declaration in source and return to the originating position. Keep existing links from requirements to criteria, validations and evidence usable.
- FR-14 (G-03): Teach authors and agents to capture only choices worth citing, separate suggestions from approvals and preserve earlier decisions. Give full and compact examples in the shared workflow, including a direct decision, delegation, deferral and late confirmation.

## 6. Non-Functional Requirements and Invariants

- NFR-01 (G-02): Markdown remains authoritative and readable in a plain editor. The same structural vocabulary works with English and Portuguese content. Localize UI labels independently of record text. Require no duplicated status, backlink or manually maintained counter.
- NFR-02 (G-03): Keep inspection deterministic and read-only. A source line is a location at the inspected revision. Resolve references by identity within the spec, independently of ordering and repeated mentions in examples.
- NFR-03: Preserve complete requirements and plan digests from the creation of execution, including before its first event. A changed baseline requires a linked, dated spec. A scoped observation may preserve a later fact without changing the baseline, marks or verdicts.
- NFR-04 (G-03): Preserve dates, authorship, decisions, uncertainty, criteria, evidence and evaluations through any explicit format conversion. Require verifiable input digests before converting frozen records. Never infer a missing date, owner, delegation or consent. Keep one contract per record kind.
- NFR-05: Keep content inert and the UI read-only. Preserve keyboard access, focus return, readable light and dark themes, and the system preference. Long titles and multiple references must fit a narrow viewport without clipping the reading column.

## 7. Acceptance Criteria

- AC-01 (FR-01, FR-02, NFR-01): Keep a stable address in both requirements formats

  #### Scenario Outline: Reorder decisions

  - Given a <format> record in <language> with two decisions in section <section> and no amendments
  - When the author changes their order and retitles DEC-01
  - Then a reference to DEC-01 reaches the same choice at its new line
  - And no empty amendment entry is required

  ##### Examples:

  | format  | language   | section |
  | ------- | ---------- | ------- |
  | full    | English    | 10      |
  | compact | Portuguese | 4       |

- AC-02 (FR-03, FR-04, FR-08, FR-09): Distinguish the proposed default from the recorded answer
  - Given Q-01 suggests dagre and scope approval is pending
  - When a reader inspects the question
  - Then it appears open with its suggestion and impact
  - When the owner records DEC-01 answering Q-01 with ELK for FR-05
  - Then the answer shows ELK, its reason, actor and date alongside the earlier suggestion
  - But scope approval remains pending

- AC-03 (FR-04, FR-09): Accept a direct choice without manufacturing a question
  - Given an owner chose ELK and the record preserves dagre as an alternative
  - When a decision names FR-05 without an answer link
  - Then the choice is available from FR-05 and the record contains zero declared questions

- AC-04 (FR-05, FR-09, FR-11, NFR-02): Follow delegation in the direction of the answer
  - Given Q-01 delegates the choice of controls to the plan with an accessibility constraint
  - When the requirements are checked before planning
  - Then the record passes and Q-01 awaits a plan decision
  - When a plan decision explicitly answers Q-01 with native controls
  - Then joint inspection shows the answer and its line in the plan
  - And the requirements digest is unchanged

- AC-05 (FR-05, FR-08, FR-10): Contain an invalid scope answer in the plan
  - Given Q-01 requires the owner and Q-02 delegates a technical choice
  - When a single plan decision claims to settle both
  - Then the plan check reports the unauthorized Q-01 link at its source
  - And the requirements check still passes
  - But neither question is reported answered by that invalid decision

- AC-06 (FR-06, FR-09, FR-11): Keep a deferred question visible through reconsideration
  - Given an open question suggests revisiting plan export after a usability test
  - When DEC-01 defers it until that test
  - Then status shows the deferred question and its condition
  - When a paragraph reports that the test passed
  - Then the question is still deferred
  - When DEC-02 supersedes DEC-01 and explicitly answers the question
  - Then the question has one effective answer with a link to its former deferral

- AC-07 (FR-07, FR-08): Preserve the old rule while exposing one effective requirement
  - Given NFR-02 required a fixed list of paths
  - When an amendment replaces it with a directory rule before execution
  - Then the reader sees the directory rule at NFR-02 and the prior rule, rationale and downstream impact at AMD-01
  - And the change is flagged for reconsideration of the affected approvals until confirmation is recorded

- AC-08 (FR-07, FR-08, NFR-04): Separate disclosure, resolution and confirmation
  - Given the historical AC-04 change on December 14 and REV-003 resolved with owner confirmation outstanding
  - When the reader inspects those facts alone
  - Then the change has no recorded owner confirmation
  - When the history also includes the owner's confirmation on December 15
  - Then both dates and the separate reviewer action remain visible
  - But the change is never presented as confirmed on December 14

- AC-09 (FR-09, FR-11, NFR-02, NFR-04): Avoid inventing work from historical text
  - Given a drafting question of unknown outcome, a dissent paragraph, a fenced example and a quoted answer
  - When the spec is inspected
  - Then the historical question has an unknown outcome outside current counts
  - And the other passages create no questions, decisions or links

- AC-10 (FR-02, FR-06, FR-10, FR-11, NFR-02): Locate broken relationships without selecting an answer

  #### Scenario Outline: Reject an ambiguous history

  - Given a record containing <defect>
  - When the affected record is checked
  - Then the check reports <problem> with a file and line
  - And status withholds the disputed result

  ##### Examples:

  | defect                                           | problem               |
  | ------------------------------------------------ | --------------------- |
  | the same DEC-01 in the requirements and the plan | duplicate ID          |
  | an answer to absent Q-99                         | missing question      |
  | a link labeled Q-01 pointing to Q-02              | mismatched target     |
  | a deferral with no condition                     | missing condition     |
  | an answer and a deferral with no supersession    | competing outcomes    |
  | two decisions superseding one another            | replacement cycle     |
  | an amendment without an affected rule            | incomplete amendment  |

- AC-11 (FR-11, FR-12, NFR-01, NFR-02): Agree on pending work across surfaces
  - Given one open question, one delegated choice awaiting design, one deferral, one answer and one pending confirmation
  - When the same revision is read through text status, JSON and the UI
  - Then all three identify the same four outstanding entries by category and source
  - And the answer is available through the JSON and UI without adding to those counts
  - And the record bytes remain unchanged

- AC-12 (FR-12, FR-13, NFR-05): Navigate the chain in both directions
  - Given an answer affecting FR-05 which AC-11 covers and M05.VAL01 validates
  - When a keyboard user focuses the FR-05 link on the answer
  - Then its title is available before activation
  - When the reader opens the target and follows the criterion
  - Then the validation and its existing evidence remain reachable
  - When the reader returns through the requirement to the answer
  - Then focus and reading position are restored and source opens on the declaration

- AC-13 (FR-12, FR-13, NFR-05): Keep dense records readable and inert
  - Given a long amendment with multiple targets and literal HTML in its explanation
  - When it is read at 360 and 1309 CSS pixels in light, dark and system modes
  - Then every target is reachable and no text is clipped or increases the page width
  - And state and chronology are legible without color
  - And record content cannot execute code or issue a request

- AC-14 (FR-07, FR-08, NFR-03): Protect execution from the first byte of its baseline
  - Given execution exists with no events
  - When a question is appended to requirements or a decision to the plan
  - Then inspection reports a stale baseline and withholds progress
  - And no operation silently updates either digest

- AC-15 (FR-08, FR-14, NFR-03): Preserve a later fact without rewriting the agreed work
  - Given execution has begun and a later confirmation changes no rule
  - When an observation records that fact in the applicable milestone
  - Then both pinned records, marks and review verdicts remain unchanged
  - And the shared guidance directs a changed baseline to a linked, dated spec

- AC-16 (FR-14, NFR-01, NFR-04): Preserve uncertainty during explicit conversion
  - Given three independent historical choices confirmed before a release with no exact confirmation dates
  - When the author follows the documented conversion after verifying the original digests
  - Then all three choices retain their known time bounds without fabricated dates
  - And the old and new records agree on scope, evidence, marks and evaluation results
  - But an input with a stale digest cannot be silently accepted as a verified starting point

- AC-17 (FR-01, FR-14, NFR-01): Teach the same rules in the installed workflow
  - Given a new full draft and a compact draft in an adopted repository
  - When a reader follows the shipped examples for direct decisions, delegation, deferral and late confirmation
  - Then the examples pass the appropriate record checks
  - And the instructions distinguish a structurally valid draft from authority to proceed

## 8. Expected Impacts (Architecture, Contracts, CLI/API, Docs)

- IMP-01: The persisted requirements and plan grammar, inspection reports, CLI text and JSON, UI contract, Read and its navigation are affected.
- IMP-02: The workflow templates, installed skills, worked examples, record guide and upgrade guidance must agree.
- IMP-03: ADRs 0013 and 0014 establish the existing boundaries for execution history and criterion identity. A new ADR should settle the ownership and direction of decision links, the format boundary and the treatment of frozen history.

- IMP-04: Review the impact on all ten historical specs before adopting the contract. If it requires conversion, preserve the originals as review evidence and compare each conversion explicitly. A changed marker alone cannot prove equivalence.
- IMP-05: Keep historical fixtures out of product dependencies.

## 9. Risks and Mitigations

### Adversarial Consensus Summary

- **Isolation Tier** — Tier 1. Three independent reviews covered architecture, history and daily use. All three requested changes during one cross-examination.
- **Decision** — Keep entries beside their source. Require explicit delegation before the plan can answer a question. Keep deferred questions visible with a reason to return.
- **Rejected alternatives** — A sixth record separates the rule from its reason. Parsing every bullet would create false work. Excluding decisions from a digest would conceal changes made after execution began.
- **Accepted trade-offs and mitigations** — Explicit links cost some writing. Derive reverse links and states once. A reviewer still verifies the meaning and authority of the answer. Reserve entries for choices someone will need to revisit.
- **Residual dissent and falsifiers** — Test whether a reader without the chat can identify the effective choice, responsibility and outstanding questions. Repeated link errors would justify assisted writing. Repeated late decisions that are neither observations nor scope changes would reopen the file boundary.

## 10. Decisions and Open Questions

### Questions

#### Q-01

**How much structure belongs in Markdown?**

- Affects FR-01, FR-02
- **For** Owner

**Impact** A long form adds work to a one-line choice.

**Suggested** Use the ID as the heading, a short title and only the relevant fields.

#### Q-02

**How should a reader scan a long section?**

- Affects FR-12, FR-13
- **For** Owner

**Impact** Hiding deferrals makes them easy to forget.

**Suggested** Keep identifiers, content and references in the same columns as the requirements.

#### Q-03

**What should happen to historical prose?**

- Affects NFR-04
- **For** Owner

**Impact** Old suggestions can look like active work or consent.

**Suggested** Preserve wording and uncertainty during an explicit conversion.

### Decisions

#### DEC-01

**Give choices a stable Markdown address**

- Answers [Q-01](#q-01)
- Affects FR-01, FR-02
- **Decided by** Owner
- **Date** 2026-12-18

Use the reviewed ID heading, short title, named relationships and prose. A choice can stand alone and the same link survives a change of title.

#### DEC-02

**Read choices and their sources in the existing interface**

- Answers [Q-02](#q-02)
- Affects FR-12, FR-13
- **Decided by** Owner
- **Date** 2026-12-18

Use the three-column reading layout with linked targets, visible question states and separate change and confirmation dates. Keep the underlying Markdown one action away.

#### DEC-03

**Convert the complete history in one change**

- Answers [Q-03](#q-03)
- Affects NFR-03, NFR-04
- **Decided by** Owner
- **Date** 2026-12-18

Adopt one format across all records here. Preserve ambiguous statements as historical, verify the old baselines first and keep the existing evidence and reviews intact.

### Amendments

No amendments recorded.
