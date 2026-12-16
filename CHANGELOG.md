# Changelog

## [0.4.3](https://github.com/opus-domini/faber/compare/v0.4.2...v0.4.3) (2026-12-16)


### Features

* **preview:** render a spec as one interactive offline page ([f7269d7](https://github.com/opus-domini/faber/commit/f7269d78045917b1b9824a5ab88c264f4b53f40c))
* **skills:** use preview render for existing engineering records ([1e1e60f](https://github.com/opus-domini/faber/commit/1e1e60f6b5007fe3da9d4a421d96ddb666cf36cf))
* **ui:** list the specs of a project ([ae6dd65](https://github.com/opus-domini/faber/commit/ae6dd6523c82be1625f82b55c73549bab57fe81d))
* **ui:** read one spec: the frame, the Overview, Read and Sources ([58d69eb](https://github.com/opus-domini/faber/commit/58d69ebb60050fb45fb2e0b2708ce78ca0c9a7a9))
* **ui:** serve the specs on loopback in place of the snapshot ([f14c8c9](https://github.com/opus-domini/faber/commit/f14c8c9dbfe9aff6a5a9abef86a47548ad7d2b77))
* **ui:** the interface as a whole: states, selection, keyboard and phones ([e7fb2e7](https://github.com/opus-domini/faber/commit/e7fb2e7308890c1a281fc24ad21fb1196405b5d5))
* **ui:** the Plan at every width: the checklist, the item and its history ([b179f35](https://github.com/opus-domini/faber/commit/b179f35265a63183874a3ed65ba20be1a0e36f9d))
* **ui:** the Trace, the Evidence and the Review at every width ([e9c18c7](https://github.com/opus-domini/faber/commit/e9c18c71988465eb224df25e56825408991b4512))


### Bug Fixes

* **portal:** let faber docs serve answer its own host alone and only read ([c5b6f0f](https://github.com/opus-domini/faber/commit/c5b6f0f6e43f81524555955b1b13482cccb64a1d))
* **release:** carry the license notices of the Go code the binary links ([04b41a6](https://github.com/opus-domini/faber/commit/04b41a6951a89f491311e61b36e598a069194b5e))
* **release:** list the modules of a release without its bundle ([0e88549](https://github.com/opus-domini/faber/commit/0e88549fa8bffc6f38e830be30a98358bb005f37))
* **review:** answer 404 to an API address with a dot segment (REV-006) ([38c4262](https://github.com/opus-domini/faber/commit/38c426238759a64b318c26a27f08caead53b927a))
* **review:** carry the notices of the code the interface holds (REV-007) ([6576b18](https://github.com/opus-domini/faber/commit/6576b187d83b86c3a3628596962613139f2eb807))
* **review:** drop the title branch no heading reaches and test headings written with tabs (REV-030) ([a410c42](https://github.com/opus-domini/faber/commit/a410c428209b058239b5e91cf525102c2e4bd549))
* **review:** follow the chosen item with the focus and keep a title as written (REV-025, REV-026) ([d3edd24](https://github.com/opus-domini/faber/commit/d3edd24db289a915f683935c0dc8dea6a2433a97))
* **review:** give every selection the blue ink of FR-21 (REV-013) ([09cd490](https://github.com/opus-domini/faber/commit/09cd49071321f81a5bfdd5ed5a91d1b1ab98249a))
* **review:** give the preview, the snapshot and the mockup one name each (REV-019, REV-021) ([924783c](https://github.com/opus-domini/faber/commit/924783c43e1d2eae1d9e7499ff94a43e282e39d3))
* **review:** keep the focus ring off the text and scroll after a passage is measured (REV-029, REV-031) ([cf73ac7](https://github.com/opus-domini/faber/commit/cf73ac73b1c588638afc684b01fd7ce90bb84929))
* **review:** keep the notice of an address that names no view through a locked Overview (REV-010) ([0d8601a](https://github.com/opus-domini/faber/commit/0d8601af01cce578b4e7b57440dc975e54fee1e1))
* **review:** keep the page when the server stops (REV-001, REV-002, REV-003) ([51f53e2](https://github.com/opus-domini/faber/commit/51f53e2aa20f7c190a4ac7a6fab93cf29aec47b2))
* **review:** keep the passage of each finding and the title of a record (REV-009, REV-012) ([0f97778](https://github.com/opus-domini/faber/commit/0f97778ca2f1091628af57d15a8735160fc26fe6))
* **review:** let the blue ground alone mark a selection (REV-008) ([635eab3](https://github.com/opus-domini/faber/commit/635eab33dbab4d1b11e16fc4dc46b653beda72fa))
* **review:** one control to read again, which keeps the focus (REV-015, REV-016) ([7b3da70](https://github.com/opus-domini/faber/commit/7b3da70ad44f446da99bfbc40b342f9bd26e88b2))
* **review:** open the nearest view for an address that names none (REV-005) ([47341c7](https://github.com/opus-domini/faber/commit/47341c79291248cc0ca60c8baf469d5cdc8ebd50))
* **review:** preserve evidence fields and track evaluation completeness ([43042fd](https://github.com/opus-domini/faber/commit/43042fd6212b573326fbb1aabd97966bb7fd0cdf))
* **review:** preserve snapshot fidelity and keyboard navigation ([36e634d](https://github.com/opus-domini/faber/commit/36e634d3e74e9180f998bd1eecd4c20b18d21d0f))
* **review:** put the comment of read back above it (REV-012) ([bdb4e75](https://github.com/opus-domini/faber/commit/bdb4e75302033f36c7c912ac7fcf691b2d603d24))
* **review:** read again a page whose first reading failed (REV-011) ([9ce30b7](https://github.com/opus-domini/faber/commit/9ce30b770147a4285f0e1916808f809dc7c68d06))
* **review:** read the facts alone again on a page that has them, as the window does (REV-017) ([9494c95](https://github.com/opus-domini/faber/commit/9494c951b10c186ba22506f7b5dc8b577093f390))
* **review:** read the snapshot as its records were written (REV-009, REV-011 to REV-018) ([fe541b5](https://github.com/opus-domini/faber/commit/fe541b5d683e67bbca162bdbf49bdce53e134fa2))
* **review:** say that make build-go embeds the bundle already built (REV-004) ([5fd61b9](https://github.com/opus-domini/faber/commit/5fd61b9241f6595b7323b4427e03e3c75f19df8c))
* **review:** wait for another writer before failing a write (REV-010) ([0645395](https://github.com/opus-domini/faber/commit/06453958d781345add21f195c177dd99a8f3d5f0))


### Refactors

* **spec:** expose inspected passages and verify workspace ownership ([63c4a45](https://github.com/opus-domini/faber/commit/63c4a45f0e383b555c02f8a9ec7bb99bde3d1dd3))


### Build

* **deps:** move golangci-lint to v2.16.0 ([2d799c5](https://github.com/opus-domini/faber/commit/2d799c57ce501a7d1133412566dd900b1df39f6e))
* **deps:** move govulncheck to v1.11.0 ([3d1ac0f](https://github.com/opus-domini/faber/commit/3d1ac0f3e6c13acd78602edeff00a8200f749a92))
* **deps:** move release-please-action to v5.0.3 ([1d8e565](https://github.com/opus-domini/faber/commit/1d8e565ad690eabfca191901933849dd2a960f90))
* **ui:** build the interface with Vite+ and pin its supply chain ([08b839d](https://github.com/opus-domini/faber/commit/08b839d8878f5557ed37aa7b24ff3e2cb90cb501))


### CI

* install agent-browser without its install script ([1935604](https://github.com/opus-domini/faber/commit/1935604354694e1f5bad50754639fb4c897aaadc))
* read the interface in the stable Chrome of the day ([09f4baa](https://github.com/opus-domini/faber/commit/09f4baa571ae366d981ab182fa8e98e5a41ce4ae))
* read the snapshot in a browser on every pull request ([3bb0c3a](https://github.com/opus-domini/faber/commit/3bb0c3ae6b82c36715344feccb907765bd0def3c))


### Documentation

* **adr:** accept ADR 0011 (REV-020) ([04067d4](https://github.com/opus-domini/faber/commit/04067d4498a3ad6b12845e03045fd847c5d7e673))
* follow a spec in the interface of faber ui ([4b220c9](https://github.com/opus-domini/faber/commit/4b220c9a8df1a0311dff05d24a467932a4d77e6a))
* **plan:** count the three lines that 14086a0 reworded ([eb46571](https://github.com/opus-domini/faber/commit/eb46571bb969056b5291ac7132eae67cb7bafe6c))
* **plan:** record the fixes of the fourth review ([276cb78](https://github.com/opus-domini/faber/commit/276cb78a490c0e71dd7acbad6b6771193ad23aa6))
* **plan:** record the fixes of the second review ([8441524](https://github.com/opus-domini/faber/commit/8441524930197e3495e2ec97113900bb8c7fed24))
* **plan:** record the fixes of the third review (REV-027) ([f3b014d](https://github.com/opus-domini/faber/commit/f3b014d555b9a75894d3d35cefc6e140bbf1162b))
* **preview:** explain snapshot scope and record local verification ([29ed59e](https://github.com/opus-domini/faber/commit/29ed59ecefc18dc1fa9d6b9a3fbfe8574e3304fa))
* **reference:** say what the title of the page leaves out (REV-028) ([4843e38](https://github.com/opus-domini/faber/commit/4843e38f8e8bb23554fd0be527e7c31fe21993b7))
* **reference:** state the write lock once and what record keeps (REV-010, REV-021, REV-026) ([72dc768](https://github.com/opus-domini/faber/commit/72dc7680715530c40fd959fbcb88f05f24b91980))
* **releasing:** name the two checks the ruleset requires ([164d559](https://github.com/opus-domini/faber/commit/164d5592e535284fed2424513110aebe2e2bf552))
* **review:** record preview fixes and approved re-evaluation ([3023c77](https://github.com/opus-domini/faber/commit/3023c771c6f1103cf0fc6913b34d05fdd42a0e4b))
* **review:** record the independent re-evaluation of 69a869e ([7a22364](https://github.com/opus-domini/faber/commit/7a223642e4b301b28aa6aace629872d54ce0c651))
* **review:** record the independent re-evaluation of 79781b9 ([0bf53ea](https://github.com/opus-domini/faber/commit/0bf53ea971679193dd261b16253e0acc26d929a1))
* **review:** record the independent re-evaluation of 8fc6872 ([77e8867](https://github.com/opus-domini/faber/commit/77e8867ec2d2d05957133c52692354f163e61a1e))
* **review:** record the independent review of a55d3f2 ([00527a0](https://github.com/opus-domini/faber/commit/00527a0d600464c10479689c728364df29b2726b))
* **review:** say when go build lacks the interface (REV-004) ([1970013](https://github.com/opus-domini/faber/commit/1970013153a1bb536b609bfc9ff2e4f8b0369adc))
* say how the interface reads again and what a failed reading keeps ([b9eb8b5](https://github.com/opus-domini/faber/commit/b9eb8b57d3b8488d86ce5986dc1874ca4d2ee1b5))
* **spec:** define the interface that serves a spec ([5706c3a](https://github.com/opus-domini/faber/commit/5706c3a93ff9d99533793f377c9bc3f493fdeec7))
* **spec:** define the offline view of an engineering initiative ([ac6a2e4](https://github.com/opus-domini/faber/commit/ac6a2e4ec5057f4a631c7cc3edf6adef20b3e85a))
* **spec:** plan the interface that serves a spec ([5fb5294](https://github.com/opus-domini/faber/commit/5fb5294bace55e9ee78e24aa3e10ffcdcb1823dd))
* **spec:** re-evaluate the interface after the fix of REV-017 ([df63f06](https://github.com/opus-domini/faber/commit/df63f06c9885d226e34bfba8a2e39789180a7360))
* **spec:** re-evaluate the interface after the fix of REV-018 ([ea18d60](https://github.com/opus-domini/faber/commit/ea18d60d80208235c7079468efd5eaf498d3f768))
* **spec:** re-evaluate the interface after the fixes ([d13b416](https://github.com/opus-domini/faber/commit/d13b416913bfc6dd0391c97a7ea96799f5091abb))
* **spec:** re-evaluate the interface after the second fixes ([8b7f0a2](https://github.com/opus-domini/faber/commit/8b7f0a2c8423ba40b352df035ac92a8d6a48ecfc))
* **spec:** re-evaluate the interface after the third fixes ([294b103](https://github.com/opus-domini/faber/commit/294b103759ab2cc554dd2be230f4f3d686abcf71))
* **spec:** record the checks of the pull request and the ruleset ([4983017](https://github.com/opus-domini/faber/commit/49830172f688fa91f3b2af153cf314b6b0a2ab26))
* **spec:** record the final validation of the interface ([547fced](https://github.com/opus-domini/faber/commit/547fced82ad6318e6b3a6a260aab467d2b19083f))
* **spec:** review the interface that serves a spec ([8d0093b](https://github.com/opus-domini/faber/commit/8d0093b163853a00c7fd766ace225d701b1f2f91))
* **spec:** say spec in the records of the snapshot (REV-022) ([c2004b3](https://github.com/opus-domini/faber/commit/c2004b360d7c543d501476ce13ce2e0ad85238d5))

## [0.4.2](https://github.com/opus-domini/faber/compare/v0.4.1...v0.4.2) (2026-12-15)

This release highlights shell sessions and every option of a shell command in the portal, and moves goldmark to v2.2.0.

### Bug Fixes

- A code block fenced as `console`, the name GitHub gives a shell session, is highlighted as one: the prompt stays quiet, the command after it stands out, and what it prints keeps the color of code. The portal read such a block with the grammar of HTML, so a word of the output in angle brackets could be colored as a tag. A `console` grammar of your own in `portal.languages` keeps its rules.
- An option with a hyphen in its name, such as `--dry-run`, has the color of an option, as `--force` has. The portal takes the rule Prism fixed on its branch v2, which has no release yet, and drops it when it moves to Prism 2.

### Build

- goldmark moves to v2.2.0, which fixes [yuin/goldmark#654](https://github.com/yuin/goldmark/issues/654), reported by Faber: a block tag name with one character after it at the end of a file started an HTML block. Faber reads every record as before.

### Upgrading

- Install 0.4.2 on every machine and in every CI job that runs `faber`, then run `faber update` in each repository. In a repository whose portal Faber records, it replaces `docs/assets/faber/portal.js` and `docs/assets/faber/theme.css` and writes their digests to `.faber.json`; the skills and your files are not touched. A repository without the portal gets nothing new.
- The portal asks jsDelivr for one more Prism component, `prism-shell-session.min.js` of Prism 1.30.0, with its integrity hash.

### Documentation

- [Know which part is yours](https://opus-domini.github.io/faber/#/project/documentation?id=know-which-part-is-yours) says that a `console` block is highlighted as a shell session.

[Installation guide](https://opus-domini.github.io/faber/#/getting-started/installation) · [Tutorial](https://opus-domini.github.io/faber/#/getting-started/quickstart)

## [0.4.1](https://github.com/opus-domini/faber/compare/v0.4.0...v0.4.1) (2026-12-15)

This release gives the diagrams of the portal the colors of the site.

### Features

- A diagram takes its colors from the theme. `--accent` gives the border of a node, and the fill and border of a sequence actor and the fill of the box that names a loop are mixed from it, so a site that sets its accent gets diagrams of the same color. Twelve variables color the other roles, from `--diagram-node-fill` to `--diagram-secondary`, in any notation CSS reads, such as `hsl()`, `oklch()` or `color-mix()`. The text of a class diagram, a state transition and a chart follows `--diagram-text` in a softer shade. A value that is no color leaves its role with the shipped color, and the console names the variable once. [Color the diagrams](https://opus-domini.github.io/faber/#/project/documentation?id=color-the-diagrams) lists them.
- A site that keeps the shipped accent and sets none of the new variables draws its diagrams as before.

### Bug Fixes

- A heading that opens a quote or a notice, or that follows the label of a notice, no longer keeps the space it has above it on the page.

### Upgrading

- Install 0.4.1 on every machine and in every CI job that runs `faber`, then run `faber update` in each repository. In a repository whose portal Faber records, it replaces `docs/assets/faber/theme.css` and `docs/assets/faber/mermaid.js` and writes their digests to `.faber.json`; the skills and your files are not touched. A repository without the portal gets nothing new.
- A site that sets `--accent` sees its diagrams take that color. Read each page that has a diagram. The text of a diagram stays light on dark fills: give a fill of your own a dark color. A light accent keeps the text of an actor readable, and a node that carries a `classDef` keeps the colors its diagram gives it.

### Documentation

- [Color the diagrams](https://opus-domini.github.io/faber/#/project/documentation?id=color-the-diagrams) lists each variable, what it colors and its shipped value. `TestDocsNameEveryDiagramVariable` holds that table to the shipped theme.

[Installation guide](https://opus-domini.github.io/faber/#/getting-started/installation) · [Tutorial](https://opus-domini.github.io/faber/#/getting-started/quickstart)

## [0.4.0](https://github.com/opus-domini/faber/compare/v0.3.1...v0.4.0) (2026-12-15)

This release moves the portal to the latest stable Docsify, Prism and Mermaid, and makes Faber stay on the latest stable version of everything it ships and builds with.

### Breaking Changes

- The portal loads Docsify 5.1.0, where it loaded 4.13.1. The anchor of a heading is now made from the heading as written: a sign taken out between two spaces, such as an em dash or an ampersand, leaves two hyphens. `A — B` was `#a-b` and is `#a--b`, so a link to such a heading must be written again. A paragraph of raw HTML with the class `tip` becomes `callout important`, and `warn` becomes `callout tip`. A plugin of `portal.plugins` is yours to try against Docsify 5.
- The portal loads Mermaid 12.4.1, where it loaded 11.12.0. A flowchart, a state diagram and a class diagram are laid out by ELK, the layout Mermaid 12 chooses: straight edges, and each edge label on a row or a column of its own. A diagram drawn for the earlier layout can get wider or taller. To keep the earlier layout for one diagram, start its block with frontmatter that sets `layout: dagre`, as [Write notices and diagrams](https://opus-domini.github.io/faber/#/project/documentation?id=write-notices-and-diagrams) shows.
- Mermaid 12 needs a browser that runs ES2024, such as Safari 17.4 or later. When Mermaid cannot load, each diagram stays on the page as the text of its source.

### Features

- The portal loads Prism 1.30.0, where it loaded 1.29.0.
- A quote whose first line is `[!NOTE]`, `[!TIP]`, `[!IMPORTANT]`, `[!WARNING]` or `[!CAUTION]` becomes a notice of that kind, as on GitHub, with the kind written above it in the language of the site. A caution takes `--danger-accent`, which a style sheet of your own can set.
- A link to a section scrolls smoothly and moves the focus to the heading. The `\` key hides and shows the navigation outside a field, and on a phone the page behind the open navigation waits until it closes.
- A page that does not exist shows the page `_404.md` of the site when it has one.
- The `faber-docs` skill tells an agent that the portal lays out diagrams with ELK while GitHub's preview can place them differently, how to keep dagre for one diagram, and to read each diagram it changes at the width of a laptop.

### Bug Fixes

- A search result opens the heading it names when the heading holds a sign that Docsify takes out of its anchor.

### Upgrading

- Install 0.4.0 on every machine and in every CI job that runs `faber`, then run `faber update` in each repository. It moves the recorded portal files, the `faber-docs` skill and `.faber.json`; your files are not touched.
- Read each page that has a diagram, and follow each link of your pages that points at a heading with a dash or an ampersand in it.
- An entry of `portal.languages` keeps the version written in its address until you move it to Prism 1.30.0, with its new integrity hash.
- [When a release moves the libraries of the portal](https://opus-domini.github.io/faber/#/guides/upgrades?id=when-a-release-moves-the-libraries-of-the-portal) lists what a team checks.

### Documentation

- [ADR 0010](https://opus-domini.github.io/faber/#/internals/adr/0010-latest-stable-versions) records that Faber ships and builds with the latest stable version of every third-party thing it pins, what counts as the latest stable version, the hold, and the cost of ELK measured on this site.
- [Releasing](https://opus-domini.github.io/faber/#/internals/releasing?id=a-version-behind-holds-the-release) says what a maintainer does when a version holds a release.

### Build

- goldmark moves to v2, GoReleaser to v2.20.6 and Cosign to v3.1.6, the two last with fixes of advisories of their own.
- The workflows install golangci-lint and govulncheck through the Makefile, which refuses a binary of another version than the one it pins.
- `make versions-check` compares every pinned version and its advisories with their sources. A release counts seven days after its publication, or at once when it fixes an advisory. It runs every week, where it keeps one issue open while a version is behind, and on every release pull request, where a version behind stops the merge.

[Installation guide](https://opus-domini.github.io/faber/#/getting-started/installation) · [Tutorial](https://opus-domini.github.io/faber/#/getting-started/quickstart)

## [0.3.1](https://github.com/opus-domini/faber/compare/v0.3.0...v0.3.1) (2026-12-14)

This release corrects one sentence of the `faber-docs` skill.

### Bug Fixes

- The `faber-docs` skill said that the portal sets `theme: 'base'` in `docs/index.html`. The script of the portal that draws the diagrams sets it, and since 0.3.0 `docs/index.html` holds your choices alone. The skill now says that the portal draws every diagram with Mermaid's `base` theme, and keeps its advice: leave `theme: dark` out of a diagram.

### Upgrading

- Run `faber update` in each repository. It replaces `.agents/skills/faber-docs/SKILL.md` and writes the new digest to `.faber.json`.

[Installation guide](https://opus-domini.github.io/faber/#/getting-started/installation) · [Tutorial](https://opus-domini.github.io/faber/#/getting-started/quickstart)

## [0.3.0](https://github.com/opus-domini/faber/compare/v0.2.0...v0.3.0) (2026-12-14)

This release makes Faber keep the documentation portal it creates. The site is divided by path: `docs/index.html` and your pages are yours, and the eight files in `docs/assets/faber/` are Faber's. `.faber.json` records them, `faber update` keeps them current and `faber check` verifies them.

### Breaking Changes

- `.faber.json` moves to schema 4, which records the portal files. `faber update` writes it, and from that commit on a binary of 0.2.0 or earlier refuses the repository with `upgrade faber first` and changes no file. Move the version your CI installs in the same push.
- `faber docs init` stops with exit 1 on a portal that an earlier release created, where it used to report `Nothing to create`. It names `docs/index.html` and the steps that hand the site over. That site keeps working as it is, and no command changes it.
- `faber docs init` is refused when the harness is on another release than the binary, as `faber update` already was for an older binary. Run `faber update` first.

### Features

- `faber docs init` writes the portal in two parts and records Faber's part in `.faber.json`. Your part is `docs/index.html`, the sidebar, the home page and the decision catalog. Faber's part is the theme, the loader and the scripts in `docs/assets/faber/`. See [Know which part is yours](https://opus-domini.github.io/faber/#/project/documentation?id=know-which-part-is-yours).
- `faber update` brings a recorded portal to the release in the same run as the skills. A portal file edited since Faber wrote it is a conflict that stops the update before any write. See [A conflict in the portal](https://opus-domini.github.io/faber/#/guides/upgrades?id=a-conflict-in-the-portal).
- `faber check` holds the portal files to the shipped ones, with the skills: nineteen managed files in a repository with a portal.
- `faber docs eject` takes the portal back. `.faber.json` stops recording the files, none is deleted or changed, and the whole site is yours from then on. See [Take the portal back](https://opus-domini.github.io/faber/#/project/documentation?id=take-the-portal-back).
- `docs/index.html` carries only your choices: the title and the link preview as static HTML, and the name, logo and repository link in `window.$docsify`, where your value wins over the shipped one. `portal.plugins` and `portal.languages` load a plugin of your own and another language for syntax highlighting.
- A style sheet of your own, linked after the theme, sets its variables. One variable, `--accent`, moves every tint of the theme, and `--warn-accent` every wash of a warning.
- `portal.fonts: false` is for a site that may not call Google Fonts. The site then shows a font of the reader's system.
- When Docsify cannot load, the site says so and points to the Markdown files, where it used to stay blank.

### Upgrading

- Install 0.3.0 on every machine and in every CI job that runs `faber` in the repository, then run `faber update` in each repository. The skills did not change in this release, so the update writes `.faber.json` alone.
- In a repository with a portal from an earlier release, choose one of two. To receive the portal from Faber from now on, follow [Hand an earlier portal to Faber](https://opus-domini.github.io/faber/#/guides/upgrades?id=hand-an-earlier-portal-to-faber): rename `docs/index.html`, run `faber docs init`, carry your title, logo and links into the new file and remove the files the earlier release wrote. To keep the site as your own, do nothing: `faber docs check` and `faber docs serve` work as before.
- If you changed `docs/assets/css/theme.css` or a script in `docs/assets/js/`, move that change to a style sheet or a script of your own before you remove the file. A recorded portal file stays as Faber wrote it.

### Documentation

- [ADR 0009](https://opus-domini.github.io/faber/#/internals/adr/0009-portal-ownership) records who owns each part of the portal and the alternatives that were set aside.
- [Living documentation](https://opus-domini.github.io/faber/#/project/documentation) shows where each change to the site goes, and [the manifest reference](https://opus-domini.github.io/faber/#/reference/manifest?id=who-owns-what) lists the nineteen files Faber may own.
- [The CLI reference](https://opus-domini.github.io/faber/#/reference/cli?id=faber-docs) lists what `faber docs init` checks before it writes.

[Installation guide](https://opus-domini.github.io/faber/#/getting-started/installation) · [Tutorial](https://opus-domini.github.io/faber/#/getting-started/quickstart)

## [0.2.0](https://github.com/opus-domini/faber/compare/v0.1.0...v0.2.0) (2026-12-14)

This release gives every thing one word. The unit of work is a spec, and each of its records carries one word in its skill, its command and its file: requirements, research, plan and review.

### Breaking Changes

- The unit of work is a spec: one dated directory under `specs/`. `faber spec new` creates it once, with the draft of its requirements. A slug already in use is refused with the ID of the spec that has it.
- `faber spec list`, `faber spec show` and `faber spec check` are now `faber requirements list`, `show` and `check`. The record is `requirements.md`, its first line is `<!-- faber:requirements v1 -->`, and the skill `faber-specify` is `faber-requirements`.
- `new` on research, plan and review adds the record to a spec that exists. A slug that matches no spec is refused, where it used to start a second directory.
- The JSON of `faber status` names the record `requirements`, where it said `spec`.

### Features

- `faber requirements new` writes the requirements draft for a spec that has none yet, such as one that began with research. See [Start a spec](https://opus-domini.github.io/faber/#/reference/cli?id=start-a-spec).
- `faber update` removes a managed file that the release no longer ships and names it in the preview and in the report. A file edited since Faber installed it is a conflict that stops the update. See [When a release retires a file](https://opus-domini.github.io/faber/#/guides/upgrades?id=when-a-release-retires-a-file).
- `.faber.json` accepts only the files Faber installs: a file of a `faber-*` skill or `specs/README.md`. Every command refuses a manifest that lists another path. See [Who owns what](https://opus-domini.github.io/faber/#/reference/manifest?id=who-owns-what).

### Bug Fixes

- `faber check` passes on an intact harness from an earlier release when the new binary ships a skill that release never had. It reports how many files the update will change and hints at `faber update --dry-run`.
- `faber check` fails when `.faber.json` names the release of the binary and no longer records what that release installed, for example after a skill was deleted together with its entry.

### Upgrading

- Run `faber update` in each repository. It installs `faber-requirements` and removes `faber-specify`.
- Where an agent reads the skills through links, such as `.claude/skills/`, run the link block of [Connect your agent](https://opus-domini.github.io/faber/#/workflow/harness?id=connect-your-agent) again. It drops the link to the retired skill and creates the new one.
- Rename each `spec.md` to `requirements.md` and change its first line to `<!-- faber:requirements v1 -->`. Until then `faber status` shows the requirements of that spec as absent and its plan and review as invalid. Do it before running `faber spec new` or `faber requirements new` for that spec. See [When a release renames a record](https://opus-domini.github.io/faber/#/guides/upgrades?id=when-a-release-renames-a-record).
- In scripts and team notes, `faber spec list`, `show` and `check` become `faber requirements list`, `show` and `check`, and `faber-specify` becomes `faber-requirements`.

### Documentation

- [ADR 0008](https://opus-domini.github.io/faber/#/internals/adr/0008-one-word-per-record) records the vocabulary and amends ADR 0006 and ADR 0007.
- [Specs](https://opus-domini.github.io/faber/#/project/specs) replaces the page about initiatives and shows one criterion across three records.
- The comparison page maps the words other tools use for the same change in [One change, other names](https://opus-domini.github.io/faber/#/getting-started/comparison?id=one-change-other-names).

[Installation guide](https://opus-domini.github.io/faber/#/getting-started/installation) · [Tutorial](https://opus-domini.github.io/faber/#/getting-started/quickstart)

## [0.1.0](https://github.com/opus-domini/faber/compare/v0.0.3...v0.1.0) (2026-12-14)

This release gives each setup command one job. `faber init` adopts a project once, `faber config` holds its settings, `faber work prepare` readies a clone and `faber check` verifies integrity.

### Breaking Changes

- `faber init` runs once. In a project that already uses Faber it writes nothing and exits 1 with `this project already uses Faber`.
- `faber check` reports integrity only. The line with the harness version and the languages is gone, and so are `harness_version` and `project` in its JSON.
- `faber update` reports files and versions. Its text and its JSON no longer carry the languages.

### Features

- `faber config show` prints the languages of `docs/` and `specs/`, and `faber config set` changes them. A change applies to what is written afterwards: existing pages and records keep their language. See [faber config](https://opus-domini.github.io/faber/#/reference/cli?id=faber-config).
- `faber work prepare` makes `.work/` ready in a new clone and restores its `.gitignore` rule. See [Prepare a new clone](https://opus-domini.github.io/faber/#/project/workspace?id=prepare-a-new-clone).
- A documentation site created with `faber docs init` keeps the current page visible in the sidebar on a direct visit. A site that already exists keeps its own files.

### Bug Fixes

- A project that lost the `.gitignore` rule for `.work/` gets it back with `faber work prepare`. The hint used to name `faber init`, which refused the workspace Faber itself had prepared.

### Upgrading

- Run `faber update` in each repository to receive the new skills. They read the documentation language from `faber config show`.
- Where a script or a note ran `faber init` a second time, use `faber config set` to change a language and `faber work prepare` in a new clone.
- A script that read `project` from `faber check --json` reads `faber config show --json` instead.

### Documentation

- The README and the adoption guide point to [Sator](https://opus-domini.github.io/sator/) for a new Go or TypeScript project.

[Installation guide](https://opus-domini.github.io/faber/#/getting-started/installation) · [Tutorial](https://opus-domini.github.io/faber/#/getting-started/quickstart)

## [0.0.3](https://github.com/opus-domini/faber/compare/v0.0.2...v0.0.3) (2026-12-13)

This release gives every command one output layout and moves what was mechanical in the skills into the CLI.

### Features

- Every report has the same parts in the same order: a title, rows in aligned columns, the result and then hints. A record is named once and its lines are cited as `L7`. The [CLI reference](https://opus-domini.github.io/faber/#/reference/cli?id=text-output) describes the layout.
- `faber check` names the installed harness version and the languages of `docs/` and `specs/` under its title, and as `harness_version` and `project` in JSON. It answers from any subdirectory.
- The skills no longer read `.faber.json`. A record is written in the language its draft names, and `faber check` answers the rest. They also lose shell recipes and the rules a check already enforces. [What a skill leaves to the CLI](https://opus-domini.github.io/faber/#/reference/skills?id=what-a-skill-leaves-to-the-cli) lists the boundary.
- A harness older than the binary still passes `faber check`, now with a hint to run `faber update --dry-run`.

### Bug Fixes

- `faber preview check` refuses a preview when Git does not ignore `.work/`, and when its banner still shows the placeholder instead of the source record. A path that does not exist gets a plain message.

### Upgrading

- Run `faber update` in each repository to receive the new skills.
- Text output changed in every command. A script that reads it should use `--json`, whose structure is the same: `faber check --json` only gained two fields.

### Documentation

- The output shown in the README and the guides is now compared with what the commands print, so an example cannot drift from the binary.
- Examples no longer name a Faber version.

[Installation guide](https://opus-domini.github.io/faber/#/getting-started/installation) · [Tutorial](https://opus-domini.github.io/faber/#/getting-started/quickstart)

## [0.0.2](https://github.com/opus-domini/faber/compare/v0.0.1...v0.0.2) (2026-12-13)

This release makes the diagrams readable at normal zoom and gives a plain message for a flag value of the wrong type.

### Features

- A documentation site created with `faber docs init` draws sequence diagrams in the site's colors and at the same text size as its flowcharts. A site that already exists keeps its own theme file.

### Bug Fixes

- A flag value of the wrong type gets a plain message, such as `must be an integer`, instead of a Go parsing error.

### Documentation

- The workflow diagram in the README and on the [documentation home](https://opus-domini.github.io/faber/) is drawn in two rows and stays readable without zooming.
- Seven new diagrams, among them [the review loop](https://opus-domini.github.io/faber/#/workflow/review?id=close-the-loop), [the states of a record](https://opus-domini.github.io/faber/#/reference/cli?id=record-states) and [what a release signature covers](https://opus-domini.github.io/faber/#/internals/releasing?id=verify-a-downloaded-release).

[Installation guide](https://opus-domini.github.io/faber/#/getting-started/installation) · [Tutorial](https://opus-domini.github.io/faber/#/getting-started/quickstart)

## 0.0.1 (2026-12-13)

Faber gives engineers and AI agents a shared workflow for changing software in an existing repository. Keep your own language, build system and tests.

### Features

- Run `faber init` to install eight `faber-*` skills, prepare a private workspace and verify the installation.
- Create and check specifications, research, plans, reviews and architecture decisions with the CLI.
- Record test evidence against acceptance criteria. Resume work with `faber status` and keep earlier findings when reviewing a fix.
- Add an optional documentation site with `faber docs init` and [compare engineering workflows](https://opus-domini.github.io/faber/#/getting-started/comparison).

[Installation guide](https://opus-domini.github.io/faber/#/getting-started/installation) · [Tutorial](https://opus-domini.github.io/faber/#/getting-started/quickstart)
