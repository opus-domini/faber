<!-- faber:plan v6 -->
# Implementation plan — visualize engineering records

> Record · en · `specs/2026-12/15-visualize-engineering-records/plan.md`
> Requirements: `specs/2026-12/15-visualize-engineering-records/requirements.md`
> Execution: [checklist and history](execution.md), separated on 2026-12-17. Earlier line references refer to the plan at `75cf984`.

## 1. Executive Summary and Target State

Implement the approved first version of the snapshot of a spec. One invocation of `faber preview render <id-or-slug>` replaces one disposable page. A browser opens it directly. No portal, server, agent, live updates or separate exports are required.

## 2. Architectural Decisions and Boundaries

### Decisions

#### DEC-05

**Keep the inspection in the record package**

- **Origin** Historical
- **Decided by** Unrecorded
- **Date** Unrecorded

The scope is the working requirements with digest `8da2b58b4c17db51312e25ff9a2a550c84c2415673df76d0d36c1390d1b2be59`, which is the file as it stood until `a55d3f2`. Commit `14086a0` replaced the retired word "initiative" by "spec" in ten lines of that file, three of which place it after its noun ("single view of the spec" and, twice, "overview of the spec"), and changed nothing else, so the same scope now has the digest `cab5ec683895d70f973b3f190d98bd944966278888a5c39a7184f21999615271` that `faber status` reports. The owner approved the unified desktop direction and requested implementation. Reuse spec resolution and inspection, the project language, writer lock, workspace protection and confined atomic writes. Keep status JSON stable. Expose locations, explicit evidence and per-evaluation results from the inspected bytes. A pending review may follow completed evaluations. Do not build graphs from ambiguous declarations.

#### DEC-06

**Embed a separate presentation**

- **Origin** Historical
- **Decided by** Unrecorded
- **Date** Unrecorded

Introduce `internal/preview` as a consumer of these facts. Embed its own presentation assets. Keep the optional documentation portal independent. Use the existing Markdown parser for reading, with inert links, literal HTML and code. Encode the entire data payload separately from executable resources so that quoted network calls cannot fool the static guard. Restrict browser resource loading. No project scripts or templates run. The protected workspace marker is mandatory even on dry runs. Reuse the guard without weakening checks for prototypes.

#### DEC-07

**Keep the accepted reading order and themes**

- **Origin** Historical
- **Decided by** Unrecorded
- **Date** Unrecorded

Keep the approved order Read, Plan, Trace, Evidence and Review, with one overview and System, Light and Dark choices. Use a searchable index, checklist grouped by task, validation and closure, and adjacent item detail. Collapse the index before crowding evidence. Preserve denominators while filtering. Show long histories vertically with an adjacent explanation, short histories inline when space permits. In Trace, show a criterion with one branch per validation, highlight only the path to the selected node, and keep the selected passage beside the tree. Give revision verdicts their own area. Switching to text or following an event to the plan preserves its identity. Use the latest reopening when there is no explicit selection. Show source lines, diagnostics and a return path. Avoid colored left-edge stripes.

## 3. Impact on docs and ADRs

Record the snapshot boundary in ADR 0011 and amend ADR 0008. Update the shared preview skill and records guide, managed digests, repository guidance, README, command reference, workflow and workspace documentation. Explain the privacy scope of the complete file and the difference between an offline snapshot and a custom prototype.

## 4. Execution Strategy and Ordering

Work locally on `codex/visualize-engineering-records` from main. The original checkout at 3965f2b was six commits behind, including a Goldmark update. The record shapes and example plans are unchanged. Keep changes uncommitted. Run each named focused test through `scripts/go-test-nonempty.sh <name> -count=1 -run '^<name>$' <package>`, requiring a matching pass. Run `make ci-fast` after each increment, inspect the diff and record local evidence. Test the actual file in a browser offline. Publication, installation, and remote CI are outside this delivery.

## 5. Implementation Milestones

### M01: Share observed records and protect disposable output

#### M01 Tasks

- M01.TASK01: Extend internal/spec inspection with source locations, results and explicit evidence while preserving status and check behavior.
- M01.TASK02: Share the workspace ownership check for protected temporary output.

#### M01 Validations

- M01.VAL01 (AC-06, AC-07, AC-09, AC-10): Test evidence attribution and incomplete records.

  Run TestPreviewFacts in ./internal/spec with multiple evidence sections, batched IDs, misleading prose, a pending re-evaluation, invalid input and a source replaced after inspection. Verify locations and digests.

- M01.VAL02 (AC-12): Verify workspace ownership checks and safe cleanup.

  Run TestPreparedWorkspace in ./internal/workspace. A missing or changed marker must fail and cleanup must remain possible after preparation.

#### M01 Closure criteria

- M01.CLOSE01: Review the source boundaries and run make ci-fast before recording M01.

### M02: Publish the snapshot of one spec

#### M02 Tasks

- M02.TASK01: Build the localized offline renderer and protected reader.

  Build the independent renderer, inert record reader and localized interactive views in internal/preview. Register the package boundary in depguard.

- M02.TASK02: Wire the command, JSON, help, dry run and stable dated destination into internal/cli.

#### M02 Validations

- M02.VAL01 (AC-01, AC-02, AC-03, AC-09, AC-10, AC-12): Check CLI targets, errors, dry runs and workspace cleanup.

  Run TestPreviewRender in ./internal/cli. Verify exact targets, refresh, error documents, no-write predictions, path conflicts, unsafe sources and workspace cleanup.

- M02.VAL02 (AC-04, AC-11, AC-15): Verify snapshot fidelity, privacy and navigation.

  Run TestSnapshot in ./internal/preview and make test-preview. Exercise source fidelity, isolated execution, rejected remote prototypes, partial records, absent stages and navigation.

- M02.VAL03 (AC-05, AC-13, AC-16, AC-18, AC-19, AC-21): Exercise nineteen milestones at phone and desktop sizes.

  Run make test-preview with a dense 19-milestone plan at phone and desktop widths. Check focus, themes, filters, cross-links, counts, closure rules, stale links and both languages.

- M02.VAL04 (AC-06, AC-07, AC-08, AC-17, AC-20, AC-22, AC-23): Inspect the two real traces and their keyboard focus.

  Run make test-preview and open the two dated Faber examples with agent-browser at 1117 × 1279 and 1366 × 768. Check the branches, selected passages, review history and return from Trace. Verify the highlighted connection ends at the selected card.

#### M02 Closure criteria

- M02.CLOSE01: Validate the generated snapshot and record the results.

  Verify offline operation of the actual generated file, inspect the diff and run make ci-fast. Synchronize installed guidance in M03.

### M03: Ship the workflow and document the boundary

#### M03 Tasks

- M03.TASK01: Update the shared skill, records guide and managed copies. Document the command, privacy model, cleanup and ADR.

#### M03 Validations

- M03.VAL01 (AC-14): Verify the documentation, upgrade path and installed guidance.

  Run make docs-check, make test-upgrade and make ci-fast. Check help, version capabilities and the skill in initialized and updated projects. Confirm the existing record commands still work.

#### M03 Closure criteria

- M03.CLOSE01: Review docs, ADR catalog, working tree and checks. Record the local result.

## 6. Final Integrated Validation

### Local

- FINAL01: Run make ci-fast and make test-preview against the final code and inspect git diff --check.
- FINAL02: Recheck acceptance coverage, documentation and generated pages.

  Recheck the acceptance mapping, documentation and generated pages with the local binary. Leave unrelated files, installed tools and published releases untouched.
