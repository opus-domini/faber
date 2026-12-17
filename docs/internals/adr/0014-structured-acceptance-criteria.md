# ADR 0014 — Keep acceptance examples under one criterion

- **Status:** Accepted
- **Date:** 2026-12-17

## 1. Context

A cutoff has several interesting instants. A screen can have a different layout at each width. An update has a dry run, a write and a second run with nothing left to do. In a single sentence it is easy to mistake an extra assertion for a new action. A plan validation and a review result already refer to a stable AC ID.

## 2. Decision

Use a titled Markdown list item for each AC and keep its requirement references on that line. Put steps, named scenarios and outlines with example tables inside the item. Use the Gherkin vocabulary for the steps. Add a Faber-specific constraint for a measurable invariant and keep explanatory notes at the end. The [authoring guide](../../project/specs.md#write-an-acceptance-criterion) defines the Markdown form.

The inspector owns the structure, the phase continued by each conjunction and the source lines. The [local interface](0012-serve-specs-on-loopback.md) reads those facts. Selecting a row substitutes values in one outline. It cannot run a test or record a result.

## 3. Alternatives considered

Inferring steps from punctuation fails on commands, multiple actions and translations. Giving each row an AC ID would turn adding a boundary example into a change to the plan and every review. Separate feature files would split the behavior and its requirement references across two sources.

## 4. Consequences

The requirements marker advances to v3. This changes the requirements format described in [ADR 0013](0013-separate-execution-record.md). There is one reader for the new form. Earlier records require explicit conversion. Preserve IDs, notes, validations, events and review decisions during conversion and verify the execution baseline before and after it. Historical evaluations retain the revision and evidence they originally judged.

A validation may cover several examples. A reviewer still writes one result per AC and names any failed or unverified case in the explanation. Behaviors needing separate judgments require separate IDs.

[ADR Index](./)
