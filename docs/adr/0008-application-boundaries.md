# ADR 0008 — Application boundaries by responsibility

- **Status:** Accepted
- **Date:** 2026-12-11

## 1. Context

A diagnostic is useful to a new project but says little about its business. Extending one store with every query forces unrelated callers to implement methods they never use. Existing applications also have different package layouts.

## 2. Decision

Name packages after the decisions they own. Keep diagnostics in `internal/health` in new projects. Put business rules in a package such as `internal/flags` only when the application needs them. Define a small interface next to its consumer when an operation crosses into infrastructure. Keep transport mapping and driver errors at the edges. Construct concrete dependencies at startup.

Teach the first feature in a tested example. Keep the shared harness independent of application structure. Teams own generated code and lint configuration after creation.

## 3. Alternatives considered

A fixed use-case and repository hierarchy provides predictable locations at a cost to small utilities. A single `internal/domain` tree makes lint globs convenient but encourages unrelated concepts in the same package. A global store initially saves interface declarations and then couples independent changes. A framework would add a runtime dependency for decisions Go can express directly.

## 4. Consequences

The reader can exercise an expiry policy without a database and test the adapter separately. Each new protected package needs an explicit import rule and a counterexample. If teams repeatedly miss packages, reconsider a common glob or a dependency test that detects unclassified packages. Existing projects can adopt the principles in place. Harness upgrades never move their application files.

[ADR index](./) · [Application architecture](/application/architecture.md)
