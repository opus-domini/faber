# Changelog

## [0.4.0](https://github.com/opus-domini/faber/compare/v0.3.1...v0.4.0) (2026-12-15)


### ⚠ BREAKING CHANGES

* **portal:** a flowchart, state or class diagram that names no layout is drawn again by ELK, with straight edges and an edge label on a row or a column of its own. One line of frontmatter keeps dagre for a diagram:
* **portal:** the anchor of a heading follows Docsify 5. It is made from the heading as written and a run of hyphens is no longer joined, so a sign that is taken out between two spaces, such as an em dash or an ampersand, leaves two hyphens: "A — B" was a-b and is a--b. A link to such a heading must be written again. A paragraph of raw HTML with the class tip or warn must take "callout important" or "callout tip" to keep its look.

### Features

* **portal:** move the portal to Docsify 5 ([183a5fb](https://github.com/opus-domini/faber/commit/183a5fb9e0d3646c228f568ba88f054a81497f1d))
* **portal:** move the portal to Mermaid 12 ([b57d864](https://github.com/opus-domini/faber/commit/b57d864a59c9d4a14309599ebbc1c5f14b45f817))


### Bug Fixes

* **review:** keep an advisory that GitHub reviewed under another name (REV-010) ([4d77d07](https://github.com/opus-domini/faber/commit/4d77d07be3a9e0a749f91f20bd4f46e35919c62c))
* **review:** keep the hold of a pin outside the portal through an advisory (REV-009) ([9db813f](https://github.com/opus-domini/faber/commit/9db813f1d1999d45756dfda0ae9d2226ea92ea57))
* **review:** keep the weekly comparison read-only and find its issue by title (REV-007) ([0b73cb1](https://github.com/opus-domini/faber/commit/0b73cb12fab883f564231c9075e811acc2ac0b05))
* **review:** look up the advisories of every pin where they are published (REV-001, REV-004) ([9b79136](https://github.com/opus-domini/faber/commit/9b791360f2a6bcb39200a70f17da53ec3ce77580))
* **review:** move GoReleaser to v2.20.6, which fixes an advisory of v2.20.5 (REV-001) ([9f28149](https://github.com/opus-domini/faber/commit/9f2814977c9b533bc624d87d9d61a1636f666432))
* **review:** name the token when GitHub's anonymous limit runs out (REV-011) ([0aa66ac](https://github.com/opus-domini/faber/commit/0aa66ace5efdf904089ab7694110ede1abd15304))
* **review:** record the evidence of the re-evaluation fixes (REV-009, REV-010, REV-011) ([c8f0f7c](https://github.com/opus-domini/faber/commit/c8f0f7c7dd0a8a4a20be6353f129aeeb3e4073fb))
* **review:** record the review notes and the evidence of AC-08 again (REV-001, REV-006) ([4485536](https://github.com/opus-domini/faber/commit/44855367447b5e2966668de78e19489aea09f52e))
* **review:** refuse a floating reference and a version run into its name (REV-003, REV-008) ([297db60](https://github.com/opus-domini/faber/commit/297db60a2fb2f7d8337d6c79ee3cf8398aee080d))
* **review:** say where advisories come from and what the comparison exits with (REV-001, REV-002, REV-003) ([522e8bb](https://github.com/opus-domini/faber/commit/522e8bbe0f83932dccd7bf1dc7f15e77af1a0e54))
* **review:** test a version on the lower bound of a range (REV-012) ([60ec672](https://github.com/opus-domini/faber/commit/60ec6722fa8183936c3eb78df370ff0c14187365))
* **review:** test that a draft and a prerelease are never the latest (REV-005) ([0cb746e](https://github.com/opus-domini/faber/commit/0cb746ed2e887b6486501bb3996df1af80530e09))


### Build

* **deps:** move goldmark to v2, GoReleaser to v2.20.5 and Cosign to v3.1.6 ([b72a0c3](https://github.com/opus-domini/faber/commit/b72a0c3cc05a77b48399c352a79749cde3ef83a9))
* **versions:** compare every pinned version with its source ([fc41f35](https://github.com/opus-domini/faber/commit/fc41f35f728a1f8dbe67339b0c933938aed35d84))
* **versions:** name every third-party version in one inventory ([582d179](https://github.com/opus-domini/faber/commit/582d17960427ebf85d6eea8deb04094982afd271))


### CI

* **versions:** compare the pins every week and before a release ([3a9db9b](https://github.com/opus-domini/faber/commit/3a9db9b63f9b08e9357e1c50b0397bf76040bcf8))


### Documentation

* record the policy of the latest stable versions ([657bbdc](https://github.com/opus-domini/faber/commit/657bbdc21fe722b7efa40fdae8b0866d8ea5d55e))
* **spec:** record the notes of 0.4.0 in the pull request ([ba0e274](https://github.com/opus-domini/faber/commit/ba0e274f80fc21c739bf5428a1de2b3e7f2a3169))
* **spec:** record the requirements and the plan of the latest stable versions ([d4136b4](https://github.com/opus-domini/faber/commit/d4136b4ebe72525c0e92facdbd21a768d6624512))
* **spec:** record the requirements of the portal diagram palette ([410c40c](https://github.com/opus-domini/faber/commit/410c40cb5bedd8e2706c2d3c73870e9b5acb0a4c))
* **spec:** review of latest stable versions ([ca8c6e0](https://github.com/opus-domini/faber/commit/ca8c6e0ec871021b9affbf710676a0cbafb35693))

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
