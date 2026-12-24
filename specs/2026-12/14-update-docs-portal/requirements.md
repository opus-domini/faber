<!-- faber:requirements v8 en -->

# Requirements — update docs portal

- **Track** architectural
- **Status** unrecorded

The owner approved the scope for planning on 2026-12-14. See the amendment to NFR-02.

Scope references added on 2026-12-18. The original decisions, evidence and line citations describe the records at the time of the work.

## 1. Summary and Problem

A team adds the documentation portal with `faber docs init` and later installs a newer Faber. It runs `faber update` and expects the repository to be on the new release. The skills are, and the portal is not: the new release ships a better theme and fixed scripts, and the portal keeps the old ones. `faber update` never touches `docs/`, and `faber docs init` refuses to replace a site file that differs. The team copies files by hand or keeps an old portal.

A second problem sits under the first. The documentation sends the team to edit the same files a release changes: the title and the repository link go into `docs/index.html`, and an accent color goes into the theme. An update of those files would discard the team's choices, or stop on them at every release.

Let `faber update` keep the portal current, under the rule it already applies to the skills, and give the team's choices a place that no update writes.

Three terms are used below. A **portal file** is a file of the portal that Faber owns: the manifest records it and `faber update` keeps it current. A **starter file** is written once by `faber docs init` and belongs to the team from then on. The **customization** is what a team chooses for its own portal: the site name, title, description, icon, social preview, repository link and logo, style overrides, extra style sheets, extra scripts and extra highlighted languages.

## 2. Current Context (Repository Evidence)

`faber docs init` writes thirteen files (`PortalFiles` in `internal/templates/portal.go`): `docs/index.html`, seven files under `docs/assets/` and five pages and markers that the team edits. On a later run, `planSite` in `internal/portal/portal.go` skips a file that is Markdown or equal to the shipped one, and stops with `refusing to replace existing site file` on any other. `TestExistingSite` pins that refusal.

Releases changed those files three times in five releases.

| File | Versions shipped from 0.0.1 to 0.2.0 |
|---|---|
| `docs/assets/css/theme.css` | Two. Changed in 0.1.0. |
| `docs/assets/js/sidebar.js` | Two. Changed in 0.1.0. |
| `docs/assets/js/mermaid.js` | Two. Changed in 0.0.2. |
| The other four scripts | One each. |
| `docs/index.html` template | One. |

`faber update` already has the rule this needs. For each file the manifest records it restores a missing one, replaces an untouched one, stops the whole batch on an edited one, and removes one that the release retires (`planFile` and `planRetired` in `internal/updater/updater.go`). `--force` replaces an edited file and never takes over a file the manifest does not record. `faber check` fails when a recorded file is edited or missing. The manifest may record only the skills Faber ships and `specs/README.md` (`Managed` in `internal/manifest/manifest.go`), so no portal file can enter it today.

`docs/index.html` is rendered from two values, the directory name and the docs language tag. Every other part of the customization is a hand edit, and `docs/project/documentation.md` says so: "The files become yours. Edit them freely." Its table sends the reader to `docs/index.html` for another highlighted language, and the theme invites a change of `--accent` in a comment. One file therefore holds what the team chooses and what a release changes.

Faber's own portal shows the cost. `TestDocsAssetsSync` keeps its style sheet and scripts equal to the shipped ones, and nothing keeps `docs/index.html`. That file differs from a new portal's in 74 lines. Most carry the customization: title, description, icon, social preview, logo, repository link, one extra style sheet and one extra script. The rest is drift: three search labels, the label blocks for diagrams and for the decision catalog, and eight of the fourteen highlighted languages are missing.

Eight portals in the maintainer's other repositories were inspected on 2026-12-14. All eight changed the title and added a repository link in `docs/index.html`, two added a logo, and the sets of highlighted languages differ. Two changed the theme: one its accent color, one its layout. One loads other major versions of the libraries. Seven hold files that differ from the current ones.

## 3. Goals

- G-01: A repository with its own site under `docs/` that Faber never touches.
- G-02: One command, `faber update`, that leaves the whole repository on the release of the installed binary, portal included.
- G-03: One ownership rule for every file Faber installs.
- G-04: A customization that survives every update with no merge.
- G-05: A way out for a team that takes the portal and makes it its own.
- G-06: Faber's own portal kept by the same rule as any adopter's.

## 4. Out of Scope (Non-Goals)

- NG-01: No `faber docs update` command.
- NG-02: No code that adopts or converts a portal created by 0.0.1 through 0.2.0: the upgrade guide gives the steps.
- NG-03: No merge of an edited portal file with the shipped one, and no code that reads a customization out of an edited `docs/index.html`.
- NG-04: No choice file by file: Git restores one file after `--force`.
- NG-05: No change to the look of the portal or to the versions of Docsify, Prism and Mermaid.
- NG-06: No build step and no bundled copy of those libraries.
- NG-07: No management of a Markdown page.
- NG-08: No update of the maintainer's other repositories inside this spec.

## 5. Functional Requirements

- FR-01 (G-03): `faber docs init` creates the portal and records each portal file in the manifest with its digest. It records a file that already equals the shipped one.
- FR-02 (G-02, G-03): `faber update` treats a recorded portal file as any managed file, in the same batch and the same report as the skills. It restores a missing one, replaces an untouched one, removes one the release retires and adds one the release brings to a recorded portal.
- FR-03 (G-02): One edited portal file is a conflict that stops the whole update before any write, skills included. `--force` replaces it.
- FR-04 (G-01): `faber update` writes nothing under `docs/` in a repository whose manifest records no portal file, with or without `--force`.
- FR-05 (G-03): `faber check` fails on an edited or missing portal file as it does for a skill. A repository with no recorded portal passes as today.
- FR-06 (G-04): The customization lives in starter files, which the manifest never records. `faber docs init` writes them with the defaults a new portal has today: a site name, a title and a description taken from the directory name.
- FR-07 (G-04): `faber docs init` restores a missing starter file and never replaces an existing one. No other command creates the customization.
- FR-08 (G-04): The customization holds every choice listed in section 1, and `faber update` leaves it byte for byte as it found it, with and without `--force`. The loader requests the two web fonts by default. A team can disable the requests with `portal.fonts: false` in `docs/index.html`.
- FR-09 (G-05): `faber docs eject` hands the portal back to the team. It stops recording the portal files and leaves every file in place. From then on `faber update` and `faber check` ignore the portal.
- FR-10: When `faber docs init` stops on a file that differs and that the manifest does not record, its message says how to hand the portal to Faber.
- FR-11: The upgrade guide gives the steps for a portal created by 0.0.1 through 0.2.0: remove its old portal files, run `faber docs init` and move the customization.
- FR-12 (G-06): This repository records its own portal in its manifest. The contract test that holds its managed files to the shipped ones covers the portal files.
- FR-13: The living documentation teaches which part of the portal is the team's, lists the portal files in the manifest reference, describes the commands in the CLI reference and records the ownership rule in a decision record.

## 6. Non-Functional Requirements and Invariants

- NFR-01 (G-01, G-03): Under `docs/`, `faber update` writes and removes portal files only. It never writes a starter file or a Markdown page.
- NFR-02 (G-01, G-03): The manifest accepts a file directly inside `docs/assets/faber/` and no other path under `docs/`.
- NFR-03: A portal file has the same bytes in every repository on the same release and docs language. Nothing in it comes from the directory name.
- NFR-04: The title, description, icon and social preview are static HTML. A client that runs no JavaScript reads them.
- NFR-05: Every check runs before the first write. File access stays inside the repository, a symlinked destination is refused, each file is written whole or not at all, and the manifest is written last.
- NFR-06: A dry run and a real run name the same files. A second run after a successful one reports nothing to update.
- NFR-07: The portal stays static files with no build step. No command here uses the network, a new dependency or an application toolchain.
- NFR-08: One portal layout ships. No flag creates or keeps the layout of an earlier release, and a binary of an earlier release never rewrites a manifest that the new release wrote.

## 7. Acceptance Criteria

- AC-01 (FR-01): Record the managed portal files
  - Given a repository with Faber and no portal
  - When `faber docs init` runs
  - Then the manifest records every portal file and no starter file, and `faber check` passes and counts them among the managed files.

- AC-02 (FR-02, NFR-06): Apply a portal update only once
  - Given a project with a recorded portal
  - And a binary whose release changes one portal file
  - When I run `faber update --dry-run`
  - Then the command lists that file
  - But it writes nothing
  - When I run `faber update`
  - Then the file matches the shipped version
  - And `faber check` passes
  - When I run `faber update` again
  - Then it reports nothing to update

- AC-03 (FR-03): Refuse the entire update on a portal conflict
  - Given a recorded portal with one byte appended to a portal file, and a skill that the new release changes
  - When `faber update` runs
  - Then it exits 1, names the portal file as a conflict and changes no file
  - But it must never replace the skill before reporting the conflict

- AC-04 (FR-03): Replace both files with force
  - Given the repository of AC-03
  - When `faber update --force` runs
  - Then it exits 0 and both files equal the shipped ones.

- AC-05 (FR-05): Detect edits and restore missing files
  - Given a recorded portal
  - When a portal file is edited
  - Then `faber check` exits 1 and names it
  - When a portal file is deleted
  - Then `faber check` exits 1
  - And `faber update` restores it

- AC-06 (FR-06, FR-08): Keep all team customizations across releases
  - Given a customization that sets the title, description, icon, social preview, repository link and logo
  - And it overrides the accent color and adds one style sheet, one script and one highlighted language
  - And a later release changes a portal file
  - When `faber update` runs with and without `--force`
  - Then every choice stays byte for byte the same
  - And the served page shows the title and loads the three additions

- AC-07 (FR-08, NFR-04): Read page metadata without JavaScript
  - Given the customization of AC-06
  - When `docs/index.html` is read as text with no JavaScript
  - Then it contains that title, description, icon and social preview.

- AC-08 (FR-04): Leave a team-owned site untouched
  - Given a repository with Faber and its own site, whose `docs/index.html` the manifest does not record
  - When `faber update` and `faber update --force` run across a release
  - Then no file under `docs/` changes and `faber check` passes.

- AC-09 (FR-10, FR-11): Hand a published 0.2.0 portal to Faber
  - Given a portal created by the published 0.2.0 binary with a changed title
  - When the new `faber update` runs
  - Then the skills are updated
  - But no file under `docs/` changes
  - When `faber docs init` runs
  - Then it exits 1, changes nothing and names the way to hand the portal to Faber
  - When I follow the steps of the upgrade guide
  - Then `faber check` passes
  - And a dry run reports nothing to update and the page shows the title

- AC-10 (FR-07, FR-08, NFR-01): Protect existing starters and restore a deleted one

  #### Scenario: Edited files

  - Given edited starter files and a page the sidebar does not link
  - When `faber update --force` runs
  - Then their bytes do not change

  #### Scenario: Missing file

  - Given a deleted starter file that holds customization
  - When `faber docs init` runs
  - Then the file returns with its defaults
  - But no existing file changes

- AC-11 (FR-02, NFR-01, NFR-05): Refuse a linked portal file
  - Given a recorded portal whose `docs/assets/js/sidebar.js` is a symlink
  - When `faber update` runs with or without `--force`
  - Then it exits 1, writes nothing and leaves the link's target as it was.

- AC-12 (FR-01, NFR-03): Keep the recorded portal independent of the clone path
  - Given one repository with a recorded portal, cloned into two directories of different names
  - When `faber update --dry-run` runs in each
  - Then both report nothing to update.

- AC-13 (FR-09): Release a portal from management
  - Given a recorded portal
  - When `faber docs eject` runs
  - Then the manifest records no portal file
  - And every file under `docs/` keeps its bytes
  - When I edit a former portal file
  - Then `faber check` passes
  - And `faber update` across a release writes nothing under `docs/`

- AC-14 (NFR-08): Direct older clients to upgrade
  - Given a manifest written by the new release
  - When the published 0.2.0 binary runs `faber update` or `faber check`
  - Then it changes no file and tells the reader to upgrade Faber
  - But it never tells the reader to repair the manifest

- AC-15 (FR-12): Verify the repository portal and published site
  - Constraint: In this repository the manifest records the portal, `make self-check` passes, and the contract test fails when a portal file differs from the shipped one.
  - Constraint: The published site keeps its title, description, icon, social preview, logo, repository link, comparison style sheet and comparison script.
  - Constraint: `make test-mermaid`, `make test-adr` and `make test-comparison` pass.

- AC-16 (FR-13): Check the managed-file reference and command output
  - Constraint: `make docs-check` passes.
  - Constraint: The managed-file table of the manifest reference lists the portal files. Command output shown in the living documentation matches what the commands print.

## 8. Expected Impacts (Architecture, Contracts, CLI/API, Docs)

- IMP-01: `faber update` reports portal files beside the skills, and its promise never to touch `docs/` ends for a recorded portal.
- IMP-02: `faber docs init` records what it creates and writes a new layout, so its file count and its documented output change.
- IMP-03: `faber docs eject` is new.
- IMP-04: `faber check` counts more managed files in a repository with a portal.

- IMP-05: `Managed` in `internal/manifest` accepts the portal paths, and the manifest schema number rises: the 0.2.0 binary reads a portal path in a schema 3 manifest as damage to repair, and a newer schema as a reason to upgrade.
- IMP-06: `internal/updater` plans the portal files when the manifest records them, with the code that plans the skills.
- IMP-07: `internal/portal` or `internal/cli` records the portal at creation, and any new import between packages is an edit to `.golangci.yml`.
- IMP-08: A new decision record states who owns which part of the portal. It applies the rule of ADR 0002 to the portal and replaces the sentence "The files become yours".

- IMP-09: `TestDocsAssetsSync` gives way to the test of FR-12.
- IMP-10: `TestExistingSite` and `TestPortalRecovery` keep their meaning.
- IMP-11: `make test-upgrade` gains a repository with a portal.
- IMP-12: The documentation page, the manifest reference, the CLI reference, the upgrade guide and `AGENTS.md` change.

- IMP-13: The change is a feature and the next release is 0.3.0.
- IMP-14: A portal created by an earlier release is not recorded, so nothing changes for it until its team follows the upgrade guide.

## 9. Risks and Mitigations

- RISK-01: Faber could take a site that is the team's own.
  - Mitigation (FR-02): Update only a recorded portal.
  - Mitigation (FR-04): Never take over an unrecorded file, even with `--force`.
  - Mitigation (NFR-01, NFR-02): Restrict managed paths and reject any other path under `docs/` in the manifest.
  - Check (AC-08): Run normal and forced updates against an unrecorded site.

- RISK-02: A conflict in the portal now blocks the update of the skills.
  - Mitigation (FR-03, FR-06): The customization keeps a team out of the portal files, the report names the file, and `--force` or a restore from Git resolves it.
  - Check (AC-03): Refuse the entire batch before writing the skill.
  - Check (AC-04): Replace both files with force.

- RISK-03: `faber check` becomes stricter for a team that edits a portal file.
  - Mitigation (FR-09, FR-13): That is the rule for every managed file. The documentation page says where a change belongs, and `faber docs eject` is the way out.

- RISK-04: Dividing `docs/index.html` between the team and Faber changes how the page loads its scripts.
  - Mitigation (NFR-04): Keep the metadata static.
  - Check (AC-15): Run the three browser checks on this repository.

- RISK-05: A starter file can need a change in a later release, and no update reaches it.
  - Mitigation: The team's page stays as small as it can be, and the release notes name such a change.

- RISK-06: A portal of an earlier release stays behind until its team follows the guide.
  - Mitigation (FR-10, FR-11): `faber docs init` names the steps, and the release notes repeat them.

- RISK-07: A team that wants other versions of the libraries cannot stay on a recorded portal.
  - Mitigation (FR-09): It ejects and owns the site. One such portal exists.

- RISK-08: Moving this repository's own portal could change the public site.
  - Check (AC-15): Compare the customization before and after.

## 10. Decisions and Open Questions

### Decisions

No question of scope is open. The owner decided each point on 2026-12-14 and approved this scope for planning.

#### DEC-01

**Update the portal with the harness**

- **Affects** FR-02, G-02
- **Origin** historical
- **Decided by** Owner
- **Date** 2026-12-14

The portal is updated by `faber update`, and no `faber docs update` exists. A first version of this record had the separate command. The owner asked why one update should leave half of the repository behind, and the reason for the split had gone once the customization had its own place.

#### DEC-02

**Check the managed portal files**

- **Affects** FR-05
- **Origin** historical
- **Decided by** Owner
- **Date** 2026-12-14

`faber check` verifies the portal files as it verifies the skills.

#### DEC-03

**Separate team customizations from managed files**

- **Affects** FR-06, FR-08, G-04
- **Origin** historical
- **Decided by** Owner
- **Date** 2026-12-14

The customization gets its own place. The alternative stops on every customized portal at every release that changes those files.

#### DEC-04

**Resolve conflicts for the whole batch**

- **Affects** FR-03, RISK-02
- **Origin** historical
- **Decided by** Owner
- **Date** 2026-12-14

A conflict is resolved for the whole batch with `--force`. No choice file by file.

#### DEC-05

**Provide an explicit way to leave**

- **Affects** FR-09, G-05, RISK-07
- **Origin** historical
- **Decided by** Owner
- **Date** 2026-12-14

A team leaves a recorded portal with `faber docs eject` (FR-09). Dropping the record when `docs/index.html` is deleted would also hide an accidental deletion, and no way out would leave a hand edit of the manifest as the only exit.

#### DEC-06

**Create starter files only during initialization**

- **Affects** FR-06, FR-07
- **Origin** historical
- **Decided by** Owner
- **Date** 2026-12-14

`faber docs init` creates the customization, and no other command does (FR-06, FR-07). The portal needs those files from its first page, and a second run already restores a missing starter file.

The plan and its decision record decide which of today's files are portal files and which are starter files, and how `docs/index.html` is divided.

#### DEC-16

**Use the reserved directory as the ownership boundary**

- **Affects** NFR-02
- **Decided by** unrecorded
- **Date** 2026-12-14
- **Origin** historical

**Before** The manifest accepts a fixed list of portal paths, the ones the binary ships. A manifest that records any other path under `docs/` is refused, so an update can never take a team page.

**After** The manifest accepts a file directly inside `docs/assets/faber/` and no other path under `docs/`.

**Why** A fixed list could forget retired files and would couple the manifest to the templates. Note of 2026-12-14: the plan replaced the fixed list with one directory. The manifest accepts a file directly inside `docs/assets/faber/` and no other path under `docs/`. Section 2 of `plan.md` gives the two reasons, and ADR 0009 lists the fixed list among the alternatives. The guard of the first risk in section 9 reads the same way: the manifest refuses any path under `docs/` outside that directory. The review of this spec (REV-004) names what the directory rule gives up: a manifest edited by hand can name a team's file inside that directory.

**Impact** 2026-12-14 · The original note under NFR-02 records the directory rule from [the plan](plan.md). The independent [review](review.md) tracks the change as REV-004. A hand-edited manifest inside the reserved directory remains a risk.

This was AMD-01 until the records changed their format. Nobody recorded a confirmation. Source: Plan section 2 and REV-004.

#### DEC-17

**Let teams disable web fonts without ejecting the portal**

- **Affects** FR-08
- **Decided by** Owner
- **Date** 2026-12-14
- **Origin** historical

**Before** [DEC-09](plan.md#dec-09) placed the font request in the managed theme as an `@import`. A team could only remove it permanently by ejecting the portal.

**After** The owner added a switch to the team's customization. The loader now controls both web fonts and honors `portal.fonts: false`.

**Why** REV-008 identified teams that cannot contact Google Fonts. [EVAL-003](review.md#eval-003) left the choice to the owner. [EVAL-004](review.md#eval-004) recorded the owner's choice later that day.

**Impact** Commit `ee62645` moved the request to the loader. The reviewer found no request to Google with fonts disabled. [EV-008](execution.md#ev-008) records the repeated final checks on `48f69b1`.

This was AMD-02 until the records changed their format. Source: Dated note under the original FR-08 and REV-008 in evaluations 3 and 4.
