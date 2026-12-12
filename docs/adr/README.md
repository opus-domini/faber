# Architecture Decision Records (ADRs)

Concise records of the permanent architectural decisions behind `faber`. Each ADR captures the problem context, the chosen decision, rejected alternatives, and accepted trade-offs. Wording and factual errors are corrected in place; when a later change alters a fact an ADR states, its Status line records a dated amendment and the decision text stays as written.

| ID | Decision | Status | Date | Relationships |
|---|---|---|---|---|
| 0001 | [Deterministic Golden Path and Embedded Harness](0001-golden-path-harness.md) | Accepted | 2026-12-06 | Foundation for all ADRs |
| 0002 | [`.faber.json` Manifest and Safe Evolution (`faber update`)](0002-managed-manifest-and-updates.md) | Accepted | 2026-12-06 | Extended by [0003](0003-brownfield-init.md), [0006](0006-english-core-and-project-locales.md) |
| 0003 | [Dedicated Brownfield Adoption (`faber init`)](0003-brownfield-init.md) | Accepted | 2026-12-06 | Extends [0002](0002-managed-manifest-and-updates.md); extended by [0005](0005-ephemeral-zones-artifacts-and-agentic-testing.md), [0006](0006-english-core-and-project-locales.md) |
| 0004 | [Zero-TUI Agent-First CLI (Zero-Dep ANSI and Stdlib Wizard)](0004-zero-tui-agent-first-cli.md) | Accepted | 2026-12-06 | Reinforces [0002](0002-managed-manifest-and-updates.md) lean-dependency boundary |
| 0005 | [Unified Local Workspace (`.work/`), Artifact Policy, and Agentic Verification Pyramid](0005-ephemeral-zones-artifacts-and-agentic-testing.md) | Accepted | 2026-12-06 | Extends [0003](0003-brownfield-init.md) |
| 0006 | [English Core and Explicit Project Locales](0006-english-core-and-project-locales.md) | Accepted | 2026-12-06 | Extends [0002](0002-managed-manifest-and-updates.md), [0003](0003-brownfield-init.md) |
| 0007 | [Versioned upgrades and verifiable checks](0007-ownership-and-evidence.md) | Accepted | 2026-12-11 | Extends [0002](0002-managed-manifest-and-updates.md), [0003](0003-brownfield-init.md), [0004](0004-zero-tui-agent-first-cli.md) and [0005](0005-ephemeral-zones-artifacts-and-agentic-testing.md) |
| 0008 | [Application boundaries by responsibility](0008-application-boundaries.md) | Accepted | 2026-12-11 | Extends [0001](0001-golden-path-harness.md) and [0007](0007-ownership-and-evidence.md) |
