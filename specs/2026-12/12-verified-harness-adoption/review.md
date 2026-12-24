<!-- faber:review v8 en -->

# Review — verified harness adoption

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**Faber respects every Git exception that was tested**

- **Verdict** approved · [EVAL-003](#eval-003)
- **Reviewed** 2026-12-12 on Working diff C
- **Limit** This approval covers local integration only. It makes no claim about remote CI, installation or publication.

### Findings

- [x] [REV-001](#rev-001) (blocker): Cleanup can select a different checkout · resolved in [EVAL-002](#eval-002)
- [x] [REV-002](#rev-002) (blocker): Executable repair changes permissions outside the root · resolved in [EVAL-002](#eval-002)
- [x] [REV-003](#rev-003) (blocker): Automatic ignore edits can override a matching Git negation · resolved in [EVAL-003](#eval-003)
- [x] [REV-004](#rev-004) (blocker): Draft creation bypasses the project lock · resolved in [EVAL-002](#eval-002)
- [x] [REV-005](#rev-005) (major): The visibility check disables repository exclusions · resolved in [EVAL-002](#eval-002)
- [x] [REV-006](#rev-006) (major): The root version flag bypasses JSON · resolved in [EVAL-002](#eval-002)
- [x] [REV-007](#rev-007) (major): Invalid draft arguments depend on adoption state · resolved in [EVAL-002](#eval-002)
- [x] [REV-008](#rev-008) (minor): Preflight reports an empty remediation hint · resolved in [EVAL-002](#eval-002)

### Criteria

- **Passed** AC-01–AC-06

### History

| Evaluation | Reviewed | Verdict | Open |
| --- | --- | --- | ---: |
| [EVAL-003](#eval-003) Faber respects every Git exception that was tested | 2026-12-12 on Working diff C | approved | — |
| [EVAL-002](#eval-002) Seven findings are resolved, and Faber can still override one kind of Git exception | 2026-12-12 on Working diff B | blocked | 1 |
| [EVAL-001](#eval-001) A project selector can remove temporary files in the wrong checkout | unrecorded on Working diff A | blocked | 8 |

## 2. Evaluations

### EVAL-001

**A project selector can remove temporary files in the wrong checkout**

- **Verdict** blocked
- **Reviewed** unrecorded on Working diff A
- **Limit** This review covers local behavior only. Remote CI, installation, publication and deployed behavior are outside its scope.

Four blockers, three major findings and one minor finding remain open. A project selector can remove temporary files in the wrong checkout. Other probes exposed changes outside the selected directory, an overridden Git rule and a writer that bypasses the project lock.

I reproduced the unstaged working diff in a detached sibling worktree at the same HEAD. I compared status, patch bytes, paths, modes and content digests before and after verification. All matched. I inspected the ignored build and test outputs, removed the disposable worktree and confirmed the original scope again before writing this report.

Vocabulary: updated on 2026-12-14 by `specs/2026-12/14-one-word-per-record`. Commands, files and tests carry their current names. Decisions, results, dates and line numbers are as first written.

#### Findings

##### REV-001

**Cleanup can select a different checkout**

- **Severity** blocker
- **Where** `internal/safefs/safefs.go:22`, `internal/cli/operations.go:132`

**Evidence.** I adopted two sibling directories, `base` and `other`, and linked `base/link` to `other/nested`. The OS resolved `base/link/..` to `other`. `faber -C base/link/.. work clean` removed `base/.work/tmp` and left the selected project's file untouched. A missing component followed by `..` also silently selected the parent.

**Impact.** Lexical cleaning before filesystem resolution violates NFR-03. An explicit selector can erase the wrong project's files.

- **Fix** Resolve or reject ambiguous and missing components before cleaning the path. Route `docs check` through the same resolution. Test both cases with distinct sentinel files.

##### REV-002

**Executable repair changes permissions outside the root**

- **Severity** blocker
- **Where** `internal/updater/updater.go:163-171,225-229`

**Evidence.** I hard-linked the managed preview script to a sibling file outside the project and set mode `0600`. Update returned success and changed the sibling to `0755`. The in-place chmod acts on the shared inode.

**Impact.** The updater can grant read and execute permissions outside its managed paths, contrary to NFR-01.

- **Fix** Publish the repaired file through the guarded atomic replacement path or refuse ambiguous ownership before applying any writes. Assert that the external file retains its bytes and mode.

##### REV-003

**Automatic ignore edits can override a matching Git negation**

- **Severity** blocker
- **Where** `internal/workspace/workspace.go:107-136`, `internal/workspace/git.go:120-124`

**Evidence.** In a Git project with an empty `.work/` and a single `!/.w[!X]rk/` rule, `git check-ignore --verbose --non-matching --no-index -- .work` reported the negation. The preview allowed adoption. Init appended `/.work/` and reported success. Go's `path.Match` treats this bracket expression differently from Git.

**Impact.** The automatic append reverses team policy despite FR-03 and ADR 0004.

- **Fix** Refuse uncertain syntax or check the actual matching Git rule before authorizing an append. Cover preview and apply, unchanged policy bytes and absence of other writes.

##### REV-004

**Draft creation bypasses the project lock**

- **Severity** blocker
- **Where** `internal/cli/operations.go:46-56,118-128`, `internal/spec/spec.go:36`

**Evidence.** With an adopted directory under an exclusive `flock`, `spec new my-good-slug` returned 0 and created the draft. Exclusive file creation protects one filename. It leaves concurrent project changes unsynchronized. The portal also reads the project language before acquiring its writer lock.

**Impact.** NFR-01 requires serialized Faber writers. A change to the recorded language can overlap template selection.

- **Fix** Acquire the shared writer lock before reading project settings and retain it through creation. Keep previews read-only. Test both operations under a held directory lock.

##### REV-005

**The visibility check disables repository exclusions**

- **Severity** major
- **Where** `internal/workspace/git.go:47-50,112-119`

**Evidence.** I set the checkout's local `core.excludesFile` to a file containing `.faber.json` and `.agents/`. Both init and check passed. `git status --ignored --porcelain` listed both as ignored. The helper overrides the configured path with the null device.

**Impact.** A user can follow the adoption guide and omit the manifest and skills from their next commit. The shared visibility claim in `docs/reference/checks.md` is false for this checkout.

- **Fix** Distinguish proving a shared workspace rule from checking the effective visibility of each untracked shared file. Include a real repository-level excludes file in the tests.

##### REV-006

**The root version flag bypasses JSON**

- **Severity** major
- **Where** `internal/cli/cli.go:186-192`

**Evidence.** `--version --json` exited 0 with one line of plain text. The version subcommand returned valid metadata JSON.

**Impact.** Automation requesting JSON can receive plain text with a successful exit.

- **Fix** Send the root version flag through the same formatter or reject this combination with a machine-readable usage error. Test both flag orders.

##### REV-007

**Invalid draft arguments depend on adoption state**

- **Severity** major
- **Where** `internal/cli/operations.go:45-56`

**Evidence.** In an existing directory without a manifest, both `spec new x --json` and `spec new my-super-word --date invalid --json` returned operational exit 1 for the missing manifest. Those arguments are invalid independently of the directory.

**Impact.** The same malformed request changes exit class based on checkout state, violating AC-04.

- **Fix** Validate slug and date before project I/O. Assert exit 64 and one JSON error on both adopted and unadopted projects.

##### REV-008

**Preflight reports an empty remediation hint**

- **Severity** minor
- **Where** `internal/updater/run.go:95,154-158`, `internal/audit/checker.go:120-123`

**Evidence.** A root `coverage.out` produced a blocker ending in `coverage.out — `. Raw record findings have no default hint until audit finalization.

**Impact.** The person or script that hits the blocker receives incomplete recovery guidance.

- **Fix** Resolve the audit hint before formatting the blocker, or omit the separator when there is no hint.

#### Criteria

- **Passed** AC-01: `TestInstallerWalkthrough` and `TestIndependentAdoption` passed. In a fresh Git directory, `init --dry-run --json` planned without writing, `init` passed six checks and a repeated `init --json` changed nothing.
- **Failed** AC-02 ([REV-002](#rev-002)): `TestInterruptedBatch`, `TestManifestWriteGuards` and `TestOperationReports` passed, as did release ordering and a safe update in `make test-upgrade`. Invalid metadata, downgrade and ordinary conflicts were refused. A hard-linked executable fails in REV-002.
- **Failed** AC-03 ([REV-001](#rev-001), [REV-005](#rev-005)): `TestWorkClean`, `TestGitMaterial` and `TestConcurrentPolicyEdit` passed. The ownership probes in REV-001 through REV-005 failed.
- **Failed** AC-04 ([REV-001](#rev-001), [REV-006](#rev-006), [REV-007](#rev-007)): `TestMachineErrors` and `TestUnifiedProjectSelection` passed. Root version output and invalid draft input before adoption fail in REV-001, REV-006 and REV-007.
- **Passed** AC-05: `TestSpecFlow`, `TestPortalRecovery` and `TestExistingSite` passed. `docs init`, `docs check`, `spec new test-my-draft --compact` and `requirements show` on the returned ID confirmed composition, language, preservation and recovery, with Portuguese headings for pt-BR and English headings for Spanish.
- **Passed** AC-06: `TestInstallerWalkthrough` ran the published command in a blank directory. Adoption repeated with no change.

#### Checks

**Requirements.** FR-01 and FR-05 worked in the tested flows. FR-02 through FR-04, FR-06, NFR-01 and NFR-03 have open findings. NFR-02 passed the independent adoption and Git checks.

**Architecture and boundaries.** The shared updater calls the audit on the confined root. Workspace policy is separate from Cobra. Depguard passed.

**Correctness and edge cases.** Interrupted adoption, repeat adoption, conflict refusal and portal repair passed. Physical root resolution and writer serialization failed.

**Security.** REV-001 and REV-002 changed data or permissions outside the intended target. REV-003 and REV-005 concern Git ownership and visibility.

**Test quality.** Independent `make ci-fast` passed with 86.2% coverage, zero lint findings and six repository checks. `make test-upgrade` and `git diff --check HEAD` passed. The tests compare real files after conflicts and interruptions. The existing symlink, Git and lock tests miss the counterexamples below.

**Documentation and operation.** Sidebar, links, managed-file references and the skill sync passed. The implementation logs show successful `make ci-full` and `make fuzz` runs. The Git visibility and JSON claims exceed the tested behavior.

**Recommended next steps.** Fix the ownership and serialization issues first. Add a regression test for each failing probe and repeat the local gates. Re-evaluate the changed working diff before closing the plan.

### EVAL-002

**Seven findings are resolved, and Faber can still override one kind of Git exception**

- **Verdict** blocked
- **Reviewed** 2026-12-12 on Working diff B

#### Findings

- **Resolved** [REV-001](#rev-001): `TestPhysicalProjectSelection` and two isolated projects confirmed that cleanup follows the physical target. A missing component failed before removal. The same selector worked for `docs check`.
- **Resolved** [REV-002](#rev-002): `TestUpdateRestoresExecutableBitAndRejectsAncestorSymlinkTwoPhase` and a direct update restored the managed script to `0755`. The sibling link stayed at `0600` with unchanged bytes.
- **Partial** [REV-003](#rev-003): `TestAdoptionGitPolicy` and my bracket-class probe now refuse preview and application with unchanged policy bytes. A directory-only negation can still be overridden before `.work/` exists, as detailed below.
- **Resolved** [REV-004](#rev-004): `TestWriterLock` and an independent directory lock blocked all five writers. Each preview still succeeded.
- **Resolved** [REV-005](#rev-005): `TestGitExclusions` and a real local `core.excludesFile` hiding the manifest and skills stopped adoption with an empty applied list.
- **Resolved** [REV-006](#rev-006): `TestVersionFormats` and the built CLI returned identical JSON for both flag orders, `-v` and the version subcommand.
- **Resolved** [REV-007](#rev-007): `TestUsageWithoutAdoption` and direct probes returned 64 with a single usage error for malformed slugs and dates in both project states.
- **Resolved** [REV-008](#rev-008): `TestTargetedHints` and the real coverage blocker included complete guidance for `.work/tmp/`.

#### Criteria

- **Passed** AC-01: The fresh-directory flow and the repeat passed again.
- **Passed** AC-02: The hard-linked executable case in REV-002 now leaves the outside file untouched.
- **Failed** AC-03 ([REV-003](#rev-003)): REV-003 still allows an append over a directory-only negation while `.work/` is missing.
- **Passed** AC-04: Physical project selection, version output and usage errors behave the same across operations.
- **Passed** AC-05: Draft and portal settings are read under the writer lock. The earlier controls passed.
- **Passed** AC-06: `TestInstallerWalkthrough` passed.

#### Checks

Seven findings are resolved. REV-003 is only partly fixed and remains a blocker for FR-03 and AC-03.

I recreated the working diff, including the first evaluation, on a detached sibling and verified status, patch, modes and content before and after testing. Only expected ignored build and test outputs appeared. I removed that worktree and rechecked the original scope.

Independent `make ci-fast` passed with 86.7% coverage, zero lint issues and six repository checks. `make test-upgrade` and `git diff --check HEAD` passed. I reran all eight original probes. The implementation logs also record a successful `make ci-full`, passing fuzz targets, one writer among 12 simultaneous init processes, a repeat with unchanged files and an HTTP 200 from the local portal.

In `internal/workspace/git.go:129-153`, the Git query treats the unmatched result of a missing directory as permission to append. In an empty checkout with `git config core.ignorecase true` and a root `.gitignore` containing `!/.WORK/`, the preview allowed adoption and init appended `/.work/`. When I created an empty `.work/` first, Git reported the original negative rule and Faber refused the same operation. I reproduced the discrepancy with `!/.work/` in a configured excludes file and in `.git/info/exclude`, and with `!/subdir/.work/` in a monorepo parent. `TestGitExclusions` creates the directory before checking.

Refuse an ambiguous append when the target directory is missing. Exercise both initial states, preserve the policy and the index, and verify that the rejected preview and application leave no files behind.

### EVAL-003

**Faber respects every Git exception that was tested**

- **Verdict** approved
- **Reviewed** 2026-12-12 on Working diff C
- **Limit** This approval covers local integration only. It makes no claim about remote CI, installation or publication.

#### Findings

- **Resolved** [REV-003](#rev-003): Before adding a rule, the planner now checks inherited exceptions independently of whether `.work/` exists. The original bracket expression and each directory-only exception from the second evaluation blocked preview and application. The existing case-insensitive positive rule stayed byte-for-byte intact.

#### Criteria

- **Passed** AC-01: The fresh-directory flow, the repeat and the preview passed on this revision.
- **Passed** AC-02: The regression suite for conflicts, baselines and downgrade passed with no regression in the reviewed changes.
- **Passed** AC-03: I ran the built CLI against 14 Git policy cases with `.work/` present and absent. All 28 combinations passed. The cases covered case folding, bracket expressions, parent and recursive patterns, local Git exclusions, absolute and relative configured excludes files, XDG defaults, oversized inherited files, unrelated exceptions and rule order. Each preview and refused application preserved the directory inventory, file bytes, modes, inodes and modification times, including the absence of a Git index. Allowed applications passed six checks and a repeated adoption made no changes.
- **Passed** AC-04: The selection, version and usage-error tests passed on this revision.
- **Passed** AC-05: The draft and portal tests passed on this revision.
- **Passed** AC-06: `TestInstallerWalkthrough` matched and passed through the non-empty runner.

#### Checks

No blocker, major or minor finding remains open. I reviewed the Git policy changes in `internal/workspace/`, including the new `excludes.go`, and the updated tests and troubleshooting guidance. I reproduced the working diff in a detached sibling. Status, patch, modes and content matched before and after testing. Only expected ignored build and test outputs appeared. I removed the disposable worktree and checked the original scope again.

Independent `make ci-fast` passed with 86.5% coverage, zero lint issues and six repository checks. `make test-upgrade` and `git diff --check HEAD` passed. I reran `TestInheritGitExceptions`, `TestUnrelatedInheritedExclusions`, `TestPreserveCaseInsensitivePolicy` and `TestInstallerWalkthrough` through `scripts/go-test-nonempty.sh`. Each matched and passed. The implementation logs showed a successful `make ci-full` and passing fuzz targets.
