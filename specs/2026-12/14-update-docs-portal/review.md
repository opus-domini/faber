<!-- faber:review v8 en -->

# Review — update docs portal

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**The last suggestion is resolved, and nothing is open**

- **Verdict** approved · [EVAL-007](#eval-007)
- **Reviewed** 2026-12-14 on 7e9109b
- **Limit** This verdict covers local verification. Remote CI, the pull request, the release and the published site are later phases and are not approved here.

### Findings

- [x] [REV-001](#rev-001) (major): The browser check passes without the loader's wait in two runs of four · resolved in [EVAL-002](#eval-002)
- [x] [REV-002](#rev-002) (minor): `faber docs eject` rewrites the manifest without the version rule · resolved in [EVAL-002](#eval-002)
- [x] [REV-003](#rev-003) (minor): `docs init` finds a read-only starter directory after it has recorded the portal · resolved in [EVAL-002](#eval-002)
- [x] [REV-004](#rev-004) (minor): NFR-02 asks for a fixed list and the manifest accepts a directory · resolved in [EVAL-002](#eval-002)
- [x] [REV-005](#rev-005) (minor): Refusals and failure paths of `docs init` that no Go test holds · resolved in [EVAL-002](#eval-002)
- [x] [REV-006](#rev-006) (minor): Nothing tells a team that `docs/assets/faber/` is a reserved name · resolved in [EVAL-002](#eval-002)
- [x] [REV-007](#rev-007) (minor): Four statements say more than the code does · resolved in [EVAL-002](#eval-002)
- [x] [REV-008](#rev-008) (suggestion): Three weak spots of the loader and the theme · resolved in [EVAL-004](#eval-004)
- [x] [REV-009](#rev-009) (minor): One row of the proof table names a test that cannot prove its claim · resolved in [EVAL-003](#eval-003)
- [x] [REV-010](#rev-010) (suggestion): A development build cannot preview the two portal commands · resolved in [EVAL-003](#eval-003)
- [x] [REV-011](#rev-011) (minor): Nothing proves the limit of the wait for the fonts · resolved in [EVAL-005](#eval-005)
- [x] [REV-012](#rev-012) (minor): The plan's final validation names the revision before this commit · resolved in [EVAL-005](#eval-005)
- [x] [REV-013](#rev-013) (minor): The test of the tints sees one spelling of a literal color · resolved in [EVAL-006](#eval-006)
- [x] [REV-014](#rev-014) (suggestion): Two other colors of a team still meet the shipped ones · resolved in [EVAL-006](#eval-006)
- [x] [REV-015](#rev-015) (suggestion): A variable declared inside a rule carries a literal past the test · resolved in [EVAL-007](#eval-007)

### Criteria

- **Passed** AC-01–AC-16

### History

| Evaluation | Reviewed | Verdict | Open |
| --- | --- | --- | ---: |
| [EVAL-007](#eval-007) The last suggestion is resolved, and nothing is open | 2026-12-14 on 7e9109b | approved | — |
| [EVAL-006](#eval-006) The test of the tints sees every spelling, and one literal can still pass it | 2026-12-14 on cecf64e | approved | 1 |
| [EVAL-005](#eval-005) The limit of the wait is proved, and the test of the tints sees one spelling | 2026-12-14 on 48f69b1 | approved | 2 |
| [EVAL-004](#eval-004) A team can turn the fonts off, and nothing proves the limit of the wait for them | 2026-12-14 on ee62645 | approved | 2 |
| [EVAL-003](#eval-003) Only the fonts of the theme stay open, for the owner to decide | 2026-12-14 on cf99032 | approved | 1 |
| [EVAL-002](#eval-002) The wait of the loader is proved, and three small findings stay open | 2026-12-14 on 0a0daab | approved | 3 |
| [EVAL-001](#eval-001) The product does what the criteria ask, but the browser check cannot prove the loader's wait | unrecorded on aef78ed | changes requested | 8 |

## 2. Evaluations

### EVAL-001

**The product does what the criteria ask, but the browser check cannot prove the loader's wait**

- **Verdict** changes requested
- **Reviewed** unrecorded on aef78ed
- **Limit** This verdict covers local verification. Remote CI, the pull request, the release and the published site are later phases and are not approved here.

<!-- faber:reviewed content sha256:faad08a79f15729e04f9168768ce454cc3909b8dddf638cfcb063bd66237bbae -->

One major finding is open, six minor ones and one suggestion. The product behaves as the sixteen criteria ask: every criterion passed when I reran it. Short of a manifest edited by hand (REV-004), no input I tried made `faber update`, `faber docs init` or `faber docs eject` write, replace or delete a file of the team, or follow a link out of the repository.

The major finding is about proof, not behavior. The loader holds the first page until its queue of scripts has settled, and the plan names one check for that wait: remove it and `make test-portal` fails. I removed it and the script exited 0 in two runs of four (REV-001). This change makes `faber update` deliver the loader to every recorded portal at once, so the one check of its most delicate line has to fail every time.

The minor findings are a version rule that `faber docs eject` skips (REV-002), a late failure of `faber docs init` that the earlier checks could have caught (REV-003), a requirement whose text the design replaced without a note (REV-004), failure paths of `docs init` that only a script or nothing proves (REV-005), and four places where the text says more than the code does (REV-006, REV-007).

I audited the committed diff of the five commits, 57 files with 2852 lines added and 431 removed. The checkout was clean at the start and holds only this record at the end. Verification ran in the checkout, because no command I ran rewrites a tracked file: I read the Makefile targets and the scripts first. Scratch repositories, stamped binaries and logs stayed under `.work/tmp/review/`. To test the tests I changed tracked files 23 times, one change at a time, each from a copy that I restored and compared byte for byte before the next.

#### Findings

##### REV-001

**The browser check passes without the loader's wait in two runs of four**

- **Severity** major

The wait is at `internal/templates/assets/base/docs/assets/faber/portal.js:207-216`: the first plugin releases a page when every queued script has loaded or failed. The plan calls it the answer to a defect its prototype showed on every load, and M01.VAL01 names its proof: "Remove the wait from the loader and confirm the language check fails." The evidence line records that the script then fails.

I replaced `loaded.then(() => next(content))` with `next(content)` in the embedded loader, confirmed that the built binary writes the changed file, and ran the script four times. It exited 0 twice and failed twice on `the language with an integrity hash is not highlighted`. The unchanged loader passed five runs of five.

The reason is in `scripts/test-portal.sh:69,100,125-127`. The only script slow enough to lose the race is the Prism component the test takes from jsDelivr, and how slow it is depends on the network and on the browser's cache. The local language file always arrives before the Markdown does, so `renderedEarly` reads `false` with or without the wait.

Impact: a later edit that breaks the wait can pass `make test-portal`, and from this change on `faber update` writes the loader into every recorded portal in one run. The script is also outside `make ci-full`, so a person runs it once and reads one result.

Proof of a fix: one language file of the test arrives after a fixed delay, for example from a small local server that waits a second before it answers. With the wait removed the script then fails in every run of ten, and with the wait it passes in every run.

##### REV-002

**`faber docs eject` rewrites the manifest without the version rule**

- **Severity** minor

`EjectPortal` at `internal/updater/portal.go:128-157` never calls `manifest.CheckTransition`. `faber update` applies that rule at `internal/updater/run.go:123`, and `docs init` applies it before it records, at `internal/updater/portal.go:78-83`.

On a manifest written by a build stamped 0.4.0, the 0.3.0 build ran `docs eject` and exited 0 with the eight entries gone, while `faber update` from the same binary answered `refusing faber downgrade from 0.4.0 to 0.3.0`. A development build did the same on that manifest, where `update` answers `a dev build cannot write to a harness installed by a release`. `docs init` shows the same gap once the portal is recorded: `portalBaseline` returns at line 74 before the rule, so the 0.3.0 build restored a deleted `docs/index.html` into a 0.4.0 portal. In the other direction `docs init --dry-run` refuses a development build, where `update --dry-run` previews.

Impact: small today, because ejecting removes entries and reads no shipped content. The result is still a manifest whose `managed_files` an older binary rewrote, which the version rules of `docs/guides/upgrades.md` say cannot happen, and a later release that changes what a portal entry means would inherit the gap.

Proof of a fix: a test in which an older release and a development build run `docs eject` on a newer manifest, exit 1 with the hint of `update`, and leave `.faber.json` as it was.

##### REV-003

**`docs init` finds a read-only starter directory after it has recorded the portal**

- **Severity** minor

NFR-05 says every check runs before the first write. `checkParents` (`internal/updater/run.go:274-300`) covers the portal files and the manifest. The starter files have no such check: `portal.Init` creates them one by one at `internal/portal/portal.go:69-76`, after `initSite` has recorded the portal (`internal/cli/operations.go:320-330`).

In a new repository with `docs/internals/adr/` present and mode 555, `faber docs init` wrote the eight portal files, the manifest and three starter files, and then stopped with `create temp file for docs/internals/adr/README.md: … permission denied`. It listed the eleven files as `Applied`, without the manifest, and exited 1. The sidebar is written last, so the site had a page and no sidebar.

Impact: low. The report is honest and a second run finishes the job once the directory is writable. But the condition existed before the first write, and the updater checks the same condition for its own files.

Proof of a fix: a test with a read-only directory where a starter file belongs. `docs init` exits 1, creates no file and leaves `.faber.json` as it was.

##### REV-004

**NFR-02 asks for a fixed list and the manifest accepts a directory**

- **Severity** minor

`requirements.md:66` reads "The manifest accepts a fixed list of portal paths, the ones the binary ships", and the first risk at line 105 leans on it. `PortalFile` (`internal/manifest/manifest.go:192-195`) accepts any file directly inside `docs/assets/faber/`, and `TestManagedNamespace` pins `docs/assets/faber/retired-plugin.js` as accepted. `plan.md:23` gives the reasons: `internal/manifest` may not import `internal/templates`, and a list would forget the files a release retires.

I judge the deviation safe. It is the rule that already holds for a file of a `faber-*` skill, a directory below Faber's is refused, and an unrecorded file in that directory was never planned in any run I made. What it gives up is narrow and needs a manifest edited by hand. I recorded `docs/assets/faber/notes.txt`, a file of the team beside a site of its own, with its real digest. `faber update --dry-run` then planned to remove it as "no longer shipped" and to create the eight portal files in that site. With a fixed list the manifest would have been refused. `faber check` on the same release did fail on it first.

The record is the weaker part. The requirement and its risk still state the fixed list, no dated note points to the plan, and ADR 0009, the page a later reader opens, does not list the fixed list among the alternatives it rejected.

Proof of a fix: a dated note at NFR-02 that names the directory rule and where it was decided, and one row in section 3 of ADR 0009.

##### REV-005

**Refusals and failure paths of `docs init` that no Go test holds**

- **Severity** minor

Seven single mutations of `internal/updater/portal.go` and `internal/cli/cli.go` passed `go test` for the updater, the CLI, the portal, the audit, the manifest and the contract packages.

| Mutation | Where | What still proves it |
|---|---|---|
| The refusal of a harness on another release removed | `portal.go:81-83` | `scripts/test-upgrade.sh:70`, which runs in `make ci-full` and not in `make ci-fast` |
| The hint of that refusal removed | `cli.go:255-256` | `scripts/test-upgrade.sh:71` |
| `CheckTransition` removed, so a development build or an older release falls through to the message above | `portal.go:78-80` | Nothing |
| The check of the parents before the first write removed, in `RecordPortal` and in `EjectPortal` | `portal.go:49-51`, `150-152` | Nothing |
| The list of files a failed run wrote removed | `portal.go:57` | Nothing. The `Applied` rows of `initSite` are untested as well |
| The schema left at 3 when the portal is recorded | `portal.go:93` | Nothing |

Coverage agrees: `portalBaseline` stands at 69.2% in the profile of `make ci-fast`.

Impact: these are the lines behind "every check before the first write" and "a failed run reports what it wrote" for the new command paths. A refactor can drop any of them and keep the fast gate green.

Proof of a fix: tests in `internal/updater` or `internal/cli` that fail under each of these mutations.

##### REV-006

**Nothing tells a team that `docs/assets/faber/` is a reserved name**

- **Severity** minor

`plan.md:23` says: "The directory name is reserved, and the documentation says so beside the rule for image topics." That rule sends durable images to `docs/assets/<topic>/`. It is stated in `docs/project/workspace.md:27`, in `docs/reference/checks.md:25`, in `specs/README.md` and in the `faber-docs` skill, and none of them excludes `faber` as a topic. The pages about the portal say that the files in the directory are Faber's, and never that a team should not add its own there.

Impact: a team that documents its use of Faber, this repository included, follows the rule into `docs/assets/faber/`. Nothing breaks on that day, because an unrecorded file is left alone. It breaks when a later release ships a file of that name: the update stops on a conflict that `--force` does not resolve.

Proof of a fix: one sentence where the topic rule is taught, and one in "Know which part is yours", that keep a team's files out of `docs/assets/faber/`.

##### REV-007

**Four statements say more than the code does**

- **Severity** minor

`AGENTS.md:23` and `plan.md:37` say `internal/updater` "owns every write of the manifest". `faber config set` writes it through `manifest.SetLanguages` (`internal/cli/config.go:61`, `internal/manifest/manifest.go:274`). What the updater owns is every write of `managed_files`.

- `docs/reference/cli.md:239` says `docs init` "stops before any write in three cases". A sidebar with a broken link is a fourth: `fix the documentation links before adding the portal`, exit 1, nothing written. The sentence reads as a complete list.
- The help of `faber update` (`internal/cli/init.go:95-98`) reads "use --force to take the shipped version: a separate skill or the team's instructions, and for the portal a style sheet or a script". The list after the colon describes the file of your own from the clause before, and it reads as a description of the shipped version.
- The help of `faber docs init` uses "page" for three things in nine lines: `docs/index.html` ("the page"), `docs/README.md` ("the home page") and Markdown files ("Pages the sidebar does not link yet"). `ErrOwnPage` then says "the page Faber writes" about a file that every other text calls the team's.

Impact: none on behavior. A reader who checks the first two against the code finds them wrong, and the other two slow down a first read.

Proof of a fix: the four texts changed, and `make docs-check` still passing.

##### REV-008

**Three weak spots of the loader and the theme**

- **Severity** suggestion

A setting of the wrong type blanks the site. With `portal: { plugins: 'assets/js/team.js' }`, a string where a list belongs, `portal.js:186` throws before Docsify is queued, and the page shows the skip link and nothing else. The console names the line. Accepting one entry as a list of one, or skipping what is not a list with a console warning, would keep the site up.

- When Docsify itself fails to load, the `error` event settles the queue and the page stays empty with no text. The earlier page behaved the same way, so this is not a regression, but the loader is now the place where a sentence could be shown.
- The fonts moved from the team's page into the managed theme as an `@import` (`theme.css:2`), and the two `preconnect` hints are gone. A team that may not call Google Fonts could once delete one line of its page. Now that line is in a file whose edit is a conflict, and the way out is to eject the whole portal. The request also starts one round trip later than before. Section 1 of the requirements does not list the fonts among the choices of a team, so this is a decision to confirm and not a defect.

#### Criteria

- **Passed** AC-01: `TestDocsInitRecordsThePortal` passed in `make ci-fast`: every shipped portal file is recorded with the digest of the bytes on disk, no file of the team is, and `faber check` counts `11 + 8` managed files. In a new repository the 0.3.0 build printed `Created 14 documentation files`, `Recorded 8 portal files in .faber.json`, and `faber check` then verified 19. With the audit told to ignore the portal the test failed.
- **Passed** AC-02: `TestUpdateKeepsARecordedPortalCurrent` passed: the dry run lists the older theme, the missing script and the retired file and writes nothing, the update leaves the shipped bytes and a passing verification, and a second run applies nothing. `make test-upgrade` showed the same across binaries stamped 0.0.2 and 0.0.3 under `Harness and portal 0.0.3`.
- **Passed** AC-03: `TestPortalConflictStopsTheWholeUpdate` passed: one byte appended to the theme stops the update of a changed skill, exit status and snapshot included. With the stop on conflicts removed from `internal/updater/run.go:58` the test failed. By hand, `faber update` exited 1 with `Conflict  docs/assets/faber/theme.css  locally modified` and `Stopped before writing. No files changed.`
- **Passed** AC-04: The same test: `--force` exits clean and both files equal the shipped ones. `make test-upgrade` compares them with `cmp` after `update --force`.
- **Passed** AC-05: `TestCheckHoldsThePortalToItsBaseline` and `TestPortalRecovery` passed. By hand, `faber check` exited 1 with `managed files differ from the recorded baseline: docs/assets/faber/theme.css` after an edit. The tests name a deleted file the same way, and `TestPortalRecovery` shows `faber update` restoring it.
- **Passed** AC-06: `TestUpdateLeavesTheTeamsFilesAlone` passed: the customized page, a style sheet, a script, a logo and an unlinked page keep their bytes with and without `--force` while the update replaces one portal file and removes another. `scripts/test-portal.sh` exited 0 five times: the served page shows the title, the logo, the repository link and the accent color, runs the team's plugin and highlights both languages of the team on the first load. The check that the plan names as proof of the wait is not reliable (REV-001).
- **Passed** AC-07: `TestTeamPageCarriesStaticMetadata` passed: the page as written holds the title, the description, the icon and the `og:` tags as markup and no shipped setting. A customization of these is an edit of static HTML in a file no command rewrites, which AC-06 and AC-10 cover.
- **Passed** AC-08: The second half of `TestUpdateLeavesTheTeamsFilesAlone` passed for a dry run, an update and `--force`, with a theme of the team at `docs/assets/faber/theme.css` and files of an earlier portal. `make test-upgrade` repeats it with `diff -r` over `docs/`, and `faber check` passes afterwards.
- **Passed** AC-09: With a portal created by the published 0.2.0 and a changed title, the 0.3.0 build ran `update` and changed `.faber.json` alone. No skill differs between the two releases, so the move of a skill is shown by AC-02 and not here. `docs init` exited 1 with the message and the hint the guide prints, and `git status` showed no other change. After the guide's steps `docs check` and `check` passed with 19 managed files, `update --dry-run` printed `Dry run. Nothing to change.` and the page held the title.
- **Passed** AC-10: `TestUpdateLeavesTheTeamsFilesAlone` covers the edited starter files and the unlinked page under `--force`. `TestStarterFilesBelongToTheTeam` and `TestPortalRecovery` passed: a deleted page returns with its defaults and no other file changes.
- **Passed** AC-11: `TestUpdateRefusesASymlinkedPortalFile` passed for the file and for its directory, with a dry run, an update and `--force`. The criterion names `docs/assets/js/sidebar.js`, which this change moved, and the test links `docs/assets/faber/sidebar.js`. By hand the update exited 1 with `refusing to update symlink at docs/assets/faber/sidebar.js` and the target kept its bytes.
- **Passed** AC-12: `TestUpdateIgnoresTheDirectoryName` and `TestPortalFilesAreTheSameEverywhere` passed: a copy under another name reports nothing to change, and two names with two docs languages produce the same portal files and the same digests.
- **Passed** AC-13: `TestEjectHandsThePortalBack` passed, and failed when the entries stayed in the manifest. By hand, after `docs eject` the manifest recorded eleven files, `git status` showed `.faber.json` alone and an edit to the theme left `faber check` passing. The test also moves a skill across a simulated release after the eject, with and without `--force`, and finds every file under `docs/` as it was.
- **Passed** AC-14: The published 0.2.0 binary (commit `55974b5`) refused the manifest of this build with `upgrade faber first` for nine commands, exit 1 each, and changed no file. `TestManifestReadsThePreviousSchema` passed.
- **Passed** AC-15: `make self-check` verified 19 managed files. One byte appended to `docs/assets/faber/sidebar.js` failed `TestOwnManagedFilesAreTheShippedOnes` and `bin/faber check`. The title, the description, the icon, the `og:` tags, the logo, the repository link and `comparison.css` are the same strings in `docs/index.html` as on `main`, and `comparison.js` moved from a script tag to `portal.plugins`. The three browser scripts exited 0 against this repository's `docs/`. The published site after the merge belongs to a later phase: section 6 of the plan keeps that item open.
- **Passed** AC-16: `make docs-check` passed inside `make ci-fast`. The managed-file table lists the eight portal files, and removing one row failed `TestDocsReferences`. The output shown for `docs init`, its refusal, the portal conflict and `docs eject` is what I saw the commands print.

#### Checks

**Revision.** `aef78ed` on `feat/update-docs-portal`, five commits over `main` (`55974b5`), read as `git diff main...HEAD`.

**What I ran.** `make ci-fast` exited 0: 0 lint issues, 91.1% coverage, the three documentation tests and `self-check` with 19 managed files verified. `make test-upgrade` exited 0. `make vuln` exited 0 with no vulnerability. `FuzzParse` ran 20 s and passed. `git diff --check main...HEAD` was clean. `scripts/test-portal.sh` exited 0 in five runs of five, and `scripts/test-mermaid.sh`, `scripts/test-adr.sh` and `scripts/test-comparison.sh` exited 0 against this repository's `docs/` served on `127.0.0.1:3131`. I ran the four browser scripts from copies whose only change is the prefix of the `agent-browser` session name. `make ci-full` is the three targets above, which I ran one by one.

**Requirements.** All thirteen functional requirements are met. NFR-01 and NFR-03 through NFR-08 hold. NFR-02 asks for a fixed list of portal paths and the code accepts any file directly inside `docs/assets/faber/`. The plan records why, and the safety property behind the requirement holds, but the requirement itself was left as written (REV-004). NFR-05 holds for the updater and for the portal files. For the starter files one check comes after the first write (REV-003). I found no scope creep: no `faber docs update`, no conversion of an earlier portal, no new dependency and no change to `.golangci.yml`.

**Architecture and boundaries.** One rule decides what Faber owns under `docs/`: `PortalFile` in `internal/manifest/manifest.go:192-195`. The updater (`internal/updater/run.go:195-196`) and the audit (`internal/audit/checker.go:99`) ask the same question, `RecordsPortal`, and load the same list, `templates.InstalledFiles`. The directory is named twice, in `internal/manifest` and in `internal/templates`, because the first may not import the second. `TestOwnManagedFilesAreTheShippedOnes` ties the two together: it fails when a shipped file is one the manifest would refuse. Ejecting does not reuse the code that removes retired files. `depguard` reported nothing.

**Correctness and safety of writes.** I built binaries stamped 0.3.0 and 0.4.0 and drove them through scratch repositories.
- *Links and wrong file types.* `docs init` refused, with the tree unchanged, a `docs/` that is a link, a `docs/internals` that is a link inside or outside the repository, a page or a starter file that is a link or a directory, a `docs/assets/faber` that is a link and a directory where a portal file belongs. `update` and `update --force` refused a linked portal file and a linked `docs/assets`, and the files behind the links kept their bytes. `docs eject` refused a linked `.faber.json`.
- *The team's files.* In a recorded portal, a file of the team directly inside `docs/assets/faber/` and a directory below it survived `update --force` across a release. A site the manifest does not record was never planned.
- *An interrupted run.* The order is portal files, then the manifest, then the starter files. A run that stops before the manifest leaves files with the shipped bytes and no record, and the next `docs init` records them as they are. A run that stops after it leaves a recorded portal without the team's files, and the next `docs init` writes them. For an update, a file already replaced equals the shipped one on the next run and its digest moves then. I put a repository into each of the three states and ran the command again: each finished the job, and `faber check` then verified 19 managed files. I did not kill a process halfway.
- *One late check.* A read-only directory where a starter file belongs is found after the portal is recorded (REV-003).
- *The version rule.* `docs init` applies it before it records. `docs eject` does not apply it at all (REV-002).

**The loader.** `portal.js` keeps the settings of the earlier page: every label of the two languages and all fifteen integrity hashes are the strings `main` had in the template, which I compared by program. In a browser the default page rendered in `en` and in `pt-BR` (the `lang` attribute is compared without case), a Go block was highlighted on the first load and the console stayed clean. A plugin and a language of the team that answer 404 did not stop the page. With `search: 'auto'`, a form Docsify accepts, the page and the search box still rendered. The shipped plugins, the team's plugins and Docsify run in that order because every queued script has `async = false`. No shipped script waits for `DOMContentLoaded`, which matters now that they are added after the parser. Two weaknesses are left: a setting of the wrong type blanks the site, and nothing tells a reader that Docsify itself failed to load (REV-008). The proof of the wait is REV-001.

**Schema 3 to 4.** The published 0.2.0 binary answered a manifest written by this build with `unsupported .faber.json schema_version 4 (this faber supports up to 3, upgrade faber first)` and exit 1 for `update`, `update --force`, `update --dry-run`, `check`, `docs init`, `config set`, `status`, `adr list` and `init`, and `git status` showed no change. This build read the schema 3 manifest of 0.2.0 and wrote 4 on the first `faber update`. The upgrade guide says that the commit which moves the schema must move the binary of CI too, and the commit that makes the change carries a `BREAKING CHANGE` footer.

**Test quality.** I applied sixteen single mutations to the production Go code. Nine failed a test: the rule that keeps a directory below Faber's out, the two places that decide whether a portal is part of the batch and of the check, the stop on a conflict in `docs init` and in `update`, the refusal of a page Faber did not write, the order of the two writes, the skip of a recorded portal and the removal of the entries on eject. Seven passed every Go test (REV-005). Two more checks held: one byte appended to this repository's `docs/assets/faber/sidebar.js` failed `TestOwnManagedFilesAreTheShippedOnes` and `bin/faber check`, and a portal row removed from the managed-file table failed `TestDocsReferences`. Of two mutations of the loader, one failed the browser script every time and the other is REV-001.

**Documentation and operability.** I followed `docs/guides/upgrades.md` literally in a repository whose portal the published 0.2.0 created, with a changed title. Every step worked and every output shown is what the commands printed (AC-09). The reports of `docs init`, of its refusal, of the portal conflict and of `docs eject` in the guides match the binary, and `TestDocumentedWorkflow` holds them there. The help of `faber docs`, `docs init`, `docs eject` and `update` is accurate. What I found is in REV-006 and REV-007.

**Recommended next steps.**

1. Make the wait provable (REV-001): give `scripts/test-portal.sh` one language file with a fixed delay, remove the wait once more and record the count of failing runs in the evidence of M05.CLOSE01.
2. Apply the version rule to `docs eject` and to `docs init` on a recorded portal (REV-002), and move the check of the starter files' parents ahead of the first write (REV-003). Each comes with the test named in its finding, and the same round can close the gaps of REV-005.
3. Reconcile the records and the pages: the note at NFR-02 and the row in ADR 0009 (REV-004), the reserved directory (REV-006) and the four texts (REV-007).
4. Decide on REV-008. None of its three items blocks a merge.
5. Ask for a re-evaluation of the new revision. Section 6 of the plan stays open until then, and its last item, the published site, belongs to the phase after the merge.

### EVAL-002

**The wait of the loader is proved, and three small findings stay open**

- **Verdict** approved
- **Reviewed** 2026-12-14 on 0a0daab
- **Limit** This verdict covers local verification. Remote CI, the pull request, the release and the published site are later phases and are not approved here.

<!-- faber:reviewed content sha256:4dc30fd4fe9cb6d08a653ecf3d03729c0eb496c3fe52cb2ca1607c7664ef2813 -->

#### Findings

- **Resolved** [REV-001](#rev-001): With the wait removed, `scripts/test-portal.sh` exited 1 in ten runs of ten, each on `page rendered before the late language: true`. The committed loader passed five of five. The late language now comes from a local server that answers after 1.5 s and forbids caching (`scripts/test-portal.sh:74-113`), so the race no longer depends on a CDN.
- **Resolved** [REV-002](#rev-002): On a manifest written by a 0.4.0 build, the 0.3.0 build ran `docs eject`, `docs eject --dry-run` and `docs init` with `docs/index.html` deleted. Each exited 1 with `refusing faber downgrade from 0.4.0 to 0.3.0` and the hint of `faber update`, and `git status` showed no write. A development build was refused with its own message and the same hint. A newer binary may eject, as `docs/reference/cli.md:237` now says. `TestPortalCommandsFollowTheVersionRule` fails when either command loses the rule. The last sentence of the finding, about dry runs, continues as REV-010.
- **Resolved** [REV-003](#rev-003): With `docs/internals/adr/` at mode 555, `docs init` and its dry run exited 1 with `cannot write docs/internals/adr/README.md under docs/internals/adr`, and the tree kept every byte, `.faber.json` included. `TestDocsInitChecksEveryDestinationFirst` fails when the check is removed and when the first, planning pass skips it.
- **Resolved** [REV-004](#rev-004): `requirements.md:67` holds a dated note under NFR-02 that names the directory rule, where it was decided and what it gives up. ADR 0009 lists the fixed list among the rejected alternatives with the same price. `faber status` still reads the requirements as recognized.
- **Resolved** [REV-005](#rev-005): Each of the seven mutations now fails a Go test: `TestSameReleaseRule`, `TestPortalCommandsRefuseAnotherRelease`, `TestPortalCommandsFollowTheVersionRule`, `TestPortalCommandsCheckEveryDestinationFirst`, `TestInterruptedPortalRecordsNothing` or `TestRecordingThePortalRaisesTheSchema`. Two things are left, and I do not hold the finding open for them. Swapping the two version rules where the commands call them passes every Go test, because a test binary is a development build that both rules refuse alike. `make test-upgrade` fails on each swap, and the workflow at `.github/workflows/ci.yml:60-70` runs it on every pull request (REV-009). And no test covers the line of `initSite` that hands the list of a stopped run to the report (`internal/cli/operations.go:327`).
- **Resolved** [REV-006](#rev-006): `docs/project/workspace.md:27` excludes `faber` where the topic rule is taught, `docs/project/documentation.md:61` tells a team to keep its files out of the directory and why, and ADR 0009 records the name as reserved. The `faber-docs` skill and `specs/README.md` still give the rule without the exception. They are the texts an agent reads first, and I leave that as a note.
- **Resolved** [REV-007](#rev-007): The four texts are changed and `make docs-check` passed. `AGENTS.md:23` and `plan.md:37` say `managed_files`, which only `internal/updater` assigns. The table under `docs init` in `docs/reference/cli.md` claims no count and lists five cases, and each left the tree unchanged when I tried it. The help of `faber update` names the place for an edit before `--force`. The help and the refusal of `docs init` name `docs/index.html`.
- **Partial** [REV-008](#rev-008): Items 1 and 2 are fixed. `portal.plugins` and `portal.languages` given as one string or one object, and `plugins` given as one function, each rendered the page, ran the plugin and highlighted the language. With Docsify blocked the page showed the new sentence in English, and the script checks it in Portuguese. With only a Prism language blocked no message appeared. A `null` inside a list still throws at `portal.js:185` and blanks the site, which the fix does not claim. Item 3, the fonts in the managed theme, is unchanged on purpose. It goes to the owner as a question and stays open here as a decision, not as a defect.

##### REV-009

**One row of the proof table names a test that cannot prove its claim**

- **Severity** minor

`docs/internals/architecture.md:125` reads "The portal commands follow the version rule of an update, and a newer binary may still eject" and names `TestPortalCommandsFollowTheVersionRule`. The table opens with "Every claim this documentation makes about the mechanics has a test that would fail if it stopped being true."

The test runs as a development build over a manifest that names 0.3.0, so it proves one case: a development build is refused. I made `EjectPortal` demand the binary's own release (`internal/updater/portal.go:136`), which refuses a newer binary, and every Go test passed. I made `docs init` accept a newer binary (`internal/updater/portal.go:74`), and every Go test passed. `make test-upgrade` exited 1 under both, at `scripts/test-upgrade.sh:186` and `scripts/test-upgrade.sh:70`.

The row is also loose about `docs init`, which is stricter than an update: it sends a newer binary to `faber update` first. "The version rule of an update" fits `docs eject` alone.

Impact: none on behavior. The claim is proven, by the script and not by the test the row names. A reader who trusts the row and merges the two rules into one sees `make ci-fast` pass.

Proof of a fix: the row names `make test-upgrade` for the cases a development build cannot reach, or "Reproduce an upgrade" lists them, and the row states the rule of each command.

##### REV-010

**A development build cannot preview the two portal commands**

- **Severity** suggestion

From a development build on a harness that a release installed, `faber update --dry-run` shows its plan and ends with `Preview only. Install faber 0.4.0 or newer to apply` (`internal/updater/run.go:121-126`). `docs/guides/upgrades.md:161` documents that. `faber docs init --dry-run` and `faber docs eject --dry-run` exit 1 with `a dev build cannot write to a harness installed by a release`, for a run that would write nothing. `TestPortalCommandsRefuseAnotherRelease` (`internal/cli/operations_test.go:627`) now holds that refusal in place. `docs/reference/cli.md:245` says a development build is refused "as `faber update` refuses them", which is true of the write and not of the dry run.

Impact: only someone who runs a build of this repository against an adopted project meets it. Either let the two dry runs preview as the update does, or say in the reference that they do not.

#### Criteria

- **Passed** AC-01: `TestDocsInitRecordsThePortal` passed in `make ci-fast`, and failed with `TestCheckHoldsThePortalToItsBaseline` and `TestPortalRecovery` when the audit ignored the portal. After the handover of AC-09 the 0.3.0 build printed `Recorded 8 portal files in .faber.json`, and `faber check` verified 19 managed files.
- **Passed** AC-02: `TestUpdateKeepsARecordedPortalCurrent` passed. `make test-upgrade` exited 0 across binaries stamped 0.0.2 and 0.0.3 with a recorded portal, and its repeat run reports 19 files unchanged.
- **Passed** AC-03: `TestPortalConflictStopsTheWholeUpdate` passed, and failed with five other tests when the stop on a conflict was removed from the update. By hand, a 0.4.0 build on a 0.3.0 portal with an edited theme exited 1 with `Conflict  docs/assets/faber/theme.css  locally modified` and `Stopped before writing. No files changed.`
- **Passed** AC-04: The same test passed for `--force`, and `make test-upgrade` compares the files with `cmp` after `update --force`. The fixes did not touch this path.
- **Passed** AC-05: `TestCheckHoldsThePortalToItsBaseline` and `TestPortalRecovery` passed. In a copy of this repository with one byte appended to a portal file, `faber check` answered `managed files differ from the recorded baseline: docs/assets/faber/sidebar.js`.
- **Passed** AC-06: `TestUpdateLeavesTheTeamsFilesAlone` passed. `scripts/test-portal.sh` exited 0 five times: the served page shows the title, the logo, the repository link and the accent color, runs the team's plugin and highlights both languages of the team. Its check of the wait now fails every time the wait is gone (REV-001).
- **Passed** AC-07: `TestTeamPageCarriesStaticMetadata` passed. The shipped `docs/index.html` changed in its first comment alone, which now says "This file belongs to the team".
- **Passed** AC-08: The second half of `TestUpdateLeavesTheTeamsFilesAlone` passed, and eight tests failed when the update planned a portal that the manifest does not record. `make test-upgrade` repeats the case with `diff -r` over `docs/`.
- **Passed** AC-09: With a portal created by the published 0.2.0 and a changed title, the 0.3.0 build ran `update` and changed `.faber.json` alone. `docs init` exited 1 with the message and the hint that `docs/guides/upgrades.md` prints in their new wording, and `git status` showed nothing else. After the guide's steps `docs check` and `check` passed with 19 managed files, `update --dry-run` printed `Dry run. Nothing to change.` and the new `docs/index.html` held the title.
- **Passed** AC-10: `TestStarterFilesBelongToTheTeam` and `TestPortalRecovery` passed, and three tests failed when `docs init` took a `docs/index.html` it did not create. By hand, a build restored a deleted `docs/index.html` in a portal of its own release as `Created 1 documentation file` and changed no other file.
- **Passed** AC-11: `TestUpdateRefusesASymlinkedPortalFile` passed for the file and for its directory. By hand `docs init` refused a linked `docs/assets/faber`, a linked `docs/`, a linked `docs/internals` and a linked `docs/index.html`, and a file outside the repository kept its bytes.
- **Passed** AC-12: `TestUpdateIgnoresTheDirectoryName` and `TestPortalFilesAreTheSameEverywhere` passed. The loader changed in this round, and this repository's copy and the shipped one are the same bytes.
- **Passed** AC-13: `TestEjectHandsThePortalBack` passed, and failed when the entries stayed in the manifest. By hand a 0.4.0 build ejected a 0.3.0 portal whose theme was edited: `.faber.json` alone changed, `faber check` passed with 11 files, and the update that had stopped on the edit then wrote the manifest and nothing under `docs/`.
- **Passed** AC-14: The published 0.2.0 binary refused a schema 4 manifest with `upgrade faber first` for `update`, `update --force`, `update --dry-run`, `check`, `docs init`, `config set`, `status`, `adr list` and `init`, exit 1 each, and `git status` showed no change. `TestManifestReadsThePreviousSchema` passed.
- **Passed** AC-15: `make self-check` verified 19 managed files with the new digest of the loader. In a copy, one byte appended to `docs/assets/faber/sidebar.js` failed `TestOwnManagedFilesAreTheShippedOnes`. The three browser scripts exited 0 against this repository's `docs/`. The published site after the merge belongs to a later phase: section 6 of the plan keeps that item open.
- **Passed** AC-16: `make docs-check` passed inside `make ci-fast`, with the five new rows of the proof table resolved to tests that exist. In a copy, removing the row of `search.js` from the managed-file table failed `TestDocsReferences`. The refusal of `docs init`, the portal conflict and the report of `docs eject` printed what the guides show.

#### Checks

**Revision.** 0a0daab on feat/update-docs-portal, three fix commits over aef78ed, read as git diff aef78ed..0a0daab.

No blocker and no major finding is open. Seven of the eight findings are closed, the major one among them, and I judged each by the proof its own text had named. One minor finding and two suggestions are open. One row of the proof table names a test that cannot prove its claim (REV-009). A development build cannot preview the two portal commands (REV-010). The fonts of REV-008 wait for the owner's answer. All sixteen criteria passed when I reran them on this revision.

This round turned on one question: with the wait removed from the loader, how many runs of the browser script still pass. None of ten. Each failed on `page rendered before the late language: true`, and the loader as committed passed five runs of five. I also measured why the result no longer follows the network. In the load that the script checks, Docsify came from the browser's cache in 17 ms, the page arrived at 34 ms and the late language at 1518 ms. A loader that does not wait renders about a second and a half too early.

I read `git diff aef78ed..0a0daab`, 32 files with 694 lines added and 106 removed. `make ci-fast` exited 0 with 0 lint issues, 91.5% coverage and 19 managed files verified. `make test-upgrade` and `make vuln` exited 0, and `FuzzParse` ran 15 s and passed. `scripts/test-mermaid.sh`, `scripts/test-adr.sh` and `scripts/test-comparison.sh` exited 0 against this repository's `docs/` on `127.0.0.1:3131`. `make ci-full` is the first three targets, which I ran one by one. The four browser scripts ran from copies whose only change is the prefix of the `agent-browser` session name.

No tracked file of the checkout changed in this round, not even for the length of a test. Every mutation ran in a copy of the committed tree under a `mktemp -d` directory: 27 single mutations of the Go code and one of the loader. Of the 27, 24 failed a Go test. The checkout held this record alone before and after.

I looked for what the fixes could have broken and found no defect. `docs init` and its dry run refused seventeen setups with the tree unchanged: read-only directories, links, a file where a directory belongs, a directory where a file belongs and a sidebar link that leads nowhere. A build stamped 0.4.0 ejected a 0.3.0 portal, and the same build was sent to `faber update` by `docs init`, with and without a recorded portal. Of nine shapes of the team's settings, the loader rendered the page for eight, and REV-008 names the ninth. The upgrade guide, followed literally from the published 0.2.0, printed what it shows.

**Recommended next steps.** To close this evaluation, change the row of REV-009, decide REV-010 and take the fonts of REV-008 to the owner. None of the three holds the merge. When M05.CLOSE01 is recorded, its evidence should carry the new count for the wait, ten failing runs of ten: the line of M01.VAL01 still reports the single run of the first round. Section 6 of the plan keeps its last item, the published site, for the phase after the merge.

### EVAL-003

**Only the fonts of the theme stay open, for the owner to decide**

- **Verdict** approved
- **Reviewed** 2026-12-14 on cf99032
- **Limit** This verdict covers local verification. Remote CI, the pull request, the release and the published site are later phases and are not approved here.

<!-- faber:reviewed content sha256:6af0a5b5e0b92b921384465b74ea2d7046c928440d396910e19b086c345d86d5 -->

#### Findings

- **Partial** [REV-008](#rev-008): The empty entry is fixed. A `null`, an `undefined`, an empty string or a `false` in `portal.plugins`, `portal.languages` or `plugins` is skipped. In four settings with such entries the page rendered and the team's plugin ran, and the team's language was highlighted in the three that name one. The script carries a `null` and fails without the skip. Item 3, the fonts in the managed theme, stays open as a decision for the owner and not as a defect.
- **Resolved** [REV-009](#rev-009): Both swaps now fail `TestPortalCommandsFollowTheVersionRule`. The test runs each command as an older, an equal, a newer and a development binary over a harness of 0.3.0, with and without a recorded portal, in a dry run and in a write. The row at `docs/internals/architecture.md:125` states the rule of each command. "Reproduce an upgrade" on that page says what `make test-upgrade` does today: three releases, a development build, a recorded portal and the portal commands as an older and as a newer binary.
- **Resolved** [REV-010](#rev-010): The behavior is as it was and the reference now says it, which is the second of the two ways the finding offered. `docs/reference/cli.md:237` and `docs/reference/cli.md:245` say that an older binary and a development build are refused in a dry run as well. On a 0.4.0 harness, a 0.3.0 build and a development build exited 1 for `docs eject`, `docs init` and the dry run of each, and wrote nothing. On a 0.3.0 harness, a 0.4.0 build was refused by `docs init` and its dry run and allowed to eject.

#### Criteria

- **Passed** AC-01: `RecordPortal` now calls `recordPortal` with the binary's release, and nothing else on this path changed. `TestDocsInitRecordsThePortal` passed in `make ci-fast`. After the handover of AC-09 the 0.3.0 build printed `Recorded 8 portal files in .faber.json`, and `faber check` verified 19 managed files.
- **Passed** AC-02: Outside this narrow pass, with the update code of `0a0daab`. `TestUpdateKeepsARecordedPortalCurrent` passed and `make test-upgrade` exited 0.
- **Passed** AC-03: Outside this narrow pass, with the same code. `TestPortalConflictStopsTheWholeUpdate` passed.
- **Passed** AC-04: Outside this narrow pass, with the same code. The same test passed for `--force`, and `make test-upgrade` compares the files with `cmp`.
- **Passed** AC-05: Outside this narrow pass, with the same code. `TestCheckHoldsThePortalToItsBaseline` and `TestPortalRecovery` passed, and `make self-check` verified the new digest of the loader.
- **Passed** AC-06: `TestUpdateLeavesTheTeamsFilesAlone` passed. `scripts/test-portal.sh` exited 0 five times, now with an empty entry in the team's list of languages, and failed every run without the wait.
- **Passed** AC-07: Outside this narrow pass. The shipped `docs/index.html` is unchanged and `TestTeamPageCarriesStaticMetadata` passed.
- **Passed** AC-08: Outside this narrow pass, with the same code. The second half of `TestUpdateLeavesTheTeamsFilesAlone` passed, and `make test-upgrade` repeats the case with `diff -r` over `docs/`.
- **Passed** AC-09: I repeated the walk. With a portal created by the published 0.2.0 and a changed title, a 0.3.0 build of this revision ran `update` and changed `.faber.json` alone. `docs init` exited 1 with the message and the hint the guide prints. After the guide's steps `docs check` and `check` passed with 19 managed files, and `update --dry-run` printed `Dry run. Nothing to change.`
- **Passed** AC-10: `internal/portal` changed in one comment. `TestStarterFilesBelongToTheTeam` and `TestPortalRecovery` passed.
- **Passed** AC-11: Outside this narrow pass, with the same code. `TestUpdateRefusesASymlinkedPortalFile` passed for the file and for its directory.
- **Passed** AC-12: `TestUpdateIgnoresTheDirectoryName` and `TestPortalFilesAreTheSameEverywhere` passed. The loader changed again, and this repository's copy and the shipped one are the same bytes.
- **Passed** AC-13: `TestEjectHandsThePortalBack` passed. `TestPortalCommandsFollowTheVersionRule` now ejects as a newer binary and finds every file in place and the manifest still on the release of the harness. By hand a 0.4.0 build ejected a 0.3.0 portal with `Stopped recording 8 portal files in .faber.json`, and `git status` showed `.faber.json` alone.
- **Passed** AC-14: The published 0.2.0 binary refused the schema 4 manifest of AC-09 with `upgrade faber first` for `update`, `update --force`, `update --dry-run`, `check`, `docs init`, `config set`, `status`, `adr list` and `init`, exit 1 each, and `git status` showed no change.
- **Passed** AC-15: `make self-check` verified 19 managed files and `TestOwnManagedFilesAreTheShippedOnes` passed. The three browser scripts exited 0 against this repository's `docs/` with the new loader. The published site after the merge belongs to a later phase: section 6 of the plan keeps that item open.
- **Passed** AC-16: `make docs-check` passed inside `make ci-fast`. The two rows of `docs/reference/cli.md` that changed say what stamped builds did, as the line of REV-010 reports, and each claim of "Reproduce an upgrade" has its lines in `scripts/test-upgrade.sh`.

#### Checks

**Revision.** Cf99032 on feat/update-docs-portal, one fix commit over 0a0daab, read as git diff 0a0daab..cf99032.

No blocker, no major and no minor finding is open. REV-009 and REV-010 are closed. One item of REV-008, a suggestion, stays open: the fonts in the managed theme, which wait for the owner's answer. This was a narrow pass over one commit, `git diff 0a0daab..cf99032`, 14 files with 150 lines added and 55 removed. I found no regression in it.

REV-009 was the reason for the commit, and I repeated my own proof. Two swaps of the version rules passed every Go test in the last round: `docs eject` demanding the binary's own release, and `docs init` accepting a newer binary. Both now fail `TestPortalCommandsFollowTheVersionRule`. Eight more mutations around the new seam each failed a test: either rule removed, either operation ignoring the release it is given, either public function naming a fixed release, the eject rewriting the release in the manifest, and a recorded portal skipping the rule. The seam is small. `recordPortal` and `ejectPortal` take the release as a value, the two exported functions pass `faber.Version()`, and a file compiled only for tests hands the pair to the test package.

`make ci-fast` exited 0 with 0 lint issues, 91.5% coverage and 19 managed files verified. `make test-upgrade` and `make vuln` exited 0. `scripts/test-portal.sh` passed five runs of five. With the wait removed it failed ten runs of ten on `page rendered before the late language: true`, so the proof of REV-001 holds on this revision. With the skip of empty entries removed it failed three runs of three: the page never rendered and the script timed out. The three browser scripts of this repository's site exited 0 on `127.0.0.1:3131`.

The method is the one of the last round. `make ci-full` is three targets that I ran one by one. The browser scripts ran from copies whose only change is the prefix of the session name. Every mutation ran in a copy of the committed tree under a `mktemp -d` directory, and no tracked file of the checkout changed.

Three things were left as they are on purpose. I record two as limits and not as findings. No test covers the line of `initSite` that hands the list of a stopped run to the report (`internal/cli/operations.go:328`). Both ends of that line are tested, and a seam opened for one line would cost more than it proves. The `faber-docs` skill and `specs/README.md` still give the image rule without the reserved name, while the two pages a person reads say it. The third is the fonts, under REV-008.

**Recommended next steps.** Nothing in this evaluation asks for a change. The fonts of REV-008 go to the owner. When M05.CLOSE01 is recorded, its evidence should carry the count for the wait on this revision, ten failing runs of ten.

### EVAL-004

**A team can turn the fonts off, and nothing proves the limit of the wait for them**

- **Verdict** approved
- **Reviewed** 2026-12-14 on ee62645
- **Limit** This verdict covers local verification. Remote CI, the pull request, the release and the published site are later phases and are not approved here.

<!-- faber:reviewed content sha256:de3f2517ea60e4554880346f19aab129f0f792c0052dac753159f644003f9182 -->

#### Findings

- **Resolved** [REV-008](#rev-008): Item 3 was the last one open. The owner chose a switch, and `ee62645` moves the request from the managed theme to the loader. A team turns it off with `portal.fonts: false` in its own page and keeps a portal that Faber updates. With the switch off I found no link, no declared face and no request to a Google host. Of the two early connections that the first evaluation found gone, one is back, to the host of the font files. The other host receives the request itself as soon as the loader runs, so a hint for it would gain nothing. The request starts 13 to 14 ms into the load, where the `@import` started it at 9 to 15 ms. The limit of the wait works and has no proof yet, which is REV-011.

##### REV-011

**Nothing proves the limit of the wait for the fonts**

- **Severity** minor

The loader ends its wait for the fonts in three ways: the style sheet loads, the request fails, or three seconds pass. `scripts/test-portal.sh` proves that the wait exists and proves none of the three ways out. Each of three changes passed the script twice: the timer removed, the `error` listener removed and the `load` listener removed. By hand each one shows. Without the timer, a host that never answers left the page with no script and no text 12 s into the load. Without the `error` listener, a refused request held the site for 3017 ms where the shipped loader took 18 ms. Without the `load` listener, the page waited 3013 ms although the fonts had answered at 289 ms, and the only sign in the script is a run of 12 to 13 s where it takes 7 to 8.

The timer is the part that matters. It is the one thing between a silent host and a blank site, and the comment in the loader promises it. The commit message lists what the script proves and the limit is not on that list, so no text claims a proof that is missing. The behavior is right on this revision. What is missing is the guard.

A proof needs no silent host and no network. A script in the test page that stops the `load` and `error` events of the fonts link in the capture phase leaves the loader without an answer. With it the shipped loader added its first script at 3013 to 3014 ms in three loads, and the loader without the timer had added none after 8 s. `agent-browser network route` gives the two quick ways out. With `--abort` the first script came at 18 ms. With `--body` it came at 17 to 18 ms, and a loader without the two listeners took 3019 ms. A bound of one second on the quick cases and a window of three to four seconds on the silent one would fail the three changes.

##### REV-012

**The plan's final validation names the revision before this commit**

- **Severity** minor

The plan is closed over `cf99032`. `plan.md:128` records M05.CLOSE01 on that revision and `plan.md:130` records the final validation on it, and the two items of section 6 at `plan.md:112` and `plan.md:113` are checked on that evidence. `ee62645` came later and changes the loader and the theme, two files every portal receives. The repository's rule is that a checked item is evidence from after the latest edit (`AGENTS.md:75`), and no line of the plan names a check that ran on `ee62645`.

The checks exist. This section reports them, and the commit message names `make test-portal`. One evidence line for `ee62645` closes the gap. The design paragraph at `plan.md:27` still says that the fonts move into the theme. It can stay as the record of what was planned, because the note under FR-08 says that the plan had put the request there.

#### Criteria

- **Passed** AC-01: Outside this narrow pass: no Go file changed. `TestDocsInitRecordsThePortal` passed in `make ci-fast`. A build of this revision stamped 0.3.0 created the portal of the hand probes, and its loader is the committed one byte for byte.
- **Passed** AC-02: Outside this narrow pass, with the same code. `TestUpdateKeepsARecordedPortalCurrent` passed and `make test-upgrade` exited 0.
- **Passed** AC-03: Outside this narrow pass, with the same code. `TestPortalConflictStopsTheWholeUpdate` passed.
- **Passed** AC-04: Outside this narrow pass, with the same code. The same test passed for `--force`, and `make test-upgrade` exited 0.
- **Passed** AC-05: Outside this narrow pass, with the same code. `TestCheckHoldsThePortalToItsBaseline` and `TestPortalRecovery` passed, and `make self-check` verified the new digests of the loader and of the theme.
- **Passed** AC-06: `TestUpdateLeavesTheTeamsFilesAlone` passed. `scripts/test-portal.sh` exited 0 six times, now with the new choice in the customized page. It failed every run with the switch removed, with the request removed and with either wait removed.
- **Passed** AC-07: Outside this narrow pass. The shipped `docs/index.html` is unchanged and `TestTeamPageCarriesStaticMetadata` passed.
- **Passed** AC-08: Outside this narrow pass, with the same code. The second half of `TestUpdateLeavesTheTeamsFilesAlone` passed and `make test-upgrade` exited 0.
- **Passed** AC-09: Outside this narrow pass. I did not repeat the walk by hand: no Go file and no line of the upgrade guide changed since the walk on `cf99032`. `make test-upgrade` exited 0 on this revision.
- **Passed** AC-10: Outside this narrow pass, with the same code. `TestStarterFilesBelongToTheTeam` and `TestPortalRecovery` passed.
- **Passed** AC-11: Outside this narrow pass, with the same code. `TestUpdateRefusesASymlinkedPortalFile` passed.
- **Passed** AC-12: `TestUpdateIgnoresTheDirectoryName` and `TestPortalFilesAreTheSameEverywhere` passed. The loader and the theme changed, and `cmp` finds this repository's copies and the shipped ones to be the same bytes.
- **Passed** AC-13: Outside this narrow pass, with the same code. `TestEjectHandsThePortalBack` and `TestPortalCommandsFollowTheVersionRule` passed.
- **Passed** AC-14: Outside this narrow pass. I did not repeat the nine commands of the published 0.2.0 binary by hand: the manifest code is the one of `cf99032`. `make test-upgrade`, which runs the commands as an older binary over a newer harness, exited 0.
- **Passed** AC-15: `make self-check` verified 19 managed files with the two new digests and `TestOwnManagedFilesAreTheShippedOnes` passed. The three browser scripts exited 0 twice each against this repository's `docs/`, and its site loads and measures its diagrams as it did with the `@import`. The published site after the merge belongs to a later phase.
- **Passed** AC-16: `make docs-check` passed inside `make ci-fast`, with the new link from the list of network requests to the section of the table. The texts say what the loader does, as the paragraph on them reports.

#### Checks

**Revision.** Ee62645 on feat/update-docs-portal, one commit over cc2d454, read as git diff cc2d454..ee62645.

No blocker and no major finding is open. REV-008 is closed: the owner chose a switch, and the switch does what the commit says. Two minor findings are new, REV-011 and REV-012. One is a missing proof and the other a stale line of the plan. Neither is a defect of the product and neither holds the merge. This was a narrow pass over one commit, `git diff cc2d454..ee62645`, 10 files with 103 lines added and 16 removed. No Go file changed. `cc2d454` closed the plan and added this record, and touched no product file.

**The request.** The theme asks the network for nothing. It has no `@import` and no `@font-face`, and its two `url(` values are inline images. The loader adds two links to the head: an early connection to `fonts.gstatic.com` and the style sheet from `fonts.googleapis.com`. On a new portal the browser's network log showed one request to `fonts.googleapis.com` and two to `fonts.gstatic.com`, and the page declared 13 faces, Inter among them. With `portal.fonts: false` the page had neither link and no face, and the log named no Google host. The page rendered, the diagram drew and every label fitted its box. Only the value `false` turns the request off: with `0`, the text `"false"`, `null` and `true` the loader asked for the fonts. The table says to set it to `false`, so the text and the loader agree.

**The order.** The claim of the commit is true, and it matters. In eight cold loads the style sheet answered between 257 and 296 ms and the loader added its first script 1 or 2 ms later. With the wait removed, three of the five labels of a test diagram came out 7.7 to 10.6 px wider than the room Mermaid had measured for them, in three loads of three. With the shipped loader every label fitted. So did every label with the fonts off, because the renderer then measures with the font the page shows.

The observer in `scripts/test-portal.sh` does not follow the network. The browser reports the answer about a style sheet after the loader's script has ended, and a loader that does not wait adds its scripts before it ends. The script passed six runs of six. Without the wait it failed five runs of five, each on `web fonts answered before the first script: false`. Two limits remain, and both can only raise a false alarm. The script now needs Google Fonts as well as jsDelivr, because the default site must load the sheet and declare Inter. And an answer that takes more than three seconds reads as `false`. No CI job runs this script.

**The limit.** I pointed the loader of a scratch portal at a local host that accepts the connection and never answers. It held the site for three seconds. In 23 loads the loader added its first script between 3012 and 3024 ms. The text of the page followed within 0.3 s in 22 of them. In one it came at 6230 ms, although the first script had been added at 3013 ms. I could not find the cause: in the 20 loads that followed I listed every resource slower than half a second, and there was none and no such delay. The loader had let go at three seconds in that load too, so I record it as one unexplained measurement and not as a finding. With the timer removed, the same host left the page without a script and without text 12 s after the load began. The earlier theme had no limit: with its `@import` pointed at that host, the site of `cc2d454` had no Docsify, no text and no first paint after 12 s. A refused request ends the wait at once: the `error` event came at 17 ms and the first script at 18 ms.

**Regression.** I found none. I served this repository's `docs/` as of `cc2d454` and as of `ee62645` side by side and opened `/workflow/harness` in a new browser three times each. The fonts answered at 264 to 298 ms before and at 281 to 286 ms after. The request for Docsify started at 267 to 301 ms before and at 284 to 288 ms after. The first contentful paint came at 344 to 404 ms before and at 352 to 388 ms after. The ten labels of the page's diagrams fitted their boxes in all six loads. `test-mermaid.sh`, `test-adr.sh` and `test-comparison.sh` exited 0 twice each on `127.0.0.1:3131`.

**Each part removed.** I ran `scripts/test-portal.sh` against nine changes of the loader.

| Removed from the loader | Runs that failed | First failure |
|---|---|---|
| The wait for the answer about the fonts | 5 of 5 | `web fonts answered before the first script: false` |
| The switch: the request is always made | 2 of 2 | `a link to the web fonts is in the page` |
| The default: the request is made only when asked for | 2 of 2 | `the style sheet of the web fonts did not load` |
| The request for the style sheet | 2 of 2 | `the style sheet of the web fonts did not load` |
| The early connection | 2 of 2 | `no early connection to the host of the font files` |
| The wait of the page for the queue, the proof of REV-001 | 5 of 5 | `page rendered before the late language: true` |
| The three-second timer | 0 of 2 | none |
| The `error` listener | 0 of 2 | none |
| The `load` listener | 0 of 2 | none |

The wait, the switch, the request and the early connection are proved. The last three rows are REV-011.

**The texts.** They say what the product does. The new row of the table in `docs/project/documentation.md` gives the setting and its effect, and the sentence above it that lists the network requests links to the section of that table. The sentence in ADR 0009 states the reason for the place of the request: inside the theme, the only way out was to eject the portal. The note under FR-08 is dated, names REV-008 and says where the plan had put the request. The row of the loader in `docs/reference/manifest.md` names the request. One comment line of the loader, `portal.js:180`, now runs to 129 columns where its neighbours stop at 90. It is cosmetic and I raise no finding for it.

`make ci-fast` exited 0 with 0 lint issues, 91.5% coverage and 19 managed files verified. `make test-upgrade` and `make vuln` exited 0. `git diff --check cc2d454..ee62645` is clean. I did not run the fuzz target, because no Go file changed.

The method is the one of the earlier rounds. The browser scripts ran from copies whose only change is the prefix of the session name. Every mutation ran in a copy of the committed tree under a `mktemp -d` directory or in a scratch portal under `.work/tmp/`, and no tracked file of the checkout changed. The hand probes used a portal created by a build of this revision stamped 0.3.0, served on a free port, with a script in the page that records when the fonts answered, when the loader added its first script and when the text of the page appeared.

**Recommended next steps.** Nothing here holds the merge. REV-012 is one line of the plan and is best recorded before the push, since the pull request shows the plan. REV-011 is a proof to add to `scripts/test-portal.sh`, in the pull request or after it.

### EVAL-005

**The limit of the wait is proved, and the test of the tints sees one spelling**

- **Verdict** approved
- **Reviewed** 2026-12-14 on 48f69b1
- **Limit** This verdict covers local verification. Remote CI, the pull request, the release and the published site are later phases and are not approved here.

<!-- faber:reviewed content sha256:e02c74646b89f4414b9b0011ab50b339424dee0f4a390085f5406fa11f3abcd0 -->

#### Findings

- **Resolved** [REV-011](#rev-011): The three changes that passed the script in the last round now fail it in every run: no timer, no `error` listener and no `load` listener, three runs of three each. A limit of six seconds and one of one second fail as well. The script proves the three ways out as the finding proposed: a refused request at the start, the loaded style sheet in the customized page, and a page that stops the answer before it reaches the loader. Its three limits held in 26 runs of the loader as shipped, 8 of them with every core busy.
- **Resolved** [REV-012](#rev-012): The last line of `plan.md` records the final validation on `48f69b1` and says that the two checked items of section 6 now rest on it. Eight of its ten statements match what I ran, and the two I could not verify are named in the table above. The line is in the working tree, with sha256 `69bd63f4…` for the file, and is to be committed with this record.

##### REV-013

**The test of the tints sees one spelling of a literal color**

- **Severity** minor

`TestThemeMixesItsTintsFromTheAccent` builds one string from the accent, `rgba(56, 189, 248,`, and fails when a line of the theme holds it (`internal/templates/portal_test.go:39-41`). That is the spelling the theme used, and the nine values written back that way each fail the test. A tint written another way passes it. Six did: the table row as `#38bdf80d`, as `rgb(56 189 248 / 5%)` and as `color-mix(in srgb, #38bdf8 5%, transparent)`, the note as `#38bdf80f`, and the selection as `rgba(56,189,248,0.28)` and as `#38BDF847`.

The browser script covers three of the nine values in any spelling: the note and the two variables. With the note as `#38bdf80f` it failed on `tint of a note`. It reads none of the other six rules. With the table row as `#38bdf80d` the test and the script both passed, and that site would keep the shipped blue under the pointer.

The row at `docs/internals/architecture.md:130` gives this test as the proof that one variable moves every tint of the accent, in a table that promises a test that would fail if the claim stopped being true (`docs/internals/architecture.md:87`). The test proves less than the row says. Either the test looks for the channels of the accent in any spelling and allows the lines that own them, which are `--accent`, the three `--status-proposed` values and the syntax color at `theme.css:1111`, or the row says what the test proves.

##### REV-014

**Two other colors of a team still meet the shipped ones**

- **Severity** suggestion

Neither is a regression, and the commit claims neither: its subject is the tints of the accent in the theme.

- The important note and the warning card of a decision record draw a literal amber wash under a border that follows `--warn-accent` (`theme.css:875-876` and `theme.css:2158-2159`). It is the slip this commit removes for the accent. In a site with `--warn-accent: #22c55e` the important note had `rgba(245, 158, 11, 0.08)` under a border of `rgb(34, 197, 94)`.
- The border of a diagram node is the shipped accent, written in the script (`mermaid.js:56` and `mermaid.js:66`). In a site with `--accent: #f59e0b` the node kept a border of `rgb(56, 189, 248)`. No variable of the theme reaches it.

The washes of the three dark surfaces are literal as well, 14 of them. That matters only to a team that replaces the surfaces of a theme that is dark by design.

#### Criteria

- **Passed** AC-01: `TestDocsInitRecordsThePortal` passed in `make ci-fast`. In the walk of AC-09 the 0.3.0 build printed `Recorded 8 portal files in .faber.json`.
- **Passed** AC-02: Outside this narrow pass, with the same code. `TestUpdateKeepsARecordedPortalCurrent` passed and `make test-upgrade` exited 0.
- **Passed** AC-03: Outside this narrow pass, with the same code. `TestPortalConflictStopsTheWholeUpdate` passed.
- **Passed** AC-04: Outside this narrow pass, with the same code. The same test passed for `--force`, and `make test-upgrade` exited 0.
- **Passed** AC-05: Outside this narrow pass, with the same code. `TestCheckHoldsThePortalToItsBaseline` and `TestPortalRecovery` passed, and `make self-check` verified the new digests of the loader and of the theme.
- **Passed** AC-06: `TestUpdateLeavesTheTeamsFilesAlone` passed and `scripts/test-portal.sh` exited 0 ten times. The criterion names a customization that overrides the accent color. The script now reads what is drawn with that color, the tint of a note and the two variables, and the nine values follow it. Before `48f69b1` they did not. My earlier passes on this criterion read the variable alone, as the script did, and missed it.
- **Passed** AC-07: Outside this narrow pass. The shipped `docs/index.html` is unchanged and `TestTeamPageCarriesStaticMetadata` passed.
- **Passed** AC-08: Outside this narrow pass, with the same code. The second half of `TestUpdateLeavesTheTeamsFilesAlone` passed and `make test-upgrade` exited 0.
- **Passed** AC-09: I repeated the walk with a build of `48f69b1` stamped 0.3.0. On a portal created by the published 0.2.0, with a changed title, `update` changed `.faber.json` alone. `docs init` exited 1 with the message and the hint the guide prints. After the guide's steps `docs check` and `check` passed with 19 managed files, `update --dry-run` printed `Dry run. Nothing to change.` and the title was kept. The loader and the theme of that portal are the committed ones byte for byte.
- **Passed** AC-10: Outside this narrow pass, with the same code. `TestStarterFilesBelongToTheTeam` and `TestPortalRecovery` passed.
- **Passed** AC-11: Outside this narrow pass, with the same code. `TestUpdateRefusesASymlinkedPortalFile` passed.
- **Passed** AC-12: `TestUpdateIgnoresTheDirectoryName` and `TestPortalFilesAreTheSameEverywhere` passed. The loader and the theme changed again, and `cmp` finds this repository's copies and the shipped ones to be the same bytes.
- **Passed** AC-13: Outside this narrow pass, with the same code. `TestEjectHandsThePortalBack` and `TestPortalCommandsFollowTheVersionRule` passed.
- **Passed** AC-14: The published 0.2.0 binary refused the schema 4 manifest of AC-09 with `upgrade faber first` for `update`, `update --force`, `update --dry-run`, `check`, `docs init`, `config set`, `status`, `adr list` and `init`, exit 1 each, and `git status` showed no change.
- **Passed** AC-15: `make self-check` verified 19 managed files with the two new digests and `TestOwnManagedFilesAreTheShippedOnes` passed. The three browser scripts exited 0 twice each against this repository's `docs/`, and its site draws as it did before the tints were mixed. The published site after the merge belongs to a later phase.
- **Passed** AC-16: `make docs-check` passed inside `make ci-fast`, with the new row of the proof table and the test it names. The new sentence of `docs/project/documentation.md` says what the theme does: the tints follow `--accent`, and `--accent-hover` is a color of its own at `theme.css:21`. How much the test behind the new row proves is REV-013.

#### Checks

**Revision.** 48f69b1 on feat/update-docs-portal, two commits over ee62645, read as git diff ee62645..48f69b1 with the uncommitted evidence line of plan.md.

No blocker and no major finding is open. REV-011 and REV-012 are closed. Two findings are new: REV-013, minor, and REV-014, a suggestion. Neither comes from a defect that these two commits add, and neither holds the push or the merge. The scope was `git diff ee62645..48f69b1`, 9 files with 134 lines added and 34 removed, and the uncommitted change of `plan.md`, one evidence line.

**The ways out of the wait (`a1c075a`).** I repeated the three changes of the last round and each now fails the script in every run. So do the six that failed before and two new ones around the limit.

| Change to the loader | Runs that failed | First failure |
|---|---|---|
| No timer | 3 of 3 | `Wait timed out after 25000ms`: the page never renders |
| A limit of six seconds | 3 of 3 | `without an answer about the fonts the first script came at 6010 ms` |
| A limit of one second | 2 of 2 | `without an answer about the fonts the first script came at 1012 ms` |
| No `error` listener | 3 of 3 | `after a refused request the first script started at 3017 ms` |
| No `load` listener | 3 of 3 | `the fonts had loaded and the first script still came at 3011 ms` |
| No wait for the answer about the fonts | 5 of 5 | `web fonts answered before the first script: false` |
| No wait of the page for the queue | 5 of 5 | `page rendered before the late language: true` |
| The switch ignored | 2 of 2 | `a link to the web fonts is in the page` |
| The request made only when asked for | 2 of 2 | `the request for the fonts was not refused: 0 faces` |
| No request for the style sheet | 2 of 2 | `the request for the fonts was not refused: 0 faces` |
| No early connection | 2 of 2 | `no early connection to the host of the font files` |

Unchanged, the script passed ten runs of ten.

**The time limits.** I found no false alarm, and the margins are wide. A copy of the script that prints its three times ran eight times on an idle machine and eight times with every one of the 24 cores busy and the race tests running in a loop. All sixteen passed.

| Limit of the script | Idle | Every core busy |
|---|---|---|
| After a refused request, the first script starts under 1000 ms | 17 to 23 ms | 22 to 44 ms |
| With the style sheet loaded, the first script comes under 1500 ms | 12 to 14 ms | 20 to 32 ms |
| Without an answer, the first script comes from 3000 to 4000 ms | 3010 to 3012 ms | 3016 to 3036 ms |

The lower edge of the last window cannot be crossed: the timer starts about 10 ms into the load and does not fire early. The second limit does not follow the speed of Google Fonts in practice. By then the browser holds a copy of the style sheet from the default site, and the sheet answered within 3 ms in all sixteen runs. A browser that kept no copy would wait for the network there, and an answer slower than a second and a half would raise a false alarm. The default site still needs Google Fonts to answer, as in the last round. One message names the wrong cause: when the page has no link to the fonts at all, the first block says that the request "was not refused". It still fails, which is what counts.

**The tints (`48f69b1`).** The commit does what it says. The theme mixes nine values from `--accent`: two variables and seven rules. I served the site of `ee62645` and of `48f69b1` side by side, resolved each of the nine declarations and painted the result over the page background.

| Where | Share of the accent | Painted, shipped accent, before and after | Painted with `--accent: #f59e0b`, before | The same, after |
|---|---|---|---|---|
| `--accent-soft` | 12% | 16 36 50 | 16 36 50 | 39 32 21 |
| `--accent-ring` | 28% | 23 63 85 | 23 63 85 | 75 54 19 |
| `::selection` | 28% | 23 63 85 | 23 63 85 | 75 54 19 |
| A search match | 24% | 21 56 76 | 21 56 76 | 67 49 20 |
| The count of the current catalog | 14% | 17 39 54 | 17 39 54 | 44 34 21 |
| The current section of the sidebar | 7% | 14 26 39 | 14 26 39 | 27 24 22 |
| A note or a quotation | 6% | 13 25 36 | 13 25 36 | 24 23 22 |
| The table row under the pointer | 5% | 13 24 34 | 13 24 34 | 22 22 22 |
| The primary button of the catalog, under the pointer or the keyboard | 20% | 19 50 68 | 19 50 68 | 57 44 20 |

With the shipped accent every value paints the same color as before. With another accent the earlier theme kept the shipped blue in all nine, and the new one follows. I read the same on real elements: a selection, the current section of the sidebar, a row under the pointer, a search match, the count of the catalog, a note in a scratch portal, and the primary button under the pointer and under keyboard focus. This repository's catalog does not show that button, so I added one to the page. Before the commit the button showed the defect plainly, an orange border around a blue fill.

I found no visual regression. Captures of 1440 by 900 pixels of the two revisions had no differing pixel on eight pages and states: the comparison page, the manifest reference, the catalog, a decision record, a current section of the sidebar, a selected page, search results and a row under the pointer. The content area of the catalog with the primary button under the pointer and under the keyboard had none either. The sidebar of those two captures was scrolled one pixel apart, so I left it out of the comparison. The home page and the harness page, which draw diagrams, differed by 2 to 3 pixels, and two captures of the same revision differ by as much. I compared the two revisions served locally, which isolates this commit, and did not open the published site.

One thing changed that no capture shows. The browser now reports a tint as `color(srgb 0.219608 0.741176 0.972549 / 0.12)` where it reported `rgba(56, 189, 248, 0.12)`. It is the same color, but a transition to or from it passes through Oklab and no longer through sRGB: I read `oklab(0.753499 -0.0842684 -0.11049 / 0.0699125)` in the middle of one. Both ends of each transition are the colors of the table.

`TestThemeMixesItsTintsFromTheAccent` failed for each of the nine values written back as it was, and for `--accent-soft` mixed from a literal color. The script failed for the note and for the two variables. Six other spellings of a literal tint passed the test, which is REV-013.

**Compatibility of `color-mix()`.** I see no problem. Chrome and Edge have it since 111, Firefox since 113 and Safari since 16.2, all from the first half of 2023 or earlier. The theme already used `:has()`, which reached every engine only in December 2023. In an older browser the seven tints and what is drawn with the two variables lose their color, and the search field and the filter of the catalog lose the ring around them when focused, while the border still turns to the accent. Text and layout are not touched. I reason this from the rules of the theme and did not run such a browser. No script of the portal reads the two variables.

**The line of the plan.** What it states matches what I could verify.

| The line states | What I found |
|---|---|
| `make ci-full` on `48f69b1`: exit 0, 0 lint issues, coverage 91.5% | The three targets one by one: `make ci-fast` exit 0 with 0 issues, 91.5% and 19 managed files, `make test-upgrade` exit 0, `make vuln` exit 0 |
| Nine single changes to the loader each failed `make test-portal` | The nine failed every run, as the first table shows |
| The loader as shipped passed 10 runs of 10 | 10 of 10, and 16 of 16 of the copy that prints its times |
| A literal tint failed the Go test and `make test-portal` | True for the note and the two variables. For the other six rules the Go test fails and the script passes |
| The three browser scripts passed | `test-mermaid.sh`, `test-adr.sh` and `test-comparison.sh` exited 0 twice each on `127.0.0.1:3131` |
| `make ci-fast` passed on each of the thirteen commits | Exit 0 on each of the thirteen, from `3055c98` to `48f69b1`, in a clone under a `mktemp -d` directory |
| AC-09 and AC-14 repeated with a build of `48f69b1` | I repeated both, with the results under those two criteria |
| The third re-evaluation approved `ee62645` and closed REV-008 | It did |
| Four pages differ from the published site by 0 to 3 pixels | Not verified against the published site. The two revisions served locally differ by 0 to 3 pixels |
| Another product's gate passed with a build of `ee62645` | Not verified. Nothing that `faber init` installs changed after `ee62645` |

`bin/faber plan check` exited 0 on the file with that line. `git diff --check` is clean for the two commits and for `plan.md`.

The method is the one of the earlier rounds. The browser scripts ran from copies whose only change is the prefix of the session name, and one copy also prints three times. Every mutation ran in a copy of the committed tree under a `mktemp -d` directory. The thirteen runs of `make ci-fast` used a clone in that directory and not a worktree. No tracked file of the checkout changed besides this record.

**Recommended next steps.** Nothing here holds the push or the merge. REV-013 is a test to widen or a row to narrow, and REV-014 is for a later change.

### EVAL-006

**The test of the tints sees every spelling, and one literal can still pass it**

- **Verdict** approved
- **Reviewed** 2026-12-14 on cecf64e
- **Limit** This verdict covers local verification. Remote CI, the pull request, the release and the published site are later phases and are not approved here.

<!-- faber:reviewed content sha256:94f37a4fb4bf45e57cc13501549f566e9b3f589678c10220eb1aff3e00afb646 -->

#### Findings

- **Resolved** [REV-013](#rev-013): The six spellings of the finding now fail the test, and nine more with them. The test reads the color that `--accent` and `--warn-accent` declare and refuses it as hex digits in either case, with or without an alpha, and as the channels of `rgb()` or `rgba()` with commas or spaces. The row of the proof table names those two forms and no longer promises more than the test proves, except for the case of REV-015.
- **Resolved** [REV-014](#rev-014): The first item is fixed: the important note, the highlighter and the warning card are mixed from `--warn-accent`, follow a team's color and draw as before with the shipped one. The second item stays by decision, and the documentation now tells a team that the variables do not reach a diagram. A way to change that palette is left for a later spec.

##### REV-015

**A variable declared inside a rule carries a literal past the test**

- **Severity** suggestion

The test allows every line that starts with `--`, in any rule (`internal/templates/portal_test.go:55`). The lines it means to allow are the two palettes, at the top of the theme and in the block for print, and both are in a rule named `:root`. With `--row: #38bdf80d;` and `background: var(--row);` in the rule of the table row, the test passed, while the row of the proof table says that no rule writes the accent in hex digits. The theme declares no variable inside another rule today, so nothing is wrong in the product. Allowing those lines only inside `:root` would close it: the loop already keeps the selector of the rule it is in.

#### Criteria

- **Passed** AC-01: Outside this narrow pass: the commit changes no Go file but a test. `TestDocsInitRecordsThePortal` passed in `make ci-fast`. A build of this revision stamped 0.3.0 created the scratch portal of this round, and its theme is the committed one byte for byte.
- **Passed** AC-02: Outside this narrow pass, with the same code. `TestUpdateKeepsARecordedPortalCurrent` passed and `make test-upgrade` exited 0.
- **Passed** AC-03: Outside this narrow pass, with the same code. `TestPortalConflictStopsTheWholeUpdate` passed.
- **Passed** AC-04: Outside this narrow pass, with the same code. The same test passed for `--force`, and `make test-upgrade` exited 0.
- **Passed** AC-05: Outside this narrow pass, with the same code. `TestCheckHoldsThePortalToItsBaseline` and `TestPortalRecovery` passed, and `make self-check` verified the new digest of the theme.
- **Passed** AC-06: `TestUpdateLeavesTheTeamsFilesAlone` passed and `scripts/test-portal.sh` exited 0 five times. The customized page of the script now sets a warning color as well, and the wash of its important note follows it.
- **Passed** AC-07: Outside this narrow pass. The shipped `docs/index.html` is unchanged and `TestTeamPageCarriesStaticMetadata` passed.
- **Passed** AC-08: Outside this narrow pass, with the same code. The second half of `TestUpdateLeavesTheTeamsFilesAlone` passed and `make test-upgrade` exited 0.
- **Passed** AC-09: Outside this narrow pass. I did not repeat the walk: the commit changes the theme and a test, and the walk on `48f69b1` holds for the commands. `make test-upgrade` exited 0 on this revision.
- **Passed** AC-10: Outside this narrow pass, with the same code. `TestStarterFilesBelongToTheTeam` and `TestPortalRecovery` passed.
- **Passed** AC-11: Outside this narrow pass, with the same code. `TestUpdateRefusesASymlinkedPortalFile` passed.
- **Passed** AC-12: `TestUpdateIgnoresTheDirectoryName` and `TestPortalFilesAreTheSameEverywhere` passed. The theme changed again, and `cmp` finds this repository's copy and the shipped one to be the same bytes.
- **Passed** AC-13: Outside this narrow pass, with the same code. `TestEjectHandsThePortalBack` and `TestPortalCommandsFollowTheVersionRule` passed.
- **Passed** AC-14: Outside this narrow pass. I did not repeat the nine commands of the published 0.2.0 binary: the manifest code is the one of `48f69b1`, where I ran them. `make test-upgrade` exited 0.
- **Passed** AC-15: `make self-check` verified 19 managed files with the new digest of the theme and `TestOwnManagedFilesAreTheShippedOnes` passed. The three browser scripts exited 0 twice each against this repository's `docs/`, and four of its pages have no differing pixel against `48f69b1`. The published site after the merge belongs to a later phase.
- **Passed** AC-16: `make docs-check` passed inside `make ci-fast`, with the new name of the test in the proof table. The row says what the test looks for, and the sentence added to `docs/project/documentation.md` says what a team's variables reach and what they do not.

#### Checks

**Revision.** Cecf64e on feat/update-docs-portal, one commit over 48f69b1, read as git diff 48f69b1..cecf64e with the uncommitted last line of plan.md.

No blocker, no major and no minor finding is open. REV-013 and REV-014 are closed. One suggestion is new, REV-015, and it does not hold the merge. This was a narrow pass over one commit, `git diff 48f69b1..cecf64e`, 7 files with 64 lines added and 36 removed, and over the new last line of `plan.md`. One figure of my last section had the wrong unit, and I correct it below.

**The test (REV-013).** The six spellings that passed in the last round now fail `TestThemeMixesEveryTintFromItsVariable`, each with the line of the theme and the variable it copies. Nine more fail as well: the earlier spelling of the accent and of the three washes of the warning color, the warning color as hex digits and as `rgb()` with spaces, `--accent-soft` as hex digits, a border in the plain accent, and `RGBA(56 , 189 , 248 , .05)`.

I looked for spellings that still pass and found eight.

| Written in the rule of the table row | Why the test passes |
|---|---|
| `rgb(21.96% 74.12% 97.25% / 5%)` | The channels are percentages |
| `rgba(56.0, 189.0, 248.0, 0.05)` | The channels have decimals |
| `hsl(198.4 93.2% 59.6% / 0.05)` | Another color function |
| `color(srgb 0.2196 0.7412 0.9725 / 0.05)` | Another color function |
| `rgb(56 189 248 / 5%)` with tabs between the channels | The test expects a comma or a space |
| `rgba(56,` and `189, 248, 0.05)` on two lines | The test reads one line at a time |
| `--row: #38bdf80d;` and `background: var(--row);` | A line that starts with `--` is allowed in any rule |
| `#38bdf80d`, with `.token.none,` put first in the selector | A rule that starts with `.token.` is allowed |

The row at `docs/internals/architecture.md:130` now names hex digits and `rgb()` channels, so the two other color functions are outside what it claims, and four more need a spelling nobody writes by accident. One contradicts the row as it is written, the variable declared inside a rule, and it is REV-015.

**The three washes (REV-014).** The important note, the highlighter and the warning card of a decision record now follow `--warn-accent`. I built a scratch portal with a superseded decision and a page with the three, and served it with the theme of `48f69b1`, with the theme of this commit and with a third theme that puts the mixed color into the gradient as a stop.

| Element | Before, any warning color | After, shipped color | After, `--warn-accent: #22c55e` |
|---|---|---|---|
| Important note | `rgba(245, 158, 11, 0.08)` | `color(srgb 0.960784 0.619608 0.0431373 / 0.08)` | `color(srgb 0.133333 0.772549 0.368627 / 0.08)` |
| Highlighter | `rgba(245, 158, 11, 0.25)` | the same color at 0.25 | the team's color at 0.25 |
| Warning card | a gradient from `rgba(245, 158, 11, 0.09)` to the surface | a gradient from transparent to the surface over the shipped color at 0.09 | the same gradient over the team's color at 0.09 |

Before the commit the note kept the amber wash under a green border when a team changed the color. After it the wash, the highlighter and the card are green.

With the shipped color the drawing is the one it was. A capture of the page with the note and the highlighter has no differing pixel between the two themes. The card differs in 11,227 of its 60,420 pixels by at most 2 levels of 255 in a channel, which no eye sees. With the mixed color as a stop of the gradient it differed in 18,784 pixels by up to 6 levels. Both numbers of the commit message are the ones I measured. The layer is also the same picture on paper: a fade from transparent to the surface over the wash composes to the same color at every point as the earlier fade from the wash to the surface.

This repository's site shows none of the three, and it draws as before. Four pages have no differing pixel between `48f69b1` and this commit: the manifest reference, the catalog, a decision record and the comparison page. The home page and the harness page differ in 485 and 302 pixels, and two captures of this commit differ in 467 and 302.

`scripts/test-portal.sh` passed five runs of five. With the wash of the important note as `rgba(245, 158, 11, 0.08)` it failed two runs of two on `wash of a warning`, and with `#f59e0b14` one of one. It does not read the highlighter or the card: with either written as a literal the script passed and the Go test failed.

The second part of REV-014 stays as it was, on purpose. `docs/project/documentation.md` now says that a diagram keeps the palette of the portal and that the variables of the theme do not reach it, which is what I measured in the last round. The 14 washes of the dark surfaces stay as well.

**A correction to my last section.** I wrote that the home page and the harness page differed by 2 to 3 pixels between `ee62645` and `48f69b1`, and repeated "0 to 3 pixels" in the table about the plan. The unit was wrong. The command I used, `compare -metric AE` of the ImageMagick on this machine, prints a sum of the differences and not a count of pixels. A zero is still a zero, so the pages I reported as equal are equal. I measured the two pages again with a real count. Between `ee62645` and `48f69b1` they differ in 464 and 229 pixels, all inside the band of the diagram, and two captures of one revision differ in 467 and 302 pixels of the same band. The conclusion of that section stands: the difference is the noise of the capture. The figures of this section are real counts.

**The line of the plan.** It matches what I could verify.

| The line states | What I found |
|---|---|
| `make ci-full` on `cecf64e`: exit 0, 0 lint issues, coverage 91.5% | The three targets one by one: `make ci-fast` exit 0 with 0 issues, 91.5% and 19 managed files, `make test-upgrade` exit 0, `make vuln` exit 0 |
| Eleven literal spellings, the six of REV-013 among them, each failed the test | Fifteen failed in my runs, the six among them |
| `make test-portal` exit 0 twice, and a failure with the wash of a warning as a literal | 5 of 5, and 3 failures of 3 with the literal |
| The three browser scripts passed | `test-mermaid.sh`, `test-adr.sh` and `test-comparison.sh` exited 0 twice each on `127.0.0.1:3131` |
| The card differs by at most 2 levels, and by up to 6 with the mixed color as a stop | 2 and 6 |
| `make ci-fast` passed on `cecf64e` outside the repository, the fourteenth commit | Exit 0 in a clone under a `mktemp -d` directory. The branch has fourteen commits |
| The diagram colors stay, and the documentation says so | It does |
| Four pages differ from the published site by 0 to 3 pixels | Not verified. If that figure came from the command I name above, it has the unit I had wrong, and so have the two lines before it |

`bin/faber plan check` exited 0 on the file with that line. `git diff --check` is clean for the commit and for `plan.md`.

The method is the one of the earlier rounds. Every mutation ran in a copy of the committed tree under a `mktemp -d` directory, and the browser script ran from a copy whose only change is the prefix of the session name. No tracked file of the checkout changed besides this record.

**Recommended next steps.** Nothing here holds the merge. REV-015 is one condition in a test and can wait for a later change. The pixel figure in the plan is worth a look: three lines carry it, and two of them are not committed yet.

### EVAL-007

**The last suggestion is resolved, and nothing is open**

- **Verdict** approved
- **Reviewed** 2026-12-14 on 7e9109b
- **Limit** This verdict covers local verification. Remote CI, the pull request, the release and the published site are later phases and are not approved here.

<!-- faber:reviewed content sha256:6b3248f54e19c56bd295e22ab4f9be2c2bbbb02adea1ad096916761cc2068f6d -->

#### Findings

- **Resolved** [REV-015](#rev-015): A line that starts with `--` may carry a literal of the palette only inside a rule named `:root` (`internal/templates/portal_test.go:55`). The case of the finding fails the test with the line and the variable it copies, in hex digits and as `rgb()` channels, for the accent and for the warning color.

#### Criteria

- **Passed** AC-01: Outside this closing pass: the commit changes one test. `TestDocsInitRecordsThePortal` passed in `make ci-fast`.
- **Passed** AC-02: Outside this closing pass, with the same code. `TestUpdateKeepsARecordedPortalCurrent` passed and `make test-upgrade` exited 0.
- **Passed** AC-03: Outside this closing pass, with the same code. `TestPortalConflictStopsTheWholeUpdate` passed.
- **Passed** AC-04: Outside this closing pass, with the same code. The same test passed for `--force`, and `make test-upgrade` exited 0.
- **Passed** AC-05: Outside this closing pass, with the same code. `TestCheckHoldsThePortalToItsBaseline` and `TestPortalRecovery` passed, and `make self-check` verified 19 managed files.
- **Passed** AC-06: `TestUpdateLeavesTheTeamsFilesAlone` passed. The test of the tints, which keeps a team's one variable in charge of every tint, now refuses a literal carried by a variable of a rule.
- **Passed** AC-07: Outside this closing pass. The shipped `docs/index.html` is unchanged and `TestTeamPageCarriesStaticMetadata` passed.
- **Passed** AC-08: Outside this closing pass, with the same code. The second half of `TestUpdateLeavesTheTeamsFilesAlone` passed and `make test-upgrade` exited 0.
- **Passed** AC-09: Outside this closing pass. I did not repeat the walk: since `48f69b1`, where I made it, the product changed only in the theme and its digest. `make test-upgrade` exited 0 on this revision.
- **Passed** AC-10: Outside this closing pass, with the same code. `TestStarterFilesBelongToTheTeam` and `TestPortalRecovery` passed.
- **Passed** AC-11: Outside this closing pass, with the same code. `TestUpdateRefusesASymlinkedPortalFile` passed.
- **Passed** AC-12: Outside this closing pass, with the same files. `TestUpdateIgnoresTheDirectoryName` and `TestPortalFilesAreTheSameEverywhere` passed.
- **Passed** AC-13: Outside this closing pass, with the same code. `TestEjectHandsThePortalBack` and `TestPortalCommandsFollowTheVersionRule` passed.
- **Passed** AC-14: Outside this closing pass. I did not repeat the nine commands of the published 0.2.0 binary: the manifest code is the one of `48f69b1`, where I ran them. `make test-upgrade` exited 0.
- **Passed** AC-15: `make self-check` verified 19 managed files and `TestOwnManagedFilesAreTheShippedOnes` passed. Four pages of this repository's site, served from this revision, differ from the published site by no more than two captures of one revision differ. The published site after the merge belongs to a later phase.
- **Passed** AC-16: `make docs-check` passed inside `make ci-fast`. The row of the proof table that names the test now holds for a variable declared inside a rule as well.

#### Checks

**Revision.** 7e9109b on feat/update-docs-portal, one commit over cecf64e, read as git diff cecf64e..7e9109b with the uncommitted last line of plan.md.

No finding is open. REV-015 is closed and this pass found nothing new. It was the closing pass, over one commit, `git diff cecf64e..7e9109b`, one file with 4 lines added and 3 removed, and over the new last line of `plan.md`.

**The test (REV-015).** The test now allows a literal of the palette only on a line that starts with `--` inside a rule named `:root`. My case fails: with `--row: #38bdf80d;` and `background: var(--row);` in the rule of the table row, the test reports the line as the color of `--accent`. The same variable written as `rgba(56, 189, 248, 0.05)` fails, and so does `--wash: #f59e0b14;` in the rule of the important note. One spelling of REV-013 and `--accent-soft` in hex digits fail as before, and the committed theme passes. The theme declares no variable outside its two palettes, so the narrower rule costs nothing today.

Two things still pass, and I open no finding for either. A new variable of the palette with a literal of the accent passes, as `--row: #38bdf80d;` under `--warn-accent`. The palette is where the theme declares colors, and six of its variables carry these digits: the colors of the Proposed and the Superseded status of a decision record. The test cannot refuse the digits there without refusing those. A rule whose selector starts with `:root`, as `:root .markdown-section tbody tr:hover`, passes with a variable inside it. Nobody writes that by accident.

**The line of the plan.** It says the truth where I could measure it. The uncommitted change of `plan.md` adds 6 lines and removes none, and the 130 committed lines are untouched.

| The line states | What I found |
|---|---|
| Five lines above count pixels: the prototype in section 2 and the evidence of M01, of M05 and of the two final validations | Lines 31, 118, 126, 132 and 134, in those places. No other line above it names a pixel |
| The command prints a sum of differences, and a zero is still a zero | What I measured in the last round with two images made for the purpose. That the command is behind all five lines is the author's account of its own method |
| Against the published site, the comparison page and the CLI reference have no differing pixel | The CLI reference: none, in two pairs of captures. The comparison page: none against four of six captures of the published page. The other two show a line 2 pixels high under the header of the table, 2,116 pixels, and differ from the four by exactly it. Six captures of this revision are equal to one another and to those four |
| The home page differs in 413 to 422 pixels and the harness page in 234 to 246, inside the band of a diagram 150 pixels high | 439 and 453, and 186 and 221, in my captures. Every one sits in a box 150 pixels high, about 904 wide on the home page and 756 on the harness page |
| Two captures of the same local revision differ in 427 and 295 pixels | 449 to 504 and 237 to 283 in mine. The difference against the published site is no larger than this noise |
| The message of 48f69b1 carries the same figure | It does: "differ from the published one by 0 to 3 pixels" |
| The fifth re-evaluation approved cecf64e, closed REV-013 and REV-014 and added REV-015 | It did |
| A variable in the rule of the table row and one in the rule of the important note each failed the test | Both failed in my runs |
| `make ci-fast` on 7e9109b: exit 0, 0 issues, coverage 91.5%, in the checkout and outside it, the fifteenth commit | Exit 0 with 0 issues, 91.5% and 19 managed files in the checkout, and exit 0 in a clone under a `mktemp -d` directory. The branch has fifteen commits |
| Only a test changed after cecf64e | One file, the test. I ran `make test-upgrade` and `make vuln` on this revision all the same: exit 0 both |

I captured this revision, not `cecf64e`. The two have the same `docs/`. The line under the header of the table belongs to the published revision, which is the one before this branch, and I did not look for its cause.

`bin/faber plan check` exited 0 on the file with that line, and `git diff --check` is clean for the commit and for `plan.md`. Every mutation ran in a copy of the committed tree under a `mktemp -d` directory. No tracked file of the checkout changed besides this record.

**Recommended next steps.** Nothing here holds the merge.
