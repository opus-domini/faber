<!-- faber:review v8 en -->

# Review — verify installed skill commands

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**The seven findings are resolved**

- **Verdict** approved · [EVAL-002](#eval-002)
- **Reviewed** 2026-12-19 on e4e9827, uncommitted
- **Limit** none stated

### Findings

- [x] [REV-001](#rev-001) (major): The text writer can exceed the JSON receipt limit · resolved in [EVAL-002](#eval-002)
- [x] [REV-002](#rev-002) (minor): Focus advertises an oversized draft as eligible · resolved in [EVAL-002](#eval-002)
- [x] [REV-003](#rev-003) (major): Shared commands mask missing instructions · resolved in [EVAL-002](#eval-002)
- [x] [REV-004](#rev-004) (major): A review gate can claim space before preparation · resolved in [EVAL-002](#eval-002)
- [x] [REV-005](#rev-005) (blocker): CSS image alternatives escape resource checks · resolved in [EVAL-002](#eval-002)
- [x] [REV-006](#rev-006) (major): The guard rejects valid offline content · resolved in [EVAL-002](#eval-002)
- [x] [REV-007](#rev-007) (minor): The installation inventory and package diagram lag the change · resolved in [EVAL-002](#eval-002)

### Criteria

- **Passed** AC-01–AC-04

### History

| Evaluation | Reviewed | Verdict | Open |
| --- | --- | --- | ---: |
| [EVAL-002](#eval-002) The seven findings are resolved | 2026-12-19 on e4e9827, uncommitted | approved | — |
| [EVAL-001](#eval-001) The new commands work on the main path and have gaps on three others | 2026-12-19 on e4e9827, uncommitted | blocked | 7 |

## 2. Evaluations

### EVAL-001

**The new commands work on the main path and have gaps on three others**

- **Verdict** blocked
- **Reviewed** 2026-12-19 on e4e9827, uncommitted

Three independent reviewers checked the recovery contract, the instructions a single agent receives, and offline rendering and adoption. The new commands worked on the main path. A text-mode write, a fresh review checkout and alternative image sources exposed gaps.

#### Findings

##### REV-001

**The text writer can exceed the JSON receipt limit**

- **Severity** major

In `internal/cli/requirements_edit.go` a cell holding 360,000 greater-than signs appears twice in the receipt. The smaller repaired row fits reconciliation. The JSON path refuses the edit, but the text path publishes it. Budget the machine receipt for either output mode.

##### REV-002

**Focus advertises an oversized draft as eligible**

- **Severity** minor

In `internal/cli/requirements_show.go` both focus queries return eligible for a base one byte over 4 MiB. Share the writer's refusal with the index and item views.

##### REV-003

**Shared commands mask missing instructions**

- **Severity** major

In `internal/cli/skills_test.go` removing status and execution check from the execution skill alone leaves both command tests green. Require the needed commands in each installed file before deduplicating executions.

##### REV-004

**A review gate can claim space before preparation**

- **Severity** major

The review skill isolates builds in a clean checkout. A gate writing coverage into the unprepared temporary directory leaves files whose ownership the CLI must refuse. Verify protection and prepare authorized disposable paths first. Preserve the original checkout.

##### REV-005

**CSS image alternatives escape resource checks**

- **Severity** blocker

In `internal/portal/preview.go` a quoted `image-set` candidate referencing a missing image, a parent outside the tree or a remote address gets a file URL. Check each candidate, including prefixed syntax.

##### REV-006

**The guard rejects valid offline content**

- **Severity** major

The same parser splits `srcset` on every comma, rejecting data images and query strings. It also treats commented CSS and inert JSON examples as loads. Test a valid first candidate and a forbidden second candidate.

##### REV-007

**The installation inventory and package diagram lag the change**

- **Severity** minor

The adoption and manifest diagrams still count two preview resources. The architecture diagram omits the portal import of spec. Update them and retire the obsolete executable-bit test name.

#### Criteria

- **Failed** AC-01 ([REV-001](#rev-001)): a large old cell fits the text reply but prevents the JSON receipt required for recovery. See REV-001.
- **Failed** AC-02 ([REV-003](#rev-003), [REV-004](#rev-004)): the installed test exercised 62 examples, but a missing command could hide behind a copy in another skill. Verification could also create temporary files too early. See REV-003 and REV-004.
- **Passed** AC-03: TestSessionStatus and TestUncoveredRequirements distinguished pending and completed rounds, null progress, open IDs and informational gaps.
- **Failed** AC-04 ([REV-005](#rev-005), [REV-006](#rev-006)): CSS image alternatives bypassed file checks and the parser split a self-contained image URL at its comma. See REV-005 and REV-006.

#### Checks

**Revision.** Working diff 56f94460e21f over e4e9827 on codex/ui-refinements.

Requirements and correctness — compared the eight installed files with the working diff, including new tests. Inspected the summary and the commands against a real local build.

- Architecture and documentation — the parser now runs in the portal package. The rendering checks use a real record and confined file reads. The dependency diagram and two installation counts lag behind.
- Workspace and ownership — a local edit to the retired script blocked the update before any change. A clean update preserved team material. An unprepared verification directory still needs protection.
- Tests — `make ci-fast` passed with 93.5% Go coverage and 314 web tests. `make test-upgrade` passed. An overlay removing instructions in only one skill escaped the suite. New failing probes confirmed both editor issues before repair.

**Recommended next steps.** Fix the seven findings, repeat the failing probes, rerun the fast and upgrade checks, and request a fresh review of that working diff. Preserve the adoption decision and open finding of the separate editor study.

### EVAL-002

**The seven findings are resolved**

- **Verdict** approved
- **Reviewed** 2026-12-19 on e4e9827, uncommitted

The three reviewers approved their scopes after corrections. The guard and the receipt agree across output modes. The installed skills lead to complete calls and the test detects an omission in a single file. Offline previews recognize the checked assets and reject missing and remote alternatives. No new finding remains open.

#### Findings

- **Resolved** [REV-001](#rev-001): [EV-001](execution.md#ev-001) verifies refusal in both modes when the escaped old cell makes the JSON receipt too large.
- **Resolved** [REV-002](#rev-002): [EV-001](execution.md#ev-001) verifies that both focus views explain why the oversized draft is ineligible.
- **Resolved** [REV-003](#rev-003): [EV-003](execution.md#ev-003) verifies that another skill cannot supply a missing execution check or digest lookup.
- **Resolved** [REV-004](#rev-004): [EV-003](execution.md#ev-003) confirms that preparation precedes writes in the authorized verification checkout and existing material stays untouched.
- **Resolved** [REV-005](#rev-005): [EV-002](execution.md#ev-002) covers quoted and prefixed image alternatives, including a forbidden later source.
- **Resolved** [REV-006](#rev-006): [EV-002](execution.md#ev-002) confirms embedded images and fonts, URL commas, commented CSS, inert JSON and a punctuated source. Unsupported data payloads stay out of diagnostics.
- **Resolved** [REV-007](#rev-007): [EV-002](execution.md#ev-002) verifies the installation counts and rendered diagrams. The frontmatter test now describes the remaining checks.

#### Criteria

- **Passed** AC-01: [EV-001](execution.md#ev-001) records the base, receipt and recovery checks. At the ceiling, the reviewer recovered published changes with a matching receipt and observed the same effects with an absent or damaged reply. Excess output was refused before writing.
- **Passed** AC-02: [EV-003](execution.md#ev-003) exercised installed examples and refusal paths. The adversarial overlay now fails when one skill loses its digest lookup, execution check or preparation preview. The clean review checkout prepared its temporary directory before producing coverage.
- **Passed** AC-03: [EV-001](execution.md#ev-001) compared record digests and gaps. A plan with invalid traceability reported unavailable progress. Invalid requirements withheld inferred gaps. The pending round left the previous complete verdict visible.
- **Passed** AC-04: [EV-002](execution.md#ev-002) covered local and rejected addresses. The reviewer verified 38 source and asset cases plus three checks of media types and diagnostics. An embedded WOFF2 font in the final pass succeeded without allowing outside files or remote sources.

#### Checks

**Revision.** Working diff 587852efe4b5 over e4e9827 on codex/ui-refinements.

Scope and architecture — command mechanics stay in Go. The agent verifies intent, permission and evidence. The installed example tests invoke the CLI with controlled arguments. The portal checks HTML without a shell. The package diagram now shows the portal reading the spec address.

- Correctness and failure recovery — the data reviewer repeated the size and focus tests and checked all 14 summaries against full inspections. The skills reviewer repeated the missing-command experiment and the isolated verification procedure. These reviews applied to working diff e63f7da7682f. The final change only affected the preview parser and its tests. The preview reviewer repeated the asset matrix on 587852efe4b5.
- Authority and ownership — the preview skill limits shutdown to the server it started for this request. The execution skill distinguishes open findings of the last completed round from historical or pending entries. Independently checked the status distinction on a three-round fixture. An accepted command cannot decide that remediation is authorized.
- Tests and documentation — [EV-004](execution.md#ev-004) records the final fast gate and upgrade test. All ten fuzz targets also passed a bounded three-second run per target during the review. The portal rendered the updated inventory and package diagrams.
- Limits — the review covers the local working diff and controlled calls. A static preview check cannot verify runtime behavior. No remote checks, agent adoption experiment or installation took place.

**Recommended next steps.** Keep the explicit request gate for the editor. The separate adoption study still owns its evaluation criteria and unresolved recovery question.
