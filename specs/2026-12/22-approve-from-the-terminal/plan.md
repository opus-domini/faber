<!-- faber:plan v8 en -->

# Plan — approve from the terminal

- **Requirements** [requirements.md](requirements.md)
- **Status** approved
- **Decided by** Owner
- **Date** 2026-12-22
- **Source** Owner message of 2026-12-22 to go on to implementation with the recommended choices

<!-- faber:approval
     reviewed sha256:f5413ef376a7a42d7831f88fb9ffabfb3631e992e47abf1103b84d1188ffa465
     scope sha256:2ca0c43f1fe6e0f5550295988b0918c9c2b9d7826dd4fa94558a8b8e772faaee
     bound sha256:574c7cbbca0a28b7a35cb3e9f0163b639d1cfc5d3ff0fa346a463a4cc5717832 -->

## 1. Summary and Goal

A person decides the scope and the plan with `faber approve <id>`. The command shows what the decision covers and what changed since the last approval, asks one question at a terminal and writes the approval block that exists today. A script or an agent runs the same command with the digest, the person and the source.

The JSON `approve` operation goes away in the same change. The other operations of the edit protocol keep working.

## 2. Decisions and Parts

The command inspects the spec without a lock, shows it and waits. After the answer it takes the project lock, inspects again and compares the digest of the record and, for a plan, the digest of the requirements. It then uses the publication that `review` and `execution` already use, which reads every input again before it replaces the file.

A decision written by hand moves to a header line `> Earlier decision: <text>` below `Decision`. The current reader accepts that line, so an older CLI still reads the record.

`Ctrl+C` has to end the question. `cmd/faber` turns the signal into a cancelled context, so the command waits for the answer and for the context together.

### Parts

- **`internal/spec`** — Owns the rules and stays pure. It says which record waits and why none does, builds the approval on the inspected bytes, recognises the approved text among candidates and compares two texts.
- **`internal/workspace`** — Stays the only package that runs Git. It returns the versions of a file and the configured name.
- **`internal/cli`** — Recognises the terminal, prints the screen, asks and publishes.
- **`.golangci.yml`** — Does not change, because no package gains an import.

### Decisions

#### DEC-02

**The seal identifies the approved text**

- **Answers** [Q-02](requirements.md#q-02)
- **Affects** FR-05
- **Decided by** Owner
- **Date** 2026-12-22
- **Source** Owner message of 2026-12-22 that follows the recommendations

**Why** `Bound` in the last `approved` block is a digest of the path and of the exact approved bytes. Faber reads the versions of the file that are reachable from `HEAD` and takes the one whose own last seal has the same value and still verifies. For the scope of a plan it takes the version of the requirements whose digest is the one in `Scope`. Neither a commit message, a date nor a similar text can be taken for the approved one.

#### DEC-03

**The system says whether both ends are a terminal**

- **Answers** [Q-03](requirements.md#q-03)
- **Affects** FR-02, FR-03
- **Decided by** Owner
- **Date** 2026-12-22
- **Source** Owner message of 2026-12-22 that follows the recommendations

**Why** Faber asks the operating system for the terminal settings of the input and of the output, through the standard library. `/dev/null`, a pipe and a file have none. Both ends must have them, so a redirected output counts as no terminal.

**Alternative** `golang.org/x/term` does the same with two more modules in the binary, the inventory and the notices.

## 3. Strategy and Order

- **Branch** `claude/funny-brahmagupta-410hrz`, from `main` at 845afea

Commits, a push and a pull request need a separate instruction from the owner.

M02 moves the shared test helper to the new command before it removes the operation, and runs the whole suite between the two steps. A failure in that order points to the command and not to the removal.

### Open risks

- A very large repository can take longer than the five seconds that Faber gives to Git. The screen then says that the comparison is missing.
- The terminal check for macOS compiles here and runs only on a Mac.

## 4. Milestones

### M01: Decide with one command

- **Delivers** `faber approve` next to the JSON operation, so both exist while the new path is proved.

#### M01 Tasks

- M01.TASK01: In `internal/spec`, name the record that waits

  In `internal/spec`, name the record that waits or the reason that none does, accept every state of FR-06, keep a decision written by hand and drop the comparisons between dates.

- M01.TASK02: In `internal/workspace`, return the committed versions of a file

  In `internal/workspace`, return the committed versions of one file, newest first, and the value of `git config user.name`.

- M01.TASK03: In `internal/spec`, recognise and compare the approved text

  In `internal/spec`, recognise the approved text among those versions and compare two texts line by line, under the declaration, section or header that holds each line.

- M01.TASK04 (IMP-01): In `internal/cli`, recognise a terminal and add `faber approve`

  In `internal/cli`, recognise a terminal and add `faber approve` with the screen, the question, `--expect`, `--requirements`, `--by`, `--source`, `--dry-run` and `--json`.

#### M01 Validations

- M01.VAL01 (AC-01): Run `TestApproveScopeAndPlan`

  `TestApproveScopeAndPlan` answers `y` twice in a pseudo-terminal, opens the plan between the answers and ends with `execution new --dry-run`.

- M01.VAL02 (AC-02): `TestApproveAnswers` runs every row of the outline and checks the file and the exit code

  `Ctrl+C` and an answer without a final Enter also write nothing.

- M01.VAL03 (AC-03): `TestApproveNamesThePerson` changes the Git configuration and the options and reads the question

  `TestApproveHelp` reads what the help promises.

- M01.VAL04 (AC-04): Run `TestApproveOutsideATerminal`

  `TestApproveOutsideATerminal` runs each row with a pipe, `/dev/null`, a pseudo-terminal and a redirected output, and then runs the printed command in a shell.

- M01.VAL05 (AC-05): Run `TestApproveShowsTheDecision`

  `TestApproveShowsTheDecision` reads the counts and the open IDs of a scope and of a plan, at a terminal and with `--dry-run` in a pipe.

- M01.VAL06 (AC-06): Run `TestApproveShowsChanges`

  `TestApproveShowsChanges` commits an approved record, makes the seven edits of the criterion and reads each line before and after. It also covers spacing alone, a changed scope and a text that Git does not have. `FuzzCompareText` rebuilds both texts from any comparison.

- M01.VAL07 (AC-07): Run `TestApproveFromEveryState`

  `TestApproveFromEveryState` starts from each row and reads the earlier approval or decision in the resulting file.

- M01.VAL08 (AC-08): Run `TestApproveIgnoresAWrongDate`

  `TestApproveIgnoresAWrongDate` starts from an approval dated 2030-01-01, for the plan and for the same record.

- M01.VAL09 (AC-09): Run `TestApproveIsTheCommand`

  `TestApproveIsTheCommand` reads `capabilities` and the messages of `plan new` and `execution new` without an approval.

- M01.VAL10 (AC-10): Run `TestApproveRefusals`

  `TestApproveRefusals` runs each state at a terminal, in a pipe and with `--dry-run`, and compares every file of the project before and after.

- M01.VAL11 (AC-11): Run `TestApproveOnlyTheTextShown`

  `TestApproveOnlyTheTextShown` changes the requirements while each question waits, once with `requirements edit` and once on disk.

- M01.VAL12 (AC-12): Compare every record check with the binary of 845afea

  Compare `faber check` and the JSON of every record check between the binary of 845afea and the new one, for all specs of this repository. `TestApprovalBlock` reads the fields and their order.

#### M01 Closure criteria

- M01.CLOSE01: The twelve validations and `make lint` pass on one revision

  The twelve validations pass on the same revision, `make lint` passes and `git diff --stat` shows no change to the import rules.

### M02: Leave one way to approve

#### M02 Tasks

- M02.TASK01 (IMP-05): Make the shared approval helper of the tests run `faber approve`

  Make the shared approval helper of the tests run `faber approve`, and move the tests that inspect the JSON operation itself to the new command.

- M02.TASK02 (IMP-02): Remove `approve` from the editors and their help

  Remove `approve` from `requirements edit`, `plan edit`, their reconciliation, their help and `authoring.operations`, and answer such a request with the new command.

#### M02 Validations

- M02.VAL01 (AC-09): `TestApproveOperationIsGone` sends the operation to both editors and reads `faber version --json`

  The full Go suite passes after each of the two tasks.

#### M02 Closure criteria

- M02.CLOSE01: Outside the tests, only the refusal names the removed operation

  Outside the tests, only the refusal still names the removed operation, and the full suite passes with `-race -shuffle=on`.

### M03: Teach the command

- **Delivers** The texts changed, and the commands they print run.

#### M03 Tasks

- M03.TASK01 (IMP-03): Update the guides, the references and `specs/README.md`

  Update the guides, the references, the lifecycle, the quickstart, troubleshooting and `specs/README.md`, and move the publication sequence to the spec guide first.

  Move the sequence of preview, publication and reconciliation that amendments and reviews link to into `docs/project/specs.md`. Then replace the JSON steps in `docs/guides/first-feature.md` and `docs/guides/plan-a-feature.md`. Update the CLI reference, the lifecycle, the sessions page, the quickstart, troubleshooting, the skills reference and `specs/README.md`.

- M03.TASK02 (IMP-04): Update `faber-requirements` and `faber-plan` with their copies

  Update `faber-requirements` and `faber-plan`, their embedded copies and the digests in `.faber.json`.

- M03.TASK03 (IMP-01): Write ADR 0019, list it in the catalog and link it from ADR 0006 and ADR 0018

  It covers a command that acts on a spec and records approvals outside the edit protocol. It amends both, and each of them points to it.

#### M03 Validations

- M03.VAL01 (AC-09): Run `TestDocumentedWorkflow` and the skill tests

  `TestDocumentedWorkflow` and the skill tests run the approval steps that the guides and the installed skills print. A test fails when a guide or a skill shows an approval in JSON.

- M03.VAL02 (AC-03): Read every sentence about the person in help, guides and skills

  Read every sentence about the person in the help, the guides and the skills, and search for wording that says verified or authenticated.

#### M03 Closure criteria

- M03.CLOSE01: `make docs-check` and `make self-check` pass

## 5. Final Validation

### Local

- FINAL01: `make ci-fast` and `make test-upgrade` pass on the final revision

  `make ci-fast` and `make test-upgrade` pass on the final revision, with any failure that `main` also has named and compared.

- FINAL02: A review by someone who did not write the change covers the twelve criteria

  Its blocking findings are resolved.
