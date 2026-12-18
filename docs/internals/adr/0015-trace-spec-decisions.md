# ADR 0015 — Trace decisions beside the rules they affect

- **Status:** Accepted
- **Date:** 2026-12-18

## 1. Context

A reader returning to a spec can mistake a proposed default for an approved answer. A review can close a finding before the owner confirms a change to the acceptance test. The documents must preserve who said what, when and with which authority. The same history must be intelligible in a plain editor and in the local interface.

## 2. Decision

Keep scope questions, decisions and amendments in the last numbered section of requirements. Keep technical decisions in section 2 of the plan. Assign each declaration a stable ID within the spec. The answering record owns the link. Only an explicit delegation lets a plan answer a question. A direct choice can stand alone.

Resolve relationships in the inspector. Check requirements independently before applying the plan. Discard conflicting outcomes and report their source lines. A deferral stands until an explicit replacement. Read and status use the same inspection. The [record guide](../../project/specs.md#trace-a-choice) describes the Markdown.

## 3. Alternatives considered

A sixth file would add a second place to look for the reason behind a rule. Matching similar prose would infer approval when a suggestion happens to match the implementation. Storing the answer in both records would require rewriting scope to finish a plan. Exempting the last section from the digest would allow an unnoticed change after execution began.

## 4. Consequences

Requirements and plan advance to v4 together. This amends the formats in [ADR 0013](0013-separate-execution-record.md) and [ADR 0014](0014-structured-acceptance-criteria.md). Keep one reader per kind. Historical conversion requires verified inputs, a comparison with preserved originals and an explicit account of missing information. Earlier evaluations retain their original meaning. The [loopback interface](0012-serve-specs-on-loopback.md) stays read-only.

A human still checks whether the decision fits the delegation and whether an approval covers this revision. Execution pins both complete files from creation. A later observation can report a confirmation. A changed baseline requires a linked spec.

[ADR Index](./)
