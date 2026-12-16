# How Faber works

Faber is one Go binary with the skills embedded in it. It reads and writes Markdown and JSON, so the repository it works on can contain any kind of software.

```mermaid
sequenceDiagram
  accTitle: What faber update does, in order
  accDescr: Update reads the shipped files, the recorded digests and the files on disk, and plans every file before writing any. A conflict stops the run with nothing written. A dry run prints the plan. Otherwise each file is replaced atomically, the manifest is written last and the six checks run.
  participant U as faber update
  participant E as Embedded files
  participant M as .faber.json
  participant W as Working tree
  U->>E: Read the shipped versions
  U->>M: Read the recorded digests
  U->>W: Read the content on disk
  Note over U,W: Plan every file before writing any
  alt A managed file was edited locally
    U--xW: Conflict · nothing is written
  else --dry-run
    U-->>W: Print the plan · nothing is written
  else Apply
    U->>W: Replace each file atomically
    U->>M: Write the manifest last
    U->>W: Run the six checks
  end
```

## Package map

| Location | Responsibility |
|---|---|
| `cmd/faber` and `internal/cli` | Entrypoint, command groups, exit status and JSON |
| `internal/templates` | Embedded skills, records guide, portal files and the starter files of a site |
| `internal/updater` and `internal/manifest` | Adoption, updates, the record of the portal, hash comparison and version ordering |
| `internal/workspace` and `internal/audit` | Workspace protection, cleanup and shared verification |
| `internal/markdown` | Top-level source lines, numbered sections and structural diagnostics |
| `internal/spec` | Dated identity, traceability and guarded edits |
| `internal/ui` | [The interface of `faber ui`](adr/0012-serve-specs-on-loopback.md): the embedded bundle, a server on loopback and a read-only JSON API over the inspected records |
| `internal/portal` | The team's starter files, navigation, decision catalogs, preview checks and local server |
| `internal/safefs` | Confined paths, symlink checks and atomic file replacement |

`cmd/versions` and `internal/versions` are tooling of this repository, outside the product. They hold the inventory of every third-party version Faber ships or builds with and compare it with the sources, through `make versions-check` ([ADR 0010](adr/0010-latest-stable-versions.md)). GoReleaser builds `./cmd/faber` alone, so no release carries them, and no package of the product imports them.

```mermaid
flowchart TB
  accTitle: Imports point down
  accDescr: Four layers of packages. The entrypoint and the command layer sit on top. Below them are the operations, then the formats they read and write, then the file system and the public contract. Outside its tests, a package imports only from layers below it, or along an arrow inside its own layer.
  subgraph ENTRY["Entry"]
    direction LR
    CMD("<b>cmd/faber</b><br/>main"):::entry --> CLI("<b>cli</b><br/>Commands, exit codes, JSON"):::entry
  end
  subgraph OPS["Operations"]
    direction LR
    UPD("<b>updater</b><br/>Adopt and update"):::action --> AUD("<b>audit</b><br/>The six checks"):::action --> WS("<b>workspace</b><br/>.work/ and Git policy"):::action
    UPD --> WS
    UI("<b>ui</b><br/>Interface on loopback"):::action --> SPEC("<b>spec</b><br/>Dated records"):::action
    SPEC ~~~ POR("<b>portal</b><br/>Site, ADRs, preview checks"):::action
  end
  subgraph FORMATS["Formats"]
    direction LR
    MAN("<b>manifest</b><br/>.faber.json"):::core --> LANG("<b>lang</b><br/>Language tags"):::core
    LANG ~~~ MD("<b>markdown</b><br/>Record structure"):::core ~~~ TPL("<b>templates</b><br/>Embedded files"):::core
  end
  subgraph BASE["Foundation"]
    direction LR
    SFS("<b>safefs</b><br/>Confined, atomic file I/O"):::data ~~~ PKG("<b>pkg/faber</b><br/>Version and errors"):::data
  end
  ENTRY --> OPS --> FORMATS --> BASE
  class ENTRY,OPS,FORMATS,BASE group
  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px
  classDef action fill:#302d60,stroke:#a6a1ff,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
  classDef data fill:#243448,stroke:#9baec7,color:#f8fafc,stroke-width:1.5px
  classDef group fill:none,stroke:#64748b,stroke-width:1px,stroke-dasharray:4 4
```
Outside its tests, a package imports only from layers below it, or along an arrow inside its own layer.

`depguard` holds one strict allow-list per package, so an import that is not listed fails `make lint`. A new dependency between packages is always a visible edit to `.golangci.yml`.

## The interface

`faber ui` serves the interface from a bundle the binary embeds. Every request reads the records again, through the same inspection as `faber status`, and nothing is written.

```mermaid
sequenceDiagram
  accTitle: What a page of faber ui reads
  accDescr: The browser asks for a page, then for the data of a spec. The guard refuses another host, another site and any write before anything reads the project. A page comes from the bundle embedded in the binary. The data of a spec comes from the records on disk, inspected again at every request, with their content rendered inert. Nothing is written.
  participant B as Browser
  participant G as Guard
  participant S as faber ui
  participant R as Records on disk
  B->>G: GET a page, or /api/…
  alt Another host, another site, or a write
    G--xB: 403 or 405 · nothing is read
  else A page
    G->>S: The embedded bundle
    S-->>B: HTML, script and sheet under the policy
  else The data of a spec
    G->>S: /api/specs/<YYYY-MM>/<DD-slug>
    S->>R: Inspect, as faber status does
    S-->>B: JSON, with record content inert
  end
```

The source of the interface is in `web/`: React, with TanStack Router and Query, and Tailwind, built by Vite+ with the Node the `Makefile` pins. `make build` writes the bundle to `internal/ui/dist/app/` before it compiles. Git never carries that directory, so `go install`, and a `go build` where `make build` never ran, give a binary that refuses `faber ui` and runs every other command. The bundle carries `licenses.txt`, the license notices of every package it holds and of the icons copied into `web/src/components/icons.tsx`, which the server answers at `/licenses.txt`. `TestAPIContract` writes the types the interface reads from the Go structs of the API, and fails when they drift. [ADR 0012](adr/0012-serve-specs-on-loopback.md) explains the choices, and [releases](releasing.md) how the bundle reaches an archive.

Preflight rejects known conflicts across the whole batch before the first write. Each managed file is replaced atomically, and the manifest is written last. The `.gitignore` rule is appended, never rewritten. If an I/O failure interrupts a batch, inspect the working diff and repeat the preview before retrying.

The [workflow decision](adr/0005-executable-engineering-workflow.md) explains why the Markdown records are authoritative. The CLI parses top-level Markdown blocks, reports source lines and ignores checklist examples in code blocks.

## Claims and their proofs

Every claim this documentation makes about the mechanics has a test that would fail if it stopped being true.

| Claim | Proof |
|---|---|
| Dated records preserve task references, checked work and prior reviews | `TestPlanTrace`, `TestRecordGuardedBatch` and `TestIndependentReview` (`internal/cli`) |
| Published examples become valid records and expose open client checks | `TestDocumentedWorkflow` (`internal/cli`) |
| The output shown in the README and the guides is what the commands print | `TestDocumentedWorkflow` (`internal/cli`) |
| Every report has one layout: title, aligned rows, result, hints | `TestReportLayout` and `TestAlignRows` (`internal/cli`) |
| Skills call supported commands | `TestShippedSkillOperations` (`internal/cli`) |
| No shipped skill sends an agent to the manifest or names one toolchain | `TestHarnessPortableText` (`internal/contract`) |
| A project is adopted once: a second `init` writes nothing | `TestInitRunsOnce` (`internal/cli`) |
| `faber config` shows and changes the languages from any directory, and `faber check` carries no settings | `TestConfig` and `TestNearestProjectSelection` (`internal/cli`) |
| A new clone is prepared without taking over files Faber did not write | `TestPrepareMakesACloneReady` and `TestCloneWithForeignTemporaries` (`internal/workspace`) |
| A harness older than the binary passes with a hint to update, even when the binary ships a skill it lacks | `TestCheckPointsOutdatedHarnessAtUpdate` and `TestCheckAcceptsAHarnessFromAnEarlierRelease` (`internal/audit`) |
| A harness on the binary's own release must be exactly what it ships | `TestCheckHoldsAReleaseToItsOwnManifest` (`internal/audit`) |
| The original bytes, digest and explicit evidence links survive a later edit | `TestPreviewFacts` (`internal/spec`) |
| The interface keeps record content inert, with no style the policy refuses | `TestRecordsStayInert` and `TestRenderedRecordsCarryNoStyle` (`internal/ui`) |
| A rendered record leaves out its comments, code wraps only at a space or after a slash, and a block of code carries its line | `TestRenderedRecordsLeaveOutComments`, `TestRenderedCodeBreaksOnlyAfterASlashOrAtASpace` and `TestRenderedBlocksCarryTheirLine` (`internal/ui`) |
| Cleaning removes only a `.work/tmp/` that Faber prepared and Git ignores | `TestCleanGuardsOnlyTheDeletion` (`internal/workspace`) |
| The interface answers loopback alone and reads without writing | `TestServerAnswersLoopbackHostsAlone` and `TestServingWritesNothing` (`internal/ui`) |
| The answers of the API and the types the interface reads are one contract | `TestAPIContract` (`internal/ui`) |
| `faber ui` refuses before it listens, and a binary without the interface runs every other command | `TestUIRefusesBeforeListening` and `TestUIRefusesWithoutInterface` (`internal/cli`) |
| A preview is refused while Git does not ignore `.work/` or its banner names no record | `TestEmbeddedPreview` (`internal/cli`) |
| Adoption does not require an application toolchain | `TestIndependentAdoption` (`internal/updater`) |
| Conflicting edits block the batch | `TestUpdateProtectsLocalModificationAndRespectsForce` (`internal/updater`) |
| A file that changes between the plan and the write is left as it is | `TestFileChangedAfterPlanning` (`internal/updater`) |
| An update removes a file the harness no longer ships, unless the team edited it | `TestUpdateRemovesWhatTheHarnessNoLongerShips` (`internal/updater`) |
| The manifest can name only files Faber installs, so no update replaces or removes a file of the project | `TestUpdateNeverRemovesAFileOfTheProject` (`internal/updater`) |
| An update names every file it removes, before and after | `TestUpdateNamesWhatItRemoves` (`internal/cli`) |
| A blocked plan leaves files intact | `TestOperationReports` (`internal/cli`) |
| Git policy protects prior work | `TestAdoptionGitPolicy` (`internal/workspace`) |
| This repository's managed files, its portal included, are the files it ships | `TestOwnManagedFilesAreTheShippedOnes` (`internal/contract`) |
| Concurrent writers cannot replace the same draft | `TestConcurrentCreation` (`internal/spec`) |
| A spec is created once | `TestSpecIsCreatedOnce` (`internal/spec`) |
| A record never starts a spec, so a mistyped slug is an error | `TestRecordsNeedAnExistingSpec` (`internal/cli`) |
| A spec without requirements gets them from one command, and every refusal names it | `TestRequirementsJoinASpecThatHasNone` (`internal/cli`) |
| A record, its skill and its command share one word | `TestOneWordPerRecord` (`internal/cli`) |
| Existing site content survives portal setup, and a `docs/index.html` that Faber did not write is never taken | `TestExistingSite` (`internal/cli`) |
| `docs init` records the portal files in the manifest, or writes nothing | `TestDocsInitRecordsThePortal` (`internal/cli`) |
| The team's files of a portal are written once and never replaced | `TestStarterFilesBelongToTheTeam` (`internal/portal`) |
| `faber docs serve` shows `docs/` alone, answers its own host on loopback alone and only reads | `TestDocsServeShowsOnlyDocumentation` and `TestDocsServeAnswersItsOwnHostAndOnlyReads` (`internal/portal`) |
| An update keeps a recorded portal current, in one batch with the skills | `TestUpdateKeepsARecordedPortalCurrent` and `TestPortalConflictStopsTheWholeUpdate` (`internal/updater`) |
| Under `docs/` an update writes portal files only, and nothing in a site the manifest does not record | `TestUpdateLeavesTheTeamsFilesAlone` (`internal/updater`) |
| A portal file behind a link is never written through | `TestUpdateRefusesASymlinkedPortalFile` (`internal/updater`) |
| `faber check` holds a recorded portal to its digests | `TestCheckHoldsThePortalToItsBaseline` (`internal/audit`) |
| Ejecting stops the record and moves no file | `TestEjectHandsThePortalBack` (`internal/cli`) |
| `docs init` records a portal only as the release the harness is on, and `docs eject` follows the version rule of an update, so a newer binary may still eject | `TestPortalCommandsFollowTheVersionRule` (`internal/updater`) |
| The portal commands check every destination before the first write | `TestPortalCommandsCheckEveryDestinationFirst` (`internal/updater`) |
| `docs init` checks the directories of the team's files before it records the portal | `TestDocsInitChecksEveryDestinationFirst` (`internal/cli`) |
| A recording that stops halfway records nothing, and the next run finishes it | `TestInterruptedPortalRecordsNothing` (`internal/updater`) |
| Whether a write could start is read from the closest directory that exists | `TestCheckWritableReadsTheClosestExistingParent` (`internal/safefs`) |
| Every third-party version that a file shipping or building Faber writes is in the inventory, and its copies agree | `TestEveryWrittenVersionIsListed` and `TestCopiesOfAVersionAgree` (`internal/versions`) |
| No such file fetches a package by a tag, a range or a short version, or runs one through a runner such as `npx` without an exact version | `TestEveryWrittenVersionIsListed` (`internal/versions`) |
| The portal loads each library from an address with an exact version | `TestEveryShippedAddressNamesAnExactVersion` (`internal/versions`) |
| Every release archive carries the license files of the Go standard library and of each Go module that a release build links on any of its platforms | `TestNoticesCoverWhatTheBinaryLinks` (`internal/versions`) |
| A release counts seven days after its publication, or at once when it fixes an advisory that affects the written version | `TestAReleaseCountsSevenDaysAfterItsPublication` and `TestAnAdvisoryFailsAtOnce` (`internal/versions`) |
| Every pin is looked up where its advisories are published: the database of GitHub, reviewed ones and malware, the advisories its repository published and GitHub has not reviewed, and the Go vulnerability database for Go | `TestAnAdvisoryFailsAtOnce`, `TestRepositoryAdvisorySource`, `TestReviewOfAnAdvisory`, `TestARangeOfVersionsAsARepositoryWritesIt` and `TestGoAdvisorySource` (`internal/versions`) |
| A hold keeps an entry behind until its date, ends when the version moves and never covers an advisory that affects what the browser loads | `TestAHoldKeepsAnEntryBehindUntilItsDate` (`internal/versions`) |
| A source that gives no answer never makes an entry current, and an entry behind decides the exit code first | `TestASourceThatGivesNoAnswerIsNeverCurrent` and `TestExitSaysBehindBeforeIncomplete` (`internal/versions`) |
| The hash an action is pinned by is the commit of its version | `TestTheCommitOfAnActionIsTheOneOfItsVersion` (`internal/versions`) |
| The comparison sends a token to GitHub alone | `TestTheTokenGoesToGitHubAlone` (`internal/versions`) |
| The anchors and links of `docs/` follow the Docsify the portal loads, and `make test-portal` compiles the same cases with it | `TestDocsReferencesHeadingIDs` and `TestDocsReferencesLinkTargets` (`internal/contract`) |
| No page of `docs/` names the exact version of a pinned library beside its name | `TestDocsNameNoPinnedVersion` (`internal/versions`) |
| No rule of the theme writes the accent or the warning color as a literal, in hex digits or as `rgb()` channels, so one variable moves every tint | `TestThemeMixesEveryTintFromItsVariable` (`internal/templates`) |
| `mermaid.js` writes no color: every color a diagram gets comes from a variable the theme declares, every diagram variable of the theme is read, and each private fill is a mix of a hue of the theme | `TestDiagramsTakeEveryColorFromTheTheme` (`internal/templates`) |
| The guide to the portal lists every public `--diagram-*` variable of the shipped theme, and no other | `TestDocsNameEveryDiagramVariable` (`internal/contract`) |
| A portal file holds nothing of the repository it is in | `TestPortalFilesAreTheSameEverywhere` and `TestUpdateIgnoresTheDirectoryName` (`internal/cli`) |
| A manifest of the previous schema is still read | `TestManifestReadsThePreviousSchema` (`internal/manifest`) |
| The next update raises a manifest of the previous schema | `TestUpdateRaisesThePreviousSchema` (`internal/updater`) |
| Cleaning spares private notes and references | `TestWorkClean` (`internal/cli`) |
| CLI reports failures in JSON | `TestHarnessCLI` (`internal/cli`) |
| Commands find the nearest adopted project, and `init` never climbs | `TestNearestProjectSelection` (`internal/cli`) |
| `--json` works before or after the command | `TestOutputFlagOrdering` (`internal/cli`) |
| A preview names every change and writes nothing | `TestPlanWording` (`internal/cli`) |

These tests prove the mechanics. They cannot prove that a handoff works between people. To assess that, [ask a different agent to recover the decision](../workflow/sessions.md#resume-without-guessing) without the original chat.

## Reproduce an upgrade

Run `make test-upgrade`. The exercise builds binaries of three releases and a development build, changes managed files in isolated repositories and tests conflict detection, safe replacement, the removal of a retired file, repeat updates and downgrade refusal. It moves a recorded portal in one batch with the skills, runs the portal commands as an older and as a newer binary, and leaves alone a site the manifest does not record.

Next: [Releasing and verification](releasing.md)
