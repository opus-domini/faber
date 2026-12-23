<!-- faber:execution v7 en -->
# Execution — approve from the terminal

- **Plan** [plan.md](plan.md)
- **Requirements** [requirements.md](requirements.md)

<!-- faber:baseline
     plan.md sha256:cac9ba613574038d5f16836c0827b90b1a91ed0da2cecad3bc772ba02d77553c
     requirements.md sha256:d07c84750a8cbfe9402c48118ed9567f8047322be5ea09986555234baf70445b -->

## M01: Decide with one command

### Tasks

- [x] [M01.TASK01](plan.md#m01-tasks) In `internal/spec`, name the record that waits or the reason that none does, accept every state of FR-06, keep a decision written by hand and drop the comparisons between dates.
- [x] [M01.TASK02](plan.md#m01-tasks) In `internal/workspace`, return the committed versions of one file, newest first, and the value of `git config user.name`.
- [x] [M01.TASK03](plan.md#m01-tasks) In `internal/spec`, recognise the approved text among those versions and compare two texts line by line, under the declaration, section or header that holds each line.
- [x] [M01.TASK04](plan.md#m01-tasks) In `internal/cli`, recognise a terminal and add `faber approve` with the screen, the question, `--expect`, `--requirements`, `--by`, `--source`, `--dry-run` and `--json`. (IMP-01)

### Validations

- [x] [M01.VAL01](plan.md#m01-validations) `TestApproveScopeAndPlan` answers `y` twice in a pseudo-terminal, opens the plan between the answers and ends with `execution new --dry-run`. (AC-01)
- [x] [M01.VAL02](plan.md#m01-validations) `TestApproveAnswers` runs every row of the outline and checks the file and the exit code. `Ctrl+C` and an answer without a final Enter also write nothing. (AC-02)
- [x] [M01.VAL03](plan.md#m01-validations) `TestApproveNamesThePerson` changes the Git configuration and the options and reads the question. `TestApproveHelp` reads what the help promises. (AC-03)
- [x] [M01.VAL04](plan.md#m01-validations) `TestApproveOutsideATerminal` runs each row with a pipe, `/dev/null`, a pseudo-terminal and a redirected output, and then runs the printed command in a shell. (AC-04)
- [x] [M01.VAL05](plan.md#m01-validations) `TestApproveShowsTheDecision` reads the counts and the open IDs of a scope and of a plan, at a terminal and with `--dry-run` in a pipe. (AC-05)
- [x] [M01.VAL06](plan.md#m01-validations) `TestApproveShowsChanges` commits an approved record, makes the seven edits of the criterion and reads each line before and after. It also covers spacing alone, a changed scope and a text that Git does not have. `FuzzCompareText` rebuilds both texts from any comparison. (AC-06)
- [x] [M01.VAL07](plan.md#m01-validations) `TestApproveFromEveryState` starts from each row and reads the earlier approval or decision in the resulting file. (AC-07)
- [x] [M01.VAL08](plan.md#m01-validations) `TestApproveIgnoresAWrongDate` starts from an approval dated 2030-01-01, for the plan and for the same record. (AC-08)
- [x] [M01.VAL09](plan.md#m01-validations) `TestApproveIsTheCommand` reads `capabilities` and the messages of `plan new` and `execution new` without an approval. (AC-09)
- [x] [M01.VAL10](plan.md#m01-validations) `TestApproveRefusals` runs each state at a terminal, in a pipe and with `--dry-run`, and compares every file of the project before and after. (AC-10)
- [x] [M01.VAL11](plan.md#m01-validations) `TestApproveOnlyTheTextShown` changes the requirements while each question waits, once with `requirements edit` and once on disk. (AC-11)
- [x] [M01.VAL12](plan.md#m01-validations) Compare `faber check` and the JSON of every record check between the binary of 845afea and the new one, for all specs of this repository. `TestApprovalBlock` reads the fields and their order. (AC-12)

### Closure criteria

- [x] [M01.CLOSE01](plan.md#m01-closure-criteria) The twelve validations pass on the same revision, `make lint` passes and `git diff --stat` shows no change to the import rules.

### Evidence

#### EV-001

**Completed** `M01.TASK01`, `M01.TASK02`, `M01.TASK03`, `M01.TASK04`, `M01.VAL01`, `M01.VAL02`, `M01.VAL03`, `M01.VAL04`, `M01.VAL05`, `M01.VAL06`, `M01.VAL07`, `M01.VAL08`, `M01.VAL09`, `M01.VAL10`, `M01.VAL11`, `M01.VAL12`, `M01.CLOSE01`

_2026-12-22 · local · working-diff_

All twelve validations passed on one uncommitted revision based on 845afea, on Linux with Git 2.43.0.
The 201 tests of internal/cli ran in three processes with -race and a random order: 0 failures. They include every test that VAL01 to VAL11 name, and TestApprovalBlock.
FuzzCompareText ran for 26 s and 312098 inputs without a failure.
VAL12: 98 calls over the 16 specs, once with the binary of 845afea and once with the new one. 97 replies are equal byte for byte. Only faber check --json differs, because the older binary carries the earlier skills and specs/README.md. No spec file changed.
golangci-lint reports 0 issues for Linux and for macOS. .golangci.yml has no change.
Limits: the criterion of AC-05 names five items, but a complete plan with two milestones has at least six, so the test counts six. The question is tested in a pseudo-terminal on Linux. For macOS it only compiles here, and docs/internals/releasing.md has the check to do by hand.

#### EV-005

**Reopened** `M01.TASK01`, `M01.TASK03`, `M01.TASK04`, `M01.VAL03`, `M01.VAL04`, `M01.VAL05`, `M01.VAL06`, `M01.CLOSE01`

_2026-12-22 · local · working-diff_

**Findings** REV-001, REV-003, REV-004, REV-006, REV-007, REV-008, REV-009, REV-010

The first review found that an edited Scope line of a plan hides a change of the requirements (REV-001), that a name in another encoding breaks the record (REV-003) and that a question put off until later is not among the open points (REV-004).
It also found five smaller defects: a leftover Decision under a removed approval, blank lines that go unmentioned, invisible characters, a test that misses the loss of --json and a linked plan that blocks the requirements.

#### EV-009

**Completed** `M01.TASK01`, `M01.TASK03`, `M01.TASK04`, `M01.VAL03`, `M01.VAL04`, `M01.VAL05`, `M01.VAL06`, `M01.CLOSE01`

_2026-12-22 · local · working-diff_

**Findings** REV-001, REV-003, REV-004, REV-006, REV-007, REV-008, REV-009, REV-010

The 201 tests of internal/cli and those of every other package passed with -race and a random order, apart from TestGitFailureCarriesItsReason, which EV-002 explains. make lint passed for Linux and macOS, and .golangci.yml has no diff. FuzzCompareText ran for 21 s without a failure.
New cases: a plan that names another scope, names from the command line and from Git that are not UTF-8, questions put off in the scope and in the plan, amendments without a recorded confirmation, a leftover Decision, invisible characters, the --json of the printed command and linked records.
26 faults planted in the changed lines each made at least one of these tests fail.
REV-001: the screen shows the lines since the scope that plan.md names and says that nothing proves it. If plan.md names the current scope and Git lacks its approved text, the change is called unknown.
REV-007: the reference now says that blank lines and line endings next to other changes are left out.
VAL12 again: 99 calls on 16 specs give the same JSON as 845afea, except faber check, whose digests of the skills differ.

#### EV-013

**Reopened** `M01.TASK01`, `M01.TASK02`, `M01.TASK03`, `M01.TASK04`, `M01.VAL06`, `M01.VAL10`, `M01.VAL11`, `M01.CLOSE01`

_2026-12-22 · local · working-diff_

**Findings** REV-012, REV-013, REV-014, REV-015, REV-016, REV-017

EVAL-002 approved the change and left six minor findings open. All six are repaired here instead of being left for later.

#### EV-016

**Completed** `M01.TASK01`, `M01.TASK02`, `M01.TASK03`, `M01.TASK04`, `M01.VAL06`, `M01.VAL10`, `M01.VAL11`, `M01.CLOSE01`

_2026-12-22 · local · working-diff_

**Findings** REV-012, REV-013, REV-014, REV-015, REV-016, REV-017

The 201 tests of internal/cli and those of every other package passed with -race and a random order, apart from TestGitFailureCarriesItsReason, which EV-002 explains. make lint passed for Linux and macOS. .golangci.yml has no diff. FuzzCompareText ran for 21 s without a failure.
REV-012: spaces and tabs at the end of a changed line appear as codes.
REV-013: a second Decision line in the header stops the decision, and a Decision line in a plan counts as a change.
REV-014: only a plan that is unchanged is called approved for an earlier scope, and a person is named only when the approved text was found.
REV-015: a shallow clone that lacks older versions is reported with git fetch --unshallow, and leftover Reviewed or Scope lines count as traces of an approval.
REV-016: cited research that changes while the question waits stops the decision.
REV-017: requirements that are missing under a plan have to be restored, and the refusal says so.
25 faults planted in the changed lines each made at least one test fail. Of the 26 faults of EV-009, 22 were planted again and caught. The other four are in lines that REV-016 replaced.
VAL12 again: 99 calls on 16 specs give the same JSON as 845afea, except faber check, whose digests of the skills differ.

#### EV-019

**Reopened** `M01.TASK04`, `M01.VAL11`, `M01.CLOSE01`

_2026-12-22 · local · working-diff_

**Findings** REV-018

EVAL-003 approved the change and left one minor finding open. The refusal for changed research names a command that never shows the research.

#### EV-021

**Completed** `M01.TASK04`, `M01.VAL11`, `M01.CLOSE01`

_2026-12-22 · local · working-diff_

**Findings** REV-018

The refusal now names faber research show and then faber approve, with the project if the caller used -C. TestApproveOnlyTheTextShown checks both commands and runs the first one.
EVAL-003 also planted a fault that no test caught, in the traces of a half removed approval. TestApproveAfterAnEditOfTheApproval now has a scope that keeps only Reviewed and a plan that keeps only Scope. Seven faults planted in these lines were all caught.
The 201 tests of internal/cli and those of every other package passed with -race and a random order, apart from TestGitFailureCarriesItsReason, which EV-002 explains. make lint passed for Linux and macOS. .golangci.yml has no diff.

#### EV-024

**Reopened** `M01.TASK02`, `M01.VAL06`, `M01.CLOSE01`

_2026-12-22 · ci · 8f56df8_

Fast CI Gate failed in TestFindVersionInAPartialClone with Git 2.56.1. That version answers missing for a text that a partial clone lacks and goes on. FindVersion took it for a commit that deleted the file, so faber approve would say that Git does not have the approved text. Git 2.43.0, used for the earlier evidence, stops with an error there, but it gives the same wrong answer when a full checkout lacks one object.

#### EV-027

**Completed** `M01.TASK02`, `M01.VAL06`, `M01.CLOSE01`

_2026-12-22 · local · working-diff_

FindVersion asks git rev-parse whether a commit without a text has the file. If it has, the comparison is unknown and the reason names git fetch --refetch --no-filter, which brought the versions back with both versions of Git.
TestFindVersionWithoutOneObject removes one object from a full checkout and fails without the repair in both versions. TestFindVersionInALongHistory now covers a gap in the first of several batches. Six faults planted in the new lines were all caught with Git 2.56.1.
Correction: the earlier runs of planted faults in internal/workspace used Git 2.43.0, where TestGitFailureCarriesItsReason always fails, so that test alone proved nothing. The three faults of EV-016 in history.go were planted again with Git 2.56.1 and other tests caught them.
make lint passed for Linux and macOS.

#### EV-031

**Reopened** `M01.TASK02`, `M01.CLOSE01`

_2026-12-22 · local · working-diff_

**Findings** REV-020

Four planted faults in the search for a missing version passed every test of c571309. The code answers correctly in each case, so only the tests are short.

#### EV-033

**Completed** `M01.TASK02`, `M01.CLOSE01`

_2026-12-22 · local · f8826a9_

**Findings** REV-020

Only internal/workspace/history_test.go changed. The tests now have a project below the top of the repository, a gap between two deletions, a git rev-parse that fails and a shallow clone where a commit deleted the file. The four faults of REV-020 and five others were planted with Git 2.56.1, and each one made a test fail.

#### EV-035

**Reopened** `M01.TASK04`, `M01.VAL11`, `M01.CLOSE01`

_2026-12-22 · local · 148254f_

**Findings** REV-019

The owner asked for the repair of REV-019. If a record and the research under it change together, the refusal names only the record.

#### EV-038

**Completed** `M01.TASK04`, `M01.VAL11`, `M01.CLOSE01`

_2026-12-22 · local · working-diff_

**Findings** REV-019

The refusal names every record under the decision that changed. If the research is one of them, it names faber research show and then faber approve, with the project if the caller used -C. Otherwise it names faber approve.
TestApproveOnlyTheTextShown now has six combinations of changed records under the requirements and under a plan, and it runs faber research show. Six faults planted in the new lines were all caught.
golangci-lint passed for Linux on the whole module and for macOS on internal/cli.

#### EV-041

**Reopened** `M01.TASK04`, `M01.VAL11`, `M01.CLOSE01`

_2026-12-22 · local · fb0c797_

**Findings** REV-021

The refusal says to read the new text with faber approve. For a first approval that screen has no text of the record, so the words are not true.

#### EV-044

**Completed** `M01.TASK04`, `M01.VAL11`, `M01.CLOSE01`

_2026-12-22 · local · working-diff_

**Findings** REV-021

For each file that changed the refusal names the command that prints it, such as faber requirements show, and then faber approve. One rule serves the requirements, the plan and the research.
TestApproveOnlyTheTextShown runs each named command and finds the new text in all six combinations of changed records, which include first approvals. Five faults planted in these lines were all caught. golangci-lint passed for Linux on the whole module and for macOS on internal/cli.

## M02: Leave one way to approve

### Tasks

- [x] [M02.TASK01](plan.md#m02-tasks) Make the shared approval helper of the tests run `faber approve`, and move the tests that inspect the JSON operation itself to the new command. (IMP-05)
- [x] [M02.TASK02](plan.md#m02-tasks) Remove `approve` from `requirements edit`, `plan edit`, their reconciliation, their help and `authoring.operations`, and answer such a request with the new command. (IMP-02)

### Validations

- [x] [M02.VAL01](plan.md#m02-validations) `TestApproveOperationIsGone` sends the operation to both editors and reads `faber version --json`. The full Go suite passes after each of the two tasks. (AC-09)

### Closure criteria

- [x] [M02.CLOSE01](plan.md#m02-closure-criteria) Outside the tests, only the refusal still names the removed operation, and the full suite passes with `-race -shuffle=on`.

### Evidence

#### EV-002

**Completed** `M02.TASK01`, `M02.TASK02`, `M02.VAL01`, `M02.CLOSE01`

_2026-12-22 · local · working-diff_

TestApproveOperationIsGone passed, and the full Go suite passed with -race and a random order, apart from TestGitFailureCarriesItsReason. That test fails in the same way on 845afea with Git 2.43.0, because this version words the reason in another way.
Outside the tests, a search finds the operation only in the refusal of internal/cli/author_approval.go.
After the first task alone one more test failed: the one that wants an installed example for each operation that the editors still offered. It passed once the second task removed the operation and the skills changed with it.

#### EV-006

**Reopened** `M02.TASK01`, `M02.CLOSE01`

_2026-12-22 · local · working-diff_

**Findings** REV-002

EV-002 is wrong in one sentence. The search left out scripts/, where start_execution of scripts/ui-specs.sh still sent the removed operation. That broke make test-ui, which nobody had run.

#### EV-010

**Completed** `M02.TASK01`, `M02.CLOSE01`

_2026-12-22 · local · working-diff_

**Findings** REV-002

start_execution of scripts/ui-specs.sh now runs faber approve. make test-ui passed: 49 checks in a browser, with agent-browser 0.45.1 and the Chromium of this machine.
A search of every tracked and new file outside specs/, scripts/ and .github/ included, finds the operation only in the refusal of internal/cli/author_approval.go and in tests. The full Go suite passed with -race and a random order, apart from the test that EV-002 names.

## M03: Teach the command

### Tasks

- [x] [M03.TASK01](plan.md#m03-tasks) Update the guides, the references, the lifecycle, the quickstart, troubleshooting and `specs/README.md`, and move the publication sequence to the spec guide first. (IMP-03)
- [x] [M03.TASK02](plan.md#m03-tasks) Update `faber-requirements` and `faber-plan`, their embedded copies and the digests in `.faber.json`. (IMP-04)
- [x] [M03.TASK03](plan.md#m03-tasks) Write ADR 0019, list it in the catalog and link it from ADR 0006 and ADR 0018. (IMP-01)

### Validations

- [x] [M03.VAL01](plan.md#m03-validations) `TestDocumentedWorkflow` and the skill tests run the approval steps that the guides and the installed skills print. A test fails when a guide or a skill shows an approval in JSON. (AC-09)
- [x] [M03.VAL02](plan.md#m03-validations) Read every sentence about the person in the help, the guides and the skills, and search for wording that says verified or authenticated. (AC-03)

### Closure criteria

- [x] [M03.CLOSE01](plan.md#m03-closure-criteria) `make docs-check` and `make self-check` pass.

### Evidence

#### EV-003

**Completed** `M03.TASK01`, `M03.TASK02`, `M03.TASK03`, `M03.VAL01`, `M03.VAL02`, `M03.CLOSE01`

_2026-12-22 · local · working-diff_

make docs-check and make self-check passed (6 of 6), and so did TestDocumentedWorkflow, the skill tests and TestDocumentedEdit, which runs the publication sequence of the spec guide.
VAL02: read every sentence about the person in the help, the guides, the references, ADR 0019 and the two skills. Each says that Faber records who decided and does not verify them. A search for verified, authenticated or proven next to a person, an owner or an approval finds nothing else.
docs/workflow/sessions.md was in the plan. It was read and needed no change.

#### EV-007

**Reopened** `M03.TASK01`, `M03.TASK02`, `M03.CLOSE01`

_2026-12-22 · local · working-diff_

**Findings** REV-004, REV-005, REV-007, REV-011

The requirements skill offers an amendment for a voided approval, which the editor refuses. The skills reference still lists approvals among the operations. The guides do not mention questions put off until later or blank lines.

#### EV-011

**Completed** `M03.TASK01`, `M03.TASK02`, `M03.CLOSE01`

_2026-12-22 · local · working-diff_

**Findings** REV-004, REV-005, REV-007, REV-011

The requirements skill says that an amendment needs a current approval, and what to do when an edit voided it. The embedded copy and .faber.json follow.
The guide, the command reference and the skills reference say what the command does now. make docs-check and make self-check passed (6 of 6).

#### EV-014

**Reopened** `M03.TASK01`, `M03.CLOSE01`

_2026-12-22 · local · working-diff_

**Findings** REV-012, REV-015, REV-016

The repairs of the six minor findings change what the command reference and the troubleshooting page have to say.

#### EV-017

**Completed** `M03.TASK01`, `M03.CLOSE01`

_2026-12-22 · local · working-diff_

**Findings** REV-012, REV-015, REV-016

The command reference and the troubleshooting page describe the codes at the end of a line, the shallow clone and cited research. make docs-check and make self-check passed (6 of 6).

#### EV-025

**Reopened** `M03.TASK01`, `M03.CLOSE01`

_2026-12-22 · ci · 8f56df8_

The command reference and the troubleshooting page name only the shallow clone.

#### EV-028

**Completed** `M03.TASK01`, `M03.CLOSE01`

_2026-12-22 · local · working-diff_

Both pages now cover a clone that lacks commits or versions, with one command for a shallow clone and one for a partial clone. make docs-check and make self-check passed (6 of 6).

#### EV-036

**Reopened** `M03.TASK01`, `M03.CLOSE01`

_2026-12-22 · local · 148254f_

**Findings** REV-019

The command reference does not say that the refusal names every changed file.

#### EV-039

**Completed** `M03.TASK01`, `M03.CLOSE01`

_2026-12-22 · local · working-diff_

**Findings** REV-019

The command reference says that the message names every file that changed and faber research show for a changed source. make docs-check and make self-check passed (6 of 6).

#### EV-042

**Reopened** `M03.TASK01`, `M03.CLOSE01`

_2026-12-22 · local · fb0c797_

**Findings** REV-021

The repair of REV-021 changes what the message names.

#### EV-045

**Completed** `M03.TASK01`, `M03.CLOSE01`

_2026-12-22 · local · working-diff_

**Findings** REV-021

The command reference says that the message names every file that changed and the command that shows it. make docs-check and make self-check passed (6 of 6).

## FINAL: Final Validation

### Local

- [x] [FINAL01](plan.md#local) `make ci-fast` and `make test-upgrade` pass on the final revision, with any failure that `main` also has named and compared.
- [x] [FINAL02](plan.md#local) A review by someone who did not write the change covers the twelve criteria, and its blocking findings are resolved.

### Evidence

#### EV-004

**Completed** `FINAL01`

_2026-12-22 · local · working-diff_

make -k ci-fast ran every target on the final revision. tidy-check, fmt-check, vet, lint, docs-check, web-check (393 tests), build and self-check passed.
test-coverage failed on one test, TestGitFailureCarriesItsReason in internal/workspace, and stopped before its gate. The same test fails with the same message on 845afea, which is main, with Git 2.43.0. The profile of that run gives 93.1% of statements, and the minimum is 75%.
make test-upgrade passed: 6 of 6. It ran as a user other than root, which it requires.

#### EV-008

**Reopened** `FINAL01`

_2026-12-22 · local · working-diff_

The findings of the first review change the revision that EV-004 describes.

#### EV-012

**Completed** `FINAL01`

_2026-12-22 · local · working-diff_

make -k ci-fast ran every target on the revision with the repairs. All passed except test-coverage, which stopped on TestGitFailureCarriesItsReason as in EV-004. The profile of that run gives 93.1% of statements, and the minimum is 75%.
make test-upgrade passed as a user other than root, and make test-ui passed with 49 checks.

#### EV-015

**Reopened** `FINAL01`

_2026-12-22 · local · working-diff_

The repairs of the six minor findings change the revision that EV-012 describes.

#### EV-018

**Completed** `FINAL01`

_2026-12-22 · local · working-diff_

make -k ci-fast ran every target on the final revision. All passed except test-coverage, which stopped on TestGitFailureCarriesItsReason as in EV-004. The profile of that run gives 93.1% of statements, and the minimum is 75%.
make test-upgrade passed as a user other than root, and make test-ui passed with 49 checks.

#### EV-020

**Reopened** `FINAL01`

_2026-12-22 · local · working-diff_

The repair of REV-018 changes the revision that EV-018 describes.

#### EV-022

**Completed** `FINAL01`

_2026-12-22 · local · working-diff_

make -k ci-fast ran every target on the final revision. All passed except test-coverage, which stopped on TestGitFailureCarriesItsReason as in EV-004. The profile of that run gives 93.1% of statements, and the minimum is 75%.
make test-upgrade passed as a user other than root, and make test-ui passed with 49 checks. The comparison of VAL12 gave the same result as in EV-016.

#### EV-023

**Completed** `FINAL02`

_2026-12-22 · local · working-diff_

Reviewers that did not write the change judged the twelve criteria in four evaluations. They were AI agents, not people. EVAL-004 is APPROVED: AC-01 to AC-12 pass, and no BLOCKER or MAJOR is open.
REV-019 stays open as MINOR. If a record and the research that it cites both change while the question waits, the refusal names only the record. Nothing is recorded in that case.
The question at a macOS terminal was compiled and not run.

#### EV-026

**Reopened** `FINAL01`, `FINAL02`

_2026-12-22 · ci · 8f56df8_

The repair of the search changes the revision that EV-022 and EVAL-004 describe.

#### EV-029

**Completed** `FINAL01`

_2026-12-22 · local · working-diff_

make ci-fast passed in full with Git 2.56.1, the version of CI, with 93.1% of statements covered. This includes TestGitFailureCarriesItsReason, so its failure in the earlier entries came from Git 2.43.0.
make test-upgrade passed as a user other than root, and make test-ui passed with 49 checks. The comparison of VAL12 gave the same result as in EV-016.

#### EV-030

**Completed** `FINAL02`

_2026-12-22 · local · c571309_

EVAL-005 is APPROVED for c571309 by an AI agent that did not write the change. AC-01 to AC-12 pass, and no BLOCKER or MAJOR is open. Only tests changed since then, for REV-020.
REV-019 stays open as MINOR and waits for the owner. The question at a macOS terminal was compiled and not run.

#### EV-032

**Reopened** `FINAL01`

_2026-12-22 · local · working-diff_

The new tests for REV-020 change the revision that EV-029 describes.

#### EV-034

**Completed** `FINAL01`

_2026-12-22 · local · f8826a9_

make ci-fast passed in full with Git 2.56.1, with 93.1% of statements covered. make test-upgrade passed as a user other than root.
CI passed on c571309, including the 49 checks of make test-ui. Only a test file and the records changed after that commit.

#### EV-037

**Reopened** `FINAL01`, `FINAL02`

_2026-12-22 · local · 148254f_

The repair of REV-019 changes the revision that EVAL-005 describes.

#### EV-040

**Completed** `FINAL01`

_2026-12-22 · local · working-diff_

make ci-fast passed in full with Git 2.56.1, with 93.1% of statements covered. make test-upgrade passed as a user other than root, and make test-ui passed with 49 checks. The comparison of VAL12 gave the same result as in EV-016.

#### EV-043

**Reopened** `FINAL01`

_2026-12-22 · local · fb0c797_

The repair of REV-021 changes the revision that the last entry describes.

#### EV-046

**Completed** `FINAL01`

_2026-12-22 · local · working-diff_

make ci-fast passed in full with Git 2.56.1, with 93.1% of statements covered. make test-upgrade passed as a user other than root, and make test-ui passed with 49 checks. The comparison of VAL12 gave the same result as in EV-016.

#### EV-047

**Completed** `FINAL02`

_2026-12-22 · local · 37a1ee3_

EVAL-007 is APPROVED for 37a1ee3 by an AI agent that did not write the change. AC-01 to AC-12 pass and no finding is open.
The question at a macOS terminal was compiled and not run.
