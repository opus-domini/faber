<!-- faber:review v2 -->
# Independent review — teach engineering workflow

> Record · en · `specs/2026-12/13-teach-engineering-workflow/review.md`
> Requirements: `specs/2026-12/13-teach-engineering-workflow/requirements.md`

<!-- faber:index -->
**Last complete** · [EVAL-001](#eval-001) · **Pending** · —

| Evaluation | Date | Phase | Revision | Verdict | Open |
| --- | --- | --- | --- | --- | ---: |
| [EVAL-001](#eval-001) | Unrecorded | local | Guide diff A | APPROVED | 0 |
<!-- /faber:index -->

## EVAL-001

> Date: Unrecorded
> Phase: local
> Revision: Guide diff A
> Verdict: APPROVED
> Vocabulary: updated on 2026-12-14 by `specs/2026-12/14-one-word-per-record`. Commands, files and tests carry their current names. Decisions, results, dates and line numbers are as first written.

### 1. Executive Summary

The exercise leaves a reproducible local result and shows exactly where a service still needs evidence. The illustrated service review starts separately. A reader can follow the exercise by hand or give the next agent a read-only task.

I reviewed the working diff, including `internal/cli/guide_test.go`, the requirements and the plan. I reproduced it in the detached sibling `../.worktrees/faber/docs-teach-13-review`, compared content and modes, and verified the original status, patch and file hashes again before opening this report.

### 2. Verification by Axis

- **Requirements.** The harness and sessions guides cover capability discovery, explicit skill selection, human decisions and restricted access (FR-01). The two criteria flow into separate validations, a failing counterexample and an illustrated review (FR-02). The checks reference and lifecycle distinguish repository integrity, record structure, local behavior, CI and operation (FR-03).
- **Boundaries.** The changes affect documentation, optional portal templates and validation. The Go test reads examples as data. No command, manifest, import boundary or installed skill changed.
- **Correctness.** The dry run left the plan digest intact. Applying the batch changed only the two selected boxes and appended one note. Reusing the old digest failed. In a separate project, editing the managed guide failed the manifest check and produced an update conflict. Restoring it returned six passes.
- **Security and ownership.** The new test never executes guide text. I inspected the shell exercise before running it in a disposable project. The diff adds no dependency, secret or binary. The instructions separate permission to work locally from authority to commit or publish.
- **Test quality.** The three focused filters in `make docs-check` each reported a matching pass. The workflow test checks diagnostics, open items, preservation of the first review, a pending assessment and the final verdict. The shell comparison was exercised separately.
- **Documentation and operation.** Adoption remains one command. The portal's shared files matched the generated English and Brazilian Portuguese copies. Both skip controls received the first Tab and moved focus to the article on Enter. Navigation to the ADR catalog updated the current page in both locales (NFR-01).

### 3. AC Traceability

- AC-01: PASS — `TestDocumentedWorkflow` and a separate CLI run with the published Markdown recognized both records. A duplicate criterion and an unknown validation reference each exited 1 with the expected diagnostic. All six `faber check` rules still passed in each case.

- AC-02: PASS — `sh expiry-check.sh` passed three cases, failed at 43200 with `-le` and passed after restoration. After `plan record`, `status` and `plan show` left TASK02, VAL02, CLOSE01 and both final checks open. Checkout and API still need a decision and a stale-row test at all three instants. The implementer's separate cold-reader observation corroborates this reading. I verified the records and permission boundaries, without claiming a second blind trial or a service result.

- AC-03: PASS — `make test-adr test-mermaid` passed against the isolated site. At 1366 × 768 the decision, Accept/Reject/Reject sequence and first link fit the viewport. I also followed the forward link and opened the full plan using only Tab and Enter. The visible example included the second validation.

- AC-04: PASS — `make ci-full` passed locally with 88.9% coverage. This included reference and asset checks, the illustrated BLOCKED to PENDING to APPROVED sequence, upgrade controls and the vulnerability scan. `faber docs check` found zero issues. `version --json`, the record checks and the CLI source agreed with the documented commands and ownership limits.

### 4. Findings

No findings. All four criteria have local evidence.

### 5. Recommended Next Steps

Finish the plan and inspect the authorized local commit series against this scope. Remote CI, publication, installation and observation of a running service remain outside this review.
