# ADR 0005 — Executable engineering workflow

- **Status:** Accepted
- **Date:** 2026-12-12

## 1. Context

A team changes agents between sessions. Earlier initiatives may contain only research, a free-form plan or several evaluations on one day. Duplicating file recipes across skills makes recovery depend on how each agent interprets them.

## 2. Decision

Use the CLI for deterministic work and the skills for judgment. A dated directory anchors the four Markdown records. A format marker selects the grammar. Checks, edits and session inspection use the same parser. The [managed baseline](0002-file-ownership.md) stays independent of initiative progress.

| Boundary | Responsibility |
|---|---|
| CLI | Resolve paths, create drafts, link criteria, report gaps and guard targeted edits. |
| Agent and native tools | Explain decisions, test behavior and record what actually ran. |
| Owners and reviewers | Approve scope and design, challenge claims and authorize later operations. |

## 3. Alternatives considered

A separate progress database would have to reconcile human edits and branch changes. Inferring completion from arbitrary Markdown would hide unsupported formats. Executing commands from a plan would treat reviewed prose as executable input.

## 4. Consequences

People can inspect a diff or edit a record without a running service. A targeted operation requires a recognized structure and a current digest. Writers cooperate through the project lock. An external editor can still race the final replacement. Review the diff after a conflict.

A passing structural check cannot prove a test ran. A reviewer can submit a structurally valid blocked decision. [Records](0003-records-and-workspace.md) written without the format marker remain readable and are never migrated automatically.

[ADR Index](./)
