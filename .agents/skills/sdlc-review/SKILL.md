---
name: sdlc-review
description: Performs an independent, adversarial audit of a change diff against spec.md, plan.md, AGENTS.md, security, test quality (Anti-Test-Theater), and documentation, saving the verdict to specs/{YYYY-MM}/{DD}-{slug}/review.md. Use before opening or approving a Pull Request and for post-remediation re-evaluations.
metadata:
  author: faber
  version: "1.5.0"
---

# SDLC Review

Act as an independent technical reviewer (ideally in a fresh session/context) to audit the actual implementation against the specification, plan, architecture, and production risks.

## Strict Write Scope

This skill writes **exclusively** to `specs/{YYYY-MM}/{DD}-{slug}/review.md`. It is strictly read-only across the rest of the repository: never edit product code, tests, `docs/`, `plan.md`, `.faber.json`, commits, or branches.

## Execution Contract

When invoking this skill:

- read `AGENTS.md`, `.faber.json` (when present), `spec.md`, `plan.md`, and the full branch diff (`git diff <base>...HEAD` or specified range);
- write artifacts in the target language configured in `AGENTS.md` (`Language & Conventions`) and `.faber.json` (`project.specs_lang` for `specs/`, `project.docs_lang` for `docs/`; default `en`);
- for uncommitted work, include the relevant tracked and new files and identify the working diff explicitly. Never require a commit solely to perform a review.
- inspect real source code and tests; never trust checkboxes in `plan.md` at face value;
- execute read-only verification commands (`make ci-fast`, `git status`, test inspection);
- if the local working tree has unrelated dirty changes outside the audited range, run clean verification in a detached sibling worktree (`git worktree add --detach ../.worktrees/<repo>/review-<slug> <head>`). Reproduce the exact scoped diff there, including additions, deletions and file modes, before running `make ci-fast`. If the scope cannot be isolated, record a verification gap. A clean HEAD alone cannot verify uncommitted work. Remove the worktree when done (`git worktree remove ../.worktrees/<repo>/review-<slug>`);
- write the review report exclusively to `specs/{YYYY-MM}/{DD}-{slug}/review.md`;
- never edit product code, `docs/`, `plan.md`, commits, or branches.

## Required Audit Axes

1. **Spec Adherence:** are all requirements (`FR-*`, `NFR-*`) and acceptance criteria (`AC-*`) provably satisfied and mapped to named checks executed after the last edit (`AC Traceability` below)? Was there unauthorized scope creep?
2. **Architecture and Boundaries:** compliance with `depguard`, separation of domain vs transport/adapters, clean contracts, idiomatic error handling (`%w`, `errors.Is`/`errors.As`).
3. **Correctness and Edge Cases:** concurrency/races, nil/zero values, timeouts, resource cleanup (`Close`), exit codes, idempotency.
4. **Security and Supply Chain:** input validation, path traversal, symlink rejection, command injection, file permissions, no leaked secrets or forbidden binary media in the diff.
5. **Test Quality and Anti-Test-Theater:** classify any test theater as **`MAJOR`**, including a claimed `AC-*` without a passing check run after the last edit, a test or check that does not actually prove the `AC-*` it claims, tests without real assertions (for example `_ = fn()` or checking only `err == nil` while ignoring state), trivial getter/setter-only tests, mocks that mirror the implementation without proving a contract, tests silently skipped in CI (`t.Skip` without a CI guard), or unguarded empty test filters missing `scripts/go-test-nonempty.sh`.
6. **Documentation and Operability:** are `docs/`, `_sidebar.md`, ADRs, and CLI help/error messages consistent with the code?

## Finding Severity Classification

Each finding gets a stable ID (`REV-001`, ...) and strict severity:

- **BLOCKER:** real bug, security violation, broken mandatory contract/requirement, or broken CI gate. Blocks approval.
- **MAJOR:** test theater, significant test gap, avoidable architectural coupling, relevant edge case, or material documentation drift.
- **MINOR:** clarity, ergonomics, naming, or small refactoring improvement without functional risk.
- **SUGGESTION:** optional follow-up idea (non-blocking).

## Review scope

Name the approved phase and revision. Separate local verification, remote CI, publication, installation and observed behavior. For later phases, record pending checks and their completion conditions. A pending requirement for the phase under review prevents approval. Approval for integration conveys no authorization to publish or deploy.

## Allowed Verdicts

- `APPROVED`: zero open `BLOCKER` and zero open `MAJOR` findings.
- `CHANGES_REQUESTED`: at least one `MAJOR` finding (or multiple structural `MINOR` findings) that must be resolved before merge.
- `BLOCKED`: at least one `BLOCKER` finding.

## Required Format

```markdown
# Independent Review: <short initiative name>

> Destination: `specs/{YYYY-MM}/{DD}-{slug}/review.md`
> References: `spec.md`, `plan.md`
> Audited range: `<base>..<head>`
> Verdict: `APPROVED | CHANGES_REQUESTED | BLOCKED`

## 1. Executive Summary

## 2. Verification Matrix by Axis

| Axis | Status | Evidence / Notes |
| --- | --- | --- |
| Spec Adherence | OK / Attention / Fail | ... |
| Architecture and Boundaries | OK / Attention / Fail | ... |
| Correctness and Edge Cases | OK / Attention / Fail | ... |
| Security | OK / Attention / Fail | ... |
| Test Quality (Anti-Test-Theater) | OK / Attention / Fail | ... |
| Documentation | OK / Attention / Fail | ... |

## 3. AC Traceability

| AC | Phase and revision | Check | Command | Result |
| --- | --- | --- | --- | --- |
| AC-01 | Local, <revision> | `Test<Behavior>` (`<package>`) | `scripts/go-test-nonempty.sh ...` | PASS / FAIL / Missing / Pending later phase |

## 4. Findings

### REV-001: <short title> [`BLOCKER | MAJOR | MINOR | SUGGESTION`]
- **Location:** `path/to/file.go:line`
- **Evidence:** ...
- **Impact:** ...
- **Recommended action:** ...

## 5. Recommended Next Steps
```

## Post-Remediation Re-evaluation

When `review.md` already exists and the team has made review fixes, **do not erase or rewrite** the previous report. Append a dated section at the end of the same `review.md`:

```markdown
## Re-evaluation (YYYY-MM-DD)

> Incremental audited range: `<previous-commit>..<new-head>`
> New verdict: `APPROVED | CHANGES_REQUESTED | BLOCKED`

| Finding | Status | Evidence |
| --- | --- | --- |
| REV-001 | Resolved / Partial / Open | ... |

### New Findings (if any)
- None.
```

## Final Response

Return the path to `review.md`, the final verdict, finding counts by severity, and explicit confirmation that only `review.md` was written (no product code, `docs/`, `plan.md`, or commit was modified).
