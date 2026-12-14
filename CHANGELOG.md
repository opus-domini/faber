# Changelog

## [0.3.0](https://github.com/opus-domini/faber/compare/v0.2.0...v0.3.0) (2026-12-14)


### ⚠ BREAKING CHANGES

* **portal:** .faber.json is written with schema_version 4. A binary of 0.2.0 or earlier refuses it and asks for an upgrade, so everyone who works on the repository needs the new release once one of them has run faber update. faber docs init no longer accepts a docs/index.html it did not write: a site created by 0.0.1 through 0.2.0 is handed over by the steps in the upgrade guide. In faber update --json, the reason "no longer part of the harness" is now "no longer shipped" and "new managed harness file" is "new managed file". faber docs init --json gains the field recorded.

### Features

* **portal:** add faber docs eject to hand the portal back ([b76af76](https://github.com/opus-domini/faber/commit/b76af76c8558f8329059ef9617651920e557052f))
* **portal:** divide the site between the team's page and Faber's files ([4efc347](https://github.com/opus-domini/faber/commit/4efc347ee890b71dac40c9afc72501d564baf1fa))
* **portal:** record the portal in the manifest ([1bbbc7c](https://github.com/opus-domini/faber/commit/1bbbc7c723584c0691e06897482210ae5b12d0ea))
* **portal:** request the web fonts from the loader and let a team turn them off (REV-008) ([c40abec](https://github.com/opus-domini/faber/commit/c40abec2f73989dce61ceafae585c9a93500ae3f))
* **update:** keep a recorded portal current ([a2d22da](https://github.com/opus-domini/faber/commit/a2d22da9744efde009de404daeff9e3bf4ec1ab0))


### Bug Fixes

* **portal:** mix every tint of the accent from the one variable a team sets ([f775dcb](https://github.com/opus-domini/faber/commit/f775dcbfc43d4efe07ab9f54c27d4e6a56f6459e))
* **review:** allow a literal of the palette only where the palette is declared (REV-015) ([b2515ac](https://github.com/opus-domini/faber/commit/b2515ac70581d6c2686d8a76b10f762eb7d6338e))
* **review:** hold every spelling of a tint to its variable and mix the warning color too (REV-013, REV-014) ([f995076](https://github.com/opus-domini/faber/commit/f995076640656c69c06dbd942753fa83832a21a7))
* **review:** hold the portal commands to the version rule and check every destination first (REV-002, REV-003, REV-005) ([be79c78](https://github.com/opus-domini/faber/commit/be79c78c0d805dab00c9734cd4654b845c043f12))
* **review:** name docs/index.html, reserve the portal directory and reconcile the records (REV-004, REV-006, REV-007) ([4001f9b](https://github.com/opus-domini/faber/commit/4001f9b364a571ffe5227a2b27c70582b2ce29a2))
* **review:** prove the loader's wait with a script that arrives late (REV-001, REV-008) ([a7a7eae](https://github.com/opus-domini/faber/commit/a7a7eae24704df9dc9d0e54677fc1f1eb5563f02))
* **review:** prove the three ways out of the wait for the fonts (REV-011) ([50ce535](https://github.com/opus-domini/faber/commit/50ce53536db83c894624087ceaafdad0d3edfb40))
* **review:** prove the version rule of each portal command with a binary of every release (REV-009, REV-010) ([651e43b](https://github.com/opus-domini/faber/commit/651e43bb3495d242ff27e11ebbb80e93302a73c6))


### Documentation

* **portal:** teach the two owners and record this repository's portal ([430d28c](https://github.com/opus-domini/faber/commit/430d28c6b1cf6b713864a1641f494a39baeb5d07))
* **spec:** close the portal plan and keep the independent review ([443641d](https://github.com/opus-domini/faber/commit/443641d84c93b59350e89cf5c4f551836dd8ff25))
* **spec:** record the last revisions of the portal plan and their re-evaluations ([64fbf41](https://github.com/opus-domini/faber/commit/64fbf4186cb3a96dbf0200e3d794c9a3b0b75614))
* **spec:** record the published site of the portal ([ca9fc7c](https://github.com/opus-domini/faber/commit/ca9fc7c731e0353b09ebee0e2bc4a547d9d71a47))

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
