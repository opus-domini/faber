# Changelog

## [0.4.1](https://github.com/opus-domini/faber/compare/v0.4.0...v0.4.1) (2026-12-15)


### Features

* **portal:** take every color of a diagram from the theme ([ea4f48f](https://github.com/opus-domini/faber/commit/ea4f48fbc169681c1c58e5fd90a199db88c69fb2))


### Bug Fixes

* **portal:** start a quote at its first line ([722d1b5](https://github.com/opus-domini/faber/commit/722d1b5cfd6d7b8711444da242f1183ae1de7fbf))
* **review:** hold the keys of the palette and the values of its table (REV-004, REV-006, REV-007) ([52822ae](https://github.com/opus-domini/faber/commit/52822ae9c0748ca7dcb8372fba5a62bbf0c514d1))
* **review:** keep the text of a diagram light, as its dark fills ask (REV-008) ([294a5c0](https://github.com/opus-domini/faber/commit/294a5c086757fe3eee624d6d9618b0f55a97c1cb))
* **review:** keep the title of a group and the text of a diagram on the theme (REV-001, REV-002) ([0048a97](https://github.com/opus-domini/faber/commit/0048a97c9e677db5c8cbc939ee61ab27a518b3b9))
* **review:** read a color as text, not from a canvas (REV-005) ([c4c6a21](https://github.com/opus-domini/faber/commit/c4c6a2105d854c00a1e4298049027e220d795fb1))
* **review:** record the change of AC-04 and the evidence of the fixes (REV-003) ([96f1103](https://github.com/opus-domini/faber/commit/96f11032657cbfe2251d9b8177da2aa55bb02925))


### Documentation

* **portal:** list the variables that color a diagram ([2ec4cb9](https://github.com/opus-domini/faber/commit/2ec4cb9e66e661f6712a5798e5ac578a9f49a612))
* **spec:** plan the portal diagram palette ([5070a66](https://github.com/opus-domini/faber/commit/5070a663b4319f8b07587993a9f02f36b1ff8195))
* **spec:** record the approval of the diagram palette and correct a count (REV-009) ([7e5182d](https://github.com/opus-domini/faber/commit/7e5182dc8b1654a11444dc365208c2bfa69b739e))
* **spec:** record the checks of the diagram palette ([bb7e52c](https://github.com/opus-domini/faber/commit/bb7e52cee3c2213e0d8db989b8eb2b9af7cd8f5b))
* **spec:** record the publication of latest stable versions ([5074e05](https://github.com/opus-domini/faber/commit/5074e0563b6d51994c57deea7b1e0bb10c8acbfb))
* **spec:** record the re-evaluation and the fix of REV-008 ([ce54779](https://github.com/opus-domini/faber/commit/ce54779fc2a0c71f8ae66d5ed3e7500eb604d95f))
* **spec:** review of the diagram palette ([cd3b405](https://github.com/opus-domini/faber/commit/cd3b4054f6f66ea233494aaedf20df9f8261a2bc))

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
