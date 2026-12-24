<!-- faber:review v8 en -->

# Review — consistent artifact commands

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**The four findings are resolved**

- **Verdict** approved · [EVAL-002](#eval-002)
- **Reviewed** 2026-12-13 on Consistency diff B
- **Limit** Remote CI, installation and publication remain outside scope.

### Findings

- [x] [REV-001](#rev-001) (blocker): Existing short slugs fail before lookup · resolved in [EVAL-002](#eval-002)
- [x] [REV-002](#rev-002) (blocker): A numeric slug shadows a new ADR ID · resolved in [EVAL-002](#eval-002)
- [x] [REV-003](#rev-003) (blocker): Repeated final sections pass validation · resolved in [EVAL-002](#eval-002)
- [x] [REV-004](#rev-004) (major): ADR metadata checks miss ordered duplicates and mislocate differences · resolved in [EVAL-002](#eval-002)

### Criteria

- **Passed** AC-01–AC-04

### History

| Evaluation | Reviewed | Verdict | Open |
| --- | --- | --- | ---: |
| [EVAL-002](#eval-002) The four findings are resolved | 2026-12-13 on Consistency diff B | approved | — |
| [EVAL-001](#eval-001) Two selectors fail on names that exist, and the checks accept contradictory records | unrecorded on Consistency diff A | blocked | 4 |

## 2. Evaluations

### EVAL-001

**Two selectors fail on names that exist, and the checks accept contradictory records**

- **Verdict** blocked
- **Reviewed** unrecorded on Consistency diff A
- **Limit** Remote CI, installation and publication are outside scope.

Three blockers and one major finding remain open. Two selectors fail on names that already exist, and the structural checks accept contradictory records.

I reproduced the unstaged working diff in a detached sibling, comparing the binary diff, status, contents and modes. The file inventory hashes matched. The records of the other specs were unchanged.

Vocabulary: updated on 2026-12-14 by `specs/2026-12/14-one-word-per-record`. Commands, files and tests carry their current names. Decisions, results, dates and line numbers are as first written.

#### Findings

##### REV-001

**Existing short slugs fail before lookup**

- **Severity** blocker

At `internal/spec/spec.go:167-175`, new-name validation runs before checking established identities. With `specs/2024-01/01-short/research.md`, `research show short` worked and `spec new 2024-01/01-short --dry-run` selected the correct path. `spec new short --dry-run` exited 64. Resolve existing identities before applying fresh-slug rules. Test both directions, ambiguity and explicit dates.

##### REV-002

**A numeric slug shadows a new ADR ID**

- **Severity** blocker

At `internal/portal/decision.go:31-36`, a four-digit selector matches both IDs and slugs. In a catalog whose ADR 0001 has the slug `0002`, `adr show 0002` read 0001. Creating the next decision printed `0002`, but both show and check then rejected that ID as ambiguous. Reserve four-digit queries for exact IDs and cover the case without renaming decisions.

##### REV-003

**Repeated final sections pass validation**

- **Severity** blocker

At `internal/markdown/markdown.go:125-126`, validation stops at the first heading after the expected count. Appending a second `## 4. Consequências` to a completed decision or a second `## 8. Questões em aberto` to completed research gave exit 0. Reject repeated numbered sections at their source lines while allowing unnumbered appendices and fenced examples.

##### REV-004

**ADR metadata checks miss ordered duplicates and mislocate differences**

- **Severity** major

At `internal/portal/decision.go:47,67-84`, adding `1. **Status:** Accepted` to a Proposed decision passed, as did a conflicting ordered date. Changing the actual status on line 3 or date on line 4 failed but both diagnostics pointed at line 1. Check all top-level list markers for duplicate fields and retain source lines for mismatches. Keep fenced examples excluded.

#### Criteria

- **Failed** AC-01 ([REV-001](#rev-001)): `TestRecordsJoinTheSpecAcrossDays` and `TestSharedSlugNeedsTheFullID` cover current names. REV-001 breaks reuse of an existing short slug.
- **Failed** AC-02 ([REV-002](#rev-002)): `TestArtifactRoundTrip` passed on fresh catalogs. REV-002 makes a newly returned ID unusable in a catalog that holds a numeric slug.
- **Failed** AC-03 ([REV-003](#rev-003), [REV-004](#rev-004)): `TestResearchSources` and `TestDecisionCatalogCheck` passed. Every repository decision passed. REV-003 and REV-004 expose missed contradictions and incorrect source lines.
- **Passed** AC-04: `TestArtifactGrammar` and `TestShippedSkillOperations` passed. Updating an adopted pt-BR project changed six managed files and the manifest, then nothing. Hashes of team content, research and its existing ADR remained identical.

#### Checks

**Requirements and correctness.** The command matrix is complete. The cases below expose gaps in identity reuse, ID selection and structural checks.

**Architecture and security.** The CLI owns presentation, the domains select records and the Markdown package shares source locations. Writes retain confinement and locking. Read and preview tests preserve existing files.

**Test quality.** Isolated `make ci-fast` passed with 88.9% coverage and zero lint issues. Seven named CLI tests below passed through the non-empty runner. Additional cases used disposable projects.

**Documentation and operation.** Both desktop captures show twenty commands. I inspected the reported local `make ci-full`, `make fuzz` and the ADR and Mermaid browser checks.

**Recommended next steps.** Add regression controls, repair the selectors and diagnostics, and repeat the local checks before an append-only re-evaluation.

### EVAL-002

**The four findings are resolved**

- **Verdict** approved
- **Reviewed** 2026-12-13 on Consistency diff B
- **Limit** Remote CI, installation and publication remain outside scope.

#### Findings

- **Resolved** [REV-001](#rev-001): Existing names resolved before fresh-name validation. Unused short names still failed. [EV-006](execution.md#ev-006)
- **Resolved** [REV-002](#rev-002): `TestDecisionIDPrecedence` and a catalog with a numeric slug confirmed `0002` selects no file before creation and only ADR 0002 afterward. [EV-007](execution.md#ev-007)
- **Resolved** [REV-003](#rev-003): `TestExtraNumberedSections` and LF and CRLF copies rejected repeated headings before and after appendices. Fenced examples passed. [EV-007](execution.md#ev-007)
- **Resolved** [REV-004](#rev-004): `TestDecisionFieldDiagnostics` and direct checks located status and date differences on lines 3 and 4 and conflicting ordered entries on line 6. [EV-007](execution.md#ev-007)

#### Criteria

- **Passed** AC-01: `TestExistingSpecNames` and direct checks verified reuse in both directions, explicit date selection and refusal without writes on ambiguity.
- **Passed** AC-02: `TestArtifactRoundTrip` passed for all five resources. The catalog with a numeric slug returned the correct content by ID.
- **Passed** AC-03: `TestResearchSources` and `TestDecisionCatalogCheck` passed. Every repository ADR passed. Contradictions produced line-specific diagnostics.
- **Passed** AC-04: `TestArtifactGrammar` and `TestShippedSkillOperations` passed. Updating the adopted pt-BR project changed six managed files and the manifest, then zero files. Hashes of team content, research and its existing ADR matched.

#### Checks

No open or new findings for local integration. The isolated copy matched the whole working diff. Isolated `make ci-fast` passed at 88.9% coverage. Eleven focused CLI tests passed through the non-empty runner. I repeated the four cases and their controls in 40 CLI calls. The supplied logs show successful local `make ci-full`, `make fuzz`, ADR and Mermaid checks and desktop inspection.
