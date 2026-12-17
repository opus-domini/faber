<!-- faber:review v2 -->
# Independent review — consistent artifact commands

> Record · en · `specs/2026-12/12-consistent-artifact-commands/review.md`
> Requirements: `specs/2026-12/12-consistent-artifact-commands/requirements.md`

<!-- faber:index -->
**Last complete** · [EVAL-002](#eval-002) · **Pending** · —

| Evaluation | Date | Phase | Revision | Verdict | Open |
| --- | --- | --- | --- | --- | ---: |
| [EVAL-002](#eval-002) | 2026-12-13 | local | Consistency diff B | APPROVED | 0 |
| [EVAL-001](#eval-001) | Unrecorded | local | Consistency diff A | BLOCKED | 4 |
<!-- /faber:index -->

## EVAL-001

> Date: Unrecorded
> Phase: local
> Revision: Consistency diff A
> Verdict: BLOCKED
> Vocabulary: updated on 2026-12-14 by `specs/2026-12/14-one-word-per-record`. Commands, files and tests carry their current names. Decisions, results, dates and line numbers are as first written.

### 1. Executive Summary

Three blockers and one major finding remain open. Two selectors fail on names that already exist, and the structural checks accept contradictory records.

I reproduced the unstaged working diff in a detached sibling, comparing the binary diff, status, contents and modes. The file inventory hashes matched. The records of the other specs were unchanged.

### 2. Verification by Axis

- **Requirements and correctness.** The command matrix is complete. The cases below expose gaps in identity reuse, ID selection and structural checks.
- **Architecture and security.** The CLI owns presentation, the domains select records and the Markdown package shares source locations. Writes retain confinement and locking. Read and preview tests preserve existing files.
- **Test quality.** Isolated `make ci-fast` passed with 88.9% coverage and zero lint issues. Seven named CLI tests below passed through the non-empty runner. Additional cases used disposable projects.
- **Documentation and operation.** Both desktop captures show twenty commands. I inspected the reported local `make ci-full`, `make fuzz` and the ADR and Mermaid browser checks. Remote CI, installation and publication are outside scope.

### 3. AC Traceability

- AC-01: FAIL — `TestRecordsJoinTheSpecAcrossDays` and `TestSharedSlugNeedsTheFullID` cover current names. REV-001 breaks reuse of an existing short slug.
- AC-02: FAIL — `TestArtifactRoundTrip` passed on fresh catalogs. REV-002 makes a newly returned ID unusable in a catalog that holds a numeric slug.
- AC-03: FAIL — `TestResearchSources` and `TestDecisionCatalogCheck` passed. Every repository decision passed. REV-003 and REV-004 expose missed contradictions and incorrect source lines.
- AC-04: PASS — `TestArtifactGrammar` and `TestShippedSkillOperations` passed. Updating an adopted pt-BR project changed six managed files and the manifest, then nothing. Hashes of team content, research and its existing ADR remained identical.

### 4. Findings

#### REV-001: Existing short slugs fail before lookup [BLOCKER]

At `internal/spec/spec.go:167-175`, new-name validation runs before checking established identities. With `specs/2024-01/01-short/research.md`, `research show short` worked and `spec new 2024-01/01-short --dry-run` selected the correct path. `spec new short --dry-run` exited 64. Resolve existing identities before applying fresh-slug rules. Test both directions, ambiguity and explicit dates.

#### REV-002: A numeric slug shadows a new ADR ID [BLOCKER]

At `internal/portal/decision.go:31-36`, a four-digit selector matches both IDs and slugs. In a catalog whose ADR 0001 has the slug `0002`, `adr show 0002` read 0001. Creating the next decision printed `0002`, but both show and check then rejected that ID as ambiguous. Reserve four-digit queries for exact IDs and cover the case without renaming decisions.

#### REV-003: Repeated final sections pass validation [BLOCKER]

At `internal/markdown/markdown.go:125-126`, validation stops at the first heading after the expected count. Appending a second `## 4. Consequências` to a completed decision or a second `## 8. Questões em aberto` to completed research gave exit 0. Reject repeated numbered sections at their source lines while allowing unnumbered appendices and fenced examples.

#### REV-004: ADR metadata checks miss ordered duplicates and mislocate differences [MAJOR]

At `internal/portal/decision.go:47,67-84`, adding `1. **Status:** Accepted` to a Proposed decision passed, as did a conflicting ordered date. Changing the actual status on line 3 or date on line 4 failed but both diagnostics pointed at line 1. Check all top-level list markers for duplicate fields and retain source lines for mismatches. Keep fenced examples excluded.

### 5. Recommended Next Steps

Add regression controls, repair the selectors and diagnostics, and repeat the local checks before an append-only re-evaluation.

## EVAL-002

> Date: 2026-12-13
> Phase: local
> Revision: Consistency diff B
> Verdict: APPROVED

### 1. Executive Summary

Criteria · 4 pass. Findings · 4 resolved · 0 open.

### 2. Verification by Axis

No open or new findings for local integration. The isolated copy matched the whole working diff. Isolated `make ci-fast` passed at 88.9% coverage. Eleven focused CLI tests passed through the non-empty runner. I repeated the four cases and their controls in 40 CLI calls. The supplied logs show successful local `make ci-full`, `make fuzz`, ADR and Mermaid checks and desktop inspection. Remote CI, installation and publication remain outside scope.

### 3. AC Traceability

- AC-01: PASS — `TestExistingSpecNames` and direct checks verified reuse in both directions, explicit date selection and refusal without writes on ambiguity.

- AC-02: PASS — `TestArtifactRoundTrip` passed for all five resources. The catalog with a numeric slug returned the correct content by ID.

- AC-03: PASS — `TestResearchSources` and `TestDecisionCatalogCheck` passed. Every repository ADR passed. Contradictions produced line-specific diagnostics.

- AC-04: PASS — `TestArtifactGrammar` and `TestShippedSkillOperations` passed. Updating the adopted pt-BR project changed six managed files and the manifest, then zero files. Hashes of team content, research and its existing ADR matched.

### 4. Findings

- REV-001: RESOLVED — Existing names resolved before fresh-name validation. Unused short names still failed. [EV-006](execution.md#ev-006)

- REV-002: RESOLVED — `TestDecisionIDPrecedence` and a catalog with a numeric slug confirmed `0002` selects no file before creation and only ADR 0002 afterward. [EV-007](execution.md#ev-007)

- REV-003: RESOLVED — `TestExtraNumberedSections` and LF and CRLF copies rejected repeated headings before and after appendices. Fenced examples passed. [EV-007](execution.md#ev-007)

- REV-004: RESOLVED — `TestDecisionFieldDiagnostics` and direct checks located status and date differences on lines 3 and 4 and conflicting ordered entries on line 6. [EV-007](execution.md#ev-007)

### 5. Recommended Next Steps

No open findings remain at this evaluation.
