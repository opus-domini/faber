<!-- faber:requirements v2 -->
# Requirements — visualize engineering records

> Record · en · `specs/2026-12/15-visualize-engineering-records/requirements.md`
> Track: architectural
> Decision: The owner accepted a single overview. Section 9 records the desktop design decisions.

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

1. What is open in each milestone and in final validation?
2. Which validations cover this criterion, and what evidence did the author record or revisit?
3. What did the reviewer decide for each phase and revision, and which findings remained open then?

Use the same presentation whether a person or an agent invokes the CLI. A reader needs only a browser from the first draft through the last review. Deleting the page must cost no decision, evidence or ability to resume work.

The owner chose a single view of the spec for daily use. Keep requirements, planning, execution and review in context while inspecting one detail at a time. Developers are the primary readers. Make the first screen understandable to someone who does not know the record IDs. Reading, progress and tracing are complementary activities within this view.

Design for desktop work first. Keep the summary of requirements, plan, final checks and review at the top. An engineer sharing the screen with a product colleague should be able to point to the selected milestone, the remaining work and the reason for revisiting a validation without searching below its checklist.

Test the remaining layout choices **before technical planning**. Compare the same spec at the same revision, with identical theme, selected item and filters. Clearly distinguish simulated scale tests from historical records.

## 4. Out of Scope (Non-Goals)

Defer the repository catalog, HTTP server, automatic refresh and monitoring of agent sessions. Leave `docs serve` and the published portal independent.

No editing, approvals, task management, command execution, AI summaries, progress database or new record format. Exclude project-defined templates, configurable palettes, PDF and separate file exports per record. Consider a plan-only export after evaluating the common view. A focused plan inside the snapshot still includes the whole spec. Mermaid source stays readable as code in this delivery.

## 5. Functional Requirements

- FR-01: Resolve one dated ID or unique slug in the selected project using the rules of `faber status`. Render the records present under that ID into `.work/tmp/previews/<YYYY-MM>/<DD-slug>/index.html`. Repeating the command replaces that snapshot at the same address.
- FR-02: Print the `file://` URL on success. With `--json`, return one object with `id`, project-relative `path`, `dry_run` and `url`. With `--dry-run`, check the inputs and destination, report the intended path and omit the URL in both formats. Never launch a browser or server.
- FR-03: Identify the page as a disposable snapshot of the whole spec. Show its dated ID, generation time with time zone and included files. Make each source's relative path and full SHA-256 digest available. Explain how to regenerate with the dated ID and reload to see later edits.
- FR-04: Open on an overview of record states, diagnostics, open work and review history. Support direct navigation to `#requirements`, `#research`, `#plan`, `#evidence` and `#review`. A fragment changes the initial view only. Keep the scope of the file visible from every view.
- FR-05: Present complete records with navigable headings, lists, tables, quotations and code blocks. Make the original Markdown available inside the file. Link diagnostics and reported items to their source lines. Identify missing records explicitly.
- FR-06: For a recognized plan, group tasks, validations and closure items under their milestone titles. Show marked and open counts, let the reader isolate open items and keep unnumbered final checks separate. Link each criterion to all its declared validations and back.
- FR-07: Preserve all `## Evidence` sections in file order. Link an item to each `Completed` or `Reopened` entry in the form written by `faber plan record` that explicitly lists its ID. Keep other entries readable. A mention in the explanation creates no association.
- FR-08: Show evaluations in file order, including same-day re-evaluations. Keep each verdict with its phase, revision, criterion results and findings open at that evaluation. Link results to their criteria and original explanations. Show pending re-evaluations alongside earlier decisions.
- FR-09: Show the same record states and diagnostics as `status`. Preserve the text of partial, invalid and unrecognized records. Suppress counts and links that depend on incomplete or ambiguous data. A problem in one record must leave independent records readable.
- FR-10: Have `faber-preview` delegate requests to read existing work to `preview render` and return the URL with the requested fragment. Reserve agent-authored HTML for hypothetical designs, comparisons and mockups. Keep those separate from the snapshot and subject to `preview check`.
- FR-11: Start with a single overview of the spec. Show its purpose from the available source, access to requirements and research, the plan, execution progress, separate final checks and the latest review with any open findings at that revision. Use plain language alongside IDs. Let a reader focus on one record, chapter or milestone and return without losing context.
- FR-12: Pair visual progress with marked and open counts. Let a reader locate a milestone by title or identifier, show only outstanding work and inspect a selected item without scrolling through other milestones. Keep final checks outside the milestone sequence.
- FR-13: Offer an interactive diagram for one selected criterion. Show all declared validations with their milestone and evidence in record order. Show review results separately, with the verdict for the reviewed revision. Each branch leads to the corresponding passage. Provide equivalent text navigation. Never imply that a review confirmed a particular evidence entry by proximity or sequence.
- FR-14: Provide one appearance control with System, Light and Dark. Start in System and follow changes to the device preference in that mode. An explicit choice applies across the open snapshot without changing location, selection or filters. Theme changes leave project files untouched.
- FR-15: Within a milestone, give tasks, validations and closure checks their own marked and open counts. Preserve each item's identifier, source and evidence. When tasks or validations remain open, explain why every closure check must remain open. Distinguish these checks from final validation of the entire plan.
- FR-16: Keep the selected item's description, current mark, declared links, event sequence and most recent reopening reason accessible independently of checklist length. Give the reason a direct source link even after a subsequent completion. Offer the full criterion diagram in one action. Preserve a filter when following a link to an item outside it and make the exception apparent.

## 6. Non-Functional Requirements and Invariants

- NFR-01: Faber supplies the presentation in the binary. The HTML opens offline as one file without an agent, project toolchain, portal or adjacent assets.
- NFR-02: For each record, use the same bytes for content, line references, digest and interpretation. Apply the structural rules of checks and guarded edits. For identical inputs and binary, only the generation time may vary in the page.
- NFR-03: A checkbox reports a mark, a validation link reports coverage and a verdict belongs to its stated revision. Never infer test execution, approval of the current checkout, permission to proceed or an overall completion percentage.
- NFR-04: Treat record content as data. Rendering and opening the page must neither execute project content nor load external or linked local resources. Only navigation within the snapshot is active. Preserve literal examples, including raw HTML and commands, as readable text.
- NFR-05: Require the protected, prepared workspace of ADR 0004. Confine output to the dated preview directory, reject symlinks in source and destination paths and publish the file atomically. Preserve the prior snapshot on failure. Never modify records, Git policy, the manifest, the portal or other previews.
- NFR-06: Provide keyboard navigation, visible focus and text labels for states. Fit narrow and wide screens. Preserve each record's language, identifiers and verdict tokens. Use the project's existing specs template language for the surrounding navigation.

## 7. Acceptance Criteria

- AC-01 (FR-01, FR-02): In a prepared checkout with no portal, render a spec by unique slug from a subdirectory and by dated ID with `-C`. Both exit 0 and lead to the same single file. A project path with spaces produces a usable, encoded URL. The JSON fields agree with the path and ID.
- AC-02 (FR-01): Given two dates with the same slug, rendering the slug exits 1, names both IDs and writes nothing. Each full ID produces a distinct page containing only its own records. An unknown ID exits 1. A missing selector or a traversal argument exits 64. With `--json` each failure emits one error document and no success URL.
- AC-03 (FR-02): Before the first render and with an existing snapshot, `--dry-run` reports the same target as a real run, writes no file or directory and never advertises a generated page. JSON reports `dry_run: true` and omits `url`. A blocked destination fails in both modes.
- AC-04 (FR-03, FR-04, FR-05): Render a requirements draft alone, a research-only spec and a spec with all four records. Each opens at its overview. The five fragments lead to the named content or an explicit absence. Opening `#plan` still identifies every included record. A table, quotation, fenced Mermaid and the last paragraph of a long review remain readable. The original Markdown for each source agrees with `show`.
- AC-05 (FR-06): Given two milestones with one open validation and its open closure, plus two open final checks, show two open milestone items and two separate final checks. Filtering to open work hides marked items. A checkbox in a code fence changes no count. Following an item opens its actual line.
- AC-06 (FR-07): Given two validations for one criterion, one of which covers a second criterion, navigate every declared link in both directions. Follow an item through a batched completion, a reopening and a second completion across two evidence sections. Preserve all three entries in order. Another item named only in prose gains no link.
- AC-07 (FR-08): Given an approval followed on the same date by a request for changes and then a pending re-evaluation, show all three in order with their own revisions. The pending draft cannot inherit the approval. A criterion that went from `PASS` to `FAIL` leads to its explanation in each completed evaluation.
- AC-08 (FR-08, NFR-03): Reproduce the second example in section 2. The page shows 25 of 25 milestone items marked, four of four final checks marked, the local approval and `REV-009` open at that review. The correction remains visible in the plan. The page claims neither reviewer confirmation of the fix nor completion of the spec.
- AC-09 (FR-09): Render a partial plan, a plan with a duplicate item ID and a plan without a format marker in turn. Each render succeeds, matches the state and diagnostic lines from `status`, and leaves the requirements readable. None reports zero pending work or creates links from ambiguous IDs.
- AC-10 (FR-03, NFR-02): Render twice with unchanged sources. Only the timestamp may differ. Verify each path and digest against `status`. Edit the plan on disk. Reloading alone leaves the old snapshot intact. Rerun the displayed command and reload the same `#plan` URL. The text, counts, lines and digest now match the new plan. Even during a concurrent edit, no page may pair an old digest with new text.
- AC-11 (NFR-01, NFR-04): A snapshot containing quoted `fetch()`, raw HTML, a remote image, a local file reference and a command passes `preview check` at its generated path. A prototype that loads a remote script still fails it. Copy the snapshot alone elsewhere and navigate its records over `file://` with the network disabled. All examples stay inert and the browser attempts no other resource request.
- AC-12 (NFR-05): Try an unprepared clone, an unprotected or tracked `.work/`, a linked record, a linked output directory and a linked destination file. Each refusal leaves sources and prior output untouched. On a fresh clone the diagnostic names `faber work prepare`, after which rendering succeeds. A failed replacement never exposes a partial page. After `faber work clean`, record digests and `status` output are unchanged.
- AC-13 (NFR-06): At 360 and 1440 CSS pixels, reach each view, open a milestone and follow a criterion with the keyboard. Focus stays visible and the page has no horizontal overflow. Wide tables and code may scroll within their own bounds. In projects configured for `en` and `pt-BR`, navigation follows the specs setting and original record text stays in its own language.
- AC-14 (FR-10): In a newly initialized project and one brought current by `faber update`, the installed skill directs a request to read the plan to the CLI and `#plan`. Comparing hypothetical screens still leads to a separate checked mockup. The command appears in help and advertised capabilities. Existing `status`, `show` and record `check` outputs retain their contracts.
- AC-15 (FR-11): On a spec with all records, identify the purpose, available records, outstanding milestone work, outstanding final checks and review scope from the initial overview. Open one requirements chapter and then the focused plan. Return to the same spec without traversing a concatenation of every record or selecting another template. A draft shows the missing stages explicitly.
- AC-16 (FR-12): At 360 and 1440 CSS pixels, exercise a plan with 19 milestones, long titles, open items near the beginning and end, and separate final checks. Find M17 by title, isolate open work, reach M19 by keyboard, inspect a validation and return. The filter, selection, focus and position survive. All 19 remain reachable without horizontal page scrolling. A link to a removed item identifies the missing target and keeps its section usable.
- AC-17 (FR-13): Trace `AC-08` from the first example in section 2. Both validations are reachable, and only `M05.VAL03` shows a reopening. At `f0254f2`, the criterion result reads `PASS` and the review verdict reads `CHANGES_REQUESTED`. The diagram and text navigation agree. The reader can follow each link back to its source.
- AC-18 (FR-14): With a milestone filtered and selected, cycle through System, Light and Dark using the keyboard. Change the device preference in each mode. Only System tracks it. Verify readable text, focus, progress, diagram and source passages in both palettes. Return to the filtered selection without a reload or a file write.
- AC-19 (FR-15): In a 19-milestone plan, open a milestone with 8 of 9 tasks, 4 of 6 validations and 0 of 4 closure checks marked. Show one task and two validations outstanding, with four closure checks waiting on those items. Filtering to open work retains the original denominators. Select the last validation and each of the four closures by keyboard. Each opens its own passage. Verify a second milestone with every task and validation marked and only some closures marked.
- AC-20 (FR-16): At 1117 × 1279 and 1366 × 768 CSS pixels, open the first example at `M05.VAL03`. Without scrolling the page or traversing unrelated rows, see the marked state, the completion, reopening and subsequent completion, and the reason at `plan.md` line 263. Open that source and return, then open the full `AC-08` diagram and return. The milestone, group, item, filter, list position and keyboard focus are restored. Repeat with the last validation from AC-19.
- AC-21 (FR-16): While viewing only open items, follow a criterion to a marked validation. Explain that it is outside the filter and retain the filter on return. An item with no explicit links or evidence shows that absence. Selecting a task or closure never retains a validation's diagram.
- AC-22 (FR-16): Open `M02.TASK03` in `2026-12/14-portal-diagram-palette` at 1117 × 1279 and 1366 × 768 CSS pixels. See all seven events in order from line 139 through line 175, with readable labels and the reason for the reopening at line 173. Select the first and last events by keyboard, then resize the detail pane. Keep the selected event and its source accessible without horizontal scrolling.
- AC-23 (FR-13): Trace `AC-12` in `2026-12/14-portal-diagram-palette` at 1117 × 1279 and 1366 × 768 CSS pixels. Keep the single completion of `M02.VAL03` distinct from the five events of `M04.VAL03`. Both reopenings at lines 151 and 165 lead to their own explanations. Changing between diagram and text keeps the selected event. Opening that event in the plan retains its validation and source line. The three criterion results remain distinct from the verdicts of the three reviews.

## 8. Expected Impacts (Architecture, Contracts, CLI/API, Docs)

Record the rendering boundary in a new ADR. Amend ADR 0008's statement that only `status` reads a whole spec. `status` remains the terminal and JSON query. `preview render` publishes a disposable view of the same facts. ADRs 0003–0005 still govern retention, workspace ownership and who can make decisions.

The CLI gains one operation. The shared interpretation of records must make source locations, explicit evidence references and review results available to the view. No change to the Markdown grammar, manifest schema or optional portal is required.

Update the shipped skill and records guide together with their managed copies. Cover the command, JSON, cleanup, offline limits, sharing scope and distinction between reading and prototyping in the README, CLI and skills references, workspace guide and session walkthrough. Keep examples independent of this repository's dated records.

## 9. Risks and Mitigations

The most misleading view would combine a current checklist with an old verdict and call the change complete. Keep the revision, phase and source passage next to each claim. The snapshot records what Faber read from each file. It cannot promise that an external editor saved every file at the same instant.

A reader sharing just the plan could send the whole history by mistake. List the included records on the page and explain the scope of fragment links in the skill. A static guard alone cannot prove safe rendering. Verify actual browser behavior as well as the guard.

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

- Order the main views as Read, Plan, Trace, Evidence and Review. Use the same order for keyboard navigation. An item link opens its own view directly.
- Avoid colored stripes along the left edge of evidence, notices and selected rows. Name the event and pair it with its icon. Keep the selected event and its explanation together.
- Adapt the event sequence to the width of the detail pane. Preserve the labels, source lines and order when the sequence needs more room.

## 10. Decisions and Open Questions

### Decisions

See the desktop design decisions in section 9 and the [implementation plan](plan.md) for the accepted layout.

### Open questions at drafting time

- **How much width does each part need?** Try a searchable index with titles beside the checklist and detail where all three fit, and a compact milestone selector otherwise. Test the dense case in AC-19 alongside the real reopening in AC-20. If a person must scroll past the list to see why the selected item was reopened or loses the active milestone, revise the arrangement before planning. The exact layout remains under review.
- **Should a focused plan become a separate export?** Revisit after testing the unified view. A request to share only a plan would require a file with the other records excluded and an explicit boundary for linked evidence. A fragment or focus control alone cannot provide this.

- **Residual Dissent and Falsifiers** — There was no dissent on the first delivery. If repeated regeneration interrupts two real implementation sessions, or a reader acts on a stale snapshot, revisit a local, read-only server that reuses the same view. A server would still observe only saved evidence.
- **How much history should the first release connect?** Direct links to explicit item lists make the reason for a reopening discoverable. Inferring relationships from prose could attribute evidence to the wrong item. The proposed boundary is FR-07. Preserve everything else in document order.
- **How should we judge usefulness?** During a handoff, ask a reader without the chat to identify open work and review reservations in ten seconds. Ask a developer to explain a reopening and resume a late milestone. Compare time and accuracy. Mistaking a recorded correction for reviewer confirmation disqualifies a design.
