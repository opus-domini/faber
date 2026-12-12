# CLI Commands

Reference for every `faber` command: usage, flags, defaults, environment variables, exit codes, and the JSON contract. For a guided first run, start with the [Quickstart](/getting-started/quickstart.md).

## Command Overview

Separating scaffolding, adoption, auditing, and upgrades prevents ambiguous side effects (such as creating `.faber.json` in the wrong directory):

| Command | Purpose | Precondition | What it writes |
|---|---|---|---|
| `faber new [name]` | Scaffold a new Go repository (greenfield) | Empty target directory (or `--force`) | Full project layout, the 13 [managed harness files](/reference/manifest.md#managed-files), and `.faber.json` (with `--force`, overwrites colliding files) |
| `faber init [path]` (alias `adopt`) | Adopt an existing Go repository (brownfield) | `go.mod` present and no `.faber.json` (or `--force`) | Only the 13 managed harness files and `.faber.json` (all-or-nothing on conflict) |
| `faber check [path]` | Audit the [base invariants](/reference/audit-and-makefile.md#base-invariants) and the [capability rules](/reference/audit-and-makefile.md#capability-specific-rules) | Repository directory | Nothing |
| `faber update [path]` (alias `sync`) | Upgrade managed harness files | Existing `.faber.json` | Only the 13 managed harness files (3-way SHA-256 check, any conflict stops all writes) and `.faber.json` |
| `faber doctor` | Check required and optional local tools | None | Nothing |
| `faber version` | Print version and commit (`--json` adds Go version and schema) | None | Nothing |
| `faber completion` | Print `bash`, `zsh`, or `fish` completion | None | Completion script to `stdout` |

## Agent-First CLI Contract

Every command follows the same rules, so scripts, agents, and CI can run `faber` without a terminal. [ADR 0004](/adr/0004-zero-tui-agent-first-cli.md) records why `faber` uses a standard-library wizard and ANSI styler instead of a terminal UI (TUI) framework.

- **Exit codes:** `0` on success, `1` when the command ran and failed (an operational error, a failed audit or `doctor` run, or an unresolved `init`/`update` conflict), and `64` when the invocation was invalid.
- **Flag support:** `--json` works on every command except `completion`, and `--dry-run` only on `new`, `init`, and `update`, the three commands that write files. Elsewhere either flag is unknown and exits `64` (for example, `faber check --dry-run`).
- **One JSON document on `stdout`:** with `--json`, each run prints exactly one JSON document; only `--help` prints text instead. Usage errors, and errors that stop a command before it builds its report, print the [JSON error envelope](/reference/cli.md#json-error-envelope).
- **Verdicts are reports, not errors:** a failing `check` rule, an unhealthy required tool in `doctor`, or an `init`/`update` conflict exits `1` with the command's normal report, which has no `ok` key. Test for `ok` first, then read `passed`, `healthy`, or `conflicts`.
- **No prompts in automation:** only the `faber new` wizard prompts. Passing a project name (`<name>`), `--non-interactive`, `--json`, `CI=true`, or `FABER_NON_INTERACTIVE=1` disables it.
- **Color only on interactive terminals:** ANSI badges appear only when `stdout` is a TTY and none of `--json`, `NO_COLOR`, `CLICOLOR=0`, or `TERM=dumb` is set.
- **Previews and hints:** `--dry-run` plans every change without writing to disk. Failed `check` rules carry a `hint`, `update` reports `next_action`, `init` reports `next_actions`, and known operational errors add `error.hint`.
- **Generated CLIs:** projects generated with `--cli` print the same envelope for every error under `--json`, without `error.hint`.

### Exit Code Matrix

| Code | Meaning | When it occurs |
|---|---|---|
| `0` | Success | Scaffold, adoption, or update converged without conflicts (including a dry-run), `check` passed every rule, or `doctor` is healthy. `faber init` also returns `0` when residual checklist items remain (`audit_passed: false`). |
| `1` | Operational, audit, or conflict failure | Failed rule in `check`; missing, broken, or incompatible required tool in `doctor`; unresolved conflict in `init`/`update` (without `--force`); non-empty target directory in `new` (without `--force`) or a declined wizard confirmation; missing `go.mod`, or existing `.faber.json` without `--force`, in `init`; missing, malformed, or newer-`schema_version` `.faber.json` in `update` (upgrade `faber` for a newer schema; an invalid language tag in it exits `64`); invalid symlink; or I/O error. |
| `64` | Usage error (`EX_USAGE`) | Unknown command or flag, extra positional arguments, missing or unsupported `completion` shell, invalid name/module/author/description/storage/`--go-version`/BCP-47 language tag, or incompatible flag combination (such as `--interactive` with `--json`). |

### JSON Output by Command

With `--json`, each command prints a report with these top-level keys; `*` marks a key that is omitted when empty.

| Command | Top-level `--json` keys | What exit `1` looks like |
|---|---|---|
| `new` | `target_dir`, `dry_run`\*, `project`, `capabilities`, `files`, `git_inited`, `next_steps`\* | Error envelope |
| `init` | See [Sample JSON Output](/reference/cli.md#sample-json-output) | Report with `conflicts > 0`, or error envelope |
| `check` | `path`, `passed`, `passed_count`, `failed_count`, `assessment`\*, `findings[]` (`id`, `name`, `category`, `passed`, `message`, `hint`\*) | Report with `passed: false`, or error envelope |
| `update` | `path`, `dry_run`, `force`, `manifest_found`, `manifest_updated`, `previous_version`\*, `target_version`, `created`, `updated`, `unchanged`, `conflicts`, `preview_only`, `assessment`, `checklist`, `next_action`\*, `changes[]` (`path`, `action`, `reason`\*) | Report with `conflicts > 0`, or error envelope |
| `doctor` | `healthy`, `missing_required`\*, `checks[]` (`name`, `required`, `installed`, `healthy`, `path`\*, `version`\*, `built_with`\*, `message`) | Report with `healthy: false` |
| `version` | `version`, `commit`\*, `go_version`, `schema_version` | Not applicable |

### Shared assessment

`check`, `init` and `update` report structural evidence. `check` omits `assessment` when the manifest is missing or invalid. In that case check the `faber-manifest` finding before interpreting missing capabilities.

- `capabilities[]` lists the sorted union of declared and inferred names. Each entry includes `name`, `declared`, `inferred` and `rules`. The last field lists active rule IDs. Read the findings for their verdicts. In a preview of adoption, declarations come from the proposed project.
- `retired_files[]` lists manifest paths outside the current embedded inventory. `update` preserves these paths and hashes.
- `advice[]` suggests a manual review of visible patterns, such as a direct test filter. These suggestions do not change exit status.

`init` and `update` also report a `checklist` of failed rules outside the managed changes. A successful update can have a nonempty checklist. For `update`, `preview_only` indicates a development binary inspecting a release. `dry_run` indicates the user requested a preview. `manifest_updated` in a dry run describes the proposed manifest change, even when applying it requires a different binary. A conflict sets it to false.

For an example that preserves exit codes, see [Compare several repositories](/guide/upgrades.md#compare-several-repositories).

### JSON Error Envelope

Usage errors, and operational errors that stop a command before it builds a report, print this envelope on `stdout`. `code` is `usage_error` or `operational_error`, and `hint` is omitted when no fix is known. Without `--json`, the same message and hint go to `stderr`.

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

## Environment Variables

`faber` reads these variables at run time; the matching flag, when passed, takes precedence.

| Variable | Applies to | Effect |
|---|---|---|
| `FABER_MODULE_PREFIX` | `new` | Module path `$FABER_MODULE_PREFIX/<name>` when `--module` is omitted (otherwise `example.com/<name>`) |
| `FABER_AUTHOR` | `new`, `init` | Author when `--author` is omitted (otherwise `Maintainer`) |
| `FABER_LANG` | `new`, `init` | BCP-47 language tag (for example `en` or `pt-BR`) for both `docs/` and `specs/` when `--lang` is omitted |
| `FABER_DOCS_LANG` | `new`, `init` | Language for `docs/`; overrides `--lang` and `FABER_LANG` (see [Locale Precedence](/reference/cli.md#locale-precedence)) |
| `FABER_SPECS_LANG` | `new`, `init` | Language for `specs/`; overrides `--lang` and `FABER_LANG` |
| `FABER_NON_INTERACTIVE`, `CI` | `new` | Any value except empty, `0`, `false`, `no`, or `off` disables the automatic wizard (`--interactive` still forces it) |
| `NO_COLOR` (non-empty), `CLICOLOR=0`, `TERM=dumb` | `init`, `check`, `update`, `doctor` | Disable ANSI badges (color is also off when `stdout` is not a TTY or `--json` is set); `TERM=dumb` also disables the automatic `new` wizard (`--interactive` still forces it) |

## faber new

Usage: `faber new [name]`

Scaffolds a new Go repository with mechanical guardrails, Docsify living docs, the 8 `sdlc-*` skills, explicit locale configuration, and `.faber.json`. For the files each capability adds, see [Generated App Blueprint: Layers and Capabilities](/guide/project-blueprint.md#layers-and-capabilities). After writing, it prints `Next steps` (JSON `next_steps`): `cd` into the target, `mise install`, `make build-web` with `--web`, `make tidy && make ci-fast`, an optional `make skills-link` for Claude Code, and the baseline `git commit` when it initialized Git itself. `faber new` itself writes nothing under vendor paths such as `.claude/` ([SDLC Skills Catalog: Using Skills with Your Agent](/reference/skills.md#using-skills-with-your-agent)).

Choose a lowercase kebab-case name of 2–64 characters. Faber removes hyphens for the package name and rejects Go keywords, `main`, `internal`, `vendor`, `testdata` and invalid Go import paths such as `aux`. This also rejects `ma-in` and `au-x`. Names such as `domain`, `cobra` and `time` work because generated code imports its version package under an explicit alias.

Forced writes still validate any existing manifest and the [allowed version transition](/guide/upgrades.md#choose-the-binary). `new --force` can replace application files. Use `init` to adopt a working repository.

### faber new Flags

| Flag | Default | Description |
|---|---|---|
| `--dir` | `./<name>` | Target directory |
| `--module` | `$FABER_MODULE_PREFIX/<name>` or `example.com/<name>` | Go module path |
| `--author` | `$FABER_AUTHOR` or `Maintainer` | Author/maintainer in `LICENSE` and `.faber.json` |
| `--description` | `Go project crafted with faber` | Short project description |
| `--go-version` | `1.27.5` | Pinned Go version in `go.mod` and `mise.toml`. Minimum 1.25, or 1.26 with the current SQLite driver. `X.Y` becomes `X.Y.0` for `GOTOOLCHAIN` |
| `--lang` | `$FABER_LANG` or `en` | Default BCP-47 language for both `docs/` and `specs/` |
| `--docs-lang` | see [Locale Precedence](/reference/cli.md#locale-precedence) | BCP-47 language for living documentation (`docs/`, `README.md`, `<html lang>`) |
| `--specs-lang` | see [Locale Precedence](/reference/cli.md#locale-precedence) | BCP-47 language for specifications and plans (`specs/`) |
| `--cli` | `false` | Include grouped Cobra CLI |
| `--api` | `false` | Include `net/http` server with `/healthz` and DTOs |
| `--storage` | `none` (`sqlite` when value omitted) | `depguard`-isolated adapter: `sqlite`, `postgres` (`pgx/v5`), `mysql`, `mariadb`, or `none`. A bare `--storage` must be last or followed by another flag (`faber new my-app --storage`); in `faber new --storage my-app`, `my-app` is parsed as the engine |
| `--web` | `false` | Include a Vite + React + TS SPA in `web/`, embedded via `//go:embed` (enables `--api`). `make build` depends on `build-web`, and `make ci-fast` also runs `test-web` |
| `--daemon` | `false` | Include `internal/daemon` and user systemd unit |
| `--omarchy` | `false` | Include the Omarchy bar plugin in `internal/omarchy/plugin/`, installed with `make install-omarchy` (enables `--cli`) |
| `--git-init` | `true` | Initialize a local Git repository on branch `main` (when it initializes a new repository, also appends the green baseline `git commit` command to `Next steps`) |
| `--force` | `false` | Write into a non-empty directory. Any existing file whose path matches a generated file (for example `go.mod`, `Makefile`, `README.md`, `.gitignore`) is overwritten without a prompt; other files are left in place. To add `faber` to an existing repository, use `faber init`. |
| `--dry-run` | `false` | Validate options and plan files without writing to disk; human output prints only the file count, and `--json` lists every file |
| `--interactive` | `false` | Launch the interactive wizard (exits `64` with `--json` or `--non-interactive`) |
| `--non-interactive` | `false` | Disable prompts (exits `64` if `<name>` is missing) |
| `--json` | `false` | Emit structured JSON result (disables prompts) |

### Locale Precedence

`faber new` resolves each language from the first source that is set:

- **`docs_lang`:** `--docs-lang` > `$FABER_DOCS_LANG` > `--lang` > `$FABER_LANG` > `"en"`
- **`specs_lang`:** `--specs-lang` > `$FABER_SPECS_LANG` > `--lang` > `$FABER_LANG` > `"en"`

Both values are normalized (for example, `pt-br` becomes `pt-BR`) and validated as BCP-47 tags; invalid tags fail with exit code `64`. Starter documentation renders idiomatic English by default and idiomatic Brazilian Portuguese when `docs_lang` is `pt-BR` or `pt`, while any valid BCP-47 tag is persisted in `.faber.json`, `AGENTS.md`, and `<html lang="...">`. [ADR 0006](/adr/0006-english-core-and-project-locales.md) records why code, CLI output, and skills stay in English while these two settings localize `docs/` and `specs/`.

### Interactive Wizard Behavior

The wizard uses only the standard library (`bufio.Scanner`) and writes its prompts to `stderr`, so `stdout` stays clean for the result:

- **Trigger:** runs only when `--interactive` is passed explicitly **or** when `faber new` is invoked without `<name>` while **both** `stdin` and `stdout` are TTYs, `TERM != "dumb"`, and none of `CI`, `FABER_NON_INTERACTIVE`, `--non-interactive`, or `--json` is set. Providing `<name>` (`faber new my-app`) scaffolds directly without prompts.
- **Inline validation with retry:** an invalid answer re-prompts the field, up to 3 attempts. The third invalid answer, or end of input on a field whose default is invalid (such as an empty project name), aborts the session with exit code `64`.
- **Language prompt:** prompts `Docs & specs language [en]:` (defaulting to the docs language resolved from flags and environment), validates BCP-47 with up to 3 attempts, and sets both `docs_lang` and `specs_lang`. When flags or environment already resolve different docs and specs languages (for example, `--docs-lang en --specs-lang pt-BR`), the wizard skips this prompt and keeps the split.
- **Two-step storage selector:** asks `Include isolated storage adapter (with depguard)? (y/N):` and keeps `none` on `n`. On `y`, it lists `1) sqlite [default]  2) postgres  3) mysql  4) mariadb` and asks `Select engine [1-4 or name] [sqlite]:`, accepting a number or an engine name.
- **Explicit capability implications and confirmation:** shows inline hints for implied capabilities (`--web` -> `--api`; `--omarchy` -> `--cli`) and asks for final confirmation (`Proceed? (Y/n)`) before writing to disk; answering `n` exits `1` without writing anything.

## faber init

Usage: `faber init [path]` (alias: `adopt`)

Adopts an existing Go repository (brownfield): it writes the 13 managed harness files and `.faber.json`, and leaves business code, CI, `.golangci.yml`, `Makefile`, `.gitignore`, and skills outside the `sdlc-*` set untouched ([ADR 0003](/adr/0003-brownfield-init.md)).

### Ownership Boundary and Safety Flow

Follow the default path after the `go.mod`, symlink, schema and version checks. Even a preview checks for conflicts. The second diagram starts only when the first one reaches **Ready**.

<div class="mermaid-pair">

```mermaid
flowchart TB
  accTitle: 1. Adoption checks
  accDescr: Without force, an existing manifest directs you to update. A conflict in any managed file stops adoption before anything is written.
  A(["faber init"]):::entry --> B{{"Already adopted?"}}:::gate
  B -->|Yes| C("<b>Exit 1</b><br/>Use update"):::stop
  B -->|No| D{{"Managed file<br/>conflict?"}}:::gate
  D -->|Yes| H("<b>Exit 1</b><br/>No writes"):::stop
  D -->|No| K(["Ready"]):::core
  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
  classDef gate fill:#513619,stroke:#ffbe52,color:#f8fafc,stroke-width:1.5px
  classDef stop fill:#522137,stroke:#fd8095,color:#f8fafc,stroke-width:1.5px
```

```mermaid
flowchart TB
  accTitle: 2. Preview or apply
  accDescr: A dry run previews the plan. An apply writes the managed files before the manifest. Both paths report outstanding work for the team.
  R(["Ready"]):::core --> DRY{{"--dry-run?"}}:::gate
  DRY -->|Yes| PLAN("<b>Preview</b><br/>No writes"):::entry
  DRY -->|No| WRITE("<b>Apply</b><br/>Managed files"):::action
  WRITE --> M(".faber.json"):::action
  M --> C(["Residual checklist"]):::core
  PLAN --> C
  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px
  classDef action fill:#302d60,stroke:#a6a1ff,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
  classDef gate fill:#513619,stroke:#ffbe52,color:#f8fafc,stroke-width:1.5px
```

</div>

**What changes with `--force`?** It allows reinitialization and replacement of conflicting managed files. It cannot override an unsafe path or permit a downgrade. Team-owned files remain outside the write set. A file conflict also returns a residual checklist, even though adoption stops.

### Adoption Safety Guarantees

- **Requires `go.mod` at root:** prevents polluting non-Go directories.
- **Prevents accidental re-initialization:** if `.faber.json` already exists and `--force` is not set, exits `1` suggesting `faber update`. If `.faber.json` is a symlink or directory, always fails (even with `--force`).
- **All-or-nothing on conflict:** if any of the 13 managed files already exists with non-canonical content and `--force` is not set, aborts in preflight without writing any file or `.faber.json` (exit code `1`), returning the complete conflict report. The report still lists the planned `created`/`updated` actions; the `aborted: no files written` header and the `Planned (not applied):` tally line in human output, and `manifest_written: false` in JSON, confirm that nothing was written.
- **Per-file atomic writes:** without a conflict, `init` writes each managed file atomically, then `.faber.json`. The apply is not transactional across files: an I/O error midway leaves the files already written and no `.faber.json`.
- **Proactive brownfield warnings:**
  - preserves non-canonical skills in `.agents/skills/` (for example, `custom-analysis` or `custom-plan`), lists them in `legacy_skills`, and warns that `faber` never manages them, asking you to remove only those that duplicate an `sdlc-*` skill ([SDLC Skills Catalog: Coexisting with Legacy Skills](/reference/skills.md#coexisting-with-legacy-skills));
  - detects allowlist `.gitignore` files (`*` or `/*`) that would hide `!/.faber.json`, `!/AGENTS.md`, `!/.agents`, or `!/specs`, and suggests the exact `!` allowlist lines;
  - warns when `docs/_sidebar.md` does not exist yet, noting that `TestDocsSidebar` will require it for `go test ./...` to pass;
  - detects duplicate `func TestDocsSidebar(` declarations in other `internal/contract/*_test.go` files and warns to remove the legacy definition so the managed `internal/contract/docs_test.go` compiles;
  - emits a non-blocking warning when legacy root dotdirs `.refs/`, `.tmp/`, or `.notes/` exist on disk, suggesting migration to `.work/{refs,tmp,notes}/` without moving or editing user files.
- **Residual checklist:** on `--dry-run` and on a conflict abort, `init` audits the planned manifest with the capability rules and every base invariant except the 5 that installing the managed files satisfies: `sdlc-skills`, `specs-contract`, `docs-contract-test`, `nonempty-test-script`, and `faber-manifest`. After a successful apply, it runs the full `faber check`. Each failing rule appears under `Manual checklist` (JSON `checklist`) with its `hint`.

### Metadata, Locale, and Capability Precedence

- **`--author`:** `--author` > `$FABER_AUTHOR` > existing `.faber.json` author (on re-init with `--force`) > `Maintainer`.
- **`--docs-lang`:** `--docs-lang` > `$FABER_DOCS_LANG` > `--lang` > `$FABER_LANG` > existing `.faber.json` (on re-init with `--force`) > `"en"`.
- **`--specs-lang`:** `--specs-lang` > `$FABER_SPECS_LANG` > `--lang` > `$FABER_LANG` > existing `.faber.json` (on re-init with `--force`) > `"en"`.
- **First adoption.** Capabilities are inferred from the repository layout, then overridden by explicit flags: `--<cap>` adds a capability, `--<cap>=false` removes an unwanted inference, and an omitted flag keeps the inference (`<cap>` is `cli`, `api`, `web`, `daemon`, or `omarchy`). `--storage <engine>` replaces every inferred storage entry with that one engine, and `--storage=none` removes them all. `--storage` without a value selects `sqlite`, including in `faber init --storage .`. Inferred `storage:*`, `web`, and `omarchy` capabilities enable the matching `faber check` rules, so review `project.capabilities` in `--dry-run --json` output before applying.

| Capability | Inferred when |
|---|---|
| `cli` | `internal/cli/` exists |
| `api` | `internal/api/` exists |
| `storage:<engine>` | `internal/storage/<engine>/` exists for `sqlite`, `postgres`, `mysql`, or `mariadb` (each matching directory adds one entry); otherwise one entry from the direct `go.mod` requires, checked in the order `modernc.org/sqlite`, `github.com/jackc/pgx/v5`, `github.com/go-sql-driver/mysql` (mapped to `mysql`, never `mariadb`) |
| `web` | `internal/ui/` and either `web/` or `frontend/` exist |
| `daemon` | `internal/daemon/` exists |
| `omarchy` | `internal/omarchy/plugin/` or `packaging/omarchy/` exists |

- **Name and module:** `project.name` is always the target directory's base name. `project.module` comes from the `module` line of `go.mod` unless you pass `--module`.
- **Implications.** On first adoption, `web` adds `api` and `omarchy` adds `cli` unless explicitly disabled. The `inferred` signal records only the layout evidence from the table.
- **Reinitialization.** `init --force` starts with the recorded capabilities, including explicit omissions. Passing `--web` or `--omarchy` again reapplies the corresponding implication unless disabled. Pass `--module` again if it differs from `go.mod`. Preview with `faber init . --force --dry-run --json`. The operation rebuilds the inventory and replaces local managed edits. Use `update` for routine upgrades.

The field rules and token spellings for `.faber.json` are in [Manifest (.faber.json): Fields](/reference/manifest.md#fields).

### faber init Flags

| Flag | Default | Description |
|---|---|---|
| `--dry-run` | `false` | Simulate adoption, warnings, and residual checklist without touching disk (exits `1` if a conflict is found) |
| `--force` | `false` | Overwrite diverging managed files and/or re-initialize `.faber.json` (re-reads `module`, preserves capability declarations unless overridden) |
| `--json` | `false` | Emit the adoption report as JSON |
| `--module` | inferred from `go.mod` | Override the Go module path in the manifest |
| `--author` | see [Metadata, Locale, and Capability Precedence](/reference/cli.md#metadata-locale-and-capability-precedence) | Set author/maintainer in the manifest |
| `--lang` | see [Metadata, Locale, and Capability Precedence](/reference/cli.md#metadata-locale-and-capability-precedence) | Default BCP-47 language for both `docs/` and `specs/` |
| `--docs-lang` | see [Metadata, Locale, and Capability Precedence](/reference/cli.md#metadata-locale-and-capability-precedence) | BCP-47 language persisted in `project.docs_lang` |
| `--specs-lang` | see [Metadata, Locale, and Capability Precedence](/reference/cli.md#metadata-locale-and-capability-precedence) | BCP-47 language persisted in `project.specs_lang` |
| `--cli` | inferred | Add (`--cli`) or remove (`--cli=false`) the `cli` capability |
| `--api` | inferred | Add (`--api`) or remove (`--api=false`) the `api` capability |
| `--storage` | inferred | Override storage: `sqlite`, `postgres`, `mysql`, `mariadb`, or `none`. A bare `--storage` selects `sqlite` only when last, followed by a flag, or followed by a path (`.`, `..`, or containing `/`); otherwise write `--storage=sqlite` |
| `--web` | inferred | Add or remove the `web` capability (adds `api` unless `--api=false`) |
| `--daemon` | inferred | Add or remove the `daemon` capability |
| `--omarchy` | inferred | Add or remove the `omarchy` capability (adds `cli` unless `--cli=false`) |

### Sample JSON Output

A successful `faber init . --json`, run with `FABER_AUTHOR="Your Team"` in a repository named `my-service` that already has CLI, API, and SQLite code and one custom skill, `custom-helper`. The output is trimmed to 2 of the 13 `changes` entries:

```json
{
  "path": "/abs/path/to/my-service",
  "dry_run": false,
  "force": false,
  "reinitialized": false,
  "target_version": "<version>",
  "project": {
    "name": "my-service",
    "module": "github.com/your-org/my-service",
    "author": "Your Team",
    "docs_lang": "en",
    "specs_lang": "en",
    "capabilities": [
      "cli",
      "api",
      "storage:sqlite"
    ]
  },
  "manifest_written": true,
  "created": 13,
  "updated": 0,
  "unchanged": 0,
  "conflicts": 0,
  "changes": [
    {
      "path": ".agents/skills/sdlc-challenge/SKILL.md",
      "action": "created",
      "reason": "new managed harness file"
    },
    {
      "path": ".agents/skills/sdlc-docs/SKILL.md",
      "action": "created",
      "reason": "new managed harness file"
    }
  ],
  "legacy_skills": [
    "custom-helper"
  ],
  "warnings": [
    "Non-canonical skill(s) preserved in .agents/skills/: custom-helper (faber never manages them; remove only those that duplicate an sdlc-* skill)"
  ],
  "checklist": [
    {
      "id": "ci-workflow",
      "name": "GitHub Actions CI with hardened checkout",
      "category": "ci",
      "passed": false,
      "message": ".github/workflows/ci.yml is missing required directive(s): persist-credentials: false",
      "hint": "Run `make ci-fast` with `persist-credentials: false`, or delegate to a 40-char SHA-pinned reusable workflow with `permissions: contents: read` in .github/workflows/ci.yml"
    }
  ],
  "assessment": {
    "capabilities": [
      {"name": "api", "declared": true, "inferred": true, "rules": []},
      {"name": "cli", "declared": true, "inferred": true, "rules": []},
      {"name": "storage:sqlite", "declared": true, "inferred": true, "rules": ["cap-sqlite-depguard"]}
    ],
    "retired_files": [],
    "advice": []
  },
  "audit_passed": false,
  "next_actions": [
    "Resolve the 1 manual checklist item(s) above, then run `faber check` to confirm that every audit rule passes"
  ]
}
```

## faber check

Usage: `faber check [path]`

Audits a repository against the [base invariants](/reference/audit-and-makefile.md#base-invariants) plus the capability rules that `project.capabilities` in `.faber.json` enables; capability rules run only when `.faber.json` parses. All reads go through `os.Root` and reject symlinks. `internal/audit` contains no write calls, and the `audit-no-mutators` `depguard` rule blocks it from importing the writer packages `internal/scaffold` and `internal/updater`. Exits `0` when every rule passes, `1` when any rule fails or the path cannot be audited, and `64` on invalid arguments.

The rule catalog, with what each rule matches, is in [Audit Rules and Makefile](/reference/audit-and-makefile.md). `faber check` compares managed files with the templates embedded in the binary that runs it, so run the same release that last updated the harness ([Evolving Generated Apps: Keeping the Harness Updated](/guide/evolving-apps.md#keeping-the-harness-updated)).

### faber check Flags

| Flag | Default | Description |
|---|---|---|
| `--json` | `false` | Emit the audit report as JSON; each failed finding carries a `hint` |

`faber check` has no flag to skip or waive a rule.

## faber update

Usage: `faber update [path]` (alias: `sync`)

Upgrades the 13 managed harness files of a repository that already has `.faber.json` to the templates embedded in the running `faber` binary, using a two-phase 3-way SHA-256 check and atomic writes through `internal/safefs` ([ADR 0002](/adr/0002-managed-manifest-and-updates.md)). It downloads nothing: install the target `faber` release first, then follow [Evolving Generated Apps: Keeping the Harness Updated](/guide/evolving-apps.md#keeping-the-harness-updated).

If `.faber.json` does not exist, exits `1` and directs you to run `faber init` first.

### 3-Way SHA-256 Decision Tree

**3-way** means each managed file is classified by comparing three versions: the file on disk, its SHA-256 baseline in `.faber.json`, and the canonical content embedded in the installed `faber` binary. Files are replaced whole, never merged.

After validating the manifest, Faber evaluates each managed path. Only a file whose contents **differ from the installed release** needs the second comparison.

<div class="mermaid-pair">

```mermaid
flowchart TB
  accTitle: 1. Compare to release
  accDescr: A missing file is created. A file already matching the release stays unchanged unless it needs executable permissions. Different content goes to the baseline check.
  P(["Managed path"]):::entry --> E{{"File exists?"}}:::gate
  E -->|No| C("created"):::core
  E -->|Yes| T{{"Matches<br/>release?"}}:::gate
  T -->|Yes| K("unchanged*"):::core
  T -->|No| B("Check baseline"):::action
  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px
  classDef action fill:#302d60,stroke:#a6a1ff,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
  classDef gate fill:#513619,stroke:#ffbe52,color:#f8fafc,stroke-width:1.5px
```

```mermaid
flowchart TB
  accTitle: 2. Compare to baseline
  accDescr: An untouched file can be updated. If the baseline is missing or differs, only force permits replacement. Otherwise the entire batch stops.
  B("Check baseline"):::action --> U{{"Matches<br/>saved hash?"}}:::gate
  U -->|Yes| A("<b>updated</b><br/>Upgrade"):::core
  U -->|No| F{{"--force?"}}:::gate
  F -->|Yes| O("<b>updated</b><br/>Overwrite"):::action
  F -->|No| X("<b>conflict</b><br/>Stop batch"):::stop
  classDef action fill:#302d60,stroke:#a6a1ff,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
  classDef gate fill:#513619,stroke:#ffbe52,color:#f8fafc,stroke-width:1.5px
  classDef stop fill:#522137,stroke:#fd8095,color:#f8fafc,stroke-width:1.5px
```

</div>

\* If a managed executable has the right bytes but lacks execute permission, the action is `updated` to restore that permission. A missing baseline counts as a failed hash match.

Every action remains a proposal until the full set passes preflight. A single unresolved conflict blocks all writes.

### Two-Phase Execution

- **Phase 1 (preflight):** validates symlinks and classifies all 13 managed files before touching disk.
- **Conflict.** If any path conflicts, exit `1` with every file and the manifest untouched. Counts and actions describe the blocked plan.
- **Phase 2 (apply).** Write each managed file atomically, then write the manifest if its content changed. An I/O interruption can leave a partially written batch.
- **Version.** Use the [version matrix](/guide/upgrades.md#choose-the-binary). The new release is recorded only when the full set converges. Invalid manifests, incompatible schemas and downgrades stop before any write, including with `--force`.
- **Preview (`--dry-run`):** runs Phase 1 completely (reporting every planned change, conflict, and `next_action`) and skips Phase 2 without writing any file or `.faber.json`.

A local edit to a managed file is never overwritten without `--force`: `faber update` reports it as a `conflict` and exits `1`, and `faber check` fails `faber-manifest` until the file is reverted or replaced with `faber update --force` ([Manifest (.faber.json): Editing Rules](/reference/manifest.md#editing-rules)).

### faber update Flags

| Flag | Default | Description |
|---|---|---|
| `--dry-run` | `false` | Preview upgrades and conflicts without writing files or `.faber.json` (exits `1` if a conflict is found) |
| `--force` | `false` | Overwrite locally edited or untracked managed files with canonical content |
| `--json` | `false` | Emit the update report as JSON |

## Utility Commands

- **`faber doctor`:** checks that the required tools (`go`, `git`, `make`, `golangci-lint`) are on `PATH` and answer a version probe, and reports each detected version. `golangci-lint` must be v2 and built with a Go `major.minor` (`built_with`) at least as new as the `go` directive of the nearest `go.mod` in the current directory or above it; outside a Go module the comparison is skipped. The optional tools (`mise`, `govulncheck`, `node`, `npm`) only produce warnings when they are missing or fail their version probe. In `--json`, a check's `installed` means found on `PATH` and its `healthy` is `true` only when the tool is usable; `missing_required` lists the required tools not found on `PATH`. Exits `0` if all required tools are present and healthy, `1` otherwise. Supports `--json`.
- **`faber completion [bash|zsh|fish]`:** prints a shell completion script to `stdout`. `install.sh` installs it for the shell in `$SHELL` unless you pass `--no-completion` (see [Quickstart](/getting-started/quickstart.md)).
- **`faber version`:** prints binary version and commit; with `--json`, returns `version`, `commit`, `go_version`, and supported `.faber.json` `schema_version`.

---

Next: [Manifest (.faber.json)](/reference/manifest.md)
