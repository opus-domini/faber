<!-- faber:execution v8 en -->

# Execution — latest stable versions

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)

<!-- faber:baseline
     requirements.md sha256:0022f6e074cad3a2335650f2869346ee9d068bbd97a067fe98b1c612e17cede8
     plan.md sha256:afb8a335dfad62641bed71983508a8c0ba7a110dea15151bcee0f57fb218e08d -->

## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Name every version the repository writes | 5 of 5 | — |
| M02: Compare every entry with its source | 9 of 9 | — |
| M03: Move the tools | 5 of 5 | — |
| M04: Move the portal to Docsify 5 | 10 of 10 | — |
| M05: Move the portal to Mermaid 12 | 9 of 9 | — |
| M06: Ask every week and refuse a release | 6 of 6 | — |
| M07: Record the decision and teach it | 8 of 8 | — |
| FINAL: Final Validation | 5 of 5 | — |

### M01: Name every version the repository writes

- [x] M01.TASK01: Create a single inventory of third-party versions · [EV-001](#ev-001)
- [x] M01.TASK02: Derive toolchain versions from their primary declarations · [EV-001](#ev-001)
- [x] M01.TASK03: Test inventory completeness, consistency and exact pins · [EV-001](#ev-001)
- [x] M01.VAL01 (AC-05): Prove each inventory check catches invalid declarations · [EV-001](#ev-001)
- [x] M01.CLOSE01: Run `make ci-fast` and read the inventory against the table of section 1 · [EV-001](#ev-001)

### M02: Compare every entry with its source

- [x] M02.TASK01: Add the five sources behind one interface · [EV-002](#ev-002)
- [x] M02.TASK02: Add the rule of the version that counts, the hold, the advisories and the four states · [EV-002](#ev-002)
- [x] M02.TASK03: Add `cmd/versions` with its rule, its report and `make versions-check` · [EV-002](#ev-002)
- [x] M02.VAL01 (AC-02, AC-03): Exercise version comparison against local registries · [EV-002](#ev-002)
- [x] M02.VAL02 (AC-04): Check the recorded npm responses against the comparison · [EV-002](#ev-002)
- [x] M02.VAL03 (AC-06, AC-07): Verify the expiry of version holds · [EV-014](#ev-014)
- [x] M02.VAL04 (AC-20, AC-21): Test the seven-day waiting period with a fixed clock · [EV-014](#ev-014)
- [x] M02.VAL05 (AC-02): Compare all pins with their live sources · [EV-002](#ev-002)
- [x] M02.CLOSE01: Pass the fast checks and the offline test suite · [EV-014](#ev-014)

### M03: Move the tools

- [x] M03.TASK01: Update the Go tools and release workflow dependencies · [EV-003](#ev-003)
- [x] M03.TASK02: Fix in the code whatever the newer linter reports · [EV-003](#ev-003)
- [x] M03.VAL01 (AC-14): Check the new linter without weakening the rules · [EV-003](#ev-003)
- [x] M03.VAL02 (AC-01): Verify the tool, module and action versions against their sources · [EV-003](#ev-003)
- [x] M03.CLOSE01: Run `make ci-full` and `make release-check` · [EV-003](#ev-003)

### M04: Move the portal to Docsify 5

- [x] M04.TASK01: Load Docsify 5 and its plugins from the new locations · [EV-004](#ev-004)
- [x] M04.TASK02: In `theme.css`, restore the spacing of 0.3.1 under Docsify 5 · [EV-004](#ev-004)
- [x] M04.TASK03: Build a page covering the supported Markdown constructs · [EV-004](#ev-004)
- [x] M04.TASK04: Compare the Go heading rules with Docsify fixtures · [EV-004](#ev-004)
- [x] M04.TASK05: Check the skip link on both portal variants · [EV-004](#ev-004)
- [x] M04.VAL01 (AC-09, AC-10): Verify reader interactions on both sites · [EV-004](#ev-004)
- [x] M04.VAL02 (AC-13): Match generated anchors to the heading contract · [EV-004](#ev-004)
- [x] M04.VAL03 (AC-08): Exercise the upgrade from a recorded 0.3.1 portal · [EV-004](#ev-004)
- [x] M04.VAL04 (AC-17): Check catalog navigation, comparisons and page layouts · [EV-004](#ev-004)
- [x] M04.CLOSE01: Run `make ci-fast` and read the page of TASK03 in both languages · [EV-004](#ev-004)

### M05: Move the portal to Mermaid 12

- [x] M05.TASK01: Load Mermaid 12 and use its default layout · [EV-005](#ev-005)
- [x] M05.TASK02: Review all 23 diagrams for readability under ELK · [EV-005](#ev-005)
- [x] M05.TASK03: Test explicit layouts and failure to load Mermaid · [EV-005](#ev-005)
- [x] M05.TASK04: Measure Mermaid downloads and time to first diagram · [EV-005](#ev-005)
- [x] M05.VAL01 (AC-11): Verify diagram layouts and page widths in the browser · [EV-007](#ev-007)
- [x] M05.VAL02 (AC-12): Keep diagram source readable when Mermaid is unavailable · [EV-005](#ev-005)
- [x] M05.VAL03 (AC-08): Repeat the update from the published 0.3.1 with the binary of this milestone · [EV-012](#ev-012)
- [x] M05.VAL04 (AC-17): Run the browser checks of the portal and `make test-upgrade` · [EV-005](#ev-005)
- [x] M05.CLOSE01: `make ci-fast` and `make versions-check` exit 0 · [EV-012](#ev-012)

### M06: Ask every week and refuse a release

- [x] M06.TASK01: Add `.github/workflows/versions.yml` and `scripts/versions-issue.sh` · [EV-008](#ev-008)
- [x] M06.TASK02: Add the step for a release pull request to the job `Fast CI Gate (PR)` · [EV-008](#ev-008)
- [x] M06.TASK03: Read the documentation of Dependabot for the cooldown and give both ecosystems seven days · [EV-008](#ev-008)
- [x] M06.VAL01 (AC-15): Check issue creation and updates with a simulated GitHub CLI · [EV-008](#ev-008)
- [x] M06.VAL02 (AC-16): Exercise the release refusal on a pull request with authorization · [EV-009](#ev-009)
- [x] M06.CLOSE01: Run `make ci-fast` and read the new workflow line by line · [EV-009](#ev-009)

### M07: Record the decision and teach it

- [x] M07.TASK01: Create ADR 0010 and write the policy into it · [EV-010](#ev-010)
- [x] M07.TASK02: Document the version policy and how to release · [EV-010](#ev-010)
- [x] M07.TASK03: Add the test that no page of `docs/` cites the exact version of a pinned library · [EV-010](#ev-010)
- [x] M07.TASK04: Write the items of FR-18 into the description of the pull request, for the notes of 0.4.0 · [EV-015](#ev-015)
- [x] M07.VAL01 (AC-18): Check the documentation for forbidden version pins · [EV-010](#ev-010)
- [x] M07.VAL02 (AC-01): Run `make versions-check` on the final tree: exit 0 · [EV-010](#ev-010)
- [x] M07.VAL03 (AC-19): Compare the published portal with the expected release · [EV-016](#ev-016)
- [x] M07.CLOSE01: Run `make ci-full` and the four browser checks, and ask for an independent review of the whole diff · [EV-017](#ev-017)

### FINAL: Final Validation

#### Publication

- [x] FINAL01: Verify all twenty-one criteria against the final revision · [EV-019](#ev-019)
- [x] FINAL02: Recheck documentation and outstanding work for this phase · [EV-019](#ev-019)

#### CI

- [x] FINAL03: Exercise the weekly workflow with an outdated dependency · [EV-019](#ev-019)

#### Release

- [x] FINAL04: Confirm that the release pull request ran the version check · [EV-019](#ev-019)
- [x] FINAL05: Confirm that the notes of 0.4.0 carry the items of FR-18 · [EV-019](#ev-019)

## 2. Evidence

### EV-001

**Every written version is listed, copies agree and shipped addresses name exact versions**

- **Recorded** 2026-12-14 on an uncommitted diff
- **Done** M01.TASK01–TASK03
- **Passed** M01.VAL01, M01.CLOSE01

scripts/go-test-nonempty.sh for TestEveryWrittenVersionIsListed, TestCopiesOfAVersionAgree and TestEveryShippedAddressNamesAnExactVersion in ./internal/versions: 1 passed each, over this repository and over in-memory trees.

Four mutations of the real tree, each restored from its copy and compared with cmp: a chart.js address added to portal.js, golangci-lint changed in mise.toml alone, the Mermaid address cut to mermaid@11, and a go install of golangci-lint@v2.16.0 added to ci.yml.

make ci-fast exited 2 each time and named portal.js:10 with the address, mise.toml:5 against Makefile:33, mermaid.js:19 with no version after the address, and ci.yml:33 with the reference.

After the last restore make ci-fast exited 0 with 0 lint issues.

The inventory reads 21 pinned entries and 3 floating ones, the rows of section 1. FuzzNumbers ran 15s without a failure.

### EV-002

**The version comparison reports entries behind and never reads a missing answer as current**

- **Recorded** 2026-12-14 on an uncommitted diff
- **Done** M02.TASK01–TASK03
- **Passed** M02.VAL01–VAL05, M02.CLOSE01

scripts/go-test-nonempty.sh for TestAnEntryOneReleaseBackReadsBehind, TestASourceThatGivesNoAnswerIsNeverCurrent (4 sources by 6 ways of not answering), TestRecordedAnswersNameTheLatestStableVersion, TestAHoldKeepsAnEntryBehindUntilItsDate, TestAReleaseCountsSevenDaysAfterItsPublication and TestAnAdvisoryFailsAtOnce in ./internal/versions: 1 passed each, against local servers with a fixed clock.

Six mutations, each restored from its copy: a failed lookup read as current, the highest number listed as the rule (the test named 13.0.0-beta.6), no publication date read, a hold that covers an advisory, a hold that never ends, the token sent to every source.

The named tests failed each time.

The five sources are reached through one type, Sources, with an address each.

make versions-check against the real sources on the old portal: non-zero, the built command exited 1 and named Docsify, Prism and Mermaid behind with 1 and 9 advisories, and goldmark, GoReleaser and Cosign behind; a run without a token printed the same report with 24 requests to GitHub.

make ci-fast exited 0 with 0 lint issues.

make test with HTTP_PROXY, HTTPS_PROXY and ALL_PROXY on a port that refuses and GOPROXY=off exited 0, and the built command under the same refusal exited 2 with 21 entries without an answer.

### EV-003

**GoReleaser, Cosign and goldmark move up; three younger releases are held back**

- **Recorded** 2026-12-14 on an uncommitted diff
- **Done** M03.TASK01, M03.TASK02
- **Passed** M03.VAL01, M03.VAL02, M03.CLOSE01

GoReleaser moved to v2.20.5 and Cosign to v3.1.6, both releases that fix advisories of their own, and goldmark moved to github.com/yuin/goldmark/v2 v2.1.16. golangci-lint, govulncheck and the release-please action stay, because the release after each is younger than seven days.

The ported reader and the old one, side by side in a scratch module under .work/tmp/, return the same lines for 761 Markdown files and templates (75,946 lines; 88 files and 4,320 lines in this repository), and section 2 names what a fuzz of one against the other found. scripts/go-test-nonempty.sh for TestLinesAtTheEdgesOfCommonMark and TestParseFromManyGoroutines (with -race) in ./internal/markdown: 1 passed each; FuzzParse for 45 s without a failure. Mutation, restored from its copy and compared with cmp: a comment counted as content fails TestSectionContent/comment and TestLinesAtTheEdgesOfCommonMark. A second mutation, a walk into every child instead of block children alone, failed no test and changed no line of the corpus, so the filter was removed as code without effect.

TASK02: golangci-lint v2.16.0, built in a scratch directory, reports 0 issues on this tree, and the pinned check refuses that binary by its version.

VAL01: make lint with v2.15.0 inside make ci-full, 0 issues; git diff main -- .golangci.yml adds the strict rules of cmd/versions and internal/versions and changes the allowed path of goldmark to its v2, with no exclusion and no linter disabled.

VAL02: the built comparison exits 1 with 18 current, 0 held, 3 floating, 3 behind and 0 without an answer; the three behind are Docsify, Prism and Mermaid, which M04 and M05 move, and each of the five rows with a newer release names the day it counts (goldmark v2.1.17 and golangci-lint v2.16.0 on 2026-12-16, govulncheck v1.11.0 and GoReleaser v2.20.6 on 2026-12-17, release-please-action v5.0.3 on 2026-12-21). CLOSE01: make ci-full exit 0 (0 lint issues, tests with -race, the upgrade script, govulncheck with no vulnerability); make release-check exit 0 with GoReleaser v2.20.5 built from source, and exit 0 with the v2.20.6 of this machine.

The release workflow itself runs only on a release, so the two tools are proven there by the release of 0.4.0.

### EV-004

**The portal loads Docsify 5.1.0 and Prism 1.30.0, and an update from 0.3.1 applies cleanly**

- **Recorded** 2026-12-14 on an uncommitted diff
- **Done** M04.TASK01–TASK05
- **Passed** M04.VAL01–VAL04, M04.CLOSE01

The portal loads Docsify 5.1.0 and the Prism components of 1.30.0, and section 2 names what the port changed and what a page gets differently.

make test-portal exit 0: on the default site and on the customized one, at 1440 px and at 390 px, a reader skips to the content with one control in Portuguese, follows the sidebar and its sections, searches, reads highlighted code in a shipped language and in the team's, copies a block, pans, zooms and opens a diagram, zooms an image, filters the catalog, hides the navigation with its control and with the key, gets the site's own page for a missing route and opens and closes the drawer; the console has no error and no deprecation, one Docsify is requested and none of version 4, and Prism 1.29.0 only for the team's entry.

The page hands the 31 heading cases and the 15 link cases of internal/contract/testdata/docsify.json to the compiler and the router of the loaded Docsify, and every one agrees; against the portal of 0.3.1 fourteen heading cases differ.

In a copy of the tree 27 mutations of the portal and of the file each make the check fail, among them the portal's own skip button put back ("2 controls skip to the content"), a fixed English skipLink ("skip label: Skip to content") and one hyphen written for the em dash case. A mutation that passed named a condition no tap reaches, and it was removed. scripts/go-test-nonempty.sh for TestDocsReferencesHeadingIDs, TestDocsReferencesLinkTargets, TestDocsReferencesDetectsBreakage and TestDocsReferences each report one matching pass, with 46 cases of the file passing; seven mutations of the Go port each fail go test ./internal/contract, the rule that joins hyphens on eight cases with the em dash one among them.

VAL03: a repository created by the published 0.3.1 with a recorded portal, the starter page as created, a sheet that sets --accent and one portal.languages entry at Prism 1.29.0 with its hash; faber update of the tree built as 0.4.0 changed .faber.json and six files of docs/assets/faber/ and nothing else, faber check reported 6 passed, and a second run reported "Already verified.

No changes required."; served, its C block has 10 highlighted tokens, the accent is #f59e0b, one control skips with the Portuguese label, the console is clean and the requests are Docsify 5.1.0 once, Prism 1.30.0 fourteen times and 1.29.0 for prism-c alone.

The request for Mermaid 11 that AC-09 forbids ends in M05.

VAL04: scripts/test-adr.sh, scripts/test-comparison.sh and scripts/test-mermaid.sh exit 0 against the site of the working tree, the last one now reading the English labels of the two controls and failing when one changes; all 33 pages against the site of 0.3.1, at 1440 px and at 390 px: 20 pages with 0 differing pixels at each width, and the 13 with a diagram differ by 98 to 712 pixels at 1440 px and 441 to 2307 at 390 px, inside the same boxes and by the same amounts as two captures of the 0.3.1 site (100 to 691 and 424 to 2408).

That comparison found five notices of this repository written as raw HTML with the class of Docsify 4, now on the new class.

make test-upgrade exit 0. CLOSE01: make ci-fast exit 0, and the page of constructs was read at both widths in English and in Portuguese, with the five kinds of callout labeled in each language.

### EV-005

**The portal loads Mermaid 12.4.1 and `make versions-check` finds nothing behind**

- **Recorded** 2026-12-14 on an uncommitted diff
- **Done** M05.TASK01–TASK04
- **Passed** M05.VAL01–VAL04, M05.CLOSE01

The portal loads Mermaid 12.4.1 with no layout named, and a node of a flowchart or a state diagram is as wide as its text; section 2 names what the port found and what ELK costs.

Two diagrams were reworked in their Markdown, the state diagram of the CLI reference and the second diagram of the sessions page. scripts/test-mermaid.sh now walks the 17 pages of docs/ with a diagram in a window of 1366 by 768: make test-mermaid DOCS_PORT=3142 exit 0, the 19 diagrams ELK draws at 100 percent with no label outside its node and no curved edge, the four sequence diagrams at 100 percent.

Each of seven changes to the served site fails it: the CLI labels on one line (drawn at 91%), dagre named as the default (8 of 8 edges are curves), labels grown after the layout (a label leaves its node), the same in every diagram (71%), a diagram Mermaid rejects (not drawn), and the width of a node left to Mermaid for flowcharts (90%) and for state diagrams (88%).

make test-portal exit 0: the first diagram of the guide is drawn by ELK, reported as elk, with 0 of 2 edges curved, the one with layout: dagre in its frontmatter has 2 of 2, the site requests one Mermaid, not 11, and with every request for Mermaid refused a whole reader pass shows both diagrams as the text of their source, with no frame, no uncaught error and the console line failed to load Mermaid.

Each of ten mutations fails it, among them dagre as the default, the frontmatter dropped, Mermaid 11 loaded, a second Mermaid requested, a failed load left hidden, uncaught or silent, a failed diagram without its source or with a frame, and a filter of the catalog that does not clear; the 27 mutations of M04 still fail it.

The update from a clone of the published 0.3.1 lab with the branch built as 0.4.0: Applied 7 changes, git status .faber.json and six files of docs/assets/faber/ only, the seven portal files byte for byte the shipped ones, faber check 6 passed, a second run Already verified; served in a browser, Docsify 5.1.0 once, Mermaid 12.4.1 alone in 31 files, Prism 1.30.0 in 14 and 1.29.0 only for the team's prism-c, a diagram laid out by ELK with straight edges, C and Go highlighted, accent #f59e0b, one skip control in Portuguese, 0 errors and 0 warnings. scripts/test-adr.sh and scripts/test-comparison.sh against port 3142, and make test-upgrade: exit 0.

make ci-fast exit 0.

make versions-check exit 0: 21 current, 0 held, 3 floating, 0 behind, 0 without an answer, 0 advisories.

The make targets of the three browser scripts point at port 3000, which another session holds, so the scripts ran against a server of the working tree on port 3142.

### EV-006

**The diagram walk measured the box around a label, so an oversized label passed**

- **Recorded** 2026-12-14 on an uncommitted diff
- **Reopened** M05.VAL01: The walk of scripts/test-mermaid.sh measured the box around a label, so a label the theme scaled past its node passed, and the line above names one mutation as two. The walk now measures the label itself.
- **Also reopened** M05.CLOSE01

### EV-007

**The diagram check measures the label itself and fails on each of eight broken sites**

- **Recorded** 2026-12-14 on an uncommitted diff
- **Repairs** [EV-006](#ev-006)
- **Passed** M05.VAL01, M05.CLOSE01

scripts/test-mermaid.sh now measures the label itself, the span or text a node draws.

make test-mermaid DOCS_PORT=3142 exit 0 on the final tree: the 19 diagrams ELK draws at 100 percent with no label outside its node and no curved edge, and the four sequence diagrams at 100 percent.

Each of eight changes to the served site fails it: the CLI labels on one line (drawn at 91%), dagre named as the default (8 of 8 edges are curves), labels set larger before the layout (71%), labels grown after it and labels scaled by the theme (a label leaves its node), a diagram Mermaid rejects (not drawn), and the width of a node left to Mermaid for flowcharts (90%) and for state diagrams (88%).

make ci-fast exit 0.

### EV-008

**A workflow keeps one issue for versions behind and release pull requests run the check**

- **Recorded** 2026-12-14 on an uncommitted diff
- **Done** M06.TASK01–TASK03
- **Passed** M06.VAL01

Added .github/workflows/versions.yml, which runs on Monday at 06:23 UTC and by hand, builds cmd/versions and runs it itself, so the exit code reaches scripts/versions-issue.sh, which keeps the one issue titled Versions behind the latest stable.

The job Fast CI Gate (PR) runs make versions-check after make ci-fast when the head branch starts with release-please--branches--main.

Dependabot gives gomod and github-actions a cooldown of seven days: its options reference says default-days is supported for both ecosystems, the semver keys only for gomod, and the cooldown never delays a security update.

The issue script ran against a gh of its own that records each call and answers the list of open issues: behind with no issue lists and creates one, behind with issue 42 open lists and edits 42, current with 42 open lists and closes 42 with a comment, current with no issue only lists, and exit 2 or an exit that is not a number changes nothing and fails; the body carries the report and the address of the run.

Copies of the script that close the issue on exit 2, open a second issue, or leave the issue open on a current run each fail one case.

The harness does not apply the filter of gh, so the exact title was checked with jq on sample data: of three titles it keeps the one that matches exactly. actionlint on the four workflows and shellcheck on the new script: exit 0.

make ci-fast exit 0.

### EV-009

**A rehearsal pull request fails on Mermaid written as 12.4.0 and is closed unmerged**

- **Recorded** 2026-12-14 on d1f8385
- **Passed** M06.VAL02, M06.CLOSE01

Pull request #21 from release-please--branches--main--rehearsal, the commit d1f8385 plus one that set the Mermaid address to 12.4.0 in the template, the managed copy and .faber.json.

In run 49412833418 Fast CI Gate (PR) passed make ci-fast and failed at Compare every pinned version with its source, whose report named Mermaid at internal/templates/assets/base/docs/assets/faber/mermaid.js:14, written 12.4.0, latest 12.4.1, behind, with 20 current, 3 floating and 1 behind.

No tag beyond v0.3.1 exists.

The pull request was closed without merging and its branch deleted on GitHub and locally.

NFR-08, read line by line in .github/workflows/versions.yml: triggers schedule and workflow_dispatch only, never a pull request; permissions contents: read and issues: write; checkout without persisted credentials; the exit code reaches the issue script through the environment and no expression is written into a script; the comparison sends the token to the API of GitHub alone (source.go attaches it only to addresses under the GitHub base).

make ci-fast exit 0 on d1f8385 locally and in that run.

The result comes from CI.

### EV-010

**ADR 0010 records the version policy and a test refuses pinned versions in the docs**

- **Recorded** 2026-12-14 on an uncommitted diff
- **Done** M07.TASK01–TASK03
- **Passed** M07.VAL01, M07.VAL02

ADR 0010 created with faber adr new and accepted with its catalog row: the policy of section 2, the alternatives, and the numbers of M05.TASK04. docs/project/documentation.md states the policy, the team's own Prism entries and plugins, --danger-accent, notices, the frontmatter that keeps dagre, ES2024 and the source shown when Mermaid cannot load; docs/internals/releasing.md the refusal, the hold, the rule to run the gate again and the weekly issue; docs/guides/upgrades.md what a team checks and what a reader sees after the move; docs/internals/architecture.md the tooling of internal/versions and ten rows of proof; CONTRIBUTING.md how to move a version and the two install targets; AGENTS.md the two packages, the ported anchor tests, the new test and make versions-check; the faber-docs skill, in both copies, the judgment on ELK and layout: dagre.

Two diagrams lost a rankSpacing only dagre reads.

TestDocsNameNoPinnedVersion in internal/versions, run by make docs-check: scripts/go-test-nonempty.sh passed it with this repository and 17 cases.

make docs-check exit 0.

With The portal draws this page with Mermaid 12.4.1. appended to docs/guides/verification.md, make docs-check exit 2 naming docs/guides/verification.md:55 and Mermaid; restored and compared.

Four changes to the check each break a case: decision records not exempt, a number counted without its name, the suffix of a major version kept, the first word of a longer name dropped.

make versions-check exit 0: 21 current, 0 held, 3 floating, 0 behind, 0 without an answer, 0 advisories.

make ci-full exit 0 (No vulnerabilities found), make test-portal exit 0, and scripts/test-mermaid.sh, test-adr.sh and test-comparison.sh against port 3142 exit 0.

The four changed pages were read in a browser at 1440 px with no page error.

### EV-011

**AC-08 evidence was stale: an update from 0.3.1 now applies eight changes, not seven**

- **Recorded** 2026-12-14 on f0254f2
- **Reopened** M05.VAL03 ([REV-006](review.md#rev-006)): REV-006: the evidence of AC-08 predates the sentence of the faber-docs skill that M07 changed, so an update from 0.3.1 now applies eight changes and not seven.
- **Also reopened** M05.CLOSE01

### EV-012

**Review fixes look up every pin's advisories and GoReleaser moves to v2.20.6**

- **Recorded** 2026-12-14 on an uncommitted diff
- **Repairs** [EV-011](#ev-011)
- **Passed** M05.VAL03, M05.CLOSE01 ([REV-001](review.md#rev-001), [REV-002](review.md#rev-002), [REV-003](review.md#rev-003), [REV-004](review.md#rev-004), [REV-005](review.md#rev-005), [REV-006](review.md#rev-006), [REV-007](review.md#rev-007), [REV-008](review.md#rev-008))

Review fixes (REV-001 to REV-008), on the diff over f0254f2.

AC-08 again after the sentence of the faber-docs skill changed (REV-006): a clone of the published 0.3.1 lab updated by the branch built as 0.4.0 reports Applied 8 changes; git status lists .faber.json, six files of docs/assets/faber/ and .agents/skills/faber-docs/SKILL.md, a file Faber manages, and no file of the team; the eight portal files and the skill are byte for byte the shipped ones; faber check 6 passed; a second run Already verified.

Every pin is now looked up where its advisories are published (REV-001, REV-004): the comparison found GHSA-5gw7-cgm7-rvfg, which GoReleaser published on its repository alone and which affects v2.20.5, so v2.20.6 counted at once and the release workflow moved to it; the real comparison then exits 0 with 21 current, 0 held, 3 floating, 0 behind, 0 without an answer, 0 advisories. Mutations, each restored from its copy and compared with cmp: 13 on the database lookups, 14 on the repository advisories and the reading of their ranges, 5 on floating references, 2 on the decision records, 2 on the draft and prerelease filters; each failed a test.

make ci-full exit 0 (0 lint issues, coverage 92.4%, test-upgrade, no vulnerability); make test-portal exit 0; scripts/test-mermaid.sh, test-adr.sh and test-comparison.sh against port 3142 exit 0; make versions-check exit 0; make release-check exit 0 with GoReleaser 2.20.6; actionlint and shellcheck clean; the issue script passes six cases of a fake gh that refuses --search.

### EV-013

**A hold ended on any advisory and one reviewed under a shorter module name was dropped**

- **Recorded** 2026-12-14 on 4a1663d
- **Reopened** M02.VAL03, M02.VAL04 ([REV-009](review.md#rev-009), [REV-010](review.md#rev-010)): Re-evaluation: a hold outside the portal ended with any advisory once every pin was looked up (REV-009, AC-06), and an advisory GitHub reviewed under the module without its major version was dropped (REV-010, AC-21).
- **Also reopened** M02.CLOSE01

### EV-014

**Holds and reviewed advisories are fixed, and six planted mutations are caught**

- **Recorded** 2026-12-14 on an uncommitted diff
- **Repairs** [EV-013](#ev-013)
- **Passed** M02.VAL03, M02.VAL04, M02.CLOSE01 ([REV-009](review.md#rev-009), [REV-010](review.md#rev-010), [REV-011](review.md#rev-011), [REV-012](review.md#rev-012))

Fixes of the re-evaluation (REV-009 to REV-012), on the diff over 4a1663d. scripts/go-test-nonempty.sh is not needed to show a match: go test -v lists TestAHoldKeepsAnEntryBehindUntilItsDate/an_advisory_on_a_held_tool, TestAnAdvisoryFailsAtOnce/an_advisory_GitHub_reviewed_under_the_module_without_its_major_version and .../under_another_name_for_older_versions, TestReviewOfAnAdvisory, the lower edge of a range in TestARangeOfVersionsAsARepositoryWritesIt and TestGitHubSource/a_rate_limit_used_up_without_a_token, all passing.

Six mutations, each restored from its copy and compared with cmp, each fail one of them: the hold ended by any advisory, a reviewed advisory always dropped, a reviewed advisory kept whatever its range, the ecosystem filter of a review, the message of a spent anonymous limit, and >= read as >.

Real sources in a scratch copy: Cosign at v3.0.4 names seven advisories, GHSA-wfqv-66vq-46rm among them; Cosign at v3.1.5 under a hold until 2027-06-30 reads held, names four advisories and exits 0.

make ci-full exit 0 (0 lint issues, coverage 92.4%, no vulnerability); make test-portal exit 0; scripts/test-mermaid.sh, test-adr.sh and test-comparison.sh against port 3142 exit 0; make versions-check exit 0, 21 current, 0 held, 3 floating, 0 behind, 0 without an answer, 0 advisories.

### EV-015

**The notes for 0.4.0 in pull request #22 say what readers and teams will see differently**

- **Recorded** 2026-12-14 on de7ef5d, pr
- **Done** M07.TASK04: Pull request #22 carries the items of FR-18 under For the notes of 0.4.0: the three versions, what a reader sees differently, the browsers that draw a diagram (ES2024, Safari 17.4 or later), and for a team its diagrams with the frontmatter that keeps dagre, its links to headings, raw HTML notices, its own Prism entries and its own plugins.

### EV-016

**The public site serves the shipped portal files and passes the browser checks**

- **Recorded** 2026-12-14 on v0.4.0, publication
- **Passed** M07.VAL03

The public site, deployed from main at 6b19356 (Last-Modified 2026-12-15 00:31:27 GMT): the eight files of docs/assets/faber/ are byte for byte the shipped ones; scripts/test-mermaid.sh, test-adr.sh and test-comparison.sh against https://opus-domini.github.io/faber exit 0; the page of ADR 0010 loads docsify@5.1.0, prismjs@1.30.0 and mermaid@12.4.1 with no console error; the upgrades guide shows one skip control, Skip to content, a search field, and a copy button on every code block but its diagram.

### EV-017

**Pull request #22 is merged and release v0.4.0 is published with verified checksums**

- **Recorded** 2026-12-14 on v0.4.0, publication
- **Passed** M07.CLOSE01: Every item of M07 is verified: make ci-full and the four browser checks on 69872f5, the review APPROVED on 69872f5 with no open finding, pull request #22 merged by rebase as ba0e274, and release v0.4.0 published from 6b19356 with its signed checksums verified by cosign verify-blob and every archive matching them.

### EV-018

**All twenty-one acceptance criteria are verified and nothing is outstanding**

- **Recorded** 2026-12-14 on v0.4.0, publication
- **Observed** FINAL

Final validation: All twenty-one criteria are verified.

The review reran AC-01 to AC-14, AC-17, AC-18, AC-20 and AC-21 and approved 69872f5 with no open finding; pull request #22 merged it by rebase as ba0e274, whose tree differs from 69872f5 only by review.md and the record of TASK04 in plan.md.

AC-15: the weekly workflow ran twice on a branch with Mermaid written as 12.4.0 (runs 49428659246 and 49428881344): the first opened issue #24 with the report, the second edited the same issue and opened no other; run 49429052090 on main found every entry current and closed #24 with a comment that names the run.

Both jobs passed in each run, the comparison with contents: read alone.

AC-16: on the release pull request #23, Fast CI Gate (PR) on ed43070 (run 49429354056) ran Compare every pinned version with its source, which passed with 21 current, 0 held, 3 floating, 0 behind, 0 without an answer and 0 advisories, before the squash merge as 6b19356. FR-18: the notes of v0.4.0, written by hand into CHANGELOG.md and the body of #23 and published as the release notes, name Docsify 5.1.0, Prism 1.30.0 and Mermaid 12.4.1, what a reader sees differently, the browsers that draw a diagram (ES2024, Safari 17.4 or later), and for a team its diagrams with the frontmatter that keeps dagre, its links to headings, raw HTML notices, its own Prism entries and its own plugins.

AC-19 is the evidence of M07.VAL03.

Documentation: make docs-check passed inside make ci-full on 69872f5, and the ADR, the releasing and upgrades guides, CONTRIBUTING.md and the architecture page describe what shipped.

Nothing is outstanding for this phase.

The next comparison runs on the weekly schedule; golangci-lint v2.16.0 and goldmark v2.1.17 count from 2026-12-16, govulncheck v1.11.0 from 2026-12-17 and the release-please action v5.0.3 from 2026-12-21.

### EV-019

**Old marks of the final items transcribed from the original plan**

- **Recorded** 2026-12-17 on 75cf984
- **Archived** FINAL01–FINAL05: Transcribed the checked FINAL items from the original plan. No new verification or per-item run is claimed.
