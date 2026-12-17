# Compare engineering workflows

Select your current tool to see only the differences with Faber, from planning through review.

<div class="workflow-comparison">

<p class="comparison-key"><span><strong>✓</strong> Included</span><span><em>Optional</em> or available in the named mode</span><span>— Outside the documented workflow</span></p>

| Feature | Faber | GitHub Spec Kit | OpenSpec | Superpowers | Kiro Specs |
|---|:---:|:---:|:---:|:---:|:---:|
| Write requirements and tasks in Markdown | ✓ | ✓ | ✓ | ✓ | ✓ |
| Use coding agents from different vendors | ✓ | ✓ | ✓ | ✓ | — |
| Check plans against a project constitution | — | ✓ | — | — | — |
| Generate checklists to assess requirements | — | Optional | — | — | — |
| Merge requirement deltas into a living spec | — | — | ✓ | — | — |
| Validate document structure via CLI | ✓ | — | ✓ | — | — |
| Match criteria to plan checks via CLI | ✓ | — | — | — | — |
| Prescribe test-first development | — | On request | — | ✓ | — |
| Generate property tests from requirements | — | — | — | — | IDE only |
| Auto-schedule parallel tasks by dependency | — | — | — | — | ✓ |
| Gate task completion on a test command | — | — | — | Native mode | — |
| Assign a separate reviewer per task | — | — | — | Subagent mode | — |
| Review the code against the requirements | ✓ | ✓ | Optional | ✓ | On request |
| Resume unfinished tasks in a new session | ✓ | ✓ | ✓ | ✓ | ✓ |
| Query saved progress as JSON via CLI | ✓ | Workflow runs | ✓ | — | — |
| Reject stale edits when recording evidence | ✓ | — | — | — | — |
| Retain verdicts by revision after delivery | ✓ | — | — | — | — |

</div>

## What changes if you use Faber?

`faber plan check` flags [criteria without a planned check](../guides/plan-a-feature.md#check-the-trace). Your agent or CI runs the tests. When a fix needs another review, [append a new assessment](../workflow/review.md#close-the-loop) and keep the original finding.

<div class="comparison-notes">

- **GitHub Spec Kit** · [Converge](https://github.com/github/spec-kit/blob/v1.5.0/templates/commands/converge.md) rechecks completed tasks and adds gaps to `tasks.md`. A Faber reviewer records a failed criterion in `review.md`. The team decides what to reopen in `plan.md`.
- **OpenSpec** · [Sync and archive](https://openspec.dev/docs/quickstart) update the current spec and preserve the change folder. A Faber spec stays with its dated plan, test evidence and reviews. If you use both, link to the current requirement.
- **Superpowers** · In native mode, [`task-done`](https://github.com/obra/superpowers/blob/v7.1.0/skills/executing-plans/scripts/task-done) runs a test command before logging success. Both modes [remove the local log](https://github.com/obra/superpowers/blob/v7.1.0/skills/subagent-driven-development/references/final-review.md) after final review and fixes. `faber execution record` saves the result you supply and rejects an outdated plan.
- **Kiro Specs** · [Run all Tasks](https://kiro.dev/docs/specs/) schedules independent tasks together. With Faber, [read the plan and open findings](../reference/cli.md#faber-status) and choose which agent runs the next task.

</div>

## One change, other names

Each tool has its own word for one change. If you come from one of them, this is what a Faber [spec](../project/specs.md) corresponds to.

| Tool | One change is called | What must be true is written in |
|---|---|---|
| Faber | A spec | `requirements.md` |
| GitHub Spec Kit | A feature | `spec.md` |
| OpenSpec | A change | Spec deltas inside the change |
| Superpowers | A design doc and a plan | The design doc |
| Kiro Specs | A spec | `requirements.md` |

Names as documented on 2026-12-14 by [Spec Kit](https://github.github.io/spec-kit/quickstart.html), [OpenSpec](https://openspec.dev/docs/quickstart), [Superpowers](https://github.com/obra/superpowers/blob/main/skills/brainstorming/SKILL.md) and [Kiro](https://kiro.dev/docs/specs/).

## Scope and sources

Reviewed 2026-12-13 using the documented feature workflows. A step can be guided by an agent or enforced by a tool. Custom extensions, hooks and prompts are outside this comparison.

- **Faber** · [Skills](../reference/skills.md) · [CLI checks](../reference/checks.md) · [Review history](../workflow/review.md)
- **GitHub Spec Kit 1.5.0** · [Integrations](https://github.github.io/spec-kit/index.html) · [Core workflow](https://github.github.io/spec-kit/reference/agentic-sdd.html) · [Test tasks](https://github.com/github/spec-kit/blob/v1.5.0/templates/commands/tasks.md) · [Workflow status](https://github.github.io/spec-kit/workflows/cli.html)
- **OpenSpec** · [Agents](https://openspec.dev/docs/supported-tools) · [Default schema](https://openspec.dev/docs/schemas/spec-driven) · [Core and optional skills](https://openspec.dev/docs/skills) · [CLI](https://openspec.dev/docs/cli)
- **Superpowers 7.1.0** · [Installation](https://github.com/obra/superpowers/blob/v7.1.0/README.md) · [Test-driven development](https://github.com/obra/superpowers/blob/v7.1.0/skills/test-driven-development/SKILL.md) · [Subagent review](https://github.com/obra/superpowers/blob/v7.1.0/skills/subagent-driven-development/SKILL.md)
- **Kiro Feature Specs** · [Custom agents](https://kiro.dev/docs/custom-agents/) · [Workflows](https://kiro.dev/docs/specs/feature-specs/) · [Property tests](https://kiro.dev/docs/specs/correctness/) · [Review with #spec](https://kiro.dev/docs/specs/best-practices/)
