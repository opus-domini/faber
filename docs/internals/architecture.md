# How Faber works

A Faber release is one Go binary. It embeds the shared workflow, the optional documentation portal's starter files and assets, and the [spec interface](#the-interface). The [records](#how-records-fit-together) remain Markdown in the project. Reading them needs no application toolchain.

## Managed updates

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

`faber update` checks the whole batch for [conflicts](../reference/manifest.md#how-an-update-decides) before the first write. Each managed file is replaced atomically, and the manifest is written last. An I/O failure can interrupt the batch. Inspect the working diff and repeat `faber update --dry-run` before retrying.

## Package map

| Location | Responsibility |
|---|---|
| `cmd/faber` and `internal/cli` | Entrypoint, command groups, exit status and JSON |
| `pkg/faber` | Public version, commit and sentinel errors |
| `internal/templates` | Embedded skills, records guide, portal files and the starter files of a site |
| `internal/updater` and `internal/manifest` | Adoption, updates, the record of the portal, hash comparison and version ordering |
| `internal/lang` | Language tags and choice of template language |
| `internal/workspace` and `internal/audit` | Workspace protection, cleanup and shared verification |
| `internal/markdown` | Top-level source lines, numbered sections and structural diagnostics |
| `internal/spec` | Dated identity, criteria, evidence history, evaluations, summaries and guarded edits |
| `internal/ui` | The embedded interface bundle, loopback server, read-only JSON API and inert rendering of records |
| `web/` | Browser application, views, navigation and interface tests |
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
    POR("<b>portal</b><br/>Site, ADRs, preview checks"):::action --> SPEC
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

## How records fit together

The [Markdown records](adr/0005-executable-engineering-workflow.md) are the source for `faber status <id>`, record checks, guarded edits and the interface. `internal/markdown` identifies source lines and blocks. `internal/spec` inspects the five records together, ignoring declarations in fenced examples.

| Record | What the inspection uses |
|---|---|
| `research.md` | The [answer](adr/0024-answer-one-question-in-a-research.md), the `REC-` points with the sources they rest on, and the `REF-` sources. The items of the requirements and plan that cite a point answer it. |
| `requirements.md` | Each [criterion](adr/0014-structured-acceptance-criteria.md) links to requirement IDs and owns its constraints, scenarios and examples. The inspector preserves each step's keyword and the phase that `And` or `But` continues. |
| `plan.md` | Milestone tasks linked to their intended impacts, validations linked to criteria, closure criteria and final checks grouped by phase. Each declaration has a stable ID and a source line. |
| `execution.md` | The [execution](adr/0022-compute-the-progress-of-an-execution.md) records digests of the plan and requirements. Faber replays its entries in order, computes section 1 from them and compares it with the file. |
| `review.md` | Each [evaluation](adr/0023-compute-the-verdict-of-a-review.md) judges one revision and gives a result per AC. Faber replays the evaluations in order, computes section 1 from them and compares it with the file. A carried result names the evaluation that checked the criterion directly. |

With a recognized plan and no execution, all items start open. A valid execution supplies their marks. A broken execution makes progress unknown. In this case [status JSON](../reference/cli.md#status) omits the item lists. The interface API retains the plan declarations and source lines with `checked: null` so **Read** can still link to them. Each item also carries the line of its box in `execution.md` as `mark`, which is zero without a readable execution.

The [execution writer](../reference/cli.md#faber-execution-record) updates the checklist and appends evidence in one file. The [review writer](../reference/cli.md#faber-review-record) computes the verdict and appends an evaluation the same way. Neither changes what is already recorded. These commands check the target digest, validate the proposed record and recheck the inputs before replacing the file.

### Writing a pending draft

[Guarded authoring](adr/0018-guard-record-authoring.md) extends the [requirements editor](adr/0017-guarded-requirements-authoring.md) to the records each role owns. The CLI advertises supported operations, selectors, limits, phases and refusal conditions without opening the project. A default is a recommendation for one operation. It confers no authority over project files.

A typed request carries the original intent as a separate scope. The domain resolves aliases and source ranges, applies the selected changes in memory and checks the result and its neighbors. The caller compares the proposal with the owner's words. The two can agree on the wrong change if the caller misunderstood the request.

A dry run reserves nothing. The caller retains the review reference separately from the exact proposal. Publication regenerates that proposal under the project lock. It checks the project, record, operations, selectors, dependencies including absences, file identity, permissions and staged bytes. Each replacement is atomic. A document and its catalog have separate outcomes. An outside editor can still race the final filesystem operation.

The writer can exit before its receipt reaches the caller. [Reconciliation](../reference/cli.md#faber-requirements-reconcile) verifies the intact proposal and compares the receipt and each current effect in a single inspection. It cannot publish, infer authorship or establish that an earlier writer stopped. [Recover a lost reply](../guides/troubleshooting.md#did-a-draft-edit-reach-the-file) before considering any new proposal.

### Approving a record

[`faber approve`](../reference/cli.md#faber-approve) stays outside the edit protocol ([ADR 0019](adr/0019-approve-in-one-question.md)). `internal/spec` decides which record waits, builds the approval and compares two texts. `internal/workspace` reads the committed versions of the file. `internal/cli` recognises a terminal, asks and publishes. The question holds no lock. After the answer the command takes the project lock, inspects the spec again and writes only if the digests are the ones it showed.

Each approval identifies the reviewed revision and the source of the decision. The approval of a plan also pins the approved requirements. Before execution, an edit or a sourced amendment of the requirements ends both approvals. An edit of the plan ends only its own. Starting execution freezes those records. The reader preserves unsupported records as source. Updating a harness leaves historical content and pins alone.

## The interface

[`faber ui`](../guides/spec-ui.md) serves pages and assets from the binary on `127.0.0.1`. The server reads the project through a confined root and writes nothing. Each request for a spec or the list inspects the current files. A selector changes only the [opening address](../reference/cli.md#view-addresses).

```mermaid
sequenceDiagram
  accTitle: What a page of faber ui reads
  accDescr: The browser asks for a page, then for the data of a spec. The guard checks the host, site and method before the server reads the project. A page comes from the embedded bundle. Each spec request reads the records on disk and returns JSON with inert record content. Nothing is written.
  participant B as Browser
  participant G as Guard
  participant S as faber ui
  participant R as Records on disk
  B->>G: GET a page, or /api/…
  alt Host, site or method refused
    G--xB: 403 or 405 · nothing is read
  else A page
    G->>S: The embedded bundle
    S-->>B: HTML, JavaScript and CSS
  else The data of a spec
    G->>S: /api/specs/<YYYY-MM>/<DD-slug>
    S->>R: Inspect, as faber status does
    S-->>B: JSON, with record content inert
  end
```

The [request guard](../reference/cli.md#errors-and-refusals) accepts `GET` and `HEAD` on the server's own host and port. Following a link from another site can open a page. A browser request marked as coming from another site cannot read the API. Local processes can read it while the server runs.

| Request | Response |
|---|---|
| `GET /api/project` | Directory name, template language for specs, and Git branch or short detached commit when available. |
| `GET /api/specs` | Specs in reverse ID order, each with record states, separate milestone and final counts, and the latest verdict with what is open. |
| `GET /api/specs/<YYYY-MM>/<DD-slug>` | One spec with summary, purpose, source, rendered records, diagnostics and inspected declarations, events and evaluations. An evaluation carries its opening text and its checks as rendered passages with their lines, and says whether the project still holds the content that it covered. |

The API sends `Cache-Control: no-store`. `TestAPIContract` checks the TypeScript types in `web/src/api.gen.ts` against the Go response structs and compares sample responses with the committed fixtures. The CLI and API share the inspection. Their JSON shapes serve different readers.

The renderer keeps raw HTML, images and external links inert. **Read** turns supported references into local links using known records and declarations. The browser draws Mermaid fences with the bundled renderer and displays each SVG as an image. A diagram that fails to render leaves its source visible.

The portal imports Mermaid from a versioned URL. The UI bundles it from `web/package.json` so it can draw diagrams offline. One entry in `internal/versions/inventory.go` covers both locations. `TestCopiesOfAVersionAgree` catches a version change made on just one side.

### Building the interface

The React application in `web/` uses TanStack Router, Query and Table, with Tailwind CSS. `make build` uses Vite+ and the Node version pinned in the `Makefile` to write `internal/ui/dist/app/`, then compiles the Go binary. Scripts are stored compressed. The server serves their public JavaScript URLs with gzip when accepted and decompresses them otherwise. `/licenses.txt` carries the package and icon notices.

Git excludes the generated bundle. A Go-only build in a fresh clone or after `make clean` runs the other commands and refuses `faber ui`. The [release build](releasing.md#published-artifacts) requires the bundle. [ADR 0012](adr/0012-serve-specs-on-loopback.md) explains the separation from the [Docsify portal](../project/documentation.md), whose scripts and theme live in the project.

## Claims and their proofs

These tests cover the main contracts of the CLI, records, interface and portal.

| Claim | Proof |
|---|---|
| Scoped edits bind the reviewed intent and recover interrupted writes | `TestAuthorProposal` and `TestAuthorPublication` (`internal/cli`) |
| The installed skills exercise the operations the binary advertises | `TestInstalledSkillCommands` (`internal/cli`) |
| New defaults require [evidence by risk](../reference/skills.md#how-an-operation-becomes-a-default) and acceptance of the exact operation | `TestOperationAdoption` (`internal/cli`) |
| Neighbors and reserved IDs survive corrections and removals | `TestAuthorDependencies` (`internal/spec`) |
| Dated records preserve task references, checked work and prior reviews | `TestPlanTrace`, `TestRecordGuardedBatch` and `TestReviewRecord` (`internal/cli`) |
| Criteria own their scenarios and examples, and each step keeps its phase and source line | `TestCriterionTrace`, `TestCriterionBoundaries` and `TestCriterionOwnership` (`internal/spec`) |
| The plan holds declarations, and the entries of an execution decide every mark | `TestPlanDeclaresGroupedWorkWithoutProgress`, `TestExecutionHistory` and `TestExecutionRefusesWhatTheHistoryDoesNotAllow` (`internal/spec`) |
| The progress of an execution cannot differ from its entries, and a limit stands until an entry lifts it | `TestExecutionRefusesTamperedHistory` and `TestExecutionLimitsStandUntilLifted` (`internal/spec`) |
| The verdict section cannot differ from the evaluations, and a verdict cannot contradict its findings | `TestReviewRefusesHandEdits` and `TestVerdictHasToMatchTheFindings` (`internal/spec`) |
| A carried result rests on a check that nothing broke since | `TestCarriedResultNeedsALivingCheck` (`internal/spec`) |
| An evaluation covers what its reviewer read, even when the project changed meanwhile | `TestReviewCoversWhatWasRead` (`internal/cli`) |
| The summary counts final checks separately and reports the latest evaluation | `TestSummarizeCountsAndTheLatestEvaluation` (`internal/spec`) |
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
| Browser navigation to a page can come from another site, while cross-site API reads and write methods are refused | `TestServerRefusesOtherSites` and `TestServerRefusesEveryOtherMethod` (`internal/ui`) |
| Compressed scripts keep the same URL for clients with or without gzip support | `TestBundleServesCompressedScripts` (`internal/ui`) |
| The API agrees with status and keeps declarations readable when progress is unknown | `TestAPIAgreesWithStatus` and `TestInvalidExecutionKeepsThePlan` (`internal/ui`) |
| The answers of the API and the types the interface reads are one contract | `TestAPIContract` (`internal/ui`) |
| `faber ui` refuses before it listens, and a binary without the interface runs every other command | `TestUIRefusesBeforeListening` and `TestUIRefusesWithoutInterface` (`internal/cli`) |
| The eight skills supply complete commands and valid JSON examples in both fresh and upgraded projects | `TestInstalledSkillCommands` (`internal/cli`) |
| A preview is refused while Git does not ignore `.work/` or its banner names no record | `TestNativePreview` (`internal/cli`) |
| Offline mockups name a real source and use confined local assets | `TestPreviewReferences` (`internal/portal`) |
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

Run `make test-upgrade`. The exercise builds binaries of three releases and a development build, changes managed files in isolated repositories and tests conflict detection, safe replacement, the removal of a retired file, repeat updates and downgrade refusal. It moves a recorded portal in one batch with the skills, runs the portal commands as an older and as a newer binary, and leaves alone a site the manifest does not record. It also checks that the installed requirements skill points to the verification command in the upgraded binary.

Next: [Releasing and verification](releasing.md)
