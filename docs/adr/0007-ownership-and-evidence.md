# ADR 0007 — Versioned upgrades and verifiable checks

- **Status:** Accepted
- **Date:** 2026-12-11

## 1. Context

A team uses a Make recipe to run a Go test by name. The test is renamed. The filter now selects nothing and the package still succeeds. A structural audit can see the recipe and the test file without establishing that the intended test passed.

A second problem appears during upgrades. If a local edit blocks one file but the rest advance, the recorded version can say A while some hashes already describe C. An intermediate release B could then undo part of C without seeing a downgrade.

## 2. Decision

Keep the [ownership boundary](0002-managed-manifest-and-updates.md) and [adoption model](0003-brownfield-init.md). Derive the upgrade assessment from the manifest, the embedded inventory and local files. Keep schema 1. Report declared capabilities separately from layout clues. Report team-owned follow-up and retired paths without writing them.

Reject incompatible schemas, invalid declarations and backwards release transitions before writing, including forced replacements. A development build may preview a released project. Stop the whole batch on any unresolved conflict. Compare releases and validate Go import paths using `golang.org/x/mod`.

Keep project execution in Make. For each required test, use an exact filter and demand a matching top-level pass. The [verification exercise](/guide/verification.md) demonstrates why presence, execution and behavior need separate evidence. Agent instructions follow user authorization and local repository policy. Recording an implementation result gives no authority to commit, publish or deploy it.

## 3. Alternatives Considered

- **Partially apply and track a version per file.** This allows progress during conflicts. It also complicates recovery and requires a richer manifest. Stopping before any write leaves a single baseline that people can inspect.
- **Manage the whole Makefile.** This would propagate every recipe change automatically. It would also give the updater authority over project-specific build and release decisions.
- **Execute repository commands during audit.** This could gather stronger evidence, at the cost of running project code during routine inspection. A separate Make step keeps the execution decision with the team.
- **Write our own version comparator.** This saves one direct module dependency. It also gives us responsibility for ordering prereleases and build metadata.

## 4. Consequences

**Positive.** A reviewer can see the exact scope of an upgrade before applying it. Conflicts preserve the original baseline. A skipped or missing required test fails the documentation gate. The generated CI workflow continues to run independently of the CLI.

**Trade-offs.** One edited file can delay the whole upgrade. Individual writes are atomic, and an I/O error can still interrupt the batch. The project owner must [review changes to Make](/guide/upgrades.md#wire-the-documentation-test) and CI. Literal Makefile checks cannot evaluate custom includes. Ordering uses the declared version. It cannot authenticate a binary. Older binaries remain capable of earlier behavior, so release pinning still matters.

[ADR Index](./)
