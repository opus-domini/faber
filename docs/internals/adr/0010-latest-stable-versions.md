# ADR 0010 — Faber ships the latest stable version of everything

- **Status:** Accepted
- **Date:** 2026-12-14

## 1. Context

Faber pins every third-party version it ships or builds with: the three libraries the portal loads in a reader's browser, Go and its modules, the linters, the release tools and the actions of the workflows. On 2026-12-14 the portal loaded Docsify 4.13.1, Prism 1.29.0 and Mermaid 11.12.0, where 5.1.0, 1.30.0 and 12.4.1 were out. golangci-lint and govulncheck were one release behind, and goldmark had a second major version that the Go proxy lists under a path of its own.

Nothing reported it. Dependabot reads `go.mod` and the `uses:` lines of the workflows. It never sees an address on a CDN in a script of the portal, a version in the `Makefile` or a tool that a workflow step installs. No rule said which version Faber should run, so a version moved when someone noticed.

The portal makes a delay expensive. Its scripts run in the browser of every reader of every site that records it, and a team that kept newer libraries on its own site could not [hand that site to Faber](../../guides/upgrades.md#hand-an-earlier-portal-to-faber) without going back.

## 2. Decision

Faber ships and builds with the latest stable version of every third-party thing it pins, and a release is refused while one is behind.

**One inventory names every version.** `internal/versions` holds a Go table. An entry has a name, a source, the places where its version is written, whether a browser loads it, an optional hold and, for something that floats, the reason. A version stays where its tool reads it, and the inventory points there. A test of `make ci-fast` fails when a file that ships or builds Faber names a version the inventory does not list, and another fails when two copies of one version disagree.

| What | Written in | The latest stable version |
|---|---|---|
| Docsify, Prism, Mermaid | the addresses in `portal.js` and `mermaid.js` | the `latest` tag on npm |
| Go | `go.mod` | the newest stable Go |
| Go modules | `go.mod` | the newest version on the Go proxy that is neither a prerelease nor retracted, also at the path of the next major version |
| golangci-lint, govulncheck | the `Makefile` | the latest release of the repository |
| agent-browser, the driver of the browser checks | the `Makefile` | the `latest` tag on npm |
| GoReleaser, Syft, Cosign | `release.yml` | the latest release of the repository |
| Actions | the `uses:` lines, by commit hash | the latest release of the repository, and the hash must be the commit of that release |
| Runner image, web fonts | nothing | they float, and the inventory says why |

A release that is a draft or a prerelease never counts, and neither does the highest number a source lists: a backport of an older line can carry it.

**A release counts seven days after its publication.** A release that is broken, or published from a compromised account, is usually withdrawn within days, and the scripts of the portal run in every reader's browser. A younger release counts at once when a published advisory affects the written version and not the younger one. The comparison looks up the advisories of every pin where they are published: in the advisory database of GitHub, reviewed ones and reports of malware, for an npm package, a Go module, a tool by the module it is built from, and an action; in the advisories a repository publishes itself, which GitHub reviews days later or never, read with the range the repository writes; and in the Go vulnerability database, through OSV, for Go itself.

**A hold is the only exception.** An entry can stay behind with a reason and a review date written in the inventory. The comparison reports it as held and passes until the date, and fails from the date on. A hold names the version it keeps, so it ends when that version moves. It never covers an advisory that affects a pin of the portal: the comparison fails for that pin, held or not. On any other pin the advisory is named, and the hold stands until its date.

**The comparison is one command.** `make versions-check` prints one row per entry, with the place, the written version, the latest stable one and a state: current, behind, held or floating. It says when a younger release starts to count. It passes when every entry is current, held or floating. It fails when an entry is behind, a hold has ended, an advisory affects a pin of the portal or the hash of an action is not the commit of its version, and when a source gave no answer, and its last line says which. Built on its own, as the weekly workflow does, the command exits 1 for the first and 2 for the second; `make` reports both as one failure. It sends the public names of the packages to their public sources, and a token only to the API of GitHub.

**It runs every week and before every release.** A scheduled workflow keeps one issue, "Versions behind the latest stable". It opens the issue or replaces its body when an entry is behind, closes it when every entry is current, and changes nothing when a source gave no answer. The required check of a pull request, `Fast CI Gate (PR)`, runs the comparison on a release branch of release-please. A release with an entry behind cannot merge, so no tag and no artifact exist. Dependabot waits the same seven days.

**A person or an agent moves a version.** No bot rewrites a pin. The weekly issue says what is behind, and the refusal says it again on the day of a release.

**The portal keeps the defaults of its libraries.** The portal names no layout for Mermaid, so ELK, the default of Mermaid 12, lays out flowcharts, state diagrams and class diagrams. One line of frontmatter, `layout: dagre`, keeps dagre for one diagram.

## 3. Alternatives considered

| Alternative | Why not |
|---|---|
| Leave it to Dependabot | It never sees an address on a CDN, a version in the `Makefile` or a tool a workflow installs, and those are the versions that fell behind. |
| A bot that opens a pull request for each new version | One more automation that writes to the repository. A move of the portal is a port, as Docsify 5 and Mermaid 12 were: a pull request that changes only the number passes the Go checks and breaks the site. |
| Count a release on the day it is published | A release withdrawn in its first days would already run in every reader's browser. |
| A data file for the inventory, in YAML or JSON | A second syntax, errors that appear only when the file is read, and patterns that need escaping. A Go table is checked by the compiler and tested like the rules it feeds. |
| Refuse in the `release-gate` job of `release.yml` | That job runs after the release pull request merges. A commit that failed there would leave `main` with a version it cannot publish. |
| A range in the address of a library, such as `mermaid@12` | A reader's browser would run code nobody read, a published site would change between two visits, and no integrity hash could hold. |
| Keep dagre as the layout of the portal | No diagram would be redrawn by an update. Faber would also ship, to every team, a default its own library had dropped. |

## 4. Consequences

A version that falls behind meets the weekly issue and, at the latest, the release pull request. The issue alone stops nothing, and the refusal alone shows a delay only on the day of a release.

A release can wait on a library published a few days before, or on an outage of a source, because the comparison is the only step of a release pull request that reaches the network. A hold with a date answers the first and a second run answers the other. A check that passed days before the merge can be stale, so the [releasing guide](../releasing.md) says to run it again when its last run is more than a day old.

GitHub stops a scheduled workflow after sixty days without activity in the repository. The refusal of a release does not depend on it.

A repository writes the range of its own advisories by hand, as `>=1.1.0 <1.21.0`, `8+` or a commit. The comparison reads the usual forms, and a range it cannot read counts as every version, so an advisory is named rather than lost. An advisory that GitHub has reviewed counts by its reviewed range: Mermaid writes `8+` for one that GitHub records as fixed in 9.1.2.

The first move under this decision, on 2026-12-14, took the portal to Docsify 5.1.0, Prism 1.30.0 and Mermaid 12.4.1, goldmark to its second major version, and GoReleaser and Cosign to releases that fix advisories of their own. Three of these were larger than their release notes:

- Docsify 5 changed what the theme and the scripts relied on: the state of the sidebar and of its control, the focus after a link, the skip link, the classes of a notice and the anchor of a heading with a sign between two spaces. A link to such a heading must be written again.
- Mermaid 12 makes every node of a flowchart or a state diagram at least 120 px wide, and ELK takes no spacing from the portal. The portal gives a node the width of its text again, and two diagrams of this repository were drawn again.
- goldmark 2 reads a few inputs differently, each time closer to CommonMark, and none of them is a line a record holds.

ELK has a cost a reader pays. Measured on 2026-12-14 on a page with one flowchart, against the site of the previous release:

| | Mermaid 11.12.0 with dagre | Mermaid 12.4.1 with ELK |
|---|---|---|
| Downloaded on a first visit | 186 KB in 26 files | 734 KB in 31 files, 2448 KB unpacked, of which ELK is 1584 KB |
| Diagram shown on a first visit | 498 to 513 ms | 617 to 845 ms |
| Diagram shown from the cache | 116 to 138 ms | 238 to 262 ms |

A page whose diagrams are all sequence diagrams fetches no ELK. A flowchart can be laid out differently on the portal and in the preview of GitHub, and `layout: dagre` keeps one diagram the same in both. Mermaid 12 needs a browser that runs ES2024, such as Safari 17.4 or later.

[ADR Index](./)
