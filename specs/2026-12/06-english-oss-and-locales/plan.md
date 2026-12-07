# Implementation Plan: English Public OSS Release and Configurable Project Locales

> Target: `specs/2026-12/06-english-oss-and-locales/plan.md`
> Reference spec: `specs/2026-12/06-english-oss-and-locales/spec.md`
> Delivery policy: coordinated parallel tracks (`M01` Go/CLI/Harness, `M02` Public Docs/OSS/Starter Templates, `M03` Historical Specs Translation & Sanitization) converging in `M04` independent OSS public-readiness audit before commit and release.

## 1. Executive Summary and Target State

Deliver a 100% public-ready English open-source release of `faber` with explicit per-project locale support (`project.docs_lang` and `project.specs_lang` in `.faber.json`, defaulting to `"en"`), CLI flags (`--lang`, `--docs-lang`, `--specs-lang`) and env vars (`FABER_LANG`, `FABER_DOCS_LANG`, `FABER_SPECS_LANG`) on `faber new` and `faber init`, single-source English canonical skills that honor project locales, built-in `en` + `pt-BR` starter docs templates, OSS community files (`CONTRIBUTING.md`, `SECURITY.md`, `ADR 0006`), and privacy-sanitized English historical specs.

## 2. Architectural Decisions and Boundaries

- **Single-source English canonical harness:** all 6 `sdlc-*` skills remain single-source English to eliminate cross-locale skill drift and keep `TestSkillsCanonicalSync` exact, while explicitly instructing agents to author `specs/` in `project.specs_lang` and `docs/` in `project.docs_lang`.
- **Backwards-compatible schema v1:** adding `docs_lang` and `specs_lang` to `manifest.ProjectInfo` keeps `schema_version: 1` by defaulting omitted fields to `"en"` during `manifest.Parse` while always marshaling both keys explicitly.
- **Zero new dependencies:** BCP-47 normalization and validation live in pure stdlib inside leaf package `internal/spec`, preserving all `depguard` boundaries.
- **Stable doc filenames across locales:** generated `docs/` templates keep identical filenames across `en` and `pt-BR` so `TestDocsSidebar` works identically in every locale.

## 3. Impact on `docs/` and ADRs

- Create `CONTRIBUTING.md`, `SECURITY.md`, and `docs/adr/0006-english-core-and-project-locales.md`.
- Translate `README.md`, `docs/index.html`, `docs/_sidebar.md`, `docs/README.md`, `docs/overview/sdlc-model.md`, `docs/getting-started/quickstart.md`, `docs/architecture/overview.md`, `docs/reference/{cli,skills}.md`, and `docs/adr/{README.md,0001..0005*.md}` to public English (scrubbing private references).
- Localize `internal/templates/assets/base/{README.md.tmpl,AGENTS.md.tmpl,CLAUDE.md.tmpl,docs/**}`, `internal/templates/assets/web/{ui/dist/index.html.tmpl,spa/index.html.tmpl}`, and `internal/templates/assets/omarchy/BarWidget.qml.tmpl` for `en` (default) and `pt-BR` (via `DocsIsPTBR`/`SpecsIsPTBR`).

## 4. Execution Strategy and Order

1. **M01:** Locale config in `spec`/`manifest`/`templates`/`updater`/`cli` + English canonical harness, `AGENTS.md`, and `.faber.json`.
2. **M02:** Public English docs, ADRs `0001`..`0006`, OSS community files (`CONTRIBUTING.md`, `SECURITY.md`), and localized (`en` + `pt-BR`) starter docs templates.
3. **M03:** Historical specs translation (`06-faber-v1`, `06-manifest-and-update`, `06-faber-init`, `06-sdlc-maturity-consensus`), privacy sanitization, and creation of `06-english-oss-and-locales/{spec.md,plan.md}`.
4. **M04:** Independent OSS public-readiness audit (`review.md`) and release integration (`make ci-full`, headless Mermaid verification, hygiene checks).

---

## 5. Implementation Milestones

### M01: Spec, Manifest, CLI, Templates Locale Config and English Canonical Harness

#### Goal
Implement BCP-47 locale validation/normalization, explicit `docs_lang`/`specs_lang` in `.faber.json`, `--lang`/`--docs-lang`/`--specs-lang` + `FABER_*LANG` flags/env vars in `new` and `init`, template locale helpers, and English canonical skills + `AGENTS.md`.

#### Tasks
- [x] M01.TAR01: Add `DefaultLang`, `DocsLang`, `SpecsLang`, `NormalizeLang`, `ValidateLang`, `DocsIsPTBR`, and `SpecsIsPTBR` in `internal/spec/config.go` with unit tests and `FuzzValidate` coverage.
- [x] M01.TAR02: Add `docs_lang` and `specs_lang` to `manifest.ProjectInfo` (`New`, `InferFromRepo`, `Parse` backwards-compatible `"en"` default) with unit tests in `internal/manifest/manifest_test.go`.
- [x] M01.TAR03: Expose `DocsLang`, `SpecsLang`, `DocsIsPTBR`, and `SpecsIsPTBR` in `internal/templates/render.go`, localize `AGENTS.md.tmpl`, `CLAUDE.md.tmpl`, `web/{ui/dist,spa}/index.html.tmpl`, and `omarchy/BarWidget.qml.tmpl` (`REV-001`), and add locale render tests.
- [x] M01.TAR04: Wire `--lang`, `--docs-lang`, `--specs-lang` and `FABER_LANG`, `FABER_DOCS_LANG`, `FABER_SPECS_LANG` into `internal/updater/init.go` and `internal/cli/{cli,new,init}.go` (including interactive wizard prompt) with unit tests.
- [x] M01.TAR05: Translate all 6 canonical `sdlc-*` skills (v1.2.0), `specs/README.md`, and root `AGENTS.md`/`CLAUDE.md` to English with explicit target-language instructions honoring `AGENTS.md`/`.faber.json`, and resync `.agents/skills/`, `specs/README.md`, and `.faber.json` via `./bin/faber update .`.

#### Validations
- [x] M01.VAL01: Run `make fmt-check`, `go vet ./...`, `golangci-lint run ./...` (`0 issues`), and `go test -race -short -shuffle=on ./...` (all packages PASS).
- [x] M01.VAL02: Run `scripts/go-test-nonempty.sh TestSkillsCanonicalSync -run '^TestSkillsCanonicalSync$' ./internal/contract` (PASS) and `make self-check` (`14/14` PASS).

#### Milestone Closeout
- [x] M01.FEC01: Verified zero em-dashes, zero forbidden jargon, zero local paths, and zero private sibling repo names across all Go and harness files.
- [x] M01.FEC02: Updated checkboxes and evidence after independent verification.

---

### M02: English Public Docs, ADRs, OSS Community Files, and Localized Starter Docs

#### Goal
Deliver crisp English public documentation, `CONTRIBUTING.md`, `SECURITY.md`, `ADR 0006`, translated ADRs `0001`..`0005`, and localized (`en` default + `pt-BR`) generated README/Docsify templates.

#### Tasks
- [x] M02.TAR01: Translate `README.md`, `docs/index.html`, `docs/_sidebar.md`, `docs/README.md`, `docs/overview/sdlc-model.md`, `docs/getting-started/quickstart.md`, `docs/architecture/overview.md`, and `docs/reference/{cli,skills}.md` to English (with English Mermaid diagrams and unified WCAG AA+ palette).
- [x] M02.TAR02: Create `CONTRIBUTING.md`, `SECURITY.md`, and `docs/adr/0006-english-core-and-project-locales.md`, and translate/sanitize `docs/adr/{README.md,0001..0005*.md}`.
- [x] M02.TAR03: Localize `internal/templates/assets/base/README.md.tmpl` and `internal/templates/assets/base/docs/**` (`<html lang="[[.DocsLang]]">`, English default + `pt-BR` via `.DocsIsPTBR`).

#### Validations
- [x] M02.VAL01: Run `go test -v ./internal/contract -run '^TestDocsSidebar$'` (PASS).
- [x] M02.VAL02: Verified all 7 Mermaid diagrams under `docs/` render cleanly in headless `agent-browser` over `make docs-serve` (`hasError: false`, `lang: "en"`, 0 console/page errors).

#### Milestone Closeout
- [x] M02.FEC01: Verified zero em-dashes, zero forbidden jargon, zero local paths, and zero private sibling repo names across all 26 docs and doc template files.
- [x] M02.FEC02: Updated checkboxes and evidence after independent verification.

---

### M03: Historical Specs Translation and Privacy Sanitization

#### Goal
Translate all 4 historical initiative folders under `specs/2026-12/` into English, scrub all private/local/personal references and em-dashes while preserving authentic technical history, and author `specs/2026-12/06-english-oss-and-locales/{spec.md,plan.md}`.

#### Tasks
- [x] M03.TAR01: Translate and sanitize `specs/2026-12/06-faber-v1/{spec.md,plan.md,review.md}` (preserving commits, `REV-*`, metrics, and checkmarks; scrubbing private sibling repos, personal references, em-dashes, and forbidden jargon).
- [x] M03.TAR02: Translate and sanitize `specs/2026-12/06-manifest-and-update/{spec.md,plan.md,review.md}` (scrubbing private sibling repo paths/names and em-dashes).
- [x] M03.TAR03: Translate and sanitize `specs/2026-12/06-faber-init/{spec.md,plan.md,review.md}` and `specs/2026-12/06-sdlc-maturity-consensus/{spec.md,plan.md,review.md}`.
- [x] M03.TAR04: Create `specs/2026-12/06-english-oss-and-locales/{spec.md,plan.md}` aligned with the locale and OSS public-release contract.

#### Validations
- [x] M03.VAL01: Run privacy and hygiene greps across `specs/2026-12/` confirming 0 local user paths, 0 private sibling repo names, 0 personal non-public references, 0 em-dashes, and 0 Portuguese leftovers.
- [x] M03.VAL02: Confirm 0 binary media files exist anywhere under `specs/`.

#### Milestone Closeout
- [x] M03.FEC01: Review `git diff --check` across `specs/2026-12/` confirming clean whitespace and strict file ownership.
- [x] M03.FEC02: Confirmed clean during independent M04 OSS public-readiness audit (`review.md` `APPROVED`).

---

### M04: Independent OSS Public-Readiness Audit and Release Integration

#### Goal
Run an independent adversarial audit across the integrated repository (code, docs, templates, skills, specs, CI, and privacy hygiene), resolve any findings, record `specs/2026-12/06-english-oss-and-locales/review.md`, and integrate for public release.

#### Tasks
- [x] M04.TAR01: Ran full integrated verification (`make ci-full` with `88.4%` coverage, `0 issues`, 9 golden profiles + `TestGoldenDepguardBlocksSQLiteLeak`; `make fuzz FUZZ_TIME=2s` with 5.1M execs; isolated `en`/`pt-BR`/hybrid/`es`/backwards-compat/invalid-locale smoke tests; `shellcheck install.sh`).
- [x] M04.TAR02: Executed independent public-OSS readiness review (`sdlc-review`) and recorded `specs/2026-12/06-english-oss-and-locales/review.md`.
- [x] M04.TAR03: Remediated `REV-001` (`BarWidget.qml.tmpl` localization + regression tests), re-verified `APPROVED`, and prepared final release commits.

#### Validations
- [x] M04.VAL01: Confirmed `make ci-full` passes with `0 issues`, `88.4%` coverage (`>= 75%`), `14/14` `make self-check`, `TestDocsSidebar`, `TestSkillsCanonicalSync`, and `govulncheck` clean.
- [x] M04.VAL02: Confirmed repository-wide privacy and style grep across all 155 working-tree files returned 0 violations before release.

#### Milestone Closeout
- [x] M04.FEC01: Recorded final `APPROVED` verdict in `specs/2026-12/06-english-oss-and-locales/review.md`.
- [x] M04.FEC02: Finalized Section 6 below after all gates passed.

---

## 6. Final Integrated Validation

- [x] Adherence verified against `CA-01` through `CA-04` in `spec.md`.
- [x] `make ci-full` green across all packages (`88.4%` coverage, `0 issues`), all 9 golden profiles, `TestDocsSidebar`, `TestSkillsCanonicalSync`, `make self-check` (`14/14`), and `govulncheck`.
- [x] Headless browser Docsify + Mermaid verification green across all 7 diagrams with 0 console errors.
- [x] Repository-wide privacy, hygiene, and binary-media audit green (0 private paths/repos, 0 em-dashes, 0 binaries in `specs/`).
- [x] Independent review `APPROVED` in `specs/2026-12/06-english-oss-and-locales/review.md`.
- [x] Clean `git status` and explicit release integration authorization recorded prior to `git push`.
