# ADR 0001 — A portable engineering workflow

- **Status:** Accepted
- **Date:** 2026-12-12

## 1. Context

A change can span multiple conversations and reviewers. A new session needs to recover the agreed scope, who approved it and what evidence the team has. The team may work in an established codebase, a new service or a documentation repository.

## 2. Decision

Use the same [skills](../../reference/skills.md) and [human gates](../../workflow/lifecycle.md) in every repository. Give each participant a specific responsibility.

| Participant | Responsibility |
|---|---|
| People | Approve the scope, design and authority to act |
| Agent | Investigate, propose, implement and review within the agreed scope |
| Faber | Manage portable files, create drafts and verify structure |
| Project tools | Exercise real behavior and enforce local engineering policy |

Keep the shared instructions in English. Let the team choose separate working languages for documentation and initiative records.

## 3. Alternatives considered

A shared build system would exclude projects with existing tools. A prompt alone would leave a new session without durable evidence of decisions.

## 4. Consequences

An engineer can adopt Faber without changing the application or its toolchain. The team must document how to validate a change. An intact harness cannot establish that the change works or that a person approved it.

[ADR Index](./)
