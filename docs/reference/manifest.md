# Manifest and ownership

`.faber.json` records what Faber installed: the harness that `faber init` writes and, when a team asks for it, the portal files that `faber docs init` adds. Faber uses the record to tell an untouched file from one your team edited.

```json
{
  "schema_version": 4,
  "faber_version": "X.Y.Z",
  "project": {
    "docs_lang": "en",
    "specs_lang": "en"
  },
  "managed_files": {
    ".agents/skills/faber-requirements/SKILL.md": "sha256:9c1e…",
    "specs/README.md": "sha256:4f0a…"
  }
}
```

| Field | Meaning |
|---|---|
| `schema_version` | `4`. This release also reads `3`, which the releases before the portal wrote, and writes `4` on the next update. A binary that does not support the schema refuses to write. |
| `faber_version` | The Faber version that last wrote the managed files. |
| `project.docs_lang` | Language of living documentation. |
| `project.specs_lang` | Language of the records in `specs/`. |
| `managed_files` | Each managed path with the `sha256:` digest of the installed content. |

Commit `.faber.json`, and leave the editing to the commands. `faber init` and `faber update` write `managed_files`. `faber docs init` adds the portal files there and [`faber docs eject`](cli.md#faber-docs) drops them. [`faber config set`](cli.md#faber-config) changes the two languages and nothing else.

## Who owns what

```mermaid
flowchart TB
  accTitle: Who writes what
  accDescr: Faber writes its managed files, the manifest and one ignore rule. The managed files are the skills, the records guide and, when the manifest records a portal, the theme and scripts of the site. The team writes everything else that is committed, the HTML file of the site included. Each developer keeps a local workspace that is never committed.
  subgraph DEV["Each developer keeps"]
    direction TB
    L1("<b>.work/</b><br/>Never committed"):::open
  end
  subgraph TEAM["Your team writes"]
    direction TB
    T1("<b>Code, tests and CI</b><br/>Any language, any tools"):::core
    T2("<b>AGENTS.md</b><br/>And your own team skills"):::core
    T3("<b>specs/</b><br/>The records of each change"):::core
    T4("<b>docs/</b><br/>Guides and decisions"):::core
    T5("<b>docs/index.html</b><br/>The HTML file of your site"):::core
    T1 ~~~ T2 ~~~ T3 ~~~ T4 ~~~ T5
  end
  subgraph FABER["Faber writes"]
    direction TB
    F1("<b>.agents/skills/faber-*/</b><br/>Eight skills, two preview resources"):::entry
    F2("<b>specs/README.md</b><br/>The records guide"):::entry
    F3("<b>.faber.json</b><br/>Version, languages, digests"):::entry
    F4("<b>.gitignore</b><br/>One rule, at adoption"):::entry
    F5("<b>docs/assets/faber/</b><br/>Portal theme and scripts, if recorded"):::entry
    F1 ~~~ F2 ~~~ F3 ~~~ F4 ~~~ F5
  end
  class FABER,TEAM,DEV group
  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
  classDef open fill:#1a2436,stroke:#9baec7,color:#f8fafc,stroke-width:1.5px,stroke-dasharray:5 4
  classDef group fill:none,stroke:#64748b,stroke-width:1px,stroke-dasharray:4 4
```

Adoption installs the managed files, writes the manifest and protects `.work/` with a root ignore rule. `faber work prepare` can restore that rule in a later checkout. Your team owns the dated records and the portal's starter files, including the ones Faber creates on request. An update leaves them intact.

The manifest itself cannot widen that boundary. `managed_files` accepts a file of a `faber-*` skill, `specs/README.md` or a file directly inside `docs/assets/faber/`, and nothing else. Faber refuses a manifest that lists any other path, so an edit to `.faber.json` cannot point an update at your code or at a page of your site.

Under `docs/` the [portal has two owners](../project/documentation.md#know-which-part-is-yours). Your team owns `docs/index.html`, the sidebar and every Markdown page. Faber manages the files directly inside `docs/assets/faber/` once `faber docs init` records them. A site the manifest does not record is yours as a whole.

The [spec interface](../guides/spec-ui.md) comes with the binary. Its scripts, styles and Mermaid renderer have no entries in `managed_files`. [Installing a release](../getting-started/installation.md) updates the interface. Running `faber update` updates the harness and any recorded portal assets in the project.

## How an update decides

For each managed file, `faber update` compares three versions: the digest in the manifest, the file on disk and the file shipped in the binary.

| File on disk | Result |
|---|---|
| Matches the manifest | Replaced by the new version. |
| Missing | Restored. |
| Already equals the new version | Left as it is. |
| Differs from both | **Conflict.** The update stops before writing anything. |

A file that the manifest records and the binary no longer ships is retired. The update [removes it](../guides/upgrades.md#when-a-release-retires-a-file) under the same rule: untouched, it goes, and a local edit is a conflict.

Preview with `faber update --dry-run`. [Resolve a conflict](../guides/upgrades.md#resolve-a-conflict) shows the two ways out.

## Managed files

Every adopted repository has the first eleven: eight skills, two preview resources and the guide to the records in `specs/`. The eight under `docs/assets/faber/` are managed only where `faber docs init` recorded the portal.

| Path | Role |
|---|---|
| `.agents/skills/faber-challenge/SKILL.md` | Optional skill: bounded adversarial review of decisions that are expensive to reverse |
| `.agents/skills/faber-docs/SKILL.md` | Core skill: sync `docs/` and ADRs with the code |
| `.agents/skills/faber-execution/SKILL.md` | Execute the approved plan and record verification in `execution.md` |
| `.agents/skills/faber-plan/SKILL.md` | Core skill: write `plan.md` |
| `.agents/skills/faber-preview/SKILL.md` | Read a spec in the interface of `faber ui` or compare hypothetical designs |
| `.agents/skills/faber-preview/assets/preview-shell.html` | HTML shell for custom mockups |
| `.agents/skills/faber-preview/scripts/check-preview.sh` | Executable (`+x`): guard for a preview's location, marker, source record and offline-only content |
| `.agents/skills/faber-research/SKILL.md` | Core skill: write `research.md` from external references |
| `.agents/skills/faber-review/SKILL.md` | Core skill: audit the diff into `review.md` |
| `.agents/skills/faber-requirements/SKILL.md` | Core skill: write `requirements.md` |
| `specs/README.md` | Where specs live and the rules their records follow |
| `docs/assets/faber/adr.js` | Portal script: the filter of the decision catalog, with status badges and paging between records |
| `docs/assets/faber/copy-code.js` | Portal script: the copy button of a code block |
| `docs/assets/faber/mermaid.js` | Portal script: Mermaid diagrams with zoom, and the Mermaid version |
| `docs/assets/faber/portal.js` | Portal loader: the Docsify and Prism versions with their integrity hashes, the request for the web fonts, the script order, the labels and the settings a page can override |
| `docs/assets/faber/search.js` | Portal script: search across every page |
| `docs/assets/faber/sidebar.js` | Portal script: directory indexes and the active entry of the sidebar |
| `docs/assets/faber/theme.css` | Portal theme: palette, fonts and layout, as variables a site can override |
| `docs/assets/faber/zoom-image.js` | Portal script: an image opens enlarged |

Next: [Repository checks](checks.md)
