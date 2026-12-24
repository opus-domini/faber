# ADR 0018 — Bind each record change to its scope and reviewed proposal

- **Status:** Proposed
- **Date:** 2026-12-19

## 1. Context

An agent receives permission to change one part of a record. It can select the wrong example, publish a valid but unintended change or lose the reply after writing. A reviewer may be permitted to write only the review. A reader needs to see which rule led to a change and which work addresses it, even without running Faber.

## 2. Decision

Use one current format for each record. Requirements and plans use v6. Identify each citable consequence as an impact. It can name its source rules. A task can name the impacts it addresses. Trace those relationships separately from acceptance and progress. Reserve removed IDs in the record. A different format remains available as source and requires an explicit conversion outside the reader.

Keep meaning and authorization with the author. The CLI lists supported actions, fields, phases and refusal conditions before project inspection. It accepts typed operations with a separate description of the authorized scope. Compare the proposal with the request, retain its review reference separately and submit the original proposal. Under the project lock the CLI reproduces the transition and checks the exact inputs, dependencies, selectors and result before replacing a file. Record an explicit, sourced decision on the precise requirements before planning and on the plan before execution. An approved change requires renewed approval. The first execution record freezes both inputs.

**Amended by [ADR 0019](0019-approve-in-one-question.md).** An approval no longer goes through this protocol. A person records it with `faber approve`, which shows the text and what changed since the last approval.

**Amended by [ADR 0020](0020-one-list-of-fields.md).** Every record opens with one list of fields.

**Amended by [ADR 0023](0023-compute-the-verdict-of-a-review.md).** A review no longer goes through this protocol. One command writes a whole evaluation against a digest, like an entry of evidence.

**Amended by [ADR 0024](0024-answer-one-question-in-a-research.md).** A research no longer goes through this protocol. The author writes the Markdown and a check names what is missing.

**Amended by [ADR 0025](0025-write-the-records-in-markdown.md).** Requirements and plans no longer go through this protocol either, and no record reserves removed IDs. ADRs, pages of documentation and previews still do. No operation is a default of the skills any more, so the evidence that a default needed goes away too.

Keep proposals available through standard output. Saving one is an explicit action in a fresh private location. Review operates without a private archive. After an interruption inspect the writer state, receipt and current effects independently. Preserve uncertainty and never replay automatically. Keep execution events, reassessments and creation as distinct commands.

Match adoption evidence to the risk of the operation. Test reads locally, share representative agent workflows across related edits and add targeted failure and recovery cases for sensitive changes. Evaluate a batch at its highest impact. Compare effects and reports independently. Require independent review and an explicit owner decision for each change to the installed defaults.

## 3. Alternatives considered

A formatting recipe in a skill would duplicate the parser and leave validation until after the write. Two content digests could match despite a different selector. A separate tracking database would move the history away from the Markdown an engineer reviews.

## 4. Consequences

Older drafts need deliberate conversion, including an independent check of any historical pins. Upgrading the harness leaves project records alone. The read-only UI can expose navigation, missing links and unavailable projections from the same inspection as the CLI.

A consistent misunderstanding of intent can still pass the mechanical checks. The declared role cannot prove identity. Uncooperative editors can race the last filesystem operation. A document and its catalog can be published separately, so recovery must identify what remains by path. Matching bytes cannot establish who wrote them or whether another writer is still waiting.
