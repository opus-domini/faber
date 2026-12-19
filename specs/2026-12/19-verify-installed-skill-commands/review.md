<!-- faber:review v2 -->
# Independent review — verify installed skill commands

> Record · en · `specs/2026-12/19-verify-installed-skill-commands/review.md`
> Requirements: `specs/2026-12/19-verify-installed-skill-commands/requirements.md`

<!-- faber:index -->
**Last complete** · [EVAL-002](#eval-002) · **Pending** · —

| Evaluation | Date | Phase | Revision | Verdict | Open |
| --- | --- | --- | --- | --- | ---: |
| [EVAL-002](#eval-002) | 2026-12-19 | local | Working diff 587852efe4b5 over … | APPROVED | 0 |
| [EVAL-001](#eval-001) | 2026-12-19 | local | Working diff 56f94460e21f over … | BLOCKED | 7 |
<!-- /faber:index -->

## EVAL-001

> Date: 2026-12-19
> Phase: local
> Revision: Working diff 56f94460e21f over e4e9827 on codex/ui-refinements
> Verdict: BLOCKED

### 1. Executive Summary

Three independent reviewers checked the recovery contract, the instructions a single agent receives, and offline rendering and adoption. The new commands worked on the main path. A text-mode write, a fresh review checkout and alternative image sources exposed gaps.

### 2. Verification by Axis

- Requirements and correctness — compared the eight installed files with the working diff, including new tests. Inspected the summary and the commands against a real local build.
- Architecture and documentation — the parser now runs in the portal package. The rendering checks use a real record and confined file reads. The dependency diagram and two installation counts lag behind.
- Workspace and ownership — a local edit to the retired script blocked the update before any change. A clean update preserved team material. An unprepared verification directory still needs protection.
- Tests — `make ci-fast` passed with 93.5% Go coverage and 314 web tests. `make test-upgrade` passed. An overlay removing instructions in only one skill escaped the suite. New failing probes confirmed both editor issues before repair.

### 3. AC Traceability

- AC-01: FAIL — a large old cell fits the text reply but prevents the JSON receipt required for recovery. See REV-001.
- AC-02: FAIL — the installed test exercised 62 examples, but a missing command could hide behind a copy in another skill. Verification could also create temporary files too early. See REV-003 and REV-004.
- AC-03: PASS — TestSessionStatus and TestUncoveredRequirements distinguished pending and completed rounds, null progress, open IDs and informational gaps.
- AC-04: FAIL — CSS image alternatives bypassed file checks and the parser split a self-contained image URL at its comma. See REV-005 and REV-006.

### 4. Findings

#### REV-001: The text writer can exceed the JSON receipt limit [MAJOR]

In `internal/cli/requirements_edit.go` a cell holding 360,000 greater-than signs appears twice in the receipt. The smaller repaired row fits reconciliation. The JSON path refuses the edit, but the text path publishes it. Budget the machine receipt for either output mode.

#### REV-002: Focus advertises an oversized draft as eligible [MINOR]

In `internal/cli/requirements_show.go` both focus queries return eligible for a base one byte over 4 MiB. Share the writer's refusal with the index and item views.

#### REV-003: Shared commands mask missing instructions [MAJOR]

In `internal/cli/skills_test.go` removing status and execution check from the execution skill alone leaves both command tests green. Require the needed commands in each installed file before deduplicating executions.

#### REV-004: A review gate can claim space before preparation [MAJOR]

The review skill isolates builds in a clean checkout. A gate writing coverage into the unprepared temporary directory leaves files whose ownership the CLI must refuse. Verify protection and prepare authorized disposable paths first. Preserve the original checkout.

#### REV-005: CSS image alternatives escape resource checks [BLOCKER]

In `internal/portal/preview.go` a quoted `image-set` candidate referencing a missing image, a parent outside the tree or a remote address gets a file URL. Check each candidate, including prefixed syntax.

#### REV-006: The guard rejects valid offline content [MAJOR]

The same parser splits `srcset` on every comma, rejecting data images and query strings. It also treats commented CSS and inert JSON examples as loads. Test a valid first candidate and a forbidden second candidate.

#### REV-007: The installation inventory and package diagram lag the change [MINOR]

The adoption and manifest diagrams still count two preview resources. The architecture diagram omits the portal import of spec. Update them and retire the obsolete executable-bit test name.

### 5. Recommended Next Steps

Fix the seven findings, repeat the failing probes, rerun the fast and upgrade checks, and request a fresh review of that working diff. Preserve the adoption decision and open finding of the separate editor study.

## EVAL-002

> Date: 2026-12-19
> Phase: local
> Revision: Working diff 587852efe4b5 over e4e9827 on codex/ui-refinements
> Verdict: APPROVED

### 1. Executive Summary

The three reviewers approved their scopes after corrections. The guard and the receipt agree across output modes. The installed skills lead to complete calls and the test detects an omission in a single file. Offline previews recognize the checked assets and reject missing and remote alternatives. No new finding remains open.

### 2. Verification by Axis

- Scope and architecture — command mechanics stay in Go. The agent verifies intent, permission and evidence. The installed example tests invoke the CLI with controlled arguments. The portal checks HTML without a shell. The package diagram now shows the portal reading the spec address.
- Correctness and failure recovery — the data reviewer repeated the size and focus tests and checked all 14 summaries against full inspections. The skills reviewer repeated the missing-command experiment and the isolated verification procedure. These reviews applied to working diff e63f7da7682f. The final change only affected the preview parser and its tests. The preview reviewer repeated the asset matrix on 587852efe4b5.
- Authority and ownership — the preview skill limits shutdown to the server it started for this request. The execution skill distinguishes open findings of the last completed round from historical or pending entries. Independently checked the status distinction on a three-round fixture. An accepted command cannot decide that remediation is authorized.
- Tests and documentation — [EV-004](execution.md#ev-004) records the final fast gate and upgrade test. All ten fuzz targets also passed a bounded three-second run per target during the review. The portal rendered the updated inventory and package diagrams.
- Limits — the review covers the local working diff and controlled calls. A static preview check cannot verify runtime behavior. No remote checks, agent adoption experiment or installation took place.

### 3. AC Traceability

- AC-01: PASS — [EV-001](execution.md#ev-001) records the base, receipt and recovery checks. At the ceiling, the reviewer recovered published changes with a matching receipt and observed the same effects with an absent or damaged reply. Excess output was refused before writing.
- AC-02: PASS — [EV-003](execution.md#ev-003) exercised installed examples and refusal paths. The adversarial overlay now fails when one skill loses its digest lookup, execution check or preparation preview. The clean review checkout prepared its temporary directory before producing coverage.
- AC-03: PASS — [EV-001](execution.md#ev-001) compared record digests and gaps. A plan with invalid traceability reported unavailable progress. Invalid requirements withheld inferred gaps. The pending round left the previous complete verdict visible.
- AC-04: PASS — [EV-002](execution.md#ev-002) covered local and rejected addresses. The reviewer verified 38 source and asset cases plus three checks of media types and diagnostics. An embedded WOFF2 font in the final pass succeeded without allowing outside files or remote sources.

### 4. Findings

- REV-001: RESOLVED — [EV-001](execution.md#ev-001) verifies refusal in both modes when the escaped old cell makes the JSON receipt too large.
- REV-002: RESOLVED — [EV-001](execution.md#ev-001) verifies that both focus views explain why the oversized draft is ineligible.
- REV-003: RESOLVED — [EV-003](execution.md#ev-003) verifies that another skill cannot supply a missing execution check or digest lookup.
- REV-004: RESOLVED — [EV-003](execution.md#ev-003) confirms that preparation precedes writes in the authorized verification checkout and existing material stays untouched.
- REV-005: RESOLVED — [EV-002](execution.md#ev-002) covers quoted and prefixed image alternatives, including a forbidden later source.
- REV-006: RESOLVED — [EV-002](execution.md#ev-002) confirms embedded images and fonts, URL commas, commented CSS, inert JSON and a punctuated source. Unsupported data payloads stay out of diagnostics.
- REV-007: RESOLVED — [EV-002](execution.md#ev-002) verifies the installation counts and rendered diagrams. The frontmatter test now describes the remaining checks.

### 5. Recommended Next Steps

Keep the explicit request gate for the editor. The separate adoption study still owns its evaluation criteria and unresolved recovery question.
