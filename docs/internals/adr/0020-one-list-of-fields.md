# ADR 0020 — One list of fields under every title

- **Status:** Accepted
- **Date:** 2026-12-22

## 1. Context

The lines under the title of a record were a quotation. It held the path of the file, the track, a decision in free words, notes and, after an approval, a second quotation with three digests. Five records used four different forms of it.

A rendered page joined those lines into one paragraph, so nobody could read them on a Git host. The digests filled most of an approval. A check looked at the track and at the presence of a decision and at nothing else. An agent could write any sentence there, and most records did not say in a comparable way whether anyone had approved them.

## 2. Decision

Open every record with one list, in the notation that questions and decisions already use: `- **Label** value`. Requirements state their track and status, and a plan its requirements and status. An approval adds the person, the date and the place. An execution links its plan and requirements, and a review its requirements. Each evaluation of a review opens with its verdict, date, phase and revision. Research has no fields.

Labels stay in English. Every kind of record uses the same format number, and the first line also names the language, because no other line did so reliably. What only Faber reads goes in a comment under the list: the digests, and one line for each earlier approval.

Faber writes these fields. A check refuses a missing, repeated or unknown field, another order and a status that no command writes. `unrecorded` is the honest status of a record that someone decided on before Faber wrote approvals. Its original words stay in a paragraph below the list and never count as an approval.

**Amended by [ADR 0021](0021-state-the-design-of-a-plan.md).** Each kind of record has a format number of its own.

This changes the notation of [ADR 0018](0018-guard-record-authoring.md) and [ADR 0019](0019-approve-in-one-question.md), and none of their rules. A seal still covers the path and every other byte of the file.

## 3. Alternatives considered

YAML at the top of the file is easy to parse. Git hosts show it as a wide table, a record would then have two notations, and links in it do not work. A Markdown table keeps the columns apart and grows wide with a long source. Hard line breaks would repair the quotation and leave its free text.

## 4. Consequences

A record says where it stands before its first section, in the file, on a Git host and in `faber ui`. Every status is one of five values, so commands and people read the same answer.

Older records are `unrecognized` until someone [converts them](../../guides/upgrades.md#convert-a-record). An approval of an older record does not survive its conversion on its own, because it covers exact bytes.

A comment is easy to overlook. Whoever deletes or changes it voids the approval, and `faber approve` says that the last approval can no longer be read.

[ADR Index](./)
