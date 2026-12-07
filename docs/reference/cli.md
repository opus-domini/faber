# CLI Commands

The `faber` CLI organizes commands into functional groups (`gh`-style) backed by a deterministic contract designed equally for engineers in a terminal, AI agents, and CI pipelines.

## Why an Agent-First Contract

Tools built solely for human reading routinely break automation when terminal whitespace shifts, hang waiting for interactive prompts or PTY OSC 10/11 queries, or return exit code `1` indiscriminately for both typos and business failures. `faber` eliminates those failure modes with five guarantees (see also [ADR 0004](/adr/0004-zero-tui-agent-first-cli.md)):

1. **Semantic exit codes (`0`, `1`, `64`):** separating `64` (`EX_USAGE`, BSD `sysexits.h`) from `1` lets scripts and agents immediately distinguish "invalid flag or argument (fix the invocation)" from "the command ran properly, but the audit failed or hit a file conflict (read `findings`/`changes` and act on `hint`)".
2. **Guaranteed JSON on `stdout` even on error:** whenever `--json` is passed to `new`, `init`, `check`, `update`, `doctor`, or `version`, `stdout` always emits valid JSON. Operational (`1`) or usage (`64`) errors that do not emit a command-specific report return the standard envelope `{"ok": false, "error": {"code", "message", "exit_code", "hint"}}`, preventing JSON parsers from crashing on plain text. Projects generated with `--cli` inherit this exact contract (`wantsJSON` + `cliErrorEnvelope`).
3. **Zero hanging prompts and zero alt-screen TUI:** pass `--non-interactive` or `--json`, or set `CI=true` / `FABER_NON_INTERACTIVE=1`, to disable prompts even inside a PTY. Moreover, `faber new <name>` **never** launches the wizard automatically when `<name>` is supplied, and there are no TUI frameworks (`bubbletea`/`lipgloss`/`huh`) or OSC 10/11 probes that can hang agent harnesses or wipe terminal scrollback.
4. **Zero-dep ANSI styling aware of TTY and `NO_COLOR`:** on human terminals (`stdout` is a TTY, `!asJSON`, `NO_COLOR == ""`, `CLICOLOR != "0"`, `TERM != "dumb"`), `internal/cli/style.go` highlights operational labels (`PASS`, `FAIL`, `WARN`, `conflict`, `TODO`, and `hint:`) without adding any module dependency; in pipes, redirects, `NO_COLOR=1`, or `--json`, output stays deterministic plain text.
5. **Preview and actionable next steps:** `--dry-run` (on `new`, `init`, and `update`) simulates the entire plan without touching disk; failures, conflicts, and pending items always emit `hint`, `next_action`, `next_actions`, or `next_steps`.

### Exit Code Matrix

| Code | Meaning | When it occurs |
|---|---|---|
| `0` | Success | Scaffold/adoption/update converged without conflicts, `check` passed all rules, or `doctor` is healthy. For `faber init`, returns `0` when the harness converges cleanly even if manual residual checklist items remain (`audit_passed: false`). |
| `1` | Operational, audit, or conflict failure | Failed rule in `check`, missing required tool in `doctor`, unresolved conflict in `init`/`update` (without `--force`), existing `.faber.json` in `init` (without `--force`), missing `.faber.json` in `update`, missing `go.mod` in `init`, invalid symlink, or I/O error. |
| `64` | Usage error (`EX_USAGE`) | Unknown flag, extra positional arguments, invalid name/module/author/storage/BCP-47 locale, or incompatible flag combination (such as `--interactive` with `--json`). |

### `--json` Error Envelope

```json
{
  "ok": false,
  "error": {
    "code": "usage_error",
    "message": "usage error: unsupported storage \"mongodb\" (supported: none, sqlite, postgres, mysql, mariadb)",
    "exit_code": 64,
    "hint": "Run \"faber init --help\" for valid arguments and flags"
  }
}
```

## Why `new`, `init`, `check`, and `update` Are Separate Commands

Overloading one command to scaffold fresh repos, adopt brownfield repos, and upgrade existing manifests introduces dangerous side effects (such as accidentally generating `.faber.json` when running `update` in the wrong directory). Each verb carries a clear intent and precondition:

| Command | Alias | Scenario | Precondition | What it writes |
|---|---|---|---|---|
| `faber new [name]` | `-` | New Go repository (greenfield) | Empty target directory (or `--force`) | Full project layout + 9 harness files + `.faber.json` |
| `faber init [path]` | `adopt` | Existing Go repository (brownfield) | `go.mod` present and no `.faber.json` (or `--force`) | Only the 9 harness files + `.faber.json` (all-or-nothing on conflict) |
| `faber check [path]` | `-` | Local and CI compliance audit | Repository directory | Nothing (strictly read-only) |
| `faber update [path]` | `sync` | Ongoing harness evolution | Existing `.faber.json` | Only the 9 harness files (3-way SHA-256) + `.faber.json` |

---

## `faber new [name]`

Scaffolds a new Go repository with mechanical guardrails, Docsify living docs, 6 `sdlc-*` skills, explicit locale configuration, and `.faber.json`.

Optional environment variables:
- `FABER_MODULE_PREFIX`: default module path prefix (for example, `github.com/your-org`), applied when `--module` is omitted.
- `FABER_AUTHOR`: default author/maintainer (for example, `"Your Team"`), applied when `--author` is omitted.
- `FABER_LANG`: default BCP-47 language for both `docs/` and `specs/` (default `"en"`), applied when `--lang` is omitted.
- `FABER_DOCS_LANG`: default BCP-47 language for `docs/` (overrides `FABER_LANG`).
- `FABER_SPECS_LANG`: default BCP-47 language for `specs/` (overrides `FABER_LANG`).
- `FABER_NON_INTERACTIVE` / `CI`: when truthy (`1`/`true`), automatically disable the interactive wizard.
- `NO_COLOR` / `CLICOLOR=0`: disable ANSI colors across all textual CLI output.

### Locale Precedence

- **`docs_lang`:** `--docs-lang` > `$FABER_DOCS_LANG` > `--lang` > `$FABER_LANG` > `"en"`
- **`specs_lang`:** `--specs-lang` > `$FABER_SPECS_LANG` > `--lang` > `$FABER_LANG` > `"en"`

Both values are normalized (for example, `pt-br` becomes `pt-BR`) and validated as BCP-47 tags; invalid tags fail with exit code `64`. Starter documentation renders idiomatic English by default and idiomatic Brazilian Portuguese when `docs_lang` is `pt-BR` or `pt`, while any valid BCP-47 tag is persisted in `.faber.json`, `AGENTS.md`, and `<html lang="...">`.

### Interactive Wizard Behavior (Stdlib)

The pure-stdlib wizard (`bufio.Scanner`) applies strict PTY guards so it never ambushes automation or humans:
- **Strict trigger:** runs only when `--interactive` is passed explicitly **or** when `faber new` is invoked without `<name>` while **both** `stdin` and `stdout` are TTYs, `TERM != "dumb"`, and none of `CI`, `FABER_NON_INTERACTIVE`, `--non-interactive`, or `--json` is set. Providing `<name>` (`faber new my-app`) scaffolds directly without prompts.
- **Inline validation with retry:** invalid inputs re-prompt the field (up to 3 attempts) rather than aborting the whole session with a usage error.
- **Language prompt:** prompts `Docs & specs language [en]:` (honoring `$FABER_LANG` as default), validates BCP-47 with up to 3 attempts, and sets both `docs_lang` and `specs_lang`.
- **Two-step numeric storage selector:** first asks whether to include a storage adapter (`Include storage adapter? (y/N)`, keeping `none` on `n`); when enabled, lists numbered options (`1) sqlite [default]`, `2) postgres`, `3) mysql`, `4) mariadb`, accepting `1-4` or the engine name) to avoid typos.
- **Explicit capability implications and confirmation:** shows inline hints for implied capabilities (`--web` -> `--api`; `--omarchy` -> `--cli`) and asks for final confirmation (`Proceed? (Y/n)`) before writing to disk.

| Flag | Default | Description |
|---|---|---|
| `--dir` | `./<name>` | Target directory |
| `--module` | `$FABER_MODULE_PREFIX/<name>` or `example.com/<name>` | Go module path |
| `--author` | `$FABER_AUTHOR` or `Maintainer` | Author/maintainer in `LICENSE` and `.faber.json` |
| `--description` | default summary | Short project description |
| `--go-version` | `1.27.4` | Pinned Go version in `go.mod` and `mise.toml` |
| `--lang` | `$FABER_LANG` or `en` | Default BCP-47 language for both `docs/` and `specs/` |
| `--docs-lang` | precedence above | BCP-47 language for living documentation (`docs/`, `README.md`, `<html lang>`) |
| `--specs-lang` | precedence above | BCP-47 language for specifications and plans (`specs/`) |
| `--cli` | `false` | Include grouped Cobra CLI |
| `--api` | `false` | Include `net/http` server with `/healthz` and DTOs |
| `--storage` | `none` (`sqlite` when value omitted) | `depguard`-isolated adapter: `sqlite`, `postgres` (`pgx/v5`), `mysql`, `mariadb`, or `none` |
| `--web` | `false` | Include Vite + React + TS SPA in `web/` embedded via `//go:embed` with `dev-web`/`build-web`/`test-web` wired into `make build` and `make ci-fast` (enables `--api`) |
| `--daemon` | `false` | Include `internal/daemon` and user systemd unit |
| `--omarchy` | `false` | Include embedded Omarchy bar plugin in `internal/omarchy/plugin/` (enables `--cli`) |
| `--git-init` | `true` | Initialize a local Git repository on branch `main` |
| `--force` | `false` | Allow writing into a non-empty directory |
| `--dry-run` | `false` | Validate options and list planned files without touching disk |
| `--interactive` | `false` | Launch the interactive wizard |
| `--non-interactive` | `false` | Disable prompts (exits `64` if `<name>` is missing) |
| `--json` | `false` | Emit structured JSON result (disables prompts) |

---

## `faber init [path]` *(alias: `adopt`)*

Adopts an existing brownfield Go repository into the `faber` harness without touching business code, CI, `.golangci.yml`, `Makefile`, `.gitignore`, or team-owned legacy skills.

### Adoption Safety Guarantees
- **Requires `go.mod` at root:** prevents polluting non-Go directories.
- **Prevents accidental re-initialization:** if `.faber.json` already exists and `--force` is not set, exits `1` suggesting `faber update`. If `.faber.json` is a symlink or directory, always fails (even with `--force`).
- **All-or-nothing on conflict:** if any of the 9 managed files already exists with non-canonical content and `--force` is not set, aborts in preflight without writing any file or `.faber.json` (exit code `1`), returning the complete conflict report.
- **Proactive brownfield warnings:**
  - preserves non-canonical skills in `.agents/skills/` (for example, `custom-analysis`, `custom-plan`) and reports them in `legacy_skills` + `warnings`;
  - detects allowlist `.gitignore` files (`*`) that would hide `.faber.json`, `.agents/`, or `specs/` and suggests the exact `!` allowlist lines;
  - warns when `docs/_sidebar.md` does not exist yet, noting that `TestDocsSidebar` will require it for `go test ./...` to pass;
  - emits a non-blocking warning when legacy root dotdirs `.refs/`, `.tmp/`, or `.notes/` exist on disk, suggesting migration to `.work/{refs,tmp,notes}/` without moving or editing user files.
- **Actionable residual checklist:** audits against the planned (`--dry-run`) or written manifest, listing every remaining manual tweak with a structured `hint`.

### Metadata, Locale, and Capability Precedence
- **`--author`:** `--author` > `$FABER_AUTHOR` > existing `.faber.json` author (on re-init with `--force`) > `Maintainer`.
- **`--docs-lang`:** `--docs-lang` > `$FABER_DOCS_LANG` > `--lang` > `$FABER_LANG` > existing `.faber.json` (on re-init with `--force`) > `"en"`.
- **`--specs-lang`:** `--specs-lang` > `$FABER_SPECS_LANG` > `--lang` > `$FABER_LANG` > existing `.faber.json` (on re-init with `--force`) > `"en"`.
- **Capabilities:** conservatively inferred from repository structure (`manifest.InferFromRepo`), with explicit tri-state overrides (passing `--omarchy` adds `omarchy` and implies `cli`; passing `--api=false` removes an unwanted inference; passing `--storage` without a value selects `sqlite`, including in `faber init --storage .`).

| Flag | Default | Description |
|---|---|---|
| `--dry-run` | `false` | Simulate adoption, warnings, and residual checklist without touching disk |
| `--force` | `false` | Overwrite diverging managed files and/or re-initialize `.faber.json` |
| `--json` | `false` | Emit structured `InitReport` JSON |
| `--module` | inferred from `go.mod` | Override the Go module path in the manifest |
| `--author` | precedence above | Set author/maintainer in the manifest |
| `--lang` | precedence above | Default BCP-47 language for both `docs/` and `specs/` |
| `--docs-lang` | precedence above | BCP-47 language persisted in `project.docs_lang` |
| `--specs-lang` | precedence above | BCP-47 language persisted in `project.specs_lang` |
| `--cli` | inferred | Force inclusion or removal (`--cli=false`) of `cli` capability |
| `--api` | inferred | Force inclusion or removal (`--api=false`) of `api` capability |
| `--storage` | inferred | Override storage: `sqlite`, `postgres`, `mysql`, `mariadb`, or `none` (omitted value defaults to `sqlite`) |
| `--web` | inferred | Force `web` capability (implies `api`) |
| `--daemon` | inferred | Force `daemon` capability |
| `--omarchy` | inferred | Force `omarchy` capability (implies `cli`) |

### Sample Output (`faber init . --json`)

```json
{
  "path": "/abs/path/to/repo",
  "dry_run": false,
  "force": false,
  "reinitialized": false,
  "target_version": "0.2.0",
  "project": {
    "name": "my-service",
    "module": "github.com/your-org/my-service",
    "author": "Your Team",
    "docs_lang": "en",
    "specs_lang": "en",
    "capabilities": ["cli", "api", "storage:sqlite"]
  },
  "manifest_written": true,
  "created": 9,
  "updated": 0,
  "unchanged": 0,
  "conflicts": 0,
  "changes": [
    {"path": ".agents/skills/sdlc-docs/SKILL.md", "action": "created", "reason": "new managed harness file"}
  ],
  "legacy_skills": ["custom-helper"],
  "warnings": [
    "Legacy non-canonical skill(s) preserved in .agents/skills/: custom-helper (review and remove manually after migrating to sdlc-*)"
  ],
  "checklist": [
    {
      "id": "ci-workflow",
      "name": "GitHub Actions CI with hardened checkout",
      "category": "ci",
      "passed": false,
      "message": ".github/workflows/ci.yml is missing required directive(s): persist-credentials: false",
      "hint": "Run `make ci-fast` and set `persist-credentials: false` in .github/workflows/ci.yml"
    }
  ],
  "audit_passed": false,
  "next_actions": [
    "Resolve the 1 manual checklist item(s) above, then run `faber check` to verify 100% compliance"
  ]
}
```

---

## `faber check [path]`

Audits a Go repository strictly read-only (confined via `os.OpenRoot` with symlink rejection) against **14 base invariants** plus capability-specific rules derived from `.faber.json`. Supports `--json`.

### Base Invariants (14 Rules)

| ID | Category | What it verifies |
|---|---|---|
| `go-mod` | `toolchain` | Presence of `go.mod` at repository root |
| `mise-toml` | `toolchain` | Pinned Go version (`go =`) in `mise.toml` aligned with `go.mod` |
| `golangci-depguard` | `quality` | `.golangci.yml` v2 with `depguard` enabled |
| `makefile-gates` | `quality` | `ci-fast:`, `ci-full:`, and `docs-check:` targets in `Makefile` |
| `nonempty-test-script` | `quality` | `scripts/go-test-nonempty.sh` present, non-empty, and executable (`+x`) |
| `ci-workflow` | `ci` | `.github/workflows/ci.yml` executes `ci-fast` with `persist-credentials: false`, or delegates to a 40-char SHA-pinned reusable workflow with `permissions: contents: read` |
| `agents-md` | `harness` | Presence of `AGENTS.md` at repository root |
| `sdlc-skills` | `harness` | Presence and valid frontmatter for all 6 `sdlc-*` skills under `.agents/skills/` |
| `specs-contract` | `harness` | Presence of `specs/README.md` |
| `specs-no-binaries` | `harness` | Rejects versioned binary media (`.png`, `.jpg`, `.jpeg`, `.gif`, `.webp`, `.webm`, `.mp4`, `.pdf`) inside `specs/` |
| `work-gitignored` | `harness` | `.work/` ignored in `.gitignore` (accepts explicit entry or allowlist `*` without `!.work`), plus brownfield leak guard: if legacy `.refs/` or `.tmp/` exists on disk, confirms it is also ignored |
| `faber-manifest` | `harness` | Presence and integrity of `.faber.json` (including valid BCP-47 `docs_lang`/`specs_lang`, defaulting omitted v1 fields to `"en"`) against the 9 managed files (suggests `faber init` when absent; reports available upgrades via `faber update`) |
| `docs-docsify` | `docs` | Presence of `docs/.nojekyll`, `docs/index.html`, and `docs/_sidebar.md` |
| `docs-contract-test` | `docs` | Presence of `func TestDocsSidebar` under `internal/contract/*_test.go` |

### Capability-Specific Rules (`.faber.json`)
- `storage:{sqlite,postgres,mysql,mariadb}`: requires a `depguard` `deny` rule isolating the storage driver in `.golangci.yml` (accepts canonical `*-adapter-boundary` or equivalent custom rule names).
- `web`: requires `internal/ui/embed.go` and `web/package.json` or `frontend/package.json` (greenfield uses `web/`; brownfield repos may keep `frontend/`).
- `omarchy`: requires `internal/omarchy/plugin/manifest.json` (canonical embedded layout) or `packaging/omarchy/manifest.json` (legacy brownfield layout).

---

## `faber update [path]` *(alias: `sync`)*

Evolves the 9 managed harness files in already-adopted repositories (with `.faber.json`), using two-phase 3-way SHA-256 verification (complete preflight before any atomic write via `internal/safefs`).

If `.faber.json` does not exist, exits `1` and directs you to run `faber init` first.

### 3-Way SHA-256 Decision Tree

```mermaid
flowchart TD
  START["faber update [path]<br/>os.OpenRoot + symlink preflight"]
  HAS_M{{".faber.json exists?"}}
  NO_M["Fail (exit 1)<br/>Hint: run faber init"]
  EXIST{{"File exists on disk?"}}
  CREATE["Action: created<br/>Write canonical asset"]
  EQ_CAN{{"Disk == canonical asset?"}}
  PERM{{"+x bit matches?"}}
  UNCH["Action: unchanged"]
  CHMOD["Action: updated<br/>Restore +x permission"]
  UNTOUCHED{{"Disk SHA-256 == baseline?"}}
  AUTO["Action: updated<br/>Upgrade automatically"]
  FORCE{{"--force passed?"}}
  OVER["Action: updated<br/>Overwrite with --force"]
  CONF["Action: conflict (exit 1)<br/>Preserve local customization"]

  START --> HAS_M
  HAS_M -->|"No"| NO_M
  HAS_M -->|"Yes"| EXIST
  EXIST -->|"No"| CREATE
  EXIST -->|"Yes"| EQ_CAN
  EQ_CAN -->|"Yes"| PERM
  PERM -->|"Yes"| UNCH
  PERM -->|"No"| CHMOD
  EQ_CAN -->|"No"| UNTOUCHED
  UNTOUCHED -->|"Yes (untouched)"| AUTO
  UNTOUCHED -->|"No (edited)"| FORCE
  FORCE -->|"Yes"| OVER
  FORCE -->|"No"| CONF

  classDef entry fill:#1d4ed8,stroke:#60a5fa,color:#f8fafc,stroke-width:1.5px
  classDef gate fill:#b45309,stroke:#fbbf24,color:#fefce8,stroke-width:2px
  classDef core fill:#4338ca,stroke:#818cf8,color:#f8fafc,stroke-width:1.5px
  classDef readonly fill:#0f766e,stroke:#2dd4bf,color:#f8fafc,stroke-width:1.5px
  classDef danger fill:#be123c,stroke:#fb7185,color:#fff1f2,stroke-width:1.5px

  class START entry
  class HAS_M,EXIST,EQ_CAN,PERM,UNTOUCHED,FORCE gate
  class UNCH readonly
  class CREATE,CHMOD,AUTO,OVER core
  class NO_M,CONF danger
```

| Flag | Default | Description |
|---|---|---|
| `--dry-run` | `false` | Preview upgrades and conflicts without writing files or `.faber.json` |
| `--force` | `false` | Overwrite locally customized managed files |
| `--json` | `false` | Emit structured JSON report |

---

## `faber doctor`, `faber completion`, and `faber version`

- **`faber doctor`**: verifies availability and versions of required tools (`go`, `git`, `make`, `golangci-lint`) and optional tools (`mise`, `govulncheck`, `node`, `npm`). Exits `0` if all required tools are healthy and `1` otherwise. Supports `--json`.
- **`faber completion [bash|zsh|fish]`**: outputs shell completion scripts (`./install.sh` installs them automatically to standard XDG paths).
- **`faber version`**: prints binary version and commit; with `--json`, returns `version`, `commit`, `go_version`, and supported `.faber.json` `schema_version`.

---

## `Makefile` Targets Reference

The GNU `Makefile` is the single contract shared by humans, AI agents, and CI in both `faber` itself and every repository created by `faber new`:

| Target | Behavior | Notes |
|---|---|---|
| `make docs-serve` | `[blocking]` Serves `docs/` via `python3 -m http.server --bind $(DOCS_HOST) -d docs $(DOCS_PORT)` | Defaults to `DOCS_HOST ?= 127.0.0.1`, `DOCS_PORT ?= 3000`; fails clearly if `python3` is missing; intentionally has no `docs` alias so agents do not invoke a blocking server by mistake. |
| `make test-short` | Runs `go test -short -race -shuffle=on ./...` | Fast dev and agent loop (skips slow E2E golden matrix). |
| `make test` | Runs `go test -race -shuffle=on ./...` | Includes deterministic seed regression corpora for `Fuzz*` targets. |
| `make test-coverage` | Writes `COVERAGE_PROFILE ?= .work/tmp/coverage.out` (creating `.work/tmp/` on demand) and checks the modest floor | `COVERAGE_MIN ?= 75` in `faber`, `65` in generated templates; in CI, writes summary to `$GITHUB_STEP_SUMMARY` and uploads artifact for 7 days. |
| `make coverage-html` | Generates `.work/tmp/coverage.html` from `.work/tmp/coverage.out` and prints a `file://` URL | Never opens a browser automatically (safe in headless shells and agent runs). |
| `make fuzz` | Runs native `Fuzz*` targets bounded by `FUZZ_TIME ?= 15s` | Zero extra dependencies (`FuzzCleanRel`, `FuzzParse`, `FuzzValidate`, `FuzzNormalizeArgs` in `faber`). |
| `make fmt` / `make fmt-check` | Formats and verifies Go code via `golangci-lint fmt` (explicitly enforcing an empty `--diff` output) | Covers the whole module while ignoring dotdirs (`.work/`) and `web/node_modules/`. |
| `make fix` | Runs `fmt` then `tidy` | Convenience target to format code and synchronize `go.mod`/`go.sum`. |
| `make ci-fast` / `make ci-full` | Pull-request gate (`tidy-check`, `fmt-check`, `vet`, `lint`, `test-coverage`, `docs-check`, `build` + `self-check` in `faber`) and mainline gate (`+ vuln`) | In `--web` projects, `build` depends on `build-web` and `ci-fast` runs `test-web build-web` (zero duplication in `ci.yml`). |
| `make install` | Installs binary to `$(BINDIR)` with `mkdir -p` + `install -m 755` | Portable across Linux and macOS BSD `install`. |
| `make release-check` / `make release-snapshot` | Validates `.goreleaser.yaml` and builds local snapshot release artifacts in `dist/` (without publishing) | Available in `faber`; real releases are published through `.github/workflows/release.yml` (`make release` intentionally exits non-zero). |
| `make clean` | Clears Go cache and removes `bin/`, `dist/`, `.work/tmp/`, `coverage.txt`, and `cover.out` | **Never** deletes `.work/refs/` or any subdirectory outside `.work/tmp/`. |
| `make help` | Prints grouped targets with ANSI accents only on TTY without `NO_COLOR` | Emits clean plain text in pipes or when `NO_COLOR=1`. |
