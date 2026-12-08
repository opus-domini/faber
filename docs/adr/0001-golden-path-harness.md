# ADR 0001: Deterministic Golden Path and Embedded Harness

- **Status:** Accepted
- **Date:** 2026-12-06

## 1. Context

Teams scaling AI-assisted engineering across multiple Go repositories repeatedly hit three problems:

1. **Cross-repository drift:** every new project spawns with diverging `Makefile` targets, lint rules, CI pipelines, and agent instructions, multiplying maintenance and onboarding overhead.
2. **Limits of pure prompts:** natural-language instructions in `AGENTS.md` guide agents but remain probabilistic. Across large refactors, they fail to stop architectural boundary violations, empty test filters (`go test -run` exiting `0` with zero tests run), or broken and orphaned documentation.
3. **External runtime friction for scaffolding:** Python- or Node-based generators add installation friction and make end-to-end validation of generated Go code harder to automate cleanly.

## 2. Decision

Build `faber` as a single static Go binary (`CGO_ENABLED=0`) featuring:

- embedded templates via `//go:embed` with deterministic rendering (`[[ ]]` delimiters to avoid colliding with GitHub Actions `${{ }}` expressions + `go/format.Source` on generated `.go` files);
- mechanical guardrails from the first commit (`depguard` in `.golangci.yml`, `mise.toml`, `scripts/go-test-nonempty.sh`, `TestDocsSidebar`, and uniform `make ci-fast`/`ci-full` gates);
- scaffolding, adoption, auditing, and ongoing evolution unified in one CLI (`faber new`, `faber init`, `faber check`, and `faber update` with alias `sync`) backed by an Agent-First contract (`--json`, `--dry-run`, exit codes `0`/`1`/`64`);
- automated contracts (`TestSkillsCanonicalSync` and `make self-check`) ensuring `faber` itself dogfoods the exact harness it distributes.

## 3. Alternatives Considered

- **Generic external generators (Cookiecutter, Copier, Yeoman):** require external runtimes (Python/Node), complicate end-to-end Go verification, and lack native continuous compliance auditing.
- **Fixed template copies (GitHub template repositories, or the Go-native `gonew`):** need no external runtime, but they copy one fixed template and at most rewrite its module path, so they cannot compose optional capabilities (`--cli`, `--api`, `--storage`, `--web`, `--daemon`, `--omarchy`) and provide no drift protection after repository creation.
- **Prompts and `AGENTS.md` alone without mechanical guardrails:** fail silently during large refactors and shift boundary enforcement onto human code reviewers.

## 4. Consequences

- **Positive:** zero runtime dependencies; 9 representative capability profiles (every storage engine plus the full-capability build) are generated and checked in CI with `faber check`, `gofmt`, `go vet`, `go test -race` (including `TestDocsSidebar`), and `golangci-lint`; harness upgrades scale across N repositories through `faber update` (alias `sync`).
- **Trade-offs:** evolving templates requires maintaining golden test coverage for every capability added to `faber`; the golden matrix does not exercise the generated `web/` npm/Vitest pipeline.

---

Back to [ADR Index](./) | Related: [Faber CLI Internals](/architecture/overview.md), [ADR 0002](0002-managed-manifest-and-updates.md)
