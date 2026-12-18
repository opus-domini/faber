# ADR 0016 — Trace goals and risk responses in requirements

- **Status:** Accepted
- **Date:** 2026-12-18

## 1. Context

A rule can serve several goals. One safeguard can protect against several risks. Readers need to find that rule from either risk, see the specific case that a test exercises and identify who accepted any remaining consequence. Reordering paragraphs used to break those references.

## 2. Decision

Keep goals, non-goals and risks in [requirements](../../project/specs.md#trace-goals-and-risks). Assign stable local IDs when a reader will cite an item. Leave ordinary prose alone. A rule may cite goals. Obligations and invariants remain FRs and NFRs, the only families an acceptance criterion can cover.

Keep each mitigation and check under its risk, in reading order. A mitigation may cite rules. A check cites criteria. Reuse a rule by reference. Questions and decisions may affect these items and amendments may change them. A decision accepting a consequence must say so in its own words.

The inspector validates the declarations and resolves the relationships. The CLI and local interface use that inspection. Read pairs each response with its own links and preserves access to the original Markdown.

## 3. Alternatives considered

A separate register would require a second document to understand the requirements. Independent mitigation IDs would duplicate rules and invite competing progress counts. Assigning IDs to every bullet would turn illustrations and discussion into declarations.

## 4. Consequences

Requirements and plan both use version 5 because a technical decision can refer to a goal, exclusion or risk. This amends [ADR 0015](0015-trace-spec-decisions.md). The [criterion](0014-structured-acceptance-criteria.md) remains the unit of judgment. Neither a linked rule nor a passing example closes a risk.

There is one reader for each format. [Explicit conversion](../../guides/upgrades.md#convert-scope-and-choices) preserves the original evidence and judgments. Verify the original requirements and plan against both execution digests before changing a pinned record. Label retrospective references and preserve uncertainty about the original author's intent.
