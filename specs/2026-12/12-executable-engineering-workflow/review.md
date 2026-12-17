<!-- faber:review v2 -->
# Independent review — executable engineering workflow

> Record · en · `specs/2026-12/12-executable-engineering-workflow/review.md`
> Requirements: `specs/2026-12/12-executable-engineering-workflow/requirements.md`

<!-- faber:index -->
**Last complete** · [EVAL-003](#eval-003) · **Pending** · —

| Evaluation | Date | Phase | Revision | Verdict | Open |
| --- | --- | --- | --- | --- | ---: |
| [EVAL-003](#eval-003) | 2026-12-12 | local | M05 working diff C | APPROVED | 0 |
| [EVAL-002](#eval-002) | 2026-12-12 | local | M05 working diff B | BLOCKED | 2 |
| [EVAL-001](#eval-001) | Unrecorded | local | M05 working diff A | BLOCKED | 5 |
<!-- /faber:index -->

## EVAL-001

> Date: Unrecorded
> Phase: local
> Revision: M05 working diff A
> Verdict: BLOCKED
> Vocabulary: updated on 2026-12-14 by `specs/2026-12/14-one-word-per-record`. Commands, files and tests carry their current names. Decisions, results, dates and line numbers are as first written.

### 1. Executive Summary

Two blockers and three major findings remain open. A reused slug can select different specs across commands. The parser can also miss a duplicated criterion and an open blocker visible in Markdown.

The working diff, including the requirements and the plan, had nothing staged. I reproduced the binary diff and all new files in a detached sibling at the same HEAD. I compared status, the binary diff, modes and contents before testing and rechecked the original checkout before writing this report. A SHA-256 over the sorted file inventory, with each mode followed by its `sha256sum` line, matched in both trees.

### 2. Verification by Axis

- **Requirements.** FR-01 through FR-03 and FR-05 have reproducible gaps. The FR-04 pilot supports optional batch recording for recognized plans. Review results and recorded commands remain human claims under NFR-01.
- **Architecture.** The CLI delegates record interpretation to `internal/spec` and uses the portal for catalog and preview operations. The isolation run of `make ci-fast` passed with zero lint issues, 88.2% coverage, both documentation checks and six harness checks.
- **Correctness.** I ran `./bin/faber status 2026-12/12-executable-engineering-workflow --json` and generated the first review in isolation. The binary surfaced both open milestone items and both final checks. The cases below used temporary copies of the records and independent calls to the built binary.
- **Security and supply chain.** Writes use the project lock, confined file operations and guarded replacement. ADR 0005 describes the remaining race with an external editor. Goldmark v1.8.7 is pinned. The preview command invokes an embedded script, but its external-resource checks miss ordinary HTML.
- **Test quality.** All nine named CLI tests below passed individually via `scripts/go-test-nonempty.sh <name> -count=1 -run '^<name>$' ./internal/cli`. They catch stale writes, lost bytes and malformed structures. The additional cases below exposed gaps outside their fixtures.
- **Documentation and operation.** The embedded skills match the checkout byte for byte. The supplied 1440 px captures show the spec and evidence guides, diagrams, commands and navigation. I inspected the reported `make ci-full`, `make fuzz` and `make test-adr test-mermaid` logs separately. These are local implementation results. Remote CI, publication, installation and observation were outside the approved scope.

### 3. AC Traceability

- AC-01: FAIL — `TestResearchBeforeRequirements` and `TestUnrecognizedSpec` cover dated reuse and ambiguous status. Cross-kind lookups disagree in REV-001.
- AC-02: FAIL — `TestPlanTrace` detects canonical duplicate IDs and invalid links. REV-002 misses a top-level duplicate and REV-004 rejects a normal link.
- AC-03: FAIL — `TestIndependentReview` preserves CRLF prefixes and same-day evaluations. REV-002 hides a blocker and REV-003 permits a missing disposition.
- AC-04: PASS — `TestRecordGuardedBatch` verifies no writes for repeated or unknown items, stale digests and premature closure. It checks preview, exact prefix changes and reopening. The plan records a separate two-writer pilot.
- AC-05: FAIL — `TestCatalogCommands` verifies ordered registration and prior file preservation. `TestEmbeddedPreview` rejects the compact script tag, but three ordinary resource references pass in REV-005.
- AC-06: PASS — `TestAdvertisedOperations` and `TestShippedSkillOperations` check advertised commands and flags. The built CLI lists every advertised operation. Desktop evidence and this independent local audit establish integration coverage. The findings below still prevent approval.

### 4. Findings

#### REV-001: A reused slug can identify two different specs [BLOCKER]

At `internal/spec/spec.go:159`, lookup filters by record kind before counting matches. I kept the current requirements and added a research-only directory for the same slug on December 11. `status executable-engineering-workflow` rejected the ambiguity, while `requirements show` and `research show` each returned 0 for that slug and read different dates. A handoff can join unrelated records. Resolve the spec first, then check for the requested kind. Test both lookups and exact dated IDs.

#### REV-002: Top-level Markdown can conceal duplicate criteria and blocking findings [BLOCKER]

The raw prefix checks at `internal/spec/structure.go:53` and `internal/spec/review.go:106` miss valid top-level blocks. I inserted a blank line followed by one leading space and `- AC-01: duplicate` in the criteria section. `requirements check` returned 0. In a complete APPROVED review, one leading space before `### REV-001: Broken [BLOCKER]` yielded exit 0 and an empty finding list. Removing that space caused exit 1 with REV-001 open. Recognize or explicitly reject these declarations using the top-level Markdown context. Cover indentation and spacing while preserving the exclusions for examples and nested blocks.

#### REV-003: A re-evaluation can omit the previous finding entirely [MAJOR]

At `internal/spec/review.go:59-71`, the per-evaluation map catches repeated dispositions but never checks for missing ones. I appended a new evaluation to a review with an open MINOR, filled the criterion results and APPROVED verdict, then deleted the entire generated `- REV-001: OPEN — ...` line. `review check` returned 0. The finding remained open without the required current assessment. Require one evidenced disposition per previously open ID. Cover omission, explicit OPEN and RESOLVED in separate cases.

#### REV-004: A normal Markdown link invalidates a plan [MAJOR]

At `internal/spec/structure.go:16,118`, every bullet starting with a bracket is treated as a checkbox candidate. Adding `- [Design context](https://example.org)` to the executive summary caused `plan check` to exit 1 with a checkbox error, blocking evidence recording. Distinguish prose links from checklist syntax. Keep malformed task controls failing and prove a plan with a link remains editable.

#### REV-005: Offline preview checks miss remote resources [MAJOR]

The guard loaded by `internal/portal/preview.go` uses line-based expressions at `.agents/skills/faber-preview/scripts/check-preview.sh:38-57`. With the required banner, `preview check` returned 0 for each of `<script src = 'https://example.org/file.js'></script>`, the same script with a newline between `<script` and `src=`, and `<img src='https://example.org/file.png'>`. The compact script control returned 1. A preview can depend on the network despite passing. Check the resource attributes across ordinary HTML whitespace and line breaks, include images and test all three cases against the shipped guard. Keep actual offline rendering as a separate check.

### 5. Recommended Next Steps

Resolve all five findings with negative and positive controls. Re-run the integrated local checks on the repaired diff and append an independent evaluation for the new revision. Keep M05 closure and final checks open until verification is complete.

## EVAL-002

> Date: 2026-12-12
> Phase: local
> Revision: M05 working diff B
> Verdict: BLOCKED

### 1. Executive Summary

Criteria · 3 pass · 3 fail. Findings · 5 resolved · 2 open.

### 2. Verification by Axis

All five original findings are resolved. Two new regressions affect checks and edits. One blocker and one major finding remain open.

I reproduced the working diff on the same detached base. The inventory hash matched in both trees using the original method. The original diff, status and file contents were unchanged before this appendix. In isolation, `make ci-fast` passed at 88.4% coverage with zero lint issues and six passing harness checks. All nine earlier CLI tests and the three new tests below passed individually through the non-empty runner. I also ran 34 CLI invocations against disposable copies to verify the five corrections before testing adjacent cases.

The supplied local `make ci-full` log shows the upgrade checks passed and the scanner reported no vulnerabilities. `make fuzz` passed. I checked the reported `make test-adr test-mermaid` log. The implementation retains the existing package and file boundaries. Remote CI, publication, installation and observation remain outside scope.

### 3. AC Traceability

- AC-01: PASS — `TestAmbiguousAcrossKinds`, research-first creation and dated lookups passed.

- AC-02: FAIL — `TestPlanTrace` and `TestTopLevelSyntax` passed, but a malformed task disappears from status in REV-006.

- AC-03: FAIL — `TestIndependentReview` and `TestReviewCannotHideFindings` passed. REV-007 prevents re-evaluating a complete review that lists requirements in its audit.

- AC-04: FAIL — `TestRecordGuardedBatch` passed, but both guarded writes in REV-006 succeeded on ambiguous or incomplete input.

- AC-05: PASS — `TestCatalogCommands` and `TestEmbeddedPreview` passed. Manual resource checks rejected all three prior examples and accepted local inline content.

- AC-06: PASS — `TestShippedSkillOperations` and `TestAdvertisedOperations` passed. The binary lists every advertised operation and the desktop checks were repeated locally.

### 4. Findings

- REV-001: RESOLVED — Both `show` commands and `status` reject the shared slug. Both full IDs read the intended files. [EV-007](execution.md#ev-007)

- REV-002: RESOLVED — Indented and alternate declarations fail with matching source lines across checks and status. An indented blocker now fails the review check. [EV-007](execution.md#ev-007)

- REV-003: RESOLVED — Omitting the previous MINOR disposition fails. OPEN and PARTIAL keep the finding open, and RESOLVED clears it. [EV-007](execution.md#ev-007)

- REV-004: RESOLVED — Both the design link and `[X](./X)` survived a real batch edit with byte-for-byte agreement between preview and write. [EV-007](execution.md#ev-007)

- REV-005: RESOLVED — The embedded guard rejects spaced and multiline script sources, an external image, a compact remote script and a remote video poster. This remains a static check. [EV-007](execution.md#ev-007)

#### REV-006: A missing space after a checkbox hides work from guarded edits [BLOCKER]

At `internal/spec/structure.go:19,121`, the new candidate filter excludes a task ID attached directly to a checkbox. On a temporary copy of this plan I replaced `[x] M05.TASK02` with `[ ]M05.TASK02`. The check passed and `plan record --done M05.VAL02,M05.CLOSE01` wrote a closed milestone with the task still visibly open. In a fresh copy, `[ ]M05.TASK01` on the second task hid a repeated ID and `--reopen M05.TASK01` edited just the first occurrence. Reject malformed checkbox and ID combinations before selecting a batch. Verify both operations fail with the entire file unchanged and keep the valid link controls.

#### REV-007: Review prose about requirements is parsed as acceptance results [MAJOR]

At `internal/spec/review.go:56-57` the new test for acceptance results also matches FR and NFR bullets, while `trace` only accepts AC results. Inserting `- FR-01: The implementation meets this requirement.` and an NFR bullet under Verification by Axis changed a valid review to partial. Both lines reported missing AC evidence despite all six results being present. This prevents the next guarded evaluation. Restrict result detection to AC lines and test that FR and NFR prose remains readable while malformed AC results fail.

Recheck these two regressions and all original controls on the next working diff before closing M05.

### 5. Recommended Next Steps

Open at this revision · `REV-006`, `REV-007`.

## EVAL-003

> Date: 2026-12-12
> Phase: local
> Revision: M05 working diff C
> Verdict: APPROVED

### 1. Executive Summary

Criteria · 6 pass. Findings · 2 resolved · 0 open.

### 2. Verification by Axis

No open or new findings for local integration. Both checkouts matched across the whole working diff. In isolation, `make ci-fast` passed at 88.4% coverage. Fourteen focused CLI tests passed through the non-empty runner. I repeated all seven cases and their controls in 52 CLI calls. The supplied logs confirm both regressions before repair and passing local `make ci-full`, `make fuzz` and `make test-adr test-mermaid` runs afterward. Remote CI, publication, installation and observation remain outside this verdict.

### 3. AC Traceability

- AC-01: PASS — `TestAmbiguousAcrossKinds` refused mixed dates. A pt-BR research-only ID remained visible and reusable.

- AC-02: PASS — `TestPlanTrace` and `TestTopLevelSyntax` caught invalid references and duplicate declarations. Linked prose survived editing.

- AC-03: PASS — `TestIndependentReview` and `TestReviewCannotHideFindings` preserved prior bytes and rejected hidden blockers and missing dispositions.

- AC-04: PASS — `TestRecordGuardedBatch` and manual edits verified exact preview bytes, stale-write refusal and reopening.

- AC-05: PASS — A second ADR preserved the first file digest. `TestEmbeddedPreview` and direct checks rejected remote script and image examples.

- AC-06: PASS — `TestShippedSkillOperations` and `TestAdvertisedOperations` passed. The CLI lists every advertised operation and the desktop checks passed.

### 4. Findings

- REV-006: RESOLVED — `TestMalformedCheckboxCannotHideOpenWork` passed. Both reported cases refused preview and write, preserving every byte. [EV-009](execution.md#ev-009)

- REV-007: RESOLVED — `TestReviewReferencesRequirements` passed. FR and NFR prose allowed reassessment. Missing or malformed AC results still failed. [EV-009](execution.md#ev-009)

### 5. Recommended Next Steps

No open findings remain at this evaluation.
