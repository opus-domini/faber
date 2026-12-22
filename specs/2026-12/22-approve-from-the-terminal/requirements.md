<!-- faber:requirements v6 -->
# Requirements — approve from the terminal

> Record · en · `specs/2026-12/22-approve-from-the-terminal/requirements.md`
> Track: architectural
> Decision: APPROVED

> Gate: approved
> By: Owner
> Date: 2026-12-22
> Source: Owner message of 2026-12-22 that approves the scope and follows the recommendations
> Reviewed: sha256:e05b96da28f648771f34fd0105cda319402052b1ba327fe3f0e1df812dfcc679
> Bound: sha256:2d8b5ef15b0c0d85a9e9f1963f7ebb95512925d4dc115e2f9ddcaeb68b116fd4

## 1. Summary and Problem

A person who has read a draft cannot record a yes with one command. They copy a digest, write two JSON documents, preview the edit and publish it. The guide then asks for a reconciliation. The guide also says to paste the JSON at the terminal, and the CLI refuses that input. This leaves the record to an agent, through JSON that the person did not write.

A second failure comes after the yes. Any edit by hand voids the approval of a record, and a new approval of that file is refused. For requirements, the way out is to delete the approval lines and set `Decision` back to `PENDING` by hand.

## 2. Current Context (Repository Evidence)

These cases ran on 2026-12-22 in a disposable project, with a binary built from commit `084dec8`.

| Case | Result today |
| --- | --- |
| One word changed by hand in an approved requirement | The approval becomes `invalid`. A new approval is refused with "approve a pending draft or the result of a confirmed amendment". |
| One line added by hand to an approved plan | The approval becomes `invalid`. A new approval is refused with "the plan has a invalid gate". |
| `Decision` filled in by hand as "Approved by Ana Lima on 2026-12-21, PR 12" | `requirements check` passes, `plan new` refuses, and so does an approval of the same file. |
| Requirements approved with the date 2030-01-01 | The approval is accepted. A later approval with the real date is refused with "approval predates the previous gate". |

`canApproveScope` in `internal/spec/approval.go` accepts only a pending draft or a confirmed amendment. An amendment changes one FR or NFR, so an approved goal, criterion or plan has no command that changes it. `readAuthorStdin` in `internal/cli/author_input.go` refuses JSON typed at a terminal, while `docs/guides/first-feature.md` tells the reader to paste it and press Ctrl+D.

The approval block itself works. It keeps the person, the date, the source and the digest of the text they read, and it detects any later change.

## 3. Goals

- G-01: A person records a decision on the scope or the plan with one command and one answer, without JSON or a copied digest.

- G-02: Before answering, the person sees what the decision covers and what changed since the last approval.

- G-03: A record that lost its approval can be approved again without editing its header by hand.

## 4. Out of Scope (Non-Goals)

- NG-01: Prove who answered. The record names a person, and Faber does not authenticate them.

- NG-02: Approve a changed rule or plan once `execution.md` or `review.md` exists. A following spec covers changes during execution.

- NG-03: Remove the edit protocol. Apart from `approve`, the operations of `edit` and `reconcile` keep working as they do today, including `amend` and `confirm`.

- NG-04: Approve from the browser. `faber ui` stays read-only.

- NG-05: Change how digests treat line endings, stop an older CLI from writing, or show a computed state in `faber status`. Each one has its own spec.

## 5. Functional Requirements

- FR-01 (G-01): `faber approve <id>` takes the next decision that waits in a spec, first the requirements and then the plan. One run records one decision.

- FR-02 (G-01): At a terminal the command asks one question that names the record and the person. The name comes from `git config user.name`, and `--by` replaces it. The source is `Answered at a terminal`, and `--source` replaces it. Only an explicit yes writes. A digest given as an option that no longer matches is refused before the question.

- FR-03 (G-01): Outside a terminal, or with `--json`, the command never asks. It writes only with `--expect`, `--by` and `--source`, and for a plan also with the digest of the approved requirements. Otherwise it prints the complete command for the record that waits. In that command a placeholder stands for a person or a source that the caller did not give, and the command refuses a placeholder that was not replaced.

- FR-04 (G-02): Before any decision the command shows the path, the short digest, the counts of what the record declares, the open questions, the unconfirmed amendments and the rules without a criterion. For a plan, the open questions include each one delegated to it that it does not answer. With `--dry-run` it shows the same, together with the changes of FR-05, and writes nothing.

- FR-05 (G-02): When the record had an approval, the command shows the lines removed and added since the text under its last `approved` block, under the declaration, section or header that holds them. The approval blocks and the `Decision` values that Faber writes do not count as changes. It says so when only spacing or line endings changed, and when nothing changed. For a plan approved for an earlier scope, it also shows the lines that changed in the requirements since that scope. It reads the approved text from the Git history. When Git does not have that text, the command says so.

- FR-06 (G-03): The command accepts a pending record, a decision written by hand, an approval voided by an edit or held by an unconfirmed amendment (`proposed`), a confirmed amendment, and a plan approved for an earlier scope. An approval never confirms an amendment. The original rule stays in force, and confirming the change later takes a new amendment.

- FR-07 (G-03): A new approval goes after the earlier ones. Earlier approvals and a decision written by hand stay readable in the file.

- FR-08 (G-01, G-03): `Date` holds the local day on which the command recorded the approval, and no option changes it. A later date in an earlier approval never blocks a new one.

- FR-09 (G-01): `faber approve` is the only command that records an approval. The `approve` operation leaves `requirements edit` and `plan edit`, and the guides and skills teach the new command.

- FR-10: The command refuses, and writes nothing, when the record fails its own check, when `execution.md` or `review.md` exists, or when no decision waits. An existing execution or review is reported before any other reason. A `research.md` that the record does not cite never blocks a decision, and the state of `plan.md` never blocks one on the requirements. Each refusal names the next step.

## 6. Non-Functional Requirements and Invariants

- NFR-01 (G-02): A decision reaches only the exact text that was shown. If a record it depends on changes before the answer, the command writes nothing.

- NFR-02 (G-03): The approval block keeps its current fields and order. Every record already in the repository keeps its bytes and its check result.

- NFR-03 (G-02): The help, the question and the documentation say that Faber records a decision. None of them says that Faber verified the person.

## 7. Acceptance Criteria

- AC-01 (FR-01, FR-02, FR-07): Approve the scope and the plan with two answers
  - Given complete requirements that wait for a decision
  - When a person runs `faber approve` with the spec ID at a terminal and answers `y`
  - Then `requirements.md` records an approval with that person, the current date, the digest shown and the source `Answered at a terminal`
  - And `faber plan new` opens the plan
  - When the plan is complete and the person runs the same command and answers `y`
  - Then `plan.md` records an approval that cites the approved requirements
  - And `faber execution new --dry-run` succeeds
  - But neither run asked for JSON or a digest

- AC-02 (FR-02): Write only after an explicit yes

  #### Scenario Outline: Answer the question

  - Given requirements that wait for a decision
  - When the person answers `<answer>`
  - Then the approval is `<result>`
  - And the command exits with `<code>`

  ##### Examples:

  | answer           | result       | code |
  | ---------------- | ------------ | ---- |
  | y                | recorded     | 0    |
  | YES              | recorded     | 0    |
  | n                | not recorded | 1    |
  | yep              | not recorded | 1    |
  | Enter alone      | not recorded | 1    |
  | end of the input | not recorded | 1    |

- AC-03 (FR-02, NFR-03): Name the person before asking

  #### Scenario Outline: Choose the name

  - Given `git config user.name` returns `<git>`
  - When the command runs at a terminal with `<option>`
  - Then it `<outcome>`

  ##### Examples:

  | git         | option        | outcome                                     |
  | ----------- | ------------- | ------------------------------------------- |
  | Ana Lima    | no option     | asks with the name Ana Lima                 |
  | Build agent | --by Ana Lima | asks with the name Ana Lima                 |
  | Build agent | --by Ana Lima, --source and --expect with the current digest | asks with the name Ana Lima |
  | nothing     | no option     | writes nothing, asks for --by, exits with 64 |

  #### Scenario: Describe what the record proves

  - When a person reads `faber approve --help`
  - Then the text says that Faber records the decision and does not verify the person
  - When the command reaches the question
  - Then the question names the record and the person, and says that Faber records the decision

- AC-04 (FR-03, NFR-01): Never ask outside a terminal

  #### Scenario Outline: Run without a person at the keyboard

  - Given requirements that wait for a decision
  - When the command runs with `<input>` as input and `<options>`
  - Then it `<outcome>`
  - And it asks nothing

  ##### Examples:

  | input             | options                                   | outcome                                              |
  | ----------------- | ----------------------------------------- | ---------------------------------------------------- |
  | a pipe with y     | no option                                 | prints the complete command, exits with 64           |
  | /dev/null         | no option                                 | prints the complete command, exits with 64           |
  | a pipe            | --expect and --by                         | prints the complete command, exits with 64           |
  | a pipe            | all three with an old digest              | reports the current digest, exits with 1             |
  | /dev/null         | all three with the current digest         | records the approval, exits with 0                   |
  | a real terminal   | --json and all three, current digest      | records the approval, prints one JSON document       |
  | a real terminal   | --expect with an old digest               | reports the current digest, exits with 1             |
  | a real terminal, with the output in a file | no option        | prints the complete command, exits with 64           |

  #### Scenario: Leave the person and the source to the caller

  - Given `git config user.name` returns Build agent
  - When the command runs in a pipe with no option
  - Then the printed command contains neither Build agent nor `Answered at a terminal`
  - When the printed command runs without any change
  - Then it writes nothing and exits with 64

  #### Scenario: Approve a plan together with its scope

  - Given a plan that waits and the complete command that was printed for it, with the person and the source filled in
  - When that command runs without the digest of the requirements
  - Then it prints the complete command again and exits with 64
  - When the requirements are edited and approved again before the complete command runs
  - Then it reports the current digest of the requirements and exits with 1
  - And `plan.md` keeps its bytes

  - Note: `/dev/null` is a character device, so a test for character devices alone takes it for a terminal.

- AC-05 (FR-04): Show what the decision covers

  #### Scenario: Read the scope

  - Given requirements with two FRs, one NFR and three criteria
  - And one open question, one unconfirmed amendment and one FR without a criterion
  - When the command reaches the question
  - Then the screen shows the path, the short digest and the counts
  - And it names the question, the amendment and the uncovered FR by ID

  #### Scenario: Read the plan

  - Given an approved scope and a plan with two milestones, five items and three final checks
  - When the command reaches the question
  - Then the screen shows the path, the short digest and those counts
  - And it names a question delegated to the plan that the plan does not answer

  #### Scenario: Look without deciding

  - Given requirements whose approved text is committed, with FR-01 reworded since
  - When the command runs with `--dry-run`, at a terminal or in a pipe
  - Then it shows the same information and FR-01 before and after, and exits with 0
  - But it neither asks nor writes

- AC-06 (FR-05): Show every change since the last approval

  #### Scenario: Compare with the approved text in Git

  - Given an approved record whose approved text is committed
  - When a person removes the 12:00:00 row from AC-02, the link to G-02 from FR-01 and the link to NFR-01 from AC-01
  - And changes one word in a Then step, one sentence of the problem and `Track`
  - And commits those edits and runs the command
  - Then the screen shows each of those lines before and after, under its declaration, section or header

  #### Scenario: Change only the spacing

  - Given an approved record whose approved text is committed
  - When a person adds one blank line at the end and runs the command
  - Then the screen says that only the spacing changed

  #### Scenario: Show the scope that changed under a plan

  - Given an approved plan and requirements approved again with FR-01 reworded, all committed
  - When the command reaches the question about the plan
  - Then the screen shows FR-01 before and after, although `plan.md` did not change
  - But it shows no approval block as a change

  #### Scenario: Compare without the approved text

  - Given an approved record that was edited before its approved text was committed
  - When the command reaches the question
  - Then the screen says that Git does not have the approved text
  - But it does not claim that nothing changed

- AC-07 (FR-06, FR-07): Approve again from every state

  #### Scenario Outline: Start from a record without a valid approval

  - Given a complete record in the state `<state>`
  - When a person runs the command and answers `y` to any question
  - Then the result is `<result>`

  ##### Examples:

  | state                                                  | result                                                        |
  | ------------------------------------------------------ | ------------------------------------------------------------- |
  | pending                                                | approved                                                      |
  | pending, with a `research.md` in an unknown form that the record does not cite | approved                              |
  | Decision written by hand as Approved by Ana Lima       | approved, and that sentence is still in the file              |
  | approved requirements with one word changed            | approved, and the earlier approval is still in the file       |
  | approved plan with one word changed                    | approved, and the earlier approval is still in the file       |
  | plan approved for requirements that were approved again | approved for the new scope, and the earlier approval is still in the file |
  | approved rule with a confirmed amendment               | approved                                                      |
  | approved requirements with a new criterion that the approved plan does not validate | approved, and the next run names that criterion and `faber plan check` |
  | approved rule held by an unconfirmed amendment         | approved with the original rule, and the screen lists the amendment as unconfirmed |

- AC-08 (FR-08): Ignore a wrong date in an earlier approval

  #### Scenario: Continue to the plan

  - Given requirements approved with the date 2030-01-01 and a complete plan
  - When a person approves the plan
  - Then the plan approval carries the current date
  - And `faber execution new --dry-run` succeeds

  #### Scenario: Approve the same record again

  - Given requirements approved with the date 2030-01-01 and then edited by hand
  - When a person approves them
  - Then the new approval carries the current date

- AC-09 (FR-09): Keep one way to record an approval
  - When a client reads `faber version --json`
  - Then `capabilities` lists `approve`, and no role in `authoring.operations` offers an `approve` action
  - When it sends an `approve` operation to `requirements edit` or `plan edit`
  - Then the CLI refuses it and names `faber approve`
  - When `faber plan new` or `faber execution new` refuses for a missing approval
  - Then the message names `faber approve`
  - When the suite runs the approval steps of the guides and of the installed skills
  - Then the commands they print record both approvals
  - And no guide or skill shows an approval in JSON

- AC-10 (FR-10): Refuse with the next step
  - Constraint: Each refusal exits with 1 at a terminal, outside one and with `--dry-run`, before any missing option is reported. Every file in the project keeps its bytes.

  #### Scenario Outline: Run when no decision can be taken

  - Given a spec with `<state>`
  - When a person runs the command
  - Then the message names `<next>`

  ##### Examples:

  | state                                             | next                                            |
  | ------------------------------------------------- | ----------------------------------------------- |
  | requirements with an incomplete criterion         | the failure and `faber requirements check`      |
  | approved requirements and no plan                 | `faber plan new`                                |
  | approved requirements and an incomplete plan      | the failure and `faber plan check`              |
  | both records approved and no execution            | `faber execution new`                           |
  | an execution or a review, whatever the approvals say | that approvals are closed, and to undo a later edit or move it to a new spec |

- AC-11 (NFR-01): Approve only the text on the screen

  #### Scenario: The record changes while the question waits

  - Given the command is waiting for an answer about the requirements
  - When `faber requirements edit` publishes a change to them
  - And the person then answers `y`
  - Then the published change stays and no approval is written
  - And the command exits with 1 and asks the person to read the record again

  #### Scenario: The scope changes while the plan waits

  - Given the command is waiting for an answer about the plan
  - When the requirements change on disk
  - And the person then answers `y`
  - Then `plan.md` keeps its bytes and the command exits with 1

- AC-12 (NFR-02): Keep the records that exist
  - When the suite checks every spec in this repository
  - Then no record changes and each check gives the same result as before
  - When `faber approve` records an approval
  - Then the block has the fields `Gate`, `By`, `Date`, `Source`, `Reviewed` and `Bound` in today's order, with `Scope` before `Bound` in a plan

## 8. Expected Impacts (Architecture, Contracts, CLI/API, Docs)

- IMP-01 (FR-01, FR-09): **Architecture** — A new ADR covers a command that acts on a spec instead of one record, and approvals outside the edit protocol. It amends ADR 0006 and ADR 0018.

- IMP-02 (FR-09): **CLI/API** — `authoring.operations` loses `approve` for requirements and plan. A client with the earlier skills gets a refusal until `faber update` installs the matching ones.

- IMP-03 (FR-09, FR-08): **Docs** — Replace the JSON steps in the guides to the first feature and to the plan. Update the CLI reference, the lifecycle, the spec guide, the quickstart, troubleshooting, the skills reference and `specs/README.md`. None of them may still present an amendment as the only way to change an approved rule. Amendments still use the sequence of preview, publication and reconciliation, so move it to the spec guide before the first guide drops it.

- IMP-04 (FR-06, FR-09): **Skills** — In `faber-requirements` and `faber-plan`, together with their embedded copies, change every passage that describes the `approve` operation, asks for a decision written by hand, or presents an amendment as the only way to change an approved rule.

- IMP-05 (FR-09): **Tests** — About twenty test files approve their fixtures through the JSON operation or its helper. Move that helper first, so that the removal does not hide a real failure.

## 9. Risks and Mitigations

- RISK-01: An agent can answer at a simulated terminal, or pass a person's name with `--by`.
  - Mitigation (NFR-03): Say what the record proves. The permission prompt of the agent client remains the real barrier.

- RISK-02: A single question makes it easy to say yes without reading.
  - Mitigation (FR-04, FR-05): Put the open points and the changes before the question.
  - Check (AC-06): Remove an example row and two links, and find all three on the screen.

- RISK-03: An agent often edits a record before anyone commits its approval, so Git may not have the text to compare.
  - Mitigation (FR-05): Say that the comparison is missing, and never show an empty list as no change.
  - Check (AC-06): Edit an approved record before the first commit.

- RISK-04: `git config user.name` can hold the name of a tool, as it does in the container where this spec was written.
  - Mitigation (FR-02): Show the name in the question and accept `--by`.
  - Check (AC-03): Run with the name of a tool in the Git configuration.

## 10. Decisions and Open Questions

### Questions

#### Q-01

**Can an approved FR or NFR change without an amendment?**

- **For** Owner
- Affects FR-05, FR-06, NG-03
- **Asked by** Requirements author
- **Date** 2026-12-22
- **Source** Draft of this scope

**Impact** Today the guides and the skills say that an approved rule changes only through `amend` and `confirm`. FR-06 accepts the same change as an edit by hand and a new approval. An amendment stores the text before, the text after and the reason. After an edit by hand the file would not say why.

**Suggested** Yes. The screen and Git show the change, and the commit message can carry the reason. An amendment stays available for a change that deserves an explanation in the record.

#### Q-02

**How does Faber find the approved text in Git?**

- **Delegated to** Plan
- Affects FR-05
- **Asked by** Requirements author
- **Date** 2026-12-22
- **Source** Draft of this scope

**Impact** The search has to recognise the exact approval written in the file. A commit message or a date is not enough. Another version must never appear as the approved one.

#### Q-03

**How does Faber recognise a real terminal?**

- **Delegated to** Plan
- Affects FR-02, FR-03
- **Asked by** Requirements author
- **Date** 2026-12-22
- **Source** Draft of this scope

**Impact** The current helper takes `/dev/null` for one. When the output is redirected, the person cannot see the question. A new module would need an entry in the version inventory, the notices and the import rules.

### Decisions

#### DEC-01

**An approved rule can change without an amendment**

- Answers [Q-01](#q-01)
- Affects FR-05, FR-06, NG-03
- **Decided by** Owner
- **Date** 2026-12-22
- **Source** Owner message of 2026-12-22 that approves the scope and follows the recommendations

**Why** The screen and Git show the change, and the commit message can carry the reason. An amendment stays available for a change that deserves an explanation in the record.

### Amendments
