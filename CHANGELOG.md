# Changelog

## [0.5.0](https://github.com/opus-domini/faber/compare/v0.4.4...v0.5.0) (2026-12-18)

Follow a spec from its acceptance criteria through each milestone, execution event and review in `faber ui`. Filter the project table, read diagrams and explore scenario examples in the browser.

### ⚠ BREAKING CHANGES

* **Records** — Keep milestones and validation steps in `plan.md`. Move progress and evidence to `execution.md`. Each evaluation in `review.md` has its own ID and a shared Markdown index.
* **Criteria** — In `requirements.md`, replace single-line criteria with titled scenarios, scenario outlines or constraints. Each criterion keeps one ID for traceability and review.
* **Skills** — Use `faber-execution` in place of `faber-implement`.

Run `faber update` to refresh managed files. [Convert earlier records](https://opus-domini.github.io/faber/#/guides/upgrades?id=when-a-release-renames-a-record) separately, then verify each spec with `faber status <id>`.

### Features

* **portal:** render diagrams with Mermaid 13 and link superseding decisions ([54d22f0](https://github.com/opus-domini/faber/commit/54d22f07301d1cad562a2926c117fbb5014a4b50))
* **records:** separate execution and index independent evaluations ([249ae40](https://github.com/opus-domini/faber/commit/249ae40567f8c28160664c4cc9f5dbf0cef0e810))
* **skills:** align the harness and guides with execution records ([829e999](https://github.com/opus-domini/faber/commit/829e9999dd298e47c2651810f78ae88899b7de22))
* **spec:** require structured acceptance criteria and expose them to the UI ([fa64100](https://github.com/opus-domini/faber/commit/fa641009ae8fd2e574db5ed622584a0321dd830d))
* **ui:** add a reusable keyboard-accessible select ([d2dcd8f](https://github.com/opus-domini/faber/commit/d2dcd8ff28cffed59f498394bbc2ea9f4d803dbf))
* **ui:** drive spec filtering, sorting and pagination from the URL ([a855c77](https://github.com/opus-domini/faber/commit/a855c77c6d5a336aae3503f188f9a74d20e82b1f))
* **ui:** expose the current branch or detached commit in project metadata ([903f28f](https://github.com/opus-domini/faber/commit/903f28f78041664d6811e9040f2c9043c28c8c88))
* **ui:** follow execution events and review decisions across records ([ff311ee](https://github.com/opus-domini/faber/commit/ff311ee4288a834d685f2efcec0046425279cd96))
* **ui:** improve record typography and track the current section ([1c3007f](https://github.com/opus-domini/faber/commit/1c3007f237f41e4ff850dad2a8b894ec75501209))
* **ui:** render Mermaid diagrams locally in spec records ([8fcc86c](https://github.com/opus-domini/faber/commit/8fcc86c6ed2aca6b066d0b9a9425e3d082fb89db))
* **ui:** render structured criteria and explore scenario examples ([62067c2](https://github.com/opus-domini/faber/commit/62067c21b3cff5a8a677b07738e2552117e7624b))
* **ui:** replace the spec list with a responsive table ([77f5214](https://github.com/opus-domini/faber/commit/77f5214ea1b75c4ba2e7d00af0125d31544aa320))
* **ui:** standardize pills and localize status labels ([8295c7c](https://github.com/opus-domini/faber/commit/8295c7c9522a037714b67f17e5241c3b927d7595))
* **ui:** unify the project header and add configurable auto-refresh ([553a917](https://github.com/opus-domini/faber/commit/553a91723bb1bbdb018746c6ddf7e99f6a10b9f6))


### Bug Fixes

* **harness:** align skills and guides with record validation ([b98df9f](https://github.com/opus-domini/faber/commit/b98df9f4669eecb368baeaa5ad9a78d23f8b016d))
* **records:** recheck dependencies before publishing drafts and edits ([c2023be](https://github.com/opus-domini/faber/commit/c2023beaf98ab3ecfd8ac46c9680016895c3920d))
* **records:** validate review proofs and preserve execution evidence ([4d0fa17](https://github.com/opus-domini/faber/commit/4d0fa17cbe2f348ffe1fe6a5338449c1323c15ca))
* **spec:** detect orphaned criteria and validate outline parameters ([bee26db](https://github.com/opus-domini/faber/commit/bee26db8ce460677e6a11e1d26882fe078863707))
* **specs:** restore historical evidence order, scope and traceability ([86bbf35](https://github.com/opus-domini/faber/commit/86bbf35bd0c822c47b83b2e85bb205da8dd70e1d))
* **specs:** restore required cases and outcomes in historical criteria ([c0deb70](https://github.com/opus-domini/faber/commit/c0deb7076bb1663c4a1708322ebc6dc24136d37c))
* **ui:** announce active filters and restore focus across breakpoints ([ada0c7b](https://github.com/opus-domini/faber/commit/ada0c7b4d29c3e5c04fbdf44ed58794cddaa6e8d))
* **ui:** keep redirect notices within their own history entry ([b52db51](https://github.com/opus-domini/faber/commit/b52db514ea01f2fb8081182c7ede19a049992f40))
* **ui:** keep review status, progress and navigation faithful to the records ([e5ed64a](https://github.com/opus-domini/faber/commit/e5ed64accde2cb53dc7620696361dc55e6ff6da8))
* **ui:** keep reviews navigable when a finding link is stale ([8d5e2fe](https://github.com/opus-domini/faber/commit/8d5e2fe8fc5209fde6bb69c2c881586ee793e7d1))
* **ui:** keep the active theme across pages when storage refuses writes ([ef9fe5a](https://github.com/opus-domini/faber/commit/ef9fe5ab39826e8f93c946fde70c86c5d7884aa8))
* **ui:** preserve criterion links, reading position and example focus ([4036fda](https://github.com/opus-domini/faber/commit/4036fda21a3cb62b35406e2824a1629520699c84))
* **ui:** show pending re-evaluations beside the latest verdict ([77c7891](https://github.com/opus-domini/faber/commit/77c78919e7a4a773f0ea88fa716fd5bf6bf7d61f))


### Performance

* **ui:** embed and serve compressed JavaScript assets ([85dc9ef](https://github.com/opus-domini/faber/commit/85dc9efbb1b88de56604781e74145fd1a791a657))


### Refactors

* **specs:** convert historical criteria and refresh execution baselines ([4ac8446](https://github.com/opus-domini/faber/commit/4ac8446b06875f507cdb8f240a77ccbea61802c7))
* **ui:** define semantic tokens for themes, type and layout ([d90c4a0](https://github.com/opus-domini/faber/commit/d90c4a0e25b15e502241e89bd762decf7ac162e9))
* **ui:** group core modules by responsibility and update bundle tooling ([0a648ab](https://github.com/opus-domini/faber/commit/0a648aba65a6c46f30475dfd5ee46e0cb8bbe099))
* **ui:** isolate record navigation and keep scroll local to each reader ([7eab15f](https://github.com/opus-domini/faber/commit/7eab15f4496a2e00a993d64016c42bb056add60d))
* **ui:** reuse list detail panels, status chips and progress meters ([0cdbcaf](https://github.com/opus-domini/faber/commit/0cdbcafd8fc950ed8226dde3d0ba34ed5cebe038))
* **ui:** scope list memory and scroll restoration to one interface ([9a1e267](https://github.com/opus-domini/faber/commit/9a1e267236e2762d2c796d40d31f23d05694abff))
* **ui:** separate overview panels, trace steps and evidence filters ([4537984](https://github.com/opus-domini/faber/commit/453798429ca79bc1b16160823cf15bcc55654c99))
* **ui:** separate presentation, route loaders and spec composition ([f42ba49](https://github.com/opus-domini/faber/commit/f42ba496398f1be7d84e97c8c3467ad172203ed2))
* **ui:** share project and spec readings at route boundaries ([c8c52a6](https://github.com/opus-domini/faber/commit/c8c52a62a7cf2d92bfd30ffaeff6aae1860b2941))
* **ui:** share select controls across spec filters and pagination ([88b09f4](https://github.com/opus-domini/faber/commit/88b09f45eeea2b6c18dd38be6b1c8229e73922ce))
* **ui:** split plan sections and test milestone selection independently ([7db6a92](https://github.com/opus-domini/faber/commit/7db6a92be8b961d021f1a84ef3e60e1512be9bf1))


### Documentation

* **comparison:** update workflow comparisons and product filters ([a136357](https://github.com/opus-domini/faber/commit/a136357bc74ef654f22b365caf0337531f6ed8a4))
* **specs:** convert the ten recorded initiatives and preserve review history ([78b4e95](https://github.com/opus-domini/faber/commit/78b4e951044301a793da1691e23faeb91a2282bb))
* **ui:** explain spec table filters and review status ([91006fa](https://github.com/opus-domini/faber/commit/91006fafc000eae635db59ffcf9980be08842913))
* **ui:** walk through a spec and align the guides with the record lifecycle ([ad367d7](https://github.com/opus-domini/faber/commit/ad367d724353e474d288ea842cedc2b3efd93095))
* **workflow:** teach structured criteria in the harness and reference ([ae74b3c](https://github.com/opus-domini/faber/commit/ae74b3cb46d9c4da79a0231af12b6f0c31ca88eb))

## [0.4.4](https://github.com/opus-domini/faber/compare/v0.4.3...v0.4.4) (2026-12-16)

This release fits `faber ui` to a desk, from 1024 to 1920 px, with specs at the length of real ones. A phone reads as before.

### Bug Fixes

* **ui:** a record reads whole on a desk: code breaks only at a space or after a slash, never at a hyphen; a block of code carries its line and is as wide as the prose beside it, which keeps a measure of 72 characters; a checklist shows its boxes, which no reader can change; and a wide table shows a shadow where it scrolls ([3e03263](https://github.com/opus-domini/faber/commit/3e03263e9d3cc253dd28a28bbd26cc4e202b1a14), [753da0c](https://github.com/opus-domini/faber/commit/753da0cd7d590733c9bcbc8afee4cc62834c7189), [bbcdd1a](https://github.com/opus-domini/faber/commit/bbcdd1a40a19e9c7f7c9fcfbf0602792c9488151))
* **ui:** on a desk, a view whose address chooses nothing opens its first row beside the list, in sight: the first open item of the milestone, the first criterion that does not pass, the latest entry ([753da0c](https://github.com/opus-domini/faber/commit/753da0cd7d590733c9bcbc8afee4cc62834c7189), [68010fe](https://github.com/opus-domini/faber/commit/68010fe541092cbdcec607855c32568f4833eced))
* **ui:** down a long record, its head stays right under the tabs, and a switch between the rendered record and its source keeps the place of the reader ([8f34edc](https://github.com/opus-domini/faber/commit/8f34edc04a8b29b1e059fd21cf52933b10d430dc), [dd86294](https://github.com/opus-domini/faber/commit/dd86294948b5a4a0bdaded8619e45d3253ae7559))
* **ui:** the Plan sets its index beside the checklist and the detail only where each keeps 420 px, brings the chosen milestone into sight, and under a filter says how many rows a group shows apart from how many are marked ([0fdf6d9](https://github.com/opus-domini/faber/commit/0fdf6d90964755d11ca58e2b96a2692e06e846cf), [68010fe](https://github.com/opus-domini/faber/commit/68010fe541092cbdcec607855c32568f4833eced), [986d0dc](https://github.com/opus-domini/faber/commit/986d0dce1d45dfa1efa8b31d701375d5ba4f5561))
* **ui:** the Trace shows the lists of an item and of a judgement, and opens an earlier judgement at three lines ([753da0c](https://github.com/opus-domini/faber/commit/753da0cd7d590733c9bcbc8afee4cc62834c7189))
* **ui:** the Evidence gives the whole entry the wider column from 1160 px, in the type of the records, and a filter keeps the chosen entry only while the list still holds it ([753da0c](https://github.com/opus-domini/faber/commit/753da0cd7d590733c9bcbc8afee4cc62834c7189), [bbcdd1a](https://github.com/opus-domini/faber/commit/bbcdd1a40a19e9c7f7c9fcfbf0602792c9488151))
* **ui:** the Review lines up its two groups of findings on one grid and shows the decision a later evaluation wrote. A finding that the address names opens under the heading of its group; at an evaluation that neither holds it open nor resolves it, the Review says so and leads to the evaluation that raised it ([753da0c](https://github.com/opus-domini/faber/commit/753da0cd7d590733c9bcbc8afee4cc62834c7189), [1afc13d](https://github.com/opus-domini/faber/commit/1afc13de5d509b9d1d66f42d2e918be37f47d73f))
* **ui:** the spec bar keeps its title and wraps its indicators, a row of a list shows up to three whole lines and the detail all of the text, every list marks a chosen row the same way, and the list of specs calls a spec unrecognized only when every record it holds is ([753da0c](https://github.com/opus-domini/faber/commit/753da0cd7d590733c9bcbc8afee4cc62834c7189), [15c2a36](https://github.com/opus-domini/faber/commit/15c2a364619c52be107d598e13b05d0c68319fce))
* **ui:** in a project that reads in Portuguese, the state Faber gives each record is a word of the interface and a count of one takes the singular. A verdict, a result or a decision that a record writes stays as written ([a7cb5d9](https://github.com/opus-domini/faber/commit/a7cb5d923d0e6e2fc8360515753da270bd1e0c46), [4c40e33](https://github.com/opus-domini/faber/commit/4c40e33538b8cc8a0c1b96935b6232bc1de68b82))


### Documentation

* **cli:** say what `faber ui` opens on a desk and in the list ([83b5266](https://github.com/opus-domini/faber/commit/83b526619bde96890ccec62cfe4d0175671a0ef6))

## [0.4.3](https://github.com/opus-domini/faber/compare/v0.4.2...v0.4.3) (2026-12-16)


### Features

* **ui:** `faber ui` serves the specs of a project as an interface in the browser, on `127.0.0.1` alone. It lists the specs, and for each one it shows an Overview, the Plan with each item and its history, the Trace from requirement to evidence, the Evidence, the Review and the records as written, with their sources. Each page reads the records as they are on disk, and the server writes nothing. The binary carries the interface, which loads nothing from the network ([f14c8c9](https://github.com/opus-domini/faber/commit/f14c8c9dbfe9aff6a5a9abef86a47548ad7d2b77), [ae6dd65](https://github.com/opus-domini/faber/commit/ae6dd6523c82be1625f82b55c73549bab57fe81d), [58d69eb](https://github.com/opus-domini/faber/commit/58d69ebb60050fb45fb2e0b2708ce78ca0c9a7a9), [b179f35](https://github.com/opus-domini/faber/commit/b179f35265a63183874a3ed65ba20be1a0e36f9d), [e9c18c7](https://github.com/opus-domini/faber/commit/e9c18c71988465eb224df25e56825408991b4512))
* **ui:** every choice is part of the address, so a copied address opens what was on the screen and Back undoes the choice. An address that names nothing opens the nearest view and says what it did not find. The labels follow the specs language (English or Brazilian Portuguese), the theme follows the system or the light or dark one chosen, and the interface works from the keyboard and fits a phone ([e7fb2e7](https://github.com/opus-domini/faber/commit/e7fb2e7308890c1a281fc24ad21fb1196405b5d5))
* **skills:** `faber-preview` opens a whole spec in `faber ui` ([f14c8c9](https://github.com/opus-domini/faber/commit/f14c8c9dbfe9aff6a5a9abef86a47548ad7d2b77))


### Bug Fixes

* **portal:** `faber docs serve` answers only a request for `127.0.0.1` or `localhost` on its own port, and only reads, so a page of another site cannot reach it through a name of its own ([c5b6f0f](https://github.com/opus-domini/faber/commit/c5b6f0f6e43f81524555955b1b13482cccb64a1d))
* **release:** every archive carries `THIRD_PARTY_NOTICES`, the license files of the Go standard library and of each Go module the binary links ([04b41a6](https://github.com/opus-domini/faber/commit/04b41a6951a89f491311e61b36e598a069194b5e), [0e88549](https://github.com/opus-domini/faber/commit/0e88549fa8bffc6f38e830be30a98358bb005f37))
* **spec:** `faber plan record` writes a middle dot in a phase or a revision as `&#183;`, so the fields of an evidence line stay apart ([43042fd](https://github.com/opus-domini/faber/commit/43042fd6212b573326fbb1aabd97966bb7fd0cdf))
* **safefs:** a write waits for another writer to finish before it fails ([0645395](https://github.com/opus-domini/faber/commit/06453958d781345add21f195c177dd99a8f3d5f0))


### Refactors

* **spec:** expose inspected passages and verify workspace ownership ([63c4a45](https://github.com/opus-domini/faber/commit/63c4a45f0e383b555c02f8a9ec7bb99bde3d1dd3))


### Build

* **deps:** move golangci-lint to v2.16.0 ([2d799c5](https://github.com/opus-domini/faber/commit/2d799c57ce501a7d1133412566dd900b1df39f6e))
* **deps:** move govulncheck to v1.11.0 ([3d1ac0f](https://github.com/opus-domini/faber/commit/3d1ac0f3e6c13acd78602edeff00a8200f749a92))
* **deps:** move release-please-action to v5.0.3 ([1d8e565](https://github.com/opus-domini/faber/commit/1d8e565ad690eabfca191901933849dd2a960f90))
* **ui:** build the interface with Vite+ and pin its supply chain: exact versions, the lockfile, and an SBOM of the interface on each release ([08b839d](https://github.com/opus-domini/faber/commit/08b839d8878f5557ed37aa7b24ff3e2cb90cb501))


### CI

* install agent-browser without its install script ([1935604](https://github.com/opus-domini/faber/commit/1935604354694e1f5bad50754639fb4c897aaadc))
* read the interface in a browser on every pull request, in the stable Chrome of the day ([08b839d](https://github.com/opus-domini/faber/commit/08b839d8878f5557ed37aa7b24ff3e2cb90cb501), [09f4baa](https://github.com/opus-domini/faber/commit/09f4baa571ae366d981ab182fa8e98e5a41ce4ae))


### Documentation

* follow a spec in the interface of `faber ui` ([4b220c9](https://github.com/opus-domini/faber/commit/4b220c9a8df1a0311dff05d24a467932a4d77e6a), [b9eb8b5](https://github.com/opus-domini/faber/commit/b9eb8b57d3b8488d86ce5986dc1874ca4d2ee1b5))
* **adr:** ADR 0012 serves the specs in an interface on loopback ([f14c8c9](https://github.com/opus-domini/faber/commit/f14c8c9dbfe9aff6a5a9abef86a47548ad7d2b77))
* **releasing:** name the two checks the ruleset requires ([164d559](https://github.com/opus-domini/faber/commit/164d5592e535284fed2424513110aebe2e2bf552))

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
