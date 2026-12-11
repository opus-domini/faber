# Independent Review of verifiable engineering standards

> References — [specification](spec.md), [implementation plan](plan.md)
> Audited range — `e599c4d` to the uncommitted working diff on `feat/verifiable-engineering-standards`, including new files.
> Initial verdict — CHANGES_REQUESTED
> Final local verdict — APPROVED after re-evaluation below.

## 1. Executive Summary

Three independent reviewers challenged the upgrade model, the generated build and agent workflow, and the public learning paths. The reviewers inspected the code. The implementation owner ran the commands and browser checks summarized below. The strongest counterexample was an upgrade that advanced some hashes while keeping a previous release number. The corrected implementation stops that batch during preflight. The evidence applies to the local source, including changes outside the base commit.

## 2. Verification Matrix by Axis

| Axis | Final status | Evidence |
|---|---|---|
| Spec adherence | OK | FR-01 through FR-05 and the local acceptance criteria below. No new bulk command or consumer writes. |
| Architecture and boundaries | OK | Lint including depguard, packages confined to their existing roles, Go module utilities for version precedence and import paths. |
| Correctness and edge cases | OK | Future schema with unknown fields, invalid capability tokens, prereleases, skipped tests, conflicting edits and repeat updates. |
| Security and supply chain | OK | Version guards, exact release source pins, confined writes and a successful `make vuln` on Go 1.27.5. ShellCheck and actionlint passed. |
| Test quality | OK | Positive and negative cases exercise generated Make recipes. Three full builds include one web project. All five fuzz targets passed at 15 seconds each. |
| Documentation | OK | Docs contracts, tutorial execution, desktop and mobile checks, a public decision record and migration instructions. |

## 3. AC Traceability

All rows apply to the local working diff over `e599c4d`. For named tests below the exact command pattern is `scripts/go-test-nonempty.sh NAME -count=1 -run '^NAME$' ./internal/PACKAGE`. Local logs live under the ignored `.work/tmp/logs/standards/` directory. They are disposable.

| AC | Phase | Checks and package | Command or observation | Result |
|---|---|---|---|---|
| AC-01 | Local | `TestVersionPrecedence` in manifest, `TestManifestWriteGuards` and `TestReinitPreservesCapabilityExclusions` in updater | Named tests, `GOMAXPROCS=4 make fuzz`, `make test-upgrade` | PASS. No writes on refusals. A modified checkout at a release tag installed as `dev` into a temporary directory. |
| AC-02 | Local | `TestUpgradeAssessment` in cli and `TestCheckManifestValidationDriftSymlinksAndOutdated` in audit | Named tests and `bin/faber update . --dry-run --json` | PASS. Included inactive rules, preserved retired content, an empty target and a combined test filter. The self-preview converged with 13 unchanged files. |
| AC-03 | Local | `TestGoldenDocsGate` in scaffold | Named test and `make docs-check` | PASS. Valid, renamed, skipped and failing cases produced their intended outcomes. |
| AC-04 | Local | `TestProjectConfigValidationErrors` and `TestStarterToolchain` in spec, Go profile matrix, complete starter builds | Named tests, `make ci-fast`, `make test-generated` | PASS. Generated `domain`, `cobra` and `time` passed. The web case exercised Vitest and produced embedded assets. |
| AC-05 | Local | `TestSkillsCanonicalSync` in contract, review of plan, implementation and review instructions | Named test and manual comparison of the three skills with repository policy | PASS for the instruction contract. No claim of runtime enforcement or testing all agent hosts. |
| AC-06 | Local | Docs links and references, new service, minimal module, failure lab, search and navigation | `make docs-check`, tutorial commands with preinstalled tools, `make run` and `GET /healthz`, `make docs-serve` with a browser at 1440×1000 and 390×844 | PASS. HTTP and SQLite returned OK. Missing page, recovery, mistyped filter and recovery all matched the guide. |
| AC-07 | Local | Historical releases, planned changes, repeated runs and read-only inventory | `make test-upgrade` and the guide’s Bash and jq recipe on explicit paths | PASS. Compared disposable trees and checked Git status plus hashes of the manifest, Makefile and shared files on existing repositories. Separately exercised a failing audit and missing path. |

## 4. Findings

| ID | Initial severity | Location | Evidence and impact | Required correction |
|---|---|---|---|---|
| REV-001 | MAJOR | `internal/updater/updater.go` | A mixed baseline after a conflict permitted an intermediate release to reverse part of an upgrade. | Block the entire write before applying changes and compare full fixture contents. |
| REV-002 | MAJOR | `internal/manifest/version.go` and `install.sh` | Invalid build labels could create unreadable manifests. Modified sources could inherit a tag. | Validate the writer on first adoption and scaffold. Reserve release identity for a clean, exact release tag in the source installer. |
| REV-003 | MAJOR | `internal/updater/init.go` | Reinitialization could add previously excluded implied capabilities. | Preserve existing declarations unless the corresponding option is explicit. |
| REV-004 | MAJOR | `internal/audit/assessment.go` | Upgrade items lacked hints. A direct filter replacement could drop a companion check. | Share finding finalization, retain all named tests and distinguish development previews. |
| REV-005 | MAJOR | `internal/spec/config.go` | Normalized package names could be rejected by Go. Old toolchain pins could produce unusable starters. | Validate import paths and minimum Go versions before generation. |
| REV-006 | MAJOR | `internal/templates/assets/harness/skills/` | A clean HEAD could be mistaken for verification of an uncommitted change. | Require the scoped diff and explicit permission for Git operations. Record actual publication status. |
| REV-007 | MINOR | README and adoption, upgrade and installation guides | Release behavior, prerequisites, shell activation and manifest-only updates needed clarification. | State source scope, explain tool setup before adoption and show the relevant JSON fields. |
| REV-008 | MAJOR | Go toolchain pins | The first integrated vulnerability scan on 1.27.4 reported GO-2026-7038. | Align repository and starter defaults to 1.27.5, then repeat the complete gate. |

## 5. Recommended Next Steps

Keep remote CI, release packaging, publication and independent adoption trials separate. Before a release, include the Make recipe change in the migration notes. For an independent trial, ask a maintainer to preview adoption, explain a checklist item, repair a failing check and evaluate a subsequent upgrade. Record any manual edits that recur before expanding write ownership.

## Re-evaluation (2026-12-11)

> Incremental range — reviewed working changes since the first adversarial pass, still based on `e599c4d`.
> Verdict — APPROVED for local implementation. No unresolved blocker or major finding.

| Findings | Status | Evidence |
|---|---|---|
| REV-001 to REV-004 | Resolved | Architecture re-review and negative tests. The upgrade script compares full directory contents after conflict and refusal for each pinned source. |
| REV-005 and REV-006 | Resolved | Operations re-review, invalid name tests, minimum toolchain cases, generated gates, policy review and synchronized harness. |
| REV-007 | Resolved | Public-reader re-review, working examples and explicit JSON command for the convergence check. |
| REV-008 | Resolved | `make ci-full` passed on Go 1.27.5 with 90.5% coverage and no findings reported by the final scanner. |

The version comparison trusts the binary’s declared version. Earlier executables cannot acquire the new protections retroactively. A preflight stop on conflict does not provide rollback after an I/O interruption. The static Make inspection cannot evaluate arbitrary recipes or prove runtime behavior.
