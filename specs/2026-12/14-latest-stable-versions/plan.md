<!-- faber:plan v1 -->
# Implementation plan — latest stable versions

> Draft · en · `specs/2026-12/14-latest-stable-versions/plan.md`
> Requirements: `specs/2026-12/14-latest-stable-versions/requirements.md`

## 1. Executive Summary and Target State

Every third-party version in this repository is written in one place, named in one inventory and compared with its source by one command. A pull request cannot add a version the inventory does not name. A workflow asks the sources every week, and a release pull request cannot merge while an entry is behind.

```mermaid
flowchart LR
  pr["Any pull request<br/>make ci-fast, no network"] --> listed{"Is every written<br/>version listed?"}
  weekly["Every Monday<br/>make versions-check"] --> behind{"Is an entry<br/>behind?"}
  release["Release pull request<br/>make versions-check"] --> behind
  behind -->|weekly| issue["One issue,<br/>opened or updated"]
  behind -->|release| refused["Required check fails,<br/>no merge and no tag"]
```

| What | Written once in | Other copies, proved equal | Compared with |
|---|---|---|---|
| Docsify, with its hash | `portal.js` | `docsifyPins` in `internal/contract`, the version the Go port was verified against | npm, tag `latest`, and the advisories of GitHub |
| Prism components, with their hashes | `portal.js` | none | the same |
| Mermaid | `mermaid.js` | none | the same |
| Go | `go.mod` | `mise.toml` | `go.dev/dl` and the Go proxy |
| Go modules | `go.mod` | none | the Go proxy |
| golangci-lint, govulncheck | `Makefile` | `mise.toml` | releases of GitHub, the Go proxy |
| GoReleaser, Syft, Cosign | `release.yml`, as inputs of their actions | none | releases of GitHub |
| GitHub Actions | each `uses:` line | the other lines that use the same action | releases of GitHub |
| Runner image, web fonts, browser driver | no version | none | nothing: listed as floating, with the reason |

The portal loads Docsify 5.1.0, Prism 1.30.0 and Mermaid 12.4.1, or whatever counts on the day the work is done. It keeps its own theme and scripts. A flowchart, a state diagram and a class diagram are laid out by ELK, the default of Mermaid 12.

The release is 0.4.0.

## 2. Architectural Decisions and Boundaries

**The inventory is a Go table in a new package, `internal/versions`.** An entry has a name, a source, the places where its version is written, whether a reader's browser loads it, an optional hold and, for a floating thing, the reason. A place is a file and the text that comes right before the version, such as `docsify@` in `portal.js` or `GOLANGCI_LINT_VERSION ?= ` in the `Makefile`. Two entries are groups that read their file whole: the modules of `go.mod`, through `golang.org/x/mod/modfile`, and the `uses:` lines of the workflows. A data file was rejected: it adds a second syntax, errors that appear only when it is read, and patterns that need escaping. A shell script was rejected because AC-04, AC-06, AC-20 and AC-21 are rules about versions and dates, and they need tests.

**A version stays where its tool reads it.** The inventory holds no version, only places, so FR-10 has nothing to keep in step. Three copies go away: `GOTOOLCHAIN` in the `Makefile` is derived from `go.mod`, and `ci.yml` installs golangci-lint and govulncheck through two new targets, `make install-golangci-lint` and `make install-govulncheck`, which read the variables of the `Makefile`. Four copies stay, and one test proves that they agree: the three lines of `mise.toml`, which the tool reads by itself, and `docsifyPins`, which exists to fail when the loader names a Docsify that the Go port was not verified against.

**`make lint` proves which linter ran.** Today `check-lint` only asks whether a `golangci-lint` exists, so an older one passes AC-14 by accident. It now fails when the installed version is not the one in the `Makefile`, and names both. `check-govulncheck` does the same.

**Completeness is a scan with a short list of exceptions.** A test reads the files that ship or build Faber: the shipped templates, `Makefile`, `mise.toml`, `go.mod`, `install.sh`, `.goreleaser.yaml`, `.github/` and `scripts/`. Every number of three parts in them is a place of the inventory or an exception with a reason. The exceptions are Faber's own versions in `scripts/test-upgrade.sh` and in the release configuration, and one address at Prism 1.29.0 in `scripts/test-portal.sh`, kept on purpose as the entry a team wrote for an earlier release (AC-08). On 2026-12-14 those files held 47 such numbers.

**Sources are plain HTTP behind one interface.** npm for the three libraries of the portal, the releases of GitHub for the tools and the actions, `go.dev/dl` and the Go proxy for Go, the Go proxy for the modules, and the advisory database of GitHub for the entries a browser loads. Each takes its base address and the clock from its caller, so every rule is tested against a local server and `go test` never leaves the machine. The comparison reads `GH_TOKEN` or `GITHUB_TOKEN` when one is set. A token the API rejects is reported with its status and never replaced by an anonymous request.

**Two checks were added while the sources were written, on 2026-12-14.** A Go module is also asked at the path of its next major version, because the proxy lists a major version under a path of its own, and a comparison of the old path alone calls an abandoned major version current. The first run against the real sources found one: `github.com/yuin/goldmark/v2`. And the commit hash of each action is compared with the commit its version names at GitHub, because the hash is what runs and the comment beside it is what the inventory reads.

**goldmark moved to its second major version in M03, on 2026-12-14.** The comparison of that day read `github.com/yuin/goldmark` v1.8.7 behind `github.com/yuin/goldmark/v2` v2.1.16, and `internal/markdown` is its only importer. The reader was ported and compared with the old one in a scratch module that imports both versions. Every Markdown file and template of this repository and of the repositories beside it gave the same lines: 761 files, 75,946 lines returned. A fuzz of one version against the other then found inputs that they read differently, all outside what a record contains: an HTML block that starts with `<!` and a lowercase letter, or with a block tag and a tab; a list under an item that starts empty; text after a link definition that is no title; a tab after the marker of a quote or of a list; control bytes. In each class read by hand the second version follows CommonMark 0.31.2 and the first did not. One reading of the second version is wrong, in v2.1.16 and in v2.1.17: when the input ends without a newline in a block tag and one more character, as in `<p!`, that line is read as an HTML block. No rule of a record depends on it, because such a line is content of its section either way and it cannot be an item, a heading or a label of a record. The parser is built once and shared, because its `Parse` keeps no state between calls. The README of goldmark calls the second version early and names the case it warns about, an extension without support for it. Faber uses no extension. M03.VAL01 names the new import path in the diff of `.golangci.yml` for this reason.

**The version that counts.** For each entry the sources give the stable releases with their dates. The one that counts is the newest whose publication is at least seven days old and that is not newer than the release its source marks as latest. A younger release counts at once when a published advisory affects the written version and not the younger one. An entry is current when its written version is the one that counts or a newer stable one, behind when it is older, held when it is behind under a hold whose date has not come, and floating when the inventory says so. A hold names the version it keeps, so it ends when the version moves.

**Three exit codes.** The command exits 0 when every entry is current, held or floating. It exits 1 when an entry is behind, when a hold has expired, when an advisory affects a written version of the portal or when the hash of an action is not the commit of its version. It exits 2 when nothing is behind and a source gave no answer. The weekly workflow needs the difference: on 2 it fails and leaves the issue as it is, because missing data must neither open nor close it (NFR-02). `make` and `go run` turn every failure into one code of their own, so the script of the weekly workflow builds the command and runs it itself.

**The command is `cmd/versions`, reached through `make versions-check`.** It delegates to `internal/versions`, as `cmd/faber` delegates to `internal/cli`. GoReleaser builds `./cmd/faber` alone, so no release carries it. Its report follows the layout of the CLI, a title, aligned rows, the result and hints, without importing `internal/cli`. A row of a release that is still waiting says when it starts to count. `.golangci.yml` gains two strict rules: `internal/versions` may import the standard library and `golang.org/x/mod`, and `cmd/versions` may import `internal/versions`. No product package imports either.

**The weekly workflow owns one issue.** `.github/workflows/versions.yml` runs on a schedule and by hand, with `contents: read` and `issues: write`, and never on a pull request. It runs `make versions-check` and hands the report and the exit code to `scripts/versions-issue.sh`, which finds the open issue by its fixed title, `Versions behind the latest stable`. On 1 it creates the issue or replaces its body. On 0 it closes an open one with a comment. On 2 it changes nothing and fails. GitHub stops a scheduled workflow after sixty days without activity in the repository; the refusal below does not depend on it.

**A release is refused on its pull request.** The job `Fast CI Gate (PR)` gains one step that runs `make versions-check` when the head branch starts with `release-please--branches--main`. That job is already the required check of the `Main Restrictions` ruleset, so a release pull request with an entry behind cannot merge, and no tag or artifact exists yet. The `release-gate` job of `release.yml` was rejected as the place: it runs after the merge, and a commit that failed there would leave `main` with a version it cannot publish. One gap remains and the releasing guide closes it by procedure: a check that passed days ago can be stale, so the guide tells the maintainer to run the gate again when its last run is older than a day.

**Dependabot waits the same seven days.** Its two ecosystems gain a cooldown, so the pull requests it opens are ones the comparison already accepts.

**Docsify 5 runs under the portal's own theme.** A scratch copy of this repository's site with Docsify 5.1.0, Prism 1.30.0 and Mermaid 12.4.1 was read in a browser on 2026-12-14. Four pages had the same structure as today and no page error, and `make test-adr` and `make test-comparison` passed against it. That reading found three changes:

- The content starts 28 px lower and the sidebar spaces its labels and rows differently. Nine pages at 1440 px differed from today's by 289 to 646 thousand pixels, against 0 to 498 between two captures of today's site. The theme absorbs it.
- Docsify adds its own skip link, so the page had two. With `skipLink` set to the portal's label and the portal's own button removed, the page had one, with the label of the site, reached by the first Tab, and Enter moved the focus to the title of the page. The portal takes Docsify's link.
- Nine of the 207 headings of this repository get another anchor, all of them titles of decision records. An em dash between two words used to leave one hyphen and now leaves two: `adr-0009-the-portal-has-two-owners` becomes `adr-0009--the-portal-has-two-owners`. No link of this repository points at them.

**The port of M04 was wider than that reading, on 2026-12-14.** The reading looked at pages at rest. Used by a reader, the scratch copy was broken: on a phone the drawer never opened, on a desk the control of the navigation did nothing, every page opened 56 px down, the console had a deprecation warning, a missing route showed a page of Docsify's own, and a notice lost its look. Docsify 5 changed what the theme and the scripts hold on to, and the port follows each change:

- The state of the sidebar is the class `show` on the sidebar, where 4.13.1 put `close` on `body`. Docsify reads the width at which the sidebar becomes a drawer once, from the CSS property `--_mobile-breakpoint`. The theme sets the property and selects the new class.
- Docsify names the control of the navigation in English and resets its state on every page. `sidebar.js` writes the label and the hint of the site's language and the state, on the control and on the button around it.
- On a phone Docsify leaves the drawer open after a tap on a page that has sections. The portal closes it after a tap on any link of the drawer or beside it, as 0.3.1 did.
- `topMargin` is deprecated and logs a warning. One property of the theme is the scroll margin of every heading, and the scripts read the margin from the heading.
- `notFoundPage` is off unless a site asks for it. The portal asks, so the `_404.md` of a site is still the page of a missing route.
- Docsify now moves the focus to the heading or leaves it on the link of the sidebar, scrolls to a section that is already in the address and brings its own skip link. The portal's own code for the three is removed.
- A click on the entry of the open page folds its sections and says so on the entry. The portal keeps them listed, as before, and takes the statement off the entry.
- Docsify marks a section as soon as its heading is in the upper half of the window. The portal keeps its rule, the last heading that reached the line where a section lands, and applies it again after every mark Docsify sets.
- The label of every group of the sidebar is wrapped in a paragraph. The theme gives a list written tight and one written with blank lines between its groups the measures they had.

**What a page written in Markdown gets differently (FR-06).** One page with every construct a team can write was rendered by both versions and compared element by element. The notes of the release name the lines a reader or a writer sees:

- A notice written with `!>` or `?>` has the classes `callout important` and `callout tip`, where it had `tip` and `warn`. The theme gives both the look of 0.3.1. A paragraph of raw HTML that names an old class loses that look: five paragraphs of this repository's own pages moved to the new class.
- A quote that starts with `[!NOTE]`, `[!TIP]`, `[!IMPORTANT]`, `[!WARNING]` or `[!CAUTION]` becomes a callout of that kind and loses the mark, where 4.13.1 showed a quote with the mark as text. The theme colors each kind, with a new `--danger-accent` for a caution, and `copy-code.js` writes the kind above the text in the language of the site.
- A code block that names no language is given the language `markup`. The portal shows no label for it, as before.
- An anchor is made from the heading as written, and each space becomes one hyphen with no joining of a run. A sign that is taken out leaves the spaces around it, so an em dash, an ampersand or a slash between two spaces leaves two hyphens. An emoji is taken out. The search of the portal makes its anchors by the same rule. A saved link to a heading whose anchor changed opens its page at the top.
- A heading inside a quote is no longer listed among the sections of its page.
- An include with `:fragment` now cuts a Markdown file too, and a fragment that does not exist leaves a link where 4.13.1 included the whole file.
- A link with `:target=_self` no longer changes the links after it, which was a defect of 4.13.1.
- A reader also meets what Docsify 5 does by itself: the scroll to a section is smooth, the focus follows to the heading, the `\` key hides and shows the navigation outside a field, and the page behind the open drawer cannot be used until the drawer closes.

**The Go port is verified by the portal check, each time it runs.** The heading cases and the link cases move from the test into `internal/contract/testdata/docsify.json`: 31 heading cases and 15 cases of links and images. The file was planned as `docsify-headings.json` and carries the link cases too, so its name is the shorter one. `TestDocsReferencesHeadingIDs` and `TestDocsReferencesLinkTargets` read it, and `scripts/test-portal.sh` hands every case to the compiler and the router of the Docsify its page loaded and compares the result with the file. The comment that records a check done once by hand goes away. The em dash joins the table as a case that tells the two versions apart (AC-13): under 4.13.1 fourteen of the heading cases get another anchor and no link case differs. The port answers for a heading written in ASCII, Latin letters and the punctuation Docsify takes out. Docsify takes emoji out by Unicode tables the check does not carry, so `TestDocsReferences` reports a heading of `docs/` with any other character, and the heading is written without it.

**Mermaid 12 keeps its default layout.** The portal names no layout, so ELK lays out flowcharts, state diagrams and class diagrams, and a diagram keeps dagre with `layout: dagre` in its frontmatter. In the scratch copy every one of the 23 diagrams of this repository was drawn. The four sequence diagrams kept their size. Most of the eighteen flowcharts grew, by up to 28 percent in width, and one became shorter. Three diagrams became wider than their frame and were scaled down, the state diagram of the CLI reference to 80 percent, and `make test-mermaid` failed where a diagram and its example must fit in one viewport. The spacing the portal gives a flowchart is tuned for ELK first, and a diagram that still does not fit is reworked in its Markdown. No limit of `scripts/test-mermaid.sh` is loosened.

**The width came from Mermaid 12, not from ELK, on 2026-12-14.** The port of M05 measured every diagram before tuning anything:

- ELK takes no spacing from the portal. One flowchart drawn under eight configurations kept its size under ELK when `nodeSpacing`, `rankSpacing` or `curve` changed, and changed under dagre. The ELK code of Mermaid 12.4.1 sets its spacing from a constant. `padding` and the margins of a group title reach both layouts.
- What widened the diagrams is a default new in Mermaid 12: a node of a flowchart or of a state diagram is at least 120 px wide. With `minNodeWidth: 0` for both, a node is as wide as its text again and every diagram but one fits its frame at 1440 px. The portal sets that, and keeps its spacing for a diagram that asks for dagre. M05.TASK01 sets the width of a node where it said the spacing.
- Two diagrams are reworked in their Markdown. The state diagram of the CLI reference was 1072 px wide, drawn at 97 percent: its four long transition labels break in two lines, and it is 875 by 167 px. The second diagram of the sessions page was 496 px high, and its pair ended 90 px below a window of 1366 by 768. ELK gives an edge label a row of its own, so its four answers moved from the edges into the nodes, as "**No** · Obtain the missing decision", and it is 397 by 374 px.
- After both, each of the 19 diagrams ELK draws is shown at 100 percent at 1440 px and at 1366 px, no label leaves its node and each reads in the order of its source. At 1280 px seven are scaled to between 92 and 99 percent, where dagre scaled three to between 93 and 96. The labels of groups are still raised above the edges.
- `scripts/test-mermaid.sh` walks every page of `docs/` with a diagram in a window of 1366 by 768. It fails when a diagram is not drawn, is drawn below 100 percent, has a label outside its node, or names no layout and has a curved edge.
- A module that failed to load before Docsify rendered the first page was an uncaught error on every page. The portal handles the failure at once, and a page with a diagram still reports it and shows the source.

**ELK costs a download, and the plan records it.** On a page with one flowchart Mermaid 11.12.0 fetched 178 KB over the network, 666 KB unpacked. Mermaid 12.4.1 with ELK fetched 725 KB, 2448 KB unpacked, of which the ELK module is 1584 KB. The browser caches it per version, and a page with sequence diagrams alone does not fetch it. The plan measures the time to the first diagram before and after and writes both numbers into the decision record.

**What ELK costs, measured on 2026-12-14 (M05.TASK04).** The site of 0.3.1 and the branch, served on two local ports and read at 1440 px in a fresh browser, then again with its cache:

- On a page with one flowchart, 0.3.1 fetched 26 files of Mermaid, 186 KB over the network, and showed the diagram 498 to 513 ms after the page started, in three visits. The branch fetched 31 files, 734 KB over the network and 2448 KB unpacked, of which ELK is one file of 1584 KB, and showed it at 617 to 845 ms.
- On a second visit nothing came over the network, and the diagram showed at 116 to 138 ms on 0.3.1 and at 238 to 262 ms on the branch, the time ELK takes to run.
- A page with sequence diagrams alone fetches no ELK: 230 KB on the branch, 167 KB on 0.3.1, and the diagram showed at 444 to 491 ms on both.

**Two observations prove that ELK drew.** Mermaid reports `layout: elk` in its configuration, and an edge of an ELK flowchart is made of straight segments where dagre draws curves. The portal check draws one flowchart twice, with and without the frontmatter line, and reads both.

## 3. Impact on docs and ADRs

ADR 0010 records the policy: what Faber pins and what it lets float, what counts as the latest stable version, the seven days, the hold, where a release is refused and why there, and the choice of ELK with its measured cost.

`docs/project/documentation.md` states that Faber keeps the libraries on their latest stable versions, the browsers that draw a diagram, and the frontmatter line that keeps dagre. It names no version. `docs/internals/releasing.md` gains the refusal, the hold and the rule to run the gate again. `docs/guides/upgrades.md` gains what a team sees when the portal moves to Docsify 5 and Mermaid 12. `CONTRIBUTING.md` says how to move a version and names the two install targets. `docs/internals/architecture.md` gains the rows of proof for the new tests and says that `internal/versions` is tooling of the repository. `AGENTS.md` lists the two packages and `make versions-check`.

The `faber-docs` skill gains one sentence of judgment: a flowchart can be laid out differently on the portal and in the preview of GitHub, and `layout: dagre` keeps one diagram the same in both.

A new test, run by `make docs-check`, fails when a page of `docs/` cites the exact version of an entry of the inventory. Decision records are exempt.

The notes of 0.4.0 are written on its release pull request and carry the items of FR-18.

## 4. Execution Strategy and Ordering

The owner approved this design on 2026-12-14 and kept ELK as the default layout after seeing its measured cost. The same day the owner authorized one local commit per milestone, an independent review, the push, the rehearsal pull request of M06, the pull request of the change and its merge when `Fast CI Gate (PR)` passes, and then the release of 0.4.0. Work on `feat/latest-stable-versions`, one diff per milestone. Run focused tests with `scripts/go-test-nonempty.sh`, and `make ci-fast` at the close of each milestone.

The inventory comes first, then the comparison, then the tools. The comparison is run once against the real sources while the portal is still on its old versions, which is its control on live data. The portal moves next, Docsify before Mermaid, because the two changes are read by different checks. The weekly workflow and the refusal come after the portal, so that their rehearsal has exactly one entry behind. The decision record and the documentation come last, when every command they show exists.

A mutation that proves a check is made on a copy of the file or undone by restoring the file from a copy. No `git checkout --` and no `git stash`.

The browser checks need a local docs server on a port of its own and `agent-browser`, and stay outside `make ci-fast`. AC-08 names the published 0.3.1 binary, which is the one installed on the owner's machine until the next release. Three checks need GitHub: the rehearsal of the refusal before the merge, the weekly workflow after it, and the published site after the release. They stay open until then.

## 5. Implementation Milestones

### M01: Name every version the repository writes

Requirements: FR-09, FR-10, FR-11, NFR-03.

- [x] M01.TASK01: Add `internal/versions` with the entry, the reader of a place, the two group readers and the inventory of every pin and every floating thing. Add its rule to `.golangci.yml`.
- [x] M01.TASK02: Write each version once. Derive `GOTOOLCHAIN` from `go.mod`, add `make install-golangci-lint` and `make install-govulncheck` and use them in `ci.yml`, make `check-lint` and `check-govulncheck` compare the installed version with the pinned one, and state `syft-version` and `cosign-release` in `release.yml` at the versions their actions install today.
- [x] M01.TASK03: Add the test that every written version is listed, the test that the copies of a version agree, and the test that every address of a CDN in a shipped file names an exact version, each over the real tree and over temporary trees. The address of the web fonts is the one listed exception.
- [x] M01.VAL01 (AC-05): Run the three tests by name. Then, each in turn on the real tree, add an address with a version to a portal file, change golangci-lint in `mise.toml` alone, and cut the Mermaid address down to its major version: `make ci-fast` fails and names the file and the address, then the two places that disagree, then the address without an exact version. Restore each file from its copy.
- [x] M01.CLOSE01: Run `make ci-fast` and read the inventory against the table of section 1.

### M02: Compare every entry with its source

Requirements: FR-12, FR-13, FR-16, FR-17, FR-19, NFR-01, NFR-02, NFR-05.

- [x] M02.TASK01: Add the five sources behind one interface, each with its base address and the clock given by its caller.
- [x] M02.TASK02: Add the rule of the version that counts, the hold, the advisories and the four states.
- [x] M02.TASK03: Add `cmd/versions`, its rule in `.golangci.yml`, the report with the three exit codes and `make versions-check`.
- [x] M02.VAL01 (AC-02, AC-03): Run the tests of the comparison against local servers. A pin one release back reads behind and exits 1. A source that refuses the connection, answers 500, answers an empty body or answers without a version reads as no answer and exits 2. Make the comparison treat a failed lookup as current and confirm that the tests fail.
- [x] M02.VAL02 (AC-04): Run the test that feeds the answers of npm recorded on 2026-12-14 for the three libraries. It names Mermaid 12.4.1, Prism 1.30.0 and Docsify 5.1.0. Replace the rule by the highest number listed and confirm that it names 13.0.0-beta.6.
- [x] M02.VAL03 (AC-06, AC-07): Run the tests of the hold: it passes before its date and fails from its date on, it ends when the written version moves, and it never covers a version that an advisory affects.
- [x] M02.VAL04 (AC-20, AC-21): Run the tests of the wait with a fixed clock: a release of three days does not count and the row names the day it will, a release of exactly seven days counts, and a release of three days that fixes an advisory of the written version counts at once. Make the rule read no publication date and confirm that the tests fail.
- [x] M02.VAL05 (AC-02): Run `make versions-check` once against the real sources, on a tree whose portal is still on its old versions. It exits 1, names Docsify, Prism and Mermaid as behind, and names the advisories that affect the written versions of Prism and Mermaid, nine of them for Mermaid 11.12.0.
- [x] M02.CLOSE01: Run `make ci-fast`, and run `make test` with the network pointed at an address that refuses, to show that no test reaches a source (NFR-01).

### M03: Move the tools

Requirements: FR-08, NFR-04.

- [x] M03.TASK01: Move golangci-lint, govulncheck, GoReleaser, Cosign, the release-please action and any module or action that the comparison of the day reports behind, each to the version that counts. Move the copies in `mise.toml`.
- [x] M03.TASK02: Fix in the code whatever the newer linter reports.
- [x] M03.VAL01 (AC-14): Run `make lint` with the pinned linter: 0 issues. `git diff main -- .golangci.yml` shows the rules of the two new packages, the new import path of goldmark and nothing else.
- [x] M03.VAL02 (AC-01): Run `make versions-check`: every row of a tool, a module and an action reads current or names the day its newer release starts to count.
- [x] M03.CLOSE01: Run `make ci-full` and `make release-check`.

### M04: Move the portal to Docsify 5

Requirements: FR-01, FR-02, FR-03, FR-04, FR-06, FR-07, NFR-06.

- [x] M04.TASK01: In `portal.js`, load Docsify from its new address with its new hash and the Prism components from the new version, give `skipLink` the label of the site and remove the portal's own button. Bring this repository's copy with `bin/faber update`.
- [x] M04.TASK02: In `theme.css`, restore the spacing of 0.3.1 under Docsify 5 and style Docsify's skip link as the button it replaces.
- [x] M04.TASK03: Build one page with every Markdown construct a team can write, render it with both versions of Docsify and record each difference (FR-06). Style in the theme the ones a reader sees and list them for the release notes. Start from the notes in `.work/refs/latest-stable-versions/`: callouts in the style of GitHub, headings of the sixth level, headings inside a quote, and anchors.
- [x] M04.TASK04: Move the heading cases to `internal/contract/testdata/docsify.json`, with the link cases beside them, bring the Go port to the rules of the new Docsify, add the em dash case and move `docsifyPins`. Make `scripts/test-portal.sh` build a page from the same file and compare each anchor and each link target with what the browser gives.
- [x] M04.TASK05: Make `scripts/test-portal.sh` read the skip link on both of its sites, keep its team entry at Prism 1.29.0 and fail on a request for Docsify 4.
- [x] M04.VAL01 (AC-09, AC-10): Run `make test-portal`. Each action of FR-03 works on both sites, the team's language is highlighted, the accent is the team's, the console is clean and one element skips to the content with the label of the site's language. Put the portal's own button back, then give `skipLink` a fixed English label, and confirm that the check fails each time.
- [x] M04.VAL02 (AC-13): Run `TestDocsReferencesHeadingIDs` and `make test-portal`. Every case has the anchor the browser gives it. Put the rule that joins hyphens back into the Go port and confirm that the test fails on the em dash case. Write one hyphen for that case in the file and confirm that `make test-portal` fails on it: the browser checks the file, and the test checks the port against the file.
- [x] M04.VAL03 (AC-08): With the published 0.3.1 binary, create a repository with a recorded portal, an untouched starter page, a sheet that sets `--accent` and one entry of `portal.languages` at Prism 1.29.0. Run `faber update` of the built binary: `git status` lists files in `docs/assets/faber/` and `.faber.json` alone, `faber check` passes and a second run reports nothing to update.
- [x] M04.VAL04 (AC-17): Run `make test-adr` and `make test-comparison`. Compare nine pages without a diagram with the site of 0.3.1 at 1440 px: each differs by no more than two captures of one revision differ that day, or the remaining difference is named with its reason.
- [x] M04.CLOSE01: Run `make ci-fast` and read the page of TASK03 in both languages.

### M05: Move the portal to Mermaid 12

Requirements: FR-01, FR-02, FR-05.

- [x] M05.TASK01: In `mermaid.js`, load Mermaid from its new address, name no layout, give a node of a flowchart and of a state diagram the width of its text, since ELK takes no spacing from the portal (section 2), and take the version out of the comment. Bring this repository's copy with `bin/faber update`.
- [x] M05.TASK02: Read each of the 23 diagrams of `docs/` under ELK and rework in its Markdown the ones that lost their fit or their reading order. The measurement of section 2 names where to look first: the CLI reference, the skills reference, the lifecycle, the sessions and the specs pages.
- [x] M05.TASK03: Make `scripts/test-portal.sh` draw one flowchart with and without `layout: dagre`, and open a page with a diagram while the request for Mermaid is refused.
- [x] M05.TASK04: Measure what Mermaid downloads and the time to the first diagram on the site of 0.3.1 and on the branch, on a first visit and on a second one.
- [x] M05.VAL01 (AC-11): Run `make test-mermaid` and `make test-portal`, and measure every page with a diagram at 1440 px. A flowchart that names no layout is reported as ELK and its edges are straight segments, the one with the frontmatter line has curves, no label leaves its node, every diagram is drawn at 100 percent inside its frame and reads in the order of its source. Name dagre as the default in the script and confirm that the portal check fails.
- [x] M05.VAL02 (AC-12): Run `make test-portal` with the request for Mermaid refused: the page shows the source of the diagram as text and the rest of the page works.
- [x] M05.VAL03 (AC-08): Repeat the update from the published 0.3.1 with the binary of this milestone.
- [x] M05.VAL04 (AC-17): Run `make test-portal`, `make test-mermaid`, `make test-adr`, `make test-comparison` and `make test-upgrade`: each exits 0.
- [x] M05.CLOSE01: Run `make ci-fast` and `make versions-check`, which must exit 0 with every row current, held or floating.

### M06: Ask every week and refuse a release

Requirements: FR-14, FR-15, NFR-08.

- [ ] M06.TASK01: Add `.github/workflows/versions.yml` and `scripts/versions-issue.sh`.
- [ ] M06.TASK02: Add the step for a release pull request to the job `Fast CI Gate (PR)`.
- [ ] M06.TASK03: Read the documentation of Dependabot for the cooldown and give both ecosystems seven days.
- [ ] M06.VAL01 (AC-15): Run `scripts/versions-issue.sh` with a `gh` of its own on the path that records each call. Exit 1 with no issue creates one. Exit 1 with an open issue replaces its body and creates none. Exit 0 with an open issue closes it. Exit 2 changes nothing and fails. Make the script close the issue on exit 2 and confirm that the case fails.
- [ ] M06.VAL02 (AC-16): With the owner's authorization to push, open a pull request from a branch named `release-please--branches--main--rehearsal` that sets the Mermaid pin one release back. `Fast CI Gate (PR)` fails and names Mermaid, the written version and the latest one, and no tag exists. Close the pull request without merging and delete the branch.
- [ ] M06.CLOSE01: Run `make ci-fast` and read the permissions and the triggers of the new workflow line by line (NFR-08).

### M07: Record the decision and teach it

Requirements: FR-18, NFR-07.

- [ ] M07.TASK01: Create ADR 0010 with `faber adr new` and write the policy of section 3 into it, with the numbers of M05.TASK04.
- [ ] M07.TASK02: Change `docs/project/documentation.md`, `docs/internals/releasing.md`, `docs/guides/upgrades.md`, `docs/internals/architecture.md`, `CONTRIBUTING.md` and `AGENTS.md` as section 3 says, and add the sentence to the `faber-docs` skill.
- [ ] M07.TASK03: Add the test that no page of `docs/` cites the exact version of a pinned library, and run it from `make docs-check`.
- [ ] M07.TASK04: Write the items of FR-18 into the description of the pull request, for the notes of 0.4.0.
- [ ] M07.VAL01 (AC-18): Run `make docs-check`: exit 0. Write the exact version of Mermaid into a guide and confirm that it exits non-zero and names the page and the line.
- [ ] M07.VAL02 (AC-01): Run `make versions-check` on the final tree: exit 0.
- [ ] M07.VAL03 (AC-19): After the release, read the public site in a browser, compare its portal files with the shipped ones and run the three browser scripts against the public address.
- [ ] M07.CLOSE01: Run `make ci-full` and the four browser checks, and ask for an independent review of the whole diff.

## 6. Final Integrated Validation

- [ ] Verify all twenty-one criteria against the final revision.
- [ ] Recheck documentation and outstanding work for this phase.
- [ ] After the merge, push a branch with one entry behind, start the weekly workflow on it twice and then on `main`: one issue opens, stays one, and closes (AC-15).
- [ ] On the release pull request of 0.4.0, confirm that `Fast CI Gate (PR)` ran the comparison and passed with every entry current (AC-16).
- [ ] Confirm that the notes of 0.4.0 carry the items of FR-18.

## Evidence

- 2026-12-14 · Completed M01.TASK01, M01.TASK02, M01.TASK03, M01.VAL01, M01.CLOSE01 · local · working-diff · scripts/go-test-nonempty.sh for TestEveryWrittenVersionIsListed, TestCopiesOfAVersionAgree and TestEveryShippedAddressNamesAnExactVersion in ./internal/versions: 1 passed each, over this repository and over in-memory trees. Four mutations of the real tree, each restored from its copy and compared with cmp: a chart.js address added to portal.js, golangci-lint changed in mise.toml alone, the Mermaid address cut to mermaid@11, and a go install of golangci-lint@v2.16.0 added to ci.yml. make ci-fast exited 2 each time and named portal.js:10 with the address, mise.toml:5 against Makefile:33, mermaid.js:19 with no version after the address, and ci.yml:33 with the reference. After the last restore make ci-fast exited 0 with 0 lint issues. The inventory reads 21 pinned entries and 3 floating ones, the rows of section 1. FuzzNumbers ran 15s without a failure.

- 2026-12-14 · Completed M02.TASK01, M02.TASK02, M02.TASK03, M02.VAL01, M02.VAL02, M02.VAL03, M02.VAL04, M02.VAL05, M02.CLOSE01 · local · working-diff · scripts/go-test-nonempty.sh for TestAnEntryOneReleaseBackReadsBehind, TestASourceThatGivesNoAnswerIsNeverCurrent (4 sources by 6 ways of not answering), TestRecordedAnswersNameTheLatestStableVersion, TestAHoldKeepsAnEntryBehindUntilItsDate, TestAReleaseCountsSevenDaysAfterItsPublication and TestAnAdvisoryFailsAtOnce in ./internal/versions: 1 passed each, against local servers with a fixed clock. Six mutations, each restored from its copy: a failed lookup read as current, the highest number listed as the rule (the test named 13.0.0-beta.6), no publication date read, a hold that covers an advisory, a hold that never ends, the token sent to every source. The named tests failed each time. The five sources are reached through one type, Sources, with an address each. make versions-check against the real sources on the old portal: non-zero, the built command exited 1 and named Docsify, Prism and Mermaid behind with 1 and 9 advisories, and goldmark, GoReleaser and Cosign behind; a run without a token printed the same report with 24 requests to GitHub. make ci-fast exited 0 with 0 lint issues. make test with HTTP&#95;PROXY, HTTPS&#95;PROXY and ALL&#95;PROXY on a port that refuses and GOPROXY=off exited 0, and the built command under the same refusal exited 2 with 21 entries without an answer.

- 2026-12-14 · Completed M03.TASK01, M03.TASK02, M03.VAL01, M03.VAL02, M03.CLOSE01 · local · working-diff · GoReleaser moved to v2.20.5 and Cosign to v3.1.6, both releases that fix advisories of their own, and goldmark moved to github.com/yuin/goldmark/v2 v2.1.16. golangci-lint, govulncheck and the release-please action stay, because the release after each is younger than seven days. The ported reader and the old one, side by side in a scratch module under .work/tmp/, return the same lines for 761 Markdown files and templates (75,946 lines; 88 files and 4,320 lines in this repository), and section 2 names what a fuzz of one against the other found. scripts/go-test-nonempty.sh for TestLinesAtTheEdgesOfCommonMark and TestParseFromManyGoroutines (with -race) in ./internal/markdown: 1 passed each; FuzzParse for 45 s without a failure. Mutation, restored from its copy and compared with cmp: a comment counted as content fails TestSectionContent/comment and TestLinesAtTheEdgesOfCommonMark. A second mutation, a walk into every child instead of block children alone, failed no test and changed no line of the corpus, so the filter was removed as code without effect. TASK02: golangci-lint v2.16.0, built in a scratch directory, reports 0 issues on this tree, and the pinned check refuses that binary by its version. VAL01: make lint with v2.15.0 inside make ci-full, 0 issues; git diff main -- .golangci.yml adds the strict rules of cmd/versions and internal/versions and changes the allowed path of goldmark to its v2, with no exclusion and no linter disabled. VAL02: the built comparison exits 1 with 18 current, 0 held, 3 floating, 3 behind and 0 without an answer; the three behind are Docsify, Prism and Mermaid, which M04 and M05 move, and each of the five rows with a newer release names the day it counts (goldmark v2.1.17 and golangci-lint v2.16.0 on 2026-12-16, govulncheck v1.11.0 and GoReleaser v2.20.6 on 2026-12-17, release-please-action v5.0.3 on 2026-12-21). CLOSE01: make ci-full exit 0 (0 lint issues, tests with -race, the upgrade script, govulncheck with no vulnerability); make release-check exit 0 with GoReleaser v2.20.5 built from source, and exit 0 with the v2.20.6 of this machine. The release workflow itself runs only on a release, so the two tools are proven there by the release of 0.4.0.

- 2026-12-14 · Completed M04.TASK01, M04.TASK02, M04.TASK03, M04.TASK04, M04.TASK05, M04.VAL01, M04.VAL02, M04.VAL03, M04.VAL04, M04.CLOSE01 · local · working-diff · The portal loads Docsify 5.1.0 and the Prism components of 1.30.0, and section 2 names what the port changed and what a page gets differently. make test-portal exit 0: on the default site and on the customized one, at 1440 px and at 390 px, a reader skips to the content with one control in Portuguese, follows the sidebar and its sections, searches, reads highlighted code in a shipped language and in the team&#39;s, copies a block, pans, zooms and opens a diagram, zooms an image, filters the catalog, hides the navigation with its control and with the key, gets the site&#39;s own page for a missing route and opens and closes the drawer; the console has no error and no deprecation, one Docsify is requested and none of version 4, and Prism 1.29.0 only for the team&#39;s entry. The page hands the 31 heading cases and the 15 link cases of internal/contract/testdata/docsify.json to the compiler and the router of the loaded Docsify, and every one agrees; against the portal of 0.3.1 fourteen heading cases differ. In a copy of the tree 27 mutations of the portal and of the file each make the check fail, among them the portal&#39;s own skip button put back (&#34;2 controls skip to the content&#34;), a fixed English skipLink (&#34;skip label: Skip to content&#34;) and one hyphen written for the em dash case. A mutation that passed named a condition no tap reaches, and it was removed. scripts/go-test-nonempty.sh for TestDocsReferencesHeadingIDs, TestDocsReferencesLinkTargets, TestDocsReferencesDetectsBreakage and TestDocsReferences each report one matching pass, with 46 cases of the file passing; seven mutations of the Go port each fail go test ./internal/contract, the rule that joins hyphens on eight cases with the em dash one among them. VAL03: a repository created by the published 0.3.1 with a recorded portal, the starter page as created, a sheet that sets --accent and one portal.languages entry at Prism 1.29.0 with its hash; faber update of the tree built as 0.4.0 changed .faber.json and six files of docs/assets/faber/ and nothing else, faber check reported 6 passed, and a second run reported &#34;Already verified. No changes required.&#34;; served, its C block has 10 highlighted tokens, the accent is #f59e0b, one control skips with the Portuguese label, the console is clean and the requests are Docsify 5.1.0 once, Prism 1.30.0 fourteen times and 1.29.0 for prism-c alone. The request for Mermaid 11 that AC-09 forbids ends in M05. VAL04: scripts/test-adr.sh, scripts/test-comparison.sh and scripts/test-mermaid.sh exit 0 against the site of the working tree, the last one now reading the English labels of the two controls and failing when one changes; all 33 pages against the site of 0.3.1, at 1440 px and at 390 px: 20 pages with 0 differing pixels at each width, and the 13 with a diagram differ by 98 to 712 pixels at 1440 px and 441 to 2307 at 390 px, inside the same boxes and by the same amounts as two captures of the 0.3.1 site (100 to 691 and 424 to 2408). That comparison found five notices of this repository written as raw HTML with the class of Docsify 4, now on the new class. make test-upgrade exit 0. CLOSE01: make ci-fast exit 0, and the page of constructs was read at both widths in English and in Portuguese, with the five kinds of callout labeled in each language.

- 2026-12-14 · Completed M05.TASK01, M05.TASK02, M05.TASK03, M05.TASK04, M05.VAL01, M05.VAL02, M05.VAL03, M05.VAL04, M05.CLOSE01 · local · working-diff · The portal loads Mermaid 12.4.1 with no layout named, and a node of a flowchart or a state diagram is as wide as its text; section 2 names what the port found and what ELK costs. Two diagrams were reworked in their Markdown, the state diagram of the CLI reference and the second diagram of the sessions page. scripts/test-mermaid.sh now walks the 17 pages of docs/ with a diagram in a window of 1366 by 768: make test-mermaid DOCS&#95;PORT=3142 exit 0, the 19 diagrams ELK draws at 100 percent with no label outside its node and no curved edge, the four sequence diagrams at 100 percent. Each of seven changes to the served site fails it: the CLI labels on one line (drawn at 91%), dagre named as the default (8 of 8 edges are curves), labels grown after the layout (a label leaves its node), the same in every diagram (71%), a diagram Mermaid rejects (not drawn), and the width of a node left to Mermaid for flowcharts (90%) and for state diagrams (88%). make test-portal exit 0: the first diagram of the guide is drawn by ELK, reported as elk, with 0 of 2 edges curved, the one with layout: dagre in its frontmatter has 2 of 2, the site requests one Mermaid, not 11, and with every request for Mermaid refused a whole reader pass shows both diagrams as the text of their source, with no frame, no uncaught error and the console line failed to load Mermaid. Each of ten mutations fails it, among them dagre as the default, the frontmatter dropped, Mermaid 11 loaded, a second Mermaid requested, a failed load left hidden, uncaught or silent, a failed diagram without its source or with a frame, and a filter of the catalog that does not clear; the 27 mutations of M04 still fail it. The update from a clone of the published 0.3.1 lab with the branch built as 0.4.0: Applied 7 changes, git status .faber.json and six files of docs/assets/faber/ only, the seven portal files byte for byte the shipped ones, faber check 6 passed, a second run Already verified; served in a browser, Docsify 5.1.0 once, Mermaid 12.4.1 alone in 31 files, Prism 1.30.0 in 14 and 1.29.0 only for the team&#39;s prism-c, a diagram laid out by ELK with straight edges, C and Go highlighted, accent #f59e0b, one skip control in Portuguese, 0 errors and 0 warnings. scripts/test-adr.sh and scripts/test-comparison.sh against port 3142, and make test-upgrade: exit 0. make ci-fast exit 0. make versions-check exit 0: 21 current, 0 held, 3 floating, 0 behind, 0 without an answer, 0 advisories. The make targets of the three browser scripts point at port 3000, which another session holds, so the scripts ran against a server of the working tree on port 3142.

- 2026-12-14 · Reopened M05.VAL01, M05.CLOSE01 · local · working-diff · The walk of scripts/test-mermaid.sh measured the box around a label, so a label the theme scaled past its node passed, and the line above names one mutation as two. The walk now measures the label itself.

- 2026-12-14 · Completed M05.VAL01, M05.CLOSE01 · local · working-diff · scripts/test-mermaid.sh now measures the label itself, the span or text a node draws. make test-mermaid DOCS&#95;PORT=3142 exit 0 on the final tree: the 19 diagrams ELK draws at 100 percent with no label outside its node and no curved edge, and the four sequence diagrams at 100 percent. Each of eight changes to the served site fails it: the CLI labels on one line (drawn at 91%), dagre named as the default (8 of 8 edges are curves), labels set larger before the layout (71%), labels grown after it and labels scaled by the theme (a label leaves its node), a diagram Mermaid rejects (not drawn), and the width of a node left to Mermaid for flowcharts (90%) and for state diagrams (88%). make ci-fast exit 0.
