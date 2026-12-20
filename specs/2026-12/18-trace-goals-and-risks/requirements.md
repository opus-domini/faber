<!-- faber:requirements v6 -->
# Requirements — trace goals and risks

> Record · en · `specs/2026-12/18-trace-goals-and-risks/requirements.md`
> Track: architectural
> Decision: The owner approved the illustrated scope, UI and conversion of all existing records on 2026-12-18.

## 1. Summary and Problem

A reader of the portal review has to count paragraphs to learn what “Goal 2” meant. Moving a paragraph changes the apparent promise. Another reader sees a passing outage check next to a finding about the same outage. They need to know which behavior the check exercised and which consequence remained possible.

Give people and agents stable references for the objectives, boundaries and risks they need to discuss. A person with only a Markdown reader should understand what could go wrong, what the team proposes to do about it and where to check the claim. The CLI and the interface should expose the same explicit relationships.

## 2. Current Context (Repository Evidence)

Of the eleven specs at `31d0152`, ten use full requirements. Four full records name an FR, NFR or AC by ID in section 9. The following paths start at `specs/2026-12/`.

| Record | What a reader has to recover |
| --- | --- |
| `14-portal-diagram-palette` | `review.md` line 99 cites “Goal 2” and FR-03. The paragraphs at `requirements.md` lines 35–39 have no names. The exclusion at line 47 includes a promise about `classDef` already tested through FR-07 and AC-06. |
| `14-latest-stable-versions` | The exclusion at `requirements.md` line 72 matters when separating two changes on the same branch at `review.md` line 40. |
| `14-update-docs-portal` | One risk at `requirements.md` line 203 has three safeguards and one check. Repeated descriptions drifted apart, as `review.md` lines 133–137 show. |
| `15-serve-spec-interface` | `requirements.md` lines 653–657 distinguish stale data, an outage and loss of export. AC-33 passed on the loaded Plan. Opening an unloaded view lost the page in the same evaluation. See `review.md` lines 231–248 and the later resolution at line 480. |
| `13-teach-engineering-workflow` and `18-trace-spec-decisions` | One compact paragraph at line 56 describes risks and responses. The latter record's section 9 consists of a challenge summary. Its bullets explain a choice. |

`internal/spec/structure.go` requires every family it registers and reserves parenthesized requirement links for ACs. `internal/spec/choice_links.go` restricts the targets of `Affects` and `Changes`. `TestCriterionTrace`, `TestChoiceBoundaries` and `TestChoicesFreezeWithExecution` protect these contracts and the execution pins. Read pairs declarations and references in `web/src/views/read/record-requirements.tsx` and `record-choices.tsx`.

## 3. Goals

- G-01: Let reviewers cite the same objective or boundary after a reorder. Let agents find the rules behind an objective without comparing sentences.

- G-02: Keep risks and their responses together. Distinguish a safeguard, a verified example and a person's decision to accept a remaining consequence.

- G-03: Keep short records short. Make every reference findable with a text editor and navigable in Read.

## 4. Out of Scope (Non-Goals)

- NG-01: No separate register, mitigation ID, risk score, owner matrix, automatic acceptance or completion percentage.

Keep the problem, context, impacts, diagrams, challenge summaries and incidental bullets in prose.

- NG-02: No new plan item, evidence event or verdict type. No cross-spec resolution, background inference, editor, approval gate or second source of truth in the UI.

## 5. Functional Requirements

- FR-01 (G-01): Allow optional top-level items `- G-01: outcome`, `- NG-01: boundary` and `- RISK-01: possible event and consequence`. Use exact uppercase prefixes, at least two decimal digits and nonempty text. Keep each ID unique within its spec and stable through reordering and retitling. Allow gaps.
- FR-02 (G-01, G-03): In full requirements use sections 3, 4 and 9 respectively. In compact requirements put both scope families in section 1 and risks in 4, outside choice entries. Allow ordinary prose between items. Require no new headings, quotas or placeholders.
- FR-03 (G-01): Allow FRs and NFRs to cite one or more declared goals once, as in `- FR-07 (G-01, G-02): …`. Allow rules with no goal link. ACs continue to cite only FRs and NFRs. Derive the reverse links.
- FR-04 (G-01): Teach authors to cite an exclusion with NG and put any mandatory preservation or prohibited behavior in an FR or NFR with its own criterion. Display each in its own section. The author and reviewer judge the distinction.
- FR-05 (G-02): Keep zero or more two-space-indented items under each risk in reading order. Write `- Mitigation: explanation` for prose or `- Mitigation (FR-01, NFR-01): explanation` for a response backed by rules. Several responses may cite the same rule, including across risks. Store the operative rule once.
- FR-06 (G-02): Write `- Check (AC-01): situation exercised` under a risk for a check. Allow one or more ACs per check and several checks per risk. Require text for each response. Keep its own targets with it. A mitigation or check can stand alone under its risk.
- FR-07 (G-01, G-02): Extend `Affects` on questions and decisions and `Changes` on amendments to G, NG and RISK. Apply existing ownership, authority, supersession and amendment rules. Resolve allowed plan links back to requirements. Show the words, author and date of an explicit acceptance. A relation alone grants no authority.
- FR-08 (G-01): Diagnose malformed, duplicate and misplaced declarations, empty fields, invalid responses, repeated targets within one list, dangling references and wrong target families at the offending file and line. Keep the current distinction between incomplete drafts and invalid links. Never select an ambiguous target.
- FR-09 (G-03): Expose the same IDs, kinds, text, locations, ordered responses, explicit links, backlinks and diagnostics in inspection, `faber status --json` and the read-only UI API. Preserve the original text in `faber requirements show`. Checks and status agree on validity.
- FR-10 (G-03): In Read align the new IDs on the left at the same size as FRs and ACs. Put text and labeled responses in the middle. Put only linked IDs on the right, stacked and aligned with the corresponding response. Use the destination's color for its ID and links.
- FR-11 (G-03): Show the relationship and target title or text on hover and focus. Open the target by pointer or keyboard, reach its source and return with focus on the referring link. Offer the reverse path from each target.
- FR-12 (G-02): From a check reach the existing criterion, validations, events and evaluation-specific results through their own records. Keep a finding and its resolution in their original rounds. Limit the claim to the example exercised.
- FR-13 (G-03): Teach when to assign an ID in the record guide, installed workflow and worked examples. Include a full example with shared controls, a compact example with plain prose and a decision addressing a consequence. Distinguish editorial examples from approved history.

### Proposed notation

This excerpt shortens the outage example. The scope and risk IDs and the links to them are proposed. The existing AC-33 declaration and the other sections are omitted here.

```markdown
## 3. Goals

- G-02: Readers can tell how current the information on screen is.

## 4. Out of Scope (Non-Goals)

- NG-01: Exporting a spec as an offline file is outside this release.

## 5. Functional Requirements

- FR-07 (G-02): Show when the records were last read.
- FR-28 (G-02): Keep the last reading and selection if a refresh fails.

## 9. Risks and Mitigations

- RISK-01: An outage can make readers lose the plan they are inspecting.
  - Mitigation (FR-28): Preserve the last successful reading.
  - Check (AC-33): Stop the server with the Plan already open.
```

## 6. Non-Functional Requirements and Invariants

- NFR-01 (G-03): A plain Markdown viewer shows the declaration and nested responses in order without extensions, side files or generated anchors. Structural tokens stay in English and content follows the record language. Read only explicit declarations in active Markdown.
- NFR-02 (G-02): Resolve links deterministically within one spec. No inferred relationship from text, proximity or matching titles. New IDs contribute zero units to plan progress, check totals and review results. A passing check or resolved finding cannot close a risk.
- NFR-03 (G-03): Preserve readable source, keyboard access, visible focus, color-independent identification and inert rendering in both themes. At 360 and 1280 CSS pixels keep long text and all target IDs reachable without page-wide horizontal scrolling.
- NFR-04: Keep one supported grammar per record kind and the complete execution pins. Any authorized conversion must verify the original pins before edits and compare its result against preserved originals. Retain the meaning of earlier judgments and disclose missing history.

## 7. Acceptance Criteria

- AC-01 (FR-01, FR-03): Keep the address of a reordered goal
  - Given FR-03 cites G-02 in the palette draft
  - When I move that goal above G-01 and edit its wording
  - Then FR-03 still leads to G-02 and its new wording
  - And the reverse link still leads to FR-03 at its current line

- AC-02 (FR-01, FR-02, NFR-01): Use the existing sections in both forms

  #### Scenario Outline: Read a scoped draft

  - Given a <form> record with goals and boundaries in <scope> and risks in <risks>
  - When I inspect it
  - Then each declaration appears once in source order
  - And the surrounding paragraphs stay in place

  ##### Examples:

  | form | scope | risks |
  | --- | --- | --- |
  | full | sections 3 and 4 respectively | section 9 |
  | compact | section 1 | section 4 |

- AC-03 (FR-02, NFR-01): Leave an ordinary draft alone
  - Given a complete compact tutorial with prose for scope and risks
  - When I check the draft
  - Then the absence of G, NG and RISK produces no issue
  - And a draft with just one NG and no other new family also passes

- AC-04 (FR-03, NFR-02): Serve several objectives without duplicating a rule
  - Given FR-01 cites G-01 and G-02, NFR-01 cites G-02 and FR-02 has no goal
  - When I inspect G-02
  - Then its rules are exactly FR-01 and NFR-01
  - And a criterion citing FR-01 retains only FR-01 as its direct requirement

- AC-05 (FR-04, FR-13, NFR-02): Distinguish a boundary from a guarantee
  - Given the palette example excludes a light theme and requires author colors to prevail
  - When I read it in the guide and in Read
  - Then NG-01 identifies the excluded theme
  - And AC-06 still checks the `classDef` guarantee through FR-07
  - But NG-01 contributes no acceptance result

- AC-06 (FR-05, FR-06, NFR-01): Retain individual responses under the right risk
  - Given a risk with three mitigations and one check citing AC-08
  - And a second risk with a prose response and a rule shared with the first
  - When I compare plain Markdown with inspection
  - Then the four responses stay under the first risk in order with their own targets
  - And the shared rule links back to both risks without copying its body

- AC-07 (FR-05, FR-06, FR-07): Leave an unanswered risk visible
  - Given one risk without a response and a question affecting it
  - And another risk with only a check naming two ACs
  - When I inspect each risk
  - Then the first exposes its question and no response
  - And the second exposes both ACs under the same check and no mitigation

- AC-08 (FR-07, NFR-02): Preserve the authority behind a choice
  - Given an owner decision explicitly accepts the temporary loss of export and affects NG-01 and RISK-02
  - And a technical decision affects RISK-01 without accepting it
  - When I follow the links in either direction
  - Then the first shows its actual wording, owner and date
  - But neither the technical link nor the shared topic records acceptance for RISK-01

- AC-09 (FR-07): Preserve the history of a boundary change
  - Given an amendment changes NG-01 and a plan decision affects G-01
  - When I inspect the scope alone and then with the plan
  - Then the amendment retains its before, after and confirmation in both readings
  - And only the latter reading includes the plan decision
  - And the requirements bytes are identical

- AC-10 (FR-01, FR-02, FR-05, FR-06, FR-08): Diagnose the offending declaration or response

  #### Scenario Outline: Reject an invalid edit

  - Given an otherwise valid draft
  - When I introduce <edit>
  - Then the report identifies the file, offending line and <reason>
  - And the edit creates no usable reference

  ##### Examples:

  | edit | reason |
  | --- | --- |
  | a second G-01 | duplicate ID |
  | NG-1 | malformed ID |
  | a RISK-02 declaration in full section 3 | wrong section |
  | G-03 with only a comment as text | missing description |
  | a top-level Check in the risk section | missing parent |
  | an indented Mitigation with no description | missing response text |
  | a Check with no AC | missing check target |
  | a repeated FR-01 in one mitigation | duplicate target |

- AC-11 (FR-03, FR-06, FR-07, FR-08, NFR-02): Reject the wrong endpoint

  #### Scenario Outline: Resolve a typed relation

  - Given a draft with G-01, NG-01, RISK-01, FR-01 and AC-01
  - When <source> cites <target>
  - Then the reference fails at its own line

  ##### Examples:

  | source | target |
  | --- | --- |
  | an NFR | NG-01 |
  | an AC | G-01 |
  | a mitigation | AC-01 |
  | a check | FR-01 |
  | a decision | RISK-99 present only in a different spec |
  | an amendment | G-99 absent from this spec |

- AC-12 (FR-02, FR-08, NFR-01): Keep examples and commentary inert
  - Given a challenge summary containing ordinary bullets, quoted IDs, a fenced risk example and a diagram
  - When I inspect the record
  - Then the summary contributes no declaration, response, reference or diagnostic
  - And the following real declaration retains its source line

- AC-13 (FR-09, NFR-01): Read one account through every surface
  - Given a Portuguese draft with English structural tokens and two risks
  - When I compare inspection, status JSON and the UI API
  - Then IDs, kinds, text, lines, ordered responses and both directions of each link agree
  - And `faber requirements show` preserves the original Markdown
  - When I break a link
  - Then check, status and the UI identify the same invalid source line

- AC-14 (FR-10, FR-11, NFR-03): Follow a response and return
  - Given one mitigation with both FR and NFR links next to a second response
  - When I scan Read on desktop
  - Then the ID column matches the adjacent requirement and criterion IDs in position and size
  - And only the two target IDs appear stacked beside the first response in their destination colors
  - When I hover or focus either link
  - Then its relation and target text appear
  - When I open it, visit its source and return
  - Then focus and reading position return to that link
  - And from the rule I can follow the reverse path

- AC-15 (FR-10, FR-11, NFR-03): Read long references in both themes
  - Constraint: At 360 and 1280 CSS pixels in light and dark themes, a long unbroken token and several targets produce no overlap or page-wide horizontal scroll. Keyboard focus remains visible. Text identifies the relation without color. Neither a raw tag nor an image in the record runs or loads anything.

- AC-16 (FR-12, NFR-02): Keep the outage counterexample visible
  - Given AC-33 passed on an already loaded Plan and REV-001 described an unloaded view in the same evaluation
  - When I follow the risk's check through AC-33 to M04.VAL10 and its evidence
  - Then I can inspect the tested case and both review facts at that evaluation
  - When I read the later resolution of REV-001
  - Then the original evaluation is unchanged and the risk has no inferred outcome

- AC-17 (FR-09, FR-12, NFR-02): Keep progress comparable
  - Constraint: Two otherwise equivalent examples with and without optional declarations have identical plan and final-check totals, evidence IDs, criterion results and review verdicts.

- AC-18 (FR-13, NFR-01): Teach the same convention in an adopted project
  - Given a fresh installation with the revised record guide and workflow
  - When I follow the compact and full examples
  - Then both check successfully and render as ordinary Markdown
  - And a reader can distinguish an editorial link, an explicit decision and an unanswered risk

- AC-19 (NFR-04): Protect pinned records
  - Given execution already pins the complete requirements and plan
  - When a goal or risk changes in place
  - Then the digest mismatch remains detectable
  - And an attempted conversion with an unverified original stops before a write

- AC-20 (NFR-04): Preserve the meaning of a historical record
  - Constraint: For any authorized conversion, compare original and resulting scope, IDs, events, evaluations, findings, decisions, dates and unknowns. Account for every new ID and relation. A marker change, new proof, invented authority or silent omission cannot establish equivalence.

## 8. Expected Impacts (Architecture, Contracts, CLI/API, Docs)

- IMP-01: The persisted requirements format, allowed plan references, shared inspection, diagnostics, CLI reports, UI data contract and Read navigation change together.
- IMP-02: Update the installed templates and skills, record guide, examples and adoption guidance when the contract ships.

- IMP-03: A new ADR should settle optional declarations, ownership of references, version boundaries and preservation of pinned records alongside ADRs 0013–0015.
- IMP-04: Keep product tests independent of the historical specs.
- IMP-05: A change to scope after execution starts requires a linked spec.

## 9. Risks and Mitigations

- RISK-01: Readers may confuse a passing example with removal of the whole exposure.
  - Mitigation (FR-12): Preserve the exact case and evaluation.
  - Check (AC-16): Use the two outage outcomes.
- RISK-02: Requiring IDs for every sentence makes small specs harder to read.
  - Mitigation (FR-02): Keep prose valid.
  - Check (AC-03): Exercise the compact tutorial.
- RISK-03: Classifying prose during conversion can invent intent.
  - Mitigation (NFR-04): Compare with the original, keep uncertainty visible and leave ambiguous prose alone.
  - Check (AC-20): Compare historical records, judgments and evidence before and after conversion.

### Adversarial Consensus Summary

- **Isolation Tier** — Tier 1. Three independent reviewers considered human reading, the CLI and agent contract, and the strongest case for keeping prose. Each revised a point in one cross-examination at `31d0152`.
- **Decision** — Use optional, stable local addresses for independently cited goals, exclusions and risks. Nest responses under the risk.
- **Rejected alternatives** — Position breaks after a reorder. Numbering every bullet invents structure. Separate mitigation IDs repeat obligations already owned by rules, checks or decisions.
- **Accepted trade-offs and mitigations** — Some prose remains unindexed. Write each relationship once and derive backlinks. Keep human judgment for residual exposure.
- **Residual dissent and falsifiers** — Compare a goal's derived rule list with the annotation cost on the rules. If readers still count paragraphs, revisit the threshold for assigning IDs. Reconsider a separate mitigation only if a shared response has its own lifecycle that no existing record can express.

## 10. Decisions and Open Questions

### Questions

#### Q-01

**How should readers distinguish several responses to one risk?**

- **For** Owner
- Affects FR-05, FR-06, FR-10, FR-11

**Impact** A single list of target IDs beside the risk can obscure which safeguard a check exercises.

**Suggested** Keep each response on its own line, with its label in the text and its own links aligned on the right. Keep repeated labels visible in plain Markdown.

#### Q-02

**Which historical passages should gain new references during adoption?**

- **For** Owner
- Affects FR-13, NFR-04, RISK-03

**Impact** A new link can make an editorial interpretation look like a decision that the original team made.

**Suggested** Review each record against its verified original. Identify only independently cited or unambiguous items, preserve uncertain prose and disclose editorial additions. Confirm the conversion scope before changing history.

### Decisions

#### DEC-01

**Keep optional addresses and group responses by risk**

- Affects FR-01, FR-02, FR-05, FR-06
- **Decided by** Owner
- **Date** 2026-12-18

The owner chose this direction for specification and visual review after the adversarial comparison. Keep goals, exclusions and risks in the requirements. A response can cite an existing rule or criterion without acquiring a second identity. The full scope and layout remain under review.

#### DEC-02

**Align responses with their own targets**

- Answers [Q-01](#q-01)
- Affects FR-05, FR-06, FR-10, FR-11
- **Decided by** Owner
- **Date** 2026-12-18

Keep each mitigation or check on a separate row under its risk. Show the relationship and target text on hover or focus. Use one column of target IDs in the colors of their declarations.

#### DEC-03

**Convert the complete Faber history in one change**

- Answers [Q-02](#q-02)
- Affects FR-13, NFR-04, RISK-03
- **Decided by** Owner
- **Date** 2026-12-18

Adopt one format across all specs in this repository. Make editorial links explicit, preserve uncertain prose and review evidence, and retire the old grammar.

### Amendments
