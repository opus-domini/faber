# Independent Review — Application architecture and engineering harness

> References `spec.md` and `plan.md`
> Audited range `9527647..031d4ff`
> Verdict **BLOCKED**

## 1. Executive summary

Three independent static reviews challenged the Go starter, executable evidence and teaching of human-led sessions. The integration pass reproduced defects on disposable projects despite a green `make ci-full`. Keep the design and scope. Hold publication until the starter builds, wire checks are independent and the proposed corrections have been verified.

## 2. Verification matrix by axis

| Axis | Status | Evidence |
|---|---|---|
| Spec adherence | Attention | The two learning paths converge on a real feature. Two first builds fail. |
| Architecture and boundaries | OK | The consumer owns the contract. The protected import rules reject five compilable violations. |
| Correctness and edge cases | Fail | SQLite without HTTP, CLI or daemon fails to compile. A valid name trips a leak alarm. |
| Security and supply chain | OK | No secrets or binary records identified in the change. Scope confined to the intended sources. Distribution verification remains pending. |
| Test quality | Fail | A renamed public field goes unnoticed and a daemon profile falls below the coverage floor. |
| Documentation | Attention | The starter overstates which dependencies are forbidden. The handoff needs a more concrete example. |

## 3. AC traceability

| AC | Phase and revision | Check | Command or inspection | Result |
|---|---|---|---|---|
| AC-01 | Local working diff in 031d4ff | `TestDocsSidebar`, `TestDocsReferences` | `make docs-check` and browser inspection at 390 and 1440 pixels | PASS, 32 pages and 11 diagrams at each width |
| AC-02 | Local 031d4ff | Named packages, composition and explicit import rules | Trace `flags.Reader` through SQLite and both clients. Inspect `targeting` and `rollout` in the evolution guide | PASS |
| AC-03 | Local 031d4ff | Resume, scope change and missing evidence | Walk through the three scenarios in the session guide against the canonical skills | PASS with editorial improvement requested |
| AC-04 | Local working diff in 031d4ff | `TestExpiry`, `TestFlagDecisions`, `TestLookupFailure` | `make test-example example` plus live requests. Mutate HTTP `active` to `Active` | FAIL, the mutation passes |
| AC-05 | Local 031d4ff | `TestGoldenHealthContract`, `TestGoldenImportBoundaries` | `make ci-fast`, ten disposable `make tidy ci-fast` profiles and independent mutations | FAIL, see REV-001 to REV-004 |
| AC-06 | Local working diff in 031d4ff | Managed sync and team ownership | `make test-upgrade` from four pinned sources, inspect `build-web` prerequisites and isolation instructions | PASS for tested files. Extend the old storage case |
| AC-07 | After merge | Published distribution | Mainline, Pages, signature, checksums, install and consumer exercises | Pending later phase |

The lead reran `make ci-fast` at 031d4ff and verified a clean status and identical branch diff before and after. The reviewers performed read-only inspections. Only this file was written as a review record.

## 4. Findings

### REV-001 — SQLite alone fails compilation [BLOCKER]

In `internal/templates/assets/base/cmd/main.go.tmpl:121,143`, the print statement redeclares `err` in the block where SQLite was opened. Reproduced with `faber new standalone --storage` and `make tidy ci-fast`. Use a dedicated write error and cover the profile.

### REV-002 — A daemon fails its first coverage gate [BLOCKER]

`internal/templates/assets/base/internal/health/storage.go.tmpl:11` adds an untested operation when HTTP is absent. A fresh `--daemon --storage postgres` starter without test credentials reached 64.8% against 65%. Exercise absent, successful and failed probes directly and run this first build in CI.

### REV-003 — A valid project name triggers the disclosure check [BLOCKER]

With `--api --storage`, `private-connection-marker` appears in the expected service field. Both route checks in `internal/templates/assets/api/server_test.go.tmpl:61,78` report a leak. Use a marker outside the name grammar and keep the colliding project as a regression case.

### REV-004 — Wire assertions follow incompatible changes [MAJOR]

The same test at lines 44 and 71 decodes the production DTO. Changing the storage tag to `db` still passed. `examples/flag-service/_app/internal/cli/flags_test.go:74` accepted `Active` from HTTP beside `active` from the CLI. Use independent, case-sensitive keys. Add negative probes that preserve the status and alter just the wire names.

### REV-005 — Upgrade checks mix file ownership [MINOR]

`scripts/test-upgrade.sh:38,57` builds the old CLI only and compares all of `internal`, including a managed sidebar test. Exercise the old API and storage. Compare the team-owned packages and check managed files separately.

### REV-006 — Generated instructions overstate capabilities [MINOR]

`internal/templates/assets/base/AGENTS.md.tmpl:28,110` omits the production-only scope of the SQL rule. The generated quickstart at lines 59 and 148 promises both a flag and environment setting regardless of entry point. Align both languages with the generated code.

### REV-007 — The approval example can be read as an instruction to approve [MINOR]

In `docs/overview/sessions.md:25,46-48`, give a decision in the first person and demonstrate how to identify the approved scope, revision, exact passing command and pending work.

### REV-008 — Smoke-test the assembled example [SUGGESTION]

In `examples/flag-service/run.sh:45-49` the binary is built but the tests directly register the route and pass an explicit database. An incorrect default or omitted registration would break the tutorial. Exercise both real entry points using the documented default.

## 5. Recommended next steps

Fix the above on the initiative branch. Re-run negative checks, the generated build matrix, the live example and the full gate. Re-evaluate before publishing.

## Re-evaluation (2026-12-11)

> Incremental audited range `031d4ff..003a1e8`
> New verdict **APPROVED** for integration

All three reviewers independently accepted the fixes on static re-inspection. The lead ran the following checks. The earlier blocked verdict and its evidence remain above.

| Finding | Status | Evidence |
|---|---|---|
| REV-001 | Resolved | `make test-generated` includes standalone SQLite. Its first build passed at 75.0% coverage. |
| REV-002 | Resolved | The canceled context, absent and available probes are checked directly. The PostgreSQL daemon passed at 75.9% without a live test database. Fourteen disposable profile builds passed `make tidy ci-fast`. |
| REV-003 | Resolved | The formerly colliding project name passes. A marker containing `=` is rejected if included in the response. |
| REV-004 | Resolved | `TestGoldenHealthContract` requires both routes to detect altered status, storage, connection detail and a tag-only change. `make test-example` catches case drift in the HTTP key. |
| REV-005 | Resolved | `make test-upgrade` passed across all four pinned sources. The v0.3.0 exercise preserves the original packages, including the storage contract, and verifies the incoming review instructions separately. |
| REV-006 | Resolved | `TestRenderProjectStorageGuidance` covers seven configurations in two languages. Both agent contracts describe the production-only restriction. |
| REV-007 | Resolved | The revised handoff associates the decisions with a specific scoped revision, named command and unresolved SQLite work. A web build in a disposable replica replaced the modified embedded asset and left the original tree intact. |
| REV-008 | Resolved | `TestFlagService` runs a compiled binary against its default database. Changing that path or removing route registration independently caused failure. Both restorations were checked with the named runner. |

### New findings

No remaining blocker or major finding. A concurrent process could claim the short-lived test port between selection and binding. The process and response checks fail on a bind failure. The integration run used local loopback and SQLite. It makes no claim about a live network database.

**AC-01 through AC-06 passed.** `make ci-full release-check example`, shellcheck, actionlint and the local browser sweep passed on the working diff committed as 003a1e8. The lead repeated `make ci-fast` at 003a1e8, compared the branch diff before and after the run and verified a clean checkout. The final CI, publication and public distribution in AC-07 require post-merge evidence.
