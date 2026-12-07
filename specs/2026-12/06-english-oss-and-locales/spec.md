# Specification: English Public OSS Release and Configurable Project Locales

> Target: `specs/2026-12/06-english-oss-and-locales/spec.md`
> Track: `architectural`
> Status: `approved`

## 1. Summary and Problem

`faber` is ready for public open-source release, yet its public documentation (`README.md`, `docs/**`, ADRs), canonical harness (`AGENTS.md`, `.agents/skills/sdlc-*/SKILL.md`, `specs/README.md`), starter project templates, and historical initiative records (`specs/2026-12/**`) were originally authored in Portuguese (`pt-BR`) and contain a few non-public references (local workstation paths, private sibling repository names, and internal context).

At the same time, teams adopting `faber` worldwide need generated and adopted repositories to default cleanly to English (`en`) while explicitly supporting other documentation and specification languages (such as `pt-BR`, `es`, or split configurations like English docs with Portuguese specs) without duplicating the canonical skills harness or breaking existing v1 `.faber.json` manifests.

This initiative prepares `faber` for public English open-source distribution, introduces explicit `docs_lang` and `specs_lang` project locale configuration in `.faber.json` and the CLI, ships built-in `en` and `pt-BR` starter docs, adds standard OSS community governance files (`CONTRIBUTING.md`, `SECURITY.md`, `ADR 0006`), and sanitizes all historical specs and docs for public consumption.

## 2. Current Context (Repository Evidence)

- `internal/spec/config.go` and `internal/manifest/manifest.go`: `ProjectConfig` and `ProjectInfo` do not model `docs_lang` or `specs_lang`.
- `internal/cli/{new.go,init.go}` and `internal/updater/init.go`: do not accept `--lang`, `--docs-lang`, or `--specs-lang`, nor honor `FABER_LANG`, `FABER_DOCS_LANG`, or `FABER_SPECS_LANG`.
- `internal/templates/assets/harness/**`, `.agents/skills/sdlc-*/SKILL.md`, `specs/README.md`, `AGENTS.md`, `README.md`, and `docs/**`: authored in `pt-BR`, and starter templates hardcode `pt-BR` prose and `<html lang="pt-BR">`.
- Repository root lacks `CONTRIBUTING.md` and `SECURITY.md`, and `docs/adr/` ends at `0005`.
- Historical initiatives under `specs/2026-12/` and ADRs require English translation and privacy scrubbing prior to making the repository public.

## 3. Goals

1. **Public English OSS baseline:** translate `faber`'s `README.md`, `AGENTS.md`, `docs/**`, ADRs `0001`..`0005`, canonical skills, `specs/README.md`, and all historical `specs/2026-12/**` records into crisp, idiomatic, org-agnostic English.
2. **Explicit project locale configuration:** add `project.docs_lang` and `project.specs_lang` to `.faber.json` (always marshaled explicitly; defaulting to `"en"` on both fresh projects and older schema v1 manifests omitting those keys).
3. **CLI and environment ergonomics:** expose `--lang <bcp47>`, `--docs-lang <bcp47>`, and `--specs-lang <bcp47>` on both `faber new` and `faber init`, wired to `FABER_LANG`, `FABER_DOCS_LANG`, and `FABER_SPECS_LANG` with clear precedence, plus an interactive wizard prompt (`Docs & specs language [en]:`).
4. **Single-source English canonical skills:** keep all 6 `sdlc-*` skills strictly single-source English while explicitly directing agents to write `specs/` in `project.specs_lang` and `docs/` in `project.docs_lang` (as declared in `AGENTS.md` and `.faber.json`).
5. **Built-in `en` + `pt-BR` starter docs:** render idiomatic `en` (default) and `pt-BR` copy across generated `README.md`, `AGENTS.md`, `docs/**`, and `web/ui/dist/index.html` while keeping identical filenames for `TestDocsSidebar` and supporting any valid BCP-47 tag via `<html lang="[[.DocsLang]]">` and `AGENTS.md`.
6. **OSS community files, ADR 0006, and privacy sanitization:** add `CONTRIBUTING.md`, `SECURITY.md`, and `docs/adr/0006-english-core-and-project-locales.md`, and scrub all local filesystem paths, private sibling repo names, personal references, and em-dashes across the entire repository.

## 4. Out of Scope (Non-Goals)

- Translating Go code, package/symbol identifiers, CLI help/messages, Makefile targets, or Conventional Commit conventions out of English.
- Maintaining per-locale duplicated copies of the 6 canonical `sdlc-*` skill files.
- Bundling localized starter prose templates beyond `en` and `pt-BR` in this release (other valid BCP-47 tags scaffold English starter prose with `<html lang="<tag>">` and explicit `AGENTS.md`/`.faber.json` directives).
- Adding external i18n or localization dependencies to `go.mod`.

## 5. Functional Requirements

- **RF-01 (BCP-47 locale config in `internal/spec`):** define `DefaultLang = "en"` and add `DocsLang` and `SpecsLang` to `ProjectConfig`; implement `NormalizeLang` (lowercases primary subtag, uppercases 2-letter region such as `pt-br` -> `pt-BR`), `ValidateLang` (regex `^[a-zA-Z]{2,3}(?:-[a-zA-Z0-9]{2,8})*$`, returning `faber.ErrUsage` on failure), `DocsIsPTBR()`, and `SpecsIsPTBR()`, integrated into `Default()`, `Normalize()`, `Validate()`, and `FuzzValidate`.
- **RF-02 (Explicit `.faber.json` fields with v1 backwards compatibility):** add `docs_lang` and `specs_lang` to `manifest.ProjectInfo` (always marshaled explicitly). In `manifest.Parse`, default omitted fields in older v1 manifests cleanly to `"en"`, and normalize/validate present values via `spec.ValidateLang`. Populate defaults in `New` and `InferFromRepo`.
- **RF-03 (CLI flags, env precedence, and wizard prompt):** wire `--lang`, `--docs-lang`, and `--specs-lang` plus `FABER_LANG`, `FABER_DOCS_LANG`, and `FABER_SPECS_LANG` into both `faber new` and `faber init` with precedence `--docs-lang` > `$FABER_DOCS_LANG` > `--lang` > `$FABER_LANG` > existing `.faber.json` (on `init --force`) > `"en"` (and symmetrically for `specs_lang` with `$FABER_SPECS_LANG`). Add `Docs & specs language [en]:` with 3-attempt BCP-47 validation to the `faber new` interactive wizard.
- **RF-04 (Single-source English canonical skills and `AGENTS.md`):** translate all 6 canonical `sdlc-*` skills, `specs/README.md`, and root `AGENTS.md` to English; instruct agents in `sdlc-specify`, `sdlc-research`, `sdlc-plan`, `sdlc-review`, and `sdlc-docs` to author artifacts in the locale declared by `AGENTS.md` and `.faber.json` (`project.specs_lang` for `specs/`, `project.docs_lang` for `docs/`; default `en`); resync `.agents/skills/`, `specs/README.md`, and `.faber.json` (with `"docs_lang": "en"`, `"specs_lang": "en"`).
- **RF-05 (Localized starter templates, public English docs, and OSS community files):** expose `DocsLang`, `SpecsLang`, `DocsIsPTBR`, and `SpecsIsPTBR` in `templateData`; render `en` default and `pt-BR` starter templates across `README.md.tmpl`, `AGENTS.md.tmpl`, `docs/**`, and `web/ui/dist/index.html.tmpl` preserving identical filenames for `TestDocsSidebar`; translate `README.md`, `docs/**`, and `ADR 0001..0005` to English; add `CONTRIBUTING.md`, `SECURITY.md`, and `docs/adr/0006-english-core-and-project-locales.md`.
- **RF-06 (Historical specs translation and privacy sanitization):** translate `specs/2026-12/{06-faber-v1,06-manifest-and-update,06-faber-init,06-sdlc-maturity-consensus}/{spec.md,plan.md,review.md}` into English preserving real commit SHAs, `REV-*` findings, test/coverage numbers, and checkmarks; scrub every local user path, private sibling repository name, personal reference, em-dash, and org-specific phrasing across `specs/` and `docs/`.

## 6. Non-Functional Requirements and Invariants

- **RNF-01 (Zero new dependencies):** `go.mod` retains exclusively `github.com/spf13/cobra`.
- **RNF-02 (Backwards-compatible manifest schema v1):** existing `.faber.json` manifests lacking `docs_lang`/`specs_lang` continue to parse cleanly with `"en"` defaults; marshaled JSON remains byte-for-byte deterministic.
- **RNF-03 (Public OSS hygiene and privacy):** zero occurrences of local user paths, private sibling repo names, personal or non-public references, em-dashes (`U+2014`), or binary media under `specs/`; org-agnostic prose keeping `github.com/opus-domini/faber` strictly for module/repository/advisory URLs.
- **RNF-04 (Contract and CI parity):** `make ci-full`, `TestDocsSidebar`, `TestSkillsCanonicalSync`, `make self-check` (14/14), and headless Docsify/Mermaid rendering pass with zero errors.

## 7. Acceptance Criteria (BDD)

### CA-01: Default English scaffold with explicit manifest locales
- **Given** an empty directory and no `FABER_*LANG` env vars set
- **When** I run `faber new demo --module github.com/acme/demo --cli --non-interactive`
- **Then** `.faber.json` contains `"docs_lang": "en"` and `"specs_lang": "en"`, `docs/index.html` declares `<html lang="en">`, starter docs and `AGENTS.md` render in English, and the generated project passes `go vet`, `go test`, `TestDocsSidebar`, and `faber check`.

### CA-02: Built-in `pt-BR`, hybrid locales, and env precedence
- **Given** `FABER_LANG=pt-BR` in the environment
- **When** I run `faber new app-br --non-interactive` and `faber new app-hybrid --docs-lang en --specs-lang pt-BR --non-interactive`
- **Then** `app-br` renders `pt-BR` starter docs (`<html lang="pt-BR">`) with `"docs_lang": "pt-BR"`, `"specs_lang": "pt-BR"`; `app-hybrid` overrides docs to English (`<html lang="en">`, English starter docs) while recording `"docs_lang": "en"`, `"specs_lang": "pt-BR"` in `.faber.json` and `AGENTS.md`, and both pass `TestDocsSidebar`.

### CA-03: v1 manifest backwards compatibility and invalid locale rejection
- **Given** an older schema v1 `.faber.json` without `docs_lang`/`specs_lang` and an invocation with `--lang invalid_locale!`
- **When** `manifest.Parse` reads the legacy manifest and `faber new`/`faber init` validates `--lang invalid_locale!`
- **Then** the legacy manifest parses cleanly with both locales defaulted to `"en"`, while invalid BCP-47 tags fail with exit code `64` (`faber.ErrUsage`).

### CA-04: Public OSS readiness, canonical parity, and privacy sanitization
- **Given** the complete integrated repository
- **When** I run `make ci-full`, headless Docsify/Mermaid checks, and hygiene/privacy greps across `specs/`, `docs/`, and templates
- **Then** `make ci-full` passes (`0 issues`, `14/14` `make self-check`, `TestDocsSidebar`, `TestSkillsCanonicalSync`, `govulncheck` clean), all Mermaid diagrams render cleanly with 0 console errors, and 0 private paths, private repo names, em-dashes, or binary files under `specs/` exist.

## 8. Expected Impacts

- `internal/spec/`, `internal/manifest/`, `internal/templates/`, `internal/updater/`, `internal/cli/` (locale config, flags, env vars, wizard, localized starter templates).
- `.agents/skills/sdlc-*/SKILL.md`, `specs/README.md`, `AGENTS.md`, `.faber.json`.
- `README.md`, `CONTRIBUTING.md`, `SECURITY.md`, `docs/**` (including new `docs/adr/0006-english-core-and-project-locales.md`).
- `specs/2026-12/**` (translated and sanitized historical records plus this initiative).

## 9. Risks and Mitigations

- **Risk:** breaking `TestDocsSidebar` when switching generated docs between `en` and `pt-BR`.
  - **Mitigation:** keep all `docs/` file paths identical across locales (`quickstart.md`, `overview.md`, `0001-initial-architecture.md`) and translate only prose and link labels.
- **Risk:** breaking existing repositories whose `.faber.json` predates `docs_lang` and `specs_lang`.
  - **Mitigation:** default omitted locale keys to `"en"` inside `manifest.Parse` while continuing to reject unknown fields and invalid BCP-47 values.
- **Risk:** leaking local paths or private sibling repo names in historical engineering specs.
  - **Mitigation:** run explicit grep checks across `specs/` and `docs/` for local paths, private repo names, personal terms, em-dashes, and Portuguese leftovers before release.

## 10. Open Questions

No open questions. Locale contract, single-source English skill strategy, and public OSS hygiene rules are aligned across all delivery tracks.
