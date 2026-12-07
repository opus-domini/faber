# CLI Commands

The `faber` CLI organizes commands into explicit verbs backed by a deterministic contract for engineers, AI agents, and CI pipelines.

## Command Overview

Separating scaffolding, adoption, auditing, and upgrades prevents ambiguous side effects (such as creating `.faber.json` in the wrong directory):

| Command | Alias | Purpose | Precondition | What it writes |
|---|---|---|---|---|
| `faber new [name]` | `-` | Scaffold a new Go repository (greenfield) | Empty target directory (or `--force`) | Full project layout + 13 harness files + `.faber.json` |
| `faber init [path]` | `adopt` | Adopt an existing Go repository (brownfield) | `go.mod` present and no `.faber.json` (or `--force`) | Only the 13 harness files + `.faber.json` (all-or-nothing on conflict) |
| `faber check [path]` | `-` | Audit Golden Path and capability invariants | Repository directory | Nothing (strictly read-only) |
| `faber update [path]` | `sync` | Upgrade managed harness files safely | Existing `.faber.json` | Only the 13 harness files (3-way SHA-256) + `.faber.json` |
| `faber doctor` | `-` | Verify required and optional local tools | None | Nothing (read-only environment check) |
| `faber version` | `-` | Print version, commit, Go version, schema | None | Nothing |
| `faber completion` | `-` | Output `bash`, `zsh`, or `fish` completion | None | Completion script to `stdout` |

---

## faber new

Usage: `faber new [name]`

Scaffolds a new Go repository with mechanical guardrails, Docsify living docs, 8 `sdlc-*` skills, explicit locale configuration, and `.faber.json`.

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

### Interactive Wizard Behavior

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

## faber init

Usage: `faber init [path]` (alias: `adopt`)

Adopts an existing brownfield Go repository into the `faber` harness without touching business code, CI, `.golangci.yml`, `Makefile`, `.gitignore`, or team-owned legacy skills (see [ADR 0003](/adr/0003-brownfield-init.md)).

### Ownership Boundary and Safety Flow

```mermaid
flowchart TD
  START["faber init [path]<br/>Requires go.mod + symlink check"]
  CONF{{"Managed file diverges<br/>without --force?"}}
  ABORT["Abort (exit 1)<br/>Zero disk writes + conflict list"]
  APPLY["All-or-nothing preflight ok"]

  subgraph SG_MANAGED["Faber-Managed (Writes)"]
    HARNESS["13 harness files + .faber.json<br/>8 sdlc-* skills (with assets/scripts),<br/>specs/README.md, go-test-nonempty.sh, docs_test.go"]
  end

  subgraph SG_TEAM["Team-Owned (Untouched)"]
    TEAM["Go code, CI, .golangci.yml,<br/>Makefile, .gitignore, legacy skills"]
  end

  CHECK["Residual audit checklist<br/>Warnings + structured hints"]

  START --> CONF
  CONF -->|"Yes"| ABORT
  CONF -->|"No (or --force)"| APPLY
  APPLY -->|"writes atomically"| HARNESS
  APPLY -. "never modified" .-> TEAM
  HARNESS --> CHECK
  TEAM -. "audited read-only" .-> CHECK

  classDef entry fill:#1d4ed8,stroke:#60a5fa,color:#f8fafc,stroke-width:1.5px
  classDef gate fill:#b45309,stroke:#fbbf24,color:#fefce8,stroke-width:2px
  classDef core fill:#4338ca,stroke:#818cf8,color:#f8fafc,stroke-width:1.5px
  classDef domain fill:#047857,stroke:#34d399,color:#f8fafc,stroke-width:1.5px
  classDef readonly fill:#0f766e,stroke:#2dd4bf,color:#f8fafc,stroke-width:1.5px
  classDef danger fill:#be123c,stroke:#fb7185,color:#fff1f2,stroke-width:1.5px

  class START entry
  class CONF gate
  class APPLY,HARNESS core
  class TEAM domain
  class CHECK readonly
  class ABORT danger
```

### Adoption Safety Guarantees

- **Requires `go.mod` at root:** prevents polluting non-Go directories.
- **Prevents accidental re-initialization:** if `.faber.json` already exists and `--force` is not set, exits `1` suggesting `faber update`. If `.faber.json` is a symlink or directory, always fails (even with `--force`).
- **All-or-nothing on conflict:** if any of the 13 managed files already exists with non-canonical content and `--force` is not set, aborts in preflight without writing any file or `.faber.json` (exit code `1`), returning the complete conflict report.
- **Proactive brownfield warnings:**
  - preserves non-canonical skills in `.agents/skills/` (for example, `custom-analysis`, `custom-plan`) and reports them in `legacy_skills` + `warnings`;
  - detects allowlist `.gitignore` files (`*` or `/*`) that would hide `!/.faber.json`, `!/AGENTS.md`, `!/.agents`, or `!/specs`, and suggests the exact `!` allowlist lines;
  - warns when `docs/_sidebar.md` does not exist yet, noting that `TestDocsSidebar` will require it for `go test ./...` to pass;
  - detects duplicate `func TestDocsSidebar(` declarations in other `internal/contract/*_test.go` files and warns to remove the legacy definition so managed `internal/contract/docs_test.go` compiles cleanly;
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

### Sample JSON Output

```json
{
  "path": "/abs/path/to/repo",
  "dry_run": false,
  "force": false,
  "reinitialized": false,
  "target_version": "0.1.0",
  "project": {
    "name": "my-service",
    "module": "github.com/your-org/my-service",
    "author": "Your Team",
    "docs_lang": "en",
    "specs_lang": "en",
    "capabilities": ["cli", "api", "storage:sqlite"]
  },
  "manifest_written": true,
  "created": 13,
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

## faber check

Usage: `faber check [path]`

Audits a Go repository strictly read-only (confined via `os.OpenRoot` with symlink rejection) against **14 base invariants** plus capability-specific rules derived from `.faber.json`. Exits `0` when all rules pass, `1` when any rule fails, and `64` on invalid arguments.

| Flag | Default | Description |
|---|---|---|
| `--json` | `false` | Emit structured `Report` JSON including a `hint` for every failed rule |

For the complete rule catalog (all 14 base invariants, storage/web/omarchy capability checks, and `Makefile` quality targets), see [Audit Rules and Makefile](/reference/audit-and-makefile.md).

---

## faber update

Usage: `faber update [path]` (alias: `sync`)

Evolves the 13 managed harness files in already-adopted repositories (with `.faber.json`), using two-phase 3-way SHA-256 verification and atomic writes via `internal/safefs` (see [ADR 0002](/adr/0002-managed-manifest-and-updates.md)).

If `.faber.json` does not exist, exits `1` and directs you to run `faber init` first.

### 3-Way SHA-256 Decision Tree

```mermaid
flowchart TD
  START["faber update [path]<br/>os.OpenRoot + symlink preflight"]
  HAS_M{{".faber.json exists?"}}
  NO_M["exit 1<br/>Run faber init"]
  EXIST{{"File exists<br/>on disk?"}}
  CREATE["created<br/>Write asset"]
  EQ_CAN{{"Disk ==<br/>canonical?"}}
  PERM{{"Executable<br/>+x ok?"}}
  UNCH["unchanged"]
  CHMOD["updated<br/>Restore +x"]
  UNTOUCHED{{"Disk SHA-256<br/>== baseline?"}}
  AUTO["updated<br/>Auto-upgrade"]
  FORCE{{"--force<br/>passed?"}}
  OVER["updated<br/>Overwrite"]
  CONF["conflict (exit 1)<br/>Keep local edit"]

  START --> HAS_M
  HAS_M -->|"No"| NO_M
  HAS_M -->|"Yes"| EXIST
  EXIST -->|"No"| CREATE
  EXIST -->|"Yes"| EQ_CAN
  EQ_CAN -->|"Yes"| PERM
  PERM -->|"Yes"| UNCH
  PERM -->|"No"| CHMOD
  EQ_CAN -->|"No"| UNTOUCHED
  UNTOUCHED -->|"Yes<br/>(untouched)"| AUTO
  UNTOUCHED -->|"No (edited<br/>or untracked)"| FORCE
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

- **Two-phase execution (Phase 1 preflight -> Phase 2 atomic writes):** Phase 1 validates symlinks and classifies all 13 managed files before touching disk. On partial conflicts without `--force`, Phase 2 still applies safe non-conflict files and records their updated hashes in `.faber.json`, while preserving conflicted files, keeping `faber_version` pinned to the previous version, and exiting `1`.
- **Zero-write preview (`--dry-run`):** runs Phase 1 completely (emitting every planned change, conflict, and `next_action`) and skips Phase 2 without writing any file or `.faber.json`.

| Flag | Default | Description |
|---|---|---|
| `--dry-run` | `false` | Preview upgrades and conflicts without writing files or `.faber.json` |
| `--force` | `false` | Overwrite locally customized managed files |
| `--json` | `false` | Emit structured JSON report |

---

## Utility Commands

- **`faber doctor`:** verifies availability and versions of required tools (`go`, `git`, `make`, `golangci-lint`) and optional tools (`mise`, `govulncheck`, `node`, `npm`). Exits `0` if all required tools are healthy and `1` otherwise. Supports `--json`.
- **`faber completion [bash|zsh|fish]`:** outputs shell completion scripts (`install.sh` installs them automatically to standard XDG paths).
- **`faber version`:** prints binary version and commit; with `--json`, returns `version`, `commit`, `go_version`, and supported `.faber.json` `schema_version`.

---

## Agent-First CLI Contract

Every `faber` command follows a deterministic, zero-TUI contract designed for both human terminals and automated agent/CI runners (for the full rationale behind rejecting TUI frameworks and OSC probes, see [ADR 0004](/adr/0004-zero-tui-agent-first-cli.md)):

- **Semantic exit codes (`0`, `1`, `64`):** scripts and agents can separate invocation errors (`64`) from operational/audit/conflict failures (`1`).
- **Guaranteed JSON on `stdout`:** with `--json`, even usage (`64`) and operational (`1`) errors emit a structured JSON envelope. Projects generated with `--cli` inherit this exact contract.
- **Zero hanging prompts and `NO_COLOR`-aware output:** passing `<name>`, `--non-interactive`, `--json`, `CI=true`, or `FABER_NON_INTERACTIVE=1` disables prompts; ANSI color applies only on interactive TTYs without `NO_COLOR`/`CLICOLOR=0`.
- **Safe previews and actionable guidance:** `--dry-run` simulates mutations without writing to disk, and failures include structured `hint`, `next_action`, or `next_actions`.

### Exit Code Matrix

| Code | Meaning | When it occurs |
|---|---|---|
| `0` | Success | Scaffold/adoption/update converged without conflicts, `check` passed all rules, or `doctor` is healthy. For `faber init`, returns `0` when the harness converges cleanly even if manual residual checklist items remain (`audit_passed: false`). |
| `1` | Operational, audit, or conflict failure | Failed rule in `check`, missing required tool in `doctor`, unresolved conflict in `init`/`update` (without `--force`), existing `.faber.json` in `init` (without `--force`), missing `.faber.json` in `update`, missing `go.mod` in `init`, invalid symlink, or I/O error. |
| `64` | Usage error (`EX_USAGE`) | Unknown flag, extra positional arguments, invalid name/module/author/storage/BCP-47 locale, or incompatible flag combination (such as `--interactive` with `--json`). |

### JSON Error Envelope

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

Next: [Audit Rules and Makefile](/reference/audit-and-makefile.md)
