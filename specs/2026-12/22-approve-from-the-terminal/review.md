<!-- faber:review v8 en -->

# Review — approve from the terminal

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**The refusal now names the command that prints the changed file**

- **Verdict** approved · [EVAL-007](#eval-007)
- **Reviewed** 2026-12-22 on 37a1ee3
- **Limit** The question at a macOS terminal was not run.
- **Limit** I did not run the whole suite, the linter, the upgrade tests, the browser checks or the fuzz targets. For those I rely on the execution record.
- **Limit** I did not look at remote CI.

### Findings

- [x] [REV-001](#rev-001) (blocker): A changed requirement stays hidden when the Scope line of the plan was edited · resolved in [EVAL-002](#eval-002)
- [x] [REV-002](#rev-002) (blocker): The browser checks of the interface still approve through the removed operation · resolved in [EVAL-002](#eval-002)
- [x] [REV-003](#rev-003) (major): A name or a source that is not UTF-8 breaks the approved record · resolved in [EVAL-002](#eval-002)
- [x] [REV-004](#rev-004) (major): Open points says none when a question was only deferred · resolved in [EVAL-002](#eval-002)
- [x] [REV-005](#rev-005) (major): The requirements skill offers an amendment that the CLI refuses · resolved in [EVAL-002](#eval-002)
- [x] [REV-006](#rev-006) (minor): The screen says none yet although the header still shows an approval · resolved in [EVAL-002](#eval-002)
- [x] [REV-007](#rev-007) (minor): Changed blank lines and line endings are left out next to another edit · resolved in [EVAL-002](#eval-002)
- [x] [REV-008](#rev-008) (minor): A change of invisible characters shows two lines that look the same · resolved in [EVAL-002](#eval-002)
- [x] [REV-009](#rev-009) (minor): No test notices when the printed command loses --json · resolved in [EVAL-002](#eval-002)
- [x] [REV-010](#rev-010) (minor): A hard link in the place of the plan blocks a decision on the requirements · resolved in [EVAL-002](#eval-002)
- [x] [REV-011](#rev-011) (minor): The skills reference still lists approvals among the operations · resolved in [EVAL-002](#eval-002)
- [x] [REV-012](#rev-012) (minor): A line that differs only in trailing spaces is listed twice and looks the same · resolved in [EVAL-003](#eval-003)
- [x] [REV-013](#rev-013) (minor): A second Decision line in the header is called spacing · resolved in [EVAL-003](#eval-003)
- [x] [REV-014](#rev-014) (minor): The screen repeats an edited header line as a fact · resolved in [EVAL-003](#eval-003)
- [x] [REV-015](#rev-015) (minor): Approval says none yet for some records that had one · resolved in [EVAL-003](#eval-003)
- [x] [REV-016](#rev-016) (minor): A cited research record that changes while the question waits goes unnoticed · resolved in [EVAL-003](#eval-003)
- [x] [REV-017](#rev-017) (minor): Without requirements.md the refusal names a command that also refuses · resolved in [EVAL-003](#eval-003)
- [x] [REV-018](#rev-018) (minor): The refusal for changed research names a command that never shows it · resolved in [EVAL-004](#eval-004)
- [x] [REV-019](#rev-019) (minor): The refusal names only the record when the cited research changed with it · resolved in [EVAL-006](#eval-006)
- [x] [REV-020](#rev-020) (minor): No test runs the new check in a project below the top of the repository · resolved in [EVAL-006](#eval-006)
- [x] [REV-021](#rev-021) (minor): For a first approval the refusal names a screen without the new text · resolved in [EVAL-007](#eval-007)

### Criteria

- **Passed** AC-01–AC-12

### History

| Evaluation | Reviewed | Verdict | Open |
| --- | --- | --- | ---: |
| [EVAL-007](#eval-007) The refusal now names the command that prints the changed file | 2026-12-22 on 37a1ee3 | approved | — |
| [EVAL-006](#eval-006) The refusal names every changed file, but a first approval gets a screen without the text | 2026-12-22 on fb0c797 | approved | 1 |
| [EVAL-005](#eval-005) A partial clone no longer reads as a history without the approval | 2026-12-22 on c571309 | approved | 2 |
| [EVAL-004](#eval-004) That command is right now, but two changes at once name only the record | 2026-12-22 on 845afea, uncommitted | approved | 1 |
| [EVAL-003](#eval-003) The six are resolved, but changed research gets a command that never shows it | 2026-12-22 on 845afea, uncommitted | approved | 1 |
| [EVAL-002](#eval-002) The eleven findings are resolved, and six minor ones appear in unusual states | 2026-12-22 on 845afea, uncommitted | approved | 6 |
| [EVAL-001](#eval-001) A changed requirement can stay hidden, and the browser checks no longer run | 2026-12-22 on 845afea, uncommitted | blocked | 11 |

## 2. Evaluations

### EVAL-001

**A changed requirement can stay hidden, and the browser checks no longer run**

- **Verdict** blocked
- **Reviewed** 2026-12-22 on 845afea, uncommitted
- **Limit** The terminal check for macOS was not run. The browser checks were not run with a real browser, because they stop before they open one.

Hold integration. Two findings block it. A change in the requirements can stay hidden when a plan is approved again after an edit of its Scope line. The browser checks of the interface no longer run, and CI needs them. Three more findings need a fix, and six are minor.

The rest of the change does what the scope asks. A person decides with one command and one answer, only an explicit yes writes, and nothing asks outside a terminal. Eleven of the twelve criteria pass. AC-06 fails.

Three earlier rounds took place before this record. They reported 45, 44 and 10 problems. Other agents that did not write the change checked them. The confirmed findings were fixed before this evaluation. All reviewers, in those rounds and in this one, were AI agents separate from the author. This record contains no review by a person.

#### Findings

##### REV-001

**A changed requirement stays hidden when the Scope line of the plan was edited**

- **Severity** blocker
- **Where** `internal/spec/approval_view.go:167` and `:174`.

**Steps** Approve and commit the requirements. Commit a complete plan, then approve it without a commit. Change FR-01 from "Refuse a second hold" to "Allow a second hold", approve the requirements again and commit only that file. In `plan.md`, replace the digest in `> Scope:` with the digest of the current requirements. Run `faber approve <id>`.

**Observed** The screen says that Git does not have the approved text of `plan.md`. It says nothing about the requirements. The JSON has one comparison, for the plan alone. The answer `y` records the approval, and `execution new --dry-run` exits 0. Before the edit of the Scope line, the same command showed FR-01 before and after. In a second case the line named another earlier scope. The screen then listed only NFR-01 as changed "since the scope that this plan was approved for", which is false.

**Expected** FR-05: the screen shows what changed in the requirements since that scope, or says that this is unknown. The test already states that this line alone proves nothing.

**Cause** `compareScope` trusts the Scope line when the approval has a seal. It does not ask whether a version in Git, or the file itself, verified that seal.

- **Fix** Trust the Scope line only when the approved text was found. I tried that change. The first case then says that the change is unknown, and the approve tests still pass. In the second case, also say that nobody verified the scope. Add both cases to `TestApproveSaysWhatItCannotCompare`. Use another sentence than "An edit damaged or removed the last approval" when Git only lacks the text.

##### REV-002

**The browser checks of the interface still approve through the removed operation**

- **Severity** blocker
- **Where** `start_execution` in `scripts/ui-specs.sh:50`, used by `make test-ui` and by the CI job "Interface in a browser".

**Steps** Source `scripts/ui-specs.sh` in a scratch project, write one spec and call `start_execution`. Do it with the binary of 845afea and with the new one. Then run `scripts/test-ui.sh` with a stub in place of `agent-browser`.

**Observed** With 845afea the execution record is created. With the new binary the function exits 64, because `requirements edit` refuses the `approve` operation. `scripts/test-ui.sh` exits 64 in its first project without a message and opens no page. The change does not touch `scripts/`.

**Expected** Every caller in the repository moves to `faber approve`, and the browser checks still run.

- **Fix** Call `faber approve` in `start_execution` with `--expect`, `--by` and `--source`, and with `--requirements` for the plan. Keep `fixture_edit`, because another fixture still uses it. The new approvals carry the current day and not 2026-12-19, so check what the pages expect. Run `make test-ui`, and record that run and the corrected search in `execution.md`.

##### REV-003

**A name or a source that is not UTF-8 breaks the approved record**

- **Severity** major
- **Where** `ValidApprovalAttribution` in `internal/spec/approval.go:154`.

**Steps** With complete, pending requirements, run `faber approve <id>` with the current digest and a `--by` that holds the Latin-1 byte 0xE9. The same happens at a terminal when `user.name` in the Git configuration holds that byte.

**Observed** The command exits 0 and writes the raw byte. `faber check` passed before. It now fails with `specs-no-binaries`, and `requirements show --index` fails with `draft_locked`. After a later edit, `faber approve` refuses the file because it is not UTF-8.

**Expected** The command refuses the value with exit 64 before the question, as it does for a control character. It must not turn a valid record into one that its own checks refuse.

- **Fix** Refuse a value that is not valid UTF-8, as `internal/spec/author_choices.go:114` does, and give that reason. Add rows for `--by` and `--source` to `TestApproveNeedsPlainAttribution`, and one for the name from Git.

##### REV-004

**Open points says none when a question was only deferred**

- **Severity** major
- **Where** `ViewApproval` in `internal/spec/approval_view.go:94`.

**Steps** Approve requirements that delegate Q-02 to the plan. In the plan, add a decision with `Defers` for Q-02 and a condition to return to it. Run `faber approve <id> --dry-run` and `faber requirements check <id>`. Repeat with a question that the owner deferred in the requirements, and with a historical amendment whose confirmation is `Unrecorded`.

**Observed** In all three cases the screen says "Open points none" and the lists in the JSON are empty. For the same files `requirements check` lists Q-02 and Q-01 as `deferred` with their condition, and AMD-01 as `unknown`. The web interface also counts a deferred question as waiting.

**Expected** FR-04 asks for each question delegated to the plan that the plan does not answer, and for the unconfirmed amendments. The guide to the first feature says that the line lists the questions without an answer. A deferral is no answer.

- **Fix** List deferred questions with their condition, and amendments in the state `unknown`. Add both to `TestApproveShowsTheDecision`. If a deferral should count as settled, say so in the guide and in the CLI reference, and do not print "none".

##### REV-005

**The requirements skill offers an amendment that the CLI refuses**

- **Severity** major
- **Where** `.agents/skills/faber-requirements/SKILL.md:122` and its embedded copy.

**Steps** Approve the requirements and change one word by hand, so that `approval.state` is `invalid`. Follow the skill and preview one complete `amend` for FR-02 with the grants `amend` and `invalidate`.

**Observed** The skill says that requirements that were approved can change by hand or with an amendment, and that "this includes a record whose approval an earlier edit voided". The binary exits 1 with `draft_locked`, with and without the second grant. Its message asks for the step that the agent just took. After a new `faber approve` the same amendment is published.

**Expected** The skill describes what the binary accepts.

- **Fix** Limit that sentence to the edit by hand. Say that an amendment needs a current approval, so a voided record is approved again first. Update the embedded copy and the digest in `.faber.json`.

##### REV-006

**The screen says none yet although the header still shows an approval**

- **Severity** minor
- **Where** `lostApproval` in `internal/spec/approval_view.go:218` and `approvalState` in `internal/cli/approve.go:366`.

**Steps** Approve requirements without a commit. Delete the approval lines, leave `Decision` as it is, change FR-01 and run `faber approve <id> --dry-run`.

**Observed** The screen says "Approval none yet" and shows no comparison or warning. The header still says `APPROVED`, or `RENEWAL REQUIRED` after an amendment. Only Faber writes the second value, and only after an approval.

**Expected** The CLI reference says that the command also tells when "no approval is left in the header but the record had one".

- **Fix** Treat `RENEWAL REQUIRED` without an approval as a lost approval. For `APPROVED` without one, show the value and say that no approval supports it.

##### REV-007

**Changed blank lines and line endings are left out next to another edit**

- **Severity** minor
- **Where** `compareText` in `internal/spec/approval_view.go:288`.

**Steps** Approve and commit requirements. Change one word in NFR-01 and add blank lines in section 3. Run `faber approve <id> --dry-run`. Repeat with a CRLF record that becomes LF.

**Observed** The screen lists only NFR-01. Without the changed word, the same command says that only the spacing or the line endings changed.

**Expected** The CLI reference says that the command shows each line removed or added since the approved text.

- **Fix** Add one line, such as "Blank lines or line endings changed too", or say in the reference that they are left out.

##### REV-008

**A change of invisible characters shows two lines that look the same**

- **Severity** minor
- **Where** `terminalText` in `internal/cli/requirements_show.go:53`, called by `printChanges`.

**Steps** Approve and commit requirements. Append U+E0041, U+E0042 and U+200B to FR-02. Run `faber approve <id> --dry-run`.

**Observed** FR-02 is listed as changed, and the characters are printed as they are. Where the terminal does not draw them, the line before and the line after look equal.

**Expected** A person can see what changed in a line that the screen lists.

- **Fix** In printed changes, also escape format characters, zero-width characters and the tag block.

##### REV-009

**No test notices when the printed command loses --json**

- **Severity** minor
- **Where** The row "terminal with --json alone" of `TestApproveOutsideATerminal`, in `internal/cli/approve_linux_test.go:203`.

**Steps** Remove the branch that adds `--json` in `approveArgs.command` and run the approve and documentation tests of `internal/cli`.

**Observed** All of them still pass. At a terminal, the printed command with `--json` records and exits 0. Without it the same command asks and waits.

**Expected** A test fails when a caller that used `--json` gets a command that asks.

- **Fix** In that row, check that the printed command ends with `--json`. Check in the others that it does not.

##### REV-010

**A hard link in the place of the plan blocks a decision on the requirements**

- **Severity** minor
- **Where** `approve` in `internal/spec/approval.go:254`.

**Steps** With complete, pending requirements, create `plan.md` as a hard link to another file. Run `faber approve <id>` with all options. Repeat with a `research.md` that the record does not cite.

**Observed** The command exits 1 with "concurrent edit to ... plan.md. Refresh status: hard link not allowed". Nobody edited the file, and no next step is named. A junk file in the same place does not block.

**Expected** FR-10: neither the state of `plan.md` nor an uncited `research.md` blocks a decision on the requirements.

- **Fix** For a decision on the requirements, leave the plan and uncited research out of the files that are read again before the write.

##### REV-011

**The skills reference still lists approvals among the operations**

- **Severity** minor
- **Where** `docs/reference/skills.md:159`.

**Steps** Compare the table "How an operation becomes a default" with `faber version --json`.

**Observed** A row names "Removals, relationship changes, approvals and other sensitive changes". No operation records an approval any more.

**Expected** The table names only changes that are still operations of the editors.

- **Fix** Remove "approvals" from that row.

#### Criteria

- **Passed** AC-01: `TestApproveScopeAndPlan` passed. With the binary at a pseudo-terminal, one `y` recorded the requirements with Ana Lima, 2026-12-22, `Answered at a terminal` and the digest of the file before the run. `plan new` then opened the plan. A second `y` recorded the plan with the digest of the approved requirements, and `execution new --dry-run` exited 0. Neither run asked for JSON or a digest.
- **Passed** AC-02: `TestApproveAnswers` passed. With the binary, `y`, `YES` and `Yes` were recorded with exit 0. `n`, `yep`, `yes please`, Enter alone, Ctrl+D, `y` followed by Ctrl+D or Ctrl+C, and `y` on the second line all exited 1, and no file changed. An auditor tried 27 answers with the same outcome.
- **Passed** AC-03: `TestApproveNamesThePerson` and `TestApproveHelp` passed. With the binary, the question named Ana Lima from Git and from `--by`, also with `--source` and the current `--expect`. Without a name it exited 64, asked for `--by` and wrote nothing. The question and the help say that Faber records the decision and does not verify the person.
- **Passed** AC-04: `TestApproveOutsideATerminal` and `TestApproveAPlanWithItsScope` passed. With the binary, a pipe with `y` and `/dev/null` printed the complete command and exited 64 without a question. The command named neither Build agent nor `Answered at a terminal`. An old digest exited 1 with the current one, also at a terminal. All three options recorded the approval. An auditor ran all eight rows and the scenario of the plan. REV-009 is a gap in the test of one row.
- **Passed** AC-05: `TestApproveShowsTheDecision` passed. With the binary, the scope showed the path, the short digest, the counts, Q-01, AMD-01 and FR-02. The plan showed its counts and Q-02, which it did not answer. A complete plan with two milestones has at least six items, so the test counts six and not five. The execution record says so. `--dry-run` showed the same and wrote nothing. A question that is only deferred is missing from the screen, see REV-004. No scenario covers that case.
- **Failed** AC-06 ([REV-001](#rev-001)): The four scenarios pass as they are written. `TestApproveShowsChanges` and `TestApproveSaysWhatItCannotCompare` passed, and with the binary each edit appeared before and after under its declaration, section or header. The criterion asks for every change since the last approval. In REV-001 a requirement was reversed under an approved plan and the Scope line of the plan was edited. The screen then did not mention the requirements at all.
- **Passed** AC-07: `TestApproveFromEveryState` passed. With the binary I started from a pending record, one with an uncited `research.md` in an unknown form, a decision written by hand, a changed word in the requirements and in the plan, a plan for an earlier scope, and a new criterion. Each was approved, and the earlier approvals and the sentence written by hand stayed in the file. For the new criterion the next run named AC-04 and `faber plan check`. An auditor ran the rows with a confirmed and an unconfirmed amendment.
- **Passed** AC-08: `TestApproveIgnoresAWrongDate` passed. I recorded an approval dated 2030-01-01 with the binary of 845afea. The plan was then approved with 2026-12-22, and `execution new --dry-run` exited 0. After an edit by hand the same requirements were approved again with 2026-12-22 below the earlier date.
- **Passed** AC-09: `TestApproveIsTheCommand`, `TestApproveOperationIsGone`, `TestNoPageApprovesInJSON`, `TestDocumentedWorkflow` and `TestInstalledSkillCommands` passed. With the binary, `capabilities` lists `approve` and no row of `authoring.operations` has that action. Both editors refused the operation with exit 64, named `faber approve` and wrote nothing. `plan new` and `execution new` also name it. The removal left a caller behind in a script, see REV-002.
- **Passed** AC-10: `TestApproveRefusals` passed. With the binary I ran every row of the table in a pipe and at a terminal, each with no option, `--dry-run`, an unusable `--by` and a wrong `--expect`. Every run exited 1 with the same text, named the step of the table and left every file unchanged. A hard link in the place of `plan.md` still blocks a decision on the requirements, see REV-010.
- **Passed** AC-11: `TestApproveOnlyTheTextShown` passed. With the binary I changed the requirements on disk while a question waited, once for the requirements and once for the plan, and then answered `y`. Both runs exited 1, kept the change, wrote no approval and asked to read the record again. An auditor did the same with `requirements edit` and with several other changes.
- **Passed** AC-12: `TestApprovalBlock` passed. I made 146 calls over the 16 specs of this repository, with the binary of 845afea and with the new one. All replies were equal except the two of `faber check`, where the older binary carries the earlier skills. No spec file changed. An auditor compared the approval written by the old operation and by the new command, and the fields and their order are the same.

#### Checks

**Revision and method.** This evaluation covers the uncommitted work on top of 845afea. I worked in a private copy. The diff and the new files of the copy and of this checkout have the same digest, `5774715dc1e616f593825dc3d5a89bf2b8f98fe10212bf3869276c76a39261ce`. Three auditors judged four criteria each in copies of their own. I repeated the steps of every finding they reported, ran the test that the plan names for each criterion, and tried all twelve criteria again with a binary I built. For a question I used a pseudo-terminal on Linux with Git 2.43.0. All reported findings were reproduced.

**Requirements.** The scope and the plan are followed. I found no work outside them. FR-05 is broken in REV-001, FR-04 in REV-004 and FR-10 in REV-010. AC-05 and AC-10 still pass, because none of their scenarios covers those cases.

**Boundaries.** `internal/workspace` is still the only package that runs Git. `internal/spec` decides and compares, and it takes the date of an approval from `internal/cli`, which asks and prints. `.golangci.yml`, `go.mod` and `THIRD_PARTY_NOTICES` have no change.

**Correctness.** The command compares the digests again under the project lock. A change made while a question waited was never lost or approved by mistake. The gaps are in what the screen says (REV-001, REV-004, REV-006, REV-007, REV-008) and in the text it accepts for a person (REV-003).

**Security.** The command publishes through the same confined writer as the other records. The name and the source are quoted in the printed command, and the auditors ran it from directories with quotes, backticks and a newline. RISK-01 stays as accepted: Faber does not verify the person.

**Tests.** The auditors planted faults in the code and ran the tests against them. Most faults made a test fail. One did not and is REV-009. No test covers REV-001, REV-003 or REV-004.

**Documentation.** The guides, the references, ADR 0019 and the skills teach the new command, and the tests run the steps they print. REV-005 and REV-011 are passages that no longer match the binary.

**Limits.** The terminal check for macOS was not run. The browser checks were not run with a real browser, because they stop before they open one.

**Reused evidence.** I did not run the whole suite, the linter, the upgrade tests or the fuzz targets. For those I rely on the execution record. It names one failing test, `TestGitFailureCarriesItsReason`, which also fails on 845afea with this version of Git. The record also says that, outside the tests, only the refusal still names the removed operation. That search missed `scripts/ui-specs.sh`, see REV-002. [EV-002](execution.md#ev-002) [EV-004](execution.md#ev-004)

This evaluation adds two BLOCKER, three MAJOR and six MINOR findings. All are open. I reproduced each one on the evaluated revision.

**Recommended next steps.**

1. Fix REV-001 and REV-002. Add a test for the first and run `make test-ui` for the second.
2. Fix REV-003, REV-004 and REV-005, with a test where the finding names one.
3. Fix the six minor findings or say why one stays.
4. Run the checks of the plan again on the final revision and correct the evidence of M02.CLOSE01.
5. Ask for a new evaluation by someone who did not write the change. FINAL02 stays open until then.

This verdict covers the local phase only. It gives no permission to commit, push or release.

### EVAL-002

**The eleven findings are resolved, and six minor ones appear in unusual states**

- **Verdict** approved
- **Reviewed** 2026-12-22 on 845afea, uncommitted
- **Limit** The terminal check for macOS was not run.

This review found nothing that blocks integration. No BLOCKER and no MAJOR finding is open, and all twelve criteria pass.

The author repaired the eleven findings of the first evaluation. I repeated their steps, and all eleven are resolved. A changed requirement no longer stays hidden behind an edited Scope line, and the browser checks run again.

This evaluation adds six MINOR findings. They concern what the screen says in unusual states, one record that is not read again before the write, and one refusal that names the wrong step. None of them led to an approval of another text than the one on the screen.

All reviewers in this round were AI agents separate from the author. This record contains no review by a person. [EVAL-001](#eval-001)

#### Findings

- **Resolved** [REV-001](#rev-001): I repeated both cases with the binary. With the Scope line set to the current scope, the screen now says that nothing proves which scope the plan was approved for and that the change in the requirements is unknown. With another earlier scope it lists NFR-01 since the scope that `plan.md` names now, and says that nothing proves it. A removed Scope line also gives an unknown. The original fault, planted again, makes `TestApproveSaysWhatItCannotCompare` fail, and so does the loss of the warning. [EV-009](execution.md#ev-009)
- **Resolved** [REV-002](#rev-002): With the binary under review, `start_execution` of 845afea still exits 64, and the repaired one creates the execution record. I ran the browser check `trace_chain`, which needs that record, with a real browser and it passed. An auditor ran four more. The full run of 49 checks is in the execution record. No other script or workflow sends the removed operation, and the execution record corrects its earlier search. [EV-006](execution.md#ev-006) [EV-010](execution.md#ev-010)
- **Resolved** [REV-003](#rev-003): With the binary, `--by`, `--source` and a name from Git that hold the byte 0xE9 each exit 64 before the question and ask for UTF-8 text. The file keeps its bytes, and `faber check` still passes. Without the new test for UTF-8, `TestApproveNeedsPlainAttribution` fails. [EV-009](execution.md#ev-009)
- **Resolved** [REV-004](#rev-004): With the binary, a question put off in the scope and one put off in the plan are listed with their condition, and a historical amendment is listed as unrecorded. None of these screens says that there are no open points. If deferred questions are left out again, `TestApproveShowsTheDecision` fails. The guide and the CLI reference describe it. [EV-009](execution.md#ev-009) [EV-011](execution.md#ev-011)
- **Resolved** [REV-005](#rev-005): The skill now says that an amendment takes a current approval, and what to do when an edit voided it. The binary agrees. After an edit by hand the preview of an amendment is refused with `draft_locked`, and after a new approval it is accepted. The embedded copy and `.faber.json` match, and `TestOwnManagedFilesAreTheShippedOnes` passed. [EV-011](execution.md#ev-011)
- **Resolved** [REV-006](#rev-006): I repeated the steps without a commit. With `APPROVED` left in the header the screen says that there is no approval although the header says so. With `RENEWAL REQUIRED` it says that an edit damaged or removed the last approval. `TestApproveAfterAnEditOfTheApproval` fails without the second part. REV-015 is a narrower case with other lines left behind. [EV-009](execution.md#ev-009)
- **Resolved** [REV-007](#rev-007): The author took the second option of the finding. The CLI reference now says that blank lines and line endings that changed next to other lines are left out. The binary does that. A changed word together with new blank lines lists only the word. [EV-009](execution.md#ev-009) [EV-011](execution.md#ev-011)
- **Resolved** [REV-008](#rev-008): The reported steps are fixed. The tag characters and the zero-width space in FR-02 now appear as codes, and `TestApproveShowsChanges` fails without them. An auditor saw the same for soft hyphens, variation selectors and no-break spaces, while other scripts stay readable. Spaces and tabs at the end of a line were not part of the steps or the fix. They still give two lines that look the same, and REV-012 covers them. [EV-009](execution.md#ev-009)
- **Resolved** [REV-009](#rev-009): If the branch that adds `--json` is removed, `TestApproveOutsideATerminal` now fails. With the binary, the printed command ends with `--json` only for a caller that used it. An auditor ran that command with the person and the source filled in, and it recorded the approval without a question. [EV-009](execution.md#ev-009)
- **Resolved** [REV-010](#rev-010): With a hard link in the place of `plan.md` and of an uncited `research.md`, the requirements were approved with exit 0. If the plan is read again before the write, `TestApproveNextToUnreadableRecords` fails. An auditor found that a symlink in that place still stops every command that reads the spec, which is the general rule for paths. [EV-009](execution.md#ev-009)
- **Resolved** [REV-011](#rev-011): The row now names removals, relationship changes and other sensitive changes. No operation of the editors has the action `approve`, so the table matches the binary. No test reads this wording, and the finding did not ask for one. [EV-011](execution.md#ev-011)

##### REV-012

**A line that differs only in trailing spaces is listed twice and looks the same**

- **Severity** minor
- **Where** `visibleText` in `internal/cli/approve.go:454` and `same` in `internal/spec/approval_view.go:293`.

**Steps** Write complete requirements where FR-02 and NG-01 end in two spaces, which is a line break in Markdown. Approve and commit them. Change one word in NFR-01 and remove the trailing spaces, as many editors do on save. Run `faber approve <id> --dry-run`. Repeat with a tab added at the end of FR-02.

**Observed** The screen lists FR-02 and NG-01 as removed and added, and each pair looks the same. If the spaces are the only change, the command says correctly that only the spacing changed. A precomposed letter that became its decomposed form also gives two lines that look the same.

**Expected** The comment on `visibleText` says that two lines that differ must not look the same. The CLI reference says that a character that a terminal does not draw appears as its code. Its exception covers only blank lines and line endings.

- **Fix** Leave out lines that differ only in trailing white space and say so in the reference, or print trailing spaces and tabs as codes. Add a row to `TestApproveShowsChanges` where a line loses two trailing spaces next to another edit.

##### REV-013

**A second Decision line in the header is called spacing**

- **Severity** minor
- **Where** `authoredLines` in `internal/spec/approval_view.go:386` and `decide` in `internal/spec/approval.go:328`.

**Steps** Approve and commit requirements. Below `> Decision: APPROVED` add a blank line and `> Decision: PENDING`. Run `faber approve <id>` and answer `y`. Then approve and commit a plan, add `> Decision: APPROVED` to its header and run the command with `--dry-run`.

**Observed** Both runs say "Only the spacing or the line endings" changed. The approved requirements then state both `APPROVED` and `PENDING`, and `faber requirements check` accepts them. If the two values are equal, the command refuses with "the header must state one decision". No declared content is hidden.

**Expected** FR-05 leaves out the `Decision` values that Faber writes. Faber writes one in the requirements and none in a plan. A line that a person added is a change and not spacing, and two different decisions are refused as two equal ones are.

- **Fix** In `decide`, count every header line that starts with `> Decision: `. In `authoredLines`, skip only the decision of the first quotation, and never one in a plan. Add the unequal pair to `TestApproveRefusals` and the plan to `TestCompareText`.

##### REV-014

**The screen repeats an edited header line as a fact**

- **Severity** minor
- **Where** `approvalState` in `internal/cli/approve.go:400` and `compareApproved` in `internal/spec/approval_view.go:175`.

**Steps** First case: approve the requirements, change NFR-01 and approve them again. Approve the plan and commit everything. In `plan.md`, replace the digest in `> Scope:` with the one of the first approval. Second case: approve requirements without a commit, change `> By: Ana Lima` to `> By: Bob` and reverse FR-01. Run `faber approve <id> --dry-run` each time.

**Observed** In the first case the screen says that the approval was "given to this plan for an earlier scope". The approved text in Git proves that it was the current one. The changed line is listed below. In the second case the screen says "What changed since Bob approved it on 2026-12-22 is unknown", and the JSON names Bob. Bob never approved. With the approved text in Git, the same edit names Ana Lima.

**Expected** In the first case the approval is void because the file changed after it. In the second case the screen does not state a name that nothing proves. For the scope of a plan it already says that nothing proves it.

- **Fix** If the approved text of the plan was found and names the current scope, print the sentence for a void approval. If the approved text is missing, leave the name out or say that the file names it now. Add both cases to `TestApproveSaysWhatItCannotCompare`.

##### REV-015

**Approval says none yet for some records that had one**

- **Severity** minor
- **Where** `lostApproval` in `internal/spec/approval_view.go:232` and `FindVersion` in `internal/workspace/history.go:29`.

**Steps** First case: approve scope and plan and commit. Delete the approval from `plan.md` and commit. Reverse FR-01, approve the requirements again and commit. Run `faber approve <id> --dry-run` there and in a clone made with `git clone --depth 1`. Second case: approve scope and plan without a commit, reverse FR-01 and approve the requirements again. Delete only the `Gate` and `Bound` lines of `plan.md` and run the command.

**Observed** The full checkout says that an edit damaged or removed the approval and that the change in the requirements is unknown. The shallow clone says "Approval none yet", and `comparisons` is empty. The second case gives the same reply, although the header still has the `Reviewed` and `Scope` lines with their digests. Neither reply mentions the requirements. Both need an edit by hand of the approval lines, and the screen never says that the text is unchanged, so this is MINOR.

**Expected** The CLI reference says that the command tells when the header has no approval but the record had one, and that `comparisons` is empty only for a record that never had one.

- **Fix** If the search finds nothing in a shallow clone, return `unknown` with that reason. Treat a `Reviewed` line with a digest, and `Scope` in a plan, as a trace like `Gate` and `Bound`. Add both cases to the tests.

##### REV-016

**A cited research record that changes while the question waits goes unnoticed**

- **Severity** minor
- **Where** The comparison of digests in `recordApproval`, `internal/cli/approve.go:300`.

**Steps** Write a recognized `research.md` with REF-01 and cite it in complete, pending requirements. Run `faber approve <id>` at a terminal. While the question waits, change "Use the server clock." to "Never use the server clock." in the research. Answer `y`. Repeat for the plan.

**Observed** Both runs record the approval and exit 0 without a word about the research. With 845afea, the same change between the preview and the publication was refused as a stale dependency. An auditor ran that comparison. If the change removes the cited source, the new command does refuse.

**Expected** NFR-01 says that the command writes nothing if a record that the decision depends on changes before the answer. The effect is small. The screen never shows the research, and a change right after the approval does not void it either. No scenario of AC-11 covers this case.

- **Fix** Keep the digest of a cited `research.md` from the first reading, compare it again before the write, and add the case to `TestApproveOnlyTheTextShown`. Or say in the CLI reference that a decision does not cover cited research.

##### REV-017

**Without requirements.md the refusal names a command that also refuses**

- **Severity** minor
- **Where** The case for an absent record in `NextApproval`, `internal/spec/approval.go:190`.

**Steps** Approve the requirements, create a plan and delete `requirements.md`. Run `faber approve <id>` and then the command that it names.

**Observed** The first message says that `requirements.md` does not exist yet and names `faber requirements new`. That command exits 1 with "plan.md already exists. Restore the original requirements instead of creating a new draft".

**Expected** FR-10: each refusal names the next step. Here the next step is to restore the original file. The table of AC-10 does not have this state.

- **Fix** If a plan exists, say that `requirements.md` is missing and has to be restored. Add a row to `TestApproveRefusals`.

#### Criteria

- **Passed** AC-01: `TestApproveScopeAndPlan` passed. With the binary at a pseudo-terminal, one `y` recorded the requirements with Ana Lima, 2026-12-22, `Answered at a terminal` and the digest of the file before the run. `plan new` then opened the plan. A second `y` recorded the plan with the digest of the approved requirements, and `execution new --dry-run` exited 0. Neither run asked for JSON or a digest. An auditor also ran it with CRLF records and with decisions written by hand, and three planted faults made the test fail.
- **Passed** AC-02: `TestApproveAnswers` passed. With the binary, `y`, `YES` and `Yes` between spaces were recorded with exit 0. `n`, `yep`, `yes please`, Enter alone, Ctrl+D, `y` followed by Ctrl+D or Ctrl+C, and `y` on the second line all exited 1, and no file changed. An auditor sent 36 answers with the same outcome. A planted fault that accepts every word that starts with `y` made the test fail.
- **Passed** AC-03: `TestApproveNamesThePerson` and `TestApproveHelp` passed. With the binary, the question named Ana Lima from Git, and also from `--by` with `--source` and the current `--expect` while Git named Build agent. Without a name it exited 64, asked for `--by` and wrote nothing. The question and the help say that Faber records the decision and does not verify the person. An auditor searched the guides, the skills and ADR 0019 and found no claim that Faber verified anyone.
- **Passed** AC-04: `TestApproveOutsideATerminal` and `TestApproveAPlanWithItsScope` passed. With the binary, a pipe with `y`, `/dev/null` and `--json` alone at a terminal printed the complete command and exited 64 without a question. The command named neither Build agent nor `Answered at a terminal`, and unchanged it exited 64. An old digest exited 1 with the current one, in a pipe and at a terminal. The plan without `--requirements` exited 64, and an old digest of the requirements exited 1 and left `plan.md` as it was. An auditor ran all eight rows.
- **Passed** AC-05: `TestApproveShowsTheDecision` passed. An auditor ran the three scenarios with the binary and saw the path, the short digest, the counts, Q-01, AMD-01, FR-02 and, for the plan, the unanswered Q-02. `--dry-run` showed the same, asked nothing and wrote nothing. I ran the cases of REV-004, and the postponed questions now appear. A complete plan with two milestones has at least six items, so the test counts six and not five, as the execution record says.
- **Passed** AC-06: `TestApproveShowsChanges`, `TestApproveSaysWhatItCannotCompare`, `TestApproveAfterAnEditOfTheApproval` and `TestApproveAfterAnAmendment` passed. With the binary, every edit of the criterion appeared before and after under its declaration, section or header. One blank line at the end was called spacing. FR-01 changed under a plan and was shown, without an approval block as a change. Without the text in Git the screen said so. The two cases of REV-001, which failed this criterion in the last evaluation, now list the change or say that it is unknown. I also made random edits of an approved record. 161 of them passed the check, and each reply listed every changed line, named a change of spacing as such, or said that the change is unknown. An auditor did the same with about 2,400 edits of the header. REV-013, REV-014 and REV-015 concern wording and approval lines. In none of them does the screen say that a changed declaration is unchanged.
- **Passed** AC-07: `TestApproveFromEveryState` passed. With the binary I started from a decision written by hand, a changed word in the requirements and in the plan, a plan for an earlier scope, and a new criterion. Each was approved, and the earlier approvals and the sentence written by hand stayed in the file. For the new criterion the next run named AC-04 and `faber plan check`. An auditor answered `y` from all nine rows, those with a confirmed and an unconfirmed amendment included.
- **Passed** AC-08: `TestApproveIgnoresAWrongDate` passed. I recorded an approval dated 2030-01-01 with a binary of 845afea. The plan was then approved with 2026-12-22, and `execution new --dry-run` exited 0. After an edit by hand the same requirements were approved again with 2026-12-22 below the earlier date.
- **Passed** AC-09: `TestApproveIsTheCommand`, `TestApproveOperationIsGone`, `TestNoPageApprovesInJSON`, `TestDocumentedWorkflow`, `TestInstalledSkillCommands`, `TestGuidesShowTheQuestion` and `TestDocumentedEdit` passed. With the binary, `capabilities` lists `approve`, and none of the 186 rows of `authoring.operations` has that action. `requirements edit` refused the operation with exit 64, named `faber approve` and wrote nothing. An auditor did the same with `plan edit`. `plan new` also names the command. A search of every tracked and new file outside the dated specs finds the operation only in the refusal and in tests.
- **Passed** AC-10: `TestApproveRefusals` passed. With the binary I ran every row of the table in a pipe, at a terminal, with `--dry-run` and with an unusable `--by`. Every run exited 1, asked nothing and left every file unchanged. The text was the same in the first three, and it named the step of the table. An auditor planted 13 faults, and the test caught all of them. REV-017 is a state outside the table.
- **Passed** AC-11: `TestApproveOnlyTheTextShown` passed, and it fails if the comparison after the answer is removed. With the binary I changed the requirements on disk while a question waited, once for the requirements and once for the plan, and then answered `y`. Both runs exited 1, kept the change, wrote no approval and asked to read the record again. An auditor did the same with `requirements edit` and with six other changes. REV-016 is a case that no scenario covers.
- **Passed** AC-12: `TestApprovalBlock` passed. I built 845afea and made 147 calls over the 16 specs of this repository with both binaries. All replies were equal except the one of `faber check`, where the older binary carries the earlier skills. No spec file changed. The same requirements approved with the old operation and with the new command have the same bytes. An auditor found the same for a plan, with `Scope` before `Bound`.

#### Checks

**Revision.** Working-diff on 845afea, after the repairs of EVAL-001.

**Revision and method.** This evaluation covers the uncommitted work on top of 845afea, after the repairs. I worked in a private copy. Its 97 changed and new files have the same digests as in this checkout, and `git diff HEAD` has the digest `270c06f52564e2440e7b2cd3b079af80f8ee72db2b7df76a29bf4a8b6ca6dbc6` in both. Three auditors judged four criteria each and the repairs, in copies of their own. I built the binary, repeated the steps of all eleven earlier findings and of every new one, and tried all twelve criteria again. For a question I used a pseudo-terminal on Linux with Git 2.43.0.

**Focused tests.** I ran 31 tests, those that the plan names for each criterion included. All passed. I then planted eleven faults, one at a time and outside the copy. Eight undo a repair or a part of one, and three break AC-02, AC-10 and AC-11. Each one made the named test fail.

**Requirements.** The scope and the plan are followed. I found no work outside them. FR-05 has gaps in unusual headers (REV-013, REV-014, REV-015), NFR-01 has one for cited research (REV-016), and FR-10 has one for a missing file (REV-017). No criterion covers those states.

**Boundaries.** `.golangci.yml`, `go.mod` and `THIRD_PARTY_NOTICES` have no change. `internal/workspace` is still the only package that runs Git.

**Correctness.** The command compares the digests again under the project lock. No run approved a text that differs from the one that was shown. I made random edits of an approved record and compared the reply with the real difference. No changed line was missing without a warning.

**Security.** A person and a source must now be valid UTF-8, one line and no placeholder. The search in the history ignores exported Git variables, and I checked that with `GIT_DIR` set to another repository. RISK-01 stays as accepted: Faber does not verify the person.

**Tests.** The repairs of REV-001, REV-003, REV-004, REV-006, REV-008, REV-009 and REV-010 each have a test that fails without them. REV-002 is covered by the browser checks. REV-005, REV-007 and REV-011 are wording, which I checked by reading.

**Documentation.** The guides, the CLI reference, ADR 0019 and the skills match the binary, apart from the passages of the CLI reference that REV-012 and REV-015 name.

**Limits.** The terminal check for macOS was not run. Five of the 49 browser checks were run again in this round.

**Reused evidence.** I did not run the whole suite, the linter, the upgrade tests or the fuzz targets. For those I rely on the execution record, which places its last runs after the repairs. It names one failing test, `TestGitFailureCarriesItsReason`, which also fails on 845afea with this version of Git. [EV-009](execution.md#ev-009) [EV-010](execution.md#ev-010) [EV-011](execution.md#ev-011) [EV-012](execution.md#ev-012)

All eleven findings of the first evaluation are resolved. This evaluation adds six MINOR findings, and all six are open. I reproduced each one on the evaluated revision.

**Recommended next steps.**

1. Fix the six MINOR findings or say why one stays. REV-012 and REV-013 are small changes with a clear test.
2. If the code changes again, run the checks of the plan on the final revision and record them.
3. Close FINAL02 with a reference to this evaluation.
4. Run the check at a real macOS terminal that the release guide describes before a release.

This verdict covers the local phase only. Remote CI is still to run on a pull request. The verdict gives no permission to commit, push or release.

### EVAL-003

**The six are resolved, but changed research gets a command that never shows it**

- **Verdict** approved
- **Reviewed** 2026-12-22 on 845afea, uncommitted
- **Limit** The terminal check for macOS was not run.

This review found nothing that blocks integration. No BLOCKER and no MAJOR finding is open, and all twelve criteria pass.

The author repaired the six MINOR findings of the last evaluation. I repeated their steps, and all six are resolved. The repairs broke none of the criteria.

This evaluation adds one MINOR finding. If cited research changes while the question waits, the command rightly records nothing. Its message then names a command that never shows the research.

All reviewers in this round were AI agents separate from the author. This record contains no review by a person. [EVAL-002](#eval-002)

#### Findings

- **Resolved** [REV-012](#rev-012): I repeated the steps. The spaces that FR-02 and NG-01 lost now appear as `\x20\x20` on the removed line, and a tab added at the end appears as `\t`. If the spaces are the only change, the command still says that only the spacing changed. The original fault, planted again, makes `TestApproveShowsChanges` fail. The CLI reference describes the codes. A letter that only changes from its precomposed to its decomposed form still gives two lines that look the same. No change is hidden, and the reference promises nothing else. [EV-016](execution.md#ev-016) [EV-017](execution.md#ev-017)
- **Resolved** [REV-013](#rev-013): I repeated both cases. A second decision below the approved one is now refused with "the header must state one decision", at a terminal, in a complete call and with `--dry-run --json`. The file keeps its bytes. A decision added to an approved plan is listed as a change under Header. Both original faults, planted again, make `TestApproveRefusals` and `TestCompareText` fail. An auditor tried 16 spellings, and none was called spacing. [EV-016](execution.md#ev-016)
- **Resolved** [REV-014](#rev-014): I repeated both cases. With another digest in the Scope line of the plan, the screen now says that the approval is void because the file changed after it, and it lists the line. With `By` changed to Bob and no commit, the screen and the comparison in the JSON name nobody. Both original faults, planted again, make `TestApproveShowsChanges` and `TestApproveSaysWhatItCannotCompare` fail. The `approval` object of the JSON still repeats the header, next to the state `invalid`. [EV-016](execution.md#ev-016)
- **Resolved** [REV-015](#rev-015): I repeated both cases. The shallow clone now says that it is unknown whether the plan had an approval, and names `git fetch --unshallow`. After that fetch it gives the same reply as the full checkout. If the `Gate` and `Bound` lines of the plan are deleted, the approval is called void and both unknowns are named. Without the check for a shallow clone, `TestApproveSaysWhatItCannotCompare` and `TestFindVersionInAShallowClone` fail. Without `Reviewed` and `Scope` as traces, `TestApproveAfterAnEditOfTheApproval` fails. No test notices if only `Reviewed` stops counting, but the binary handles that case for both records. In the shallow clone the row Approval still says "none yet", and the line below it says that this is unknown. [EV-016](execution.md#ev-016) [EV-017](execution.md#ev-017)
- **Resolved** [REV-016](#rev-016): I repeated the steps for both records. A change of cited research while the question waits now exits 1, and the record keeps its bytes. The same holds for a plan if only its scope cites the research. Research that nobody cites does not stop a decision. The original fault, planted in two ways, makes `TestApproveOnlyTheTextShown` fail. The message of the new refusal names the wrong step, which is REV-018. [EV-016](execution.md#ev-016) [EV-017](execution.md#ev-017)
- **Resolved** [REV-017](#rev-017): I repeated the steps. The refusal now says that `requirements.md` is missing under `plan.md` and has to be restored, in a pipe, at a terminal and with `--json`. After the file was restored, the plan could be approved. The original fault, planted again, makes `TestApproveRefusals` fail. [EV-016](execution.md#ev-016)

##### REV-018

**The refusal for changed research names a command that never shows it**

- **Severity** minor
- **Where** The loop over `report.basis` in `recordApproval`, `internal/cli/approve.go:305`. The repair of REV-016 added this case.

**Steps** Write a recognized `research.md` with REF-01 and cite it in NFR-01 of complete, pending requirements. Run `faber approve <id>` at a terminal. While the question waits, change "Use the server clock." to "Never use the server clock." in the research. Answer `y`. Then run the command that the message names. Repeat with a plan.

**Observed** The first run exits 1 and writes nothing, which is right. It says "research.md changed after it was shown. Nothing was recorded. Read it again with `faber approve <id>`". The screen never showed or named `research.md`. The second run prints the same screen with the same digest, and neither its text nor its JSON names the research. A second `y` records the approval with exit 0. A person who follows the message never sees what changed.

**Expected** FR-10: each refusal names the next step. Here the next step is to read the research and then to decide. The CLI reference also says that the digest does not cover cited research, so the person has to read it separately.

- **Fix** Use another sentence for the research, such as "research.md, which this decision rests on, changed while the question waited. Nothing was recorded. Read it with `faber research show <id>`, then run `faber approve <id>` again". Check that command in the two research cases of `TestApproveOnlyTheTextShown`.

#### Criteria

- **Passed** AC-01: `TestApproveScopeAndPlan` passed. With the binary at a pseudo-terminal, one `y` recorded the requirements with Ana Lima, 2026-12-22, `Answered at a terminal` and the digest of the file before the run. `plan new` then opened the plan. A second `y` recorded the plan with the digest of the approved requirements, and `execution new --dry-run` exited 0, also with a binary of 845afea. Neither run asked for JSON or a digest. An auditor planted two faults, and the test caught both.
- **Passed** AC-02: `TestApproveAnswers` passed. With the binary, `y`, `YES` and `Yes` between spaces were recorded with exit 0. `n`, `yep`, `yes please`, Enter alone, Ctrl+D, Ctrl+C, `y` followed by Ctrl+D or Ctrl+C, and `y` on the second line all exited 1, and no file changed. An auditor sent 21 answers with the same outcome. A planted fault that accepts every word that starts with `y` made the test fail.
- **Passed** AC-03: `TestApproveNamesThePerson` and `TestApproveHelp` passed. With the binary, the question named Ana Lima from Git. With Build agent in Git it named Ana Lima from `--by`, also together with `--source` and the current `--expect`. Without a name it exited 64, asked for `--by` and wrote nothing. The question and the help say that Faber records the decision and does not verify the person. An auditor planted five faults, and the tests caught all of them.
- **Passed** AC-04: `TestApproveOutsideATerminal` and `TestApproveAPlanWithItsScope` passed. With the binary I ran all eight rows and got the codes of the table. No run asked, and only the two complete calls with the current digest changed a file. The printed command named neither Build agent nor `Answered at a terminal`, and unchanged it exited 64. The plan without `--requirements` exited 64. After the scope was edited and approved again, the complete command exited 1 with the current digest and left `plan.md` as it was. A planted fault that accepts an old digest made the test fail, and an auditor planted seven more that were caught.
- **Passed** AC-05: `TestApproveShowsTheDecision` passed. With the binary I ran the three scenarios. The scope showed the path, the short digest, the counts, Q-01, AMD-01 and FR-02. The plan showed its counts and the unanswered Q-02. With `--dry-run` a pipe and a terminal gave the same text with FR-01 before and after, asked nothing and wrote nothing. A complete plan with two milestones has at least six items, so the test counts six and not five, as the execution record says. An auditor planted four faults, and the test caught all of them.
- **Passed** AC-06: `TestApproveShowsChanges`, `TestApproveSaysWhatItCannotCompare`, `TestApproveAfterAnEditOfTheApproval`, `TestApproveAfterAnAmendment` and `TestCompareText` passed. With the binary, every edit of the first scenario appeared before and after under its declaration, section or header. One blank line at the end was called spacing. FR-01 changed under a plan and was shown, without an approval block as a change. Without the text in Git the screen said so. In my random edits and in those of an auditor, every reply listed each changed declaration, named a change of spacing as such, or said that the change is unknown.
- **Passed** AC-07: `TestApproveFromEveryState` passed. With the binary I started from a decision written by hand, a changed word in the requirements and in the plan, a new criterion, and a rule with an unconfirmed amendment. Each was approved. The earlier approvals and the sentence written by hand stayed in the file, and the amendment stayed pending with the original FR-02. For the new criterion the hint and the next run named AC-04 and `faber plan check`. An auditor answered `y` from all nine rows. A planted fault that drops the sentence written by hand made the test fail.
- **Passed** AC-08: `TestApproveIgnoresAWrongDate` passed. I recorded an approval dated 2030-01-01 with a binary of 845afea. The plan was then approved with 2026-12-22, and `execution new --dry-run` exited 0. After an edit by hand the same requirements were approved again with 2026-12-22 below the earlier date. An auditor planted two faults that compare dates, and the test caught both.
- **Passed** AC-09: `TestApproveIsTheCommand`, `TestApproveOperationIsGone`, `TestNoPageApprovesInJSON`, `TestDocumentedWorkflow`, `TestInstalledSkillCommands`, `TestGuidesShowTheQuestion` and `TestDocumentedEdit` passed. With the binary, `capabilities` lists `approve`, and none of the 186 rows of `authoring.operations` has that action. `requirements edit` and `plan edit` refused the operation with exit 64, named `faber approve` and wrote nothing. `plan new` and `execution new` name the command. An auditor broke a printed call in a guide and in a skill and added an approval in JSON to a page, and each made its test fail.
- **Passed** AC-10: `TestApproveRefusals` passed. With the binary I ran the states of the table, requirements that are missing under a plan, and a spec without any record. Each ran in a pipe, at a terminal, with `--dry-run`, with `--json` and with unusable options. Every run exited 1, asked nothing and left every file unchanged. The text did not depend on the options, and it named the step of the table. An auditor did the same with 22 states.
- **Passed** AC-11: `TestApproveOnlyTheTextShown` passed. With the binary I changed the requirements on disk while a question waited, once for the requirements and once for the plan, and then answered `y`. Both runs exited 1, kept the change, wrote no approval and asked to read the record again. An auditor made about 40 different changes, `requirements edit` included, with the outcome that the criterion asks for. The auditor also planted three faults in the comparison, and the test caught all of them.
- **Passed** AC-12: `TestApprovalBlock` passed. I built 845afea and made 161 calls over the 16 specs of this repository with both binaries. All replies were equal except the one of `faber check`, where the older binary carries the earlier skills. No spec file changed. The same requirements and the same plan, approved with the old operation and with the new command, have the same bytes, with LF and with CRLF. The block has the fields in the order of the criterion, with `Scope` before `Bound` in a plan.

#### Checks

**Revision.** Working-diff on 845afea, after the repairs of EVAL-002.

**Revision and method.** This evaluation covers the uncommitted work on top of 845afea, after the repairs of the last evaluation. I worked in a private copy. Its 97 changed and new files have the same digests as in this checkout, and `git diff HEAD` has the digest `505036e739ca6573a4efb6ecbf3706b8062e7563b49dd82f1d887985c17579bd` in both. The binary built from the copy is byte for byte the one in this checkout. Three auditors judged four criteria each and the repairs, in copies of their own. I repeated the steps of all six earlier findings and of the new one, and I tried all twelve criteria again. For a question I used a pseudo-terminal on Linux with Git 2.43.0. Each result in section 3 comes from this round.

**Focused tests.** I ran 37 tests, those that the plan names for each criterion included. All passed. I then planted 14 faults, one at a time and outside the copy. Ten undo a repair or a part of one, and three break AC-02, AC-04 and AC-07. Those 13 made the named test fail. The other one is described under REV-015.

**Requirements.** The scope and the plan are followed. I found no work outside them. The gaps that the last evaluation named in FR-05, FR-10 and NFR-01 are closed. FR-10 has one new gap in the refusal of REV-018.

**Boundaries.** `.golangci.yml`, `go.mod`, `go.sum` and `THIRD_PARTY_NOTICES` have no change. `internal/workspace` is still the only package that runs Git.

**Correctness.** The command compares the record, the scope and the cited research again under the project lock. No run approved a text that differs from the one that was shown. I made about 870 random edits of an approved record. The check accepted 385 of them, and no changed line was missing without a warning. An auditor did the same with about 91,000 edits and found one kind of line that is left out. It is a digest changed by hand inside an amendment entry that Faber wrote, and FR-05 does not count those entries as changes.

**Security.** The new search for a shallow clone uses the same guarded call of Git as before and never fetches. RISK-01 stays as accepted: Faber does not verify the person.

**Tests.** Each of the six repairs has a test that fails without it. The test for the research cases expects the first half of the message of REV-018, so it has to change with the fix.

**Documentation.** The CLI reference and the troubleshooting page describe the codes at the end of a line, the shallow clone and the cited research. They match the binary. The checks for links, managed files and examples passed.

**Limits.** The terminal check for macOS was not run. Nobody ran the browser checks again in this round. Their script and the interface did not change after the last evaluation.

**Reused evidence.** I did not run the whole suite, the linter, the upgrade tests, the browser checks or the fuzz targets. For those I rely on the execution record, which places its last runs after the repairs. It names one failing test, `TestGitFailureCarriesItsReason`, which also fails on 845afea with this version of Git. [EV-016](execution.md#ev-016) [EV-017](execution.md#ev-017) [EV-018](execution.md#ev-018)

All six findings of the last evaluation are resolved. This evaluation adds one MINOR finding, and it is open. Two auditors reported it, and I reproduced it on the evaluated revision.

**Recommended next steps.**

1. Fix REV-018 or say why it stays. It is one sentence and one test.
2. If the code changes again, run the checks of the plan on the final revision and record them.
3. Close FINAL02 with a reference to this evaluation.
4. Run the check at a real macOS terminal that the release guide describes before a release.

This verdict covers the local phase only. Remote CI is still to run on a pull request. The verdict gives no permission to commit, push or release.

### EVAL-004

**That command is right now, but two changes at once name only the record**

- **Verdict** approved
- **Reviewed** 2026-12-22 on 845afea, uncommitted
- **Limit** The terminal check for macOS was not run.

This review found nothing that blocks integration. No BLOCKER and no MAJOR finding is open, and all twelve criteria pass.

The author repaired REV-018, the one finding that was open, and added two test cases. I repeated its steps, and it is resolved. Nothing else changed in the product.

This evaluation adds one MINOR finding. If the record and the cited research both change while the question waits, the command rightly records nothing. Its message then names only the record.

An AI agent separate from the author made this review. This record contains no review by a person. [EVAL-003](#eval-003)

#### Findings

- **Resolved** [REV-018](#rev-018): I repeated the steps at a pseudo-terminal, for the requirements and for a plan, inside the project and with `-C` from another directory. A binary of the last revision still gave the old message. Now each run exits 1, writes nothing and says that `research.md` changed and which record rests on it. It names `faber research show` and then `faber approve`, with the project if the caller used `-C`, also for a path with a space and a quotation mark. I ran both commands as printed. The first shows the changed sentence, and the second asks again. A complete call gives the same message if the research changes while it runs, also with `--json`. If the research was removed, the first command says that the spec has no research record, and the second names the unknown source and `faber requirements check`. The original fault, planted again, makes `TestApproveOnlyTheTextShown` fail for both records. [EV-021](execution.md#ev-021)

##### REV-019

**The refusal names only the record when the cited research changed with it**

- **Severity** minor
- **Where** The loop over `report.basis` in `recordApproval`, `internal/cli/approve.go:303`. It stops at the first record that changed, and the research always comes last.

**Steps** Write a recognized `research.md` with REF-01 and cite it in NFR-01 of complete, pending requirements. Run `faber approve <id>` at a terminal. While the question waits, change NFR-01 in the requirements and "Use the server clock." to "Never use the server clock." in the research. Answer `y`. Run the command that the message names and answer `y` again. Repeat with a plan, and change `plan.md` and the research.

**Observed** The first run exits 1 and writes nothing, which is right. It says "requirements.md changed after it was shown. Nothing was recorded. Read it again with `faber approve <id>`", or the same about `plan.md`. The research is not mentioned. The second run records the approval with exit 0, and its screen does not name the research either. If the requirements and the research change under a waiting plan, both next runs also record without a word about the research.

**Expected** FR-10: each refusal names the next step. When the research is the only change, the message now sends the person to it. It should do so too when the record changed at the same time, as after an agent edits both.

- **Fix** Look at every record before the refusal. If the research is among those that changed, add "research.md changed too. Read it with `faber research show <id>`". Add a case to `TestApproveOnlyTheTextShown` that changes both files.

#### Criteria

- **Passed** AC-01: `TestApproveScopeAndPlan` passed in this round. The code behind this criterion is the same as in the last evaluation, so its runs with the binary still apply. [EVAL-003](#eval-003)
- **Passed** AC-02: `TestApproveAnswers` passed in this round. The code behind this criterion is the same as in the last evaluation, so its runs with the binary still apply. [EVAL-003](#eval-003)
- **Passed** AC-03: `TestApproveNamesThePerson` and `TestApproveHelp` passed in this round. The code behind this criterion is the same as in the last evaluation, so its runs with the binary still apply. [EVAL-003](#eval-003)
- **Passed** AC-04: `TestApproveOutsideATerminal` and `TestApproveAPlanWithItsScope` passed in this round. The code behind this criterion is the same as in the last evaluation, so its runs with the binary still apply. [EVAL-003](#eval-003)
- **Passed** AC-05: `TestApproveShowsTheDecision` passed in this round. The code behind this criterion is the same as in the last evaluation, so its runs with the binary still apply. [EVAL-003](#eval-003)
- **Passed** AC-06: `TestApproveShowsChanges`, `TestApproveSaysWhatItCannotCompare`, `TestApproveAfterAnEditOfTheApproval`, `TestApproveAfterAnAmendment` and `TestCompareText` passed. The difference adds two test cases and changes no code here. With the binary I repeated both cases. A scope that keeps `Reviewed` without `Gate` and `Bound`, and a plan that keeps only `Scope` of its three digests, are both called void, and the screen says that the change is unknown. I also kept each single line of an approval, in the file and in a commit. Every line with a gate or a digest gave the same warning. The other scenarios rest on the last evaluation. [EVAL-003](#eval-003)
- **Passed** AC-07: `TestApproveFromEveryState` passed in this round. The code behind this criterion is the same as in the last evaluation, so its runs with the binary still apply. [EVAL-003](#eval-003)
- **Passed** AC-08: `TestApproveIgnoresAWrongDate` passed in this round. The code behind this criterion is the same as in the last evaluation, so its runs with the binary still apply. [EVAL-003](#eval-003)
- **Passed** AC-09: `TestApproveIsTheCommand`, `TestApproveOperationIsGone`, `TestNoPageApprovesInJSON`, `TestDocumentedWorkflow`, `TestInstalledSkillCommands`, `TestGuidesShowTheQuestion` and `TestDocumentedEdit` passed in this round. No page and no skill differs. The code behind this criterion is the same as in the last evaluation, so its runs with the binary still apply. [EVAL-003](#eval-003)
- **Passed** AC-10: `TestApproveRefusals` passed. With the binary I ran every state of the table, a plan whose requirements are missing and a spec without any record. Each ran in a pipe and at a terminal with seven sets of options, `--dry-run`, `--json` and unusable values included. All 140 runs exited 1, asked nothing and left every file unchanged. For one state the text was always the same, and for the states of the table it named the step of the table.
- **Passed** AC-11: `TestApproveOnlyTheTextShown` passed. With the binary, `requirements edit` published a change while the question about the requirements waited. After `y` the run exited 1, the change stayed, no approval was written, and the message asked to read the record again. A change on disk gave the same result for the requirements and for a waiting plan, and `plan.md` kept its bytes. Changed research stops the decision too. REV-019 is about the message when both change.
- **Passed** AC-12: `TestApprovalBlock` passed. I built 845afea and ran `status` and the check of each record for the 16 specs of this repository with both binaries. The 96 replies were equal. The code that writes the block is the same as in the last evaluation. [EVAL-003](#eval-003)

#### Checks

**Revision.** Working-diff on 845afea, after the repair of EVAL-003.

**Revision and method.** This evaluation covers the uncommitted work on top of 845afea, after the repair of REV-018. I worked in a private copy. Its 97 changed and new files have the same digests as in this checkout, and the binary built from it is byte for byte the one in this checkout.

**What changed.** I compared the copy with the revision that the last evaluation approved. Five files differ: `internal/cli/approve.go`, `internal/cli/approve_linux_test.go`, `internal/cli/approve_test.go`, `execution.md` and `review.md`. In `approve.go` only the refusal after a changed record differs. `execution.md` gains four events, and `review.md` gains the last evaluation and its index. No file was added or removed, and no mode changed. `git diff HEAD` has the digest that the last evaluation names. It covers only the files that Git tracks, so for the new files I rely on the copy I was given.

**Focused tests.** I ran the 24 tests that the plan and the last evaluation name for the criteria, and two more on early answers and shallow clones. All 26 passed with the race detector.

**Requirements.** I found no work outside the scope and the plan. The gap in FR-10 that REV-018 named is closed. A smaller one in the same place is REV-019.

**Boundaries.** The import rules, the modules and the notices have no change.

**Correctness.** At a pseudo-terminal I made 17 different changes to the cited research while a question waited, for the requirements and for a plan. For example, I removed the file, replaced it with a directory, a link or a pipe, damaged it, emptied it and made it very large. One of them also changed the requirements, and one moved the whole spec. All 34 runs exited 1, and none recorded an approval. I worked as root, so I could not try a file without read permission.

**Security.** The difference adds no input, no file access and no call of Git.

**Tests.** I planted the original fault of REV-018 and four variants of it, and `TestApproveOnlyTheTextShown` caught all five. I also removed `Reviewed` and then `Scope` from each of the two patterns that find what is left of an approval. The new cases caught three of these four faults. No test notices if `Reviewed` stops counting in a committed version only. The binary handles that case, so I report it here and not as a finding.

**Documentation.** The CLI reference already says that a change of cited research stops the decision, and that the digest does not cover the research. No page quotes the message that changed.

**Reused evidence.** I did not run the whole suite, the linter, the upgrade tests, the browser checks or the fuzz targets. For those I rely on the execution record, which places its last runs after the repair. It names one failing test, `TestGitFailureCarriesItsReason`, which also fails on 845afea with this version of Git. The terminal check for macOS was not run. [EV-021](execution.md#ev-021) [EV-022](execution.md#ev-022)

The one open finding of the last evaluation is resolved. This evaluation adds one MINOR finding, and it is open. I reproduced it on the evaluated revision.

**Recommended next steps.**

1. Fix REV-019 or say why it stays. It is one message and one test.
2. If the code changes again, run the checks of the plan on the final revision and record them.
3. Close FINAL02 with a reference to this evaluation.
4. Run the check at a real macOS terminal that the release guide describes before a release.

This verdict covers the local phase only. Remote CI is still to run on a pull request. The verdict gives no permission to commit, push or release.

### EVAL-005

**A partial clone no longer reads as a history without the approval**

- **Verdict** approved
- **Reviewed** 2026-12-22 on c571309
- **Limit** The terminal check for macOS was not run.
- **Limit** I did not look at remote CI.

<!-- faber:reviewed content sha256:f7dc62744d21b01a1e5f91375434a7546e95f47436648fb931577dffcdb37d24 -->

This review found nothing that blocks integration. No BLOCKER and no MAJOR finding is open, and all twelve criteria pass.

The change repairs the failure that CI found after the last evaluation. A partial clone, or a checkout that lost one object, no longer reads as a history without the approved text. Now `faber approve` calls the comparison unknown and gives the reason. I tried this with Git 2.43.0 and with Git 2.56.1, the version of CI.

REV-019 is still open, because the owner has not decided on it. This evaluation adds one MINOR finding, a gap in the tests of the repair.

An AI agent separate from the author made this review. This record contains no review by a person. [EVAL-004](#eval-004) [EV-024](execution.md#ev-024)

#### Findings

- **Open** [REV-019](#rev-019): The owner has not decided on it, and the code is the same. I repeated the steps for the requirements at a pseudo-terminal. The refusal still names only `requirements.md`, and the next run records the approval without a word about the changed research. It stays MINOR. [EVAL-004](#eval-004)

##### REV-020

**No test runs the new check in a project below the top of the repository**

- **Severity** minor
- **Where** `TestFindVersionWithoutOneObject` in `internal/workspace/history_test.go:233`, for `absent` in `internal/workspace/history.go:88`.

**Steps** In `absent`, replace `commit+":./"+path` with `commit+":"+path`. Run the tests that match `^TestFindVersion` in `internal/workspace`. Then build that code, put a project in the directory `app` of a repository, commit an approved text and one edit, remove the object of the approved text and run `faber approve <id> --dry-run`.

**Observed** All eight tests pass with both versions of Git. The binary with the fault says that Git does not have the approved text, which is the false answer that this change repairs. The code under review gives the right answer there, so only the test is missing. Three more faults also pass every test: ask only about the last version without a text, take a failed `git rev-parse` for a deleted file, and skip the check for a shallow clone after a deletion.

**Expected** A test fails when the new check looks in the wrong place. `TestFindVersion` already does this for the search itself, with a project in a subdirectory.

- **Fix** Run `TestFindVersionWithoutOneObject` in a directory below the top of the repository. Add a history whose gap is newer than the commit that deleted the file. I tried both additions. They pass on this code and catch two of the four faults. The other two need a `git` that fails for this call and a shallow clone where a commit deleted the file.

#### Criteria

- **Passed** AC-01: `TestApproveScopeAndPlan` passed in this round. The code behind this criterion is the same as in the last evaluation, so its runs with the binary still apply. [EVAL-004](#eval-004)
- **Passed** AC-02: `TestApproveAnswers` passed in this round. The code behind this criterion is the same as in the last evaluation, so its runs with the binary still apply. [EVAL-004](#eval-004)
- **Passed** AC-03: `TestApproveNamesThePerson` and `TestApproveHelp` passed in this round. The code behind this criterion is the same as in the last evaluation, so its runs with the binary still apply. [EVAL-004](#eval-004)
- **Passed** AC-04: `TestApproveOutsideATerminal` and `TestApproveAPlanWithItsScope` passed in this round. The code behind this criterion is the same as in the last evaluation, so its runs with the binary still apply. [EVAL-004](#eval-004)
- **Passed** AC-05: `TestApproveShowsTheDecision` passed in this round. The code behind this criterion is the same as in the last evaluation, so its runs with the binary still apply. [EVAL-004](#eval-004)
- **Passed** AC-06: `TestApproveShowsChanges`, `TestApproveSaysWhatItCannotCompare`, `TestApproveAfterAnEditOfTheApproval`, `TestApproveAfterAnAmendment` and `TestCompareText` passed, and the first three also with Git 2.43.0. With the binary and both versions of Git I repeated the four scenarios. Each edited line appeared before and after under its declaration, section or header. One blank line gave the message about spacing. A plan with a changed scope showed FR-01 before and after, and no approval block as a change. An approved text that was never committed gave the message that Git does not have it. In a partial clone the screen now says that the change is unknown. After the fetch it showed the changed line, and the answer `y` at a pseudo-terminal recorded the approval. Section 2 has the other clones. [EV-027](execution.md#ev-027) [EVAL-004](#eval-004)
- **Passed** AC-07: `TestApproveFromEveryState` passed in this round. The code behind this criterion is the same as in the last evaluation, so its runs with the binary still apply. [EVAL-004](#eval-004)
- **Passed** AC-08: `TestApproveIgnoresAWrongDate` passed in this round. The code behind this criterion is the same as in the last evaluation, so its runs with the binary still apply. [EVAL-004](#eval-004)
- **Passed** AC-09: `TestApproveIsTheCommand`, `TestApproveOperationIsGone`, `TestNoPageApprovesInJSON`, `TestDocumentedWorkflow`, `TestInstalledSkillCommands`, `TestGuidesShowTheQuestion` and `TestDocumentedEdit` passed in this round, also on the two changed pages. No skill changed. The code behind this criterion is the same as in the last evaluation, so its runs with the binary still apply. [EVAL-004](#eval-004)
- **Passed** AC-10: `TestApproveRefusals` passed in this round. The code behind this criterion is the same as in the last evaluation, so its runs with the binary still apply. [EVAL-004](#eval-004)
- **Passed** AC-11: `TestApproveOnlyTheTextShown` passed in this round. With the binary I changed the requirements and the cited research while the question waited. After `y` the run exited 1 and wrote nothing. REV-019 is about its message. The code behind this criterion is the same as in the last evaluation, so its other runs still apply. [EVAL-004](#eval-004)
- **Passed** AC-12: `TestApprovalBlock` passed in this round. The code that checks a record and the code that writes the block are the same as in the last evaluation, so its comparison of the 16 specs still applies. The author repeated that comparison on this change with the same result. [EV-029](execution.md#ev-029) [EVAL-004](#eval-004)

#### Checks

**Revision and method.** This evaluation covers commit c5713095bd3c0676890cc3f9d3ddd9505ec87108, whose parent is 8f56df8. I worked in a private clone and built the binary there. For files that main already had, the diff between 845afea and 8f56df8 has the digest that the last two evaluations report. For the files that are new since main, I rely on the task, which says that 8f56df8 is the approved revision.

**What changed.** Five files differ from 8f56df8: `internal/workspace/history.go`, `internal/workspace/history_test.go`, `docs/reference/cli.md`, `docs/guides/troubleshooting.md` and `execution.md`. No other code, skill, script or setting changed.

**Requirements.** The repair stays inside FR-05. It restores the promise that the command says so when it cannot compare.

**Boundaries.** `internal/workspace` is still the only package that runs Git. The new call is `git rev-parse`, with fixed options and the same path as before. No import, module or notice changed.

**Correctness.** I ran the binary with both versions of Git and `file://` remotes. A full clone finds the approved text. Clones with `--filter=blob:none`, with `--filter=tree:0`, with `--depth`, and with both a filter and a depth call the comparison unknown and give a reason. After the command in the message or on the troubleshooting page, each of them showed the right lines. If the newest version is the approved one, a clone with `--filter=blob:none` finds it without any fetch.

I also built seven histories. They cover plain edits, a file that was deleted and added again, a merge where one side lacks the file, a merge that dropped the approved side, a project in a subdirectory, a removed approval and a record that was never approved. I took away each of their 322 objects in turn, with both versions of Git. Each of the 644 runs gave the answer of the complete history or called it unknown. None was false. A history with 90 versions after the approval also gave the right answers, with an object missing in each of its three batches.

Three limits remain, and none makes the screen say something false:

- A clone that is both shallow and partial can need three commands if the reader follows the messages one by one. In the order of the troubleshooting page, two are enough.
- The command in the message brings nothing back if the checkout has no remote, or if the remote no longer has the branch. The comparison then stays unknown.
- If the approved text is not found, each commit that deleted the file costs 2 to 3 ms. With 500 such commits the command took 1.0 s with Git 2.43.0 and 1.6 s with Git 2.56.1. With 2000 it took 3.6 s and 6.2 s. A spec has very few such commits.

**Security.** The change adds no input and no write. I counted the objects of six kinds of clone before and after a run. The search fetched nothing by itself.

**Tests.** The eight `TestFindVersion` tests pass with both versions of Git. `TestGitFailureCarriesItsReason` passes with Git 2.56.1 and fails with Git 2.43.0, as before. The earlier code, put back, makes two of the eight fail with Git 2.43.0 and three with Git 2.56.1. I planted eleven more faults in the new lines. Seven were caught, and four passed every test, see REV-020.

**Documentation.** Both pages match the binary. They name the shallow and the partial clone, and I ran both commands as printed. In a partial clone, Git 2.43.0 stops with an error of its own. So does Git 2.56.1 in a clone with `--filter=tree:0`. Those messages name no command, and the page has it.

**Reused evidence.** I did not run the whole suite, the linter, the upgrade tests, the browser checks or the fuzz targets. For those I rely on the execution record, which places its last runs on this change with Git 2.56.1. The terminal check for macOS was not run. I did not look at remote CI. [EV-027](execution.md#ev-027) [EV-028](execution.md#ev-028) [EV-029](execution.md#ev-029)

One finding of the last evaluation is still open. This evaluation adds one MINOR finding, and it is open. I reproduced both on the evaluated revision.

**Recommended next steps.**

1. Decide on REV-019. Fix it or say why it stays.
2. Add the tests that REV-020 names, or say why they stay out.
3. Close FINAL02 with a reference to this evaluation.
4. See that Fast CI Gate passes on this commit before a merge.
5. Run the check at a real macOS terminal that the release guide describes before a release.

This verdict covers the local phase only. It gives no permission to commit, push, merge or release.

### EVAL-006

**The refusal names every changed file, but a first approval gets a screen without the text**

- **Verdict** approved
- **Reviewed** 2026-12-22 on fb0c797
- **Limit** The question at a macOS terminal was not run.
- **Limit** I did not look at remote CI.

<!-- faber:reviewed content sha256:d32a42a5848e7bc16afd98a4ae90408ac696e31ed73ffd42c55ba7d11663263e -->

This review found nothing that blocks integration. All twelve criteria pass, and no BLOCKER and no MAJOR finding is open.

Both open findings of the last evaluation are resolved. If records change while the question waits, the refusal now names every changed file that the decision rests on. If the research is one of them, it also names the command that shows it. The new tests catch the four faults that passed every test before.

This evaluation adds one MINOR finding. For a first approval, the refusal says that `faber approve` shows the new text, and that screen has no text.

An AI agent separate from the author made this review. This record contains no review by a person. [EVAL-005](#eval-005)

#### Findings

- **Resolved** [REV-019](#rev-019): I repeated the steps at a pseudo-terminal. After a change of the requirements and the research, the run exits 1, writes nothing and says that `requirements.md and research.md changed`. For a plan it names `plan.md` and the other changed records. It sends the person to `faber research show` and then to `faber approve`, with the project if the caller used `-C`. Both commands worked as printed, and the first shows the changed sentence. All combinations of changed records, removed research and complete calls gave the right names, see section 2. The original fault, planted again, makes `TestApproveOnlyTheTextShown` fail. The command reference describes the new message. [EV-038](execution.md#ev-038) [EV-039](execution.md#ev-039)
- **Resolved** [REV-020](#rev-020): I planted the four faults through `go test -overlay` and ran the tests that match `^TestFindVersion`. A path from the top of the repository fails `TestFindVersionWithoutOneObject` and `TestFindVersionThatFails`. A question only about the last version without a text fails `TestFindVersionWithoutOneObject`. A failed `git rev-parse` taken for a deleted file fails `TestFindVersionThatFails`. No check for a shallow clone after a deletion fails `TestFindVersionInAShallowClone`. The results are the same with Git 2.43.0. Without a fault all of these tests pass with both versions. `internal/workspace/history.go` did not change. [EV-033](execution.md#ev-033)

##### REV-021

**For a first approval the refusal names a screen without the new text**

- **Severity** minor
- **Where** The words "Read the new text with `faber approve <id>`" in `unchanged`, `internal/cli/approve.go:313`, and the comment above that function.

**Steps** Take complete requirements that never had an approval. Run `faber approve <id>` at a terminal. While the question waits, change NFR-01 from "Read one clock." to "Never read one clock." and answer `y`. Run the command that the message names. Repeat with a plan that never had an approval.

**Observed** The first run exits 1 and writes nothing, which is right. It says "requirements.md changed before the decision was recorded. Nothing was recorded. Read the new text with `faber approve <id>`". The screen of that command shows the path, the start of the digest, the counts and the open points. It shows no text of the record. Here only the digest differs from the first screen, and `y` records the approval. The plan gives the same result. If the record had an approval and Git has the approved text, the screen shows the changed lines, and the words are true. The earlier words, "Read it again with `faber approve <id>`", had the same fault.

**Expected** FR-10: each refusal names the next step. The message says where the person can read the new text, as it now does for the research.

- **Fix** Name `faber requirements show <id>` or `faber plan show <id>` for the record that waits, and then `faber approve <id>`. I ran both commands, and each prints the whole file. Another way is to ask the person to read the named files again and then to run `faber approve <id>`. Correct the comment too.

#### Criteria

- **Passed** AC-01: `TestApproveScopeAndPlan` passed in this round. The code behind this criterion is the same as in the last evaluation, so the proof given there still applies. [EVAL-005](#eval-005)
- **Passed** AC-02: `TestApproveAnswers` passed in this round. The code behind this criterion is the same as in the last evaluation, so the proof given there still applies. [EVAL-005](#eval-005)
- **Passed** AC-03: `TestApproveNamesThePerson` and `TestApproveHelp` passed in this round. The code behind this criterion is the same as in the last evaluation, so the proof given there still applies. [EVAL-005](#eval-005)
- **Passed** AC-04: `TestApproveOutsideATerminal` and `TestApproveAPlanWithItsScope` passed in this round. The code behind this criterion is the same as in the last evaluation, so the proof given there still applies. [EVAL-005](#eval-005)
- **Passed** AC-05: `TestApproveShowsTheDecision` passed in this round. The code behind this criterion is the same as in the last evaluation, so the proof given there still applies. [EVAL-005](#eval-005)
- **Passed** AC-06: `TestApproveShowsChanges`, `TestApproveSaysWhatItCannotCompare`, `TestApproveAfterAnEditOfTheApproval`, `TestApproveAfterAnAmendment` and `TestCompareText` passed in this round. The code behind this criterion is the same as in the last evaluation, so the proof given there still applies. The tests of the search in Git are stronger now, see REV-020. [EVAL-005](#eval-005)
- **Passed** AC-07: `TestApproveFromEveryState` passed in this round. The code behind this criterion is the same as in the last evaluation, so the proof given there still applies. [EVAL-005](#eval-005)
- **Passed** AC-08: `TestApproveIgnoresAWrongDate` passed in this round. The code behind this criterion is the same as in the last evaluation, so the proof given there still applies. [EVAL-005](#eval-005)
- **Passed** AC-09: `TestApproveIsTheCommand`, `TestApproveOperationIsGone`, `TestNoPageApprovesInJSON`, `TestDocumentedWorkflow`, `TestInstalledSkillCommands`, `TestGuidesShowTheQuestion` and `TestDocumentedEdit` passed in this round. The code behind this criterion is the same as in the last evaluation, so the proof given there still applies. No guide and no skill changed. [EVAL-005](#eval-005)
- **Passed** AC-10: `TestApproveRefusals` passed in this round. The code behind this criterion is the same as in the last evaluation, so the proof given there still applies. [EVAL-005](#eval-005)
- **Passed** AC-11: `TestApproveOnlyTheTextShown` passed in this round, with its 9 cases. I also ran both scenarios with the binary at a pseudo-terminal, inside the project and with `-C`. In the first, `faber requirements edit` published a change to NFR-01 while the question waited. After `y` the run exited 1, the published change stayed, and the file had no approval. The message says that `requirements.md` changed and asks the person to read the new text. In the second, the requirements changed on disk while the plan waited. After `y` the run exited 1, and `plan.md` kept its bytes. Section 2 has the other combinations. [EV-038](execution.md#ev-038)
- **Passed** AC-12: `TestApprovalBlock` passed in this round. The code that checks a record and the code that writes the block are the same as in the last evaluation, so its proof still applies. The author repeated the comparison of all specs on this change with the same result. [EV-040](execution.md#ev-040) [EVAL-005](#eval-005)

#### Checks

**Revision and method.** This evaluation covers commit fb0c797d8169fa5d620eebac331002c1cab1645f. I worked in a private clone, built the binary there and used Git 2.56.1, the version of CI.

**What changed.** Six files differ from c571309, the revision of the last evaluation: `internal/cli/approve.go`, `internal/cli/approve_linux_test.go`, `internal/workspace/history_test.go`, `docs/reference/cli.md`, `execution.md` and `review.md`. In the product code only one step changed. It is the comparison of the records after the answer, which is now the function `unchanged`. If no record changed, it goes on as before.

**Requirements.** The repair stays inside FR-10 and NFR-01. It adds no option and no output other than the text of one refusal.

**Boundaries.** No import, module, notice or lint setting changed.

**Correctness.** I ran the binary at a real pseudo-terminal, for the requirements and for a plan. Both cited research.

- I changed every combination of the three records while the question waited. I did this inside the project, and with `-C` from another directory for a path with spaces and a quotation mark. That made 32 runs. In 26 of them a record under the decision changed. Each one exited 1, wrote nothing, named exactly the changed files and named the right commands with the project. I ran those commands as printed. In the other 6 runs nothing under the decision changed, and the approval was recorded.
- I removed or replaced records in 24 more runs: a removed file, an empty file, another format, a NUL byte, a directory, a symbolic link and a new file with the same bytes. Nothing was recorded unless the bytes were the same. For a directory and for a symbolic link the message names the file and the reason.
- I ran complete calls with `--expect`, `--by` and `--source` in 56 runs. A `git` of my own changed the files in the middle of each run. The results were the same, as text and with `--json`, with and without `-C`.

Three limits remain, and none records a wrong approval:

- For a removed file the message also says that it changed and tells the person to read it. The commands that it names then say that the file is missing.
- If an edit adds the first citation of the research while the question waits, the message names only the record.
- If an edit removes the citation, the message still sends the person to the research, because the text that was shown cited it.

**Security.** The change adds no input, no write and no new process.

**Tests.** I put the loop of c571309 back, and `TestApproveOnlyTheTextShown` failed in 8 of its 9 cases. With the new words and a stop at the first changed record, 4 cases failed. Five more faults in the new lines were caught too. The four faults of REV-020 each made a test fail.

**Documentation.** `docs/reference/cli.md` matches the binary. The two new sentences are true for every combination above. No other page and no skill quotes the old message. `TestDocsReferences` and `TestDocsSidebar` passed.

**Reused evidence.** I did not run the whole suite, the linter, the upgrade tests, the browser checks or the fuzz targets. For those I rely on the execution record. It places its last run on the working diff before this commit. The question at a macOS terminal was not run. I did not look at remote CI. [EV-033](execution.md#ev-033) [EV-038](execution.md#ev-038) [EV-039](execution.md#ev-039) [EV-040](execution.md#ev-040)

Both findings that were open are resolved. This evaluation adds one MINOR finding, and it is open. I reproduced it on the evaluated revision.

**Recommended next steps.**

1. Fix REV-021 or say why it stays. It is one message.
2. If the code changes again, run the checks of the plan on the final revision and record them.
3. Close FINAL02 with a reference to this evaluation.
4. See that Fast CI Gate passes on this commit before a merge.
5. Run the check at a real macOS terminal that the release guide describes before a release.

This verdict covers the local phase only. It gives no permission to commit, push, merge or release.

### EVAL-007

**The refusal now names the command that prints the changed file**

- **Verdict** approved
- **Reviewed** 2026-12-22 on 37a1ee3
- **Limit** The question at a macOS terminal was not run.
- **Limit** I did not run the whole suite, the linter, the upgrade tests, the browser checks or the fuzz targets. For those I rely on the execution record.
- **Limit** I did not look at remote CI.

<!-- faber:reviewed content sha256:eb5b042006f605f0a592c6ba2693588c9e5fba85044c85b12c8e505f66961756 -->

This review found nothing that blocks integration. All twelve criteria pass, and no finding is open.

The one open finding of the last evaluation is resolved. If a file changes while the question waits, the refusal now names the command that prints it. That is `faber requirements show`, `faber plan show` or `faber research show`. Then it names `faber approve`. The words are true for a first approval too, because each of these commands prints the whole file.

This evaluation adds no finding.

An AI agent separate from the author made this review. This record contains no review by a person. [EVAL-006](#eval-006)

#### Findings

- **Resolved** [REV-021](#rev-021): I repeated the steps at a pseudo-terminal. After the change of NFR-01 in requirements that never had an approval, the run exits 1 and writes nothing. It says "Read the new text with `faber requirements show <id>`. Then run `faber approve <id>` again". The first command prints the whole file, with the new rule in it. A plan that never had an approval gives the same result with `faber plan show <id>`. The message is also right for a later approval, for changed research and with `-C`, see section 2. The original fault, planted again, makes `TestApproveOnlyTheTextShown` fail. The comment above the function and the command reference are correct now. [EV-044](execution.md#ev-044) [EV-045](execution.md#ev-045)

#### Criteria

- **Passed** AC-01: `TestApproveScopeAndPlan` passed in this round. The code behind this criterion is the same as in EVAL-006, so the proof given there still applies. [EVAL-006](#eval-006)
- **Passed** AC-02: `TestApproveAnswers` passed in this round. The code behind this criterion is the same as in EVAL-006, so the proof given there still applies. [EVAL-006](#eval-006)
- **Passed** AC-03: `TestApproveNamesThePerson` and `TestApproveHelp` passed in this round. The code behind this criterion is the same as in EVAL-006, so the proof given there still applies. [EVAL-006](#eval-006)
- **Passed** AC-04: `TestApproveOutsideATerminal` and `TestApproveAPlanWithItsScope` passed in this round. The code behind this criterion is the same as in EVAL-006, so the proof given there still applies. [EVAL-006](#eval-006)
- **Passed** AC-05: `TestApproveShowsTheDecision` passed in this round. The code behind this criterion is the same as in EVAL-006, so the proof given there still applies. [EVAL-006](#eval-006)
- **Passed** AC-06: `TestApproveShowsChanges`, `TestApproveSaysWhatItCannotCompare`, `TestApproveAfterAnEditOfTheApproval`, `TestApproveAfterAnAmendment` and `TestCompareText` passed in this round. The code behind this criterion is the same as in EVAL-006, so the proof given there still applies. [EVAL-006](#eval-006)
- **Passed** AC-07: `TestApproveFromEveryState` passed in this round. The code behind this criterion is the same as in EVAL-006, so the proof given there still applies. [EVAL-006](#eval-006)
- **Passed** AC-08: `TestApproveIgnoresAWrongDate` passed in this round. The code behind this criterion is the same as in EVAL-006, so the proof given there still applies. [EVAL-006](#eval-006)
- **Passed** AC-09: `TestApproveIsTheCommand`, `TestApproveOperationIsGone`, `TestNoPageApprovesInJSON`, `TestDocumentedWorkflow`, `TestInstalledSkillCommands`, `TestGuidesShowTheQuestion` and `TestDocumentedEdit` passed in this round. The code behind this criterion is the same as in EVAL-006, so the proof given there still applies. No guide and no skill changed. [EVAL-006](#eval-006)
- **Passed** AC-10: `TestApproveRefusals` passed in this round. The code behind this criterion is the same as in EVAL-006, so the proof given there still applies. [EVAL-006](#eval-006)
- **Passed** AC-11: `TestApproveOnlyTheTextShown` passed in this round, with its 9 cases. I also ran both scenarios with the binary at a pseudo-terminal, inside the project and with `-C`. In the first, `faber requirements edit` published a change to NFR-01 while the question waited. After `y` the run exited 1, the published change stayed, and the file had no approval. In the second, the requirements changed on disk while the plan waited. After `y` the run exited 1, and `plan.md` kept its bytes. Each message names `requirements.md` and `faber requirements show`, and that command printed the new rule. Section 2 has the other combinations. [EV-044](execution.md#ev-044)
- **Passed** AC-12: `TestApprovalBlock` passed in this round. The code that checks a record and the code that writes the block are the same as in EVAL-006, so the proof given there still applies. The author repeated the comparison of all specs on this change with the same result. [EV-046](execution.md#ev-046) [EVAL-006](#eval-006)

#### Checks

**Revision and method.** This evaluation covers commit 37a1ee3b84e4647847d39ebd89f064287e4f9514. I worked in a private clone, built the binary there and used Git 2.56.1, the version of CI.

**What changed.** Five files differ from fb0c797, the revision of the last evaluation: `internal/cli/approve.go`, `internal/cli/approve_linux_test.go`, `docs/reference/cli.md`, `execution.md` and `review.md`. In the product code only the function `unchanged` differs, with a small function that joins names. The rule that decides which file changed is the same. Only the words of the refusal are new.

**Requirements.** The repair stays inside FR-10 and NFR-01. It adds no option and no output other than the text of one refusal.

**Boundaries.** No import, module, notice or lint setting changed.

**Correctness.** I ran the binary in a test project.

- At a real pseudo-terminal I changed every combination of the records while the question waited. I did this for the requirements and for a plan, for a first and for a later approval, with and without cited research. Each one ran inside the project, and with `-C` for a path with spaces and a quotation mark. That made 96 runs. In 72 of them a record under the decision changed. Each one exited 1, wrote nothing, and named every changed file and no other. In the other 24 runs nothing under the decision changed, and the approval was recorded.
- I ran every command that those messages name, as printed. Each `show` command printed the complete new file. After that, `faber approve` asked about the record that waits and recorded a yes. If the approved requirements changed under a plan, that record is the requirements.
- I ran 48 complete calls with `--expect`, `--by` and `--source`. In 40 of them a `git` of my own changed the files in the middle of the run. Nothing was recorded, and the names and the commands were right as text and with `--json`. The other 8 recorded the approval.
- The `show` commands also print an unusual new text. I tried 20 such edits, among them an empty file, a NUL byte, other line endings and an unknown version.
- The message is also right from a subdirectory, with a relative `-C` and with a slug in place of the ID.

The three limits of this message that EVAL-006 lists are still there. None of them records a wrong approval.

**Security.** The change adds no input, no write and no new process.

**Tests.** I put the function of fb0c797 back through `go test -overlay`, and `TestApproveOnlyTheTextShown` failed in 8 of its 9 cases. The ninth case expects an approval. Seven more faults in the new lines were caught too. Among them are one command for every file, only the first command, a name for a file that did not change and a command without the project.

**Documentation.** `docs/reference/cli.md` matches the binary. The new sentence is true for every combination above. I also ran the calls that the section describes, and the exit codes, the refusals and the JSON fields are as written. No other page and no skill quotes the old message. `TestDocsReferences` and `TestDocsSidebar` passed.

**Reused evidence.** I did not run the whole suite, the linter, the upgrade tests, the browser checks or the fuzz targets. For those I rely on the execution record. It places its last run on the working diff before this commit. The question at a macOS terminal was not run. I did not look at remote CI. [EV-044](execution.md#ev-044) [EV-045](execution.md#ev-045) [EV-046](execution.md#ev-046)

The finding that was open is resolved. This evaluation adds no finding.

**Recommended next steps.**

1. Close FINAL02 with a reference to this evaluation.
2. If the code changes again, run the checks of the plan on the final revision and record them.
3. See that Fast CI Gate passes on this commit before a merge.
4. Run the check at a real macOS terminal that the release guide describes before a release.

This verdict covers the local phase only. It gives no permission to commit, push, merge or release.
