# Working across sessions

**What can a new agent safely do next?** Follow the noon deadline through four sessions in a service with checkout and API callers. Each session is a fresh conversation, possibly with a different agent, and each one starts from the repository alone.

| Session | Skill | It ends with |
|---|---|---|
| [1 · Agree on scope](#session-1-agree-on-scope) | `faber-requirements` | Requirements and a scope decision |
| [2 · Evaluate the design](#session-2-evaluate-the-design) | `faber-plan` | A plan and a design decision |
| [3 · Implement in small steps](#session-3-implement-in-small-steps) | `faber-execution` | Verified milestones with evidence |
| [4 · Invite disagreement](#session-4-invite-disagreement) | `faber-review` | Findings and a verdict |

Coming from the tutorial? Go straight to [Resume without guessing](#resume-without-guessing).

<div class="guide-pair">

<div>

## Session 1. Agree on scope

> **Ask the agent** · `faber-requirements`
>
> Trace reservation checks at checkout and in the API. Which decisions need a person? Leave the code unchanged.

<p class="callout important"><strong>Human gate 1 · Example</strong> · Plan only<br>The owner approves the first revision of the requirements. Reject reservations at noon in both clients. Leave scheduled cleanup unchanged.</p>

Review the [two acceptance criteria](../guides/first-feature.md#fill-in-the-requirements). “Support expiry” would let the clients disagree. Record the [scope decision](../guides/first-feature.md#approve-the-scope) for the revision the owner actually read.

</div>

```mermaid
flowchart TB
  accTitle: From scope to proof
  accDescr: Scope approval allows planning. Design approval allows local work. The rule and its callers need separate checks. Review challenges the comparison.
  A{{"<b>1 · Scope approved</b><br/>Expired at noon"}}:::gate -->|Plan only| B{{"<b>2 · Design approved</b><br/>One rule · Local work only"}}:::gate
  B --> C("<b>3 · Domain</b><br/>Exact deadline"):::entry
  B --> D("<b>3 · Callers</b><br/>Checkout and API"):::entry
  C --> E("<b>4 · Review</b><br/>Would an inclusive deadline pass?"):::check
  D --> E
  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px
  classDef check fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
  classDef gate fill:#513619,stroke:#ffbe52,color:#f8fafc,stroke-width:1.5px
```

</div>

## Session 2. Evaluate the design

> **Ask the agent** · `faber-plan`
>
> Use the approved requirements. Trace both callers and propose milestones, failure cases and tests. How can we test time without waiting?

Look for a [plan with separate checks](../guides/plan-a-feature.md#write-the-milestones) for the isolated rule and both clients. Record [design approval](../guides/plan-a-feature.md#approve-the-design) only after the owner reviews that plan against the approved scope.

<p class="callout important"><strong>Human gate 2 · Example</strong> · Implement and verify locally<br>The technical owner approves the first plan revision with a shared rule and an injected clock. Commit and publication remain pending.</p>

A new persistence engine or incompatible public contract changes the risk. Revisit the affected decision and the [architectural track](lifecycle.md#proportionality-tracks).

## Session 3. Implement in small steps

Identify the starting revision and any uncommitted changes. Use the [three cases](../guides/first-feature.md) with your project’s native test runner.

> **Ask the agent** · `faber-execution`
>
> Recover the approved scope and design. Implement one milestone at a time. Record the revision, commands, results and uncertainty. Stop any work that would change the agreed behavior.

[Record the isolated result](../guides/record-evidence.md#record-the-result) if the named test ran and passed. Start a fresh conversation before testing either client.

## Resume without guessing

> **Tutorial** · [1 Start](../getting-started/quickstart.md) · [2 Requirements](../guides/first-feature.md) · [3 Plan](../guides/plan-a-feature.md) · [4 Test and record](../guides/record-evidence.md) · **5 Hand off**

**Try this request with a different agent.** Give it access to the checkout and to any decision record it may read. Keep the first pass read-only.

<div class="guide-pair">

<div>

> Run `faber version --json` first and wait for the result. If the required commands are available, read the project instructions, `specs/README.md` and the relevant `SKILL.md`. Run `faber check` and report any failed rule or hint. What passed, what remains open and who authorized the next step? Cite the evidence. Stop before writing.

```bash
faber check
faber status
faber status expire-stale-reservations
```

<p class="callout important"><strong>Decision to recover</strong> · Is client work authorized for this revision? Neither a green check nor a checked box supplies permission.</p>

</div>

```mermaid
flowchart TB
  accTitle: May I continue this work?
  accDescr: Look for the decisions that cover this diff. Recover a missing decision. Pause a material scope change. Otherwise continue within the approved scope.
  A("Check the decisions<br/>against this diff"):::entry --> B{{"Can you verify<br/>approval?"}}:::gate
  B --> C("<b>No</b> · Obtain the<br/>missing decision"):::stop
  B --> D{{"<b>Yes</b> · Still within<br/>approval?"}}:::gate
  D --> E("<b>No</b> · Pause only<br/>the affected work"):::stop
  D --> F("<b>Yes</b> · Continue<br/>locally"):::check
  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px
  classDef check fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
  classDef gate fill:#513619,stroke:#ffbe52,color:#f8fafc,stroke-width:1.5px
  classDef stop fill:#522137,stroke:#fd8095,color:#f8fafc,stroke-width:1.5px
```

</div>

### What a good answer cites

| Source | Finding in the exercise |
|---|---|
| `faber requirements show expire-stale-reservations` | The rule rejects noon. Both callers must agree even with a stale row. |
| `faber requirements show <id> --index --json` and `faber plan show <id> --index --json` | Both approvals cover the chosen records. The plan cites the current requirements digest. Check the named sources for limits on the authorized work. |
| `faber execution show expire-stale-reservations` | The isolated rule passed and the inclusive version failed as expected. The limit says that neither client was run. |
| `faber status expire-stale-reservations` | `M01.TASK02` and `M01.VAL02` remain open. A successful read can also return [unrecognized records](../reference/cli.md#record-states). |
| Working tree | Check the branch, baseline, tracked edits, deletions and new files against the tested revision. Re-run affected checks after a change. |

To [verify the handoff in the browser](../guides/spec-ui.md#check-the-reservation-rule), open `EV-001` in **Evidence**. Check which items it covers and what its limit leaves out, and compare its commit with the current checkout before relying on the result.

**With the lab approval**, the successor may verify the isolated rule. Client integration awaits a new decision and a real application. **With the service approval from session 2**, the successor can work on both callers locally. Neither decision permits publication.

### Keep the decision reachable

Record the actual source in each [approval](lifecycle.md#check-the-revision-before-advancing). Use a durable reference that the successor can read and keep private discussion out of public records. A conversation may explain a decision. It cannot replace the bound entry the CLI checks. Leave a frozen plan intact.

> Example for the service · The technical owner approved design v1 in the review of the linked plan revision. Branch `feat/reservation-expiry`. Local integration only. Cleanup unchanged. Compare the current diff to the reviewed base, then test both clients at noon.

Use actual links to the approved revision and base in your project. Recording a result changes the execution digest. The plan digest continues to identify the approved design. Compare both with the working tree. If a writer was interrupted, hand over the complete proposal, independently retained review reference, observed exit and receipt privately. A new session [checks what survived](../guides/troubleshooting.md#did-a-draft-edit-reach-the-file) before deciding what remains.

## Session 4. Invite disagreement

> **Ask the agent** · `faber-review`
>
> Review the scoped diff. Which test would catch a reservation accepted at noon? Trace a failed lookup through both clients. Report gaps and leave the implementation unchanged.

Once both clients exist, [review the actual diff](review.md#after-implementing-audit-the-diff). A client can bypass a perfectly tested domain rule. After any fixes and re-evaluation, use `faber-docs` to publish the current cutoff in the project’s guides within the approved scope.

## Choose the smallest process

A missing assertion for an already agreed deadline may only need a focused fix. Ask the agent which test would fail if the comparison allowed equality. If a test already protects it, report the evidence and stop. Changing the customer-visible deadline calls for a [scope decision](lifecycle.md#proportionality-tracks).
