# Manifest (`.faber.json`)

`.faber.json` is the versioned manifest that `faber new` and `faber init` create, `faber update` rewrites, and `faber check` only reads ([ADR 0002](/adr/0002-managed-manifest-and-updates.md)). This page is the reference for its fields, the 13 managed harness files it tracks, and the rules for editing both. How `faber update` decides what to do with each file is covered in [CLI Commands: faber update](/reference/cli.md#faber-update).

## Example

With no `FABER_*` environment variables set, this command writes the manifest below to `flag-service/.faber.json`:

```bash
faber new flag-service --cli --api --storage
```

Trimmed to 2 of the 13 managed files:

```json
{
  "schema_version": 1,
  "faber_version": "<version>",
  "project": {
    "name": "flag-service",
    "module": "example.com/flag-service",
    "author": "Maintainer",
    "docs_lang": "en",
    "specs_lang": "en",
    "capabilities": [
      "cli",
      "api",
      "storage:sqlite"
    ]
  },
  "managed_files": {
    ".agents/skills/sdlc-challenge/SKILL.md": "sha256:<64 hex>",
    "specs/README.md": "sha256:<64 hex>"
  }
}
```

`<version>` is the version of the `faber` binary that wrote the file, and each `sha256:<64 hex>` value is the baseline hash of one managed file.

## Fields

The file has four top-level keys, which `faber` checks against these rules each time it loads the file. Before adoption, `faber init --dry-run --json` prints the planned `project` object without writing anything.

| Field | Rules |
|---|---|
| `schema_version` | Required integer, at least `1`. A value above the schema the installed binary supports (`1` today, printed by `faber version --json`) fails with "upgrade faber first". |
| `faber_version` | Required. Use `dev` or a Go semantic version with optional leading `v`. Short forms such as `1.2` follow Go precedence. Prereleases sort below the corresponding final release and build metadata does not affect ordering. [Version rules](/guide/upgrades.md#choose-the-binary) apply before any forced replacement. |
| `project.name` | Required. `faber new` writes its `<name>` argument (the project name). `faber init` always writes the target directory's base name, and no flag overrides it. |
| `project.module` | Required and non-empty. `--module` sets it on both commands. Otherwise `faber new` defaults it to `$FABER_MODULE_PREFIX/<name>` (`example.com/<name>` when the variable is unset), and `faber init` reads the `module` line of `go.mod`. `faber new` checks the value as a Go module path whatever its source; `faber init` checks only a `--module` value. A value read from `go.mod` or edited by hand only has to be non-empty. |
| `project.author` | Free text: `Maintainer` unless `--author` or `$FABER_AUTHOR` sets it. |
| `project.docs_lang`, `project.specs_lang` | BCP-47 language tags (such as `en` or `pt-BR`) for `docs/` and `specs/`, chosen as described in [CLI Commands: Locale Precedence](/reference/cli.md#locale-precedence). On read, an invalid tag fails, a missing tag counts as `en`, and case is normalized (`pt-br` reads as `pt-BR`). The `sdlc-*` skills are instructed to write in these languages ([ADR 0006](/adr/0006-english-core-and-project-locales.md)). |
| `project.capabilities` | Ordered list of capability tokens, described in [Capability Tokens](/reference/manifest.md#capability-tokens). `faber check` reads it to select capability rules. |
| `managed_files` | Map from each managed file's path to its baseline hash: the `sha256:` digest of the content `faber` last wrote. Paths are clean, relative, and `/`-separated (no leading `/`, no `..` segment, no `\`). Digests match `sha256:<64 lowercase hex>`. |

### Capability Tokens

Each token records one capability, selected with its flag on `faber new` or `faber init`, or inferred by `faber init` from the repository layout and `go.mod` ([CLI Commands: faber init](/reference/cli.md#faber-init)). `faber` writes the tokens in this order:

| Token | Flag |
|---|---|
| `cli` | `--cli` |
| `api` | `--api` |
| `storage:<engine>` | `--storage <engine>`, where `<engine>` is `sqlite`, `postgres`, `mysql`, or `mariadb` (a bare `--storage` means `sqlite`) |
| `web` | `--web` |
| `daemon` | `--daemon` |
| `omarchy` | `--omarchy` |

- **Storage:** `faber new` writes at most one storage token; `faber init` can infer several.
- **Implications:** `faber new` always writes `api` with `web` and `cli` with `omarchy`. `faber init` adds them too, unless `--api=false` or `--cli=false` is passed.
- **Audit effect:** `storage:<engine>`, `web`, and `omarchy` turn on [capability rules](/reference/audit-and-makefile.md#capability-specific-rules) in `faber check`. `cli`, `api`, and `daemon` turn on none.
- **Validation.** Unknown and duplicate tokens make the manifest invalid. For example, correct `storage:sqllite` to `storage:sqlite` before retrying. A missing list is treated as empty.

### Parsing and Output

The reader checks the schema header first, so unknown fields in a future schema still yield upgrade guidance. Within a supported schema, an unknown key, content after the closing brace, or a value that breaks the rules in the Fields table fails the load. The one tolerated extra is a legacy `project.go_version` key, which is accepted on read and dropped the next time `faber` writes the file; the Go version lives in `go.mod` and `mise.toml`. When the file fails to load, `faber check` fails `faber-manifest` and skips the capability rules. `faber update` writes nothing and exits `1`, or `64` when the invalid value is a language tag.

`faber` writes the file with 2-space indentation, a trailing newline, keys in the order shown in the example, `managed_files` sorted by path, and no timestamps. `faber update` rewrites it only when its content changes, so a run that changes nothing leaves it byte-identical.

## Managed Files

`faber new` and `faber init` install these 13 files, and `faber update` upgrades them. Apart from `.faber.json`, `init` and `update` write no other file, so everything else in the repository belongs to the team. The [SDLC Skills Catalog](/reference/skills.md#complete-catalog) describes what each skill does.

| Path | Role |
|---|---|
| `.agents/skills/sdlc-challenge/SKILL.md` | Optional skill: bounded adversarial review of decisions that are expensive to reverse |
| `.agents/skills/sdlc-docs/SKILL.md` | Core skill: sync `docs/` and ADRs with the code |
| `.agents/skills/sdlc-implement/SKILL.md` | Core skill: execute `plan.md` milestone by milestone |
| `.agents/skills/sdlc-plan/SKILL.md` | Core skill: write `plan.md` |
| `.agents/skills/sdlc-preview/SKILL.md` | Optional skill: build a disposable offline HTML preview |
| `.agents/skills/sdlc-preview/assets/preview-shell.html` | HTML template that `sdlc-preview` fills in |
| `.agents/skills/sdlc-preview/scripts/check-preview.sh` | Executable (`+x`): guard for a preview's location, marker, and offline-only content |
| `.agents/skills/sdlc-research/SKILL.md` | Core skill: write `research.md` from external references |
| `.agents/skills/sdlc-review/SKILL.md` | Core skill: audit the diff into `review.md` |
| `.agents/skills/sdlc-specify/SKILL.md` | Core skill: write `spec.md` |
| `internal/contract/docs_test.go` | `TestDocsSidebar`, the docs sidebar contract test |
| `scripts/go-test-nonempty.sh` | Executable (`+x`): runs `go test` and requires a matching top-level test to pass |
| `specs/README.md` | Layout and rules for `specs/` |

`faber check` compares every file in this table with its baseline hash under `faber-manifest`, and also requires `+x` on the two executable files. In the `faber` repository, `TestDocsReferences` fails when this table and `templates.CanonicalHarnessFiles()` disagree on a path or on which files are executable.

The set comes from the templates embedded in the installed `faber` binary, so a release can grow it: v0.1.0 shipped 9. When a newer binary adds files, `faber update` creates them and records their baselines; until then, that binary's `faber check` fails `faber-manifest` (see [Evolving Generated Apps: Keeping the Harness Updated](/guide/evolving-apps.md#keeping-the-harness-updated)). If a release stops managing a file, `faber update` keeps its entry in `managed_files` and lists the path in `assessment.retired_files` without comparing it with disk; `faber init --force` drops it when it rebuilds the manifest.

## Editing Rules

A local edit to a managed file is never overwritten without `--force`: `faber update` reports it as a `conflict` and exits `1`, and `faber check` fails `faber-manifest` until the file is reverted or replaced with `faber update --force`. Put team-specific guidance in `AGENTS.md` or in a skill outside the `sdlc-*` set.

> **Heads-up:** This protection depends on the baseline hash. If a `managed_files` hash is rewritten to match an edited file, `faber check` passes and reports an available update, and the next `faber update` treats the file as untouched and overwrites the edit.

Edit only the `project` metadata by hand:

- **`project.capabilities`:** use the exact tokens from [Capability Tokens](/reference/manifest.md#capability-tokens), then run `faber check` and confirm that each expected `cap-*` rule ID appears.
- **`project.docs_lang`, `project.specs_lang`:** use BCP-47 tags, and keep the `Language & Conventions` section of `AGENTS.md` in step, because the `sdlc-*` skills are instructed to read both files.
- **`project.author`, `project.name`, `project.module`:** informational; `faber` only requires `name` and `module` to be non-empty.

Do not hand-edit `managed_files`, `faber_version`, or `schema_version`; `faber` writes all three.

`faber init --force` retains declared capabilities, including exclusions such as `--api=false` for `web`. Explicit capability flags override the stored values. Name and module are derived again, and author and locales follow [the documented precedence](/reference/cli.md#metadata-locale-and-capability-precedence). Reinitialization rebuilds the managed inventory, so preview it separately.

Commit `.faber.json` with the managed files, so every clone and every `faber check` run compares against the same baselines.

---

Next: [Audit Rules and Makefile](/reference/audit-and-makefile.md)
