<!-- faber:requirements v6 -->
# Requirements — visualize engineering records

> Record · en · `specs/2026-12/15-visualize-engineering-records/requirements.md`
> Track: architectural
> Decision: The owner accepted a single overview. Section 9 records the desktop design decisions.
> Scope references added on 2026-12-18. The original decisions, evidence and line citations describe the records at the time of the work.

## 1. Summary and Problem

An engineer has an agent working through a long plan. Halfway through, the engineer wants to see what remains, why a check was reopened and which revision a reviewer examined. A teammate joining tomorrow needs the same answers without the conversation. A delivery lead needs to understand the spec, outstanding work and review reservations at a glance.

Today the reader follows IDs across several Markdown files or asks an agent to compose a page. In the latter case the agent decides which facts to show and how to present them on every run.

Give these readers one command, `faber preview render <id-or-slug>`. It produces a local HTML snapshot of one spec. A reader can start with open work, follow a criterion to its evidence and read the passage behind each claim. Markdown remains the only record of the work.

## 2. Current Context (Repository Evidence)

At `3965f2b`, `faber status <id> --json` reports states, digests, diagnostics, criterion IDs, plan items, final checks and review evaluations. `faber <record> show` returns the Markdown. `spec.Inspect` already reads and hashes each file. Source bytes and review results by criterion are private to `internal/spec`. The report has no history of plan evidence.

Two changes in this repository show what a reader can miss.

| Spec | What the records say |
|---|---|
| `2026-12/14-latest-stable-versions` | `AC-11` led to `M05.VAL01`. The first test measured the box around a label. The author reopened the validation, measured the label itself and recorded another result (`plan.md`, lines 251–255). The checked box alone loses the correction. |
| `2026-12/14-portal-diagram-palette` | All 25 milestone items and four final checks are marked. The last local review approved `8456290` with `REV-009` open (`review.md`, lines 240–252 and 301). The author recorded a correction in `plan.md`, lines 173–177. There is no later verdict. |

The first example also shows why a diagram needs separate branches. Both `M04.VAL03` and `M05.VAL03` cover `AC-08`. Only the second validation was reopened. The first review gave that criterion `PASS` while requesting changes to the revision as a whole.

The `faber-preview` skill builds a prototype from requirements or a plan before a decision. `preview check` checks an existing file. Its embedded guard scans text and can mistake a quoted `fetch()` for a network call. `docs serve` exposes the team's optional documentation site. Neither command produces a view of a spec.

## 3. Goals

From one browser tab, let a reader answer three questions.

- G-01: What is open in each milestone and in final validation?
- G-02: Which validations cover this criterion, and what evidence did the author record or revisit?
- G-03: What did the reviewer decide for each phase and revision, and which findings remained open then?

- G-04: Use the same presentation whether a person or an agent invokes the CLI. A reader needs only a browser from the first draft through the last review. Deleting the page must cost no decision, evidence or ability to resume work.

- G-05: The owner chose a single view of the spec for daily use. Keep requirements, planning, execution and review in context while inspecting one detail at a time. Developers are the primary readers. Make the first screen understandable to someone who does not know the record IDs. Reading, progress and tracing are complementary activities within this view.

- G-06: Design for desktop work first. Keep the summary of requirements, plan, final checks and review at the top. An engineer sharing the screen with a product colleague should be able to point to the selected milestone, the remaining work and the reason for revisiting a validation without searching below its checklist.

Test the remaining layout choices **before technical planning**. Compare the same spec at the same revision, with identical theme, selected item and filters. Clearly distinguish simulated scale tests from historical records.

## 4. Out of Scope (Non-Goals)

- NG-01: Defer the repository catalog, HTTP server, automatic refresh and monitoring of agent sessions. Leave `docs serve` and the published portal independent.

- NG-02: No editing, approvals, task management, command execution, AI summaries, progress database or new record format. Exclude project-defined templates, configurable palettes, PDF and separate file exports per record. Consider a plan-only export after evaluating the common view. A focused plan inside the snapshot still includes the whole spec. Mermaid source stays readable as code in this delivery.

## 5. Functional Requirements

- FR-01 (G-04): Resolve one dated ID or unique slug in the selected project using the rules of `faber status`. Render the records present under that ID into `.work/tmp/previews/<YYYY-MM>/<DD-slug>/index.html`. Repeating the command replaces that snapshot at the same address.
- FR-02: Print the `file://` URL on success. With `--json`, return one object with `id`, project-relative `path`, `dry_run` and `url`. With `--dry-run`, check the inputs and destination, report the intended path and omit the URL in both formats. Never launch a browser or server.
- FR-03 (G-04): Identify the page as a disposable snapshot of the whole spec. Show its dated ID, generation time with time zone and included files. Make each source's relative path and full SHA-256 digest available. Explain how to regenerate with the dated ID and reload to see later edits.
- FR-04 (G-01): Open on an overview of record states, diagnostics, open work and review history. Support direct navigation to `#requirements`, `#research`, `#plan`, `#evidence` and `#review`. A fragment changes the initial view only. Keep the scope of the file visible from every view.
- FR-05: Present complete records with navigable headings, lists, tables, quotations and code blocks. Make the original Markdown available inside the file. Link diagnostics and reported items to their source lines. Identify missing records explicitly.
- FR-06 (G-01): For a recognized plan, group tasks, validations and closure items under their milestone titles. Show marked and open counts, let the reader isolate open items and keep unnumbered final checks separate. Link each criterion to all its declared validations and back.
- FR-07 (G-02): Preserve all `## Evidence` sections in file order. Link an item to each `Completed` or `Reopened` entry in the form written by `faber plan record` that explicitly lists its ID. Keep other entries readable. A mention in the explanation creates no association.
- FR-08 (G-03): Show evaluations in file order, including same-day re-evaluations. Keep each verdict with its phase, revision, criterion results and findings open at that evaluation. Link results to their criteria and original explanations. Show pending re-evaluations alongside earlier decisions.
- FR-09: Show the same record states and diagnostics as `status`. Preserve the text of partial, invalid and unrecognized records. Suppress counts and links that depend on incomplete or ambiguous data. A problem in one record must leave independent records readable.
- FR-10 (G-04): Have `faber-preview` delegate requests to read existing work to `preview render` and return the URL with the requested fragment. Reserve agent-authored HTML for hypothetical designs, comparisons and mockups. Keep those separate from the snapshot and subject to `preview check`.
- FR-11 (G-05, G-06): Start with a single overview of the spec. Show its purpose from the available source, access to requirements and research, the plan, execution progress, separate final checks and the latest review with any open findings at that revision. Use plain language alongside IDs. Let a reader focus on one record, chapter or milestone and return without losing context.
- FR-12 (G-01, G-05): Pair visual progress with marked and open counts. Let a reader locate a milestone by title or identifier, show only outstanding work and inspect a selected item without scrolling through other milestones. Keep final checks outside the milestone sequence.
- FR-13 (G-02, G-05): Offer an interactive diagram for one selected criterion. Show all declared validations with their milestone and evidence in record order. Show review results separately, with the verdict for the reviewed revision. Each branch leads to the corresponding passage. Provide equivalent text navigation. Never imply that a review confirmed a particular evidence entry by proximity or sequence.
- FR-14: Provide one appearance control with System, Light and Dark. Start in System and follow changes to the device preference in that mode. An explicit choice applies across the open snapshot without changing location, selection or filters. Theme changes leave project files untouched.
- FR-15 (G-01, G-06): Within a milestone, give tasks, validations and closure checks their own marked and open counts. Preserve each item's identifier, source and evidence. When tasks or validations remain open, explain why every closure check must remain open. Distinguish these checks from final validation of the entire plan.
- FR-16 (G-02, G-06): Keep the selected item's description, current mark, declared links, event sequence and most recent reopening reason accessible independently of checklist length. Give the reason a direct source link even after a subsequent completion. Offer the full criterion diagram in one action. Preserve a filter when following a link to an item outside it and make the exception apparent.

## 6. Non-Functional Requirements and Invariants

- NFR-01 (G-04): Faber supplies the presentation in the binary. The HTML opens offline as one file without an agent, project toolchain, portal or adjacent assets.
- NFR-02 (G-04): For each record, use the same bytes for content, line references, digest and interpretation. Apply the structural rules of checks and guarded edits. For identical inputs and binary, only the generation time may vary in the page.
- NFR-03 (G-03): A checkbox reports a mark, a validation link reports coverage and a verdict belongs to its stated revision. Never infer test execution, approval of the current checkout, permission to proceed or an overall completion percentage.
- NFR-04: Treat record content as data. Rendering and opening the page must neither execute project content nor load external or linked local resources. Only navigation within the snapshot is active. Preserve literal examples, including raw HTML and commands, as readable text.
- NFR-05: Require the protected, prepared workspace of ADR 0004. Confine output to the dated preview directory, reject symlinks in source and destination paths and publish the file atomically. Preserve the prior snapshot on failure. Never modify records, Git policy, the manifest, the portal or other previews.
- NFR-06: Provide keyboard navigation, visible focus and text labels for states. Fit narrow and wide screens. Preserve each record's language, identifiers and verdict tokens. Use the project's existing specs template language for the surrounding navigation.

## 7. Acceptance Criteria

- AC-01 (FR-01, FR-02): Render the same spec by slug or ID
  - Given a prepared checkout with no portal
  - When I render a spec by unique slug from a subdirectory
  - And I render it by dated ID with `-C`
  - Then both exit 0 and lead to the same single file
  - And a project path with spaces produces a usable, encoded URL
  - And the JSON fields agree with the path and ID

- AC-02 (FR-01): Disambiguate specs and reject invalid selectors
  - Constraint: With `--json` each failure emits one error document and no success URL.

  #### Scenario: Shared slug

  - Given two dates with the same slug
  - When I render the slug
  - Then it exits 1, names both IDs and writes nothing
  - When I render each full ID
  - Then each produces a distinct page containing only its own records

  #### Scenario Outline: Invalid selectors

  - When I render with `<selector>`
  - Then the exit code is `<code>`

  ##### Examples:

  | selector | code |
  | --- | --- |
  | an unknown ID | 1 |
  | no selector | 64 |
  | a traversal argument | 64 |

- AC-03 (FR-02): Preview the actual destination without writing
  - Constraint: A blocked destination fails in both modes.

  #### Scenario Outline: Preview before and after publication

  - Given a destination `<state>`
  - When I use `--dry-run`
  - Then it reports the same target as a real run
  - But it writes no file or directory and never advertises a generated page
  - And JSON reports `dry_run: true` and omits `url`

  ##### Examples:

  | state |
  | --- |
  | before its first render |
  | with an existing snapshot |

- AC-04 (FR-03, FR-04, FR-05): Read every available record
  - Constraint: A table, quotation, fenced Mermaid and the last paragraph of a long review remain readable.

  #### Scenario Outline: Available records

  - When I render `<records>`
  - Then the snapshot opens at its overview
  - And the five fragments lead to the named content or an explicit absence
  - And opening `#plan` still identifies every included record
  - And the original Markdown for each source agrees with `show`

  ##### Examples:

  | records |
  | --- |
  | a requirements draft alone |
  | a research-only spec |
  | a spec with all four records |

- AC-05 (FR-06): Count milestone work separately from final checks
  - Given two milestones with one open validation and its open closure, plus two open final checks
  - When I inspect the plan
  - Then I see two open milestone items and two separate final checks
  - But a checkbox in a code fence changes no count
  - When I filter to open work
  - Then marked items are hidden
  - When I follow an item
  - Then its actual line opens

- AC-06 (FR-07): Trace declared links and ordered evidence
  - Given two validations for one criterion, one of which covers a second criterion
  - When I navigate the links
  - Then every declared link works in both directions
  - But another item named only in prose gains no link
  - When I follow an item through a batched completion, a reopening and a second completion across two evidence sections
  - Then all three entries stay in order

- AC-07 (FR-08): Keep each evaluation and its result distinct
  - Given an approval followed on the same date by a request for changes and then a pending re-evaluation
  - When I inspect the review
  - Then all three appear in order with their own revisions
  - But the pending draft cannot inherit the approval
  - And a criterion that went from `PASS` to `FAIL` leads to its explanation in each completed evaluation

- AC-08 (FR-08, NFR-03): Show an open finding alongside approval
  - When I reproduce the second example in section 2
  - Then the page shows 25 of 25 milestone items marked and four of four final checks marked
  - And I see the local approval and `REV-009` open at that review
  - And the correction remains visible in the plan
  - But the page claims neither reviewer confirmation of the fix nor completion of the spec

- AC-09 (FR-09): Read requirements beside an unusable plan

  #### Scenario Outline: Plan diagnostics

  - When I render `<plan>`
  - Then the render succeeds and matches the state and diagnostic lines from `status`
  - And the requirements remain readable
  - But the snapshot neither reports zero pending work nor creates links from ambiguous IDs

  ##### Examples:

  | plan |
  | --- |
  | a partial plan |
  | a plan with a duplicate item ID |
  | a plan without a format marker |

- AC-10 (FR-03, NFR-02): Keep snapshot text and digests together
  - Constraint: Even during a concurrent edit, no page may pair an old digest with new text.
  - When I render twice with unchanged sources
  - Then only the timestamp may differ
  - And each path and digest matches `status`
  - When I edit the plan on disk and reload
  - Then the old snapshot stays intact
  - When I rerun the displayed command and reload the same `#plan` URL
  - Then the text, counts, lines and digest match the new plan

- AC-11 (NFR-01, NFR-04): Read an inert snapshot offline
  - Given a snapshot containing quoted `fetch()`, raw HTML, a remote image, a local file reference and a command
  - When I run `preview check` at its generated path
  - Then it passes
  - But a prototype that loads a remote script still fails
  - When I copy the snapshot alone elsewhere and navigate its records over `file://` with the network disabled
  - Then all examples stay inert and the browser attempts no other resource request

- AC-12 (NFR-05): Refuse unsafe writes and preserve source records
  - Constraint: A failed replacement never exposes a partial page.

  #### Scenario: Unsafe destinations and inputs

  - When I try an unprepared clone, an unprotected or tracked `.work/`, a linked record, a linked output directory and a linked destination file
  - Then each refusal leaves sources and prior output untouched

  #### Scenario: Prepare and clean a fresh clone

  - Given a fresh clone without a prepared workspace
  - When I try to render a spec
  - Then rendering is refused and the diagnostic names `faber work prepare`
  - When I run `faber work prepare` and render the spec again
  - Then rendering succeeds
  - When I run `faber work clean`
  - Then record digests and `status` output are unchanged

- AC-13 (NFR-06): Navigate with a keyboard in both languages
  - Constraint: In projects configured for `en` and `pt-BR`, navigation follows the specs setting and original record text stays in its own language.

  #### Scenario Outline: Navigate each view by keyboard

  - Given a viewport width of `<width>` CSS pixels
  - When I reach each view, open a milestone and follow a criterion with the keyboard
  - Then focus stays visible and the page has no horizontal overflow
  - And wide tables and code may scroll within their own bounds

  ##### Examples:

  | width |
  | --- |
  | 360 |
  | 1440 |

- AC-14 (FR-10): Install consistent guidance for previews
  - Constraint: The command appears in help and advertised capabilities. Existing `status`, `show` and record `check` outputs retain their contracts.
  - Given a newly initialized project and one brought current by `faber update`
  - When I ask to read the plan
  - Then the installed skill directs me to the CLI and `#plan`
  - When I compare hypothetical screens
  - Then the skill still leads to a separate checked mockup

- AC-15 (FR-11): Open one overview and return to it
  - Given a spec with all records
  - When I read the initial overview
  - Then I can identify the purpose, available records, outstanding milestone work, outstanding final checks and review scope
  - When I open a requirements chapter and then the focused plan
  - Then I can return to the same spec without traversing a concatenation of every record or selecting another template
  - When I open a draft
  - Then missing stages appear explicitly

- AC-16 (FR-12): Navigate a long plan and return to the selection

  #### Scenario Outline: Find a validation and return

  - Given a plan with 19 milestones, long titles, open items near the beginning and end, and separate final checks
  - And a viewport of `<width>` CSS pixels
  - When I find M17 by title and isolate open work
  - And I reach M19 by keyboard, inspect a validation and return
  - Then the filter, selection, focus and position survive
  - And all 19 remain reachable without horizontal page scrolling
  - When I follow a link to a removed item
  - Then the missing target is identified and its section stays usable

  ##### Examples:

  | width |
  | --- |
  | 360 |
  | 1440 |

- AC-17 (FR-13): Trace both validations of AC-08
  - When I trace `AC-08` from the first example in section 2
  - Then both validations are reachable and only `M05.VAL03` shows a reopening
  - And at `f0254f2` the criterion result reads `PASS` and the review verdict reads `CHANGES_REQUESTED`
  - And the diagram and text navigation agree
  - And the reader can follow each link back to its source

- AC-18 (FR-14): Preserve the selection when changing theme
  - Given a milestone filtered and selected
  - When I cycle through System, Light and Dark using the keyboard
  - And I change the device preference in each mode
  - Then only System tracks it
  - And text, focus, progress, diagram and source passages are readable in both palettes
  - And I return to the filtered selection without a reload or a file write

- AC-19 (FR-15): Keep denominators when filtering open work
  - Given a 19-milestone plan
  - When I open a milestone with 8 of 9 tasks, 4 of 6 validations and 0 of 4 closure checks marked
  - Then one task and two validations are outstanding, with four closure checks waiting on those items
  - When I filter to open work
  - Then the original denominators remain
  - When I select the last validation and each of the four closures by keyboard
  - Then each opens its own passage
  - When I verify a second milestone
  - Then every task and validation is marked and only some closures are marked

- AC-20 (FR-16): Return from evidence and the full diagram

  #### Scenario Outline: Restore the plan after each round trip

  - Given a viewport of `<viewport>` CSS pixels
  - When I open the first example at `M05.VAL03`
  - Then I see its mark, completion, reopening, subsequent completion and the reason at `plan.md` line 263
  - And I need neither a page scroll nor a trip through unrelated rows
  - When I open that source and return, then open the full `AC-08` diagram and return
  - Then the milestone, group, item, filter, list position and keyboard focus are restored
  - And the same checks hold for the last validation from AC-19

  ##### Examples:

  | viewport |
  | --- |
  | 1117 × 1279 |
  | 1366 × 768 |

- AC-21 (FR-16): Return to filtered work after a trace
  - Constraint: An item with no explicit links or evidence shows that absence.
  - Given only open items are visible
  - When I follow a criterion to a marked validation
  - Then the view explains that it is outside the filter
  - And the filter is retained on return
  - When I select a task or closure
  - Then the previous validation's diagram is cleared

- AC-22 (FR-16): Inspect seven events without horizontal scrolling

  #### Scenario Outline: Inspect the complete event history

  - Given a viewport of `<viewport>` CSS pixels
  - When I open `M02.TASK03` in `2026-12/14-portal-diagram-palette`
  - Then I see all seven events in order from line 139 through line 175, with readable labels and the reason for reopening at line 173
  - When I select the first and last events by keyboard and resize the detail pane
  - Then the selected event and its source remain accessible without horizontal scrolling

  ##### Examples:

  | viewport |
  | --- |
  | 1117 × 1279 |
  | 1366 × 768 |

- AC-23 (FR-13): Separate event histories from review verdicts

  #### Scenario Outline: Inspect both validation branches

  - Given a viewport of `<viewport>` CSS pixels
  - When I trace `AC-12` in `2026-12/14-portal-diagram-palette`
  - Then the single completion of `M02.VAL03` stays distinct from the five events of `M04.VAL03`
  - And both reopenings at lines 151 and 165 lead to their own explanations
  - And the three criterion results stay distinct from the verdicts of the three reviews
  - When I change between diagram and text
  - Then the selected event stays selected
  - When I open that event in the plan
  - Then its validation and source line are retained

  ##### Examples:

  | viewport |
  | --- |
  | 1117 × 1279 |
  | 1366 × 768 |

## 8. Expected Impacts (Architecture, Contracts, CLI/API, Docs)

- IMP-01: Record the rendering boundary in a new ADR.
- IMP-02: Amend ADR 0008's statement that only `status` reads a whole spec.
- IMP-03: `status` remains the terminal and JSON query.
- IMP-04: `preview render` publishes a disposable view of the same facts.
- IMP-05: ADRs 0003–0005 still govern retention, workspace ownership and who can make decisions.

- IMP-06: The CLI gains one operation.
- IMP-07: The shared interpretation of records must make source locations, explicit evidence references and review results available to the view.
- IMP-08: No change to the Markdown grammar, manifest schema or optional portal is required.

- IMP-09: Update the shipped skill and records guide together with their managed copies.
- IMP-10: Cover the command, JSON, cleanup, offline limits, sharing scope and distinction between reading and prototyping in the README, CLI and skills references, workspace guide and session walkthrough.
- IMP-11: Keep examples independent of this repository's dated records.

## 9. Risks and Mitigations

- RISK-01: The most misleading view would combine a current checklist with an old verdict and call the change complete.
  - Mitigation (FR-08, NFR-03): Keep the revision, phase and source passage next to each claim.
  - Check (AC-07, AC-08): Read distinct evaluations and an approval with an open finding.

The snapshot records what Faber read from each file. It cannot promise that an external editor saved every file at the same instant.

- RISK-02: A reader sharing just the plan could send the whole history by mistake.
  - Mitigation (FR-03, FR-10): List the included records on the page and explain the scope of fragment links in the skill.
- RISK-03: A static guard alone cannot prove safe rendering.
  - Mitigation (NFR-04): Verify actual browser behavior as well as the guard.
  - Check (AC-11): Read an inert snapshot offline.

### Adversarial Consensus Summary

- **Isolation Tier** — Tier 1. Three independent reviewers examined architecture, runtime behavior and product value, then challenged the combined proposal once.
- **Decision** — All three supported a CLI-generated file for one spec, with direct links to its sections. The skill retains creative prototyping.
- **Rejected Alternatives** — Adding `--html` to several read commands obscures a file write. Generating each reading view with an agent makes its contents variable. Extending the documentation portal couples private work to a site a team may publish.
- **Accepted Trade-offs and Mitigations** — A file ages between runs. A stable address, visible generation time, source digests and a repeatable command make refreshing explicit.

### Spec view challenge

- **Isolation Tier** — Tier 1. Four independent perspectives covered interaction design, architecture, delivery management and a skeptical case for the smallest useful view. Each examined the synthesis once.
- **Decision** — Combine a short overview of the spec, progress by milestone, reading by section and tracing by criterion in one interface. Compare the way a reader finds a milestone while holding the records and the rest of the design constant.
- **Rejected Alternatives** — Separate layouts for each audience force the reader to choose a mode before seeing the work. One continuous document buries late milestones. A grid that pairs evidence events with review results by column implies a relationship the records do not establish.
- **Accepted Trade-offs and Mitigations** — Showing one detail at a time adds navigation. Restore the reader's selection and filter on return. Offer a direct link to the selected item and keep the section usable when a later snapshot drops it. A review finding and a subsequent correction remain independent statements.

### Desktop milestone challenge

- **Isolation Tier** — Tier 1. Interaction design, a developer running the plan, a delivery lead and a developer presenting to product examined the same screen independently, then challenged a shared proposal once.
- **Decision** — The owner accepted the single overview of the spec. Test a persistent item detail next to a grouped checklist. Keep the milestone's title and counts in view. When space is tight, collapse the milestone index into a searchable selector before sacrificing the evidence. Show the reason for a reopening beside the current state and keep the review scoped to its own revision.
- **Rejected Alternatives** — A trace below all rows makes its position depend on the number of items. A fixed footer covers the work. Replacing the entire checklist with one item adds a return trip for every comparison.
- **Accepted Trade-offs and Mitigations** — A compact index saves reading width at the cost of one action to change milestones. Keep the current title, progress and number of milestones with open work visible. Preserve keyboard access and list position. A count of open closures alone can exaggerate the number of independent issues. Show what must be checked first.

### Desktop design decisions

See the [accepted layout](#dec-01) and its design decisions in section 10.

## 10. Decisions and Open Questions

### Decisions

#### DEC-01

**Keep one overview and the accepted desktop layout**

- Affects FR-04
- **Origin** Historical
- **Decided by** Owner
- **Date** Unrecorded

The owner accepted a single overview. See the [implementation plan](plan.md) for the accepted layout.

#### DEC-02

**Align the view order and keyboard navigation**

- Affects NFR-06
- **Origin** Historical
- **Decided by** Unrecorded
- **Date** Unrecorded

Order the main views as Read, Plan, Trace, Evidence and Review. Use the same order for keyboard navigation. An item link opens its own view directly.

#### DEC-03

**Keep evidence labels and explanations together**

- Affects FR-07
- **Origin** Historical
- **Decided by** Unrecorded
- **Date** Unrecorded

Avoid colored stripes along the left edge of evidence, notices and selected rows. Name the event and pair it with its icon. Keep the selected event and its explanation together.

#### DEC-04

**Adapt the sequence to the available width**

- Affects FR-07
- **Origin** Historical
- **Decided by** Unrecorded
- **Date** Unrecorded

Adapt the event sequence to the width of the detail pane. Preserve the labels, source lines and order when the sequence needs more room.

### Open questions at drafting time

#### Q-01

**How much width does each part need?**

- **Origin** Draft
- **Outcome** Unrecorded

**Suggested** Try a searchable index with titles beside the checklist and detail where all three fit, and a compact milestone selector otherwise. Test the dense case in AC-19 alongside the real reopening in AC-20. If a person must scroll past the list to see why the selected item was reopened or loses the active milestone, revise the arrangement before planning. The exact layout remains under review.

#### Q-02

**Should a focused plan become a separate export?**

- **Origin** Draft
- **Outcome** Unrecorded

**Suggested** Revisit after testing the unified view. A request to share only a plan would require a file with the other records excluded and an explicit boundary for linked evidence. A fragment or focus control alone cannot provide this.

#### Q-03

**How much history should the first release connect?**

- **Origin** Draft
- **Outcome** Unrecorded

**Suggested** Direct links to explicit item lists make the reason for a reopening discoverable. Inferring relationships from prose could attribute evidence to the wrong item. The proposed boundary is FR-07. Preserve everything else in document order.

#### Q-04

**How should we judge usefulness?**

- **Origin** Draft
- **Outcome** Unrecorded

**Suggested** During a handoff, ask a reader without the chat to identify open work and review reservations in ten seconds. Ask a developer to explain a reopening and resume a late milestone. Compare time and accuracy. Mistaking a recorded correction for reviewer confirmation disqualifies a design.

### Dissent during drafting

- **Residual Dissent and Falsifiers** — There was no dissent on the first delivery. If repeated regeneration interrupts two real implementation sessions, or a reader acts on a stale snapshot, revisit a local, read-only server that reuses the same view. A server would still observe only saved evidence.
