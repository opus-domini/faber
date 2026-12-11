# Implementation plan for verifiable engineering standards

> Reference — [specification](spec.md)
> Branch — `feat/verifiable-engineering-standards`

## 1. Executive summary and target state

Deliver the approved roadmap in three reviewable increments. Keep the checkout uncommitted under the owner's Git policy. No push, publication, deployment or consumer edits.

## 2. Architectural decisions and boundaries

### Adversarial consensus summary

- Isolation tier — Tier 1, three isolated reviews followed by cross-examination.
- Decision — keep execution in Make and aggregate static evidence in the existing audit and update paths.
- Alternatives rejected — whole-repository upgrades and a central orchestration service introduce write authority the CLI does not need.
- Trade-off — report external changes as specific follow-up tasks. Keep inferred layouts advisory.
- Residual dissent — only expand portfolio tooling if repeated updates show unresolved coordination costs.

Parse the schema before strict decoding. Use semantic release precedence, isolate development builds, and keep the baseline tied to the installed harness. Keep old files on disk. Respect project-specific Git rules. Test the actual generated gates.

## 3. Impact on docs and ADRs

Add an ADR on upgrade ownership and evidence. Rework the entry points, add hands-on guides, update the reference and show failure recovery. Preserve historical ADR text with status amendments.

## 4. Execution strategy and ordering

Each step includes `git diff --check`, nonempty named tests where applicable and `make ci-fast`. Save logs under `.work/tmp/logs/standards/`. Use isolated disposable projects for release and web exercises. The owner approved the scope and implementation in one request. Commits require separate authorization.

## 5. Implementation milestones

### M01 — Safe evolution and explainable audit

- [x] M01.TASK01 Protect schema and version transitions and capability decoding. Add read-only impact reporting. Update CLI help. Reference and ADR follow in M03.
- [x] M01.VAL01 (AC-01) Run `scripts/go-test-nonempty.sh TestManifestWriteGuards -count=1 -run '^TestManifestWriteGuards$' ./internal/updater` and `make fuzz`.
- [x] M01.VAL02 (AC-02) Run `scripts/go-test-nonempty.sh TestUpgradeAssessment -count=1 -run '^TestUpgradeAssessment$' ./internal/cli`.
- [x] M01.CLOSE01 Review the diff and run `make ci-fast`.

Local evidence — both named checks passed. Lint, the short suite, five fuzz targets (5s each), diff hygiene and the full fast gate passed. Logs in the local workspace include `m1-pre.log`, `fuzz.log` and `m1-fast.log`.

Suggested commit — `feat: protect manifest evolution and explain upgrade impact`

### M02 — Executable evidence

- [x] M02.TASK01 Fix generated names, test selection and skipped-test handling. Exercise complete generated gates. Align the managed skills, manifest and local instructions. Docs and ADR follow in M03.
- [x] M02.VAL01 (AC-03) Run `scripts/go-test-nonempty.sh TestGoldenDocsGate -count=1 -run '^TestGoldenDocsGate$' ./internal/scaffold`.
- [x] M02.VAL02 (AC-04) Run `make test-generated` including the web build and name collision coverage.
- [x] M02.VAL03 (AC-05) Inspect Git and evidence policies in each affected skill and run `scripts/go-test-nonempty.sh TestSkillsCanonicalSync -count=1 -run '^TestSkillsCanonicalSync$' ./internal/contract`.
- [x] M02.CLOSE01 Review the diff and run `make ci-fast`.

Local evidence — the generated documentation gate passed its positive and negative cases. All three starters passed their first builds, including the web assets. Canonical skill sync, diff hygiene and the fast gate passed. See local logs m2-test.log and m2-fast.log.

Suggested commit — `fix: require successful named tests and respect local authorization`

### M03 — Public learning paths and validation

- [x] M03.TASK01 Deliver the public README, Docsify journeys, reference, migration instructions, contributor material and ADR.
- [x] M03.VAL01 (AC-06) Run `make docs-check`, follow the tutorials and inspect desktop and mobile navigation using `make docs-serve`.
- [x] M03.VAL02 (AC-07) Run `make test-upgrade` and exercise the read-only JSON portfolio recipe against explicit local projects.
- [x] M03.CLOSE01 Review the diff and run `make ci-fast`.

Local evidence — 28 Markdown files, 309 link, image and URL references, 129 anchors and 94 cited test names checked. The service health check and the minimal adoption and failure exercises matched the instructions. Verified the portal at desktop and phone widths and exercised the JSON inventory without changing consumers.

Suggested commit — `docs: teach adoption, verification and upgrades through worked examples`

## 6. Final integrated validation

- [x] Map every acceptance criterion to evidence in the review.
- [x] Verify `make ci-full` on the integrated state.
- [x] Check branch scope, file hygiene and absence of publication.

Local closeout — [review and AC traceability](review.md). The original partial-apply behavior allowed a mixed baseline, so conflicts now stop every write before application. The initial integrated scanner reported GO-2026-7038. The repository and generated defaults moved to Go 1.27.5. The integrated suite then passed, including the historical upgrades, generated web build and vulnerability scan. The five fuzz targets passed with their full 15-second budget. No release or external rollout was performed.
