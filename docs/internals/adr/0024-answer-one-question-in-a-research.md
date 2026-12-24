# ADR 0024 — Answer one question in a research

- **Status:** Accepted
- **Date:** 2026-12-23

## 1. Context

`research.md` registered its sources and left everything else as prose. A reader went through the scope, the sources and a long comparison before the recommendation. We read the sixteen researches that existed. In most of them the recommendation started after four fifths of the file, and the same conclusion stood in several places.

The record also had no way to be followed up. In the later requirements and plans we found seven points that had dropped out without a word. Four were open questions, one was an observation and two were each half of a recommendation that asked for two things. The IDs could not help. Only the sources had one, and other records cited them in one spec of the sixteen. `REF-01` says where a fact comes from and nothing about what to do with it.

Editing went through a guarded command that asked for four fields per source. No source used all four, and the authors wrote the file by hand.

## 2. Decision

Open with the answer. Section 1 holds one question, the answer in a few sentences and one `Limit` for each condition that nobody examined and that could change it. Section 2 holds the points, section 3 the sources. Everything that supports the answer can follow in an optional section with free headings. `Examined`, under the title, names the day and the commit that the author read.

Give each point an ID, `REC-01`, and one of six words. `Fix`, `Adopt` and `Open` ask the reader for something. `Keep`, `Defer` and `Reject` close a point. A title states one thing, and the lines below it carry the facts and the strongest one against.

Let the next record answer. The rule, decision, task or non-goal that takes a point up, or leaves it out, links `[REC-01](research.md)`. While the requirements or the plan wait for a decision, their checks, `faber status` and `faber approve` list each point that asks for something and that no item cites. The list never fails a check.

Remove the commands that edited and reconciled a research. The author writes Markdown, and `faber research check` names what is missing and where. This amends [ADR 0018](0018-guard-record-authoring.md).

## 3. Alternatives considered

A field in the research for what became of each point would keep the whole story in one file. It would also change a record that others already rest on, and the answer would live away from the item that gives it.

Failing the check when a point has no answer would guarantee a link. It would also reward a link written only to pass, and the person who approves can see the list and decide.

An ID for each limit would let a later record close it. Most limits describe how the author worked. A limit that someone has to settle is an `Open` point.

More words would describe a point better. Six already cover what the sixteen researches said, and each one tells the reader whether something is expected.

## 4. Consequences

A person can stop after section 2. The person who approves the scope sees what the research asked for and nobody took up, by ID and title.

Faber sees a link, not its meaning. An item can cite a point and answer something else, so the reviewer still reads both. A point that is answered in prose without a link stays on the list.

A research with two questions no longer fits. It becomes two specs, or one question that covers both. A research of version 7 is `unrecognized` until someone [converts it](../../guides/upgrades.md#convert-a-record) and writes the question and the answer that it never stated.

[ADR Index](./)
