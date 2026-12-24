# ADR 0025 — Write the records in Markdown, in one grammar

- **Status:** Accepted
- **Date:** 2026-12-24

## 1. Context

Five records had grown at different times. Each one was readable, and the five did not read alike. A label was bold in one and plain in the next. A verdict was in capitals in the file and in words in the interface. A line that missed its form by one character dropped out of the record, and the check passed.

Requirements and plans also had two ways in. A guarded command took typed operations, a scope, a proposal and a digest. The author could also open the file. We looked at how the records of nine repositories had been written, and people and agents opened the file. The command cost more to learn than the Markdown it wrote, and its instructions took up most of two skills.

The command did protect something. It refused a change to an approved rule that went through no amendment, and it kept a removed ID from coming back. An author who opened the file had neither, so the protection was missing where the work happened.

## 2. Decision

Write research, requirements and plans in Markdown. Remove `requirements edit`, `requirements reconcile`, `plan edit`, `plan reconcile` and `challenge handoff`. Execution and review keep their commands, because Faber computes what those two say. The `list` command of each record goes too, because `faber status` answers the same question. This supersedes [ADR 0017](0017-guarded-requirements-authoring.md) and amends [ADR 0018](0018-guard-record-authoring.md), whose protocol stays for ADRs and the sidebar. A mockup is disposable and needs no protocol, so `preview new` replaces `preview prepare` and `preview reconcile`.

Move the protection into the check, where every author meets it. When an approved text changed, `faber requirements check` and `faber plan check` read the approved version from Git. They name each item that is new, changed or gone, and everything that cites it. `faber status` says that the approval no longer holds, whatever the file says.

Give the five records one form. An item opens with its ID and has a first line that makes sense alone. A label is bold and has no colon. Under an item it is plain and has one, so the item stands out. Headings have a blank line on each side and the exact words that Faber writes. A line that looks like an item and is none fails the check, which says what to write.

Remove amendments and the list of retired IDs. A changed rule changes in its place, a decision gives the reason when a later reader needs it, and the owner approves again. Git holds the earlier text. This amends [ADR 0015](0015-trace-spec-decisions.md).

## 3. Alternatives considered

Keeping the commands as an option would leave two ways to write one file. Every rule would need a test and an explanation for both.

A command that only allocates IDs would help an agent with the one mechanical step. The next free number is visible in the file, and the check refuses a repeated one.

Keeping `Retired` would let the check refuse a number that comes back. Without it the check still says that the text under that number changed since the approval. It cannot say that the number has a new meaning, so the rule against reuse is now one that people keep.

A formatter could put every record in its form. It would also rewrite approved bytes, and the approval rests on those.

## 4. Consequences

An agent writes a record with the tools that it already has. The skills for requirements and plans describe judgment and leave the form to one reference, `specs/README.md`, and to the check.

An edit by hand has no lock. Two authors who save the same draft at the same moment are as safe as with any other file in Git, and no safer. An approval, an entry and an evaluation still compare digests before they write.

The comparison needs the approved text in Git. If nobody committed it, the check says that the text changed and cannot say where.

All five records are in format 8. An earlier one is `unrecognized` until someone [converts it](../../guides/upgrades.md#convert-a-record).

[ADR Index](./)
