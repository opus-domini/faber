<!-- faber:review v1 -->
# Independent review — update docs portal

> Draft · en · `specs/2026-12/14-update-docs-portal/review.md`
> Requirements: `specs/2026-12/14-update-docs-portal/requirements.md`
> Phase: local
> Revision: `aef78ed` on `feat/update-docs-portal`, five commits over `main` (`55974b5`), read as `git diff main...HEAD`
> Verdict: CHANGES_REQUESTED

## 1. Executive Summary

One major finding is open, six minor ones and one suggestion. The product behaves as the sixteen criteria ask: every criterion passed when I reran it. Short of a manifest edited by hand (REV-004), no input I tried made `faber update`, `faber docs init` or `faber docs eject` write, replace or delete a file of the team, or follow a link out of the repository.

The major finding is about proof, not behavior. The loader holds the first page until its queue of scripts has settled, and the plan names one check for that wait: remove it and `make test-portal` fails. I removed it and the script exited 0 in two runs of four (REV-001). This change makes `faber update` deliver the loader to every recorded portal at once, so the one check of its most delicate line has to fail every time.

The minor findings are a version rule that `faber docs eject` skips (REV-002), a late failure of `faber docs init` that the earlier checks could have caught (REV-003), a requirement whose text the design replaced without a note (REV-004), failure paths of `docs init` that only a script or nothing proves (REV-005), and four places where the text says more than the code does (REV-006, REV-007).

I audited the committed diff of the five commits, 57 files with 2852 lines added and 431 removed. The checkout was clean at the start and holds only this record at the end. Verification ran in the checkout, because no command I ran rewrites a tracked file: I read the Makefile targets and the scripts first. Scratch repositories, stamped binaries and logs stayed under `.work/tmp/review/`. To test the tests I changed tracked files 23 times, one change at a time, each from a copy that I restored and compared byte for byte before the next.

This verdict covers local verification. Remote CI, the pull request, the release and the published site are later phases and are not approved here.

## 2. Verification by Axis

- **What I ran.** `make ci-fast` exited 0: 0 lint issues, 91.1% coverage, the three documentation tests and `self-check` with 19 managed files verified. `make test-upgrade` exited 0. `make vuln` exited 0 with no vulnerability. `FuzzParse` ran 20 s and passed. `git diff --check main...HEAD` was clean. `scripts/test-portal.sh` exited 0 in five runs of five, and `scripts/test-mermaid.sh`, `scripts/test-adr.sh` and `scripts/test-comparison.sh` exited 0 against this repository's `docs/` served on `127.0.0.1:3131`. I ran the four browser scripts from copies whose only change is the prefix of the `agent-browser` session name. `make ci-full` is the three targets above, which I ran one by one.

- **Requirements.** All thirteen functional requirements are met. NFR-01 and NFR-03 through NFR-08 hold. NFR-02 asks for a fixed list of portal paths and the code accepts any file directly inside `docs/assets/faber/`. The plan records why, and the safety property behind the requirement holds, but the requirement itself was left as written (REV-004). NFR-05 holds for the updater and for the portal files. For the starter files one check comes after the first write (REV-003). I found no scope creep: no `faber docs update`, no conversion of an earlier portal, no new dependency and no change to `.golangci.yml`.

- **Architecture and boundaries.** One rule decides what Faber owns under `docs/`: `PortalFile` in `internal/manifest/manifest.go:192-195`. The updater (`internal/updater/run.go:195-196`) and the audit (`internal/audit/checker.go:99`) ask the same question, `RecordsPortal`, and load the same list, `templates.InstalledFiles`. The directory is named twice, in `internal/manifest` and in `internal/templates`, because the first may not import the second. `TestOwnManagedFilesAreTheShippedOnes` ties the two together: it fails when a shipped file is one the manifest would refuse. Ejecting does not reuse the code that removes retired files. `depguard` reported nothing.

- **Correctness and safety of writes.** I built binaries stamped 0.3.0 and 0.4.0 and drove them through scratch repositories.
  - *Links and wrong file types.* `docs init` refused, with the tree unchanged, a `docs/` that is a link, a `docs/internals` that is a link inside or outside the repository, a page or a starter file that is a link or a directory, a `docs/assets/faber` that is a link and a directory where a portal file belongs. `update` and `update --force` refused a linked portal file and a linked `docs/assets`, and the files behind the links kept their bytes. `docs eject` refused a linked `.faber.json`.
  - *The team's files.* In a recorded portal, a file of the team directly inside `docs/assets/faber/` and a directory below it survived `update --force` across a release. A site the manifest does not record was never planned.
  - *An interrupted run.* The order is portal files, then the manifest, then the starter files. A run that stops before the manifest leaves files with the shipped bytes and no record, and the next `docs init` records them as they are. A run that stops after it leaves a recorded portal without the team's files, and the next `docs init` writes them. For an update, a file already replaced equals the shipped one on the next run and its digest moves then. I put a repository into each of the three states and ran the command again: each finished the job, and `faber check` then verified 19 managed files. I did not kill a process halfway.
  - *One late check.* A read-only directory where a starter file belongs is found after the portal is recorded (REV-003).
  - *The version rule.* `docs init` applies it before it records. `docs eject` does not apply it at all (REV-002).

- **The loader.** `portal.js` keeps the settings of the earlier page: every label of the two languages and all fifteen integrity hashes are the strings `main` had in the template, which I compared by program. In a browser the default page rendered in `en` and in `pt-BR` (the `lang` attribute is compared without case), a Go block was highlighted on the first load and the console stayed clean. A plugin and a language of the team that answer 404 did not stop the page. With `search: 'auto'`, a form Docsify accepts, the page and the search box still rendered. The shipped plugins, the team's plugins and Docsify run in that order because every queued script has `async = false`. No shipped script waits for `DOMContentLoaded`, which matters now that they are added after the parser. Two weaknesses are left: a setting of the wrong type blanks the site, and nothing tells a reader that Docsify itself failed to load (REV-008). The proof of the wait is REV-001.

- **Schema 3 to 4.** The published 0.2.0 binary answered a manifest written by this build with `unsupported .faber.json schema_version 4 (this faber supports up to 3, upgrade faber first)` and exit 1 for `update`, `update --force`, `update --dry-run`, `check`, `docs init`, `config set`, `status`, `adr list` and `init`, and `git status` showed no change. This build read the schema 3 manifest of 0.2.0 and wrote 4 on the first `faber update`. The upgrade guide says that the commit which moves the schema must move the binary of CI too, and the commit that makes the change carries a `BREAKING CHANGE` footer.

- **Test quality.** I applied sixteen single mutations to the production Go code. Nine failed a test: the rule that keeps a directory below Faber's out, the two places that decide whether a portal is part of the batch and of the check, the stop on a conflict in `docs init` and in `update`, the refusal of a page Faber did not write, the order of the two writes, the skip of a recorded portal and the removal of the entries on eject. Seven passed every Go test (REV-005). Two more checks held: one byte appended to this repository's `docs/assets/faber/sidebar.js` failed `TestOwnManagedFilesAreTheShippedOnes` and `bin/faber check`, and a portal row removed from the managed-file table failed `TestDocsReferences`. Of two mutations of the loader, one failed the browser script every time and the other is REV-001.

- **Documentation and operability.** I followed `docs/guides/upgrades.md` literally in a repository whose portal the published 0.2.0 created, with a changed title. Every step worked and every output shown is what the commands printed (AC-09). The reports of `docs init`, of its refusal, of the portal conflict and of `docs eject` in the guides match the binary, and `TestDocumentedWorkflow` holds them there. The help of `faber docs`, `docs init`, `docs eject` and `update` is accurate. What I found is in REV-006 and REV-007.

## 3. AC Traceability

- AC-01: PASS — `TestDocsInitRecordsThePortal` passed in `make ci-fast`: every shipped portal file is recorded with the digest of the bytes on disk, no file of the team is, and `faber check` counts `11 + 8` managed files. In a new repository the 0.3.0 build printed `Created 14 documentation files`, `Recorded 8 portal files in .faber.json`, and `faber check` then verified 19. With the audit told to ignore the portal the test failed.

- AC-02: PASS — `TestUpdateKeepsARecordedPortalCurrent` passed: the dry run lists the older theme, the missing script and the retired file and writes nothing, the update leaves the shipped bytes and a passing verification, and a second run applies nothing. `make test-upgrade` showed the same across binaries stamped 0.0.2 and 0.0.3 under `Harness and portal 0.0.3`.

- AC-03: PASS — `TestPortalConflictStopsTheWholeUpdate` passed: one byte appended to the theme stops the update of a changed skill, exit status and snapshot included. With the stop on conflicts removed from `internal/updater/run.go:58` the test failed. By hand, `faber update` exited 1 with `Conflict  docs/assets/faber/theme.css  locally modified` and `Stopped before writing. No files changed.`

- AC-04: PASS — The same test: `--force` exits clean and both files equal the shipped ones. `make test-upgrade` compares them with `cmp` after `update --force`.

- AC-05: PASS — `TestCheckHoldsThePortalToItsBaseline` and `TestPortalRecovery` passed. By hand, `faber check` exited 1 with `managed files differ from the recorded baseline: docs/assets/faber/theme.css` after an edit. The tests name a deleted file the same way, and `TestPortalRecovery` shows `faber update` restoring it.

- AC-06: PASS — `TestUpdateLeavesTheTeamsFilesAlone` passed: the customized page, a style sheet, a script, a logo and an unlinked page keep their bytes with and without `--force` while the update replaces one portal file and removes another. `scripts/test-portal.sh` exited 0 five times: the served page shows the title, the logo, the repository link and the accent color, runs the team's plugin and highlights both languages of the team on the first load. The check that the plan names as proof of the wait is not reliable (REV-001).

- AC-07: PASS — `TestTeamPageCarriesStaticMetadata` passed: the page as written holds the title, the description, the icon and the `og:` tags as markup and no shipped setting. A customization of these is an edit of static HTML in a file no command rewrites, which AC-06 and AC-10 cover.

- AC-08: PASS — The second half of `TestUpdateLeavesTheTeamsFilesAlone` passed for a dry run, an update and `--force`, with a theme of the team at `docs/assets/faber/theme.css` and files of an earlier portal. `make test-upgrade` repeats it with `diff -r` over `docs/`, and `faber check` passes afterwards.

- AC-09: PASS — With a portal created by the published 0.2.0 and a changed title, the 0.3.0 build ran `update` and changed `.faber.json` alone. No skill differs between the two releases, so the move of a skill is shown by AC-02 and not here. `docs init` exited 1 with the message and the hint the guide prints, and `git status` showed no other change. After the guide's steps `docs check` and `check` passed with 19 managed files, `update --dry-run` printed `Dry run. Nothing to change.` and the page held the title.

- AC-10: PASS — `TestUpdateLeavesTheTeamsFilesAlone` covers the edited starter files and the unlinked page under `--force`. `TestStarterFilesBelongToTheTeam` and `TestPortalRecovery` passed: a deleted page returns with its defaults and no other file changes.

- AC-11: PASS — `TestUpdateRefusesASymlinkedPortalFile` passed for the file and for its directory, with a dry run, an update and `--force`. The criterion names `docs/assets/js/sidebar.js`, which this change moved, and the test links `docs/assets/faber/sidebar.js`. By hand the update exited 1 with `refusing to update symlink at docs/assets/faber/sidebar.js` and the target kept its bytes.

- AC-12: PASS — `TestUpdateIgnoresTheDirectoryName` and `TestPortalFilesAreTheSameEverywhere` passed: a copy under another name reports nothing to change, and two names with two docs languages produce the same portal files and the same digests.

- AC-13: PASS — `TestEjectHandsThePortalBack` passed, and failed when the entries stayed in the manifest. By hand, after `docs eject` the manifest recorded eleven files, `git status` showed `.faber.json` alone and an edit to the theme left `faber check` passing. The test also moves a skill across a simulated release after the eject, with and without `--force`, and finds every file under `docs/` as it was.

- AC-14: PASS — The published 0.2.0 binary (commit `55974b5`) refused the manifest of this build with `upgrade faber first` for nine commands, exit 1 each, and changed no file. `TestManifestReadsThePreviousSchema` passed.

- AC-15: PASS — `make self-check` verified 19 managed files. One byte appended to `docs/assets/faber/sidebar.js` failed `TestOwnManagedFilesAreTheShippedOnes` and `bin/faber check`. The title, the description, the icon, the `og:` tags, the logo, the repository link and `comparison.css` are the same strings in `docs/index.html` as on `main`, and `comparison.js` moved from a script tag to `portal.plugins`. The three browser scripts exited 0 against this repository's `docs/`. The published site after the merge belongs to a later phase: section 6 of the plan keeps that item open.

- AC-16: PASS — `make docs-check` passed inside `make ci-fast`. The managed-file table lists the eight portal files, and removing one row failed `TestDocsReferences`. The output shown for `docs init`, its refusal, the portal conflict and `docs eject` is what I saw the commands print.

## 4. Findings

### REV-001: The browser check passes without the loader's wait in two runs of four [MAJOR]

The wait is at `internal/templates/assets/base/docs/assets/faber/portal.js:207-216`: the first plugin releases a page when every queued script has loaded or failed. The plan calls it the answer to a defect its prototype showed on every load, and M01.VAL01 names its proof: "Remove the wait from the loader and confirm the language check fails." The evidence line records that the script then fails.

I replaced `loaded.then(() => next(content))` with `next(content)` in the embedded loader, confirmed that the built binary writes the changed file, and ran the script four times. It exited 0 twice and failed twice on `the language with an integrity hash is not highlighted`. The unchanged loader passed five runs of five.

The reason is in `scripts/test-portal.sh:69,100,125-127`. The only script slow enough to lose the race is the Prism component the test takes from jsDelivr, and how slow it is depends on the network and on the browser's cache. The local language file always arrives before the Markdown does, so `renderedEarly` reads `false` with or without the wait.

Impact: a later edit that breaks the wait can pass `make test-portal`, and from this change on `faber update` writes the loader into every recorded portal in one run. The script is also outside `make ci-full`, so a person runs it once and reads one result.

Proof of a fix: one language file of the test arrives after a fixed delay, for example from a small local server that waits a second before it answers. With the wait removed the script then fails in every run of ten, and with the wait it passes in every run.

### REV-002: `faber docs eject` rewrites the manifest without the version rule [MINOR]

`EjectPortal` at `internal/updater/portal.go:128-157` never calls `manifest.CheckTransition`. `faber update` applies that rule at `internal/updater/run.go:123`, and `docs init` applies it before it records, at `internal/updater/portal.go:78-83`.

On a manifest written by a build stamped 0.4.0, the 0.3.0 build ran `docs eject` and exited 0 with the eight entries gone, while `faber update` from the same binary answered `refusing faber downgrade from 0.4.0 to 0.3.0`. A development build did the same on that manifest, where `update` answers `a dev build cannot write to a harness installed by a release`. `docs init` shows the same gap once the portal is recorded: `portalBaseline` returns at line 74 before the rule, so the 0.3.0 build restored a deleted `docs/index.html` into a 0.4.0 portal. In the other direction `docs init --dry-run` refuses a development build, where `update --dry-run` previews.

Impact: small today, because ejecting removes entries and reads no shipped content. The result is still a manifest whose `managed_files` an older binary rewrote, which the version rules of `docs/guides/upgrades.md` say cannot happen, and a later release that changes what a portal entry means would inherit the gap.

Proof of a fix: a test in which an older release and a development build run `docs eject` on a newer manifest, exit 1 with the hint of `update`, and leave `.faber.json` as it was.

### REV-003: `docs init` finds a read-only starter directory after it has recorded the portal [MINOR]

NFR-05 says every check runs before the first write. `checkParents` (`internal/updater/run.go:274-300`) covers the portal files and the manifest. The starter files have no such check: `portal.Init` creates them one by one at `internal/portal/portal.go:69-76`, after `initSite` has recorded the portal (`internal/cli/operations.go:320-330`).

In a new repository with `docs/internals/adr/` present and mode 555, `faber docs init` wrote the eight portal files, the manifest and three starter files, and then stopped with `create temp file for docs/internals/adr/README.md: … permission denied`. It listed the eleven files as `Applied`, without the manifest, and exited 1. The sidebar is written last, so the site had a page and no sidebar.

Impact: low. The report is honest and a second run finishes the job once the directory is writable. But the condition existed before the first write, and the updater checks the same condition for its own files.

Proof of a fix: a test with a read-only directory where a starter file belongs. `docs init` exits 1, creates no file and leaves `.faber.json` as it was.

### REV-004: NFR-02 asks for a fixed list and the manifest accepts a directory [MINOR]

`requirements.md:66` reads "The manifest accepts a fixed list of portal paths, the ones the binary ships", and the first risk at line 105 leans on it. `PortalFile` (`internal/manifest/manifest.go:192-195`) accepts any file directly inside `docs/assets/faber/`, and `TestManagedNamespace` pins `docs/assets/faber/retired-plugin.js` as accepted. `plan.md:23` gives the reasons: `internal/manifest` may not import `internal/templates`, and a list would forget the files a release retires.

I judge the deviation safe. It is the rule that already holds for a file of a `faber-*` skill, a directory below Faber's is refused, and an unrecorded file in that directory was never planned in any run I made. What it gives up is narrow and needs a manifest edited by hand. I recorded `docs/assets/faber/notes.txt`, a file of the team beside a site of its own, with its real digest. `faber update --dry-run` then planned to remove it as "no longer shipped" and to create the eight portal files in that site. With a fixed list the manifest would have been refused. `faber check` on the same release did fail on it first.

The record is the weaker part. The requirement and its risk still state the fixed list, no dated note points to the plan, and ADR 0009, the page a later reader opens, does not list the fixed list among the alternatives it rejected.

Proof of a fix: a dated note at NFR-02 that names the directory rule and where it was decided, and one row in section 3 of ADR 0009.

### REV-005: Refusals and failure paths of `docs init` that no Go test holds [MINOR]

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

### REV-006: Nothing tells a team that `docs/assets/faber/` is a reserved name [MINOR]

`plan.md:23` says: "The directory name is reserved, and the documentation says so beside the rule for image topics." That rule sends durable images to `docs/assets/<topic>/`. It is stated in `docs/project/workspace.md:27`, in `docs/reference/checks.md:25`, in `specs/README.md` and in the `faber-docs` skill, and none of them excludes `faber` as a topic. The pages about the portal say that the files in the directory are Faber's, and never that a team should not add its own there.

Impact: a team that documents its use of Faber, this repository included, follows the rule into `docs/assets/faber/`. Nothing breaks on that day, because an unrecorded file is left alone. It breaks when a later release ships a file of that name: the update stops on a conflict that `--force` does not resolve.

Proof of a fix: one sentence where the topic rule is taught, and one in "Know which part is yours", that keep a team's files out of `docs/assets/faber/`.

### REV-007: Four statements say more than the code does [MINOR]

- `AGENTS.md:23` and `plan.md:37` say `internal/updater` "owns every write of the manifest". `faber config set` writes it through `manifest.SetLanguages` (`internal/cli/config.go:61`, `internal/manifest/manifest.go:274`). What the updater owns is every write of `managed_files`.
- `docs/reference/cli.md:239` says `docs init` "stops before any write in three cases". A sidebar with a broken link is a fourth: `fix the documentation links before adding the portal`, exit 1, nothing written. The sentence reads as a complete list.
- The help of `faber update` (`internal/cli/init.go:95-98`) reads "use --force to take the shipped version: a separate skill or the team's instructions, and for the portal a style sheet or a script". The list after the colon describes the file of your own from the clause before, and it reads as a description of the shipped version.
- The help of `faber docs init` uses "page" for three things in nine lines: `docs/index.html` ("the page"), `docs/README.md` ("the home page") and Markdown files ("Pages the sidebar does not link yet"). `ErrOwnPage` then says "the page Faber writes" about a file that every other text calls the team's.

Impact: none on behavior. A reader who checks the first two against the code finds them wrong, and the other two slow down a first read.

Proof of a fix: the four texts changed, and `make docs-check` still passing.

### REV-008: Three weak spots of the loader and the theme [SUGGESTION]

- A setting of the wrong type blanks the site. With `portal: { plugins: 'assets/js/team.js' }`, a string where a list belongs, `portal.js:186` throws before Docsify is queued, and the page shows the skip link and nothing else. The console names the line. Accepting one entry as a list of one, or skipping what is not a list with a console warning, would keep the site up.
- When Docsify itself fails to load, the `error` event settles the queue and the page stays empty with no text. The earlier page behaved the same way, so this is not a regression, but the loader is now the place where a sentence could be shown.
- The fonts moved from the team's page into the managed theme as an `@import` (`theme.css:2`), and the two `preconnect` hints are gone. A team that may not call Google Fonts could once delete one line of its page. Now that line is in a file whose edit is a conflict, and the way out is to eject the whole portal. The request also starts one round trip later than before. Section 1 of the requirements does not list the fonts among the choices of a team, so this is a decision to confirm and not a defect.

## 5. Recommended Next Steps

1. Make the wait provable (REV-001): give `scripts/test-portal.sh` one language file with a fixed delay, remove the wait once more and record the count of failing runs in the evidence of M05.CLOSE01.
2. Apply the version rule to `docs eject` and to `docs init` on a recorded portal (REV-002), and move the check of the starter files' parents ahead of the first write (REV-003). Each comes with the test named in its finding, and the same round can close the gaps of REV-005.
3. Reconcile the records and the pages: the note at NFR-02 and the row in ADR 0009 (REV-004), the reserved directory (REV-006) and the four texts (REV-007).
4. Decide on REV-008. None of its three items blocks a merge.
5. Ask for a re-evaluation of the new revision. Section 6 of the plan stays open until then, and its last item, the published site, belongs to the phase after the merge.

## Re-evaluation (2026-12-14)

> Phase: local
> Revision: 0a0daab on feat/update-docs-portal, three fix commits over aef78ed, read as git diff aef78ed..0a0daab
> Verdict: APPROVED

No blocker and no major finding is open. Seven of the eight findings are closed, the major one among them, and I judged each by the proof its own text had named. One minor finding and two suggestions are open. One row of the proof table names a test that cannot prove its claim (REV-009). A development build cannot preview the two portal commands (REV-010). The fonts of REV-008 wait for the owner's answer. All sixteen criteria passed when I reran them on this revision.

This round turned on one question: with the wait removed from the loader, how many runs of the browser script still pass. None of ten. Each failed on `page rendered before the late language: true`, and the loader as committed passed five runs of five. I also measured why the result no longer follows the network. In the load that the script checks, Docsify came from the browser's cache in 17 ms, the page arrived at 34 ms and the late language at 1518 ms. A loader that does not wait renders about a second and a half too early.

I read `git diff aef78ed..0a0daab`, 32 files with 694 lines added and 106 removed. `make ci-fast` exited 0 with 0 lint issues, 91.5% coverage and 19 managed files verified. `make test-upgrade` and `make vuln` exited 0, and `FuzzParse` ran 15 s and passed. `scripts/test-mermaid.sh`, `scripts/test-adr.sh` and `scripts/test-comparison.sh` exited 0 against this repository's `docs/` on `127.0.0.1:3131`. `make ci-full` is the first three targets, which I ran one by one. The four browser scripts ran from copies whose only change is the prefix of the `agent-browser` session name.

No tracked file of the checkout changed in this round, not even for the length of a test. Every mutation ran in a copy of the committed tree under a `mktemp -d` directory: 27 single mutations of the Go code and one of the loader. Of the 27, 24 failed a Go test. The checkout held this record alone before and after.

I looked for what the fixes could have broken and found no defect. `docs init` and its dry run refused seventeen setups with the tree unchanged: read-only directories, links, a file where a directory belongs, a directory where a file belongs and a sidebar link that leads nowhere. A build stamped 0.4.0 ejected a 0.3.0 portal, and the same build was sent to `faber update` by `docs init`, with and without a recorded portal. Of nine shapes of the team's settings, the loader rendered the page for eight, and REV-008 names the ninth. The upgrade guide, followed literally from the published 0.2.0, printed what it shows.

This verdict covers local verification. Remote CI, the pull request, the release and the published site are later phases and are not approved here.

- AC-01: PASS — `TestDocsInitRecordsThePortal` passed in `make ci-fast`, and failed with `TestCheckHoldsThePortalToItsBaseline` and `TestPortalRecovery` when the audit ignored the portal. After the handover of AC-09 the 0.3.0 build printed `Recorded 8 portal files in .faber.json`, and `faber check` verified 19 managed files.

- AC-02: PASS — `TestUpdateKeepsARecordedPortalCurrent` passed. `make test-upgrade` exited 0 across binaries stamped 0.0.2 and 0.0.3 with a recorded portal, and its repeat run reports 19 files unchanged.

- AC-03: PASS — `TestPortalConflictStopsTheWholeUpdate` passed, and failed with five other tests when the stop on a conflict was removed from the update. By hand, a 0.4.0 build on a 0.3.0 portal with an edited theme exited 1 with `Conflict  docs/assets/faber/theme.css  locally modified` and `Stopped before writing. No files changed.`

- AC-04: PASS — The same test passed for `--force`, and `make test-upgrade` compares the files with `cmp` after `update --force`. The fixes did not touch this path.

- AC-05: PASS — `TestCheckHoldsThePortalToItsBaseline` and `TestPortalRecovery` passed. In a copy of this repository with one byte appended to a portal file, `faber check` answered `managed files differ from the recorded baseline: docs/assets/faber/sidebar.js`.

- AC-06: PASS — `TestUpdateLeavesTheTeamsFilesAlone` passed. `scripts/test-portal.sh` exited 0 five times: the served page shows the title, the logo, the repository link and the accent color, runs the team's plugin and highlights both languages of the team. Its check of the wait now fails every time the wait is gone (REV-001).

- AC-07: PASS — `TestTeamPageCarriesStaticMetadata` passed. The shipped `docs/index.html` changed in its first comment alone, which now says "This file belongs to the team".

- AC-08: PASS — The second half of `TestUpdateLeavesTheTeamsFilesAlone` passed, and eight tests failed when the update planned a portal that the manifest does not record. `make test-upgrade` repeats the case with `diff -r` over `docs/`.

- AC-09: PASS — With a portal created by the published 0.2.0 and a changed title, the 0.3.0 build ran `update` and changed `.faber.json` alone. `docs init` exited 1 with the message and the hint that `docs/guides/upgrades.md` prints in their new wording, and `git status` showed nothing else. After the guide's steps `docs check` and `check` passed with 19 managed files, `update --dry-run` printed `Dry run. Nothing to change.` and the new `docs/index.html` held the title.

- AC-10: PASS — `TestStarterFilesBelongToTheTeam` and `TestPortalRecovery` passed, and three tests failed when `docs init` took a `docs/index.html` it did not create. By hand, a build restored a deleted `docs/index.html` in a portal of its own release as `Created 1 documentation file` and changed no other file.

- AC-11: PASS — `TestUpdateRefusesASymlinkedPortalFile` passed for the file and for its directory. By hand `docs init` refused a linked `docs/assets/faber`, a linked `docs/`, a linked `docs/internals` and a linked `docs/index.html`, and a file outside the repository kept its bytes.

- AC-12: PASS — `TestUpdateIgnoresTheDirectoryName` and `TestPortalFilesAreTheSameEverywhere` passed. The loader changed in this round, and this repository's copy and the shipped one are the same bytes.

- AC-13: PASS — `TestEjectHandsThePortalBack` passed, and failed when the entries stayed in the manifest. By hand a 0.4.0 build ejected a 0.3.0 portal whose theme was edited: `.faber.json` alone changed, `faber check` passed with 11 files, and the update that had stopped on the edit then wrote the manifest and nothing under `docs/`.

- AC-14: PASS — The published 0.2.0 binary refused a schema 4 manifest with `upgrade faber first` for `update`, `update --force`, `update --dry-run`, `check`, `docs init`, `config set`, `status`, `adr list` and `init`, exit 1 each, and `git status` showed no change. `TestManifestReadsThePreviousSchema` passed.

- AC-15: PASS — `make self-check` verified 19 managed files with the new digest of the loader. In a copy, one byte appended to `docs/assets/faber/sidebar.js` failed `TestOwnManagedFilesAreTheShippedOnes`. The three browser scripts exited 0 against this repository's `docs/`. The published site after the merge belongs to a later phase: section 6 of the plan keeps that item open.

- AC-16: PASS — `make docs-check` passed inside `make ci-fast`, with the five new rows of the proof table resolved to tests that exist. In a copy, removing the row of `search.js` from the managed-file table failed `TestDocsReferences`. The refusal of `docs init`, the portal conflict and the report of `docs eject` printed what the guides show.

- REV-001: RESOLVED — With the wait removed, `scripts/test-portal.sh` exited 1 in ten runs of ten, each on `page rendered before the late language: true`. The committed loader passed five of five. The late language now comes from a local server that answers after 1.5 s and forbids caching (`scripts/test-portal.sh:74-113`), so the race no longer depends on a CDN.

- REV-002: RESOLVED — On a manifest written by a 0.4.0 build, the 0.3.0 build ran `docs eject`, `docs eject --dry-run` and `docs init` with `docs/index.html` deleted. Each exited 1 with `refusing faber downgrade from 0.4.0 to 0.3.0` and the hint of `faber update`, and `git status` showed no write. A development build was refused with its own message and the same hint. A newer binary may eject, as `docs/reference/cli.md:237` now says. `TestPortalCommandsFollowTheVersionRule` fails when either command loses the rule. The last sentence of the finding, about dry runs, continues as REV-010.

- REV-003: RESOLVED — With `docs/internals/adr/` at mode 555, `docs init` and its dry run exited 1 with `cannot write docs/internals/adr/README.md under docs/internals/adr`, and the tree kept every byte, `.faber.json` included. `TestDocsInitChecksEveryDestinationFirst` fails when the check is removed and when the first, planning pass skips it.

- REV-004: RESOLVED — `requirements.md:67` holds a dated note under NFR-02 that names the directory rule, where it was decided and what it gives up. ADR 0009 lists the fixed list among the rejected alternatives with the same price. `faber status` still reads the requirements as recognized.

- REV-005: RESOLVED — Each of the seven mutations now fails a Go test: `TestSameReleaseRule`, `TestPortalCommandsRefuseAnotherRelease`, `TestPortalCommandsFollowTheVersionRule`, `TestPortalCommandsCheckEveryDestinationFirst`, `TestInterruptedPortalRecordsNothing` or `TestRecordingThePortalRaisesTheSchema`. Two things are left, and I do not hold the finding open for them. Swapping the two version rules where the commands call them passes every Go test, because a test binary is a development build that both rules refuse alike. `make test-upgrade` fails on each swap, and the workflow at `.github/workflows/ci.yml:60-70` runs it on every pull request (REV-009). And no test covers the line of `initSite` that hands the list of a stopped run to the report (`internal/cli/operations.go:327`).

- REV-006: RESOLVED — `docs/project/workspace.md:27` excludes `faber` where the topic rule is taught, `docs/project/documentation.md:61` tells a team to keep its files out of the directory and why, and ADR 0009 records the name as reserved. The `faber-docs` skill and `specs/README.md` still give the rule without the exception. They are the texts an agent reads first, and I leave that as a note.

- REV-007: RESOLVED — The four texts are changed and `make docs-check` passed. `AGENTS.md:23` and `plan.md:37` say `managed_files`, which only `internal/updater` assigns. The table under `docs init` in `docs/reference/cli.md` claims no count and lists five cases, and each left the tree unchanged when I tried it. The help of `faber update` names the place for an edit before `--force`. The help and the refusal of `docs init` name `docs/index.html`.

- REV-008: PARTIAL — Items 1 and 2 are fixed. `portal.plugins` and `portal.languages` given as one string or one object, and `plugins` given as one function, each rendered the page, ran the plugin and highlighted the language. With Docsify blocked the page showed the new sentence in English, and the script checks it in Portuguese. With only a Prism language blocked no message appeared. A `null` inside a list still throws at `portal.js:185` and blanks the site, which the fix does not claim. Item 3, the fonts in the managed theme, is unchanged on purpose. It goes to the owner as a question and stays open here as a decision, not as a defect.

### REV-009: One row of the proof table names a test that cannot prove its claim [MINOR]

`docs/internals/architecture.md:125` reads "The portal commands follow the version rule of an update, and a newer binary may still eject" and names `TestPortalCommandsFollowTheVersionRule`. The table opens with "Every claim this documentation makes about the mechanics has a test that would fail if it stopped being true."

The test runs as a development build over a manifest that names 0.3.0, so it proves one case: a development build is refused. I made `EjectPortal` demand the binary's own release (`internal/updater/portal.go:136`), which refuses a newer binary, and every Go test passed. I made `docs init` accept a newer binary (`internal/updater/portal.go:74`), and every Go test passed. `make test-upgrade` exited 1 under both, at `scripts/test-upgrade.sh:186` and `scripts/test-upgrade.sh:70`.

The row is also loose about `docs init`, which is stricter than an update: it sends a newer binary to `faber update` first. "The version rule of an update" fits `docs eject` alone.

Impact: none on behavior. The claim is proven, by the script and not by the test the row names. A reader who trusts the row and merges the two rules into one sees `make ci-fast` pass.

Proof of a fix: the row names `make test-upgrade` for the cases a development build cannot reach, or "Reproduce an upgrade" lists them, and the row states the rule of each command.

### REV-010: A development build cannot preview the two portal commands [SUGGESTION]

From a development build on a harness that a release installed, `faber update --dry-run` shows its plan and ends with `Preview only. Install faber 0.4.0 or newer to apply` (`internal/updater/run.go:121-126`). `docs/guides/upgrades.md:161` documents that. `faber docs init --dry-run` and `faber docs eject --dry-run` exit 1 with `a dev build cannot write to a harness installed by a release`, for a run that would write nothing. `TestPortalCommandsRefuseAnotherRelease` (`internal/cli/operations_test.go:627`) now holds that refusal in place. `docs/reference/cli.md:245` says a development build is refused "as `faber update` refuses them", which is true of the write and not of the dry run.

Impact: only someone who runs a build of this repository against an adopted project meets it. Either let the two dry runs preview as the update does, or say in the reference that they do not.

To close this evaluation, change the row of REV-009, decide REV-010 and take the fonts of REV-008 to the owner. None of the three holds the merge. When M05.CLOSE01 is recorded, its evidence should carry the new count for the wait, ten failing runs of ten: the line of M01.VAL01 still reports the single run of the first round. Section 6 of the plan keeps its last item, the published site, for the phase after the merge.

## Re-evaluation (2026-12-14)

> Phase: local
> Revision: cf99032 on feat/update-docs-portal, one fix commit over 0a0daab, read as git diff 0a0daab..cf99032
> Verdict: APPROVED

No blocker, no major and no minor finding is open. REV-009 and REV-010 are closed. One item of REV-008, a suggestion, stays open: the fonts in the managed theme, which wait for the owner's answer. This was a narrow pass over one commit, `git diff 0a0daab..cf99032`, 14 files with 150 lines added and 55 removed. I found no regression in it.

REV-009 was the reason for the commit, and I repeated my own proof. Two swaps of the version rules passed every Go test in the last round: `docs eject` demanding the binary's own release, and `docs init` accepting a newer binary. Both now fail `TestPortalCommandsFollowTheVersionRule`. Eight more mutations around the new seam each failed a test: either rule removed, either operation ignoring the release it is given, either public function naming a fixed release, the eject rewriting the release in the manifest, and a recorded portal skipping the rule. The seam is small. `recordPortal` and `ejectPortal` take the release as a value, the two exported functions pass `faber.Version()`, and a file compiled only for tests hands the pair to the test package.

`make ci-fast` exited 0 with 0 lint issues, 91.5% coverage and 19 managed files verified. `make test-upgrade` and `make vuln` exited 0. `scripts/test-portal.sh` passed five runs of five. With the wait removed it failed ten runs of ten on `page rendered before the late language: true`, so the proof of REV-001 holds on this revision. With the skip of empty entries removed it failed three runs of three: the page never rendered and the script timed out. The three browser scripts of this repository's site exited 0 on `127.0.0.1:3131`.

The method is the one of the last round. `make ci-full` is three targets that I ran one by one. The browser scripts ran from copies whose only change is the prefix of the session name. Every mutation ran in a copy of the committed tree under a `mktemp -d` directory, and no tracked file of the checkout changed.

Three things were left as they are on purpose. I record two as limits and not as findings. No test covers the line of `initSite` that hands the list of a stopped run to the report (`internal/cli/operations.go:328`). Both ends of that line are tested, and a seam opened for one line would cost more than it proves. The `faber-docs` skill and `specs/README.md` still give the image rule without the reserved name, while the two pages a person reads say it. The third is the fonts, under REV-008.

This verdict covers local verification. Remote CI, the pull request, the release and the published site are later phases and are not approved here.

- AC-01: PASS — `RecordPortal` now calls `recordPortal` with the binary's release, and nothing else on this path changed. `TestDocsInitRecordsThePortal` passed in `make ci-fast`. After the handover of AC-09 the 0.3.0 build printed `Recorded 8 portal files in .faber.json`, and `faber check` verified 19 managed files.

- AC-02: PASS — Outside this narrow pass, with the update code of `0a0daab`. `TestUpdateKeepsARecordedPortalCurrent` passed and `make test-upgrade` exited 0.

- AC-03: PASS — Outside this narrow pass, with the same code. `TestPortalConflictStopsTheWholeUpdate` passed.

- AC-04: PASS — Outside this narrow pass, with the same code. The same test passed for `--force`, and `make test-upgrade` compares the files with `cmp`.

- AC-05: PASS — Outside this narrow pass, with the same code. `TestCheckHoldsThePortalToItsBaseline` and `TestPortalRecovery` passed, and `make self-check` verified the new digest of the loader.

- AC-06: PASS — `TestUpdateLeavesTheTeamsFilesAlone` passed. `scripts/test-portal.sh` exited 0 five times, now with an empty entry in the team's list of languages, and failed every run without the wait.

- AC-07: PASS — Outside this narrow pass. The shipped `docs/index.html` is unchanged and `TestTeamPageCarriesStaticMetadata` passed.

- AC-08: PASS — Outside this narrow pass, with the same code. The second half of `TestUpdateLeavesTheTeamsFilesAlone` passed, and `make test-upgrade` repeats the case with `diff -r` over `docs/`.

- AC-09: PASS — I repeated the walk. With a portal created by the published 0.2.0 and a changed title, a 0.3.0 build of this revision ran `update` and changed `.faber.json` alone. `docs init` exited 1 with the message and the hint the guide prints. After the guide's steps `docs check` and `check` passed with 19 managed files, and `update --dry-run` printed `Dry run. Nothing to change.`

- AC-10: PASS — `internal/portal` changed in one comment. `TestStarterFilesBelongToTheTeam` and `TestPortalRecovery` passed.

- AC-11: PASS — Outside this narrow pass, with the same code. `TestUpdateRefusesASymlinkedPortalFile` passed for the file and for its directory.

- AC-12: PASS — `TestUpdateIgnoresTheDirectoryName` and `TestPortalFilesAreTheSameEverywhere` passed. The loader changed again, and this repository's copy and the shipped one are the same bytes.

- AC-13: PASS — `TestEjectHandsThePortalBack` passed. `TestPortalCommandsFollowTheVersionRule` now ejects as a newer binary and finds every file in place and the manifest still on the release of the harness. By hand a 0.4.0 build ejected a 0.3.0 portal with `Stopped recording 8 portal files in .faber.json`, and `git status` showed `.faber.json` alone.

- AC-14: PASS — The published 0.2.0 binary refused the schema 4 manifest of AC-09 with `upgrade faber first` for `update`, `update --force`, `update --dry-run`, `check`, `docs init`, `config set`, `status`, `adr list` and `init`, exit 1 each, and `git status` showed no change.

- AC-15: PASS — `make self-check` verified 19 managed files and `TestOwnManagedFilesAreTheShippedOnes` passed. The three browser scripts exited 0 against this repository's `docs/` with the new loader. The published site after the merge belongs to a later phase: section 6 of the plan keeps that item open.

- AC-16: PASS — `make docs-check` passed inside `make ci-fast`. The two rows of `docs/reference/cli.md` that changed say what stamped builds did, as the line of REV-010 reports, and each claim of "Reproduce an upgrade" has its lines in `scripts/test-upgrade.sh`.

- REV-008: PARTIAL — The empty entry is fixed. A `null`, an `undefined`, an empty string or a `false` in `portal.plugins`, `portal.languages` or `plugins` is skipped. In four settings with such entries the page rendered and the team's plugin ran, and the team's language was highlighted in the three that name one. The script carries a `null` and fails without the skip. Item 3, the fonts in the managed theme, stays open as a decision for the owner and not as a defect.

- REV-009: RESOLVED — Both swaps now fail `TestPortalCommandsFollowTheVersionRule`. The test runs each command as an older, an equal, a newer and a development binary over a harness of 0.3.0, with and without a recorded portal, in a dry run and in a write. The row at `docs/internals/architecture.md:125` states the rule of each command. "Reproduce an upgrade" on that page says what `make test-upgrade` does today: three releases, a development build, a recorded portal and the portal commands as an older and as a newer binary.

- REV-010: RESOLVED — The behavior is as it was and the reference now says it, which is the second of the two ways the finding offered. `docs/reference/cli.md:237` and `docs/reference/cli.md:245` say that an older binary and a development build are refused in a dry run as well. On a 0.4.0 harness, a 0.3.0 build and a development build exited 1 for `docs eject`, `docs init` and the dry run of each, and wrote nothing. On a 0.3.0 harness, a 0.4.0 build was refused by `docs init` and its dry run and allowed to eject.

Nothing in this evaluation asks for a change. The fonts of REV-008 go to the owner. When M05.CLOSE01 is recorded, its evidence should carry the count for the wait on this revision, ten failing runs of ten.
