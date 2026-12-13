# Living documentation

A reader who arrives after a release needs to know what works today. That belongs in the documentation. How the team got there belongs in the [initiative](initiatives.md).

## Decide what to keep

Take the reservation change from the tutorial. Three kinds of knowledge come out of it, and each has one home.

| After the change | Where it belongs |
|---|---|
| Customers must finish checkout before noon, even when cleanup runs late. | The user guide. It describes today's behavior. |
| Why every caller enforces the deadline on read. | An ADR, when the choice constrains future designs. |
| Which revision failed at noon and how it was repaired. | The initiative's plan and review. |

```mermaid
flowchart LR
  accTitle: One change, three homes
  accDescr: A finished change leaves three kinds of knowledge. Today's behavior goes to the guides in docs. A choice that constrains future designs goes to an ADR. The story of how the team got there stays in the initiative under specs.
  C("<b>A finished change</b><br/>Reservations expire at noon"):::entry
  C --> D("<b>Guide in docs/</b><br/>What works today"):::core
  C --> A("<b>ADR</b><br/>A choice that constrains the future"):::action
  C --> I("<b>Initiative in specs/</b><br/>How the team got there"):::data
  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px
  classDef action fill:#302d60,stroke:#a6a1ff,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
  classDef data fill:#243448,stroke:#9baec7,color:#f8fafc,stroke-width:1.5px
```

Documentation never links into `specs/`. A record is frozen at the moment it was written, and the documentation has to stay true. The `faber-docs` skill reads the code as the source of truth and updates the pages a change affects.

## Use your own site, or add the portal

Faber works beside any documentation system. Keep yours and use your own preview and link checks.

If the project has no site yet, Faber can add one: a [Docsify](https://docsify.js.org/) portal with search, Mermaid diagrams, code copying and a decision catalog. This site is that portal.

```console
$ faber docs init
13 new documentation files. Navigation verified.
$ faber docs serve
```

Open `http://127.0.0.1:3000`. To see the file list first, run `faber docs init --dry-run`.

- **The files become yours.** Edit them freely. `faber update` never touches `docs/`.
- **Nothing is overwritten.** Existing Markdown stays as it is, and `docs init` lists the pages the new sidebar does not link yet. An existing `docs/index.html` or theme file stops the setup before any write.
- **No build step.** The portal is static files, so any static host can publish `docs/`.
- **It loads from the network.** Pages fetch Docsify, Prism and Mermaid from jsDelivr and two fonts from Google Fonts.

| To change | Edit |
|---|---|
| The Docsify or Prism version | The `<script>` lines in `docs/index.html`. Each carries an `integrity` hash, so recalculate it with the version. |
| Syntax highlighting for another language | Add one Prism line to `docs/index.html`. The portal ships fourteen common languages. |
| The Mermaid version | The import at the top of `docs/assets/js/mermaid.js`. |
| The fonts | The Google Fonts `<link>` in `docs/index.html`. |

After editing, check the navigation:

```console
$ faber docs check
Faber docs check · /home/you/service
Navigation verified.
```

It reports sidebar links that lead nowhere and pages that nothing links to. It does not check anchors or links inside a page. Use your own link checker for those.

## Give a decision a permanent address

An architecture decision record (ADR) captures one choice that is expensive to reverse: the context, the decision, the alternatives and the consequences. Each one gets a number that never changes.

```console
$ faber adr new expiry-boundary --title "Enforce expiry on read"
0001
$ faber adr list
0001  Proposed  Enforce expiry on read  docs/internals/adr/0001-expiry-boundary.md
```

The command picks the next number, creates the file as **Proposed** and adds a row to the catalog. The catalog is the directory that `docs/_sidebar.md` marks with `<!-- adr -->`.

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

Fill in the four sections and check again. When the team decides, change the status in the file and in the catalog together, and check again. The CLI never accepts a decision for you.

[See Faber's own decisions](../internals/adr/)

Next: [CLI reference](../reference/cli.md)
