# Architecture and Boundaries

`faber` is compiled as a single static binary (`CGO_ENABLED=0`) with embedded templates via `//go:embed` and package boundaries mechanically enforced by the `depguard` linter in `.golangci.yml`. No critical structural rule relies solely on manual code review or wishful prompts.

## Layers and Dependency Diagram

The layers below map directly to the `depguard` rules configured in `.golangci.yml`:

```mermaid
%%{init: {'flowchart': {'nodeSpacing': 22, 'rankSpacing': 46, 'padding': 10}}}%%
flowchart TB
  subgraph SG_ENTRY["1. Entrypoint"]
    CMD["cmd/faber (cmd-layer)"]
    CLI["internal/cli<br/>Cobra, JSON, style.go"]
    CMD --> CLI
  end

  subgraph SG_CORE["2. Use Cases"]
    SCAFFOLD["internal/scaffold<br/>faber new"]
    UPDATER["internal/updater<br/>init, update"]
    AUDIT["internal/audit<br/>faber check"]
    DOCTOR["internal/doctor<br/>faber doctor"]
  end

  subgraph SG_INFRA["3. Infra"]
    TMPL["internal/templates<br/>//go:embed"]
    MANIFEST["internal/manifest<br/>.faber.json"]
  end

  subgraph SG_LEAF["4. Leaf"]
    SPEC["internal/spec<br/>domain"]
    SAFEFS["internal/safefs<br/>os.OpenRoot"]
    PKG["pkg/faber<br/>public API"]
  end

  CLI --> SCAFFOLD
  CLI --> UPDATER
  CLI --> AUDIT
  CLI --> DOCTOR

  SCAFFOLD --> TMPL
  UPDATER --> TMPL
  UPDATER --> MANIFEST
  AUDIT --> TMPL
  AUDIT --> MANIFEST

  TMPL --> SPEC
  MANIFEST --> SPEC
  MANIFEST --> SAFEFS
  MANIFEST --> PKG

  classDef entry fill:#1d4ed8,stroke:#60a5fa,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#4338ca,stroke:#818cf8,color:#f8fafc,stroke-width:1.5px
  classDef readonly fill:#0f766e,stroke:#2dd4bf,color:#f8fafc,stroke-width:1.5px
  classDef neutral fill:#334155,stroke:#94a3b8,color:#f8fafc,stroke-width:1.5px
  classDef domain fill:#047857,stroke:#34d399,color:#f8fafc,stroke-width:1.5px

  class CMD,CLI entry
  class SCAFFOLD,UPDATER core
  class AUDIT,DOCTOR readonly
  class TMPL,MANIFEST neutral
  class SPEC,SAFEFS,PKG domain
```

*Primary cross-layer dependencies shown; within layers `updater -> audit`, `templates -> manifest`, and `spec -> pkg/faber`, and upper layers also import leaf packages (`internal/spec`, `internal/safefs`, `pkg/faber`, `internal/manifest`) where allowed by `depguard`. Legend: blue = entry, indigo = mutator, teal = read-only, slate = infra, green = leaf.*

## Depguard Rules and Rationale

| Rule | Scope | What it blocks | Failure mode it prevents |
|---|---|---|---|
| `cmd-layer` | `cmd/faber/**` | Any `internal/` package except `internal/cli` | Prevents business logic or ad-hoc wiring from leaking into `main.go`, keeping the entrypoint trivial and testable through `internal/cli`. |
| `pkg-no-internal` | `pkg/faber/**` | Any package under `internal/` | Keeps the public contract (`Version`, `Commit`, `ErrUsage`, `ErrCheckFailed`) stable and decoupled from internal details. |
| `safefs-is-leaf` | `internal/safefs/**` | Any `faber/internal` package and `cobra` | Isolates filesystem security primitives (`os.OpenRoot`, ancestor/leaf symlink rejection, atomic writes) in a pure stdlib leaf package reusable without cycles. |
| `spec-is-leaf` | `internal/spec/**` | All other internal layers and `cobra` | Ensures domain rules (names, modules, storage engines, BCP-47 locale validation, capability normalization) stay 100% pure and testable without I/O or CLI concerns. |
| `manifest-isolation` | `internal/manifest/**` | `cli`, `templates`, `scaffold`, `audit`, `updater`, `doctor`, and `cobra` | Keeps `.faber.json` parsing, deterministic serialization, and repo inference decoupled from the use cases consuming the manifest. |
| `templates-isolation` | `internal/templates/**` | `cli`, `scaffold`, `audit`, `updater`, `doctor`, and `cobra` | Guarantees pure in-memory rendering (`//go:embed`) with zero disk side effects and no CLI coupling. |
| `core-no-cli` | `internal/{scaffold,audit,updater,doctor}/**` | `internal/cli` and `cobra` | Keeps core use cases transport-agnostic (free from flag parsing or terminal formatting). |
| `audit-no-mutators` | `internal/audit/**` | `internal/scaffold` and `internal/updater` | Mechanically guarantees `faber check` can never import mutating packages, preserving its strictly read-only nature and preventing cycles with `updater`. |

## Key Structural Decisions

### Why a strict 13-file managed harness boundary (not the whole repository)

Scaffolding tools that attempt 3-way merges across the entire repository (including `cmd/`, `internal/api/`, `Makefile`, and `.golangci.yml`) trigger constant merge conflicts the moment a team starts writing product code. In practice, that causes merge fatigue and abandoned upgrades.

`faber` solves this by defining a small, stable contract of **13 canonical harness files**:
- 6 core lifecycle skills under `.agents/skills/sdlc-{specify,research,plan,implement,review,docs}/SKILL.md`
- 2 optional read-only skills: `.agents/skills/sdlc-preview/` (`SKILL.md`, `assets/preview-shell.html`, `scripts/check-preview.sh`) and `.agents/skills/sdlc-challenge/SKILL.md`
- `specs/README.md`
- `scripts/go-test-nonempty.sh`
- `internal/contract/docs_test.go`

Business code, CI, `.gitignore`, and `.golangci.yml` belong exclusively to the team after creation (or are never touched in brownfield repositories adopted via `faber init`). Rather than rewriting a team's infrastructure files, `faber check` audits invariants and reports drift with actionable `hint` guidance.

### Why `internal/safefs`, `os.OpenRoot`, and atomic writes

Brownfield or cloned third-party repositories may contain symlinks in ancestor directories or leaf files pointing outside the repository root. Furthermore, overwriting a managed file or `.faber.json` in place risks leaving truncated files on interruption (`SIGINT` or disk failure).

Every target repository read and write therefore flows through `internal/safefs`:
1. **`os.OpenRoot`:** confines filesystem operations to the target repository root at the kernel/stdlib level.
2. **Ancestor and leaf symlink rejection:** blocks path traversal or out-of-root overwrites before any write occurs (preflight phase).
3. **`WriteFileAtomic`:** writes to a unique temporary file (`O_CREATE|O_EXCL`) inside the `os.Root`, sets explicit permissions (`0o644` or `0o755`), and atomically renames it into place.

### Why `internal/cli/style.go` (Zero-Dep ANSI) over a TUI framework

The `internal/cli` layer hosts the Cobra command tree, the hardened stdlib wizard (`new.go`), JSON error envelopes (`wantsJSON` + `cliErrorEnvelope`), and `internal/cli/style.go` without adding a single dependency beyond `cobra` (see [ADR 0004](/adr/0004-zero-tui-agent-first-cli.md)):

- **Zero TUI frameworks (`bubbletea`/`lipgloss`/`huh`):** preserves the lean static binary (~6 MB) and avoids dozens of transitive modules, alt-screen scrollback loss, and OSC 10/11 probe hangs inside AI agent PTYs.
- **Safe styling for humans and machines:** `style.go` applies ANSI color to `PASS`, `FAIL`, `WARN`, `conflict`, `TODO`, and `hint:` only when `stdout` is a TTY, `!asJSON`, `NO_COLOR == ""`, `CLICOLOR != "0"`, and `TERM != "dumb"`.
- **Contract propagated to `--cli` templates:** projects generated with `--cli` inherit the exact same guaranteed JSON error envelope and `0`/`1`/`64` exit codes.

### Why single-source English core with explicit project locales

`faber`'s codebase, documentation, and 8 canonical skills stay single-source **English** to prevent N-language drift in the 13-file SHA-256 managed harness. Meanwhile, generated and adopted projects persist explicit BCP-47 locales (`project.docs_lang` and `project.specs_lang`, defaulting to `"en"`) in `.faber.json` and `AGENTS.md` (see [ADR 0006](/adr/0006-english-core-and-project-locales.md)):

- `internal/spec` validates and normalizes BCP-47 tags (for example, `pt-br` becomes `pt-BR`), and `internal/manifest` falls back cleanly to `"en"` when older v1 manifests omit those keys.
- `internal/templates` exposes `DocsLang`, `SpecsLang`, `DocsIsPTBR`, and `SpecsIsPTBR` to project templates, shipping built-in idiomatic starter docs for `en` (default) and `pt-BR`, while setting `<html lang="[[.DocsLang]]">` and `AGENTS.md` rules so any valid BCP-47 locale works cleanly.

### Why `web/` instead of `frontend/`

In projects generated with `--web`, the Vite + React + TypeScript SPA lives in `web/` and is embedded in the Go binary via `internal/ui/` (`//go:embed all:dist`):
- Follows standard Go ecosystem layout (`web/` for web assets/apps alongside `cmd/`, `internal/`, and `pkg/`).
- Keeps 1:1 naming without cognitive friction across the flag (`--web`), directory (`web/`), `Makefile` targets (`dev-web`, `build-web`, `test-web`), `.gitignore` (`web/node_modules/`, `web/dist/`), and quality contract: `make build` depends on `build-web` and `make ci-fast` runs `test-web build-web` without duplicating steps in `.github/workflows/ci.yml`.

### Why `TestDocsSidebar`, `TestSkillsCanonicalSync`, `Fuzz*`, and `self-check`

- **`TestDocsSidebar` (`internal/contract/docs_test.go`):** fails CI if any link in `docs/_sidebar.md` targets a missing file or if any `.md` file under `docs/` is orphaned. Distributed as one of the 13 managed files in every repository.
- **`TestSkillsCanonicalSync` (`internal/contract/skills_sync_test.go`):** prevents drift inside `faber` itself by failing if any of the 13 canonical files in `faber` diverges from embedded assets in `internal/templates/assets/harness/`, loses its `+x` permission on managed scripts, or mismatches the SHA-256 digests recorded in `.faber.json`.
- **`make self-check` (executed inside `make ci-fast`):** runs `./bin/faber check .` on `faber`'s own repository, verifying all **14 base invariants** (including `work-gitignored` for the `.work/` workspace and `specs-no-binaries` against binary media or HTML previews in `specs/`).
- **Native fuzzing (`Fuzz*`) and modest coverage floor:** zero-dependency fuzz targets (`FuzzCleanRel` in `internal/safefs`, `FuzzParse` in `internal/manifest`, `FuzzValidate` in `internal/spec`, and `FuzzNormalizeArgs` in `internal/cli`) complement the modest coverage floor (`75%` in `faber`, `65%` in generated templates) and the Anti-Test-Theater rule (see [ADR 0005](/adr/0005-ephemeral-zones-artifacts-and-agentic-testing.md)).

---

Next: [CLI Commands](/reference/cli.md)
