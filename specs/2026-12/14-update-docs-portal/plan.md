<!-- faber:plan v5 -->
# Implementation plan — update docs portal

> Record · en · `specs/2026-12/14-update-docs-portal/plan.md`
> Requirements: `specs/2026-12/14-update-docs-portal/requirements.md`
> Execution: [checklist and history](execution.md), separated on 2026-12-17. Earlier line references refer to the plan at `75cf984`.

## 1. Executive Summary and Target State

The portal has two owners, and the tree shows which is which. Everything under `docs/assets/faber/` is Faber's: the manifest records it, `faber update` keeps it current and `faber check` verifies it. Everything else under `docs/` is the team's, `docs/index.html` included.

| Path | Owner | Written by |
|---|---|---|
| `docs/assets/faber/theme.css`, `portal.js` and the six scripts that exist today | Faber. Recorded in the manifest. | `faber docs init`, then `faber update` |
| `docs/index.html` | The team. Holds the customization. | `faber docs init`, once |
| `docs/README.md`, `docs/_sidebar.md`, `docs/_404.md`, `docs/internals/adr/README.md`, `docs/.nojekyll` | The team | `faber docs init`, once |

`docs/index.html` shrinks to what a team chooses: the title, the description, the icon, the social preview, the site name, the repository link, the logo, its own style sheets and two lists of its own scripts. One script tag loads `docs/assets/faber/portal.js`, which carries everything a release may change: the Docsify settings, the labels in both languages, the versions and integrity hashes of the libraries, and the order in which the scripts load.

`faber docs init` creates both parts and records the first. `faber update` then treats the recorded files as it treats the skills. `faber docs eject` removes them from the manifest and leaves the files. A site that the manifest does not record is never touched.

## 2. Architectural Decisions and Boundaries

### Decisions

#### DEC-07

**One directory is the boundary.**

- Affects NFR-02
- **Origin** Historical
- **Decided by** Unrecorded
- **Date** Unrecorded

`Managed` in `internal/manifest` accepts a file directly inside `docs/assets/faber/`, as it accepts a file of a skill named `faber-*`. The rule is a prefix, so a file that a later release retires is still a path the manifest may record and the update may remove. A fixed list was rejected: `internal/manifest` may not import `internal/templates`, and a list would forget retired files. The directory name is reserved, and the documentation says so beside the rule for image topics.

#### DEC-08

**The team's page is a starter file.**

- **Origin** Historical
- **Decided by** Unrecorded
- **Date** Unrecorded

A marked block inside a managed `docs/index.html` was rejected, because the file would no longer have one digest. A settings file rendered into the page was rejected, because it adds a second configuration format and an update that renders. A title set by script was rejected by NFR-04.

#### DEC-09

**The loader replaces the script tags.**

- Affects FR-08
- **Origin** Historical
- **Decided by** Unrecorded
- **Date** Unrecorded

`portal.js` reads `window.$docsify` as the team wrote it and puts the shipped settings under it, so a team value wins and a nested group such as `search` is merged key by key. It picks the labels from the `lang` attribute of the page, adds the skip link, and queues the scripts in this order: the portal's plugins, the team's plugins, Docsify, the shipped Prism languages, the team's languages. Remote scripts keep their integrity hashes. The two lists of the team live in `window.$docsify.portal`, as `plugins` and `languages`, where an entry is a path or a pair of `src` and `integrity`.

**Original font design.** The plan put the fonts in `theme.css` as an `@import`. The owner later added the switch in [AMD-02](requirements.md#amd-02). That amendment replaced the font part of this design. The loader took over the request in `ee62645`.

#### DEC-10

**The first page waits for the queue.**

- **Origin** Historical
- **Decided by** Unrecorded
- **Date** Unrecorded

Scripts added by a script do not hold back Docsify, which starts as soon as it loads. A prototype showed the result: a code block in a team language rendered without highlighting on every load. The loader therefore registers the first plugin, whose `beforeEach` releases the page when every queued script has loaded or failed. `document.write` would restore the old blocking order and was rejected: browsers warn about it and may skip it on slow connections.

The prototype ran on 2026-12-14 against a copy of this repository's `docs/`. `make test-mermaid`, `make test-adr` and `make test-comparison` passed. Screenshots of three pages at 1440 px equaled the current site pixel for pixel, and two pages with diagrams differed by three pixels, the same noise two runs of the current site show. A second copy in `pt-BR` with an accent override, its own plugin and one extra language with an integrity hash showed all of them on five loads in a row, with no page error.

#### DEC-11

**Portal files are static.**

- **Origin** Historical
- **Decided by** Unrecorded
- **Date** Unrecorded

They are the same bytes for every repository and every docs language, which is stronger than NFR-03 asks. The directory name and the language reach only the team's page, at creation.

#### DEC-12

**The manifest schema becomes 4, with the same fields.**

- **Origin** Historical
- **Decided by** Unrecorded
- **Date** Unrecorded

The published 0.2.0 binary answers a schema 3 manifest that records a portal path with "outside the files Faber installs" and a hint to repair the file. It answers schema 4 with "upgrade faber first". The decoder reads 3 and 4 and writes 4, so an update from any release still works.

#### DEC-13

**`internal/updater` owns every write of `managed_files`.**

- **Origin** Historical
- **Decided by** Unrecorded
- **Date** Unrecorded

It gains two operations beside the update: recording the portal and ejecting it. The set of files a binary ships for a repository is the harness, plus the portal when the manifest records a portal path. `internal/audit` applies the same rule, so `faber check` neither demands a portal from a repository without one nor ignores a recorded one. Ejecting cannot reuse the code for retired files, which deletes them.

#### DEC-14

**`faber docs init` is two plans and then two writes.**

- **Origin** Historical
- **Decided by** Unrecorded
- **Date** Unrecorded

`internal/cli` asks `internal/portal` for the starter files and `internal/updater` for the portal files, and writes nothing unless both plans are clean. It then writes the portal files with the manifest, and the starter files last. It refuses when the manifest names another release than the binary, and it refuses a `docs/index.html` that differs from the default page while the manifest records no portal. That refusal carries the steps of FR-10.

#### DEC-15

**No starter style sheet.**

- **Origin** Historical
- **Decided by** Unrecorded
- **Date** Unrecorded

A team links its own after the theme. A file that exists only to be edited would return every time someone deleted it.

No package gains an import, so `.golangci.yml` keeps its lists.

## 3. Impact on docs and ADRs

A new decision record, ADR 0009, states the boundary and why the page belongs to the team. ADR 0002 keeps its text: the rule it describes now reaches the portal.

`docs/project/documentation.md` loses "The files become yours" and gains the two owners, the table of what to edit for each choice, and the way out. `docs/reference/manifest.md` gains schema 4 and the portal rows of the managed-file table. `docs/reference/cli.md` changes the rows of `faber update` and `faber docs init` and gains `faber docs eject`. `docs/guides/upgrades.md` gains the steps for a portal created by 0.0.1 through 0.2.0. `AGENTS.md` describes the new duties of `internal/manifest`, `internal/updater` and `internal/portal`, the new contract test and `make test-portal`. The records guide and the skills do not change.

## 4. Execution Strategy and Ordering

The owner approved this design on 2026-12-14, chose the name `docs/assets/faber/` and authorized one local commit per milestone. Pushing, the pull request and the release wait for a separate decision. Work on `feat/update-docs-portal`, one diff per milestone. Run focused tests with `scripts/go-test-nonempty.sh`, and `make ci-fast` at the close of each milestone.

Divide the page first, in the shipped portal and in this repository's own `docs/` at once, because `TestDocsAssetsSync` holds the two together and the browser checks run on this repository. Record the portal next, then let the update reach it, then add the way out. Move this repository's own manifest and write the documentation last, when every command it shows exists.

The browser checks need a local docs server and `agent-browser`, and stay outside `make ci-fast`. Two criteria name the published 0.2.0 binary. They are checked by hand with the release archive under `.work/tmp/`, and the result is recorded in the closing item.

## 5. Implementation Milestones

### M01: Divide the page between the team and Faber

#### M01 Tasks

- M01.TASK01: Separate shipped assets from team-owned portal files.

  Move the shipped style sheet and scripts to `docs/assets/faber/`, add `portal.js` with the settings, the labels, the queue and the wait, and reduce the shipped `docs/index.html` to the team's page. Split `PortalFiles` into the starter files and the portal files.

- M01.TASK02: Move this repository's site to the same layout.

  Move this repository's own `docs/` to the same layout with its customization, and point `TestDocsAssetsSync` at the new directory.

- M01.TASK03: Add an end-to-end browser check for a new portal.

  Add `scripts/test-portal.sh` and `make test-portal`: create a portal in a temporary repository, customize it, serve it and drive it with `agent-browser`.

#### M01 Validations

- M01.VAL01 (AC-06): Verify the starter site and its customization in a browser.

  Run `make test-portal`. The page shows the title, the repository link, the logo and the accent color, runs the team's plugin and highlights the team's language on a first load. Remove the wait from the loader and confirm the language check fails.

- M01.VAL02 (AC-07): Check that page metadata works without JavaScript.

  Run `TestTeamPageCarriesStaticMetadata`: the rendered page holds the title, the description, the icon and the social preview as text, and no shipped setting.

- M01.VAL03 (AC-12): Ensure shipped files are identical across projects.

  Run `TestPortalFilesAreTheSameEverywhere`: two directory names and two docs languages yield the same portal files and different pages.

- M01.VAL04 (AC-15): Check diagrams, decision navigation and workflow comparison.

  Run `make test-mermaid`, `make test-adr` and `make test-comparison` against this repository, and compare five pages with the published site at 1440 px.

#### M01 Closure criteria

- M01.CLOSE01: Run `make ci-fast` and read the team's page of a new portal line by line.

### M02: Record the portal

#### M02 Tasks

- M02.TASK01: Raise the manifest to schema 4, read schema 3, and let `Managed` accept a file directly inside `docs/assets/faber/`.
- M02.TASK02: Record managed portal files when initializing documentation.

  Make `faber docs init` plan both parts, record the portal files through `internal/updater` and write the starter files last. Refuse another release, and refuse an unrecorded page that differs, with the steps to hand the portal over.

- M02.TASK03: Let `internal/audit` add the portal files to what it expects when the manifest records a portal path.

#### M02 Validations

- M02.VAL01 (AC-01): Verify the manifest of a newly initialized portal.

  Run `TestDocsInitRecordsThePortal`: every portal file is recorded, no starter file is, and `faber check` counts them. A dry run and a real run name the same files.

- M02.VAL02 (AC-05): Detect edited portal files against the recorded baseline.

  Run `TestCheckHoldsThePortalToItsBaseline`: an edited portal file and a deleted one each fail and are named, and a repository without a portal passes with its eleven files.

- M02.VAL03 (AC-10): Protect starter files and recover missing ones.

  Run `TestStarterFilesBelongToTheTeam` and `TestPortalRecovery`: a deleted page returns with its defaults and no existing file changes.

- M02.VAL04 (AC-14): Test the previous binary against the new manifest.

  Run the published 0.2.0 binary against a manifest written by this build, for `update` and for `check`: no file changes and the message asks for an upgrade. Run `TestManifestReadsThePreviousSchema`: this build reads schema 3, writes it back as 4 and asks for an upgrade on 5.

- M02.VAL05 (AC-08): Enforce the portal's managed path boundary.

  Run `TestManagedNamespace`: a path in a directory below `docs/assets/faber/` or beside it is refused by every command that reads the manifest, with and without `--force`.

#### M02 Closure criteria

- M02.CLOSE01: Run `make ci-fast`, create a portal in an empty repository and read the report of `faber docs init` as a newcomer would.

### M03: Let the update reach the portal

#### M03 Tasks

- M03.TASK01: Include recorded portal files in the update plan.

  Add the portal files to the plan of `faber update` when the manifest records a portal path, through the code that plans the skills. Name them in the report beside the skills.

- M03.TASK02: Cover recorded portals in the upgrade suite.

  Extend `scripts/test-upgrade.sh` with a repository that has a recorded portal: an older portal file, a conflict, `--force`, and a site the manifest does not record.

#### M03 Validations

- M03.VAL01 (AC-02): Update a recorded portal from an earlier version.

  Run `TestUpdateKeepsARecordedPortalCurrent`: an older portal file is listed by the dry run, replaced by the update and left alone by a second run. A missing one is restored and a retired one removed.

- M03.VAL02 (AC-03, AC-04): Refuse the whole update on a single portal conflict.

  Run `TestPortalConflictStopsTheWholeUpdate`: one byte appended to a portal file stops the update of a skill, and `--force` replaces both. Plan the files one at a time and confirm the test fails.

- M03.VAL03 (AC-06, AC-08): Preserve every team-owned file during updates.

  Run `TestUpdateLeavesTheTeamsFilesAlone`: the customized page, the starter files and an unrecorded site keep their bytes with and without `--force`.

- M03.VAL04 (AC-11): Run `TestUpdateRefusesASymlinkedPortalFile`: nothing is written and the link's target keeps its bytes.
- M03.VAL05 (AC-12): Run `TestUpdateIgnoresTheDirectoryName`: the same repository under two names reports nothing to update.

#### M03 Closure criteria

- M03.CLOSE01: Run `make test-upgrade` and `make ci-fast`.

### M04: Hand the portal back

#### M04 Tasks

- M04.TASK01: Add a command to return the portal to the team.

  Add `faber docs eject` with `--dry-run` and `--json`. It removes the portal paths from the manifest, writes no other file and refuses a repository that records no portal.

#### M04 Validations

- M04.VAL01 (AC-13): Verify that ejecting leaves the site intact and untracked by Faber.

  Run `TestEjectHandsThePortalBack`: the manifest records no portal file, every file under `docs/` keeps its bytes, an edit to a former portal file passes `faber check`, and an update writes nothing under `docs/`. Remove a portal file through the code for retired files and confirm the test fails.

#### M04 Closure criteria

- M04.CLOSE01: Run `make ci-fast` and read the help of `faber docs` and of its two commands that write, `init` and `eject`.

### M05: Move this repository and teach the rule

#### M05 Tasks

- M05.TASK01: Adopt the new portal layout in this repository.

  Record this repository's own portal with `faber docs init`, by the steps the upgrade guide gives. Replace `TestDocsAssetsSync` with the test that holds every managed file of this repository to the shipped one.

- M05.TASK02: Write ADR 0009 and update the documentation page, the manifest reference, the CLI reference, the upgrade guide and `AGENTS.md`.

#### M05 Validations

- M05.VAL01 (AC-09): Verify the upgrade path for customized 0.2.0 sites.

  Create a portal with the published 0.2.0 binary and change its title. Run this build's `faber update`, then `faber docs init`, then the steps of the upgrade guide. Record that the skills moved, that nothing under `docs/` changed before the steps, and that `faber check` passes and the page shows the title after them.

- M05.VAL02 (AC-15): Check this repository against the embedded assets.

  Run `make self-check` and `TestOwnManagedFilesAreTheShippedOnes`. Edit one portal file of this repository and confirm both fail. Run the three browser checks and compare the customization of the site before and after.

- M05.VAL03 (AC-16): Check the documentation and the managed-file inventory.

  Run `make docs-check`. The managed-file table lists the portal files, and the output shown for `faber docs init`, `faber update` and `faber docs eject` is what they print.

#### M05 Closure criteria

- M05.CLOSE01: Run `make ci-full` and `make test-portal`, and ask for an independent review of the whole diff.

## 6. Final Integrated Validation

### Local

- FINAL01: Verify all sixteen criteria against the final revision.
- FINAL02: Recheck documentation and outstanding work for this phase.

### Publication

- FINAL03: Inspect the published site after the merge.

  After the merge, open the published site, confirm its title, logo, repository link and comparison page, and read the social preview tags of the page without JavaScript.
