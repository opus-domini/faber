<!-- faber:requirements v2 -->
# Requirements — latest stable versions

> Record · en · `specs/2026-12/14-latest-stable-versions/requirements.md`
> Track: architectural
> Decision: The owner approved the scope for planning on 2026-12-14.

## 1. Summary and Problem

The owner decided on 2026-12-14 that Faber ships with everything on the latest stable version. Today it does not, and nothing in the repository can tell.

A team that runs `faber docs init` receives a portal that loads Docsify 4.13.1, published in June 2023. The latest stable is 5.1.0. The portal loads Mermaid 11.12.0, and the latest stable is 12.4.1. Nine published security advisories affect Mermaid 11.12.0, eight of medium severity and one of low, and none affects 12.4.1. One more affects Prism before 1.30.0, and the Prism that highlights the portal's code is the copy inside Docsify 4.13.1, which is older than the fix. The portal draws a team's own Markdown with `securityLevel: 'strict'`, so the exposure is small. They ship all the same, in a project whose subject is engineering with care.

The tools that build and release Faber are behind as well: golangci-lint, govulncheck, GoReleaser and one GitHub Action.

Nothing notices. Dependabot reads `go.mod` and the `uses:` lines of the workflows. It cannot see an address of a CDN in a script, a tool version written in the `Makefile`, in `mise.toml` and in a workflow step, or the GoReleaser version given as an input of an action. `make vuln` reads Go code alone, so no gate of this repository looks at what the portal loads in a reader's browser.

The cost already showed. One repository that adopted Faber left the portal to run the newer libraries on a site of its own, and it no longer receives a fix of the portal. The documentation promises that a release moves the three libraries in every recorded portal at once, and no release has moved one.

## 2. Current Context (Repository Evidence)

Read on 2026-12-14 at `391f499`. "Latest" is what each source named as its latest stable release that day.

| What | Where the version is written | Written | Latest | Watched by |
|---|---|---|---|---|
| Docsify | `internal/templates/assets/base/docs/assets/faber/portal.js:7`, with a `sha384` hash | 4.13.1 | 5.1.0 | nothing |
| Prism components, 15 languages | `portal.js:10`, one `sha384` hash each in lines 13 to 26 | 1.29.0 | 1.30.0 | nothing |
| Mermaid | `internal/templates/assets/base/docs/assets/faber/mermaid.js:19`, a dynamic `import()` without a hash | 11.12.0 | 12.4.1 | nothing |
| Inter and JetBrains Mono | `portal.js:11`, an address of Google Fonts that carries no version | none | none | nothing to watch |
| Go | `go.mod:3`, repeated in `mise.toml:2`; the workflows read `go.mod` | 1.27.5 | 1.27.5 | nothing |
| Go modules, four direct and one indirect | `go.mod` | current | current | Dependabot, weekly |
| golangci-lint | `Makefile:31`, `mise.toml:5`, `.github/workflows/ci.yml:33` | v2.15.0 | v2.16.0 | nothing |
| govulncheck | `Makefile:32`, `mise.toml:6`, `.github/workflows/ci.yml:90` | v1.10.0 | v1.11.0 | nothing |
| GoReleaser | `.github/workflows/release.yml:372`, an input of its action | v2.20.4 | v2.20.6 | nothing |
| GitHub Actions, seven | `.github/workflows/*.yml`, each by commit hash with its tag in a comment | six current; `release-please-action` v5.0.2 | v5.0.3 | Dependabot, weekly |
| Syft and Cosign | no version: `release.yml` runs their installer actions without one | decided by the action | not read | nothing |
| Runner image | `runs-on: ubuntu-latest`, nine jobs | a label that floats | the label | nothing to watch |

- Note of 2026-12-14, from planning. Three facts of the table were wrong or incomplete, and the plan uses the corrected ones. The portal ships 14 Prism components, not 15, and all 14 have the same bytes in 1.29.0 and 1.30.0. The Go version is written in a third place, `Makefile:1` (`GOTOOLCHAIN`). The installer action of Cosign carries a default, v3.1.5, while v3.1.6 is the latest; the one of Syft installs v1.57.2, which is the latest.
- This repository's own site holds a copy of the portal files in `docs/assets/faber/`. `TestOwnManagedFilesAreTheShippedOnes` keeps the copy and its digests in `.faber.json` equal to the shipped files, so both move together.
- The comment in `mise.toml:4` reads "Keep in sync with the Makefile defaults". No test compares the three places that write the version of golangci-lint or of govulncheck.
- `.github/dependabot.yml` declares two ecosystems, `gomod` and `github-actions`.
- The Prism that runs is the one inside Docsify. The copy in `docsify@4.13.1/lib/docsify.min.js` reads `document.currentScript` the way Prism did before 1.30.0, and the copy in `docsify@5.1.0/dist/docsify.min.js` carries the fix. The component files of ten languages, six of them the ones that teams added, have the same bytes in Prism 1.29.0 and 1.30.0, so their hashes do not change.
- The portal depends on Docsify through a small surface: the options the loader sets (`homepage`, `loadSidebar`, `alias`, `subMaxLevel`, `auto2top`, `topMargin`, `relativePath`, `requestHeaders`), four hooks (`mounted`, `beforeEach`, `doneEach`, `ready`), `vm.route`, `window.Docsify` and `window.Docsify.slugify`. Every option and hook name is still present in the 5.1.0 file. The file moved from `lib/` to `dist/`.
- Docsify 5 brings things the portal already does for itself. It adds its own "Skip to main content" link, and `portal.js:173-177` adds a skip button. It restyles every page, and the portal ships a complete theme of its own, 2743 lines of `theme.css`, with six scripts that select what Docsify draws. It changes how a heading becomes an anchor: slugs are normalized to NFC, emoji variation selectors are removed, an ID made of digits alone is fixed, and `marked` goes from 1.2.9 to 18.
- `internal/contract/docs_references_test.go` ports the link and anchor rules of Docsify 4.13.1 to Go. `docsifyPins` (line 284) fails `TestDocsReferences` when the loader names another Docsify, and its message asks for the port to be verified again. The comment at `docs_references_edge_test.go:13` records that each edge case was compiled by Docsify 4.13.1's own compiler.
- `faber docs check` resolves links between pages and reads no anchor (`internal/portal/sidebar.go`), so the binary carries no rule of a Docsify version.
- Mermaid 12.0.0 declares itself a breaking release: it requires ES2024 and Safari 17.4 or later, bundles ELK and makes it the default layout of flowcharts, state and class diagrams. Its notes say that existing diagrams "will re-lay out and recolour" and that `layout: dagre`, `theme: default` and `look: classic` keep the old look. The portal already sets `theme: 'base'` and `look: 'classic'` (`mermaid.js:23-24`) and names no layout.
- When Mermaid cannot load or a drawing fails, the portal already puts the source of the diagram back in the page (`showSource`, `mermaid.js:690-695`).
- Four repositories that adopted the portal list Prism components of their own in `portal.languages`, each with an address that names 1.29.0 and a hash. `docs/project/documentation.md:95` tells a team to take a component "from the Prism version that `docs/assets/faber/portal.js` names".
- The repository that left the portal moved it to Docsify 5.1.0 and Mermaid 12.4.1 in one change of 45 added and 37 removed lines across the theme, two scripts and the page. That is a floor for the size of the work, measured on an earlier generation of the portal.
- Checks that already read the portal in a browser: `make test-portal`, `make test-mermaid`, `make test-adr` and `make test-comparison`. `make test-upgrade` moves a repository from a published release to the built binary.

## 3. Goals

A release of Faber goes out with every third-party version on the latest stable one: what a team receives in the portal, what the binary is built from, and what builds, checks and publishes it.

The repository can answer "is anything behind?" with one command, and it asks the question by itself on a schedule. Falling behind becomes an event with a date and an owner, never a discovery.

A team receives Docsify 5 and Mermaid 12 through `faber update` alone. Its page and its style sheet need no edit, and a reader loses nothing the site did before. Its diagrams are drawn by the engine Mermaid 12 uses by default, so a flowchart, a state diagram and a class diagram can read differently after the update.

## 4. Out of Scope (Non-Goals)

No copy of the libraries inside the portal: it keeps loading them from jsDelivr. No way for a recorded portal to choose other versions: `faber docs eject` stays the way out.

No change to the team's part of the portal. An entry of `portal.languages` stays a path or an object with `src` and `integrity`, and Faber rewrites no entry a team wrote.

No feature of Docsify 5 or Mermaid 12 is adopted for its own sake: no right sidebar, no collapsible root groups, no key bindings. The portal keeps its behavior and takes the defaults of the libraries, ELK among them, and a new feature is a later spec.

No check of versions inside the `faber` binary. `faber check` stays offline and judges no library version.

No way for a team to change the palette of a diagram. That is the spec `2026-12/14-portal-diagram-palette`.

The repositories that adopted Faber are updated after the release, by the process the owner already uses. That round is not part of this spec, and it includes the Go port of the Docsify rules that one of them carries.

Tools a contributor installs without a pinned version, such as the browser driver of the four browser checks, are named as floating and stay so.

## 5. Functional Requirements

- FR-01: The portal loads the latest stable Docsify, Prism components and Mermaid, each by an exact version. Docsify and every Prism component keep an integrity hash.
- FR-02: `faber update` moves a recorded portal to those versions and changes portal files and `.faber.json` alone. The team's `docs/index.html`, its style sheet, its pages and its entries in `portal.languages` need no edit for the site to work. A script the team lists in `portal.plugins` keeps loading in the documented order, and whether its own code runs on the new Docsify is the team's to verify.
- FR-03: A reader can do on the new portal everything the portal of 0.3.1 allowed: follow the sidebar and its sections, search, read highlighted code in the shipped languages and in a team's, copy a code block, pan, zoom and open a diagram in full screen, zoom an image, use the ADR catalog with its filters, land on a heading below the top bar, and skip to the content. The site keeps its message when Docsify cannot load, the setting that turns the fonts off, and both languages of its labels.
- FR-04: The portal shows one way to skip to the content, with the label of the site's language.
- FR-05: A diagram that names no layout of its own is drawn by ELK, the default engine of Mermaid 12. A diagram that names one in its frontmatter gets it, so one line keeps dagre for a diagram tuned by hand. Every diagram of this repository's own documentation is read again under ELK, and one that no longer fits its column or lost its reading order is reworked in its Markdown.
- FR-06: Markdown that Docsify 5 renders differently from 4.13.1 is legible in the portal's theme. The plan lists each difference it finds, and the release notes name the ones a reader or a writer sees.
- FR-07: The Go port of the link and anchor rules in `internal/contract` follows the Docsify the loader names. Every edge case of `TestDocsReferences` is compiled again by that Docsify's own compiler.
- FR-08: Go, every module of `go.mod`, golangci-lint, govulncheck, GoReleaser and every GitHub Action are on their latest stable version. Syft and Cosign get a version that the repository states, or a line in the inventory that says what decides it.
- FR-09: The repository holds one inventory of everything third-party it pins or lets float. An entry names what the thing is, where its version is written, the source that publishes it and, for a floating one, why it floats.
- FR-10: A version is written once. Where a tool forces a second copy, a check of `make ci-fast` proves that the copies agree and names both places when they do not.
- FR-11: A check of `make ci-fast` fails when a file that ships or builds Faber names a third-party version that the inventory does not list. It names the file and the reference. It uses no network.
- FR-12: One Makefile target compares every pin with its source. It prints one row per entry with the place, the written version, the latest stable one and a state: current, behind, held or floating. It exits non-zero when an entry is behind or when a source gave no answer, and it says which of the two happened.
- FR-13: The latest stable version is the one its source marks as such: the `latest` tag of an npm package, the latest release of a GitHub repository that is neither a draft nor a prerelease, the newest stable Go, and the newest version of a Go module that is neither a prerelease nor retracted. The highest version number that a source lists is not the rule.
- FR-14: A scheduled workflow runs the comparison every week and on demand. When an entry is behind it opens one issue that lists the entries, the written and the latest versions. A later run updates that issue and opens no second one, and a run that finds everything current closes it.
- FR-15: A release is not published while an entry is behind. The refusal comes before the tag and any artifact exist, and it names the entry, the written version and the latest one.
- FR-16: An entry can be held behind with a reason and a review date written in the inventory. The comparison reports it as held, with both, and passes until the date. From the date on it fails.
  - Note of 2026-12-14, from review (REV-009): an advisory ends the hold of a pin of the portal alone, as FR-17 says. On any other pin the hold stands until its date, and the row names the advisory.
- FR-17: The comparison names every pin of the portal whose written version a published security advisory affects, held or not, and fails for it.
- FR-18: The release notes of the release that moves the portal name the three versions, what a reader sees differently, the browsers that draw a diagram and three things for a team: its flowcharts, state and class diagrams are laid out again, with the frontmatter line that keeps dagre for one diagram; the version in the address of its own Prism entries can move; and a plugin of its own is the team's to verify.
- FR-19: A version counts as the latest stable one seven days after its publication. A version that fixes a published advisory affecting the written one counts at once.
  - Note of 2026-12-14, from review (REV-001): the immediate count holds for every pin, so the comparison looks up the advisories of every pin where they are published: the advisory database of GitHub, reviewed ones and reports of malware, for npm packages, Go modules, tools and actions; the advisories a repository publishes itself and GitHub has not reviewed; and the Go vulnerability database, through OSV, for Go. An advisory fails only a pin of the portal, as FR-17 says; for any other pin it is named and its fix counts at once.

## 6. Non-Functional Requirements and Invariants

- NFR-01: `make ci-fast` and `make test` never reach a registry for this spec. An outage of npm, GitHub or the Go proxy cannot fail a pull request that moves no version.
  - Note of 2026-12-14, from planning: the release pull request is the one exception, by FR-15. Its check reaches the sources, in a step outside `make ci-fast`, so an outage can hold a release and nothing else.
- NFR-02: The comparison never passes on missing data. A source that is unreachable, answers an error or answers without a version is a failure of its own kind, never "current".
- NFR-03: Everything the portal loads from a CDN names an exact version. No range, no `latest` and no major-only address ships.
- NFR-04: No lint rule, exclusion, test or assertion is removed or weakened to move a version. A finding of a newer linter is fixed in the code.
- NFR-05: The comparison sends the public names of the packages to their public sources and nothing else. It needs no secret beyond the token a workflow already has.
- NFR-06: `faber update` keeps its rule for `docs/`: it writes and removes portal files alone.
- NFR-07: The documentation names no exact version of a pinned library. It states the policy and where the versions are written, and an exact version cited in a page of `docs/` is a failure of `make docs-check`. An ADR may date a decision with the versions of its day.
- NFR-08: The workflow of FR-14 holds the least permissions that open, edit and close an issue, and it runs no code of a pull request.

## 7. Acceptance Criteria

- AC-01 (FR-08, FR-12): Given the branch of this spec, when the comparison runs, then it exits 0 and every entry reads current, held or floating. On 2026-12-14 that meant Docsify 5.1.0, Prism 1.30.0, Mermaid 12.4.1, golangci-lint v2.16.0, govulncheck v1.11.0, GoReleaser v2.20.6 and `release-please-action` v5.0.3; the comparison of the day decides the numbers.
- AC-02 (FR-12): Given a scratch copy in which the Mermaid pin is one release back, when the comparison runs, then it exits non-zero and one row names the file, the written version and the latest one. A run that passes because the lookup of that entry failed is wrong.
- AC-03 (FR-12, NFR-02): Given the comparison pointed at a source that refuses the connection, when it runs, then it exits non-zero and the row of that entry says that the source gave no answer. A row that reads current is wrong.
- AC-04 (FR-13): Given the three sources as they were on 2026-12-14, when the comparison reads them, then it names Mermaid 12.4.1 and not 13.0.0-beta.6, Prism 1.30.0 and not 2.0.0-alpha.1, and Docsify 5.1.0 and neither 5.0.0-rc.4 nor the 4.9.4 of its `next` tag. Taking the highest number a source lists is wrong.
- AC-05 (FR-09, FR-10, FR-11, NFR-03): Given an address of a CDN with a version added to a portal file and not to the inventory, when `make ci-fast` runs, then it fails and names the file and the address. Given the version of golangci-lint changed in the workflow alone, then it fails and names the places that disagree.
- AC-06 (FR-16): Given an entry one release behind with a hold whose review date is in the future, when the comparison runs, then it exits 0 and the row shows the reason and the date. Given the same hold with the date reached, then it exits non-zero.
- AC-07 (FR-16, FR-17): Given the Mermaid pin set to 11.12.0 with a hold, when the comparison runs, then it exits non-zero and names the advisories that affect that version. A hold that silences an advisory is wrong.
- AC-08 (FR-02, NFR-06): Given a repository on 0.3.1 with a recorded portal, an untouched starter page, a style sheet that sets `--accent` and one entry of `portal.languages` at Prism 1.29.0 with its hash, when `faber update` of the new binary runs, then it changes files in `docs/assets/faber/` and `.faber.json` alone, `faber check` passes and a second run reports nothing to update.
  - Note of 2026-12-14, from review (REV-006): the same release changes one sentence of the `faber-docs` skill, so the update also rewrites `.agents/skills/faber-docs/SKILL.md`, a file Faber manages. "Alone" in this criterion and in FR-02 is about the team's files: under `docs/` only portal files change, and no file of the team changes.
- AC-09 (FR-03): Given the repository of AC-08 served in a browser, when a reader uses it, then each action of FR-03 works, a code block in the team's language is highlighted, the accent is the team's, the console shows no error and the network shows no request for Docsify 4, Prism 1.29.0 from the portal's own list, or Mermaid 11.
- AC-10 (FR-04): Given any page of the new portal, when it loads, then one element skips to the content and its label follows the language of the site. Two skip links, or one in English on a site in Portuguese, is wrong.
- AC-11 (FR-05): Given every page of this repository with a diagram, when the new portal draws them, then a flowchart that names no layout is drawn by ELK, no label is cut or covers another, each diagram fits its content column at 100% and its nodes follow the reading order of its source. Given a flowchart whose frontmatter names `layout: dagre`, then dagre draws it. A portal that reports ELK in its configuration and still draws with dagre is wrong, and so is one that ignores the frontmatter.
- AC-12 (FR-03): Given a browser in which the Mermaid module fails to load, when a page with a diagram opens, then the page shows the source of the diagram as text and every other action of FR-03 works.
- AC-13 (FR-07): Given the edge cases of `TestDocsReferences`, when each is compiled by the Docsify the loader names, then the Go port gives the same target and the same heading ID. At least one case whose ID differs between Docsify 4.13.1 and the new one is in the table and expects the new result. Changing the version in `docsifyPins` without that run is wrong.
- AC-14 (FR-08, NFR-04): Given the code under the latest golangci-lint, when `make lint` runs, then it reports 0 issues, and the diff of `.golangci.yml` adds no exclusion and disables no linter.
- AC-15 (FR-14, NFR-08): Given the scheduled workflow started by hand on a branch where one entry is behind, when it runs twice, then one issue exists and lists that entry. When it runs after the entry is current, then the issue is closed.
- AC-16 (FR-15): Given a release pull request while one entry is behind with no hold, when its checks run, then the release check fails and names the entry, and no tag exists. Given every entry current, then it passes.
- AC-17 (FR-03, FR-06): Given this repository's own site on the new portal, when `make test-portal`, `make test-mermaid`, `make test-adr` and `make test-comparison` run, then each exits 0. `make test-upgrade` exits 0 from the last published release to the built binary.
  - Note of 2026-12-14, from planning: `make test-upgrade` builds every version it compares from the working tree and downloads nothing, so it cannot hold the portal of 0.3.1. It must exit 0 as it is. The move from the published 0.3.1 is AC-08, checked with the published binary.
- AC-18 (NFR-07): Given `docs/` after the change, when `make docs-check` runs, then it exits 0. With the exact version of a pinned library written into a guide, it exits non-zero and names the page and the line.
- AC-19 (FR-01, FR-03): Given the release published, when the public site of this repository is read in a browser, then its portal files are the shipped ones, the actions of FR-03 work and the three browser scripts exit 0 against the public address.
- AC-20 (FR-19): Given a source whose newest stable release is three days old and whose previous one is older than seven days, when the comparison runs with the pin at the previous one, then the entry reads current and its row names the newer release and the day it starts to count. Given the same release at seven days, then the entry reads behind. A comparison that reads the clock of the machine and no publication date is wrong.
- AC-21 (FR-17, FR-19): Given a pin whose written version a published advisory affects and a release of three days that fixes it, when the comparison runs, then the entry fails at once and names the advisory and the fixed version.

## 8. Expected Impacts (Architecture, Contracts, CLI/API, Docs)

The portal files `portal.js`, `mermaid.js`, `theme.css` and the scripts that touch what Docsify draws change, in the shipped templates and in this repository's copy. A team's starter files do not change. The `faber` CLI gains no command and no flag, and `.faber.json` keeps schema 4.

A reader of any site on the portal sees Docsify 5 and Mermaid 12 after `faber update`. Every flowchart, state diagram and class diagram is laid out again by ELK, on this repository's site and on every site that takes the update. The same diagram can read differently on the portal and in the preview of GitHub, whose Mermaid a team does not control. A diagram needs a browser that runs ES2024, which for Safari means 17.4 or later. An older browser shows the source of the diagram. That floor is new and the documentation page states it.

A heading whose anchor Docsify 5 computes differently gets a new address, so a link to it from outside the site can break. The plan measures how many headings of this repository change, and the release notes say which shapes of heading are affected.

`internal/contract` changes its port of the Docsify rules and gains the checks of FR-10 and FR-11. The inventory is a new file that those checks and the comparison read. The plan decides its format and place, and `depguard` in `.golangci.yml` changes only if a package gains an import.

The `Makefile` gains the target of FR-12, and `mise.toml`, `ci.yml` and `release.yml` change where a version is written. A new workflow runs on a schedule with permission to write issues. The release workflow or the checks of a release pull request gain the refusal of FR-15. `AGENTS.md` lists the new target.

A new ADR records the policy: what Faber pins, what counts as the latest stable version, what refuses a release, and what a hold is. `docs/project/documentation.md` states the policy for the portal and the browser floor, `docs/internals/releasing.md` describes the refusal and the hold, and `CONTRIBUTING.md` says how to move a version.

The change replaces two major versions of what a team's site runs. It is a breaking change for a reader on an old browser, for a link to a heading whose anchor moves and for a diagram tuned for dagre, so the release is 0.4.0.

## 9. Risks and Mitigations

- Docsify 5 can change markup that the theme and the six scripts select, and a broken selector fails without an error. AC-09 and AC-17 read the site in a browser, and the plan compares pages before and after by pixels against the capture noise of the day.
- ELK redraws every flowchart, state and class diagram, and one tuned by hand for dagre can lose its shape. The owner chose the default of Mermaid 12 knowing it. AC-11 reads every diagram of this repository, FR-05 leaves one frontmatter line as the way back for a diagram, and FR-18 puts both in the release notes.
- The spacing the portal gives a flowchart was tuned for dagre, and ELK is a larger download. The plan measures the size and the time to the first diagram before and after, and tunes the spacing against the diagrams of this repository.
- A team entry at Prism 1.29.0 runs beside a newer Prism core. The component files have the same bytes in both versions, AC-08 and AC-09 carry such an entry, and FR-18 tells the team how to move it.
- The Go port can pass with the new version string and the old rules. AC-13 requires a case that tells the two versions apart.
- A release can be blocked by a library published an hour earlier, or by one that breaks the portal. FR-19 keeps a release of less than seven days from counting, and FR-16 gives a hold with a date.
- A hold can become permanent. Its date fails the comparison, and FR-17 never lets it cover an advisory.
- The comparison can rot into a check that always passes. NFR-02, AC-02 and AC-03 make missing data a failure.
- The weekly issue can be ignored. FR-15 turns it into a stop at the next release.
- A registry can be down on the day of a release. The refusal then says that the source gave no answer, and the release waits or the run is repeated. The plan decides whether a hold may cover an outage.
- An anchor that moves breaks a link from another site. The release is 0.4.0, and its notes name the shapes of heading that change.
- The work is larger than the 82 lines the earlier generation needed, because the portal gained a loader and a style sheet since. The plan orders it so that the tools and the comparison land before the portal.

## 10. Decisions and Open Questions

### Decisions

No question of scope is open. The owner decided each point on 2026-12-14 and approved this scope for planning.

- A version that falls behind meets both the weekly issue of FR-14 and the refusal of a release of FR-15. The hold of FR-16 is the only exception. The weekly issue alone reports and stops nothing, and the refusal alone shows the delay on the day of a release.
- A version counts seven days after its publication, and at once when it fixes an advisory (FR-19). A release that is broken or was published by a compromised account is usually withdrawn within days, and the portal's scripts run in the browser of every reader of every site. On the day of the decision this kept golangci-lint v2.16.0 and GoReleaser v2.20.6 from counting for two and three more days.
- A diagram that names no layout is drawn by ELK (FR-05). The suggested default was dagre, the engine of today, so that an update would redraw no diagram and the portal would match the preview of GitHub. The owner chose the default of Mermaid 12: Faber follows the latest stable version in its defaults as well, and a diagram keeps dagre with one line of frontmatter.
- The comparison looks for published security advisories and fails for a pin of the portal that one affects, held or not (FR-17). It gives the libraries of the portal the gate that `make vuln` gives Go code.
- A person or an agent moves a version, in a pull request. No bot is added: a major version needs the portal ported, and Dependabot keeps opening the pull requests of the two ecosystems it reads.

The plan and its decision record decide the format and the place of the inventory, where a release is refused, and how the Go port is verified against the new Docsify.
