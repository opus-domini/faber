<!-- faber:execution v8 en -->
# Execution — approve from the terminal

- **Plan** [plan.md](plan.md)
- **Requirements** [requirements.md](requirements.md)

<!-- faber:baseline
     plan.md sha256:cac9ba613574038d5f16836c0827b90b1a91ed0da2cecad3bc772ba02d77553c
     requirements.md sha256:d07c84750a8cbfe9402c48118ed9567f8047322be5ea09986555234baf70445b -->

## 1. Progress

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Decide with one command | 17 of 17 | — |
| M02: Leave one way to approve | 4 of 4 | — |
| M03: Teach the command | 6 of 6 | — |
| FINAL: Final Validation | 2 of 2 | — |

### M01: Decide with one command

- [x] M01.TASK01: In `internal/spec`, name the record that waits or the reason that none does, accept every state of FR-06, keep a decision written by hand and drop the comparisons between dates. · [EV-016](#ev-016)
- [x] M01.TASK02: In `internal/workspace`, return the committed versions of one file, newest first, and the value of `git config user.name`. · [EV-033](#ev-033)
- [x] M01.TASK03: In `internal/spec`, recognise the approved text among those versions and compare two texts line by line, under the declaration, section or header that holds each line. · [EV-016](#ev-016)
- [x] M01.TASK04 (IMP-01): In `internal/cli`, recognise a terminal and add `faber approve` with the screen, the question, `--expect`, `--requirements`, `--by`, `--source`, `--dry-run` and `--json`. · [EV-044](#ev-044)
- [x] M01.VAL01 (AC-01): `TestApproveScopeAndPlan` answers `y` twice in a pseudo-terminal, opens the plan between the answers and ends with `execution new --dry-run`. · [EV-001](#ev-001)
- [x] M01.VAL02 (AC-02): `TestApproveAnswers` runs every row of the outline and checks the file and the exit code. `Ctrl+C` and an answer without a final Enter also write nothing. · [EV-001](#ev-001)
- [x] M01.VAL03 (AC-03): `TestApproveNamesThePerson` changes the Git configuration and the options and reads the question. `TestApproveHelp` reads what the help promises. · [EV-009](#ev-009)
- [x] M01.VAL04 (AC-04): `TestApproveOutsideATerminal` runs each row with a pipe, `/dev/null`, a pseudo-terminal and a redirected output, and then runs the printed command in a shell. · [EV-009](#ev-009)
- [x] M01.VAL05 (AC-05): `TestApproveShowsTheDecision` reads the counts and the open IDs of a scope and of a plan, at a terminal and with `--dry-run` in a pipe. · [EV-009](#ev-009)
- [x] M01.VAL06 (AC-06): `TestApproveShowsChanges` commits an approved record, makes the seven edits of the criterion and reads each line before and after. It also covers spacing alone, a changed scope and a text that Git does not have. `FuzzCompareText` rebuilds both texts from any comparison. · [EV-027](#ev-027)
- [x] M01.VAL07 (AC-07): `TestApproveFromEveryState` starts from each row and reads the earlier approval or decision in the resulting file. · [EV-001](#ev-001)
- [x] M01.VAL08 (AC-08): `TestApproveIgnoresAWrongDate` starts from an approval dated 2030-01-01, for the plan and for the same record. · [EV-001](#ev-001)
- [x] M01.VAL09 (AC-09): `TestApproveIsTheCommand` reads `capabilities` and the messages of `plan new` and `execution new` without an approval. · [EV-001](#ev-001)
- [x] M01.VAL10 (AC-10): `TestApproveRefusals` runs each state at a terminal, in a pipe and with `--dry-run`, and compares every file of the project before and after. · [EV-016](#ev-016)
- [x] M01.VAL11 (AC-11): `TestApproveOnlyTheTextShown` changes the requirements while each question waits, once with `requirements edit` and once on disk. · [EV-044](#ev-044)
- [x] M01.VAL12 (AC-12): Compare `faber check` and the JSON of every record check between the binary of 845afea and the new one, for all specs of this repository. `TestApprovalBlock` reads the fields and their order. · [EV-001](#ev-001)
- [x] M01.CLOSE01: The twelve validations pass on the same revision, `make lint` passes and `git diff --stat` shows no change to the import rules. · [EV-044](#ev-044)

### M02: Leave one way to approve

- [x] M02.TASK01 (IMP-05): Make the shared approval helper of the tests run `faber approve`, and move the tests that inspect the JSON operation itself to the new command. · [EV-010](#ev-010)
- [x] M02.TASK02 (IMP-02): Remove `approve` from `requirements edit`, `plan edit`, their reconciliation, their help and `authoring.operations`, and answer such a request with the new command. · [EV-002](#ev-002)
- [x] M02.VAL01 (AC-09): `TestApproveOperationIsGone` sends the operation to both editors and reads `faber version --json`. The full Go suite passes after each of the two tasks. · [EV-002](#ev-002)
- [x] M02.CLOSE01: Outside the tests, only the refusal still names the removed operation, and the full suite passes with `-race -shuffle=on`. · [EV-010](#ev-010)

### M03: Teach the command

- [x] M03.TASK01 (IMP-03): Update the guides, the references, the lifecycle, the quickstart, troubleshooting and `specs/README.md`, and move the publication sequence to the spec guide first. · [EV-045](#ev-045)
- [x] M03.TASK02 (IMP-04): Update `faber-requirements` and `faber-plan`, their embedded copies and the digests in `.faber.json`. · [EV-011](#ev-011)
- [x] M03.TASK03 (IMP-01): Write ADR 0019, list it in the catalog and link it from ADR 0006 and ADR 0018. · [EV-003](#ev-003)
- [x] M03.VAL01 (AC-09): `TestDocumentedWorkflow` and the skill tests run the approval steps that the guides and the installed skills print. A test fails when a guide or a skill shows an approval in JSON. · [EV-003](#ev-003)
- [x] M03.VAL02 (AC-03): Read every sentence about the person in the help, the guides and the skills, and search for wording that says verified or authenticated. · [EV-003](#ev-003)
- [x] M03.CLOSE01: `make docs-check` and `make self-check` pass. · [EV-045](#ev-045)

### FINAL: Final Validation

- [x] FINAL01: `make ci-fast` and `make test-upgrade` pass on the final revision, with any failure that `main` also has named and compared. · [EV-046](#ev-046)
- [x] FINAL02: A review by someone who did not write the change covers the twelve criteria, and its blocking findings are resolved. · [EV-047](#ev-047)

## 2. Evidence

### EV-001

**Twelve validations pass, and only `faber check --json` replies differ from before**

- **Recorded** 2026-12-22 on working-diff
- **Done** M01.TASK01–TASK04
- **Passed** M01.VAL01–VAL12, M01.CLOSE01

All twelve validations passed on one uncommitted revision based on 845afea, on Linux with Git 2.43.0.
The 201 tests of internal/cli ran in three processes with -race and a random order: 0 failures. They include every test that VAL01 to VAL11 name, and TestApprovalBlock.
FuzzCompareText ran for 26 s and 312098 inputs without a failure.
VAL12: 98 calls over the 16 specs, once with the binary of 845afea and once with the new one. 97 replies are equal byte for byte. Only faber check --json differs, because the older binary carries the earlier skills and specs/README.md. No spec file changed.
golangci-lint reports 0 issues for Linux and for macOS. .golangci.yml has no change.
Limits: the criterion of AC-05 names five items, but a complete plan with two milestones has at least six, so the test counts six. The question is tested in a pseudo-terminal on Linux. For macOS it only compiles here, and docs/internals/releasing.md has the check to do by hand.

### EV-002

**The approve operation is gone; one Git test fails the same way on the base commit**

- **Recorded** 2026-12-22 on working-diff
- **Done** M02.TASK01, M02.TASK02
- **Passed** M02.VAL01, M02.CLOSE01

TestApproveOperationIsGone passed, and the full Go suite passed with -race and a random order, apart from TestGitFailureCarriesItsReason. That test fails in the same way on 845afea with Git 2.43.0, because this version words the reason in another way.
Outside the tests, a search finds the operation only in the refusal of internal/cli/author_approval.go.
After the first task alone one more test failed: the one that wants an installed example for each operation that the editors still offered. It passed once the second task removed the operation and the skills changed with it.

### EV-003

**Docs say Faber records who decided and does not verify them**

- **Recorded** 2026-12-22 on working-diff
- **Done** M03.TASK01–TASK03
- **Passed** M03.VAL01, M03.VAL02, M03.CLOSE01

make docs-check and make self-check passed (6 of 6), and so did TestDocumentedWorkflow, the skill tests and TestDocumentedEdit, which runs the publication sequence of the spec guide.
VAL02: read every sentence about the person in the help, the guides, the references, ADR 0019 and the two skills. Each says that Faber records who decided and does not verify them. A search for verified, authenticated or proven next to a person, an owner or an approval finds nothing else.
docs/workflow/sessions.md was in the plan. It was read and needed no change.

### EV-004

**`make -k ci-fast` passes all but one Git test that also fails on main**

- **Recorded** 2026-12-22 on working-diff
- **Passed** FINAL01

make -k ci-fast ran every target on the final revision. tidy-check, fmt-check, vet, lint, docs-check, web-check (393 tests), build and self-check passed.
test-coverage failed on one test, TestGitFailureCarriesItsReason in internal/workspace, and stopped before its gate. The same test fails with the same message on 845afea, which is main, with Git 2.43.0. The profile of that run gives 93.1% of statements, and the minimum is 75%.
make test-upgrade passed: 6 of 6. It ran as a user other than root, which it requires.

### EV-005

**First review found an edited Scope line hides a changed requirement, among other defects**

- **Recorded** 2026-12-22 on working-diff
- **Reopened** M01.TASK01, M01.TASK03, M01.TASK04, M01.VAL03–VAL06 (REV-001, REV-003, REV-004, REV-006–REV-010)
- **Also reopened** M01.CLOSE01

The first review found that an edited Scope line of a plan hides a change of the requirements (REV-001), that a name in another encoding breaks the record (REV-003) and that a question put off until later is not among the open points (REV-004).
It also found five smaller defects: a leftover Decision under a removed approval, blank lines that go unmentioned, invisible characters, a test that misses the loss of --json and a linked plan that blocks the requirements.

### EV-006

**`scripts/ui-specs.sh` still sent the removed operation, which broke `make test-ui`**

- **Recorded** 2026-12-22 on working-diff
- **Reopened** M02.TASK01 (REV-002): [EV-002](#ev-002) is wrong in one sentence. The search left out scripts/, where start_execution of scripts/ui-specs.sh still sent the removed operation. That broke make test-ui, which nobody had run.
- **Also reopened** M02.CLOSE01

### EV-007

**Skill and guides were wrong or silent on voided approvals, questions put off and blanks**

- **Recorded** 2026-12-22 on working-diff
- **Reopened** M03.TASK01, M03.TASK02 (REV-004, REV-005, REV-007, REV-011): The requirements skill offers an amendment for a voided approval, which the editor refuses. The skills reference still lists approvals among the operations. The guides do not mention questions put off until later or blank lines.
- **Also reopened** M03.CLOSE01

### EV-008

**The findings of the first review change the revision the earlier final check describes**

- **Recorded** 2026-12-22 on working-diff
- **Reopened** FINAL01: The findings of the first review change the revision that [EV-004](#ev-004) describes.

### EV-009

**First review defects are fixed, and each of 26 planted faults fails a test**

- **Recorded** 2026-12-22 on working-diff
- **Repairs** [EV-005](#ev-005)
- **Done** M01.TASK01, M01.TASK03, M01.TASK04 (REV-001, REV-003, REV-004, REV-006–REV-010)
- **Passed** M01.VAL03–VAL06, M01.CLOSE01

The 201 tests of internal/cli and those of every other package passed with -race and a random order, apart from TestGitFailureCarriesItsReason, which [EV-002](#ev-002) explains. make lint passed for Linux and macOS, and .golangci.yml has no diff. FuzzCompareText ran for 21 s without a failure.
New cases: a plan that names another scope, names from the command line and from Git that are not UTF-8, questions put off in the scope and in the plan, amendments without a recorded confirmation, a leftover Decision, invisible characters, the --json of the printed command and linked records.
26 faults planted in the changed lines each made at least one of these tests fail.
REV-001: the screen shows the lines since the scope that plan.md names and says that nothing proves it. If plan.md names the current scope and Git lacks its approved text, the change is called unknown.
REV-007: the reference now says that blank lines and line endings next to other changes are left out.
VAL12 again: 99 calls on 16 specs give the same JSON as 845afea, except faber check, whose digests of the skills differ.

### EV-010

**`scripts/ui-specs.sh` runs `faber approve` and `make test-ui` passes 49 checks**

- **Recorded** 2026-12-22 on working-diff
- **Repairs** [EV-006](#ev-006)
- **Done** M02.TASK01 (REV-002)
- **Passed** M02.CLOSE01

start_execution of scripts/ui-specs.sh now runs faber approve. make test-ui passed: 49 checks in a browser, with agent-browser 0.45.1 and the Chromium of this machine.
A search of every tracked and new file outside specs/, scripts/ and .github/ included, finds the operation only in the refusal of internal/cli/author_approval.go and in tests. The full Go suite passed with -race and a random order, apart from the test that [EV-002](#ev-002) names.

### EV-011

**Skill, guide and references now say what the command does**

- **Recorded** 2026-12-22 on working-diff
- **Repairs** [EV-007](#ev-007)
- **Done** M03.TASK01, M03.TASK02 (REV-004, REV-005, REV-007, REV-011)
- **Passed** M03.CLOSE01

The requirements skill says that an amendment needs a current approval, and what to do when an edit voided it. The embedded copy and .faber.json follow.
The guide, the command reference and the skills reference say what the command does now. make docs-check and make self-check passed (6 of 6).

### EV-012

**With the review repairs, only the known Git test fails and `make test-ui` passes 49 checks**

- **Recorded** 2026-12-22 on working-diff
- **Repairs** [EV-008](#ev-008)
- **Passed** FINAL01

make -k ci-fast ran every target on the revision with the repairs. All passed except test-coverage, which stopped on TestGitFailureCarriesItsReason as in [EV-004](#ev-004). The profile of that run gives 93.1% of statements, and the minimum is 75%.
make test-upgrade passed as a user other than root, and make test-ui passed with 49 checks.

### EV-013

**Six minor findings of the approving review are to be repaired now**

- **Recorded** 2026-12-22 on working-diff
- **Reopened** M01.TASK01–TASK04, M01.VAL06, M01.VAL10, M01.VAL11 (REV-012–REV-017): EVAL-002 approved the change and left six minor findings open. All six are repaired here instead of being left for later.
- **Also reopened** M01.CLOSE01

### EV-014

**Repairs of the minor findings change what the reference and troubleshooting must say**

- **Recorded** 2026-12-22 on working-diff
- **Reopened** M03.TASK01 (REV-012, REV-015, REV-016): The repairs of the six minor findings change what the command reference and the troubleshooting page have to say.
- **Also reopened** M03.CLOSE01

### EV-015

**The repairs of six minor findings change the revision the final check describes**

- **Recorded** 2026-12-22 on working-diff
- **Reopened** FINAL01: The repairs of the six minor findings change the revision that [EV-012](#ev-012) describes.

### EV-016

**Six minor findings are repaired, and each of 25 planted faults fails a test**

- **Recorded** 2026-12-22 on working-diff
- **Repairs** [EV-013](#ev-013)
- **Done** M01.TASK01–TASK04 (REV-012–REV-017)
- **Passed** M01.VAL06, M01.VAL10, M01.VAL11, M01.CLOSE01

The 201 tests of internal/cli and those of every other package passed with -race and a random order, apart from TestGitFailureCarriesItsReason, which [EV-002](#ev-002) explains. make lint passed for Linux and macOS. .golangci.yml has no diff. FuzzCompareText ran for 21 s without a failure.
REV-012: spaces and tabs at the end of a changed line appear as codes.
REV-013: a second Decision line in the header stops the decision, and a Decision line in a plan counts as a change.
REV-014: only a plan that is unchanged is called approved for an earlier scope, and a person is named only when the approved text was found.
REV-015: a shallow clone that lacks older versions is reported with git fetch --unshallow, and leftover Reviewed or Scope lines count as traces of an approval.
REV-016: cited research that changes while the question waits stops the decision.
REV-017: requirements that are missing under a plan have to be restored, and the refusal says so.
25 faults planted in the changed lines each made at least one test fail. Of the 26 faults of [EV-009](#ev-009), 22 were planted again and caught. The other four are in lines that REV-016 replaced.
VAL12 again: 99 calls on 16 specs give the same JSON as 845afea, except faber check, whose digests of the skills differ.

### EV-017

**Docs describe line-end codes, the shallow clone and cited research**

- **Recorded** 2026-12-22 on working-diff
- **Repairs** [EV-014](#ev-014)
- **Done** M03.TASK01 (REV-012, REV-015, REV-016)
- **Passed** M03.CLOSE01: The command reference and the troubleshooting page describe the codes at the end of a line, the shallow clone and cited research. make docs-check and make self-check passed (6 of 6).

### EV-018

**After the minor repairs, only the known Git test fails and the upgrade and UI tests pass**

- **Recorded** 2026-12-22 on working-diff
- **Repairs** [EV-015](#ev-015)
- **Passed** FINAL01

make -k ci-fast ran every target on the final revision. All passed except test-coverage, which stopped on TestGitFailureCarriesItsReason as in [EV-004](#ev-004). The profile of that run gives 93.1% of statements, and the minimum is 75%.
make test-upgrade passed as a user other than root, and make test-ui passed with 49 checks.

### EV-019

**The refusal for changed research names a command that never shows the research**

- **Recorded** 2026-12-22 on working-diff
- **Reopened** M01.TASK04, M01.VAL11 (REV-018): EVAL-003 approved the change and left one minor finding open. The refusal for changed research names a command that never shows the research.
- **Also reopened** M01.CLOSE01

### EV-020

**The repair of REV-018 changes the revision the final check describes**

- **Recorded** 2026-12-22 on working-diff
- **Reopened** FINAL01: The repair of REV-018 changes the revision that [EV-018](#ev-018) describes.

### EV-021

**The refusal for changed research names `faber research show`, then `faber approve`**

- **Recorded** 2026-12-22 on working-diff
- **Repairs** [EV-019](#ev-019)
- **Done** M01.TASK04 (REV-018)
- **Passed** M01.VAL11, M01.CLOSE01

The refusal now names faber research show and then faber approve, with the project if the caller used -C. TestApproveOnlyTheTextShown checks both commands and runs the first one.
EVAL-003 also planted a fault that no test caught, in the traces of a half removed approval. TestApproveAfterAnEditOfTheApproval now has a scope that keeps only Reviewed and a plan that keeps only Scope. Seven faults planted in these lines were all caught.
The 201 tests of internal/cli and those of every other package passed with -race and a random order, apart from TestGitFailureCarriesItsReason, which [EV-002](#ev-002) explains. make lint passed for Linux and macOS. .golangci.yml has no diff.

### EV-022

**After the REV-018 repair, checks match the last run and the comparison is unchanged**

- **Recorded** 2026-12-22 on working-diff
- **Repairs** [EV-020](#ev-020)
- **Passed** FINAL01

make -k ci-fast ran every target on the final revision. All passed except test-coverage, which stopped on TestGitFailureCarriesItsReason as in [EV-004](#ev-004). The profile of that run gives 93.1% of statements, and the minimum is 75%.
make test-upgrade passed as a user other than root, and make test-ui passed with 49 checks. The comparison of VAL12 gave the same result as in [EV-016](#ev-016).

### EV-023

**AI reviewers approve all twelve criteria, with REV-019 left open as minor**

- **Recorded** 2026-12-22 on working-diff
- **Passed** FINAL02

Reviewers that did not write the change judged the twelve criteria in four evaluations. They were AI agents, not people. EVAL-004 is APPROVED: AC-01 to AC-12 pass, and no BLOCKER or MAJOR is open.
REV-019 stays open as MINOR. If a record and the research that it cites both change while the question waits, the refusal names only the record. Nothing is recorded in that case.
The question at a macOS terminal was compiled and not run.

### EV-024

**Git 2.56.1 in a partial clone made a missing text look like a deleted file**

- **Recorded** 2026-12-22 on 8f56df8, ci
- **Reopened** M01.TASK02, M01.VAL06
- **Also reopened** M01.CLOSE01

Fast CI Gate failed in TestFindVersionInAPartialClone with Git 2.56.1. That version answers missing for a text that a partial clone lacks and goes on. FindVersion took it for a commit that deleted the file, so faber approve would say that Git does not have the approved text. Git 2.43.0, used for the earlier evidence, stops with an error there, but it gives the same wrong answer when a full checkout lacks one object.

### EV-025

**The command reference and troubleshooting page name only the shallow clone**

- **Recorded** 2026-12-22 on 8f56df8, ci
- **Reopened** M03.TASK01: The command reference and the troubleshooting page name only the shallow clone.
- **Also reopened** M03.CLOSE01

### EV-026

**The repair of the version search changes the revision already checked and approved**

- **Recorded** 2026-12-22 on 8f56df8, ci
- **Reopened** FINAL01, FINAL02: The repair of the search changes the revision that [EV-022](#ev-022) and EVAL-004 describe.

### EV-027

**A missing version in a partial clone is now unknown and names the refetch command**

- **Recorded** 2026-12-22 on working-diff
- **Repairs** [EV-024](#ev-024)
- **Done** M01.TASK02
- **Passed** M01.VAL06, M01.CLOSE01

FindVersion asks git rev-parse whether a commit without a text has the file. If it has, the comparison is unknown and the reason names git fetch --refetch --no-filter, which brought the versions back with both versions of Git.
TestFindVersionWithoutOneObject removes one object from a full checkout and fails without the repair in both versions. TestFindVersionInALongHistory now covers a gap in the first of several batches. Six faults planted in the new lines were all caught with Git 2.56.1.
Correction: the earlier runs of planted faults in internal/workspace used Git 2.43.0, where TestGitFailureCarriesItsReason always fails, so that test alone proved nothing. The three faults of [EV-016](#ev-016) in history.go were planted again with Git 2.56.1 and other tests caught them.
make lint passed for Linux and macOS.

### EV-028

**Both pages now cover shallow and partial clones, each with its own command**

- **Recorded** 2026-12-22 on working-diff
- **Repairs** [EV-025](#ev-025)
- **Done** M03.TASK01
- **Passed** M03.CLOSE01: Both pages now cover a clone that lacks commits or versions, with one command for a shallow clone and one for a partial clone. make docs-check and make self-check passed (6 of 6).

### EV-029

**`make ci-fast` passes in full with Git 2.56.1, the known Git test included**

- **Recorded** 2026-12-22 on working-diff
- **Repairs** [EV-026](#ev-026)
- **Passed** FINAL01

make ci-fast passed in full with Git 2.56.1, the version of CI, with 93.1% of statements covered. This includes TestGitFailureCarriesItsReason, so its failure in the earlier entries came from Git 2.43.0.
make test-upgrade passed as a user other than root, and make test-ui passed with 49 checks. The comparison of VAL12 gave the same result as in [EV-016](#ev-016).

### EV-030

**c571309 is approved by an AI reviewer, with REV-019 waiting for the owner**

- **Recorded** 2026-12-22 on c571309
- **Repairs** [EV-026](#ev-026)
- **Passed** FINAL02

EVAL-005 is APPROVED for c571309 by an AI agent that did not write the change. AC-01 to AC-12 pass, and no BLOCKER or MAJOR is open. Only tests changed since then, for REV-020.
REV-019 stays open as MINOR and waits for the owner. The question at a macOS terminal was compiled and not run.

### EV-031

**Four planted faults in the missing version search passed every test**

- **Recorded** 2026-12-22 on working-diff
- **Reopened** M01.TASK02 (REV-020): Four planted faults in the search for a missing version passed every test of c571309. The code answers correctly in each case, so only the tests are short.
- **Also reopened** M01.CLOSE01

### EV-032

**New tests for REV-020 change the revision the last final check describes**

- **Recorded** 2026-12-22 on working-diff
- **Reopened** FINAL01: The new tests for REV-020 change the revision that [EV-029](#ev-029) describes.

### EV-033

**Tests now catch the four faults in the missing version search and five others**

- **Recorded** 2026-12-22 on f8826a9
- **Repairs** [EV-031](#ev-031)
- **Done** M01.TASK02 (REV-020)
- **Passed** M01.CLOSE01: Only internal/workspace/history_test.go changed. The tests now have a project below the top of the repository, a gap between two deletions, a git rev-parse that fails and a shallow clone where a commit deleted the file. The four faults of REV-020 and five others were planted with Git 2.56.1, and each one made a test fail.

### EV-034

**`make ci-fast` and CI pass on c571309, with only a test file and records changed since**

- **Recorded** 2026-12-22 on f8826a9
- **Repairs** [EV-032](#ev-032)
- **Passed** FINAL01

make ci-fast passed in full with Git 2.56.1, with 93.1% of statements covered. make test-upgrade passed as a user other than root.
CI passed on c571309, including the 49 checks of make test-ui. Only a test file and the records changed after that commit.

### EV-035

**Owner asked for a fix: a refusal named only the record when its research also changed**

- **Recorded** 2026-12-22 on 148254f
- **Reopened** M01.TASK04, M01.VAL11 (REV-019): The owner asked for the repair of REV-019. If a record and the research under it change together, the refusal names only the record.
- **Also reopened** M01.CLOSE01

### EV-036

**The command reference does not say the refusal names every changed file**

- **Recorded** 2026-12-22 on 148254f
- **Reopened** M03.TASK01 (REV-019): The command reference does not say that the refusal names every changed file.
- **Also reopened** M03.CLOSE01

### EV-037

**The repair of REV-019 changes the revision the approved evaluation describes**

- **Recorded** 2026-12-22 on 148254f
- **Reopened** FINAL01, FINAL02: The repair of REV-019 changes the revision that EVAL-005 describes.

### EV-038

**The refusal names every changed record under the decision**

- **Recorded** 2026-12-22 on working-diff
- **Repairs** [EV-035](#ev-035)
- **Done** M01.TASK04 (REV-019)
- **Passed** M01.VAL11, M01.CLOSE01

The refusal names every record under the decision that changed. If the research is one of them, it names faber research show and then faber approve, with the project if the caller used -C. Otherwise it names faber approve.
TestApproveOnlyTheTextShown now has six combinations of changed records under the requirements and under a plan, and it runs faber research show. Six faults planted in the new lines were all caught.
golangci-lint passed for Linux on the whole module and for macOS on internal/cli.

### EV-039

**The command reference says every changed file is named, and how to show the research**

- **Recorded** 2026-12-22 on working-diff
- **Repairs** [EV-036](#ev-036)
- **Done** M03.TASK01 (REV-019)
- **Passed** M03.CLOSE01: The command reference says that the message names every file that changed and faber research show for a changed source. make docs-check and make self-check passed (6 of 6).

### EV-040

**After the REV-019 repair, `make ci-fast`, the upgrade test and UI test pass**

- **Recorded** 2026-12-22 on working-diff
- **Repairs** [EV-037](#ev-037)
- **Passed** FINAL01: make ci-fast passed in full with Git 2.56.1, with 93.1% of statements covered. make test-upgrade passed as a user other than root, and make test-ui passed with 49 checks. The comparison of VAL12 gave the same result as in [EV-016](#ev-016).

### EV-041

**Refusal says to read the new text with `faber approve`, untrue for a first approval**

- **Recorded** 2026-12-22 on fb0c797
- **Reopened** M01.TASK04, M01.VAL11 (REV-021): The refusal says to read the new text with faber approve. For a first approval that screen has no text of the record, so the words are not true.
- **Also reopened** M01.CLOSE01

### EV-042

**The message changes what it names, so the command reference has to follow**

- **Recorded** 2026-12-22 on fb0c797
- **Reopened** M03.TASK01 (REV-021): The repair of REV-021 changes what the message names.
- **Also reopened** M03.CLOSE01

### EV-043

**The repair of REV-021 changes the revision the last entry describes**

- **Recorded** 2026-12-22 on fb0c797
- **Reopened** FINAL01: The repair of REV-021 changes the revision that the last entry describes.

### EV-044

**The refusal names, for each changed file, the command that prints it**

- **Recorded** 2026-12-22 on working-diff
- **Repairs** [EV-041](#ev-041)
- **Done** M01.TASK04 (REV-021)
- **Passed** M01.VAL11, M01.CLOSE01

For each file that changed the refusal names the command that prints it, such as faber requirements show, and then faber approve. One rule serves the requirements, the plan and the research.
TestApproveOnlyTheTextShown runs each named command and finds the new text in all six combinations of changed records, which include first approvals. Five faults planted in these lines were all caught. golangci-lint passed for Linux on the whole module and for macOS on internal/cli.

### EV-045

**The command reference names every changed file and the command that shows it**

- **Recorded** 2026-12-22 on working-diff
- **Repairs** [EV-042](#ev-042)
- **Done** M03.TASK01 (REV-021)
- **Passed** M03.CLOSE01: The command reference says that the message names every file that changed and the command that shows it. make docs-check and make self-check passed (6 of 6).

### EV-046

**After the REV-021 repair, all checks pass again and the comparison is unchanged**

- **Recorded** 2026-12-22 on working-diff
- **Repairs** [EV-043](#ev-043)
- **Passed** FINAL01: make ci-fast passed in full with Git 2.56.1, with 93.1% of statements covered. make test-upgrade passed as a user other than root, and make test-ui passed with 49 checks. The comparison of VAL12 gave the same result as in [EV-016](#ev-016).

### EV-047

**37a1ee3 is approved by an AI reviewer with no finding open**

- **Recorded** 2026-12-22 on 37a1ee3
- **Repairs** [EV-037](#ev-037)
- **Passed** FINAL02

EVAL-007 is APPROVED for 37a1ee3 by an AI agent that did not write the change. AC-01 to AC-12 pass and no finding is open.
The question at a macOS terminal was compiled and not run.
