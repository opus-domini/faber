# Adversarial review

A useful reviewer tries to find a condition under which the team would make a wrong decision. Start with one claim you could disprove.

## Before implementing — challenge a costly choice

Should every new query become a method on one storage interface? Invite independent reviewers to examine different costs. One follows callers, one examines failures, another asks what a small utility would have to maintain. Give them the same proposal and keep the first reviews independent.

A counterexample is a flag lookup that forces the health test to implement a method it never calls. Compare the smallest alternative, a lookup contract at the consumer. Share the strongest objections once. Record the decision, its cost and the condition that would change it in the existing specification, plan or ADR. A single agent can run a useful pre-mortem, but label it as one perspective.

Reserve `sdlc-challenge` for expensive choices. A question that a focused test can settle usually needs the test.

## After implementing — audit the diff

Give `sdlc-review` the scope, accepted criteria, plan and actual diff. Prefer a fresh context. The reviewer owns the report. Implementation owns the fix.

| Claim | Counterexample to try | What would count as evidence |
|---|---|---|
| A failed ping is visible to clients | Keep HTTP 503 but report `ok` in the body | A response assertion fails for the wrong field |
| Storage errors stay private | Return the injected driver message in another JSON field | The test rejects the leaked marker anywhere in the body |
| The flag is off at expiry | Replace strict comparison with inclusive comparison | The equality case fails while neighboring instants still pass |
| A required test ran | Misspell its filter | The [named runner](/guide/verification.md#miss-the-test) exits nonzero |
| A new domain stays independent | Import HTTP in a compilable file | The intended dependency rule names that import |

A reviewer can request these experiments. Make deliberate mutations in an isolated exercise or during implementation. Keep the reviewed checkout intact.

## Preserve the evidence

A command named “check” can write files. Inspect its prerequisites. A generated web build can replace tracked assets in `internal/ui/dist`. When that could affect the review, use a [detached sibling worktree](/reference/workspace.md#git-worktree-policy). Record the original status and reproduce the scoped changes, including new files, deletions and modes. Compare the result before running the checks and verify the original tree afterward. If you cannot reproduce the change, say exactly what remains unverified.

## Close the loop

An actionable finding identifies a file, a failing condition, its consequence and a check that would detect a repair. A passing package alone says little about a missing assertion. Return findings to the implementer and [re-evaluate the repaired diff](/overview/sdlc-model.md#post-review-remediation-loop). Keep the previous verdict readable.
