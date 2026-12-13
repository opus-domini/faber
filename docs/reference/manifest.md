# Manifest and ownership

`.faber.json` records what `faber init` installed. Faber uses it to tell an untouched file from one your team edited.

```json
{
  "schema_version": 3,
  "faber_version": "0.0.1",
  "project": {
    "docs_lang": "en",
    "specs_lang": "en"
  },
  "managed_files": {
    ".agents/skills/faber-specify/SKILL.md": "sha256:9c1e…",
    "specs/README.md": "sha256:4f0a…"
  }
}
```

| Field | Meaning |
|---|---|
| `schema_version` | `3`. A binary that does not support the schema refuses to write. |
| `faber_version` | The Faber version that last wrote the managed files. |
| `project.docs_lang` | Language of living documentation. |
| `project.specs_lang` | Language of initiative records. |
| `managed_files` | Each managed path with the `sha256:` digest of the installed content. |

Commit `.faber.json`. Never edit `managed_files` by hand: `faber init` and `faber update` write it.

## Who owns what

```mermaid
flowchart LR
  F["Faber<br/>11 managed files<br/>.faber.json"]:::agent
  T["Your team<br/>code, tests, AGENTS.md<br/>docs/, records in specs/<br/>team skills"]:::human
  L["Each developer<br/>.work/ (never committed)"]:::local

  classDef agent fill:#123650,stroke:#58bff2,color:#f8fafc
  classDef human fill:#10433f,stroke:#3dd9ae,color:#f8fafc
  classDef local fill:#302d60,stroke:#a6a1ff,color:#f8fafc
```

Faber writes only its managed files, the manifest and, at adoption, one `.gitignore` line that protects `.work/`. Everything else is yours, and no update touches it.

## How an update decides

For each managed file, `faber update` compares three versions: the digest in the manifest, the file on disk and the file shipped in the binary.

| File on disk | Result |
|---|---|
| Matches the manifest | Replaced by the new version. |
| Missing | Restored. |
| Already equals the new version | Left as it is. |
| Differs from both | **Conflict.** The update stops before writing anything. |

Preview with `faber update --dry-run`. [Resolve a conflict](../guides/upgrades.md#resolve-a-conflict) shows the two ways out.

## Managed files

Eight skills, two preview resources and the guide to initiative records.

| Path | Role |
|---|---|
| `.agents/skills/faber-challenge/SKILL.md` | Optional skill: bounded adversarial review of decisions that are expensive to reverse |
| `.agents/skills/faber-docs/SKILL.md` | Core skill: sync `docs/` and ADRs with the code |
| `.agents/skills/faber-implement/SKILL.md` | Core skill: execute `plan.md` milestone by milestone |
| `.agents/skills/faber-plan/SKILL.md` | Core skill: write `plan.md` |
| `.agents/skills/faber-preview/SKILL.md` | Optional skill: build a disposable offline HTML preview |
| `.agents/skills/faber-preview/assets/preview-shell.html` | HTML template that `faber-preview` fills in |
| `.agents/skills/faber-preview/scripts/check-preview.sh` | Executable (`+x`): guard for a preview's location, marker, and offline-only content |
| `.agents/skills/faber-research/SKILL.md` | Core skill: write `research.md` from external references |
| `.agents/skills/faber-review/SKILL.md` | Core skill: audit the diff into `review.md` |
| `.agents/skills/faber-specify/SKILL.md` | Core skill: write `spec.md` |
| `specs/README.md` | Where initiative records live and the rules they follow |

Next: [Repository checks](checks.md)
