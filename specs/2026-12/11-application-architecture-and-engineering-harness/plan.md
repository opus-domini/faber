# Application architecture and engineering harness

> Reference `spec.md` · Branch `feat/application-architecture-and-engineering-harness`
> The maintainer authorized the proposed architecture and all five milestones in the initiating request. Git publication and release were also requested.

## 1. Executive summary and target state

A reader should be able to start small, add a domain rule and resume the same change with a new agent. Exercise both transports against generated code.

## 2. Architectural decisions and boundaries

### Adversarial Consensus Summary

- **Isolation tier** — Tier 1. Three independent perspectives and one cross-examination.
- **Decision** — Use named packages and consumer-owned contracts. Teach the shared harness alongside the session workflow.
- **Rejected alternatives** — A generic use-case hierarchy adds ceremony. A global storage interface couples unrelated tests. New session state would duplicate existing records.
- **Trade-off** — Explicitly register protected packages and prove the rule with a negative test.
- **Residual dissent** — A shared domain directory simplifies matching. Reconsider if the first two independent features cannot be protected reliably.

## 3. Documentation and ADRs

Keep the entry points useful to existing projects. Separate the generated application from Faber internals. Record the starter decision in ADR 0008 and maintain a single index.

## 4. Execution strategy and ordering

Work in the approved order on a dedicated branch. Validate the example before and after changing the starter. Publish only after independent review, through the repository's PR and Release Please workflows.

## 5. Implementation milestones

### M01 — Product identity

Local working diff based on v0.3.0. README and portal both lead to the two subjects. Sidebar, links, anchors, self-check and `make ci-fast` passed. Browser verification follows integration.

Explain the origin and preserve task shortcuts alongside two learning paths.

- [x] M01.TASK01 — Update README, landing page, sidebar and motivation. No ADR change.
- [x] M01.VAL01 (AC-01) — make docs-check and inspect both entry points.
- [x] M01.CLOSE01 — Verify `make ci-fast`, `git diff --check`, documentation impact and Git status.

Suggested commit — `docs: introduce the two paths through Faber`

### M02 — Application engineering

Local diff on efda329. Traced CLI startup through the handler and SQLite. The design keeps targeting independent from flags. ADR, anchors, sidebar, `make docs-check` and `make ci-fast` passed.

Teach progressive domain boundaries and the cost of explicit rules.

- [x] M02.TASK01 — Separate the scaffold reference, application design, evolution and infrastructure recipes. Add ADR 0008.
- [x] M02.VAL01 (AC-02) — make docs-check and trace one request through the design.
- [x] M02.CLOSE01 — Verify `make ci-fast`, `git diff --check`, documentation impact and Git status.

Suggested commit — `docs(architecture): teach application boundaries and progressive growth`

### M03 — Engineering harness

Working diff on 6b2eb4d. Walked through the session examples. The approved read-only plan permits local lookup work, a new write endpoint stops for review and a file alone conveys no consent. Links, navigation and `make ci-fast` passed.

Teach ownership, human decision points and session continuity.

- [x] M03.TASK01 — Group the harness and collaboration guides, explain upgrades and rehearse a handoff. No additional ADR.
- [x] M03.VAL01 (AC-03) — make docs-check and rehearse a second session with and without approval evidence.
- [x] M03.CLOSE01 — Verify `make ci-fast`, `git diff --check`, documentation impact and Git status.

Suggested commit — `docs(harness): connect shared checks to a human-led lifecycle`

### M04 — Executable learning

Working diff on 9991544. `make test-example example` passed. The test caught the inclusive deadline at equality and rejected HTTP via flags-boundary. Seeded SQLite and compared the built CLI with a listening loopback server for enabled, disabled, expired and missing keys. `make ci-fast`, shellcheck and actionlint passed.

Evolve the tutorial service without generating a product for everyone.

- [x] M04.TASK01 — Add a first-feature guide and a buildable exercise to generated app CI. No additional ADR.
- [x] M04.VAL01 (AC-04) — make test-example and prove the package boundary rejects a forbidden import.
- [x] M04.CLOSE01 — Verify `make ci-fast`, `git diff --check`, documentation impact and Git status.

Suggested commit — `feat(examples): exercise a flag through SQLite, CLI and HTTP`

### M05 — Scaffold and skills alignment

Working diff on a064444, including the skills in cd7de00. `make ci-full release-check example` passed with 90.5% coverage for Faber. Confirmed `build-web` is a prerequisite of generated web CI and reviewed the isolation instructions against it. Verified the named negative tests, all four pinned upgrades, a live CLI and HTTP comparison, actionlint, shellcheck and `git diff --check`. Browser checks covered 32 pages and 11 diagrams at 390 and 1440 pixels.

Align generated code, both locales, skills and tests with the working model.

- [x] M05.TASK01 — Replace the generic diagnostic package, narrow storage access, test errors and boundaries, synchronize the example, guides and ADR 0008.
- [x] M05.VAL01 (AC-05) — make test-generated and make test-example, plus the targeted depguard and response checks.
- [x] M05.VAL02 (AC-06) — make test-upgrade and make ci-fast, inspect the review workflow against a web build.
- [x] M05.CLOSE01 — Verify `make ci-fast`, `git diff --check`, documentation impact and Git status.

Suggested commit — `feat(scaffold)!: isolate health and protect feature boundaries`

## 6. Final integrated validation

The first review blocked release. After 19dd953 and 003a1e8, all three independent reviewers approved integration. The re-evaluation in `review.md` records the negative cases and repeated gates. The post-merge check below is intentionally open in this pre-publication snapshot.

- [x] All local milestones and acceptance criteria AC-01 through AC-06 verified.
- [x] Run `make ci-full` and inspect the scoped diff for artifacts, secrets and changes outside the initiative.
- [x] Independent review completed before the authorized push.
- [ ] M05.VAL03 (AC-07) — After merge verify the exact CI runs, public Pages, tag, signature, hashes, installed version, exercise and upgrade. Record post-merge evidence in the release handoff.
