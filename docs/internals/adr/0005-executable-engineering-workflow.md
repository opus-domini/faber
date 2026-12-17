# ADR 0005 — Executable engineering workflow

- **Status:** Accepted
- **Date:** 2026-12-12

> [ADR 0013](0013-separate-execution-record.md) adds the execution record and moves progress and evidence out of the plan.

## 1. Context

A team changes agents between sessions. Earlier specs may contain only research, a free-form plan or several evaluations on one day. Duplicating file recipes across skills makes recovery depend on how each agent interprets them.

## 2. Decision

Use the CLI for deterministic work and the skills for judgment. A dated directory anchors the four Markdown records. A format marker selects the grammar. Checks, edits and session inspection use the same parser. The [managed baseline](0002-file-ownership.md) stays independent of the progress of any spec.

| Boundary | Responsibility |
|---|---|
| CLI | Resolve paths, create drafts, link criteria, report gaps, guard targeted edits, and show and change the project's settings. |
| Agent and native tools | Explain decisions, test behavior and record what actually ran. |
| Owners and reviewers | Approve scope and design, challenge claims and authorize later operations. |

## 3. Alternatives considered

A separate progress database would have to reconcile human edits and branch changes. Inferring completion from arbitrary Markdown would hide unsupported formats. Executing commands from a plan would treat reviewed prose as executable input.

Letting a skill read `.faber.json` for the languages would tie every skill to the field names of a file that is not in the working directory when the agent starts from a subdirectory. Printing the languages in `faber check` would cost no new command, but it would give one command two jobs: someone who wants a setting would run an integrity check, and the report would mix what was verified with what was only quoted. Putting the answer in `faber status` would break its list for projects that hold records before they are adopted. Changing a language by running `faber init` again would make the command that adopts a project also the one that edits it.

## 4. Consequences

Each command has one job. `faber init` adopts a project once, `faber check` verifies it, `faber update` brings a new version and `faber config` shows and changes the two languages. A new language applies to what is written afterwards. Faber translates nothing, and the commit of `.faber.json` shows who changed it.

A skill never opens `.faber.json`. It writes in the language of the record it edits, which a new draft names, and asks `faber config show` for the documentation language. A contract test refuses a shipped skill that names the manifest.

People can inspect a diff or edit a record without a running service. A targeted operation requires a recognized structure and a current digest. Writers cooperate through the project lock. An external editor can still race the final replacement. Review the diff after a conflict.

A passing structural check cannot prove a test ran. A reviewer can submit a structurally valid blocked decision. [Records](0003-records-and-workspace.md) written without the format marker remain readable and are never migrated automatically.

[ADR Index](./)
