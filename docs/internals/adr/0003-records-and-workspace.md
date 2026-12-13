# ADR 0003 — Records, documentation and local work

- **Status:** Accepted
- **Date:** 2026-12-12

## 1. Context

A future reviewer needs the evidence behind a decision. A new contributor needs current instructions. Logs, downloaded references and personal notes have different retention and sharing requirements.

## 2. Decision

| Information | Location | Lifetime |
|---|---|---|
| Scope, design, evidence and review | `specs/YYYY-MM/DD-slug/` | Dated, versioned records |
| Current instructions and decisions | `docs/` | Updated as the project changes |
| References and personal notes | `.work/refs/` and `.work/notes/` | Private to this checkout |
| Logs, builds and disposable previews | `.work/tmp/` | Removed by explicit cleanup |

Create only the current draft. Keep approvals with the people who make them. Use the team's existing site or opt in to the [Docsify portal](../../project/documentation.md).

## 3. Alternatives considered

Keeping evidence solely in chat makes handoffs fragile. Publishing every work record as a current guide makes outdated instructions hard to distinguish from current behavior.

## 4. Consequences

Documentation remains independently readable. Contributors must transfer durable decisions into living docs. Cleaning temporary files preserves personal notes and references.

[ADR Index](./)
