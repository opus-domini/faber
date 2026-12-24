# ADR 0023 — Compute where a review stands from its evaluations

- **Status:** Accepted
- **Date:** 2026-12-23

## 1. Context

`review.md` answered the wrong question first. A person who opens it wants to know whether the change was approved, on which revision, and what is still open. The file began with an index of rounds, and each round spread the answer over five numbered sections. What the reviewer had not checked was a sentence somewhere in the last one.

A second evaluation repeated the first. Most criteria had passed already, so the reviewer wrote `PASS` again with a link to the earlier round. The same word then meant "I checked this now" and "someone checked this before". Links could point at a round that had itself only pointed further back.

An evaluation also took several commands: create a pending round, edit it one field at a time, complete it and refresh the index. Between them the file held a verdict that nobody had given yet.

## 2. Decision

Split the file in two, as [ADR 0022](0022-compute-the-progress-of-an-execution.md) did for the execution. Section 2 holds the evaluations in order, and no command changes one. Section 1 is computed from them: the latest verdict with the limits it rests on, each finding with the last word about it, each criterion with the evaluation that checked it, and the history.

One command writes a whole evaluation. `faber review record` takes the title, the verdict, the limits, the findings, a result for every criterion and how the reviewer checked. No draft stays in the file.

Give each fact to whoever knows it. The reviewer decides the verdict, and Faber refuses one that the evaluation contradicts. The reviewer says why an earlier result still holds with `carry`, and Faber names the evaluation that checked that criterion directly. A finding that the reviewer leaves out stays open, and the reply says so.

The reviewer states what they read. `faber status --summary` prints the commit, a digest of the project outside `specs/` and the last entry of evidence. The reviewer takes that line before reading and hands it back. If the project changed meanwhile, the evaluation is still true about what it covers, so Faber writes it and the reply names the difference.

What nobody checked is a line of its own beside the verdict. The interface shows it before any finding and never shows a share of criteria that passed.

This amends [ADR 0018](0018-guard-record-authoring.md): a review no longer goes through a proposal and a reconciliation. It also replaces the form of an evaluation in [ADR 0013](0013-separate-execution-record.md).

## 3. Alternatives considered

A verdict computed from the severities would never contradict them. A reviewer may hold a change for two small problems together or let them pass, and only a person or an agent who read the change can say which.

Refusing an evaluation when the project changed would keep every verdict current. In an active branch it would also throw away a finished audit for an edit to a comment.

Fixed headings for security, tests and architecture would remind a reviewer to look at each. They would also ask for a paragraph where there is nothing to say. The skill lists what to look at, and the evaluation holds one free account of the checks.

An ID for each limit would let a later evaluation answer it. No record cites one today. Reconsider it when a limit has to be closed on its own.

## 4. Consequences

The first screen of the file answers what was decided, on which revision, what is open and what nobody checked. A result that was carried is visible as such, and Faber refuses to carry one when a check of that criterion failed or was reopened and nothing shows that the earlier evaluation had read that entry.

An edit by hand of the first section fails the check. An edit by hand of an earlier evaluation can still go unnoticed when it stays consistent. Git shows it.

The content digest says that the project is the same or that it is not. It does not say whether a difference matters, and it proves nothing about who reviewed. A submodule counts as the commit that it is at, so an edit inside it goes unnoticed. If Git cannot read a file, the evaluation has no digest and the reply says why.

An evaluation has to be complete when it is written, so an interrupted audit leaves nothing in the file. A review of version 7 is `unrecognized` until someone [converts it](../../guides/upgrades.md#convert-a-record), and each of its evaluations needs a title from a person who read it.

[ADR Index](./)
