# Independent Review: English Public OSS Release and Configurable Project Locales

> Destination: `specs/2026-12/06-english-oss-and-locales/review.md`
> References: `spec.md`, `plan.md`
> Audited scope: `feat/english-oss-and-locales` (full integrated public-OSS working tree and isolated scaffold smoke tests)
> Verdict: `APPROVED`

## 1. Executive Summary

An independent, read-only public open-source readiness audit verified all 6 engineering axes across the integrated codebase, templates, canonical SDLC harness, living Docsify documentation, OSS community governance files, and sanitized historical specs.

One minor localization defect (`REV-001`) was discovered in `internal/templates/assets/omarchy/BarWidget.qml.tmpl`, remediated with full regression coverage across `en`, `pt-BR`, hybrid, and `es` locales, and re-verified under `make ci-full`, `make fuzz FUZZ_TIME=2s`, and isolated `mktemp -d` end-to-end smoke tests. All 6 axes pass with zero open `BLOCKER`, `MAJOR`, or `MINOR` findings.

## 2. Verification Matrix by Axis

| Axis | Status | Evidence / Notes |
| --- | --- | --- |
| Spec Adherence | OK | `RF-01..RF-06`, `RNF-01..RNF-04`, and `CA-01..CA-04` verified. `git diff go.mod` is empty (single direct dependency: `github.com/spf13/cobra v1.10.2`). Explicit `docs_lang`/`specs_lang` marshaled in `.faber.json` (schema v1 backwards-compatible default `"en"`), exact CLI/env precedence (`--docs-lang` > `$FABER_DOCS_LANG` > `--lang` > `$FABER_LANG` > existing `.faber.json` on `init --force` > `"en"`), single-source English canonical skills + `AGENTS.md`, `en`/`pt-BR` starter templates + arbitrary BCP-47 tags, `CONTRIBUTING.md`, `SECURITY.md`, `docs/adr/0006-english-core-and-project-locales.md`, and sanitized English specs. |
| Architecture and Boundaries | OK | `golangci-lint run ./...` reported `0 issues` with all 8 `depguard` rules intact (`spec-is-leaf`, `safefs-is-leaf`, `manifest-isolation`, `templates-isolation`, `audit-no-mutators`, `cmd-layer`, `core-no-cli`, `pkg-no-internal`). `TestSkillsCanonicalSync` passed via `scripts/go-test-nonempty.sh` (all 9 managed harness files byte-for-byte synced with `.faber.json`). |
| Correctness and Edge Cases | OK | Isolated `mktemp -d` smoke tests passed post-fix: `en` default (`17/17` and full `--omarchy --daemon` `18/18` `faber check` with English QML tooltips), `pt-BR` (`16/16` and full `18/18` with `TestDocsSidebar` passing inside generated repo), hybrid (`--docs-lang en --specs-lang pt-BR` and reverse), env normalization (`FABER_LANG=pt-br` -> `pt-BR`, `zh-hans-cn` -> `zh-Hans-CN`), `faber init --force` locale preservation and overrides, non-built-in BCP-47 (`--lang es`, `<html lang="es">`, `TestDocsSidebar` PASS), legacy v1 manifest lacking `docs_lang`/`specs_lang` (`faber check` `17/17` PASS, `faber update --dry-run` 0 conflicts), and invalid locale rejection (exit `64` + structured JSON error envelope). |
| Security and Public OSS Hygiene | OK | `govulncheck` clean (`No vulnerabilities found`), `shellcheck install.sh && bash -n install.sh` clean, `.github/workflows/ci.yml` hardened (`contents: read`, `persist-credentials: false`), `LICENSE` (MIT 2026), `CONTRIBUTING.md`, and `SECURITY.md` verified. Repository-wide scan across all 155 working-tree files found 0 secrets/tokens/keys, 0 local filesystem paths, 0 private sibling repo names, 0 personal/non-public references, 0 em-dashes/en-dashes in prose, 0 forbidden jargon, 0 binary media files under `specs/`, and 0 stray Portuguese leftovers in English/core files or full `en` scaffolds. |
| Test Quality (Anti-Test-Theater) | OK | Post-fix `make ci-full` green: `0 issues`, coverage `88.4%` (`>= 75%` minimum), all 9 golden profiles + `TestGoldenDepguardBlocksSQLiteLeak` PASS, `TestDocsSidebar` PASS, `make self-check` `14/14` PASS, `govulncheck` clean. `make fuzz FUZZ_TIME=2s` passed across all 4 fuzz targets (5.1M total execs: `FuzzNormalizeArgs` 1.03M, `FuzzParse` 520k, `FuzzCleanRel` 2.75M, `FuzzValidate` 807k). New tests verify real black-box contracts, negative cases, and fuzz invariants with zero test theater. |
| Documentation and CLI Parity | OK | Exact parity verified across all 7 `--help` outputs (`faber`, `new`, `init`, `check`, `update`, `doctor`, `version`), `docs/reference/cli.md`, `README.md`, `docs/adr/0006-english-core-and-project-locales.md`, and `docs/getting-started/quickstart.md`. Headless browser verification over `make docs-serve` confirmed all 7 Mermaid diagrams render cleanly (`hasError: false`, 0 console errors). Zero broken local links and clean `git diff --check`. |

## 3. Findings

### REV-001: Hardcoded Portuguese tooltip in `BarWidget.qml.tmpl` [`MINOR` -> Resolved]
- **Location:** `internal/templates/assets/omarchy/BarWidget.qml.tmpl:21`
- **Evidence:** Initial `en` scaffold with `--omarchy` emitted `tooltipText: root.available ? "Full Demo ativo" : "Full Demo indisponível"` regardless of `docs_lang`.
- **Impact:** Non-`pt-BR` projects with the Omarchy capability received Portuguese UI tooltip strings.
- **Resolution:** Localized line 21 with `[[if .DocsIsPTBR]]` (`"[[.Title]] ativo"` / `"[[.Title]] indisponível"`) and `[[else]]` (`"[[.Title]] active"` / `"[[.Title]] unavailable"`), added `packaging/omarchy/BarWidget.qml` assertions across `en`, `pt-BR`, hybrid, and `es` in `TestRenderProjectLocalesDefaultPTBRAndHybrid` (`internal/templates/render_test.go`), and re-verified on `make ci-full` plus isolated `en` and `pt-BR` full scaffolds.

## 4. Recommended Next Steps

- Integrate `feat/english-oss-and-locales` into `main` after verifying a clean detached sibling worktree (`make ci-fast && make self-check`).
- Reinstall `faber` locally via `./install.sh` and confirm `faber version`, `faber doctor`, and `faber check .` on `PATH`.
