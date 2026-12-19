# ADR 0017 — Guard edits to requirements drafts

- **Status:** Proposed
- **Date:** 2026-12-18

## 1. Context

A person can change a few words in Markdown. An agent adding a rule and its criterion must also allocate two IDs, keep the declarations in the right sections and check the link. A file can change between reading it and saving the result. A process can lose its reply after writing.

The [record grammar](0006-consistent-artifact-commands.md) and [record names](0008-one-word-per-record.md) already distinguish creating a file from reading or checking it. The [examples](0014-structured-acceptance-criteria.md), [decisions](0015-trace-spec-decisions.md) and [scope links](0016-trace-goals-and-risks.md) tell us how to locate and protect an existing declaration.

## 2. Decision

Offer a guarded editor for an explicitly selected pending draft before planning. Keep direct Markdown editing as the default. Advertise `requirements edit` alongside focused reads. Leave the browser read-only.

Accept a single JSON array on standard input, even for one operation. Allocate IDs and resolve temporary names within that request. Keep criterion bodies in Markdown. Allow an exact prose correction or one complete example value. A named row requires its key even when the old value is unique. The operator must confirm the request, actual row, destination and authority. A byte digest cannot identify the selector used.

Reinspect the proposed document and show each edit. To publish, recompute it under the project lock and require both the original and reviewed digests. Check dependencies, file identity, permissions and staged bytes before replacing the record. A successful edit can leave unrelated sections incomplete.

Keep verification in the CLI. After the writer stops, [`requirements reconcile`](../../reference/cli.md#faber-requirements-reconcile) checks the saved proposal and receipt against the current record without writing. The skill asks the operator to assess intent, authority and possible reversions.

## 3. Alternatives considered

An action-first or family-first command makes one short addition easy to discover. Both still need a batch operation for linked changes. Explicit IDs in Markdown fragments make agents coordinate allocation. A complete Markdown copy with the same preview and publication guards gives authors more latitude and deserves a fair comparison. An unrestricted editor save cannot establish the same concurrency guarantees.

Embedding recovery scripts in skills requires extra tools and joins observations from separate reads. Reusing the Go editor and inspecting one revision avoids both sources of error.

## 4. Consequences

The file remains the record. A manual save outside the lock can still race the final replacement. Identical bytes can conceal a revert. A timeout can leave a writer running. Wait for termination, reread the current items and check the same revision before deciding what survived. Preserve ambiguous changes for the owner.

Changing the skill default requires separate owner acceptance after a comparison with productive, equally guarded alternatives. Evaluate final correctness, first attempts and total tokens including retries for each task. A single unintended publication disqualifies a contender. Inconclusive results leave the default in place.
