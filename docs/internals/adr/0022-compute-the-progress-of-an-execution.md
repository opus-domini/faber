# ADR 0022 — Compute the progress of an execution from its evidence

- **Status:** Accepted
- **Date:** 2026-12-23

## 1. Context

`execution.md` was the hardest record to read. Each milestone held its checkboxes and then its evidence, so an entry about two milestones sat under one of them and the order of the events got lost. An entry was a paragraph under a list of IDs. A reader had to work out which sentence proved which item, and the condition that nobody had tested was somewhere in the middle.

The marks and the entries were two copies of one fact. `faber execution check` compared them, but the file never said which entry a mark stood on. The person who recorded typed the phase and the revision by hand and listed each closure that a reopening took along.

## 2. Decision

Split the file in two. Section 1 is the progress, which Faber computes from the plan and the entries: a table per milestone, the limits that stand and each item with a link to the entry it stands on. Section 2 is a log of entries in the order they happened. A command appends to it and never changes what is there.

An entry has a title that states the result and one line per result or cause. The first word of a line is one of a closed list, and [the format page](../../project/specs.md#read-a-milestone) explains each. A finding goes on the line it explains. Text that no line can hold follows below.

Give each fact to whoever knows it. The author writes the title, the results, the causes and the limits. Faber writes the date and the commit, reopens the closure and the final checks with the work they depend on, and links a repair to what it repairs.

What the evidence does not cover is a line of its own, and it stays in the progress until an entry lifts it. A correction leaves the earlier text alone, so the items that rest on that entry name the correction beside it.

`faber execution record` takes the entry as JSON on stdin, like the other [guarded edits](0018-guard-record-authoring.md). This replaces the flags of [ADR 0013](0013-separate-execution-record.md) and the place where that decision keeps the evidence. The separation between the plan and its execution stands.

## 3. Alternatives considered

Keeping the evidence under each milestone puts proof beside its checklist. An entry about several milestones then needs a rule for where it lives, and the log no longer reads in order. The links from each item give the same nearness.

A phase field told a local run from CI. Almost every entry said `local`. The words now go in the text of the few that need them.

Leaving the progress out of the file, for `faber status` to print, would remove the copy. A person who opens the file in a pull request would then see a log and no answer to what is left.

A summary of each entry generated from its text would save writing the title. Nothing in the CLI can judge which result matters.

## 4. Consequences

A reader sees what is left, what is not covered and the proof of each mark before any entry. An edit by hand of the progress fails the check, which names the line and what it expects.

The commit names what the project held when the entry was written. It does not prove where the checks ran, so evidence from CI or another machine still has to say so.

A title is one more thing to write, and a check cannot tell whether it is true. An execution of version 7 is `unrecognized` until someone [converts it](../../guides/upgrades.md#convert-a-record), and each of its entries needs a title from a person who read it.

[ADR Index](./)
