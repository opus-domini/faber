<!-- faber:execution v8 en -->

# Execution — update docs portal

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:945a3e79981ccb145fcf0239f7345f18b9e21c4002803b9ad78f8fd06eed1d19
     plan.md sha256:cfe1307ebb9908329c87e4b079aecf8a6d9b620ee6bbd33b10eeea87fb8ef479 -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Divide the page between the team and Faber | 8 of 8 | — |
| M02: Record the portal | 9 of 9 | — |
| M03: Let the update reach the portal | 8 of 8 | — |
| M04: Hand the portal back | 3 of 3 | — |
| M05: Move this repository and teach the rule | 6 of 6 | — |
| FINAL: Final Validation | 3 of 3 | — |

### M01: Divide the page between the team and Faber

- [x] M01.TASK01: Separate shipped assets from team-owned portal files · [EV-001](#ev-001)
- [x] M01.TASK02: Move this repository's site to the same layout · [EV-001](#ev-001)
- [x] M01.TASK03: Add an end-to-end browser check for a new portal · [EV-001](#ev-001)
- [x] M01.VAL01 (AC-06): Verify the starter site and its customization in a browser · [EV-001](#ev-001)
- [x] M01.VAL02 (AC-07): Check that page metadata works without JavaScript · [EV-001](#ev-001)
- [x] M01.VAL03 (AC-12): Ensure shipped files are identical across projects · [EV-001](#ev-001)
- [x] M01.VAL04 (AC-15): Check diagrams, decision navigation and workflow comparison · [EV-001](#ev-001)
- [x] M01.CLOSE01: Run `make ci-fast` and read the team's page of a new portal line by line · [EV-001](#ev-001)

### M02: Record the portal

- [x] M02.TASK01: Raise the manifest to schema 4 · [EV-002](#ev-002)
- [x] M02.TASK02: Record managed portal files when initializing documentation · [EV-002](#ev-002)
- [x] M02.TASK03: Let `internal/audit` add the portal files to what it expects · [EV-002](#ev-002)
- [x] M02.VAL01 (AC-01): Verify the manifest of a newly initialized portal · [EV-002](#ev-002)
- [x] M02.VAL02 (AC-05): Detect edited portal files against the recorded baseline · [EV-002](#ev-002)
- [x] M02.VAL03 (AC-10): Protect starter files and recover missing ones · [EV-002](#ev-002)
- [x] M02.VAL04 (AC-14): Test the previous binary against the new manifest · [EV-002](#ev-002)
- [x] M02.VAL05 (AC-08): Enforce the portal's managed path boundary · [EV-002](#ev-002)
- [x] M02.CLOSE01: Run `make ci-fast`, create a portal in an empty repository · [EV-002](#ev-002)

### M03: Let the update reach the portal

- [x] M03.TASK01: Include recorded portal files in the update plan · [EV-003](#ev-003)
- [x] M03.TASK02: Cover recorded portals in the upgrade suite · [EV-003](#ev-003)
- [x] M03.VAL01 (AC-02): Update a recorded portal from an earlier version · [EV-003](#ev-003)
- [x] M03.VAL02 (AC-03, AC-04): Refuse the whole update on a single portal conflict · [EV-003](#ev-003)
- [x] M03.VAL03 (AC-06, AC-08): Preserve every team-owned file during updates · [EV-003](#ev-003)
- [x] M03.VAL04 (AC-11): Run `TestUpdateRefusesASymlinkedPortalFile` · [EV-003](#ev-003)
- [x] M03.VAL05 (AC-12): Run `TestUpdateIgnoresTheDirectoryName` · [EV-003](#ev-003)
- [x] M03.CLOSE01: Run `make test-upgrade` and `make ci-fast` · [EV-003](#ev-003)

### M04: Hand the portal back

- [x] M04.TASK01: Add a command to return the portal to the team · [EV-004](#ev-004)
- [x] M04.VAL01 (AC-13): Verify that ejecting leaves the site intact and untracked by Faber · [EV-004](#ev-004)
- [x] M04.CLOSE01: Run `make ci-fast` and read the help of `faber docs` · [EV-004](#ev-004)

### M05: Move this repository and teach the rule

- [x] M05.TASK01: Adopt the new portal layout in this repository · [EV-005](#ev-005)
- [x] M05.TASK02: Write ADR 0009 and update the pages that the change touches · [EV-005](#ev-005)
- [x] M05.VAL01 (AC-09): Verify the upgrade path for customized 0.2.0 sites · [EV-005](#ev-005)
- [x] M05.VAL02 (AC-15): Check this repository against the embedded assets · [EV-005](#ev-005)
- [x] M05.VAL03 (AC-16): Check the documentation and the managed-file inventory · [EV-005](#ev-005)
- [x] M05.CLOSE01: Run `make ci-full` and `make test-portal`, and ask for an independent review of the whole diff · [EV-006](#ev-006)

### FINAL: Final Validation

#### Local

- [x] FINAL01: Verify all sixteen criteria against the final revision · [EV-012](#ev-012)
- [x] FINAL02: Recheck documentation and outstanding work for this phase · [EV-012](#ev-012)

#### Publication

- [x] FINAL03: Inspect the published site after the merge · [EV-012](#ev-012)

## 2. Evidence

### EV-001

**The updated portal matches the published site apart from diagram anti-aliasing**

- **Recorded** 2026-12-14 on an uncommitted diff
- **Done** M01.TASK01–TASK03
- **Passed** M01.VAL01–VAL04, M01.CLOSE01

make test-portal: exit 0, default and customized portal verified; with the wait removed from the loader it exits 2 on 'the language with an integrity hash is not highlighted'. scripts/go-test-nonempty.sh for TestTeamPageCarriesStaticMetadata and TestPortalFilesAreTheSameEverywhere: 1 passed each.

make test-mermaid, test-adr and test-comparison DOCS_PORT=3115: exit 0.

Five pages at 1440 px against the published site: cli, comparison and adr 0 differing pixels, home and harness 2 to 3 (diagram anti-aliasing, the same noise the current site shows against itself).

make ci-fast: exit 0, coverage 91.2%, 6 checks passed.

New page read line by line in en and pt-BR.

### EV-002

**`docs init` records the portal, and older releases refuse the new manifest**

- **Recorded** 2026-12-14 on an uncommitted diff
- **Done** M02.TASK01–TASK03
- **Passed** M02.VAL01–VAL05, M02.CLOSE01

scripts/go-test-nonempty.sh, 1 passed each: TestDocsInitRecordsThePortal, TestCheckHoldsThePortalToItsBaseline, TestStarterFilesBelongToTheTeam, TestPortalRecovery, TestExistingSite, TestManifestReadsThePreviousSchema, TestUpdateRaisesThePreviousSchema, TestManagedNamespace, TestUpdateNeverRemovesAFileOfTheProject.

Published faber 0.2.0 (commit 55974b5) against a manifest this build wrote: update, update --force and check exit 1 with 'this faber supports up to 3, upgrade faber first', no file changed.

make test-upgrade: exit 0, docs init refuses a harness of another release; with that refusal removed it exits 2.

Seven single mutations of the new code each fail their test.

make test-portal: exit 0.

make ci-fast: exit 0, 0 lint issues, coverage 91.1%, 6 checks passed.

Report of docs init read in a new repository: 14 files created, 8 portal files recorded, one hint.

Sequence note: the update batch and the audit share one rule for what a project has installed, so the batch already includes a recorded portal here; otherwise an update would remove it as retired.

M03 keeps its tests and its script.

TestPortalFilesAreTheSameEverywhere (M01.VAL03) moved to internal/cli, where docs init now writes both parts, and passes.

### EV-003

**Updates replace portal and skills in one batch, and a conflict stops all of it**

- **Recorded** 2026-12-14 on an uncommitted diff
- **Done** M03.TASK01, M03.TASK02
- **Passed** M03.VAL01–VAL05, M03.CLOSE01

scripts/go-test-nonempty.sh, 1 passed each: TestUpdateKeepsARecordedPortalCurrent, TestPortalConflictStopsTheWholeUpdate, TestUpdateLeavesTheTeamsFilesAlone, TestUpdateRefusesASymlinkedPortalFile, TestUpdateIgnoresTheDirectoryName.

With the stop on a conflict removed from the run, TestPortalConflictStopsTheWholeUpdate fails; four more single mutations each fail their test.

make test-upgrade: exit 0 with binaries stamped 0.0.2 and 0.0.3: an older theme and skill listed and replaced in one batch under 'Harness and portal 0.0.3', one appended byte stops both, --force takes the shipped files, the team's page keeps its bytes, and a site the manifest does not record is left alone with and without --force.

make ci-fast: exit 0, 0 lint issues, coverage 91.1%, 6 checks passed.

AC-11 names docs/assets/js/sidebar.js, which this plan moved: the test links docs/assets/faber/sidebar.js and, in a second case, its directory.

### EV-004

**`docs eject` hands the portal back to the team**

- **Recorded** 2026-12-14 on an uncommitted diff
- **Done** M04.TASK01
- **Passed** M04.VAL01, M04.CLOSE01

scripts/go-test-nonempty.sh TestEjectHandsThePortalBack: 1 passed.

With eject routed through the code for retired files the test fails, and so it does when the entries stay or when a project without a portal is accepted.

make ci-fast: exit 0, 0 lint issues, coverage 91.1%, 6 checks passed.

Help of faber docs, docs init and docs eject read after the last edit. CLOSE01 said three commands that write: faber docs has two, init and eject, and the item now names them.

### EV-005

**A portal made by 0.2.0 moves to the new build by the steps of the guide**

- **Recorded** 2026-12-14 on an uncommitted diff
- **Done** M05.TASK01, M05.TASK02
- **Passed** M05.VAL01–VAL03

VAL01: portal created by the published faber 0.2.0 (commit 55974b5), title changed, then a build of this branch stamped 0.3.0. update: exit 0, .faber.json alone changed (0.2.0 to 0.3.0, schema 3 to 4); no skill differs between the two releases, so no skill file moved, and git status shows nothing under docs/. docs init: exit 1 with 'docs/index.html is not the page Faber writes' and the hint to rename it, no file changed.

After the guide's steps (mv the page, docs init, title into the new page, rm the eight earlier files): docs check and check exit 0 with 19 managed files, update --dry-run prints 'Nothing to change', the page holds the title.

The first try used git mv and git rm, which Git refuses on a renamed file with staged changes, so the guide uses mv and rm.

VAL02: make self-check 6 passed with 19 managed files; TestOwnManagedFilesAreTheShippedOnes 1 passed; with two lines appended to docs/assets/faber/sidebar.js self-check fails on faber-manifest and the test reports the drift.

make test-mermaid, test-adr and test-comparison DOCS&amp;#95;PORT=3115: exit 0 after the last edit. Title, description, icon, og tags, logo, repository link, comparison.css and comparison.js read from the served page and equal to the published one; home, comparison, cli and harness screenshots at 1440 px differ from the published site by 0 to 3 pixels.

VAL03: make docs-check exit 0, 3 tests passed.

TestDocumentedWorkflow now compares the output shown for docs init, its refusal, the portal conflict of update and docs eject with what the commands print, and fails on each of four altered lines; TestDocsReferences fails on a missing and on an extra portal row of the managed-file table.

Once this repository's manifest moved to schema 4, the installed 0.2.0 binary answered 'upgrade faber first' here as well.

### EV-006

**The full gate passes and the independent review approves cf99032 after its fixes**

- **Recorded** 2026-12-14 on cf99032
- **Passed** M05.CLOSE01 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003), [REV-004](review.md#rev-004), [REV-005](review.md#rev-005), [REV-006](review.md#rev-006), [REV-007](review.md#rev-007), [REV-008](review.md#rev-008), [REV-009](review.md#rev-009), [REV-010](review.md#rev-010))

make ci-full: exit 0, golangci-lint 0 issues, coverage 91.5% against the 75% gate, make test-upgrade and govulncheck with no vulnerabilities.

make test-portal: exit 0.

The check of the wait in the loader is now deterministic and replaces the single run reported under M01.VAL01: one language of the test arrives from a local server after 1.5 s, and with the wait removed 0 runs of 10 passed, each on page rendered before the late language: true, while the loader as shipped passed 10 of 10.

The reviewer repeated both counts on this revision: 10 failing runs of 10 and 5 passing runs of 5.

make test-mermaid, make test-adr and make test-comparison passed against a local documentation server on port 3115 after the last edit.

The independent review, by a separate agent in a fresh context, asked for changes at aef78ed: REV-001 major, REV-002 to REV-007 minor and REV-008 a suggestion, fixed in 84a29ae, 2aa0a3f and 0a0daab.

Its first re-evaluation approved 0a0daab and added REV-009, minor, and REV-010, a suggestion, both fixed in cf99032.

Its second re-evaluation approved cf99032 with no blocker, major or minor finding open.

One item of REV-008 waits for the owner: the fonts in the managed theme.

### EV-007

**All sixteen criteria pass, with the fonts decision and the release still outstanding**

- **Recorded** 2026-12-14 on cf99032
- **Observed** FINAL ([REV-008](review.md#rev-008))

Final validation: All sixteen criteria were verified on this revision, by the checks above and by the reviewer, who reran each one and reports AC-01 to AC-16 as passing in review.md.

AC-09 and AC-14 were repeated by hand with a build of cf99032 stamped 0.3.0 and the published faber 0.2.0 (commit 55974b5): on a portal that 0.2.0 created, with a changed title, update changed .faber.json alone; docs init exited 1 with the refusal and the hint that the upgrade guide prints; after the steps of the guide, typed as written, docs check and check passed with 19 managed files, update --dry-run had nothing to change and the title was kept; the 0.2.0 binary then refused update and check with upgrade faber first and changed no file.

Documentation: make docs-check passed inside make ci-full, and the output shown in the guides is held by TestDocumentedWorkflow.

Outstanding for later phases: the decision about the fonts of REV-008, the pull request with its remote CI, the release, the published site, which the last item of this section keeps open, and handing over the portals that earlier releases created in other repositories.

### EV-008

**The font request moves to the loader with a switch to turn it off, and the gate passes**

- **Recorded** 2026-12-14 on 48f69b1
- **Observed** FINAL ([REV-008](review.md#rev-008), [REV-011](review.md#rev-011))

Final validation after the owner's decision about the fonts: Three commits followed the validation above, and the two checked items of section 6 now rest on this revision. ee62645 moves the request for the web fonts from the theme to the loader, with portal.fonts: false as the switch the owner chose for REV-008. a1c075a proves the three ways out of the loader's wait for the fonts (REV-011). 48f69b1 mixes every tint of the accent from --accent, found while reading the portals of earlier releases for their hand-over.

make ci-full on 48f69b1: exit 0, golangci-lint 0 issues, coverage 91.5%, make test-upgrade and govulncheck with no vulnerabilities.

make test-portal: exit 0.

Single changes to the loader each failed make test-portal in every run: scripts started without the answer about the fonts (5 runs), the switch ignored, the fonts never requested, no early connection, no three-second limit, a limit of six seconds, no error listener, no load listener, and the wait for the queue removed (5 runs).

The loader as shipped passed 10 runs of 10. A tint of the theme written as a literal color again failed TestThemeMixesItsTintsFromTheAccent and make test-portal.

make test-mermaid, make test-adr and make test-comparison passed on port 3115 after the last edit, and four pages differ from the published site by 0 to 3 pixels at 1440 px.

make ci-fast passed on each of the thirteen commits from 3055c98 to 48f69b1, one by one, in a worktree outside the repository.

AC-09 and AC-14 were repeated with a build of 48f69b1 stamped 0.3.0 and the published faber 0.2.0, with the results above.

Another product's full gate, which runs faber init in the projects it generates, passed with a build of ee62645 stamped 0.3.0 first on the path.

The third re-evaluation of the independent review approved ee62645 and closed REV-008.

Outstanding for later phases, as above: the pull request with its remote CI, the release, the published site and the portals of earlier releases in other repositories.

### EV-009

**Warning washes are mixed from their variable, and literal tints fail the test**

- **Recorded** 2026-12-14 on cecf64e
- **Observed** FINAL ([REV-011](review.md#rev-011), [REV-012](review.md#rev-012), [REV-013](review.md#rev-013), [REV-014](review.md#rev-014))

Final validation after the fourth re-evaluation: One commit followed the validation above, and the two checked items of section 6 now rest on this revision.

The fourth re-evaluation approved 48f69b1, closed REV-011 and REV-012 and added REV-013 and REV-014. cecf64e answers both: the test of the tints refuses the accent and the warning color in any spelling, and the three washes of the warning color are mixed from --warn-accent.

make ci-full on cecf64e: exit 0, golangci-lint 0 issues, coverage 91.5%, make test-upgrade and govulncheck with no vulnerabilities.

Eleven literal spellings of a tint, the six of REV-013 among them, each failed TestThemeMixesEveryTintFromItsVariable.

make test-portal: exit 0 twice, and exit 2 with the wash of a warning written as a literal color.

make test-mermaid, make test-adr and make test-comparison passed on port 3115 after the last edit, and four pages differ from the published site by 0 to 3 pixels at 1440 px.

The warning card, drawn in a browser as it was and as it is now, differs by at most 2 levels of 255 in a channel.

With the mixed color as a stop of the gradient it differed by up to 6, which is why the fade is a layer of its own.

make ci-fast passed on cecf64e in the worktree outside the repository, the fourteenth commit verified one by one.

The diagram colors named in REV-014 stay as they are: they are a palette in a script of the portal, and the documentation now says that the variables of the theme do not reach it.

Outstanding for later phases, as above: the remote CI of the pull request, the release, the published site and the portals of earlier releases in other repositories.

### EV-010

**Old pixel figures were sums, not counts, and the differences are still capture noise**

- **Recorded** 2026-12-14 on 7e9109b
- **Observed** FINAL ([REV-013](review.md#rev-013), [REV-014](review.md#rev-014), [REV-015](review.md#rev-015))

Correction to the figures in pixels, and final validation after the fifth re-evaluation: Five lines above count pixels between captures of pages: the prototype in section 2 and the evidence of M01, of M05 and of the two final validations.

Each figure from 2 to 3 has the wrong unit.

The command behind them, compare -metric AE of the ImageMagick on this machine, prints a sum of differences and not a count of pixels. A zero is still a zero, so every page recorded as equal is equal.

Counted again on cecf64e against the published site, at 1440 by 900: the comparison page and the CLI reference have no differing pixel.

The home page differs in 413 to 422 pixels and the harness page in 234 to 246, all inside the band of a diagram, 150 pixels high.

Two captures of the same local revision differ in 427 and 295 pixels of the same band, so the conclusion of those lines stands: the difference is the noise of the capture.

The message of the commit that mixed the tints of the accent, 48f69b1, carries the same figure with the same wrong unit.

Commit messages are not rewritten, and this line is its correction.

The fifth re-evaluation approved cecf64e, closed REV-013 and REV-014 and added REV-015, a suggestion. 7e9109b answers it: the test of the tints allows a literal only in the rules named :root, where the palette is declared. A variable with a literal tint declared in the rule of the table row, and one in the rule of the important note, each failed TestThemeMixesEveryTintFromItsVariable.

make ci-fast on 7e9109b: exit 0, golangci-lint 0 issues, coverage 91.5%, in the checkout and in the worktree outside the repository, the fifteenth commit verified one by one.

Only a test changed after cecf64e, so make test-upgrade, govulncheck and the browser scripts of the line above still describe the product.

The two checked items of section 6 now rest on this revision.

### EV-011

**The portal merged by pull request 16 is published and matches main**

- **Recorded** 2026-12-14 on 64fbf41 on main, remote
- **Observed** FINAL

Published site: Pull request 16 was merged by rebase after `Fast CI Gate (PR)` and `Harness upgrades` passed on its last commit, and the CI run of the merge on main passed its three jobs, `Full CI Gate (Mainline)` among them.

The sixteen commits of the branch are 4efc347 to 64fbf41 on main: a rebase merge gives each a new hash, so the revisions the lines above name are those of the branch. GitHub Pages deployed 64fbf41.

Read at https://opus-domini.github.io/faber/ after that deployment: `index.html` and the eight files under `assets/faber/` are byte for byte the ones of main, and the retired `assets/css/theme.css` and `assets/js/adr.js` answer 404.

Without JavaScript the page carries the title `Faber | One engineering workflow across repositories`, its description, the icon, the `og:` tags with the image and `twitter:card`, and the note that points to the Markdown files.

In a browser at 1440 by 900 the home page shows that title, the logo `assets/images/logo.png` drawn at its size, the repository link to github.com/opus-domini/faber, the loader, Inter and JetBrains Mono loaded, the diagram and no broken image.

The comparison page shows its heading, its two tables with 22 rows and the current page marked in the sidebar. `scripts/test-mermaid.sh`, `scripts/test-adr.sh` and `scripts/test-comparison.sh` exited 0 against the published address.

This closes the last item of section 6.

Outstanding outside this plan: release 0.3.0 and the portals of earlier releases in other repositories.

### EV-012

**Old marks of final validation transcribed**

- **Recorded** 2026-12-17 on 75cf984
- **Archived** FINAL01–FINAL03: Transcribed the checked FINAL items from the original plan. No new verification or per-item run is claimed.
