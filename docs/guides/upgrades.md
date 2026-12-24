# Upgrade the harness

A Faber release ships new versions of the skills and of the portal files. Upgrading a repository takes two steps: install the new binary, then update the files it manages.

```bash
curl -fsSL https://raw.githubusercontent.com/opus-domini/faber/main/install.sh. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | bash
faber update --dry-run     # read the plan
faber update               # apply it and verify
```

`faber update` touches only the [managed files](../reference/manifest.md#managed-files), the ones [a release retires](#when-a-release-retires-a-file) and `.faber.json`. The managed files are the ten of the harness and, where `faber docs init` recorded the portal, the eight in `docs/assets/faber/`. Your code, your `AGENTS.md`, your team skills, your records and your pages stay as they are. That includes a record whose name a release changed: [renaming it](#when-a-release-renames-a-record) is your edit.

```mermaid
flowchart LR
  accTitle: Preview first, then apply or resolve
  accDescr: A dry run shows the plan. With no local edit to a managed file, the update applies and the checks run. A local edit is a conflict that stops the update before any write. Resolve it and preview again.
  P("<b>faber update --dry-run</b><br/>Read the plan"):::entry --> Q{{"A managed file<br/>edited locally?"}}:::gate
  Q -->|No| A("<b>faber update</b><br/>Replaces the managed files"):::action --> V("<b>Verified</b><br/>The six checks ran"):::core
  Q -->|Yes| C("<b>Conflict</b><br/>Nothing is written"):::stop --> R("<b>Resolve it</b><br/>Three steps below"):::action
  R -.->|Preview again| P
  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px
  classDef action fill:#302d60,stroke:#a6a1ff,color:#f8fafc,stroke-width:1.5px
  classDef gate fill:#513619,stroke:#ffbe52,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
  classDef stop fill:#522137,stroke:#fd8095,color:#f8fafc,stroke-width:1.5px
```

## Resolve a conflict

A conflict means someone edited a file that Faber manages. One conflict stops the whole update before any write.

```console
$ faber update
Faber update · /home/you/service
Harness X.Y.Z
  Would create  .agents/skills/faber-docs/SKILL.md
  Conflict      .agents/skills/faber-plan/SKILL.md  locally modified
Stopped before writing. No files changed.
Hint: Keep local edits in a team skill or the team's instructions, then run `faber update --force`
```

The hint is the short version of these three steps.

1. **Read the edit.** `git log -p .agents/skills/faber-plan/SKILL.md` shows who changed the file and why.
2. **Keep what the team needs.** Move the rule to `AGENTS.md` or to a [team skill](../reference/skills.md#add-your-own-skills). Faber never touches either.
3. **Take the shipped version.** `--force` replaces the edited file.

```console
$ faber update --force --dry-run
Faber update · /home/you/service
Harness X.Y.Z
  Would create  .agents/skills/faber-docs/SKILL.md
  Would update  .agents/skills/faber-plan/SKILL.md  overwritten with --force
Dry run. No files written.
Hint: Run `faber update --force` to apply
```

`--force` only replaces files recorded in the manifest. It never bypasses a version check, and it never takes over a file Faber did not install.

### A conflict in the portal

A recorded portal moves in the same batch as the skills, so an edited portal file stops them too.

```console
$ faber update
Faber update · /home/you/service
Harness and portal X.Y.Z
  Conflict  docs/assets/faber/theme.css  locally modified
Stopped before writing. No files changed.
Hint: Keep local edits to the portal in a style sheet or a script of your own that docs/index.html loads, then run `faber update --force`
```

The three steps are the same, and the edit has [a place in your part of the site](../project/documentation.md#know-which-part-is-yours): a color goes to a style sheet linked after the theme, a behavior to a script that `docs/index.html` lists. A team that wants to change the theme itself [takes the portal back](../project/documentation.md#take-the-portal-back) and leaves these updates.

## When a release retires a file

A release can rename or drop a managed file. `faber update` then removes the file an earlier version installed, so a repository never keeps a skill that the binary no longer ships. The preview lists it as `Would remove`, and the update names it again once it is gone.

```console
$ faber update
Faber update · /home/you/service
  Removed  .agents/skills/faber-specify/SKILL.md
Applied 12 changes.
All 6 checks passed. Faber is ready.
```

| The retired file is. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | What `faber update` does |
|---|---|
| Untouched since Faber installed it. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | Removes it, and its directory when nothing else is left there. |
| Edited locally. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | Reports a conflict and writes nothing, as for any managed file. `--force` removes it. |
| Already deleted. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | Nothing. The manifest stops recording it. |

A team file in the same directory stays, and so does the directory. Links that your agent setup keeps to a retired skill, such as one under `.claude/skills/`, are yours. [Create them again](../workflow/harness.md#connect-your-agent) after the update.

## When a release renames a record

Faber looks for each record by file name, then checks the marker on its first line. When a release changes the name, the older file stays on disk. `faber update` leaves your records untouched.

| What `faber status` shows after the upgrade. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | Why |
|---|---|
| The spec is gone from the list. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | The renamed record was its only one. |
| The renamed record is `absent`. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | Faber looks for the new file name. |
| A plan or a review that was `recognized` is `invalid`. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | It traces criteria that Faber no longer finds. |

Neither `faber check` nor `faber update` checks record structure. Run `faber status` to see what the new binary recognizes.

The current [record formats](../reference/cli.md#record-states) require a structural conversion. A marker change alone cannot recover the links between requirements, planned items, execution entries and evaluations. `faber update` only refreshes managed files. It never converts the history of a project. Check the converted records individually and compare the IDs, marks, evidence, verdicts and open findings against the originals.

### Convert a record

Requirements use version 7. The other four records use version 8. An older marker gives `unrecognized`. You can still read the source with `show`. Neither `faber status`, `faber check` nor `faber update` converts it, and changing the marker alone leaves a header that no command can read.

From version 6 of requirements and plans, or version 2 of the other records, only the first line and the quotation under each title change:

| Before. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | After |
|---|---|
| `<!-- faber:requirements v6 -->` and `> Record · en · <path>`. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | `<!-- faber:requirements v7 en -->` |
| `> Track: architectural`. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | `- **Track** architectural` |
| `> Decision: PENDING`. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | `- **Status** pending` |
| `> Decision:` with a sentence, and no approval block. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | `- **Status** unrecorded`, and the sentence as a paragraph below the list |
| `> Gate:` with its block. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | The [fields of an approval](../project/specs.md#the-fields-under-each-title) |
| `> Requirements: <path>`. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | `- **Requirements** [requirements.md](requirements.md)` |
| The links and the digests that open `execution.md`. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | A list with `Plan` and `Requirements`, and the digests in `<!-- faber:baseline … -->` |

Any other line of the quotation becomes a paragraph below the list. Requirements of version 5 also need each expected impact as a declaration.

A plan of version 7 has six sections and one of version 8 has five:

| Before. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | After |
|---|---|
| `<!-- faber:plan v7 en -->`. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | `<!-- faber:plan v8 en -->` |
| `## 1. Executive Summary and Target State`. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | `## 1. Summary and Goal` |
| `## 2. Architectural Decisions and Boundaries`. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | `## 2. Decisions and Boundaries`, where the parts of the design can move to a list under `### Boundaries` |
| `## 3. Impact on docs and ADRs`. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | A task that addresses each impact. In a plan with an execution record, keep the text under a heading in section 3 |
| `## 4. Execution Strategy and Ordering`. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | `## 3. Strategy and Order`, where the branch can move to `- **Branch**` and what stays uncertain to `### Open risks` |
| `## 5. Implementation Milestones`. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | `## 4. Milestones` |
| `## 6. Final Integrated Validation`. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | `## 5. Final Validation`, also in the checklist of `execution.md` |

An execution of version 7 kept the evidence of each milestone below its checklist. One of version 8 computes the progress and keeps one log:

| Before. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | After |
|---|---|
| `<!-- faber:execution v7 en -->`. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | `<!-- faber:execution v8 en -->` |
| One section per milestone, with its checkboxes and its evidence. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | `## 1. Progress`, computed, and `## 2. Evidence` with every entry in ID order |
| `#### EV-001`. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | `### EV-001` and a title in bold that states the result, which someone has to write |
| `_2026-12-13 · local · 1f2e3d4_`. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | `- **Recorded** 2026-12-13 on 1f2e3d4`. The phase leaves unless the text needs it |
| `**Completed** M01.TASK01, M01.VAL01`. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | `- **Done** M01.TASK01` and `- **Passed** M01.VAL01: ` with its result |
| `**Reopened** M01.VAL01, M01.CLOSE01`. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | `- **Reopened** M01.VAL01: ` with the cause, and `- **Also reopened** M01.CLOSE01` |
| `**Findings** REV-001`. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | `(REV-001)` after the items on each line that the finding explains |
| A sentence that says what was not verified. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | `- **Limit** M01.VAL01: ` with the same words |

The rest of the text stays below the lines, word for word. `faber execution check <id>` names the first line of the progress that differs from the entries and says what it expects, so a conversion can start from the entries. Each checkbox of a task also names the impacts of that task, as in the plan.

A review of version 7 kept an index above its evaluations, and five numbered sections in each. One of version 8 computes the verdict and gives each evaluation one form:

| Before. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | After |
|---|---|
| `<!-- faber:review v7 en -->`. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | `<!-- faber:review v8 en -->` |
| The generated index. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | `## 1. Verdict`, computed, with the findings, the criteria and the history |
| `## EVAL-001`. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | `### EVAL-001` under `## 2. Evaluations`, and a title in bold that states the result, which someone has to write |
| `Date` and `Revision`. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | `- **Reviewed** 2026-12-13 on 845afea` |
| `Phase`. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | A `Limit` when it was not a local review |
| `PENDING`. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | The evaluation leaves if nobody finished it. If its text matters, `- **Verdict** Unrecorded` keeps it |
| `AC-01: PASS`, `FAIL`, `MISSING` or `DEFERRED`. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | `- **Passed** AC-01: `, `Failed`, `Missing` or `Deferred`, with the same text. A `PASS` that only cites an earlier evaluation is `- **Carried** AC-01 from [EVAL-001](#eval-001): ` |
| `#### REV-001: Title [MAJOR]`. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | `##### REV-001`, the title in bold and `- **Severity** MAJOR`. The location can move to `Where` and the remedy to `Fix` |
| `RESOLVED`, `PARTIAL` or `OPEN` on an earlier finding. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | `- **Resolved** [REV-001](#rev-001): `, `Partial` or `Open` |
| A sentence that says what was not checked. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | `- **Limit** ` with the same words |
| The other sections. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | An opening paragraph, or prose under `#### Checks` |

`faber review check <id>` names the first line of the verdict section that differs from the evaluations and says what it expects.

A research of version 7 had four sections and an optional consensus. One of version 8 opens with the answer:

| Before. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | After |
|---|---|
| `<!-- faber:research v7 en -->`. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | `<!-- faber:research v8 en -->` |
| No list under the title. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | `- **Examined** 2026-12-13 on 65d2842`, from the sources or the Git history, or `Unrecorded` |
| `## 1. Question and Scope`. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | `## 1. Answer`, with one question in bold, the answer and one `- **Limit**` for each condition that nobody examined. Someone has to write the question and the answer from the recommendation |
| `## 4. Recommendation, Risks and Uncertainties`. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | `## 2. Recommendations and Open Points`, one `- REC-01 (REF-01): **Adopt** — Title` for each thing it recommends, rejects or leaves open |
| `## 2. Sources` | `## 3. Sources`, with every ID unchanged. A `- Retired:` line for a source goes away, because a research no longer reserves IDs |
| `## 3. Comparison with This Project`, the rest of the scope and the consensus. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | `## 4. Evidence`, under headings of their own |

For a specifically authorized conversion, work on separate copies. Agree on who will compare them before changing any execution pin.

1. Keep the original bytes and the matching release. Capture `faber status <id> --json` and the individual record checks with that release. If `execution.md` exists, compare **both** pinned hashes to the SHA-256 digests of the complete original requirements and plan, even before the first event. Stop if an input is missing or either hash differs. Recover the actual inputs before doing any conversion.
2. Stage the converted records. In requirements of version 5, map every original impact passage to the [current declarations](../project/specs.md#trace-an-expected-impact). Give each citable consequence a stable ID, including explicit promises of stability. Preserve wording, caveats and existing source links. In compact records place this material before the first risk or choice group. Use a no-impact reason only where the original supports one. Resolve ambiguity with the owner.
3. Compare the mapping and the staged diff independently. Preserve dates, choices, open questions, IDs, examples, item text and criterion coverage. Keep the distinction between known and [unrecorded decisions](../project/specs.md#amend-a-rule-before-execution). Do not add retrospective approvals, source rules or task links. An approval covers exact bytes, so a converted record that nobody has started to execute needs a new one from its owner.
4. After that review, verify the originals again. Only during this authorized conversion, replace the verified pins with the digests of the converted files. Leave every heading, mark, piece of evidence and event of the execution intact.
5. Run each record check and `faber status <id> --json` with the new binary. Compare the trace, progress, verdicts, findings and open work with the original reports. Account for each intentional difference before publishing the change.

Ordinary edits never bind execution to different inputs. A behavior change after execution starts needs a linked, dated spec. An earlier, unsupported format needs its own reviewed mapping before attempting these steps.

## Hand an earlier portal to Faber

Releases up to 0.2.0 created the portal once and left every file to the team, with the theme in `docs/assets/css/` and the scripts in `docs/assets/js/`. An update never touches that site. It keeps working as it is, and a later fix to the theme does not reach it.

`faber docs init` tells such a site apart by its `docs/index.html`, and stops.

```console
$ faber docs init
Error: docs/index.html is not the file faber docs init creates, and .faber.json records no portal
Hint: To hand the site to Faber, rename docs/index.html, run `faber docs init` again and move your title, logo and links into the new file
```

To receive the portal files from now on, hand the site over. Your Markdown, your sidebar and your decision catalog are not part of this.

```bash
mv docs/index.html docs/index.old.html
faber docs init       # writes a new docs/index.html and records docs/assets/faber/
```

1. **Carry your choices into the new file.** Copy the title, the description, the logo and the repository link from `docs/index.old.html` into `docs/index.html`. [Know which part is yours](../project/documentation.md#know-which-part-is-yours) shows where each one goes.
2. **Move your edits out of the earlier files.** If you changed `docs/assets/css/theme.css` or a script in `docs/assets/js/`, keep that change in a style sheet or a script of your own and load it from `docs/index.html`.
3. **Remove what the earlier release wrote.** Nothing loads these files any more.

```bash
rm docs/index.old.html docs/assets/css/theme.css
rm docs/assets/js/{adr,copy-code,mermaid,search,sidebar,zoom-image}.js
faber docs check && faber check
faber docs serve      # read the site before you commit
```

`faber check` now verifies eighteen managed files, and the next `faber update` brings the portal with the skills.

## When a release moves the libraries of the portal

Faber keeps Docsify, Prism and Mermaid on their latest stable releases ([ADR 0010](../internals/adr/0010-latest-stable-versions.md)). `faber update` moves them in a recorded portal together with the other managed files. Three things stay yours to check:

- **Links to headings.** When the release notes name a change to anchors, follow the links of your pages that point at a heading.
- **Your own Prism components and plugins.** An entry of `portal.languages` keeps the version written in its address until you move it to the Prism that `docs/assets/faber/portal.js` names, with its new integrity hash. A plugin of `portal.plugins` is yours to try against the new Docsify.
- **Your diagrams.** The portal now uses Mermaid's built-in layered layout and renders labels as SVG text. Check long labels, arrows and group titles at laptop width and in full screen. A team style sheet that targets HTML labels may need new selectors. [Write notices and diagrams](../project/documentation.md#write-notices-and-diagrams) shows how to adjust spacing.

If you are upgrading from before Faber 0.4.0, check these Docsify changes as well.

- The anchor of a heading is made from the heading as written, and a sign taken out between two spaces, such as an em dash or an ampersand, leaves two hyphens: `A — B` was `#a-b` and is `#a--b`. A link to such a heading must be written again.
- A quote that starts with `[!NOTE]`, `[!TIP]`, `[!IMPORTANT]`, `[!WARNING]` or `[!CAUTION]` becomes a notice with its kind written above it. A paragraph of raw HTML with the class of an earlier notice loses its look: `tip` becomes `callout important`, and `warn` becomes `callout tip`.
- A link to a section scrolls smoothly and moves the focus to the heading. The `\` key hides and shows the navigation when the focus is outside a field, and on a phone the page behind the open navigation waits until it closes.

## Version rules

| Situation. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | Result |
|---|---|
| The binary is newer than the harness. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | The update applies. Until then `faber check` passes and hints at `faber update --dry-run`. |
| The binary is older. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | Refused. Faber never downgrades a repository. |
| The manifest has a newer `schema_version`. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | Refused. Install a newer Faber. |
| The binary is a development build and the repository is on a release. A `- Retired:` line for a source goes away, because a research no longer reserves IDs | Preview only. Install that release or a newer one to apply. |

An update can raise `schema_version`: the first release with portal files moved it from 3 to 4. From that commit on, an earlier binary refuses the repository and names the upgrade, so move the version your CI installs in the same pull request.

`faber version` names the binary you are running. The `faber-manifest` row of `faber check` names the version a repository is on.

## Roll out to several repositories

Start with one representative repository, then repeat.

1. Run `faber update --dry-run` and read the plan.
2. Apply, then review the diff like any other change. It contains only managed files and `.faber.json`.
3. Open a pull request. `faber check` in CI confirms the result on every later change.

Repositories can sit on different versions for a while. Each one records its own in `.faber.json`, and each one passes `faber check` against its own baseline.

Next: [Troubleshooting](troubleshooting.md)
