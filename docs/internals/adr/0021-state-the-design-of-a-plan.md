# ADR 0021 — State the design of a plan in fields of its own

- **Status:** Accepted
- **Date:** 2026-12-23

## 1. Context

The tasks and the validations of a plan had identifiers, links and checks. The design before them was free text in four sections, half of a typical plan. A reader found the parts of the system, the branch and the remaining risks in a different place in every plan, and `faber approve` could not repeat what the plan left uncertain.

A section on documentation and ADRs listed work that no task named. Execution never saw it, because only tasks reach its checklist. Milestones also closed on conditions that only a published release could satisfy, so the first milestone of several plans stayed open to the end.

## 2. Decision

Give a fixed form to the facts that a command or a page has to find: the parts of the design with their role, the branch, the open risks and what a milestone delivers. Each is one line with a label, and `faber plan edit` changes that line alone. Everything else in those sections stays prose. The [format page](../../project/specs.md#the-design-in-a-plan) shows each line.

Drop the section on documentation and ADRs. A task names the files it changes and links to the impact it addresses, and `execution.md` repeats that link.

A decision can name the alternative that lost and the fact that would reopen it, whether or not it defers a question.

A milestone closes on what can be proved before the next one starts. `faber execution record` warns when an earlier milestone is still open and lets the edit through, because the order can change for a good reason.

`faber approve` lists the open risks of a plan and says that its approval covers no commit, push, pull request or release.

Each kind of record has its own format number, which amends [ADR 0020](0020-one-list-of-fields.md). One shared number would make every requirements file older each time the plan changes, and an approval covers exact bytes.

## 3. Alternatives considered

An identifier for each boundary, document and gate would give them links. No record cites one today, so the reader would only see more codes. The same holds for a risk in a plan. Reconsider that one when a review or an execution record needs to cite it.

A field for dependencies between milestones would repeat their order. A field for permissions would let a plan grant what only a person can, so the approval screen states the limit instead.

Refusing work on a later milestone would block a legitimate change of order and invite a false mark.

## 4. Consequences

A plan reads in the same order everywhere, and an owner sees the open risks at the moment of the decision. The checks refuse a repeated part, a field in the wrong place and a risk written as prose. They cannot tell whether a boundary is right.

A plan of an earlier version is `unrecognized` until someone [converts it](../../guides/upgrades.md#convert-a-record). The next format change of another record leaves plans alone.

[ADR Index](./)
