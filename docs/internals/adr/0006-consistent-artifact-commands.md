# ADR 0006 — One command grammar for every record

- **Status:** Accepted
- **Date:** 2026-12-13

## 1. Context

People and agents resume work on different days. If a slug reused on a later day opened a second directory, one change would split into two histories. If each kind of record had its own verbs and its own output, an agent would have to learn the interface five times.

## 2. Decision

Use `faber <resource> <action>` for Markdown records. Each resource provides `new`, `list`, `show` and `check`. Creation prints a reusable ID. JSON exposes `kind`, `id` and `path` across all four actions.

A unique slug reuses its dated spec. An ambiguous slug stops before writing. Explicit dates select a specific start day. Four-digit selectors always refer to catalog IDs, even when a decision has a numeric slug. Setup, workspace cleanup and evidence updates keep their own verbs.

**Amended by [ADR 0008](0008-one-word-per-record.md).** A spec is created once, by its own command, and `new` on a record adds it to a spec that exists. A record, its skill and its command now share one word, which the alternatives below had set aside.

**Amended by [ADR 0019](0019-approve-in-one-question.md).** `faber approve` acts on a spec and takes the decision that waits, whichever record it is in.

## 3. Alternatives considered

Naming commands after skills would mix activities and file names. Starting a new directory on every day would break session continuity. A global list alone would hide the difference between a missing record and an entirely missing spec.

## 4. Consequences

Agents can transfer one learned sequence across five resources. An ID paired with its resource identifies a file. Markdown remains authoritative and structural checks cannot grant approval.

[ADR Index](./)
