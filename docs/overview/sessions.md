# Working with AI agents

Start a session with a decision the team needs to make. Tell the agent what it can inspect, what it may change and where to stop. The following prompts are examples in ordinary language. The [skills catalog](/reference/skills.md#using-skills-with-your-agent) explains how to load the corresponding instructions.

## Choose the smallest process

For a missing assertion on an existing health endpoint, try a focused request.

> Read the health handler and its tests. What would still pass if the service returned 503 with a healthy body? Show me the gap before editing anything.

If the requirement already exists and the test is weak, a focused test change fits the fast track. If the test already protects the response, report the evidence and stop. A request to change what clients see deserves a separate decision.

For the standard track, use the [service from the quickstart](/getting-started/quickstart.md). It has a CLI, HTTP and SQLite. It has no flag feature yet. Agree on a baseline commit under your repository's policy before starting implementation.

The [working example](/guide/first-feature.md) shows one outcome. Try the prompts before looking at its source.

## Session 1 — agree on scope

> Use sdlc-specify. Investigate what it would take to read a feature flag from the CLI and HTTP. Include an optional expiry. Identify decisions a person needs to make. Do not change code.

A useful answer names a disputed case. A flag expires at noon. A request arrives at exactly noon. Should the result still be active?

**Human gate 1.** The product owner could decide as follows.

> At the deadline the flag is off. A missing key is different from a disabled flag. Both clients must agree. I approve the read-only scope and these acceptance criteria in revision 1 of the spec. Leave administration and rollout out of scope. Prepare the plan only.

Write this behavior as acceptance criteria. A spec that just says “support expiry” cannot resolve a disagreement in review.

## Session 2 — evaluate the design

> Use sdlc-plan with the approved spec. Trace callers and propose milestones, failure cases and tests. Explain what would force changes to unrelated health tests.

Ask why the CLI and HTTP handler would each need their own clock calculation. Look for one rule, one small lookup contract and separate mappings at the edges. The [architecture guide](/application/architecture.md) explains that choice.

**Human gate 2.** Compare the plan to the approved scope. A possible decision is “Use the current SQLite adapter and a shared evaluator. I approve revision 1 of this plan for local implementation and verification. Leave commits and publication pending.”

A new persistence engine or incompatible public contract changes the risk. Revisit the affected decision and the [architectural track](/overview/sdlc-model.md#proportionality-tracks) before proceeding.

## Resume without guessing

Suppose the next agent has a fresh context. Keep the handoff in the existing conversation, plan or PR. An approved revision can be an exact commit or a clearly identified working diff with a recoverable decision. Avoid copying private conversations into public records.

| Recover | Example from this exercise |
|---|---|
| Problem and boundary | Read flags. No writes through the API. |
| Approval evidence | The two decisions above cover revision 1 of the spec and plan, including the exclusive deadline. |
| Current work | On `feat/flag-lookup`, the working diff adds only `internal/flags/flags.go` and `internal/flags/flags_test.go` to the baseline. |
| Verified so far | On that diff, `./scripts/go-test-nonempty.sh TestExpiry -count=1 -run '^TestExpiry$' ./internal/flags` passed before, at and after expiry. SQLite is still unverified. |
| Next permitted action | Implement the SQLite lookup locally. No Git publication was authorized. |

This handoff is illustrative. In a real handoff, identify the exact baseline and attach the diff or point to its revision. If the decision still covers the work, continue. If the plan now calls for a write endpoint, pause that addition. If only the plan file survives and no approval can be recovered, report the missing decision. Do not infer consent from a checkbox or ask twice for a decision still in force.

## Session 3 — implement in small steps

> Use sdlc-implement. Recover the approved scope and design first. Work one milestone at a time. Name the revision, commands, results and remaining uncertainty. Stop if the proposed behavior changes.

Start with an instant just before expiry, equality and just after. Exercise the database adapter on real rows. Compare how both callers handle missing records. Record the actual outcome after the latest edit. Leave remote CI and a release open until someone verifies those phases.

## Session 4 — invite disagreement

> Use sdlc-review on the complete scoped diff. Try to make the tests pass with a wrong decision at the deadline. Trace a storage failure through both callers and identify work the checks could not verify. Report findings without changing the implementation.

An independent reader could notice that tests try yesterday and tomorrow but never exactly noon. Return the finding to implementation. Verify that the test fails with an inclusive comparison and passes after the fix. Append the re-evaluation to the review. Use `sdlc-docs` to capture the permanent contract and the reason for the strict deadline.

Read [adversarial review](/overview/review.md) for the distinction between challenging a design and auditing a diff.
