# Compare engineering workflows

**The reservation test passed, but checkout still accepts an expired reservation.** You take over in a fresh session. Which code did the test cover? After a fix, how can you tell which revision passed review?

Select a product to compare its [documented workflow](#scope-and-sources) with Faber's and hide matching entries.

<div class="workflow-comparison">

<p class="comparison-key"><span><strong>✓</strong> Included</span><span><em>Optional</em> or available in the named mode</span><span>— Unconfirmed by the sources below</span></p>

| Feature | Faber | GitHub Spec Kit | OpenSpec | Superpowers | Kiro Specs |
|---|:---:|:---:|:---:|:---:|:---:|
| Save requirements and tasks in Markdown | ✓ | ✓ | ✓ | ✓ | ✓ |
| Use coding agents from different vendors | ✓ | ✓ | ✓ | ✓ | — |
| Check plans against a project constitution | — | ✓ | — | — | — |
| Generate custom requirements checklists | — | Optional | — | — | — |
| Merge requirement changes into a living spec | — | — | ✓ | — | — |
| Validate spec structure via CLI | ✓ | — | ✓ | — | — |
| Match criteria to planned checks via CLI | ✓ | — | — | — | — |
| Prescribe test-first development | — | On request | — | ✓ | — |
| Generate property tests from requirements | — | — | — | — | IDE, optional |
| Run independent tasks in parallel | — | Marked tasks | — | Separate skill | Run all |
| Require a passing test command to log completion | — | — | — | Native | — |
| Assign a separate reviewer per task | — | — | — | Subagents | — |
| Review the code against the requirements | ✓ | ✓ | Optional | ✓ | On request |
| Show progress in a dedicated browser or IDE view | ✓ | — | — | — | ✓ |
| Query saved progress as JSON via CLI | ✓ | Workflow runs | ✓ | — | — |
| Reject stale edits when recording evidence | ✓ | — | — | — | — |
| Keep review verdicts by revision in Markdown | ✓ | — | — | — | — |

</div>

## What the next session can recover

<div class="comparison-progress">

| Workflow | Where to read the agreed behavior | Where to find progress |
|---|---|---|
| Faber | A dated spec's `requirements.md` | `execution.md` and the [read-only browser view](../guides/spec-ui.md) |
| GitHub Spec Kit | The active feature's `spec.md` | [Checkboxes in `tasks.md`](https://github.com/github/spec-kit/blob/v1.5.1/templates/commands/implement.md) |
| OpenSpec | A change's [spec deltas](https://openspec.dev/docs/schemas/spec-driven) | `tasks.md` and the [terminal dashboard](https://openspec.dev/docs/cli#openspec-view) |
| Superpowers | The [design document](https://github.com/obra/superpowers/blob/v7.1.0/skills/brainstorming/SKILL.md) | [Local `progress.md`](https://github.com/obra/superpowers/blob/v7.1.0/skills/executing-plans/SKILL.md) and Git history |
| Kiro Specs | A feature spec's `requirements.md` | `tasks.md` and the [task view](https://kiro.dev/docs/specs/) |

</div>

**Faber** suits a team that needs to explain a result across revisions. In [`faber ui`](../guides/spec-ui.md#check-the-reservation-rule), open **Trace** to follow an [acceptance criterion](../project/specs.md#write-an-acceptance-criterion) from its examples to its planned check and evidence. The reservation rule (`AC-01`) passed in isolation. The check for checkout and the API (`AC-02`) is still open.

Your team runs the tests and [records the results](../guides/record-evidence.md#record-the-result) in `execution.md`, leaving the approved `plan.md` intact. After a fix, a reviewer [adds another evaluation](../workflow/review.md#close-the-loop) to `review.md`. **Review** shows the original blocked revision and the later verdict. A local approval leaves CI and deployment unverified.

<div class="comparison-notes">

- **GitHub Spec Kit** · A project constitution guides planning across features. Check [which feature is active](https://github.github.io/spec-kit/quickstart.html) before resuming. [Converge](https://github.com/github/spec-kit/blob/v1.5.1/templates/commands/converge.md) rechecks completed work and appends tasks for gaps it finds.
- **OpenSpec** · [Apply](https://openspec.dev/docs/quickstart#step-4-apply) resumes at the first unchecked task. If your team maintains one current spec per capability, [Archive](https://openspec.dev/docs/quickstart#step-5-archive) can merge the changes into those specs and keep the change folder for later inspection.
- **Superpowers** · Both [execution modes](https://github.com/obra/superpowers/blob/v7.1.0/skills/writing-plans/SKILL.md) use test-first development. Native runs a test command before recording completion. Subagent-driven development adds a reviewer per task. Both resume from a local log that stays out of Git and [is removed after final review and fixes](https://github.com/obra/superpowers/blob/v7.1.0/skills/subagent-driven-development/references/final-review.md).
- **Kiro Specs** · [Sync Files](https://kiro.dev/docs/specs/best-practices/) can recognize work from another session. **Run all Tasks** schedules unfinished required tasks by dependency and runs independent ones together. In Faber, the team chooses what to run next.

</div>

## Scope and sources

Checked on 2026-12-17 against Faber's implementation and the other projects' published feature workflows. A check mark can describe agent instructions or a tool-enforced check. Custom extensions, hooks and prompts are out of scope.

- **Faber** · [Agents](../workflow/harness.md#connect-your-agent) · [Plan coverage](../guides/plan-a-feature.md#check-the-trace) · [Status](../reference/cli.md#faber-status) · [Recording evidence](../reference/cli.md#faber-execution-record) · [Review history](../workflow/review.md)
- **GitHub Spec Kit 1.5.1** · [Integrations](https://github.github.io/spec-kit/index.html) · [Core workflow](https://github.github.io/spec-kit/reference/agentic-sdd.html) · [Test and parallel tasks](https://github.com/github/spec-kit/blob/v1.5.1/templates/commands/tasks.md) · [Workflow run status](https://github.github.io/spec-kit/workflows/cli.html)
- **OpenSpec** · [Agents](https://openspec.dev/docs/supported-tools) · [Core and optional skills](https://openspec.dev/docs/skills) · [Task counts](https://openspec.dev/docs/cli#openspec-list) · [Validation](https://openspec.dev/docs/cli#openspec-validate)
- **Superpowers 7.1.0** · [Agents](https://github.com/obra/superpowers/blob/v7.1.0/README.md) · [Parallel dispatch](https://github.com/obra/superpowers/blob/v7.1.0/skills/dispatching-parallel-agents/SKILL.md) · [Test-first development](https://github.com/obra/superpowers/blob/v7.1.0/skills/test-driven-development/SKILL.md) · [Native test command](https://github.com/obra/superpowers/blob/v7.1.0/skills/executing-plans/scripts/task-done) · [Subagent review](https://github.com/obra/superpowers/blob/v7.1.0/skills/subagent-driven-development/SKILL.md)
- **Kiro Feature Specs** · [Requirements and design](https://kiro.dev/docs/specs/feature-specs/) · [Property tests](https://kiro.dev/docs/specs/correctness/) · [Review with #spec](https://kiro.dev/docs/specs/best-practices/)
