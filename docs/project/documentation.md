# Living documentation

A reader who arrives after a release needs to know what works today. That belongs in the documentation. How the team got there belongs in the [spec](specs.md).

## Decide what to keep

Take the reservation change from the tutorial. Three kinds of knowledge come out of it, and each has one home.

| After the change | Where it belongs |
|---|---|
| Customers must finish checkout before noon, even when cleanup runs late. | The user guide. It describes today's behavior. |
| Why every caller enforces the deadline on read. | An ADR, when the choice constrains future designs. |
| Which revision failed at noon and how it was repaired. | The plan and the review of the spec. |

```mermaid
flowchart LR
  accTitle: One change, three homes
  accDescr: A finished change leaves three kinds of knowledge. Today's behavior goes to the guides in docs. A choice that constrains future designs goes to an ADR. The story of how the team got there stays in the spec.
  C("<b>A finished change</b><br/>Reservations expire at noon"):::entry
  C --> D("<b>Guide in docs/</b><br/>What works today"):::core
  C --> A("<b>ADR</b><br/>A choice that constrains the future"):::action
  C --> I("<b>Spec in specs/</b><br/>How the team got there"):::data
  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px
  classDef action fill:#302d60,stroke:#a6a1ff,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
  classDef data fill:#243448,stroke:#9baec7,color:#f8fafc,stroke-width:1.5px
```

Documentation never links into `specs/`. A record keeps the decisions and the results of its day, and the documentation has to stay true. The `faber-docs` skill reads the code as the source of truth and updates the pages a change affects.

## Use your own site, or add the portal

Faber works beside any documentation system. Keep yours and use your own preview and link checks.

If the project has no site yet, Faber can add one: a [Docsify](https://docsify.js.org/) portal with search, Mermaid diagrams, code copying and a decision catalog. This site is that portal.

Use `faber docs serve` to read the guides and decisions in `docs/`. To follow a change in `specs/`, run [`faber ui`](../guides/spec-ui.md) instead. The local UI works even if your team never sets up the portal.

```console
$ faber docs init
Faber docs init · /home/you/service
Created 14 documentation files. Navigation verified.
Recorded 8 portal files in .faber.json.
Hint: Set the title, the logo and the repository link in docs/index.html, then run `faber docs serve`
$ faber docs serve
```

Open `http://127.0.0.1:3000`. To see the file list first, run `faber docs init --dry-run`.

- **Nothing is overwritten.** Existing Markdown stays as it is, and `docs init` lists the pages the new sidebar does not link yet. A `docs/index.html` of your own stops the setup before any write.
- **No build step.** The portal is static files, so any static host can publish `docs/`.
- **It loads from the network.** Pages fetch Docsify, Prism and Mermaid from jsDelivr and two fonts from Google Fonts. [One setting](#know-which-part-is-yours) turns the fonts off. When Docsify cannot load, the site says so and points the reader at the Markdown files.

## Know which part is yours

The portal is divided by path, so a fix to the theme reaches your site without touching `docs/index.html`, the one HTML file of the site.

| Part | Files | Who writes them |
|---|---|---|
| Yours | `docs/index.html`, `docs/_sidebar.md`, the home page, the decision catalog, every page and every asset you add | You. `faber docs init` creates one that is missing and never replaces one that exists. |
| Faber's | The eight files in `docs/assets/faber/`: the theme, the loader and the scripts | [`faber update`](../guides/upgrades.md), in the same run as the skills. `faber check` holds them to the shipped version. |

Leave the files in `docs/assets/faber/` as Faber wrote them. An edit there is a [conflict](../guides/upgrades.md#resolve-a-conflict) that stops the next update, and `faber check` fails until it is gone. Keep your own files out of that directory as well: the name is reserved, and a later release may ship a file of any name there. Everything a site needs to change has a place in your part.

| To change | Do this |
|---|---|
| The title, the description, the icon and the link preview | Edit the tags in the `<head>` of `docs/index.html`. They are static HTML, so a chat or a search engine reads them without running a script. |
| The name, the logo and the repository link | Set `name`, `logo` and `repo` in `window.$docsify`. |
| Colors, fonts and spacing | Link a style sheet of your own after `assets/faber/theme.css` and set the variables the theme declares, such as `--accent` and `--font-sans`. Every tint of the accent follows `--accent`, and `--accent-hover` is its lighter shade. The wash of a warning follows `--warn-accent`, and a caution takes `--danger-accent`. A diagram follows `--accent` too, and its other colors have [variables of their own](#color-the-diagrams). |
| Any other Docsify setting, or a label of the portal | Set it in `window.$docsify`. Your value wins over the shipped one. |
| A plugin of your own | Add its path to `portal.plugins`. |
| Syntax highlighting for another language | Add its Prism component to `portal.languages`. The portal ships fourteen common languages, and highlights a block fenced as `console` as a shell session: the prompt, the command and what it prints. |
| No request to Google Fonts | Set `portal.fonts` to `false`. The site then shows the next font of each list in the theme, a font of the reader's system. |

Both places are in `docs/index.html`:

```html
<!-- In the head: your style sheet comes after the theme. -->
<link rel="stylesheet" href="assets/faber/theme.css">
<link rel="stylesheet" href="assets/css/site.css">

<!-- In the body: your settings come before the loader. -->
<script>
  window.$docsify = {
    name: 'Order Service',
    logo: 'assets/images/logo.svg',
    repo: 'https://github.com/example/orders',
    portal: {
      plugins: ['assets/js/glossary.js'],
      languages: ['assets/js/prism-kotlin.min.js']
    }
  };
</script>
<script src="assets/faber/portal.js"></script>
```

An entry of `portal.plugins` or `portal.languages` is a path in your site, or an object with `src` and `integrity` for a file on a CDN. Take a Prism component from the Prism version that `docs/assets/faber/portal.js` names.

Faber pins Docsify, Prism and Mermaid in the managed files ([ADR 0010](../internals/adr/0010-latest-stable-versions.md)). The portal loads Docsify and Prism with integrity hashes and imports Mermaid from a versioned URL. When you run `faber update`, check your plugins against the new Docsify. For each Prism component you added, update its URL and hash to match the version in `docs/assets/faber/portal.js`.

### Write notices and diagrams

A quote whose first line is `[!NOTE]`, `[!TIP]`, `[!IMPORTANT]`, `[!WARNING]` or `[!CAUTION]` becomes a notice of that kind, as on GitHub, with the kind written above it in the language of the site. A line that starts with `!>` is an important notice, and one that starts with `?>` is a tip.

```markdown
> [!WARNING]
> The import replaces every row of the table.
```

A code block marked `mermaid` becomes a diagram the reader can pan, zoom and open in full screen. If Mermaid cannot load, the source stays visible. The [spec UI](../guides/spec-ui.md) bundles the same version for local use. It reads diagrams in spec records independently of this portal.

The portal uses Mermaid's built-in layered layout. GitHub can arrange the same graph differently. Start with short labels and check the result at laptop width. If a flowchart is too wide, try `flowchart TB` to put successive steps below one another. To give each step more room, put this frontmatter before the `flowchart` line inside the block.

```yaml
---
config:
  flowchart:
    rankSpacing: 96
---
```

Add `accTitle` and `accDescr` to name the diagram and explain the relationship a reader should take away from it.

### Color the diagrams

A diagram takes its colors from the theme. `--accent` gives the border of a node, and the fill and border of a sequence actor and the fill of the box that names a loop are mixed from it, so a site that sets its accent gets diagrams of the same color. Every other role has a variable of its own, which your style sheet sets like any other:

```css
:root {
  --accent: #f59e0b;
  --diagram-edge: #22c55e;
}
```

| Variable | What it colors | Shipped value |
|---|---|---|
| `--diagram-node-fill` | The fill of a node, under its text | `#1e293b` |
| `--diagram-text` | The text of a node, the title of a group, an edge label, an actor, a message, a note and the name of a loop. The text of a class diagram, of a state transition and of a chart is a softer shade of it. | `var(--text-strong)` |
| `--diagram-group-fill` | The fill of a group (a subgraph) and the outline behind its title | `#0f172a` |
| `--diagram-group-border` | The border of a group | `#334155` |
| `--diagram-edge` | An edge, its arrowhead and the line of a message | `#94a3b8` |
| `--diagram-edge-label-fill` | The box behind the label of an edge, under its text | `var(--code-bg)` |
| `--diagram-lifeline` | The lifeline of an actor | `#475569` |
| `--diagram-note` | The border of a note. Its fill, under the text of the note, is a dark wash of this color. | `#9baec7` |
| `--diagram-loop` | The line and the label box of a loop or an alternative | `#64748b` |
| `--diagram-loop-text` | The condition of a loop or an alternative | `#cbd5e1` |
| `--diagram-activation` | The border of an activation bar. Its fill is a dark wash of this color. | `#a6a1ff` |
| `--diagram-secondary` | The second color Mermaid derives the shapes of other kinds of diagram from. Its fill is a dark wash of it. | `#818cf8` |

The theme is dark, and the text of a diagram stays light. The frame keeps its dark background, and the fill of a note, an actor and the box that names a loop are dark shades of their hue, so a dark `--diagram-text` would vanish on them. Give a fill of your own a dark color, such as a node, a group or the box of an edge label, and `--diagram-text` a light one. Any color CSS reads works, such as `hsl()`, `oklch()` or `color-mix()`. A value that is no color leaves its role with the shipped color, and the console names the variable once. A node that carries a `classDef` keeps the colors the diagram gives it.

### Take the portal back

To change the theme or a script itself, take the portal out of Faber's hands.

```console
$ faber docs eject
Faber docs eject · /home/you/service
Stopped recording 8 portal files in .faber.json. Every file under docs/ is still in place.
```

From then on the whole site is yours. `faber update` writes nothing under `docs/`, `faber check` does not read the portal, and a fix from a later release no longer arrives. `faber docs eject --dry-run` lists the files first.

`faber docs init` is the way back. It records the portal again when the files in `docs/assets/faber/` are still the shipped ones, and names the ones that are not.

## Check the navigation

After adding or moving a page, check the navigation:

```console
$ faber docs check
Faber docs check · /home/you/service
Navigation verified.
```

It reports sidebar links that lead nowhere and pages that nothing links to. It does not check anchors or links inside a page. Use your own link checker for those.

For an explicitly authorized navigation edit on a Faber portal, `faber docs edit docs/_sidebar.md` supports `set-link`. Name the exact label in `name` and the paths in `old` and `new`. An empty old path adds a link. An empty new path removes it. Grant `Unlinks` for the old path before `Links` for the new one. Check the [proposed effects](../workflow/harness.md), publish once and reconcile with `faber docs reconcile docs/_sidebar.md`. Check navigation again and open the affected page in the portal.

## Give a decision a permanent address

An architecture decision record (ADR) captures one choice that is expensive to reverse: the context, the decision, the alternatives and the consequences. Each one gets a number that never changes.

```console
$ faber adr new expiry-boundary --title "Enforce expiry on read"
0001
$ faber adr list
0001  Proposed  Enforce expiry on read  docs/internals/adr/0001-expiry-boundary.md
```

The command picks the next number, creates the file as **Proposed** and registers it in a separate write. The sidebar marks the catalog directory with `<!-- adr -->`. If interrupted, wait for the writer to finish and inspect both paths. Keep any saved ADR and repair only the missing catalog entry. Do not allocate another ID to repair a missing row.

The new record is a draft. The check lists what it still needs:

```console
$ faber adr check expiry-boundary
Faber adr check · 0001
  docs/internals/adr/0001-expiry-boundary.md  partial  sha256:64c68d7e…
    L6   incomplete  Complete the empty section
    L8   incomplete  Complete the empty section
    L10  incomplete  Complete the empty section
    L12  incomplete  Complete the final section
```

Fill in the four sections and check again. The team decides whether to accept or reject the proposal. Record that decision and keep the catalog in sync.

Use `faber adr show 0001 --index --json` to inspect the path, catalog, fields, exact row, `listed` and `matches_catalog`. Check the [default for the requested field](../reference/skills.md#draft-editing). For an authorized edit, use `adr edit 0001` and `adr reconcile 0001` with the `docs` role. Inspect the consequences for each path independently.

- `set-field` edits a named field of a **Proposed** ADR. Changing `status` to `Accepted` or `Rejected` requires a complete record and the explicit decision's `source`.
- If the resulting title, date or status differs from the row, include one `catalog` operation and grant for the owning ID at the catalog path. Supply the exact prior row or the empty string for a missing row. If the row already matches the intended result, edit only the ADR.
- A Proposed ADR can `link` or `unlink` a relationship to an earlier listed decision. Name the four-digit ID and the exact relation, `Extends`, `Amends` or `Supersedes`. Reconcile these edits before a separately authorized status change. Faber refuses a single batch containing both.

If publication stops between the two files, reconcile the original proposal first. Review and authorize any remaining work separately. Check the record with `faber adr check 0001` and verify the catalog and navigation.

[See Faber's own decisions](../internals/adr/)

Next: [CLI reference](../reference/cli.md)
