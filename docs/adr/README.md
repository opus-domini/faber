# Architecture Decision Records (ADRs)

Concise, immutable records of **Faber**'s permanent architectural decisions. Each ADR captures the problem context, the chosen decision, rejected alternatives, and accepted trade-offs.

| ADR | Decision | Status | Date | Relationships |
|---|---|---|---|---|
| [ADR 0001](/adr/0001-golden-path-harness.md) | Deterministic Golden Path and Embedded Harness | Accepted | 2026-12-06 | Foundation for all ADRs |
| [ADR 0002](/adr/0002-managed-manifest-and-updates.md) | `.faber.json` Manifest and Safe Evolution (`faber update`) | Accepted | 2026-12-06 | Extended by [0003](/adr/0003-brownfield-init.md), [0006](/adr/0006-english-core-and-project-locales.md) |
| [ADR 0003](/adr/0003-brownfield-init.md) | Dedicated Brownfield Adoption (`faber init`) | Accepted | 2026-12-06 | Extends [0002](/adr/0002-managed-manifest-and-updates.md); extended by [0005](/adr/0005-ephemeral-zones-artifacts-and-agentic-testing.md), [0006](/adr/0006-english-core-and-project-locales.md) |
| [ADR 0004](/adr/0004-zero-tui-agent-first-cli.md) | Zero-TUI Agent-First CLI (Zero-Dep ANSI and Stdlib Wizard) | Accepted | 2026-12-06 | Reinforces [0002](/adr/0002-managed-manifest-and-updates.md) lean-dependency boundary |
| [ADR 0005](/adr/0005-ephemeral-zones-artifacts-and-agentic-testing.md) | Unified Local Workspace (`.work/`), Artifact Policy, and Verification Pyramid | Accepted | 2026-12-06 | Extends [0003](/adr/0003-brownfield-init.md) |
| [ADR 0006](/adr/0006-english-core-and-project-locales.md) | English Core and Explicit Project Locales | Accepted | 2026-12-06 | Extends [0002](/adr/0002-managed-manifest-and-updates.md), [0003](/adr/0003-brownfield-init.md) |
