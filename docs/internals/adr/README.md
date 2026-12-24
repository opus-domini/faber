# Architecture decisions

Each record explains a choice that constrains how Faber works across repositories.

| ID | Decision | Status | Date | Relationships |
|---|---|---|---|---|
| 0001 | [A portable engineering workflow](0001-portable-workflow.md) | Accepted | 2026-12-12 | Foundation |
| 0002 | [Ownership and safe updates](0002-file-ownership.md) | Accepted | 2026-12-12 | Extends [0001](0001-portable-workflow.md) |
| 0003 | [Records, documentation and local work](0003-records-and-workspace.md) | Accepted | 2026-12-12 | Extends [0001](0001-portable-workflow.md) and [0002](0002-file-ownership.md) |
| 0004 | [Verified adoption and workspace ownership](0004-verified-adoption.md) | Accepted | 2026-12-12 | Extends [0002](0002-file-ownership.md) and [0003](0003-records-and-workspace.md) |
| 0005 | [Executable engineering workflow](0005-executable-engineering-workflow.md) | Accepted | 2026-12-12 | Extends [0003](0003-records-and-workspace.md) |
| 0006 | [One command grammar for every record](0006-consistent-artifact-commands.md) | Accepted | 2026-12-13 | Extends [0005](0005-executable-engineering-workflow.md) |
| 0007 | [Skill names and CLI commands](0007-skill-namespace.md) | Accepted | 2026-12-13 | Extends [0006](0006-consistent-artifact-commands.md) |
| 0008 | [One word for each record](0008-one-word-per-record.md) | Accepted | 2026-12-14 | Amends [0006](0006-consistent-artifact-commands.md) and [0007](0007-skill-namespace.md) |
| 0009 | [The portal has two owners](0009-portal-ownership.md) | Accepted | 2026-12-14 | Extends [0002](0002-file-ownership.md) |
| 0010 | [Faber ships the latest stable version of everything](0010-latest-stable-versions.md) | Accepted | 2026-12-14 | Extends [0009](0009-portal-ownership.md) |
| 0011 | [Render a spec as one offline snapshot](0011-offline-spec-snapshots.md) | Superseded by 0012 | 2026-12-15 | Amends [0008](0008-one-word-per-record.md) |
| 0012 | [Serve the specs in an interface on loopback](0012-serve-specs-on-loopback.md) | Accepted | 2026-12-15 | Supersedes [0011](0011-offline-spec-snapshots.md), extends [0010](0010-latest-stable-versions.md) |
| 0013 | [Keep execution history beside the plan](0013-separate-execution-record.md) | Accepted | 2026-12-17 | Extends [0005](0005-executable-engineering-workflow.md), [0008](0008-one-word-per-record.md) and [0012](0012-serve-specs-on-loopback.md) |
| 0014 | [Keep acceptance examples under one criterion](0014-structured-acceptance-criteria.md) | Accepted | 2026-12-17 | Amends [0013](0013-separate-execution-record.md), extends [0012](0012-serve-specs-on-loopback.md) |
| 0015 | [Trace decisions beside the rules they affect](0015-trace-spec-decisions.md) | Accepted | 2026-12-18 | Amends [0013](0013-separate-execution-record.md) and [0014](0014-structured-acceptance-criteria.md) |
| 0016 | [Trace goals and risk responses in requirements](0016-trace-goals-and-risks.md) | Accepted | 2026-12-18 | Amends [0015](0015-trace-spec-decisions.md) |
| 0017 | [Guard edits to requirements drafts](0017-guarded-requirements-authoring.md) | Superseded by 0025 | 2026-12-18 | Extends [0006](0006-consistent-artifact-commands.md), [0008](0008-one-word-per-record.md), [0014](0014-structured-acceptance-criteria.md), [0015](0015-trace-spec-decisions.md) and [0016](0016-trace-goals-and-risks.md) |
| 0018 | [Bind each record change to its scope and reviewed proposal](0018-guard-record-authoring.md) | Proposed | 2026-12-19 | Extends [0016](0016-trace-goals-and-risks.md) and [0017](0017-guarded-requirements-authoring.md) |
| 0019 | [A person approves with one command](0019-approve-in-one-question.md) | Accepted | 2026-12-22 | Amends [0006](0006-consistent-artifact-commands.md) and [0018](0018-guard-record-authoring.md) |
| 0020 | [One list of fields under every title](0020-one-list-of-fields.md) | Accepted | 2026-12-22 | Amends [0018](0018-guard-record-authoring.md) and [0019](0019-approve-in-one-question.md) |
| 0021 | [State the design of a plan in fields of its own](0021-state-the-design-of-a-plan.md) | Accepted | 2026-12-23 | Amends [0020](0020-one-list-of-fields.md) |
| 0022 | [Compute the progress of an execution from its evidence](0022-compute-the-progress-of-an-execution.md) | Accepted | 2026-12-23 | Amends [0013](0013-separate-execution-record.md) |
| 0023 | [Compute where a review stands from its evaluations](0023-compute-the-verdict-of-a-review.md) | Accepted | 2026-12-23 | Amends [0013](0013-separate-execution-record.md) and [0018](0018-guard-record-authoring.md) |
| 0024 | [Answer one question in a research](0024-answer-one-question-in-a-research.md) | Accepted | 2026-12-23 | Amends [0018](0018-guard-record-authoring.md) |
| 0025 | [Write the records in Markdown, in one grammar](0025-write-the-records-in-markdown.md) | Accepted | 2026-12-24 | Supersedes [0017](0017-guarded-requirements-authoring.md), amends [0015](0015-trace-spec-decisions.md) and [0018](0018-guard-record-authoring.md) |
