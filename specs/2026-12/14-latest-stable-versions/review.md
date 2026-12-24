<!-- faber:review v8 en -->
# Independent review — latest stable versions

- **Requirements** [requirements.md](requirements.md)

## 1. Verdict

**The last four findings are resolved**

- **Verdict** APPROVED · [EVAL-003](#eval-003)
- **Reviewed** 2026-12-14 on 69872f5
- **Limit** This approval covers local integration only. · [EVAL-003](#eval-003)
- **Deferred** AC-15: Neither the workflow nor `scripts/versions-issue.sh` changed since the second evaluation. The criterion completes after the merge, when the step at line 237 of the plan runs on GitHub. · [EVAL-003](#eval-003)
- **Deferred** AC-16: The first half stands from the first evaluation, and `.github/workflows/ci.yml` is unchanged. The second half completes on the release pull request of 0.4.0, the step at line 238 of the plan. · [EVAL-003](#eval-003)
- **Deferred** AC-19: This completes after the release, on the public site, as step M07.VAL03 of the plan. · [EVAL-003](#eval-003)

### Findings

- [x] [REV-001](#rev-001) [MAJOR]: A fixing release counts at once only for the three libraries of the portal · resolved in [EVAL-002](#eval-002)
- [x] [REV-002](#rev-002) [MINOR]: `make versions-check` exits 2 whether an entry is behind or a source gave no answer · resolved in [EVAL-002](#eval-002)
- [x] [REV-003](#rev-003) [MINOR]: A floating or inexact reference outside the portal passes the completeness checks · resolved in [EVAL-002](#eval-002)
- [x] [REV-004](#rev-004) [MINOR]: The advisory lookup leaves malware advisories out · resolved in [EVAL-002](#eval-002)
- [x] [REV-005](#rev-005) [MINOR]: The test of the GitHub source cannot tell whether drafts and prereleases are filtered · resolved in [EVAL-002](#eval-002)
- [x] [REV-006](#rev-006) [MINOR]: The evidence of AC-08 predates the last change to a managed file · resolved in [EVAL-002](#eval-002)
- [x] [REV-007](#rev-007) [SUGGESTION]: Least privilege and a consistent lookup for the weekly issue · resolved in [EVAL-002](#eval-002)
- [x] [REV-008](#rev-008) [SUGGESTION]: Small edges of the documentation check · resolved in [EVAL-002](#eval-002)
- [x] [REV-009](#rev-009) [MAJOR]: A hold on a pin outside the portal ends whenever an advisory affects its version · resolved in [EVAL-003](#eval-003)
- [x] [REV-010](#rev-010) [MINOR]: A reviewed advisory filed under the module path without its major version is lost · resolved in [EVAL-003](#eval-003)
- [x] [REV-011](#rev-011) [MINOR]: Without a token the comparison can no longer finish · resolved in [EVAL-003](#eval-003)
- [x] [REV-012](#rev-012) [SUGGESTION]: No case decides the lower bound of a range · resolved in [EVAL-003](#eval-003)

### Criteria

- **Deferred** AC-15, AC-16, AC-19 · [EVAL-003](#eval-003)
- **Passed** AC-01–AC-14, AC-17, AC-18, AC-20, AC-21 · [EVAL-003](#eval-003)

### History

| Evaluation | Reviewed | Verdict | Open |
| --- | --- | --- | ---: |
| [EVAL-003](#eval-003) The last four findings are resolved | 2026-12-14 on 69872f5 | APPROVED | — |
| [EVAL-002](#eval-002) The eight findings are resolved, but any advisory now ends a hold outside the portal | 2026-12-14 on 4a1663d | CHANGES_REQUESTED | 4 |
| [EVAL-001](#eval-001) The rule for a fixing release covers three libraries, and the documents state it for every pin | Unrecorded on f0254f2 | CHANGES_REQUESTED | 8 |

## 2. Evaluations

### EVAL-001

**The rule for a fixing release covers three libraries, and the documents state it for every pin**

- **Verdict** CHANGES_REQUESTED
- **Reviewed** Unrecorded on f0254f2
- **Limit** This verdict covers local verification.

<!-- faber:reviewed content sha256:569ef37528d7e1a92518ee230709b4e2b6bd6ab5baeb9c8308b974e3903520cc -->

One major finding is open, five minor ones and two suggestions. The portal, the inventory, the comparison and the two workflows do what the criteria ask, and every check I could run passed when I ran it myself: `make ci-fast`, `make ci-full`, `make versions-check` against the real sources, the four browser scripts and the move of a published 0.3.1 portal.

The major finding is a rule that the documentation states for every pin and the code applies to three. A release that fixes an advisory counts at once only for Docsify, Prism and Mermaid, because only an entry a browser loads is ever looked up (REV-001). ADR 0010, `CONTRIBUTING.md` and `docs/internals/architecture.md` state the rule without that limit, and AC-21 asks it of any pin. GoReleaser, Cosign, Syft, the actions and the Go modules never get the lookup.

The minor findings are exit codes that `make versions-check` does not give (REV-002), floating and inexact references that the completeness scan does not see (REV-003), malware advisories that the lookup leaves out (REV-004), a test whose cases cannot tell whether drafts and prereleases are filtered (REV-005) and AC-08 evidence that predates the last change to a managed file (REV-006).

I audited the committed diff, 63 files with 6703 lines added and 591 removed. The checkout was clean at `f0254f2` at the start and holds only this record at the end. No command I ran rewrites a tracked file: I read the Makefile targets and the scripts first. Every mutation ran in copies under `.work/tmp/review-lsv/`, one change at a time, each restored from a byte copy and compared with `cmp` before the next. Logs, servers and scratch repositories stayed under `.work/tmp/review-lsv/`.

AC-15 needs the workflow on `main`, the second half of AC-16 needs the release pull request of 0.4.0, and AC-19 needs the published site. The release notes of FR-18 are written on that pull request. None of them is approved here.

#### Findings

##### REV-001

**A fixing release counts at once only for the three libraries of the portal**

- **Severity** MAJOR

`internal/versions/compare.go:88` asks for advisories only when `l.Entry.Browser` is true, and `fixed`, the release that counts at once, comes from that lookup alone. Three entries set `Browser`: Docsify, Prism and Mermaid. The test `only what a browser loads is looked up` (`internal/versions/compare_test.go:333`) holds the code to that.

The documentation states the rule for every pin. ADR 0010 (`docs/internals/adr/0010-latest-stable-versions.md:32`): "A younger release counts at once when a published advisory affects the written version and not the younger one." `CONTRIBUTING.md:65` and `docs/internals/architecture.md:129` say the same, the second with `TestAnAdvisoryFailsAtOnce` as its proof. FR-19 has no limit, and AC-21 says "a pin". The plan restricts the lookup to "the entries a browser loads" in one sentence of section 2, and the requirements got no planning note for it, as NFR-01 and AC-17 did.

Scenario: GoReleaser is pinned at v2.20.5. A v2.20.6 that fixes a GitHub advisory affecting v2.20.5 is published, and two days later the release pull request runs the gate. The row reads `current` with `v2.20.6 … counts from` five days later, and the release is built with the affected GoReleaser. The same holds for Cosign, Syft, golangci-lint, every action and every Go module. For the modules and for Go, `make vuln` reports only advisories that reach the code Faber calls.

Remedy, one of two. Extend the lookup: the advisory database of GitHub has the `go` and `actions` ecosystems, so each entry can name the package the database knows it by. Then add a test with a non-portal entry. Or narrow the rule: add a planning note to FR-19 and AC-21 that limits the immediate count to the libraries of the portal, and say so in ADR 0010, `CONTRIBUTING.md` and the row of `architecture.md`.

##### REV-002

**`make versions-check` exits 2 whether an entry is behind or a source gave no answer**

- **Severity** MINOR

`AGENTS.md:53` says `make versions-check` exits "0 when every entry is current, held or floating, 1 when one is behind, 2 when a source gave no answer". ADR 0010 (line 36) states the three codes for `make versions-check` too. The target is `$(GOCMD) run ./cmd/versions` (`Makefile:172`). `go run` turns any failure into 1 and `make` turns that into 2. In the copy the target exited 2 with Mermaid one release back and exited 2 with every source refused. Only the built command gives 1 and 2, which is why `versions.yml` builds it, as its comment says. FR-12 asks only for a non-zero exit and a report that says which, so the requirement holds and the text does not. An agent that follows `AGENTS.md` and branches on 1 or 2 gets the wrong answer. Remedy: say that the target exits non-zero and that the command `cmd/versions` gives the three codes, or make the target build the command and return its code.

##### REV-003

**A floating or inexact reference outside the portal passes the completeness checks**

- **Severity** MINOR

`Unlisted` sees only numbers of three parts (`internal/versions/check.go:16`), and `Inexact` (`check.go:137`) reads only the shipped templates. In the copy, each of these left `TestEveryWrittenVersionIsListed` and `TestEveryShippedAddressNamesAnExactVersion` green:

- `go install golang.org/x/tools/cmd/goimports@latest` in the `Makefile`;
- `npx --yes prettier --check docs` in `scripts/test-adr.sh`;
- `go install …golangci-lint@v2.16` in `ci.yml`.

FR-09 asks the inventory to list everything third-party that the repository lets float, and FR-11 to fail on a version it does not list. Each line above adds a third-party tool that no entry names and no comparison reads, which is the blind spot this spec was written to close. A `uses:` line without a hash is refused, and an address in the portal without an exact version is refused, so the gap lies in the `run:` lines, the `Makefile` and the scripts. Remedy: also report `@latest`, a reference with one or two parts after `@`, and `npx` or `pipx` without a version in the scanned files, each with a test; or narrow FR-09 and FR-11 to numbers of three parts with a note.

##### REV-004

**The advisory lookup leaves malware advisories out**

- **Severity** MINOR

`internal/versions/source.go:337` asks `/advisories?ecosystem=npm&affects=…` without a `type`, and GitHub then answers with reviewed advisories alone. I checked: the same query for npm returns only `"reviewed"`, while `type=malware` lists npm malware advisories. FR-17 asks the comparison to fail for a pin of the portal that "a published security advisory" affects, and the ADR gives a compromised account as the reason for the wait of seven days. That is the case a malware advisory records. Scenario: a pinned Mermaid release is later flagged as malware while npm still serves it, and the comparison reads it as current. Remedy: also ask with `type=malware`, and add a case to `TestAdvisorySource`.

##### REV-005

**The test of the GitHub source cannot tell whether drafts and prereleases are filtered**

- **Severity** MINOR

`TestGitHubSource/drafts, prereleases, nightlies and what is above the latest do not count` (`internal/versions/source_test.go:94`) puts its draft (`v3.5.1`) and its prerelease (`v3.6.0-abc123-nightly`) above the latest release, `v3.5.0`, so the bound `compare(version, latest) >= 0` drops them first. With `r.Draft` removed from `internal/versions/source.go:167`, and in a second run with `r.Prerelease` removed, every test of the package passed. Scenario: the latest is v2.0.0, three days old, a v1.9.9 flagged as a prerelease is ten days old and the pin is v1.9.8. With the filter gone the comparison counts v1.9.9 and reads the pin as behind. FR-13 excludes drafts and prereleases explicitly. Remedy: add a draft and a prerelease below the latest release and past the wait, so that each filter has a case that only it decides.

##### REV-006

**The evidence of AC-08 predates the last change to a managed file**

- **Severity** MINOR

The plan records AC-08 in M04.VAL03 ("changed .faber.json and six files of docs/assets/faber/ and nothing else") and M05.VAL03 ("Applied 7 changes … only"). Both ran before M07 added a sentence to the `faber-docs` skill. With this revision `faber update` from 0.3.1 applies 8 changes and also rewrites `.agents/skills/faber-docs/SKILL.md`. That file is managed by Faber, so no file of the team changes and FR-02 and NFR-06 hold in intent. But AC-08 says "changes files in `docs/assets/faber/` and `.faber.json` alone", and FR-02 says "portal files and `.faber.json` alone". Remedy: run the move from 0.3.1 again on the final revision and record it, and add a planning note to AC-08 and FR-02 that the update may also refresh other files Faber manages.

##### REV-007

**Least privilege and a consistent lookup for the weekly issue**

- **Severity** SUGGESTION

The step that builds and runs the comparison in `.github/workflows/versions.yml` gets `GH_TOKEN` (line 37) under the job's `issues: write`, though it only reads. Two jobs would keep that token read-only: one that compares with `contents: read` and passes the report and the code as outputs, and one that keeps the issue with `issues: write`. NFR-08 holds as written. Separately, `scripts/versions-issue.sh:24` finds the issue with `gh issue list --search`, which reads GitHub's search index. That index can lag behind an issue created a moment before. Listing the open issues without `--search` and keeping the `jq` filter on the exact title reads the same state that `gh issue create` wrote, so the two runs of AC-15 cannot open a second issue.

##### REV-008

**Small edges of the documentation check**

- **Severity** SUGGESTION

`TestDocsNameNoPinnedVersion` does not see a version glued to its name, as in `GOTOOLCHAIN=go1.27.5`. It also exempts `docs/internals/adr/README.md`, the catalog page, along with the decision records under the same directory. I appended `The portal runs Mermaid 12.4.1.` to that page and the test passed. Neither one is in the pages today. Exempting only the numbered records, and counting a name that runs straight into its number, would close both.

#### Criteria

- **Passed** AC-01: `make versions-check` with a token exited 0 on 2026-12-14: Docsify 5.1.0, Prism 1.30.0 and Mermaid 12.4.1 current; golangci-lint v2.15.0, govulncheck v1.10.0, GoReleaser v2.20.5 and `release-please-action` v5.0.2 current, each with a row that names the newer release and the day it counts (2026-12-16, 2026-12-17, 2026-12-17, 2026-12-21).
- **Passed** AC-02: In the copy with Mermaid at 12.4.0 the built command exited 1 and named `internal/templates/assets/base/docs/assets/faber/mermaid.js:14`, `12.4.0`, `12.4.1`, `behind`; `make versions-check` exited non-zero. `TestAnEntryOneReleaseBackReadsBehind` passed, and with a missing answer counted as current it failed.
- **Passed** AC-03: With every source refused through a proxy the command exited 2 and each of the 21 rows read `no answer` with `gave no answer` and the address. `TestASourceThatGivesNoAnswerIsNeverCurrent` passed its 24 cases and failed when a missing answer was counted as current.
- **Passed** AC-04: `TestRecordedAnswersNameTheLatestStableVersion` passed on the npm answers recorded on 2026-12-14 and checks that each recorded answer still holds 13.0.0-beta.6, 2.0.0-alpha.1, 5.0.0-rc.4 and the `next` tag 4.9.4.
- **Passed** AC-05: In the copy: a jsDelivr address of `chart.js@4.5.1` added to `portal.js` failed `TestEveryWrittenVersionIsListed` with `portal.js:11` and the address; `go install …golangci-lint@v2.16.0` in `ci.yml` failed it with `ci.yml:33` and the reference; golangci-lint changed in `mise.toml` alone failed `TestCopiesOfAVersionAgree` with `mise.toml:5: 2.16.0: golangci-lint is v2.15.0 in Makefile:33`; the Mermaid address cut to `mermaid@12` failed `TestEveryShippedAddressNamesAnExactVersion`, because no version of Mermaid comes after the address. The gaps outside this criterion are REV-003.
- **Passed** AC-06: `TestAHoldKeepsAnEntryBehindUntilItsDate` passed: held with its reason and date before the day and in its last second, behind on the day. A hold that lasts through its date failed the test.
- **Passed** AC-07: Real sources, Mermaid written as 11.12.0 with a hold until 2027-06-30: exit 1, the row `behind`, the nine advisories listed by ID and severity, and `the hold until 2027-06-30 does not cover an advisory`.
- **Passed** AC-08: A repository created by the published 0.3.1 binary, its page edited by the team to link a sheet that sets `--accent` and to list `prism-c` at 1.29.0 with its hash, then `faber update` of this revision built as 0.4.0: `Applied 8 changes`, which are `.faber.json`, six files of `docs/assets/faber/` and the Faber-managed `.agents/skills/faber-docs/SKILL.md`. The page, the sheet and the pages were untouched, `faber check` passed 6 of 6, and a second run said `Already verified. No changes required.` See REV-006 for the skill file.
- **Passed** AC-09: The repository of AC-08 served on `127.0.0.1:3153`: one request for Docsify, at 5.1.0; fourteen Prism components at 1.30.0 and `prism-c` alone at 1.29.0; Mermaid 12.4.1 alone; the C block with 10 tokens; the accent `#f59e0b`; one skip control, `Skip to content`; ELK reported with straight edges; no page error and no error or deprecation in the console. `make test-portal` exercised every action of FR-03 on its two sites at 1440 px and 390 px.
- **Passed** AC-10: `make test-portal` found one skip control labeled `Pular para o conteúdo` on both Portuguese sites, first under Tab and moving the focus to the title; `scripts/test-mermaid.sh` found `Skip to content` and `Hide navigation` on this English site; the probe of AC-09 found one control on an English site.
- **Passed** AC-11: `scripts/test-mermaid.sh` against port 3151 exited 0 over 17 pages: every diagram at 100 percent, no label outside its node, and no curve in a flowchart or state diagram that names no layout. `make test-portal` read `elk` from Mermaid's configuration, 0 curved edges of 2 without frontmatter and 2 of 2 with `layout: dagre`. With dagre as the default the walk failed. I read the reworked diagrams at 1440 px, and they keep the order of their source.
- **Passed** AC-12: `make test-portal` ran a whole reader pass with every request for Mermaid aborted: both diagrams stay as the text of their source, without a frame or an uncaught error, and the other actions work.
- **Passed** AC-13: `TestDocsReferencesHeadingIDs` and `TestDocsReferencesLinkTargets` passed, and `make test-portal` compiled the 31 heading cases and 15 link cases with the loaded Docsify. The em dash case is in the file and differs from 4.13.1. Joining hyphens in the Go port failed four cases, among them the em dash; one hyphen written for it in the file failed both the Go test and `make test-portal`.
- **Passed** AC-14: `make lint` with the pinned v2.15.0 reported 0 issues in `make ci-fast` and `make ci-full`, and v2.16.0 reported 0 issues as well. `git diff main...HEAD -- .golangci.yml` adds the strict rules of `cmd/versions` and `internal/versions` and moves goldmark to its v2 path. It adds no exclusion and disables no linter.
- **Deferred** AC-15: Needs `.github/workflows/versions.yml` on `main` to be dispatched. Completion: after the merge, dispatch it twice on a branch with one entry behind and once on `main`, and see one issue open, stay one and close. Locally the issue script did each step under a `gh` of my own.
- **Deferred** AC-16: First half done: pull request #21 from `release-please--branches--main--rehearsal`, closed without merging, ran `Fast CI Gate (PR)` in run 49412833418, which failed only at `Compare every pinned version with its source` with `Mermaid … 12.4.0  12.4.1  behind`. The tags end at `v0.3.1`, and neither the workflows nor the comparison changed after that commit. Completion: the release pull request of 0.4.0 runs the step and passes with every entry current.
- **Passed** AC-17: `make test-portal` exited 0; `scripts/test-mermaid.sh`, `scripts/test-adr.sh` and `scripts/test-comparison.sh` exited 0 against port 3151; `make test-upgrade` exited 0 inside `make ci-full`.
- **Passed** AC-18: `make docs-check` exited 0 in `make ci-fast`. In the copy, with `The portal draws this page with Mermaid 12.4.1.` appended to `docs/guides/verification.md`, `make docs-check` exited 2 and named `docs/guides/verification.md:54` and Mermaid. A jsDelivr address of Docsify 5.1.0 in a guide failed the same way.
- **Deferred** AC-19: Completion: after the release of 0.4.0, read the public site in a browser, compare its portal files with the shipped ones and run the three browser scripts against the public address.
- **Passed** AC-20: `TestAReleaseCountsSevenDaysAfterItsPublication` passed for the five kinds of source with a fixed clock: current three days after and one second before seven days, with the waiting release and its day named, and behind at seven days. A wait of six days failed it. The real run named the day each newer release starts to count.
- **Failed** AC-21 ([REV-001](#rev-001)): For the three libraries of the portal `TestAnAdvisoryFailsAtOnce` passed and failed when the fixing release was not counted at once. For any other pin the advisory is never looked up, so a fixing release of three days does not count (REV-001).

#### Checks

**Revision.** `f0254f2` on `feat/latest-stable-versions`, ten commits over `main` (`391f499`): the two spec commits and eight of implementation, read as `git diff main...HEAD`.

**What I ran.** `make ci-fast` exited 0: 0 lint issues, 92.2% coverage, the four documentation tests and `self-check` with 19 managed files. `make ci-full` exited 0: `make test-upgrade` passed and `govulncheck` found no vulnerability. `make test` exited 0 with `HTTP_PROXY`, `HTTPS_PROXY` and `ALL_PROXY` on a port that refuses and `GOPROXY=off`, so no test reaches a registry (NFR-01). `git diff --check main...HEAD` was clean. With a token, `make versions-check` exited 0 on 2026-12-14: 21 current, 0 held, 3 floating, 0 behind, 0 without an answer, 0 advisories, and five rows named the day a newer release starts to count. `make test-portal` exited 0. `scripts/test-mermaid.sh`, `scripts/test-adr.sh` and `scripts/test-comparison.sh` exited 0 against this repository's `docs/` served on `127.0.0.1:3151`; the first walked the 17 pages of `docs/` that hold a diagram.

**Requirements.** FR-01 to FR-17 and FR-19 are implemented, with two gaps: the second sentence of FR-19 holds for the three libraries of the portal alone (REV-001), and FR-09 and FR-11 are enforced for numbers of three parts and for the addresses of the portal, not for a floating or inexact reference elsewhere (REV-003). FR-18 belongs to the release pull request. NFR-01 to NFR-08 hold. The branch also carries the requirements of `2026-12/14-portal-diagram-palette`, a record of another spec that changes no code; this spec names it as out of scope.

**Architecture and boundaries.** `internal/versions` imports the standard library and `golang.org/x/mod` alone, and `cmd/versions` imports `internal/versions` alone; `.golangci.yml` gains exactly those two strict rules and the new path of goldmark. No product package imports either, and `.goreleaser.yaml` builds `./cmd/faber` only. The report follows the layout of the CLI without importing `internal/cli`. Each source takes its base address and the clock from its caller, which is what lets 24 ways of not answering be tested against local servers.

**Correctness of the comparison.** I read `compare.go`, `source.go`, `read.go`, `check.go` and `report.go` line by line and drove the built command against the real sources from the copy:
- Mermaid written as 12.4.0: the command exited 1 and the row read `mermaid.js:14  12.4.0  12.4.1  behind` (AC-02).
- Every source refused through a proxy: exit 2 and 21 rows `no answer` with the reason (AC-03).
- Mermaid written as 11.12.0 under a hold until 2027-06-30: exit 1, the nine advisories by ID and severity, and `the hold until 2027-06-30 does not cover an advisory` (AC-07).
- A version that the source does not list, a prerelease, a pseudo-version of a module, a retracted version, a newer major path of a module and a commit hash that is not the one of its tag each read as they should in the unit tests.
- The token goes only to addresses under the GitHub base, the `Link` header is followed only on that host, and Go drops the `Authorization` header on a redirect to another host.

**Test quality.** Besides the plan's own, I applied 27 single mutations to production code, to the case file, to tracked files of the tree and to the served site:
- Twenty failed a check. Among them: the advisory fix not counted at once, a missing answer read as current, a version the source does not list read as current, a hold that lasts through its date, a wait of six days, no next major path, retractions ignored, the commit of an action not compared, the rule that joins hyphens back in the Go port, one hyphen written for the em dash case, and a link label dropped from a slug. The same case file with one hyphen also failed `make test-portal` in the browser: `Docsify gives ["adr-0009--the-portal-has-two-owners"] and the file says ["adr-0009-the-portal-has-two-owners"]`.
- Seven passed every test. Removing the draft filter or the prerelease filter of the GitHub source is REV-005. `go install …@latest` in the `Makefile`, `npx --yes prettier` in a script and `go install …golangci-lint@v2.16` in `ci.yml` are REV-003. `GOTOOLCHAIN=go1.27.5` in a guide and a pinned version in the ADR catalog page are REV-008.
- The seven heading cases of `main` that the case file no longer names by name are all there under new names, input for input, so no case was dropped (NFR-04).

**The portal.** Docsify 5 runs under the portal's own theme. I captured four pages twice from this branch and once from the site of `main`, at 1440 px and 390 px, and counted differing pixels. The install and manifest pages, which have no diagram, differed by 0 pixels from `main` at both widths, with 0 between two captures. The home page differed by 0 pixels at 390 px. At 1440 px it differed by 124,601 pixels against 105 between two captures, from its diagram down: ELK draws that diagram wider and a few pixels taller. The upgrades page differs by its new section. The reworked diagrams of the sessions page and the CLI reference read in the order of their source, with no label outside its node. Served with Mermaid's default changed to dagre, `scripts/test-mermaid.sh` failed with `docs/README.md, diagram 1: 8 of 8 edges are curves, so ELK did not lay it out`.

**Security and supply chain.** `.github/workflows/versions.yml` runs on `schedule` and `workflow_dispatch` only, never on a pull request. It holds `contents: read` and `issues: write`, checks out without persisted credentials, pins both actions by commit and passes the exit code to the issue script through the environment, so no expression is written into a script. The new step of `ci.yml` runs code the job already ran in `make ci-fast`, with the read-only token of the workflow. The inputs `syft-version` and `cosign-release` exist in the actions at the pinned commits, and `download-syft` writes its own default as `v1.57.2`, the form the workflow uses. `scripts/versions-issue.sh` under a `gh` of my own creates the issue on exit 1, edits issue 42 when it is open, ignores an open issue with a longer title, closes 42 on exit 0, and on exit 2 or an empty code calls nothing and exits 1. Two suggestions remain (REV-007).

**Documentation and operability.** The ADR, the releasing guide, the upgrades guide, the documentation page, `CONTRIBUTING.md` and `AGENTS.md` describe what the code does, except for the advisory rule (REV-001) and the exit codes of the Makefile target (REV-002). No page of `docs/` outside the ADRs names a pinned version, and no page names an earlier one. golangci-lint v2.16.0, which starts to count on 2026-12-16, reports 0 issues on this tree, and `make lint` refuses that binary while the pin says v2.15.0. Feature pull requests land on `main` with their commits, so `feat(portal)!` reaches release-please and the release is 0.4.0, as the upgrades guide already says.

**Recommended next steps.**

1. Settle REV-001: extend the advisory lookup to the other entries, or record the narrower rule in the requirements and correct ADR 0010, `CONTRIBUTING.md` and `docs/internals/architecture.md`.
2. Fix REV-002 to REV-006 in the same round. Each is a line of documentation, a scan rule or a test case, and each has the scenario above as its regression check.
3. Ask for a re-evaluation of this record on the new revision, then open the pull request.
4. After the merge and the release, close AC-15, the second half of AC-16 and AC-19, and confirm the release notes of FR-18.

### EVAL-002

**The eight findings are resolved, but any advisory now ends a hold outside the portal**

- **Verdict** CHANGES_REQUESTED
- **Reviewed** 2026-12-14 on 4a1663d

<!-- faber:reviewed content sha256:189bbaac737f2fb487ed329443d30ea6caef975baf555c853afa1d1ab3c2dbf9 -->

#### Findings

- **Resolved** [REV-001](#rev-001): `lookup` and `affecting` in `compare.go` look up every entry. The copy proved it for tools (GoReleaser, Cosign), for Go and for the portal. The requirements, the plan, ADR 0010, `architecture.md` and `CONTRIBUTING.md` now state the same rule. The fix opened REV-009 and REV-010. [EV-012](execution.md#ev-012)
- **Resolved** [REV-002](#rev-002): `AGENTS.md:53` and ADR 0010 now say that `make versions-check` fails in both cases, and that the command built on its own exits 1 or 2. I observed exit 1 with entries behind and exit 2 without a token. [EV-012](execution.md#ev-012)
- **Resolved** [REV-003](#rev-003): Each reference listed under AC-05 passed the scan before and fails it now. Removing `latest`, `npx` or the exception for addresses in shipped files from `check.go` failed the new subtests. [EV-012](execution.md#ev-012)
- **Resolved** [REV-004](#rev-004): `Advisories` asks for `type=reviewed` and `type=malware` (`source.go:347`). Dropping malware failed four subtests, and `Reviewed` counts a report of malware as reviewed. [EV-012](execution.md#ev-012)
- **Resolved** [REV-005](#rev-005): Removing `r.Draft` or `r.Prerelease` from `source.go:175` now fails `TestGitHubSource`. [EV-012](execution.md#ev-012)
- **Resolved** [REV-006](#rev-006): The note under AC-08 and the plan's records of M05.VAL03 and M05.CLOSE01 now say eight changes, the skill among them, which is what I observed. [EV-012](execution.md#ev-012)
- **Resolved** [REV-007](#rev-007): In `versions.yml`, the job that builds and runs the comparison holds `contents: read` alone. Its report reaches an `issue` job holding `issues: write` through a random delimiter and an environment variable, never as script text. `versions-issue.sh` lists the open issues and selects the exact title, and my fake `gh` received no `--search`. [EV-012](execution.md#ev-012)
- **Resolved** [REV-008](#rev-008): `go1.27.5` run into its name and a version in the catalog of ADRs now fail. A version in a numbered record still passes, as the policy allows. [EV-012](execution.md#ev-012)

##### REV-009

**A hold on a pin outside the portal ends whenever an advisory affects its version**

- **Severity** MAJOR

`decide` passes `len(advisories) > 0` to `Hold.at` (`internal/versions/compare.go:259`), and `at` ends the hold when that is true (`compare.go:309-310`). Before the fixes, only the three libraries of the portal had advisories, so this was FR-17. Now every pin has them. The requirements and the docs do not agree on what follows:

- FR-16 says a held entry passes until its date.
- The note under FR-19 (`requirements.md:98`) says: "An advisory fails only a pin of the portal, as FR-17 says; for any other pin it is named and its fix counts at once."
- `docs/internals/releasing.md:159` says the comparison "still fails for a library of the portal that a published advisory affects".
- `docs/internals/architecture.md:132` says a hold "never covers an advisory", for every entry.

Only the case of the portal is tested (`compare_test.go:232`).

Scenario: in a copy, I held Cosign at v3.1.5 until 2027-06-30 with a reason. v3.1.6 counts, and four advisories affect v3.1.5. The command exited 1, the row read behind, and its note said "the hold until 2027-06-30 does not cover an advisory". Go is the likely case in practice. An older patch release of Go nearly always has advisories in its standard library, so a hold on Go ends once a newer patch release that fixes them counts.

- To keep FR-16 and the note, pass `l.Entry.Browser && len(advisories) > 0` to `at`. Add a subtest for a held tool whose version an advisory affects.
- To make every hold yield to an advisory, change FR-16, the note, AC-06 and `releasing.md:159`. Add the same subtest, expecting the opposite result.

- **Fix** decide which rule holds, and write it in one place.

##### REV-010

**A reviewed advisory filed under the module path without its major version is lost**

- **Severity** MINOR

`affecting` asks the database of GitHub for a tool by `withMajor(e.Module, version)` (`compare.go:216`), so Cosign v3 is asked for as `github.com/sigstore/cosign/v3`. Then `lookup` drops each advisory of the repository that GitHub reviewed (`compare.go:168-181`), because it assumes that the first query already answered for it. GitHub does not always file a reviewed advisory under the path with the suffix. GHSA-wfqv-66vq-46rm (low, fixed in 3.0.5) is reviewed as `github.com/sigstore/cosign <= 3.0.4`. The query for `/v3@3.0.4` returns only GHSA-w6c6-c85g-mmv6, and the same query without the suffix returns GHSA-wfqv-66vq-46rm.

Scenario: in a copy with Cosign at v3.0.4, the command named six advisories, and GHSA-wfqv-66vq-46rm was not among them. If v3.0.5 had been three days old, it would not have counted at once for that advisory (FR-19). The gate of FR-17 is not weakened, because the name of an npm package carries no major version.

- **Fix** drop an advisory of the repository only when its reviewed record names the package that was asked for. Otherwise, read the reviewed ranges for the path without the suffix. `Reviewed` already fetches the record that holds those names.

##### REV-011

**Without a token the comparison can no longer finish**

- **Severity** MINOR

With a token, the lookup sent 62 requests to the API of GitHub on `4a1663d`, against 24 on `f0254f2`. Without a token, GitHub allows 60 an hour. Run without one, the command exited 2:

- rows said that GitHub answered 403 because "the rate limit of the API is used up";
- the hint said "Run the comparison again" (`internal/versions/report.go:88`), which fails the same way for the rest of the hour.

`CONTRIBUTING.md:65` tells a contributor to run `make versions-check` and says nothing about a token. CI passes one, so only a local run is affected.

- **Fix** say in `CONTRIBUTING.md` that the comparison needs `GH_TOKEN`, for example from `gh auth token`. Make the hint name the token when GitHub refused for the rate limit.

##### REV-012

**No case decides the lower bound of a range**

- **Severity** SUGGESTION

Changing `>=` to `>` in `holds` (`internal/versions/source.go:565`) passed every test. No case of `TestARangeOfVersionsAsARepositoryWritesIt` puts the version on a `>=` bound, so after that change an advisory written `>= 3.0.0, < 3.0.6` would miss 3.0.0. Add `{">= 2.14.0, <= 2.20.5", "2.14.0", true, true}` next to `source_test.go:514`.

#### Criteria

- **Passed** AC-01: `make versions-check` with a token exited 0 on `4a1663d`: 21 current, 3 floating, nothing held or behind, 0 advisories. GoReleaser now reads v2.20.6 at `.github/workflows/release.yml:376`. As in the first evaluation, each release still waiting is named with the day it starts to count.
- **Passed** AC-02: In a copy with Prism at 1.29.0, the command exited 1, and its row named `portal.js:10`, 1.29.0 and 1.30.0. The rows of GoReleaser, Cosign and Go, moved back in the same copy, named their file, line and the version that counts.
- **Passed** AC-03: `TestASourceThatGivesNoAnswerIsNeverCurrent` passed within `make ci-full`. Without a token, the real command exited 2: five rows that GitHub refused read "no answer", and none of them read current, including the one whose advisories could not be read (`compare.go:108-112`).
- **Passed** AC-04: The rules for a stable release are unchanged, and the source tests passed within `make ci-full`. A case now decides the filters for drafts and prereleases (REV-005).
- **Passed** AC-05: `TestEveryWrittenVersionIsListed` failed when each of the following was added to a copy of the tree: `go install …@latest` and `go run …@latest` in the `Makefile`; `npx --yes prettier` in a script; `go install …golangci-lint@v2.16` and `npx --yes markdownlint-cli2@0.18` in `ci.yml`. The checks of the first evaluation pass as before.
- **Failed** AC-06 ([REV-009](#rev-009)): The case the test covers holds: a library of the portal, behind with a hold dated in the future, passes, and fails on that date. The same Given fails for a pin outside the portal. Cosign at v3.1.5, one release behind v3.1.6 and held until 2027-06-30, exited 1 with "the hold until 2027-06-30 does not cover an advisory", because four advisories affect v3.1.5 (REV-009).
- **Passed** AC-07: Unchanged for the portal: the subtest "an advisory on the held version" passed, and in the copy the Prism row failed on GHSA-x7hr-w5r2-h6wg.
- **Passed** AC-08: No file under `internal/templates/` or `.agents/` changed since `f0254f2`. My update of the published 0.3.1 lab in the first evaluation is therefore the current result: "Applied 8 changes", `.agents/skills/faber-docs/SKILL.md` among them, and no file of the team. The plan now records that same result, and the note under AC-08 says what "alone" covers (REV-006).
- **Passed** AC-09: The portal files are unchanged since `f0254f2`, and `make test-portal` exited 0 on `4a1663d`. The browser evidence of the first evaluation stands.
- **Passed** AC-10: Same evidence as AC-09: the files are unchanged and `make test-portal` exited 0.
- **Passed** AC-11: `scripts/test-mermaid.sh` exited 0 against `docs/` of `4a1663d` on port 3155. No diagram in `docs/` changed since `f0254f2`.
- **Passed** AC-12: `make test-portal` exited 0, and it checks a page without Mermaid.
- **Passed** AC-13: `TestDocsReferencesHeadingIDs` and `TestDocsReferencesLinkTargets` passed within `make ci-full`, and `make test-portal` compiled the cases in the browser.
- **Passed** AC-14: `.golangci.yml` is unchanged, and `make lint` reported 0 issues within `make ci-full`.
- **Deferred** AC-15: This completes after the merge, when the step at line 237 of the plan runs on GitHub. Locally: the workflow is now a `compare` job that can only read and an `issue` job, and `actionlint` passed; with a fake `gh`, the script edited issue 42 by its exact title, passing over an open issue with a longer title; it created an issue when only the longer title was open, closed 42 on 0, and did nothing on 0 with no issue open; it refused 2 and an empty code before any call.
- **Deferred** AC-16: The first half stands from the first evaluation: run 49412833418 of PR #21 failed on the comparison step, and `.github/workflows/ci.yml` has not changed since. The second half completes on the release pull request of 0.4.0, the step at line 238 of the plan.
- **Passed** AC-17: `make test-portal` exited 0, the three other browser scripts exited 0 against port 3155, and `make test-upgrade` passed within `make ci-full`.
- **Passed** AC-18: `make docs-check` passed within `make ci-full`. `TestDocsNameNoPinnedVersion` now fails on `GOTOOLCHAIN=go1.27.5` written into `docs/guides/troubleshooting.md`, and on "Mermaid 12.4.1" written into `docs/internals/adr/README.md`.
- **Deferred** AC-19: This completes after the release, on the public site, as step M07.VAL03 of the plan.
- **Passed** AC-20: The rules of the wait are unchanged, and their tests passed within `make ci-full`. The real comparison names each release still waiting and the day it starts to count.
- **Passed** AC-21: This now holds for every kind of pin: in the copy, GoReleaser at v2.20.5 exited 1, named GHSA-5gw7-cgm7-rvfg and said that v2.20.6, published four days earlier, counts at once; subtests of `TestAnAdvisoryFailsAtOnce` cover a tool, Go, a module and an action, each fixed by a release of three days; 18 of the 20 mutations to the lookup and its sources failed a test. REV-010 names one way of filing a reviewed advisory that the lookup still misses.

#### Checks

**Revision.** `4a1663d` on `feat/latest-stable-versions`: the seven review fixes over `f0254f2`, read as `git diff f0254f2..HEAD`.

One major finding is open, and it is new. Now that every pin has advisories, a hold on a pin outside the portal ends whenever an advisory affects its version (REV-009). FR-16, the note the fixes added under FR-19 and `docs/internals/releasing.md:159` say it must not, and AC-06 fails on that case. The eight findings of the first evaluation are resolved. The extended lookup also brought two minor findings and one suggestion: a reviewed advisory filed under the path of a module without its major version is lost (REV-010), the comparison can no longer finish without a token (REV-011), and no case decides the lower bound of a range (REV-012).

I read `git diff f0254f2..HEAD`, seven commits over 20 files, and the whole of `internal/versions` at `4a1663d`. Before I started, `git status --short` listed only this record, with the digest that `faber status` gave. On `4a1663d`:

- `make ci-full` exited 0, with 0 lint issues, coverage at 92.4%, and `make test-upgrade` and `govulncheck` clean;
- `make test-portal` exited 0;
- `scripts/test-mermaid.sh`, `scripts/test-adr.sh` and `scripts/test-comparison.sh` each exited 0 against `docs/` served on port 3155;
- `actionlint` passed on the three workflows.

No file under `internal/templates/` or `.agents/` changed since `f0254f2`, so the portal evidence of the first evaluation still describes what ships.

With a token, `make versions-check` exited 0: 21 current, 0 held, 3 floating, 0 behind, 0 without an answer, 0 advisories. In a copy with four pins moved back, the command built on its own exited 1, and all four rows read behind:

- GoReleaser at v2.20.5 named GHSA-5gw7-cgm7-rvfg and said that v2.20.6 counts at once;
- Cosign at v3.1.5 named four advisories, and Go 1.27.0 named 34 from the Go vulnerability database;
- Prism at 1.29.0 named GHSA-x7hr-w5r2-h6wg, the only advisory that failed its row on its own.

I applied 28 single mutations to the changed code of `internal/versions`, and 26 failed a test. The two survivors are REV-012 and the removal of a check that saves one request and changes no result. Of 8 mutations to tracked files, 7 failed `TestEveryWrittenVersionIsListed` or `TestDocsNameNoPinnedVersion`. The eighth was a control: a version written in ADR 0010, which a numbered record may name. Every mutation ran in copies under `.work/tmp/review-lsv2/`, each restored from a byte copy and compared with `cmp`. At the end, `diff -r` found the copy equal to `git archive HEAD`.

**Recommended next steps.** To close this evaluation, settle REV-009 in the code or in the requirements, with a test for a held pin outside the portal. REV-010 and REV-011 are small and can go in the same change.

### EVAL-003

**The last four findings are resolved**

- **Verdict** APPROVED
- **Reviewed** 2026-12-14 on 69872f5
- **Limit** This approval covers local integration only.

<!-- faber:reviewed content sha256:b906ed6e34f2f1c6a383142a537179718b79e2fcd0034bb5a9cf86de13634117 -->

#### Findings

- **Resolved** [REV-009](#rev-009): `decide` passes `l.Entry.Browser && len(advisories) > 0` to `Hold.at` (`compare.go:268`). The note under FR-16, ADR 0010, `architecture.md:132` and `releasing.md:159` now state the same rule. Cosign held at v3.1.5 exited 0 with its advisories named, and Mermaid held at 11.12.0 still failed. Mutation N01 fails "an advisory on a held tool". [EV-014](execution.md#ev-014)
- **Resolved** [REV-010](#rev-010): `Review` returns the packages and ranges of the ecosystem asked for. `lookup` drops a repository advisory only when the record names `packageOf` the entry. Under another name, it counts the reviewed ranges. Cosign at v3.0.4 now names GHSA-wfqv-66vq-46rm. Dropping the branch, or ignoring the reviewed range, fails the two new subtests of `TestAnAdvisoryFailsAtOnce`. [EV-014](execution.md#ev-014)
- **Resolved** [REV-011](#rev-011): Without a token, a spent limit now says that GitHub answers 60 requests an hour, fewer than a comparison makes, and to set `GH_TOKEN` (`source.go`, `refusal`). Step 1 of `CONTRIBUTING.md` runs the comparison with `GH_TOKEN="$(gh auth token)"`. The general hint of the report still says to run the comparison again, and the row above it now names the cause. I did not repeat the anonymous run, at the request of the lead. The subtest "a rate limit used up without a token" fails when the message is removed. [EV-014](execution.md#ev-014)
- **Resolved** [REV-012](#rev-012): `TestARangeOfVersionsAsARepositoryWritesIt` holds the case `>= 2.14.0, <= 2.20.5` at 2.14.0, and reading `>=` as `>` now fails it. [EV-014](execution.md#ev-014)

#### Criteria

- **Passed** AC-01: `make versions-check` with a token exited 0 on `69872f5`: 21 current, 3 floating, nothing held or behind, 0 advisories.
- **Passed** AC-02: In the copy with four pins moved back, each row named its file, its line, the written version and the one that counts, and the command exited 1.
- **Passed** AC-03: `TestASourceThatGivesNoAnswerIsNeverCurrent` passed within `make ci-full`. The only change to the source path is the split of `refusal` out of `once`, and its new subtest passed.
- **Passed** AC-04: The rules for a stable release are unchanged since the second evaluation, and the source tests passed within `make ci-full`.
- **Passed** AC-05: `check.go` is unchanged since the second evaluation, and `TestEveryWrittenVersionIsListed` passed within `make ci-full`.
- **Passed** AC-06: A pin outside the portal now keeps its hold until its date. Cosign at v3.1.5, held until 2027-06-30, exited 0 and read held. The subtest "an advisory on a held tool" fails when `decide` passes every advisory to `Hold.at`. The hold of a library still ends on its date.
- **Passed** AC-07: Mermaid at 11.12.0, held until 2027-06-30, still exited 1 and named nine advisories, with the note that the hold does not cover them.
- **Passed** AC-08: No file under `internal/templates/` or `.agents/` changed since `f0254f2`, so the result of the first evaluation stands.
- **Passed** AC-09: The portal files are unchanged, and `make test-portal` exited 0 on `69872f5`.
- **Passed** AC-10: Same evidence as AC-09.
- **Passed** AC-11: `scripts/test-mermaid.sh` exited 0 against `docs/` of `69872f5` on port 3156.
- **Passed** AC-12: `make test-portal` exited 0, and it checks a page without Mermaid.
- **Passed** AC-13: `TestDocsReferencesHeadingIDs` and `TestDocsReferencesLinkTargets` passed within `make ci-full`, and `make test-portal` compiled the cases in the browser.
- **Passed** AC-14: `.golangci.yml` is unchanged. `make lint` reported 0 issues within `make ci-full`, after `once` was split for `gocyclo` rather than excluded.
- **Deferred** AC-15: Neither the workflow nor `scripts/versions-issue.sh` changed since the second evaluation. The criterion completes after the merge, when the step at line 237 of the plan runs on GitHub.
- **Deferred** AC-16: The first half stands from the first evaluation, and `.github/workflows/ci.yml` is unchanged. The second half completes on the release pull request of 0.4.0, the step at line 238 of the plan.
- **Passed** AC-17: `make test-portal` exited 0, the three other browser scripts exited 0 against port 3156, and `make test-upgrade` passed within `make ci-full`.
- **Passed** AC-18: `make docs-check` passed within `make ci-full`, after the ADR, `architecture.md` and `CONTRIBUTING.md` changed.
- **Deferred** AC-19: This completes after the release, on the public site, as step M07.VAL03 of the plan.
- **Passed** AC-20: The rules of the wait are unchanged, and their tests passed within `make ci-full`.
- **Passed** AC-21: GoReleaser at v2.20.5 still names GHSA-5gw7-cgm7-rvfg and counts v2.20.6 at once. Cosign at v3.0.4 now also names GHSA-wfqv-66vq-46rm, the case of REV-010.

#### Checks

**Revision.** 69872f5 on feat/latest-stable-versions: the five fixes of the re-evaluation over 4a1663d, read as git diff 4a1663d..HEAD.

No finding is open. The four findings of the second evaluation are resolved, and the fixes brought no new defect. AC-06 passes again. Three criteria remain for later phases: AC-15 after the merge, the second half of AC-16 on the release pull request of 0.4.0, and AC-19 after the release.  It does not authorize a publication.

I read `git diff 4a1663d..HEAD`: five commits over 10 files. Before I started, `git status --short` listed only this record, with the digest that `faber status` gave. On `69872f5`:

- `make ci-full` exited 0, with 0 lint issues, coverage at 92.4%, and `make test-upgrade` and `govulncheck` clean;
- `make test-portal` exited 0;
- `scripts/test-mermaid.sh`, `scripts/test-adr.sh` and `scripts/test-comparison.sh` each exited 0 against `docs/` served on port 3156;
- `faber requirements check` and `faber plan check` exited 0;
- `scripts/go-test-nonempty.sh` passed for `TestAHoldKeepsAnEntryBehindUntilItsDate`, `TestAnAdvisoryFailsAtOnce`, `TestReviewOfAnAdvisory`, `TestARangeOfVersionsAsARepositoryWritesIt` and `TestGitHubSource`, and the new subtests were among those that passed.

With a token, `make versions-check` exited 0: 21 current, 0 held, 3 floating, 0 behind, 0 without an answer, 0 advisories.

I ran the command, built on its own and with a token, in three copies:

- With Cosign at v3.0.4, it exited 1 and named seven advisories, GHSA-wfqv-66vq-46rm among them.
- With Cosign at v3.1.5, held until 2027-06-30, it exited 0. The row read held and named four advisories.
- In a copy with Mermaid at 11.12.0 held until 2027-06-30, Prism at 1.29.0, GoReleaser at v2.20.5 and Go at 1.27.0, it exited 1:
  - Mermaid named nine advisories, and its note said "the hold until 2027-06-30 does not cover an advisory";
  - Prism named GHSA-x7hr-w5r2-h6wg;
  - GoReleaser named GHSA-5gw7-cgm7-rvfg and said that v2.20.6 counts at once;
  - Go named 34 advisories.

The advisories that the repositories of the three portal libraries published name only their own package, so the reading of other names cannot fail a pin of the portal today.

I applied 12 single mutations to the changed code, and 11 failed a test. They covered the hold, the three branches of the decision on a reviewed advisory, the ecosystem filter, the malware type, the reviewed ranges, the cache of a review, a missing record read as reviewed, the major version in the name asked for, the message for a spent anonymous limit and the `>=` bound. The one survivor retries any refusal from 400 up, instead of from 500 up. That costs one request and gives the same result, and the line predates this branch's review fixes (`f0254f2`). Each mutation ran in a copy under `.work/tmp/review-lsv3/`, was restored from a byte copy and compared with `cmp`.

No new finding.
