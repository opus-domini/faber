<!-- faber:plan v1 -->
# Implementation plan — update docs portal

> Draft · en · `specs/2026-12/14-update-docs-portal/plan.md`
> Requirements: `specs/2026-12/14-update-docs-portal/requirements.md`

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

**One directory is the boundary.** `Managed` in `internal/manifest` accepts a file directly inside `docs/assets/faber/`, as it accepts a file of a skill named `faber-*`. The rule is a prefix, so a file that a later release retires is still a path the manifest may record and the update may remove. A fixed list was rejected: `internal/manifest` may not import `internal/templates`, and a list would forget retired files. The directory name is reserved, and the documentation says so beside the rule for image topics.

**The team's page is a starter file.** A marked block inside a managed `docs/index.html` was rejected, because the file would no longer have one digest. A settings file rendered into the page was rejected, because it adds a second configuration format and an update that renders. A title set by script was rejected by NFR-04.

**The loader replaces the script tags.** `portal.js` reads `window.$docsify` as the team wrote it and puts the shipped settings under it, so a team value wins and a nested group such as `search` is merged key by key. It picks the labels from the `lang` attribute of the page, adds the skip link, and queues the scripts in this order: the portal's plugins, the team's plugins, Docsify, the shipped Prism languages, the team's languages. Remote scripts keep their integrity hashes. The fonts move into `theme.css` as an `@import`. The two lists of the team live in `window.$docsify.portal`, as `plugins` and `languages`, where an entry is a path or a pair of `src` and `integrity`.

**The first page waits for the queue.** Scripts added by a script do not hold back Docsify, which starts as soon as it loads. A prototype showed the result: a code block in a team language rendered without highlighting on every load. The loader therefore registers the first plugin, whose `beforeEach` releases the page when every queued script has loaded or failed. `document.write` would restore the old blocking order and was rejected: browsers warn about it and may skip it on slow connections.

The prototype ran on 2026-12-14 against a copy of this repository's `docs/`. `make test-mermaid`, `make test-adr` and `make test-comparison` passed. Screenshots of three pages at 1440 px equaled the current site pixel for pixel, and two pages with diagrams differed by three pixels, the same noise two runs of the current site show. A second copy in `pt-BR` with an accent override, its own plugin and one extra language with an integrity hash showed all of them on five loads in a row, with no page error.

**Portal files are static.** They are the same bytes for every repository and every docs language, which is stronger than NFR-03 asks. The directory name and the language reach only the team's page, at creation.

**The manifest schema becomes 4, with the same fields.** The published 0.2.0 binary answers a schema 3 manifest that records a portal path with "outside the files Faber installs" and a hint to repair the file. It answers schema 4 with "upgrade faber first". The decoder reads 3 and 4 and writes 4, so an update from any release still works.

**`internal/updater` owns every write of `managed_files`.** It gains two operations beside the update: recording the portal and ejecting it. The set of files a binary ships for a repository is the harness, plus the portal when the manifest records a portal path. `internal/audit` applies the same rule, so `faber check` neither demands a portal from a repository without one nor ignores a recorded one. Ejecting cannot reuse the code for retired files, which deletes them.

**`faber docs init` is two plans and then two writes.** `internal/cli` asks `internal/portal` for the starter files and `internal/updater` for the portal files, and writes nothing unless both plans are clean. It then writes the portal files with the manifest, and the starter files last. It refuses when the manifest names another release than the binary, and it refuses a `docs/index.html` that differs from the default page while the manifest records no portal. That refusal carries the steps of FR-10.

**No starter style sheet.** A team links its own after the theme. A file that exists only to be edited would return every time someone deleted it.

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

- [x] M01.TASK01: Move the shipped style sheet and scripts to `docs/assets/faber/`, add `portal.js` with the settings, the labels, the queue and the wait, and reduce the shipped `docs/index.html` to the team's page. Split `PortalFiles` into the starter files and the portal files.
- [x] M01.TASK02: Move this repository's own `docs/` to the same layout with its customization, and point `TestDocsAssetsSync` at the new directory.
- [x] M01.TASK03: Add `scripts/test-portal.sh` and `make test-portal`: create a portal in a temporary repository, customize it, serve it and drive it with `agent-browser`.
- [x] M01.VAL01 (AC-06): Run `make test-portal`. The page shows the title, the repository link, the logo and the accent color, runs the team's plugin and highlights the team's language on a first load. Remove the wait from the loader and confirm the language check fails.
- [x] M01.VAL02 (AC-07): Run `TestTeamPageCarriesStaticMetadata`: the rendered page holds the title, the description, the icon and the social preview as text, and no shipped setting.
- [x] M01.VAL03 (AC-12): Run `TestPortalFilesAreTheSameEverywhere`: two directory names and two docs languages yield the same portal files and different pages.
- [x] M01.VAL04 (AC-15): Run `make test-mermaid`, `make test-adr` and `make test-comparison` against this repository, and compare five pages with the published site at 1440 px.
- [x] M01.CLOSE01: Run `make ci-fast` and read the team's page of a new portal line by line.

### M02: Record the portal

- [x] M02.TASK01: Raise the manifest to schema 4, read schema 3, and let `Managed` accept a file directly inside `docs/assets/faber/`.
- [x] M02.TASK02: Make `faber docs init` plan both parts, record the portal files through `internal/updater` and write the starter files last. Refuse another release, and refuse an unrecorded page that differs, with the steps to hand the portal over.
- [x] M02.TASK03: Let `internal/audit` add the portal files to what it expects when the manifest records a portal path.
- [x] M02.VAL01 (AC-01): Run `TestDocsInitRecordsThePortal`: every portal file is recorded, no starter file is, and `faber check` counts them. A dry run and a real run name the same files.
- [x] M02.VAL02 (AC-05): Run `TestCheckHoldsThePortalToItsBaseline`: an edited portal file and a deleted one each fail and are named, and a repository without a portal passes with its eleven files.
- [x] M02.VAL03 (AC-10): Run `TestStarterFilesBelongToTheTeam` and `TestPortalRecovery`: a deleted page returns with its defaults and no existing file changes.
- [x] M02.VAL04 (AC-14): Run the published 0.2.0 binary against a manifest written by this build, for `update` and for `check`: no file changes and the message asks for an upgrade. Run `TestManifestReadsThePreviousSchema`: this build reads schema 3, writes it back as 4 and asks for an upgrade on 5.
- [x] M02.VAL05 (AC-08): Run `TestManagedNamespace`: a path in a directory below `docs/assets/faber/` or beside it is refused by every command that reads the manifest, with and without `--force`.
- [x] M02.CLOSE01: Run `make ci-fast`, create a portal in an empty repository and read the report of `faber docs init` as a newcomer would.

### M03: Let the update reach the portal

- [x] M03.TASK01: Add the portal files to the plan of `faber update` when the manifest records a portal path, through the code that plans the skills. Name them in the report beside the skills.
- [x] M03.TASK02: Extend `scripts/test-upgrade.sh` with a repository that has a recorded portal: an older portal file, a conflict, `--force`, and a site the manifest does not record.
- [x] M03.VAL01 (AC-02): Run `TestUpdateKeepsARecordedPortalCurrent`: an older portal file is listed by the dry run, replaced by the update and left alone by a second run. A missing one is restored and a retired one removed.
- [x] M03.VAL02 (AC-03, AC-04): Run `TestPortalConflictStopsTheWholeUpdate`: one byte appended to a portal file stops the update of a skill, and `--force` replaces both. Plan the files one at a time and confirm the test fails.
- [x] M03.VAL03 (AC-06, AC-08): Run `TestUpdateLeavesTheTeamsFilesAlone`: the customized page, the starter files and an unrecorded site keep their bytes with and without `--force`.
- [x] M03.VAL04 (AC-11): Run `TestUpdateRefusesASymlinkedPortalFile`: nothing is written and the link's target keeps its bytes.
- [x] M03.VAL05 (AC-12): Run `TestUpdateIgnoresTheDirectoryName`: the same repository under two names reports nothing to update.
- [x] M03.CLOSE01: Run `make test-upgrade` and `make ci-fast`.

### M04: Hand the portal back

- [x] M04.TASK01: Add `faber docs eject` with `--dry-run` and `--json`. It removes the portal paths from the manifest, writes no other file and refuses a repository that records no portal.
- [x] M04.VAL01 (AC-13): Run `TestEjectHandsThePortalBack`: the manifest records no portal file, every file under `docs/` keeps its bytes, an edit to a former portal file passes `faber check`, and an update writes nothing under `docs/`. Remove a portal file through the code for retired files and confirm the test fails.
- [x] M04.CLOSE01: Run `make ci-fast` and read the help of `faber docs` and of its two commands that write, `init` and `eject`.

### M05: Move this repository and teach the rule

- [x] M05.TASK01: Record this repository's own portal with `faber docs init`, by the steps the upgrade guide gives. Replace `TestDocsAssetsSync` with the test that holds every managed file of this repository to the shipped one.
- [x] M05.TASK02: Write ADR 0009 and update the documentation page, the manifest reference, the CLI reference, the upgrade guide and `AGENTS.md`.
- [x] M05.VAL01 (AC-09): Create a portal with the published 0.2.0 binary and change its title. Run this build's `faber update`, then `faber docs init`, then the steps of the upgrade guide. Record that the skills moved, that nothing under `docs/` changed before the steps, and that `faber check` passes and the page shows the title after them.
- [x] M05.VAL02 (AC-15): Run `make self-check` and `TestOwnManagedFilesAreTheShippedOnes`. Edit one portal file of this repository and confirm both fail. Run the three browser checks and compare the customization of the site before and after.
- [x] M05.VAL03 (AC-16): Run `make docs-check`. The managed-file table lists the portal files, and the output shown for `faber docs init`, `faber update` and `faber docs eject` is what they print.
- [x] M05.CLOSE01: Run `make ci-full` and `make test-portal`, and ask for an independent review of the whole diff.

## 6. Final Integrated Validation

- [x] Verify all sixteen criteria against the final revision.
- [x] Recheck documentation and outstanding work for this phase.
- [ ] After the merge, open the published site, confirm its title, logo, repository link and comparison page, and read the social preview tags of the page without JavaScript.

## Evidence

- 2026-12-14 · Completed M01.TASK01, M01.TASK02, M01.TASK03, M01.VAL01, M01.VAL02, M01.VAL03, M01.VAL04, M01.CLOSE01 · local · working-diff · make test-portal: exit 0, default and customized portal verified; with the wait removed from the loader it exits 2 on &#39;the language with an integrity hash is not highlighted&#39;. scripts/go-test-nonempty.sh for TestTeamPageCarriesStaticMetadata and TestPortalFilesAreTheSameEverywhere: 1 passed each. make test-mermaid, test-adr and test-comparison DOCS&#95;PORT=3115: exit 0. Five pages at 1440 px against the published site: cli, comparison and adr 0 differing pixels, home and harness 2 to 3 (diagram anti-aliasing, the same noise the current site shows against itself). make ci-fast: exit 0, coverage 91.2%, 6 checks passed. New page read line by line in en and pt-BR.

- 2026-12-14 · Completed M02.TASK01, M02.TASK02, M02.TASK03, M02.VAL01, M02.VAL02, M02.VAL03, M02.VAL04, M02.VAL05, M02.CLOSE01 · local · working-diff · scripts/go-test-nonempty.sh, 1 passed each: TestDocsInitRecordsThePortal, TestCheckHoldsThePortalToItsBaseline, TestStarterFilesBelongToTheTeam, TestPortalRecovery, TestExistingSite, TestManifestReadsThePreviousSchema, TestUpdateRaisesThePreviousSchema, TestManagedNamespace, TestUpdateNeverRemovesAFileOfTheProject. Published faber 0.2.0 (commit 55974b5) against a manifest this build wrote: update, update --force and check exit 1 with &#39;this faber supports up to 3, upgrade faber first&#39;, no file changed. make test-upgrade: exit 0, docs init refuses a harness of another release; with that refusal removed it exits 2. Seven single mutations of the new code each fail their test. make test-portal: exit 0. make ci-fast: exit 0, 0 lint issues, coverage 91.1%, 6 checks passed. Report of docs init read in a new repository: 14 files created, 8 portal files recorded, one hint. Sequence note: the update batch and the audit share one rule for what a project has installed, so the batch already includes a recorded portal here; otherwise an update would remove it as retired. M03 keeps its tests and its script. TestPortalFilesAreTheSameEverywhere (M01.VAL03) moved to internal/cli, where docs init now writes both parts, and passes.

- 2026-12-14 · Completed M03.TASK01, M03.TASK02, M03.VAL01, M03.VAL02, M03.VAL03, M03.VAL04, M03.VAL05, M03.CLOSE01 · local · working-diff · scripts/go-test-nonempty.sh, 1 passed each: TestUpdateKeepsARecordedPortalCurrent, TestPortalConflictStopsTheWholeUpdate, TestUpdateLeavesTheTeamsFilesAlone, TestUpdateRefusesASymlinkedPortalFile, TestUpdateIgnoresTheDirectoryName. With the stop on a conflict removed from the run, TestPortalConflictStopsTheWholeUpdate fails; four more single mutations each fail their test. make test-upgrade: exit 0 with binaries stamped 0.0.2 and 0.0.3: an older theme and skill listed and replaced in one batch under &#39;Harness and portal 0.0.3&#39;, one appended byte stops both, --force takes the shipped files, the team&#39;s page keeps its bytes, and a site the manifest does not record is left alone with and without --force. make ci-fast: exit 0, 0 lint issues, coverage 91.1%, 6 checks passed. AC-11 names docs/assets/js/sidebar.js, which this plan moved: the test links docs/assets/faber/sidebar.js and, in a second case, its directory.

- 2026-12-14 · Completed M04.TASK01, M04.VAL01, M04.CLOSE01 · local · working-diff · scripts/go-test-nonempty.sh TestEjectHandsThePortalBack: 1 passed. With eject routed through the code for retired files the test fails, and so it does when the entries stay or when a project without a portal is accepted. make ci-fast: exit 0, 0 lint issues, coverage 91.1%, 6 checks passed. Help of faber docs, docs init and docs eject read after the last edit. CLOSE01 said three commands that write: faber docs has two, init and eject, and the item now names them.

- 2026-12-14 · Completed M05.TASK01, M05.TASK02, M05.VAL01, M05.VAL02, M05.VAL03 · local · working-diff · VAL01: portal created by the published faber 0.2.0 (commit 55974b5), title changed, then a build of this branch stamped 0.3.0. update: exit 0, .faber.json alone changed (0.2.0 to 0.3.0, schema 3 to 4); no skill differs between the two releases, so no skill file moved, and git status shows nothing under docs/. docs init: exit 1 with &#39;docs/index.html is not the page Faber writes&#39; and the hint to rename it, no file changed. After the guide&#39;s steps (mv the page, docs init, title into the new page, rm the eight earlier files): docs check and check exit 0 with 19 managed files, update --dry-run prints &#39;Nothing to change&#39;, the page holds the title. The first try used git mv and git rm, which Git refuses on a renamed file with staged changes, so the guide uses mv and rm. VAL02: make self-check 6 passed with 19 managed files; TestOwnManagedFilesAreTheShippedOnes 1 passed; with two lines appended to docs/assets/faber/sidebar.js self-check fails on faber-manifest and the test reports the drift. make test-mermaid, test-adr and test-comparison DOCS&amp;#95;PORT=3115: exit 0 after the last edit. Title, description, icon, og tags, logo, repository link, comparison.css and comparison.js read from the served page and equal to the published one; home, comparison, cli and harness screenshots at 1440 px differ from the published site by 0 to 3 pixels. VAL03: make docs-check exit 0, 3 tests passed. TestDocumentedWorkflow now compares the output shown for docs init, its refusal, the portal conflict of update and docs eject with what the commands print, and fails on each of four altered lines; TestDocsReferences fails on a missing and on an extra portal row of the managed-file table. Once this repository&#39;s manifest moved to schema 4, the installed 0.2.0 binary answered &#39;upgrade faber first&#39; here as well.

- 2026-12-14 · Completed M05.CLOSE01 · local · cf99032 · make ci-full: exit 0, golangci-lint 0 issues, coverage 91.5% against the 75% gate, make test-upgrade and govulncheck with no vulnerabilities. make test-portal: exit 0. The check of the wait in the loader is now deterministic and replaces the single run reported under M01.VAL01: one language of the test arrives from a local server after 1.5 s, and with the wait removed 0 runs of 10 passed, each on page rendered before the late language: true, while the loader as shipped passed 10 of 10. The reviewer repeated both counts on this revision: 10 failing runs of 10 and 5 passing runs of 5. make test-mermaid, make test-adr and make test-comparison passed against a local documentation server on port 3115 after the last edit. The independent review, by a separate agent in a fresh context, asked for changes at aef78ed: REV-001 major, REV-002 to REV-007 minor and REV-008 a suggestion, fixed in 84a29ae, 2aa0a3f and 0a0daab. Its first re-evaluation approved 0a0daab and added REV-009, minor, and REV-010, a suggestion, both fixed in cf99032. Its second re-evaluation approved cf99032 with no blocker, major or minor finding open. One item of REV-008 waits for the owner: the fonts in the managed theme.

- 2026-12-14 · Final validation · local · cf99032 · All sixteen criteria were verified on this revision, by the checks above and by the reviewer, who reran each one and reports AC-01 to AC-16 as passing in review.md. AC-09 and AC-14 were repeated by hand with a build of cf99032 stamped 0.3.0 and the published faber 0.2.0 (commit 55974b5): on a portal that 0.2.0 created, with a changed title, update changed .faber.json alone; docs init exited 1 with the refusal and the hint that the upgrade guide prints; after the steps of the guide, typed as written, docs check and check passed with 19 managed files, update --dry-run had nothing to change and the title was kept; the 0.2.0 binary then refused update and check with upgrade faber first and changed no file. Documentation: make docs-check passed inside make ci-full, and the output shown in the guides is held by TestDocumentedWorkflow. Outstanding for later phases: the decision about the fonts of REV-008, the pull request with its remote CI, the release, the published site, which the last item of this section keeps open, and handing over the portals that earlier releases created in other repositories.
