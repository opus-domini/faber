# ADR 0006: English Core and Explicit Project Locales

- **Status:** Accepted (amended 2026-12-07: the canonical set is now 8 skills in 13 managed files; `sdlc-preview` and `sdlc-challenge` follow the same single-source English and locale rules)
- **Date:** 2026-12-06

## 1. Context

As **Faber** becomes a public open-source project, two distinct language requirements emerge:

1. **Public OSS accessibility for `faber` itself:** keeping `faber`'s own README, Docsify documentation, ADRs, CLI copy, specifications, and canonical SDLC skills in a non-English language restricts external contributors and users.
2. **Multilingual authoring for generated and adopted repositories:** engineering teams using `faber` routinely author living documentation (`docs/`) and specifications (`specs/`) in their working language (for example, `pt-BR` or `es`), or intentionally split them (for example, public living docs in `en` alongside internal engineering specs in `pt-BR`).

Meanwhile, duplicating the 6 canonical `sdlc-*` skills into N localized copies would fragment the 9-file SHA-256 managed harness, multiply maintenance cost, and introduce prompt drift across languages. Conversely, omitting locale metadata from `.faber.json` leaves AI agents guessing which language to use when creating `specs/` and `docs/`.

## 2. Decision

Separate the language of `faber`'s core harness (single-source English) from the explicit, configurable locales of each target repository:

- **100% English core and single-source canonical skills:** `faber`'s repository (`README.md`, `CONTRIBUTING.md`, `SECURITY.md`, `AGENTS.md`, `docs/`, `docs/adr/`, `specs/`) and all 6 canonical `sdlc-*` skills under `internal/templates/assets/harness/` stay single-source **English**. Code, identifiers, comments, CLI messages, `Makefile` targets, and commit messages remain English across generated repositories.
- **Explicit `docs_lang` and `specs_lang` in `.faber.json` (defaulting to `"en"`):**
  - Add explicit `project.docs_lang` and `project.specs_lang` fields to `.faber.json` (always marshaled explicitly).
  - Preserve full backward compatibility with schema v1: when older manifests omit `docs_lang` or `specs_lang`, `manifest.Parse` defaults them seamlessly to `"en"`.
  - Normalize and strictly validate both fields as BCP-47 tags (`^[a-zA-Z]{2,3}(?:-[a-zA-Z0-9]{2,8})*$`, lowercasing the primary subtag and uppercasing 2-letter regions such as `pt-br` -> `pt-BR`; invalid values return `faber.ErrUsage` / exit code `64`).
- **Deterministic CLI flags, environment variables, and wizard prompt:**
  - Expose `--lang <bcp47>`, `--docs-lang <bcp47>`, and `--specs-lang <bcp47>` on both `faber new` and `faber init`, backed by `FABER_LANG`, `FABER_DOCS_LANG`, and `FABER_SPECS_LANG`.
  - Apply deterministic precedence:
    - `docs_lang`: `--docs-lang` > `$FABER_DOCS_LANG` > `--lang` > `$FABER_LANG` > existing `.faber.json` (on `init --force`) > `"en"`.
    - `specs_lang`: `--specs-lang` > `$FABER_SPECS_LANG` > `--lang` > `$FABER_LANG` > existing `.faber.json` (on `init --force`) > `"en"`.
  - Add a BCP-47 validated `Docs & specs language [en]:` prompt (3-attempt retry, honoring `$FABER_LANG`) to `faber new --interactive`.
- **Locale-aware canonical skills and starter templates:**
  - Every canonical authoring skill (`sdlc-specify`, `sdlc-research`, `sdlc-plan`, `sdlc-review`, `sdlc-docs`) instructs agents to write artifacts in the target language configured in `AGENTS.md` (`Language & Conventions`) and `.faber.json` (`project.specs_lang` for `specs/`, `project.docs_lang` for `docs/`, defaulting to `en`).
  - Template rendering exposes `DocsLang`, `SpecsLang`, `DocsIsPTBR`, and `SpecsIsPTBR` (true for `pt-BR` or bare `pt`) in `templateData`. Built-in starters (`README.md`, `docs/**`, `internal/ui/dist/index.html`, and the Omarchy `BarWidget.qml` tooltip) render idiomatic **English** by default and idiomatic **Brazilian Portuguese** when `DocsIsPTBR` is true; `AGENTS.md` switches to pt-BR only when **both** `DocsIsPTBR` and `SpecsIsPTBR` are true, so hybrid repositories keep an English `AGENTS.md` that declares both locales. All filenames stay invariant (`quickstart.md`, `overview.md`, `0001-initial-architecture.md`) so `TestDocsSidebar` contracts stay uniform.
  - Any other valid BCP-47 tag (such as `es`, `fr`, `de`, `ja`) is supported cleanly through `<html lang="[[.DocsLang]]">`, `.faber.json`, and explicit `AGENTS.md` language conventions (starting from English starter copy).

## 3. Alternatives Considered

- **Shipping N localized copies of the 6 canonical `sdlc-*` skills:** creates N x 6 skill files inside `//go:embed`, complicates 3-way SHA-256 conflict handling if a project changes locale later, and invites subtle behavioral drift across translations. Modern LLMs execute English skill instructions reliably while producing fluent prose in the locale configured in `AGENTS.md` and `.faber.json`.
- **Single `--lang` field without separate `docs_lang` and `specs_lang`:** blocks a common real-world workflow where teams keep living docs (`docs/`) in English (`en`) for broad consumption while writing internal specs and plans (`specs/`) in their team's native language (`pt-BR`).
- **Pre-translating starter docs into many languages:** multiplies template branching and maintenance overhead; shipping built-in `en` + `pt-BR` starters while supporting arbitrary BCP-47 tags via metadata and `AGENTS.md` keeps templates lean and auditable.

## 4. Consequences

- **Positive:** `faber` launches publicly with crisp, idiomatic English documentation and zero harness fragmentation; `.faber.json` makes locale expectations explicit and machine-readable without breaking schema v1; supports pure English, pure `pt-BR`, hybrid (`--docs-lang en --specs-lang pt-BR`), and arbitrary BCP-47 locales seamlessly.
- **Trade-offs:** projects configured with a BCP-47 tag other than `en` or `pt-BR` start with English starter prose until updated by humans or `sdlc-docs`, while `<html lang>`, `.faber.json`, and `AGENTS.md` declare the chosen locale from the first commit.

---

Back to [ADR Index](./) | Related: [ADR 0002](0002-managed-manifest-and-updates.md), [ADR 0003](0003-brownfield-init.md), [CLI Commands](/reference/cli.md), [SDLC Skills Catalog](/reference/skills.md)
