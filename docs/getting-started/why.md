# Why Faber?

A checkout bug resurfaces a week after a change. The diff shows a comparison. Who chose the deadline? Was the API tested too? The original conversation lives in someone else's account.

## What a handoff costs

| Question | What to leave for the next session |
|---|---|
| Why reject at noon? | Requirements with the exact boundary and a reference to the owner's decision. |
| Can checkout ship? | Separate checks for the rule and its callers in the plan, with the results, their commit and their limits in the execution record. |
| What failed in review? | A finding with a reproducible failure and a later assessment of the fix. |
| What should users rely on today? | A maintained guide that describes the current behavior. |

```mermaid
sequenceDiagram
  accTitle: The repository outlives the conversation
  accDescr: Earlier sessions leave the decision, the tested and untested work and the review finding in the repository. Their conversation ends. A later session asks the repository and learns what passed and what is still open.
  participant A as Earlier sessions
  participant R as Repository
  participant B as Next session
  A->>R: requirements.md · the boundary and who decided it
  A->>R: plan.md · checks for the rule and its callers
  A->>R: execution.md · the isolated test passed
  A->>R: review.md · the finding and its repair
  Note over A: The conversation ends
  B->>R: faber status
  R-->>B: What passed and what is still open
```

A Markdown checklist can tell the next engineer that a task is done. To understand what that means, they need the rule, the check and the revision it ran on. Faber checks the links between those records. Your team still has to write down the decisions and keep the evidence current.

Try a handoff with the [browser UI](../guides/spec-ui.md#check-the-reservation-rule). Ask someone who missed the conversation to find the untested caller. They can inspect the result in **Trace** and read the exact lines in **Read**. An agent can get the same open items from `faber status`.

## Is the cost justified?

| Situation | What to do |
|---|---|
| Several sessions, agents or reviewers touch the change | Try a [cold handoff](../workflow/sessions.md#resume-without-guessing). Ask a new contributor to recover the next task and the limits of their permission. |
| A small, obvious fix | Take the [fast track](../workflow/lifecycle.md#proportionality-tracks). A focused test and a short explanation may be enough. |
| An established process already covers this | [Compare workflows](comparison.md) before adding a second place to record the same decisions. |

## What Faber leaves alone

Faber never runs your code or chooses your tools. It [adopts a repository](adoption.md) at any age, including one that holds only documentation, and it leaves the language, the build and the CI to the team.
