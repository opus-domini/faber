# ADR 0007 — Skill names and CLI commands

- **Status:** Accepted
- **Date:** 2026-12-13

## 1. Context

A project can use several sets of agent skills. A generic name like `review` gives the engineer little help choosing between the team's own review process and the one that records evidence for a Faber spec.

## 2. Decision

Use `faber-<activity>` for the [shared skills](../../reference/skills.md). The directory name and the `name` in `SKILL.md` must match. Keep the [CLI grammar](0006-consistent-artifact-commands.md) for operations on files.

For example, `faber-implement` guides an agent through one milestone. The agent runs `faber plan record` to record the evidence.

**Amended by [ADR 0008](0008-one-word-per-record.md).** A skill that writes a record takes the word of that record, as `faber-requirements` does. The other skills keep the name of their activity.

## 3. Alternatives considered

A generic prefix such as `sdlc-` would group unrelated workflows together. Naming skills after CLI commands would imply that a command like `faber review check` can assess the implementation. The command checks the report.

## 4. Consequences

People can find the catalog by product name across agents. A tool without skill discovery can read the same file by path. Keep team skills under distinct names.

[ADR Index](./)
