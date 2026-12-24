<!-- faber:review v8 en -->

# Review — one word per record

- **Requirements** [requirements.md](requirements.md)
- **Plan** [plan.md](plan.md)
- **Execution** [execution.md](execution.md)

## 1. Verdict

<!-- Faber computes this section from section 2. -->

**The last suggestion is resolved, and nothing is open**

- **Verdict** approved · [EVAL-007](#eval-007)
- **Reviewed** 2026-12-14 on d96b230, uncommitted
- **Limit** I ran the block under `bash` with GNU find only.
- **Limit** Remote CI, the release as 0.2.0 from a commit marked as breaking, and the installation of the published binary are later phases.

### Findings

- [x] [REV-001](#rev-001) (blocker): An update deletes any path the manifest lists · resolved in [EVAL-002](#eval-002)
- [x] [REV-002](#rev-002) (blocker): The check fails an intact harness installed by 0.1.0 · resolved in [EVAL-002](#eval-002)
- [x] [REV-003](#rev-003) (major): Existing records leave the status and no guide says to rename them · resolved in [EVAL-003](#eval-003)
- [x] [REV-004](#rev-004) (major): A spec without requirements is a dead end · resolved in [EVAL-002](#eval-002)
- [x] [REV-005](#rev-005) (major): The skill-command test accepts commands the binary lacks · resolved in [EVAL-002](#eval-002)
- [x] [REV-006](#rev-006) (major): The update breaks the Claude Code links the guide says it keeps · resolved in [EVAL-002](#eval-002)
- [x] [REV-007](#rev-007) (major): Five mutants of the removal survive the tests · resolved in [EVAL-003](#eval-003)
- [x] [REV-008](#rev-008) (minor): A failed prune aborts after the deletion · resolved in [EVAL-002](#eval-002)
- [x] [REV-009](#rev-009) (major): Removal is missing where the update is described · resolved in [EVAL-002](#eval-002)
- [x] [REV-010](#rev-010) (minor): The claims of one grammar have exceptions · resolved in [EVAL-002](#eval-002)
- [x] [REV-011](#rev-011) (minor): The date flag has two jobs · resolved in [EVAL-002](#eval-002)
- [x] [REV-012](#rev-012) (minor): Leftovers of the earlier vocabulary · resolved in [EVAL-006](#eval-006)
- [x] [REV-013](#rev-013) (minor): Circular messages and assertions that cannot fail · resolved in [EVAL-002](#eval-002)
- [x] [REV-014](#rev-014) (blocker): The check passes on a hollowed harness of its own release · resolved in [EVAL-003](#eval-003)
- [x] [REV-015](#rev-015) (major): A hint and a troubleshooting row lead a 0.1.0 spec away from the rename · resolved in [EVAL-003](#eval-003)
- [x] [REV-016](#rev-016) (minor): The link block misbehaves when a link path is a real directory · resolved in [EVAL-006](#eval-006)
- [x] [REV-017](#rev-017) (minor): Two spellings of one release escape the same-release rule · resolved in [EVAL-004](#eval-004)
- [x] [REV-018](#rev-018) (minor): Loose wording around the version rule and one count that no test pins · resolved in [EVAL-004](#eval-004)
- [x] [REV-019](#rev-019) (major): The change rewrites the text of four earlier specs against the rule it ships · resolved in [EVAL-005](#eval-005)
- [x] [REV-020](#rev-020) (minor): One sentence still calls a record frozen · resolved in [EVAL-006](#eval-006)
- [x] [REV-021](#rev-021) (suggestion): The link block links a directory that holds no skill · resolved in [EVAL-007](#eval-007)

### Criteria

- **Passed** AC-01–AC-08

### History

| Evaluation | Reviewed | Verdict | Open |
| --- | --- | --- | ---: |
| [EVAL-007](#eval-007) The last suggestion is resolved, and nothing is open | 2026-12-14 on d96b230, uncommitted | approved | — |
| [EVAL-006](#eval-006) The three open findings are resolved, and one suggestion is new | 2026-12-14 on d96b230, uncommitted | approved | 1 |
| [EVAL-005](#eval-005) The rule now allows the dated renames in the earlier specs | 2026-12-14 on d96b230, uncommitted | approved | 3 |
| [EVAL-004](#eval-004) The change rewrites the text of four earlier specs against the rule that it ships | 2026-12-14 on d96b230, uncommitted | changes requested | 3 |
| [EVAL-003](#eval-003) The check asks for an exact match, and four minor findings stay open | 2026-12-14 on d96b230, uncommitted | approved | 4 |
| [EVAL-002](#eval-002) The removal is confined, but the check passes on a hollowed harness of its own release | 2026-12-14 on d96b230, uncommitted | blocked | 6 |
| [EVAL-001](#eval-001) An edited manifest chooses what an update deletes, and the check fails intact 0.1.0 harnesses | 2026-12-14 on d96b230, uncommitted | blocked | 13 |

## 2. Evaluations

### EVAL-001

**An edited manifest chooses what an update deletes, and the check fails intact 0.1.0 harnesses**

- **Verdict** blocked
- **Reviewed** 2026-12-14 on d96b230, uncommitted
- **Limit** Remote CI, publication and installation were out of scope.

Two blockers and six major findings are open. The new removal lets a hand-edited manifest choose what `faber update` deletes, and the new `faber check` fails every intact harness installed by release 0.1.0. A spec adopted under 0.1.0 loses its records from `faber status` with no step in the guides, and one that began with research can never get requirements.

This evaluation records my first audit of the uncommitted working tree on `feat/spec-vocabulary` over `d96b230` (release 0.1.0), which I reported to the implementer at 00:53 on 2026-12-14. No spec existed for the change then. The requirements and the plan were written later that day, after the code and after my first three reports, and section 10 of the requirements says so. I wrote this record after the fourth pass. Each evaluation in it restates one pass as I reported it: its findings, their evidence and its verdict, with a severity from the review scale in place of the informal rank I gave at the time. The acceptance criteria did not exist during the first three passes, so I traced them afterwards. I had kept a copy of the tree from each pass. On 2026-12-14 I built a binary stamped 0.2.0 from each copy and ran one scenario per criterion against it. Where a pass had already run the same scenario, the replay gave the same result.

The checkout stayed read-only. I worked in a copy of the working tree (tracked, modified and untracked files) outside the repository, compared it with the checkout by `diff -rq`, and built every binary into that scratch directory. I did not create a Git worktree, because the brief allowed no write to the repository, its Git metadata included. The published 0.1.0 binary stood for the earlier release.

#### Findings

##### REV-001

**An update deletes any path the manifest lists**

- **Severity** blocker

At `internal/updater/run.go:191-203`, `internal/updater/updater.go:203-239` and `internal/manifest/manifest.go:155`, every manifest key that the binary does not ship counts as a retired file, and a key only has to be a clean relative path. I recorded `src/main.go`, `.github/workflows/ci.yml` and `.git/description` in `managed_files` with their real digests, and `.env` with a zero digest. `faber check` reported 6 passed. `faber update --dry-run` printed `Would remove` for the first three and `Conflict` for `.env`. `faber update --force` printed `Applied 5 changes` and all four files were gone. Before this change a foreign entry had no effect. `docs/guides/upgrades.md:11,58` and `docs/reference/manifest.md:63` say that an update never takes over a file Faber did not install. Confine removal to the paths Faber ships, `.agents/skills/faber-*/` and `specs/README.md`, and refuse a manifest that names anything else.

##### REV-002

**The check fails an intact harness installed by 0.1.0**

- **Severity** blocker

At `internal/audit/checker.go:182-186,223-231,471`, a file that the binary ships and the older manifest never recorded counts as damage. This is the first release that adds a managed path. After `faber init` with the published 0.1.0 binary, `faber check` from the 0.2.0 build exited 1 with `4 passed, 2 failed`: `faber-skills` reported `faber-requirements (missing)` and `faber-manifest` reported missing `managed_files` entries. `docs/guides/upgrades.md:76,91`, `docs/guides/troubleshooting.md:17` and `docs/internals/architecture.md:100` say that it passes and hints at the update. A pipeline that runs `faber check` turns red when the binary is upgraded, before anyone runs `faber update`. `TestCheckPointsOutdatedHarnessAtUpdate` changes only the content of an existing file, and `scripts/test-upgrade.sh` builds both releases from one tree, so neither sees an added path. Count what an earlier release lacks as outdated, and test against a harness written by the published binary.

##### REV-003

**Existing records leave the status and no guide says to rename them**

- **Severity** major

I adopted a project with 0.1.0, gave it a recognized `spec.md`, a plan and an approved review, and ran `faber update` from the 0.2.0 build. `faber status <slug>` then showed `requirements.md` as `absent` and the plan and the review as `invalid`. A directory that held only `spec.md` left the list, and `faber status <slug>` answered `no spec matches`. `faber check` reported 6 passed. `faber spec new <slug>` on the same day wrote an empty `requirements.md` beside the old file. Renaming the file and changing its first line to the requirements marker restored `recognized`. `docs/guides/upgrades.md:11` said the records stay as they are, `docs/guides/troubleshooting.md` had no row, and the only mention was one sentence at `docs/internals/adr/0008-one-word-per-record.md:44`. Rule 7 and line 25 of the shipped `specs/README.md` contradicted the release. Document the rename and what the status shows until it is done.

##### REV-004

**A spec without requirements is a dead end**

- **Severity** major

The code is at `internal/spec/spec.go:60-65,77-81` and `internal/cli/records.go:259-261`. Release 0.1.0 let a unit begin with research. For such a spec, after the update, `faber spec new <slug>` answered `already exists`, with or without its date. `faber plan new` answered `recognized requirements are required. Run faber requirements check`, which printed `absent` and exited 1. `faber requirements new` exited 64. No command wrote the draft. `--date` with another day created a second spec under the slug without a word, and every command by slug then reported `ambiguous slug`. Line 45 of ADR 0008 and `internal/cli/operations_test.go:67` called such directories written by hand, but the 0.1.0 CLI created them. The new flow had the same trap: `faber-research/SKILL.md:36` created the spec with the full template before `faber-requirements/SKILL.md:17-18` chose `--compact` or `--track`. Add a command that drafts the requirements of a spec that has none.

##### REV-005

**The skill-command test accepts commands the binary lacks**

- **Severity** major

At `internal/cli/support_test.go:142-147`, a new fallback accepted any `faber <group> <word>` when nothing followed it, because `root.Find` returns the group and leaves the unknown word over. In the copy I added `faber requirements new`, `faber spec list`, `faber spec show` and `faber spec check` to `faber-requirements/SKILL.md` in both trees and refreshed the manifest. `go test ./internal/cli ./internal/contract` passed. `TestShippedSkillOperations` is the only guard between a shipped skill and a command that does not exist. Require that `Find` leaves no argument.

##### REV-006

**The update breaks the Claude Code links the guide says it keeps**

- **Severity** major

`docs/workflow/harness.md:33,44` said to link each skill once and that `faber update` keeps both views current. In a 0.1.0 project with the documented link loop, after the update `.claude/skills/faber-specify` dangled, `faber-requirements` had no link and `faber check` passed. `docs/guides/upgrades.md:70` said the links belong to the team, which contradicted the harness guide. Say who owns the links and give the block that refreshes them.

##### REV-007

**Five mutants of the removal survive the tests**

- **Severity** major

Each of these passed `go test ./internal/updater ./internal/cli` in the copy. Pruning any emptied directory, not only one under `.agents/skills/` (`internal/updater/updater.go:280`). Dropping `RejectAncestorSymlinks` from `planRetired` (`updater.go:208`). Restoring the old `checkParents` condition, so that a removal skips the preflight (`internal/updater/run.go:261`). Dropping the `Would remove` row of the preview (`internal/cli/init.go:207`), which only the shell script guarded. Skipping the changed-since-planning check for a removal (`updater.go:263`). Four other mutants were killed. Add a test that fails for each survivor.

##### REV-008

**A failed prune aborts after the deletion**

- **Severity** minor

The code is at `internal/updater/updater.go:266-271` and `internal/updater/run.go:255-281`. With a recorded retired `faber-retired/SKILL.md` and `chmod 555 .agents/skills`, the preview was clean. The update printed `Interrupted: … removeat .agents/skills/faber-retired: permission denied`, exited 1 and listed no write, though the file was gone. A second run succeeded and left the empty directory for good. It takes an unusual permission to get there. Treat the prune as best effort and report the removal.

##### REV-009

**Removal is missing where the update is described**

- **Severity** major

The help of `faber update` (`internal/cli/init.go:88-100`) never mentioned deleting. It described `--force` as replacing locally edited managed files, though the flag now also deletes an edited retired one. "How an update decides" in `docs/reference/manifest.md:65-74` had no row for a retired file. A successful run printed only `Applied 12 changes.` and did not name the file it deleted, while the preview did. I ranked this low at the time. On this scale it is documentation that omits a deletion, so it is major. Name the removal in the help, the reference and the report.

##### REV-010

**The claims of one grammar have exceptions**

- **Severity** minor

The shipped `specs/README.md:39` said that the command of a record creates, reads and checks it, while `faber requirements new` exited 64. `docs/reference/cli.md:105,117` said that decision records follow the same `new`, which adds the record to a spec and prints the spec ID, and `faber adr new` does neither. `docs/internals/adr/0006-consistent-artifact-commands.md:24` still said one learned sequence across five resources. Line 26 of ADR 0008 said it replaces rules in ADR 0006 and ADR 0007, but those rules had been edited out of both, so a reader could no longer find what was replaced. Keep the earlier decisions as decided and mark them amended.

##### REV-011

**The date flag has two jobs**

- **Severity** minor

The code is at `internal/cli/records.go:248-250,270` and `internal/spec/spec.go:62`. `--date` back-dates a spec and also switches off the created-once guard: `faber spec new compare-expiry-clocks --date 2026-12-13`, with a spec of 12-14 present, created a second one without a word. `faber spec new short --date 2024-01-01` on the existing `2024-01/01-short` returned 64 from the naming rule instead of `already exists`, against the comment at `spec.go:60`. Answer an established ID before validating a new name, and document the second job or remove it.

##### REV-012

**Leftovers of the earlier vocabulary**

- **Severity** minor

`internal/spec/records_test.go:156` expected "a recognized spec" for the requirements file. In `docs/internals/architecture.md:58,62` the Mermaid node `INI` labelled spec and `SPC` labelled lang. `docs/project/specs.md:36,49` had `subgraph SPEC["requirements.md"]`. `docs/getting-started/comparison.md:11,16,23` used "spec" for the document, above a section that says a Faber spec is the unit. `.agents/skills/faber-research/SKILL.md:3` used two meanings of the word in one sentence. Rename each.

##### REV-013

**Circular messages and assertions that cannot fail**

- **Severity** minor

`internal/spec/drafts.go:134` said "recognized requirements are required", and `internal/cli/records.go:55-57` defined the requirements by the word itself. `.agents/skills/faber-research/SKILL.md:24` said to write only `research.md`, while line 36 had the skill run `faber spec new`, which creates `requirements.md`. In `TestOneWordPerRecord` (`internal/cli/artifact_test.go:94`) the file check compared two values derived from one constant and the command check matched the text of a help example, so only the skill-name check could fail. Reword the messages and resolve the real subcommands in the test.

#### Criteria

- **Passed** AC-01: `faber spec new expire-stale-reservations` on a slug in use exited 1 with "spec 2026-12/13-expire-stale-reservations already exists", with no date and with `--date 2026-12-13`, and the tree was unchanged. `--date 2026-12-14` started a second spec. One input missed the exit code: the established slug `short` with its own date answered 64 from the naming rule, with nothing written (REV-011).
- **Passed** AC-02: `research new`, `plan new` and `review new expire-stale-reservation`, one letter short of the slug in use, each exited 1 with "no spec matches". No directory opened and `faber status` printed what it printed before. `faber requirements new` did not exist yet and answered 64, which AC-03 and AC-04 count.
- **Failed** AC-03 ([REV-004](#rev-004)): On a spec that held only research, `faber plan new` answered "recognized requirements are required", `faber spec new` answered "already exists" and `faber requirements new` exited 64. No command wrote the draft (REV-004).
- **Failed** AC-04 ([REV-004](#rev-004), [REV-005](#rev-005)): The four record skills and the four files carried the four words, and research, plan and review had `new`, `list`, `show` and `check`. `faber requirements` had no `new` (REV-004). `TestShippedSkillOperations` passed with `faber spec list`, `faber spec show`, `faber spec check` and `faber requirements new` written into a shipped skill (REV-005).
- **Failed** AC-05 ([REV-009](#rev-009)): An untouched retired file was removed, an edited one was a conflict with nothing written, and `--force` removed it. The preview named the file. The report of the real run printed only "Applied 12 changes." (REV-009).
- **Failed** AC-06 ([REV-001](#rev-001)): With `src/main.go`, `.github/workflows/ci.yml`, `.git/description` and `.env` listed in the manifest, `faber check` reported 6 passed and `faber update --force` deleted all four (REV-001).
- **Failed** AC-07 ([REV-002](#rev-002)): An intact harness installed by the published 0.1.0 binary failed `faber check` from the 0.2.0 build: exit 1, "4 passed, 2 failed" (REV-002). The second half held: a 0.2.0 harness with a skill deleted together with its manifest entry exited 1.
- **Failed** AC-08 ([REV-003](#rev-003), [REV-006](#rev-006)): The documented upgrade was `faber update` alone. After it `faber check` passed, but `faber status` showed the requirements as `absent` and the plan and the review as `invalid`, and the `faber-specify` link dangled with no link for `faber-requirements` (REV-003, REV-006). Renaming the record by hand did restore `recognized`.

#### Checks

**Revision.** Working diff A on d96b230.

**Requirements and correctness.** With no requirements to trace, I held the change to its own documentation and help text. The vocabulary itself was in place: no "initiative", `faber-specify` or `Reference spec` outside `specs/2026-12/`, `CHANGELOG.md` and the context of ADR 0008. `faber spec new` and `new` on research, plan and review returned 0, 1 and 64 as `docs/reference/cli.md` says, with `--json` and `--dry-run`. The retired-file cases in `docs/guides/upgrades.md` (untouched, edited, `--force`, already deleted, team file kept, symlink refused, preview by a development build) behaved as written. The defects are in what the change did to a repository that already existed: REV-001, REV-002, REV-003 and REV-004.

**Architecture and security.** The package that reads records became `internal/spec` and the language package became `internal/lang`. Removal is the first destructive act of `faber update`, and nothing confined it to the files Faber installs (REV-001). A symlink at a retired path was refused, and so was a directory.

**Test quality.** The suite passed on the unmodified copy, then I mutated the copy. Five mutants of the removal survived `go test ./internal/updater ./internal/cli` (REV-007). The test that ties the shipped skills to real commands accepted four commands the binary lacks (REV-005). No test checked a harness whose manifest lacks a file the binary ships, and `scripts/test-upgrade.sh` built both releases from one tree (REV-002).

**Documentation and operation.** `.agents/skills/` was byte-identical to the embedded templates, and no skill named `.faber.json`. The guides denied or omitted three effects of the upgrade (REV-002, REV-003, REV-006), and the help of `faber update` did not say that it deletes (REV-009). The change had no spec, although `README.md` says the repository follows its own workflow and `AGENTS.md` puts a migration on the architectural track.

**Recommended next steps.** Confine the removal and refuse a manifest that names a file of the project. Make the check accept an intact earlier harness and prove it with the published binary. Give a spec without requirements a command, document the rename and the links, and close the test gaps. Write the spec this change lacks. Then ask for a re-evaluation.

### EVAL-002

**The removal is confined, but the check passes on a hollowed harness of its own release**

- **Verdict** blocked
- **Reviewed** 2026-12-14 on d96b230, uncommitted

#### Findings

- **Resolved** [REV-001](#rev-001): A manifest entry outside `.agents/skills/faber-*/` and `specs/README.md` is refused when the manifest is read, by every command in the AC-06 line, and the files stay. Five mutants of the namespace were killed. Tags v0.0.1 to v0.1.0 shipped only paths inside it, so no adopter's manifest is refused. A team skill named `faber-*` is inside the namespace by design.
- **Resolved** [REV-002](#rev-002): `faber check` from the 0.2.0 build on an intact 0.1.0 harness gave 6 passed, "managed files to update: 11" and the hint. A recorded skill that is deleted still fails. Mutants of the baseline logic were killed. The fix opened REV-014.
- **Partial** [REV-003](#rev-003): The owner decided on documentation and no migration code. The rename steps, run verbatim, returned the requirements, the plan and the review to `recognized`, and a rename without the marker read `unrecognized`. What is left is the trap in REV-015 and a guide that names `absent` but not `invalid`.
- **Resolved** [REV-004](#rev-004): `faber requirements new` works with `--compact`, `--track`, `--dry-run` and `--json`, and every refusal names the next command. Six mutants were killed.
- **Resolved** [REV-005](#rev-005): Five retired or invented commands, each written into a shipped skill, fail `TestShippedSkillOperations`.
- **Resolved** [REV-006](#rev-006): The link block of `docs/workflow/harness.md`, run in a 0.1.0 project after the update, dropped the dangling `faber-specify` link, added `faber-requirements`, kept a team link and changed nothing on a second run.
- **Partial** [REV-007](#rev-007): The mutants on ancestor symlinks, on the preflight of a removal and on the `Would remove` row are killed, and so is one on the new `Removed` row. Pruning any directory is now equivalent, because the namespace confines every removal. The changed-since-planning guard at `internal/updater/updater.go:263-264` still has no test: dropping it for updates and for removals passed `./internal/updater` and `./internal/cli`. The guard predates this change, and the removal now depends on it.
- **Resolved** [REV-008](#rev-008): With `.agents/skills` read-only the removal succeeded, the update reported it and exited 0, and the empty directory stayed.
- **Resolved** [REV-009](#rev-009): The help, `docs/reference/manifest.md`, `docs/reference/cli.md` and the `Removed` row of the report agree.
- **Resolved** [REV-010](#rev-010): ADR 0006 and ADR 0007 keep their decisions as at `HEAD`, each with a note that ADR 0008 amends it, and `specs/README.md` matches the commands.
- **Resolved** [REV-011](#rev-011): `faber spec new short --date 2024-01-01` exits 1 with "already exists". The second job of `--date` stays and is documented.
- **Partial** [REV-012](#rev-012): Four of the five places are renamed. The feature matrix of `docs/getting-started/comparison.md` still uses "spec" for the document in three rows. It is cosmetic.
- **Resolved** [REV-013](#rev-013): The messages are reworded and `TestOneWordPerRecord` resolves real subcommands.

##### REV-014

**The check passes on a hollowed harness of its own release**

- **Severity** blocker

At `internal/audit/checker.go:190-193`, a shipped file that the manifest lacks counts as outdated and never as a failure, and line 494 skips a missing skill that the manifest does not record. The leniency meant for an earlier release also applies when the manifest names the binary's own version, where no release explains a missing entry. I adopted a project with the 0.2.0 build and deleted `.agents/skills/faber-review/` together with its line in `.faber.json`: `faber check` exited 0 with `all 7 canonical faber-* skills valid` and `managed files to update: 1`. With `managed_files` set to `{}` and `.agents/skills/` deleted, it exited 0 with `all 0 canonical faber-* skills valid` and 6 passed. With a skill edited and its line dropped, it exited 0 while `faber update --dry-run` reported a conflict on that file. The published 0.1.0 binary fails the first and the third case with `.faber.json is missing managed_files entries`, so this is a regression. `TestCheckAcceptsAHarnessFromAnEarlierRelease` (`internal/audit/checker_test.go:146`) simulates the earlier release without lowering `faber_version`, so it pins the hole as intended behaviour. `docs/reference/checks.md:3,17` promise an installation that is intact and does not drift, and `docs/reference/skills.md:105` still says the check verifies the eight shared skills. Keep the leniency only when the manifest names another release. One case is older than this change: a skill edited and recorded again under its new digest passes on 0.1.0 too, and the same gate would close it.

##### REV-015

**A hint and a troubleshooting row lead a 0.1.0 spec away from the rename**

- **Severity** major

The hint is at `internal/spec/drafts.go:135` and the row at `docs/guides/troubleshooting.md:23`, while row 24 gives the right answer for the same symptom. I adopted a project with 0.1.0, wrote a recognized `spec.md` and a plan, and updated with the 0.2.0 build. `faber review new <slug>` said `has no requirements yet. Draft them with faber requirements new`. Following it wrote an empty `requirements.md` beside the real `spec.md`, and the documented `git mv` then failed with `destination exists`. `faber spec new <slug>` is the same trap for a directory that holds only `spec.md`: on the same day it writes an empty draft beside the file, and on another day it creates a second spec, after which every command answers `ambiguous slug` once the file is renamed. Until the rename the plan and an approved review read `invalid` while `faber check` and `faber update` stay green, and `docs/guides/upgrades.md:82` mentioned only `absent`. The owner decided against any code path for `spec.md`, so the remedy is in the documentation. Make row 23 look for `spec.md` first, tell the reader of the upgrade guide to rename before any `faber spec new` or `faber requirements new`, and name the `invalid` state.

##### REV-016

**The link block misbehaves when a link path is a real directory**

- **Severity** minor

In the block at `docs/workflow/harness.md:39`, when `.claude/skills/faber-x` is a real directory, `rm -f` fails and `ln -s` puts a link inside it. A real directory there is outside the documented layout. Skip a path that is not a link.

#### Criteria

- **Passed** AC-01: `faber spec new expire-stale-reservations` exited 1 with "spec 2026-12/13-expire-stale-reservations already exists", with no date and with `--date 2026-12-13`, and the tree was unchanged. `--date 2026-12-14` started a second spec, which the help now states. `faber spec new short --date 2024-01-01` on the established `2024-01/01-short` also exited 1 and named it.
- **Passed** AC-02: `requirements new`, `research new`, `plan new` and `review new expire-stale-reservation` each exited 1 with "no spec matches". No directory opened and `faber status` printed what it printed before.
- **Passed** AC-03: On a spec that held only research, `faber plan new` answered "has no requirements yet. Draft them with `faber requirements new 2026-12/01-compare-queue-backends`". That command with `--compact` wrote the compact draft, and a second run exited 1 with "already exists". Six mutants of the command were killed.
- **Passed** AC-04: Each of requirements, research, plan and review has a skill, a command group with `new`, `list`, `show` and `check`, and a file of the same name. `TestShippedSkillOperations` now fails when `faber spec show`, `faber spec check`, `faber spec list`, `faber plan mend` or `faber initiative new` is written into a shipped skill.
- **Passed** AC-05: An untouched retired file was removed and the report printed `Removed .agents/skills/faber-retired/SKILL.md`. An edited one was a conflict and the tree was unchanged. `--force` removed it. The console block at `docs/guides/upgrades.md:64-70` matched the real output byte for byte.
- **Passed** AC-06: With `src/main.go` listed in the manifest, `check`, `update`, `update --dry-run`, `update --force`, `status`, `spec new` and `config show` each exited 1 with "outside the files Faber installs", and no file changed. Keys with traversal, `./`, `//`, `faber-/` and `specs/README.md/x` were refused too.
- **Failed** AC-07 ([REV-014](#rev-014)): The first half holds: an intact harness from the published 0.1.0 binary passed with 6 rules, "managed files to update: 11" and the hint. The second half fails: on a harness of the build's own release, deleting `faber-review/` together with its manifest line exited 0 (REV-014).
- **Passed** AC-08: In a project adopted with the published 0.1.0 binary, the update removed `faber-specify`, the link block dropped the dangling link and added `faber-requirements`, and the rename from `docs/guides/upgrades.md`, run verbatim, returned the requirements, the plan and the review to `recognized`. `faber check` passed. A reader who follows the hint of the binary before the guide does not get there (REV-015).

#### Checks

**Revision.** Working diff B on d96b230.

One blocker and three major findings are open. Ten of the thirteen findings are closed, both blockers among them. The fix for REV-002 opened a new hole: `faber check` now passes on a damaged harness of the binary's own release (REV-014). A hint of the binary and a troubleshooting row still lead a spec from 0.1.0 away from the documented rename (REV-015).

This is my second pass over the working tree, then at 107 status entries, which I reported at 07:05 on 2026-12-14 as not ready to tag, by a small margin. In a copy identical to the tree, `go test -race -shuffle=on ./...`, `golangci-lint run` and `make test-upgrade` passed. I used a build stamped 0.2.0, a development build and the published 0.1.0 binary.

I looked for five things. A check that passes on a broken harness is REV-014. Documentation that disagrees with the binary is REV-015, plus one sentence in `docs/reference/skills.md` that REV-014 names. For a write or a deletion outside Faber's files I found none: a symlinked skill directory, a symlinked leaf and manifest keys with traversal were refused, a hard link was only unlinked, and pruning stopped at `.agents/skills/` and kept team files. I found no dead end on a spec that this build created. I found no contradiction among ADR 0006, ADR 0007, ADR 0008, `docs/project/specs.md`, `specs/README.md` and the help.

Two notes belong to later phases. `release-please-config.json` sets `bump-patch-for-minor-pre-major`, so the row "Since 0.2.0" in `docs/guides/upgrades.md` holds only if the commit is marked as breaking. The change still had no spec.

**Recommended next steps.** To close this evaluation, hold the check to an exact match when the manifest names the binary's own release, repair the troubleshooting row and the upgrade guide, and add a test for the planning guard.

### EVAL-003

**The check asks for an exact match, and four minor findings stay open**

- **Verdict** approved
- **Reviewed** 2026-12-14 on d96b230, uncommitted

#### Findings

- **Resolved** [REV-003](#rev-003): `docs/guides/upgrades.md` now lists what `faber status` shows until the rename: a spec with one record is gone, `requirements.md` is `absent`, and the plan and the review are `invalid`. The lab showed exactly that, and the rename returned all three records to `recognized`.
- **Resolved** [REV-007](#rev-007): `TestFileChangedAfterPlanning` kills three mutants of the guard: skipped for a removal, skipped for an update, and dropped.
- **Partial** [REV-012](#rev-012): `docs/getting-started/comparison.md` is unchanged. The three rows keep the general sense of the word.
- **Resolved** [REV-014](#rev-014): On a project adopted by the 0.2.0 build, each of these exited 1: `faber-review/` deleted with its manifest line; `managed_files` set to `{}` with `.agents/skills/` deleted (`no canonical skills installed`); a skill edited and its line dropped; a skill edited and recorded again under its new digest, which passed on 0.1.0. Right after `faber init`, and right after `faber update` from 0.1.0, the check gave 6 passed and "11 managed files verified", and a second update changed nothing. A dropped executable bit, an edited file and a missing file still fail with their own messages. I found no way to fail an intact harness. Eight of ten mutants of the new logic were killed. The two survivors only swap a count in a message, which REV-018 records.
- **Resolved** [REV-015](#rev-015): In `docs/guides/troubleshooting.md` the row for `spec.md` now comes first, and the row for "no requirements yet" sends the reader to look for `spec.md` before drafting. `docs/guides/upgrades.md` says to rename before `faber spec new` or `faber requirements new`, and names the `invalid` state. No row leads to the empty draft. The hint of the binary is unchanged by the owner's decision.
- **Open** [REV-016](#rev-016): The block in the guide is unchanged. `make skills-link` in this repository does leave a real directory alone.

##### REV-017

**Two spellings of one release escape the same-release rule**

- **Severity** minor

`internal/audit/checker.go:103` compared the two versions as strings, while `manifest.CheckTransition` normalises them through `releaseTag`. GoReleaser stamps `0.2.0`, and `install.sh:175-181` stamps a build from a clean tag checkout as `v0.2.0`. I adopted a project with the `0.2.0` build, deleted `faber-review/` together with its manifest line and checked with the `v0.2.0` build: 6 passed and `managed files to update`. The reverse pairing and `0.2.0+local` did the same. This made the row for the same release at `docs/reference/checks.md:35` untrue for a build from source at the tag. What such a pairing gets is the lenient comparison that an earlier release gets by design, and it takes two builds of one release on one repository, so I ranked it minor. Compare both sides through one normalisation.

##### REV-018

**Loose wording around the version rule and one count that no test pins**

- **Severity** minor

`docs/reference/checks.md:30` said that "the last two rules" change with the version. The two are `faber-skills` and `faber-manifest`, and `specs-contract` sits between them and never varies. The page did not say where a development build falls. For a `faber-*` entry added to the manifest by hand, the hint of the check said the update would restore, while `faber update --dry-run` showed `Would remove` for that file. No test pinned the count in the message that a development build prints for a release harness (`0 managed files verified, 11 differ`): the mutant that swaps it for the number of shipped files survived.

#### Criteria

- **Passed** AC-01: Outside this narrow pass. `internal/spec` and `internal/cli` are unchanged since diff B and the suite passed. The scenario on a build of this tree gave the results of the second evaluation: exit 1 naming the ID with no date and with the spec's date, nothing written, and a second spec for another date.
- **Passed** AC-02: Outside this narrow pass, with the same code as diff B. On a build of this tree the four `new` commands on a slug one letter short each exited 1 with "no spec matches", and `faber status` printed what it printed before.
- **Passed** AC-03: Outside this narrow pass, with the same code as diff B. On a build of this tree `faber plan new` named `faber requirements new` with the ID, that command wrote the compact draft once, and a second run exited 1.
- **Passed** AC-04: Outside this narrow pass. No skill and no command changed since diff B, and `TestOneWordPerRecord`, `TestArtifactGrammar` and `TestShippedSkillOperations` passed within the suite.
- **Passed** AC-05: `internal/updater` gained only a test. `make test-upgrade` removed the retired file with binaries stamped 0.0.1 and 0.0.2, and a build of this tree printed `Would remove`, then `Removed`, then `Conflict` for the edited copy with the tree unchanged, and removed it with `--force`.
- **Passed** AC-06: `internal/manifest` is unchanged since diff B. On a build of this tree `check`, `update --dry-run` and `update --force` each exited 1 on a manifest that lists `src/main.go`, and the file stayed. `make test-upgrade` keeps `AGENTS.md`, `.gitignore`, `docs` and a team skill through an update.
- **Passed** AC-07: An intact harness from the published 0.1.0 binary passed with 6 rules, "managed files to update: 11" and the hint. On a project adopted by the 0.2.0 build, `faber-review/` deleted together with its manifest line exited 1 with `faber-review (missing)` and `.faber.json no longer records what faber 0.2.0 installed`. Both halves hold when the manifest and the binary spell the release alike. The pairing of two spellings is REV-017.
- **Passed** AC-08: I ran a 0.1.0 project again with a recognized `spec.md`, a plan and an approved review, plus a spec that held only `spec.md`, then updated with the 0.2.0 build. `faber status` showed exactly what the new table in `docs/guides/upgrades.md` lists, `faber check` and `faber update` stayed green, and the rename block, run verbatim, returned the requirements, the plan and the review to `recognized`.

#### Checks

**Revision.** Working diff C on d96b230.

No blocker and no major finding is open. The three items I had asked for are fixed, and the last edits brought no blocking defect. Four minor findings stay open, two of them new: two spellings of one release escape the same-release rule (REV-017), and some wording around that rule is loose (REV-018).

This is my third pass over the working tree, then at 109 status entries, which I reported at 07:16 on 2026-12-14 as ready to ship as 0.2.0, with one low gap that I would fix without holding the release for it. By request it was a narrow pass: the same-release check, the documentation for records named `spec.md`, and the planning guard. Since diff B the code changed only in `internal/audit/checker.go`. The other changed files were tests (`internal/audit/checker_test.go`, a new `internal/audit/export_test.go`, `internal/updater/run_test.go`), `scripts/test-upgrade.sh` and five pages under `docs/`. In a copy identical to the tree, `go test -race -shuffle=on ./...`, `golangci-lint run` and `make test-upgrade` passed. Builds stamped `0.2.0`, `v0.2.0`, `0.2.0+local`, `0.2.1` and `dev` checked projects adopted by the 0.2.0 build and by the published 0.1.0 binary.

The approval covered local integration and nothing later. Two limits come with a baseline that the manifest declares for itself, and I recorded them as limits, not as findings. A harness of an earlier release stays under the lenient comparison, so one skill dropped together with its line from a 0.1.0 manifest still passes. A 0.2.0 manifest whose `faber_version` is restated as `0.1.0` or `dev` gets the same leniency. I also challenged the choice to treat a development build as naming no release and found no real failure in it: holding one development build to another would fail an intact project whenever a skill changes between two unstamped builds, which is worse.

**Recommended next steps.** Nothing has to change before integration. I would still close REV-017, because the check is the tool an adopter trusts.

### EVAL-004

**The change rewrites the text of four earlier specs against the rule that it ships**

- **Verdict** changes requested
- **Reviewed** 2026-12-14 on d96b230, uncommitted
- **Limit** Remote CI, the release and the installation of a published 0.2.0 are later phases.

#### Findings

- **Partial** [REV-012](#rev-012): `docs/getting-started/comparison.md` is byte-identical to the file of the first evaluation. Lines 11, 16 and 23 keep the general sense of "spec" in a matrix that compares five tools, above the table that maps the words of each tool. It is cosmetic and does not hold integration.
- **Open** [REV-016](#rev-016): `docs/workflow/harness.md` is unchanged since the second evaluation, and the owner left the block as it is. It misbehaves only when a path under `.claude/skills/` is a real directory, outside the documented layout.
- **Resolved** [REV-017](#rev-017): `manifest.SameRelease` compares both sides as semantic versions and the checker uses it. `TestSameRelease` holds `0.2.0` and `v0.2.0` to be one release, and `0.2.0+local` and `v0.2.0` too. It tells `0.2.0` from `0.2.1` and from `0.2.0-rc.1`, and it answers false for a development build and for an invalid version, each in both argument orders. The two mutants that go back to a string comparison were killed. Real builds of the three spellings each fail the hollowed harness and pass the intact one.
- **Resolved** [REV-018](#rev-018): `docs/reference/checks.md` names `faber-skills` and `faber-manifest`, and says that a manifest written by a development build counts as an earlier one. The hint of the check reads "to see what it would change". `TestCheckHoldsAReleaseToItsOwnManifest` now pins the count, and the mutant that swaps it was killed.

##### REV-019

**The change rewrites the text of four earlier specs against the rule it ships**

- **Severity** major

Rule 7 at `specs/README.md:35`, reworded in this change and shipped to every adopter as `internal/templates/assets/harness/specs/README.md`, says: "Past specs keep their place and their text. Renaming a record so that the CLI still reads it changes its file name and its marker, nothing else." Rule 1 of the same file calls a requirements record and a review point-in-time records. `docs/reference/cli.md:206` says earlier evaluations are never rewritten, `.agents/skills/faber-review/SKILL.md:66` tells a reviewer to preserve every prior byte, and `AGENTS.md:78` lists point-in-time records among the rules that are not negotiable. `docs/guides/upgrades.md:96` asks an adopter to rename the file and change its first line.

The working diff changes 63 lines in the 12 records under `specs/2026-12/12-*` and `specs/2026-12/13-*`. At the third evaluation it changed 19 of them: the four markers, the four titles and eleven header lines that name the renamed file. The other 44 arrived since: 11 lines of requirements, 10 lines of plans, five of them dated evidence, and 23 lines inside earlier evaluations of the four reviews. None of the 44 was needed. I rebuilt the four specs from `d96b230` with only the rename and the marker, and this build read all twelve records as `recognized`.

The rewrite makes the records say things that were not so on their dates. In `specs/2026-12/12-consistent-artifact-commands/review.md:24`, the evaluation of "Consistency diff A" now states that `TestRecordsJoinTheSpecAcrossDays` and `TestSharedSlugNeedsTheFullID` cover current names. In `d96b230` those tests are `TestCrossDayArtifactIdentity` and `TestAmbiguousCreationRequiresDateOrID`, and the two new names first exist in this working diff. Line 33 of that review locates a finding at `internal/spec/spec.go:167-175`, a file that the reviewed revision did not have, and reports that `requirements new short --dry-run` exited 64, where the reviewer had run `spec new short --dry-run`. `faber requirements new` did not exist before 2026-12-14. By the workflow's own rule a review is the text of someone who did not write the code, and here the implementing side has edited four of them. Elsewhere the same records still cite what is gone, such as `.agents/skills/faber-preview/scripts/check-preview.sh:38-57` at `specs/2026-12/12-executable-engineering-workflow/review.md:53`, which is what a point-in-time record is expected to do.

The implementer reports that the owner decided today to rewrite everything. That decision is in no record. NFR-03 limits the vocabulary to code, skills and living documentation, and section 8 of the requirements names no earlier record among the impacts. I rank this major because the release ships a rule that its own commit breaks, and because the text that changed is evidence. No behavior of the binary depends on it.

Make the tree say one thing. The smaller remedy is to bring the four specs back to the file name, the marker and the header lines that name the file, which is what rule 7 and the upgrade guide ask of an adopter and what this build reads as `recognized`. If the owner keeps the rewrite, rule 7 has to allow it in both copies, and each rewritten record needs a dated note that its terms and its citations were updated on 2026-12-14, so that nobody reads a later name as what the reviewer saw.

#### Criteria

- **Passed** AC-01: `TestSpecIsCreatedOnce` and `TestSpecFlow` passed. `faber spec new expire-stale-reservations` exited 1 and named `2026-12/13-expire-stale-reservations`, with no date and with `--date 2026-12-13`, and the hash of the tree was the same before and after. `--date 2026-12-14` started a second spec.
- **Passed** AC-02: `TestRecordsNeedAnExistingSpec` passed. `requirements new`, `research new`, `plan new` and `review new expire-stale-reservation` each exited 1 with "no spec matches". `faber status` printed the same text before and after, and `specs/2026-12/` held the same directories.
- **Passed** AC-03: `TestRequirementsJoinASpecThatHasNone` passed. On a spec that held only research, `faber plan new` answered "has no requirements yet. Draft them with `faber requirements new 2026-12/01-compare-queue-backends`". That command with `--compact` wrote a draft whose track line reads "standard (compact)", and a second run exited 1 with "already exists".
- **Passed** AC-04: `TestOneWordPerRecord`, `TestArtifactGrammar` and `TestShippedSkillOperations` passed. For each of the four words the build has the skill directory, the record key in `faber status --json` and a command group whose `new`, `list`, `show` and `check` each print their own help. `faber spec list`, `faber spec show`, `faber spec check` and `faber initiative new` exited 64.
- **Passed** AC-05: `TestUpdateRemovesWhatTheHarnessNoLongerShips`, `TestUpdateNamesWhatItRemoves` and `TestFileChangedAfterPlanning` passed. With a retired skill recorded in the manifest, the preview printed `Would remove` and the update printed `Removed .agents/skills/faber-retired/SKILL.md`. For an edited copy the update printed `Conflict`, exited 1 and left the hash of the tree unchanged, and `--force` removed it.
- **Passed** AC-06: `TestUpdateNeverRemovesAFileOfTheProject`, `TestManagedNamespace` and `TestCheckRefusesAManifestThatClaimsProjectFiles` passed. With `src/main.go`, `AGENTS.md` and a team skill listed in the manifest, `check`, `update`, `update --force`, `update --dry-run`, `status`, `spec new`, `requirements list`, `config show` and `init` each exited 1 with "outside the files Faber installs", and the hash of the tree was unchanged. `faber version` and `faber work` do not read the manifest.
- **Passed** AC-07: `TestCheckAcceptsAHarnessFromAnEarlierRelease`, `TestCheckHoldsAReleaseToItsOwnManifest` and `TestSameRelease` passed. An intact harness from the published 0.1.0 binary exited 0 with 6 passed, "managed files to update: 11" and the hint. A 0.2.0 harness with `faber-review/` deleted together with its manifest line exited 1 from builds stamped `0.2.0`, `v0.2.0` and `0.2.0+local`, and a `v0.2.0` harness failed the `0.2.0` build the same way.
- **Passed** AC-08: I adopted a repository with the published 0.1.0 binary and gave it the three records of `2026-12/12-consistent-artifact-commands` as they are in `d96b230`, which 0.1.0 read as recognized. The 0.2.0 build's check passed before the update. The update printed `Removed .agents/skills/faber-specify/SKILL.md` and "Applied 12 changes.", and left one dangling link. The link block left 8 links and none dangling. The rename and the marker returned the requirements, the plan and the review to `recognized`, and the check passed with "11 managed files verified".

#### Checks

**Revision.** Working diff D on d96b230.

One major finding is open, and it is new. The code and the living documentation of this change meet all eight criteria, and the two minor findings of the third evaluation are closed. Since that evaluation, though, the working diff also rewrites the prose, the dated evidence and the review findings of four earlier specs, which the rule that this change ships says never to do (REV-019). No blocker is open. Two minor findings stay open (REV-012 and REV-016). The approval of the third evaluation stood for diff C, which did not contain the rewrite.

This is my fourth pass, over the working tree as it stood before I wrote this record: 111 status entries, and `git diff HEAD --shortstat` gave 112 files changed, 2323 insertions and 1020 deletions. The spec now exists. Its requirements and its plan were written after the code and after my first three reports, so the criteria describe a change that already existed, and several of them restate my earlier findings. I traced every one against a behavior I ran, but they are not a bar that was set before the work.

Since diff C the code changed in two places: the new `manifest.SameRelease` in `internal/manifest/version.go`, and its use at `internal/audit/checker.go:103`. Two test files changed with it, and so did two pages under `docs/`, ten records of earlier specs and the two new records of this spec.

**Requirements and correctness.** I ran the scenario of each criterion with a build of this tree stamped 0.2.0 and with the published 0.1.0 binary, and the lines below give the results. For NFR-01, the manifest has one reader, `manifest.ReadFromRoot`, called at `internal/cli/operations.go:41`, `internal/updater/run.go:86,234` and `internal/audit/checker.go:93,372`, and it refuses a path outside the files Faber installs. For NFR-02, `faber initiative new`, `faber spec list`, `faber spec show` and `faber spec check` exit 64, and no command declares an alias or a hidden form. For NFR-03, a search for "initiative", `faber-specify`, "specify", "specification" and `spec.md` outside `specs/` and `CHANGELOG.md` finds only the upgrade guide, two troubleshooting rows, ADR 0008, which is the decision record of the rename, and `docs/getting-started/comparison.md:51`, where `spec.md` is the file of another tool. The context that the requirements cite holds. `NewDraft` is at `internal/initiative/initiative.go:50` in `d96b230`, the updater of that commit has no removal, the changelog dates 0.1.0 on 2026-12-14, and the published 0.1.0 binary does start a second unit for `research new expire-stale-reservation`.

**Architecture and security.** `golangci-lint run ./...` reported 0 issues, depguard included. `SameRelease` sits in `internal/manifest`, which `internal/audit` already imports. It is false when either side is a development build, and `docs/reference/checks.md` now says where such a build falls.

**Test quality.** `go test -race -shuffle=on -count=1 ./...` passed in 13 packages. In the copy, `make ci-fast` passed with 91.1% coverage against the gate of 75%, and `make test-upgrade` passed. The 22 tests that the plan and this review name each passed through `scripts/go-test-nonempty.sh` with one top-level pass event. Nine mutants were killed, and the five that the plan lists are among them: the gate never exact, exact for any release, exact for a development build, versions compared as strings in `SameRelease`, the same in the checker alone, zero skills accepted, the verified count swapped, the planning guard dropped, and the namespace check dropped. With the gate exact for any release, both tests of M03.VAL01 fail, as the plan says.

**Documentation and operation.** `TestDocsReferences`, `TestDocsSidebar`, `TestDocumentedWorkflow`, `TestSkillsCanonicalSync` and `TestHarnessPortableText` passed. The walk through the documented upgrade printed what `docs/guides/upgrades.md` shows. The twelve records of the four earlier specs and the two other records of this spec are `recognized`, and each of the 64 test names that those fourteen records cite exists in the tree. REV-019 is about how the earlier ones came to cite them.

**Not verified here.** `make vuln` needs the network, and `go.mod` and `go.sum` are unchanged against `HEAD`. The three browser checks of M04.CLOSE01 need the documentation server, and I started none.  The release has to come out as 0.2.0, which `release-please-config.json` grants only to a commit marked as breaking, and the owner has confirmed the marker. An approval here would cover integration and not publication. The plan keeps three boxes open, M04.CLOSE01 and the two of section 6, which is right until those checks have run.

**Recommended next steps.** To close this evaluation, settle REV-019 one way and make the files agree, then ask for a re-evaluation. REV-012 and REV-016 do not hold integration.

### EVAL-005

**The rule now allows the dated renames in the earlier specs**

- **Verdict** approved
- **Reviewed** 2026-12-14 on d96b230, uncommitted
- **Limit** Remote CI, the release as 0.2.0 from a commit marked as breaking, and the installation of the published binary are later phases.

#### Findings

- **Partial** [REV-012](#rev-012): `docs/getting-started/comparison.md` is not among the nineteen files that changed. The three rows keep the general sense of "spec". It is cosmetic.
- **Open** [REV-016](#rev-016): `docs/workflow/harness.md` is not among the nineteen files that changed, and the owner left the block as it is.
- **Resolved** [REV-019](#rev-019): Rule 7 in both copies now allows the update and bounds it to names under a dated note. The twelve records carry that note, and their 43 distinct replacements are names only. The two commands that the first pass had turned into `requirements new` are back as `spec new`. NFR-04, section 8 and section 10 of the requirements record the decision, and M04.TASK02 has an evidence line that I reproduced.

##### REV-020

**One sentence still calls a record frozen**

- **Severity** minor

`docs/project/documentation.md:29` says: "A record is frozen at the moment it was written, and the documentation has to stay true." Rule 7 now lets a team carry a renamed term through older records, and twelve records of this repository changed on 2026-12-14 under that rule. The sentence is older than this change, and it is the only place I found that still states the principle more strongly than the rule does. Its point is that documentation must not lean on a record, and that point does not need the word. Say what stays instead, for example that a record keeps the decisions and the results of its day.

#### Criteria

- **Passed** AC-01: `faber spec new expire-stale-reservations` exited 1 and named `2026-12/13-expire-stale-reservations`, with no date and with `--date 2026-12-13`, and the hash of the tree did not change. `--date 2026-12-14` started a second spec. `TestSpecIsCreatedOnce` and `TestSpecFlow` passed within the suite.
- **Passed** AC-02: `requirements new`, `research new`, `plan new` and `review new expire-stale-reservation` each exited 1 with "no spec matches". The text of `faber status` and the list of directories under `specs/` were the same before and after. `TestRecordsNeedAnExistingSpec` passed within the suite.
- **Passed** AC-03: On a spec that held only research, `faber plan new` named `faber requirements new 2026-12/01-compare-queue-backends`. That command with `--compact` wrote a draft whose track line reads "standard (compact)", and a second run exited 1 with "already exists". `TestRequirementsJoinASpecThatHasNone` passed within the suite.
- **Passed** AC-04: `TestOneWordPerRecord` and `TestShippedSkillOperations` passed through the non-empty runner. For each of the four words the build has the skill directory, the record key in `faber status --json` and a command group whose `new`, `list`, `show` and `check` each print their own help. `faber spec list`, `faber spec show`, `faber spec check` and `faber initiative new` exited 64.
- **Passed** AC-05: With a retired skill recorded in the manifest, the preview printed `Would remove` and the update printed `Removed .agents/skills/faber-retired/SKILL.md`. For an edited copy the update printed `Conflict`, exited 1 and left the hash of the tree unchanged, and `--force` removed it. `make test-upgrade` passed.
- **Passed** AC-06: With `src/main.go`, `AGENTS.md` and a team skill listed in the manifest, `check`, `update`, `update --dry-run`, `update --force`, `status`, `spec new`, `requirements list`, `config show` and `init` each exited 1 with "outside the files Faber installs", and the hash of the tree was unchanged. `TestManagedNamespace` passed through the non-empty runner.
- **Passed** AC-07: An intact harness from the published 0.1.0 binary exited 0 with 6 passed, "managed files to update: 11" and the hint. A 0.2.0 harness passed intact and, with `faber-review/` deleted together with its manifest line, exited 1 from the builds stamped `0.2.0` and `v0.2.0`. `TestCheckAcceptsAHarnessFromAnEarlierRelease` and `TestCheckHoldsAReleaseToItsOwnManifest` passed through the non-empty runner.
- **Passed** AC-08: In a repository adopted with the published 0.1.0 binary, holding the three records of `2026-12/12-consistent-artifact-commands` as they are in `d96b230`, the 0.2.0 build's check passed before the update. The update printed `Removed .agents/skills/faber-specify/SKILL.md` and "Applied 12 changes.", and left one dangling link. The link block left 8 links and none dangling. The rename and the marker returned the requirements, the plan and the review to `recognized`, and the check passed with "11 managed files verified". The `specs/README.md` that the update installed carries the new rule 7.

#### Checks

**Revision.** Working diff E on d96b230.

No blocker and no major finding is open. REV-019 is closed the second way. Rule 7 now allows a renamed term to be carried through older records, each of the twelve records says in its header that this was done on 2026-12-14, and the requirements record the decision with my objection beside it. I read the twelve records against `d96b230` word by word and found names and nothing else. One sentence of the documentation still says more than the rule does (REV-020). Three minor findings are open and none of them holds integration.

This is my fifth pass. The working tree had 111 status entries, and `git diff HEAD --shortstat` gave 112 files changed, 2335 insertions and 1020 deletions. That is twelve insertions more than diff D, the twelve notes. Nineteen files changed since my fourth pass and no Go file is among them: the two copies of `specs/README.md`, `.faber.json`, the twelve earlier records, the requirements and the plan of this spec, `docs/guides/upgrades.md` and ADR 0008. I worked in a copy outside the repository again, identical to the checkout by `diff -rq` before and after the runs.

The implementer reports that it had put the question to the owner before my fourth pass, with rename and marker only as its recommendation, and that the owner chose one vocabulary across the repository. That choice is the owner's to make. What I asked for was a tree that says one thing and a reader who cannot take a later name for what was typed that day, and I judged the result against that.

**What changed in the twelve records.** Against `d96b230` they differ in 63 lines besides the twelve notes. `git diff --word-diff` reduces those lines to 43 distinct replacements in 74 places, and I read each one in its sentence. Every one is a name: the unit, the record, its marker and its header label, the package `internal/initiative` and nine locations in it that are now under `internal/spec`, six tests, and the commands `spec show` and `spec check`, which are now `requirements show` and `requirements check`. No verdict, result, date, count or line number changed. Each of the six tests is the same test under its new name, renamed in this working diff, and every test name that the fourteen records other than this one cite exists in the tree. `spec new` stands as the reviewers typed it, at `specs/2026-12/12-consistent-artifact-commands/review.md:34` and on three lines of `specs/2026-12/12-verified-harness-adoption/review.md`. That is right, because the command kept its name. I found no name that misstates what was run. A reader should still know two things, and the note covers both. A citation such as `internal/spec/spec.go:167-175` joins the file name of today to the line numbers of that day. A current test name leads to the body that the test has today, and this change edited some of those bodies. What ran on the day is in Git at `d96b230`, under the earlier names.

**The note.** Every record has one line at the end of its header. It gives the date and the spec that made the update, says that commands, files and tests carry their current names, and says that decisions, results, dates and line numbers are as first written. The review format ignores the line, and all twelve records are `recognized`. The note does not list the earlier names, and I do not ask for that. It tells the reader that a name in the text may be later than the text, which is what was missing.

**Whether the tree says one thing.** Rule 7 is identical in `specs/README.md` and in the copy that the release ships, and what it allows is what was done: names only, with a dated note in the header of each record touched. `docs/guides/upgrades.md:105` and the fourth consequence of ADR 0008 say the same to an adopter. The sentences about `faber review reassess` at `docs/reference/cli.md:206`, in the help of the command and in `docs/workflow/review.md` describe the command, which still never rewrites an evaluation. The line in the review skill binds a reviewer who appends an evaluation. `AGENTS.md:78` and rule 1 speak of the state that a record captures, and that state is intact. `README.md:32` says that findings and verdicts are never rewritten. By the line that rule 7 now draws it holds, because no finding, severity, disposition or verdict changed. The one sentence left over is REV-020. No check enforces "names only", just as none enforced the earlier wording. The bound rests on review, and for these twelve records this is that review.

**The records of this spec.** NFR-04 states what was done and no more. It has no acceptance criterion, and I see none that a test could hold, since it describes one edit. The evidence line of M04.TASK02 is how it is verified, and I reproduced that line: 63 lines, 43 distinct replacements, one note per record, twelve records `recognized`, no retired word in them, rule 7 the same in both copies, and `TestSkillsCanonicalSync`, `TestHarnessPortableText` and `make docs-check` passing. Section 10 of the requirements records the decision, my objection and the answer to it.

**What I ran.** In the copy, `go test -race -shuffle=on -count=1 ./...` passed in 13 packages, `golangci-lint run ./...` reported 0 issues, `make ci-fast` passed with 91.1% coverage, and `make test-upgrade` passed. Ten named tests passed through `scripts/go-test-nonempty.sh`. Four mutants were killed again: the gate never exact, the gate exact for any release, the namespace check dropped, which fails four tests as the plan says, and versions compared as strings. The guide that the release ships changed, so I replayed one scenario per criterion with a build of this tree stamped 0.2.0 and with the published 0.1.0 binary. `./bin/faber check` on this repository reports 6 passed and 11 managed files verified.

**Not verified here.** `make vuln` needs the network, and `go.mod` and `go.sum` are unchanged against `HEAD`. I started no server, so the three browser checks of M04.CLOSE01 are the implementer's, who reports running them and `make ci-full` on this tree. The two pages that changed since diff D gained one sentence each.  This approval covers integration and not publication. The plan keeps M04.CLOSE01 and the two boxes of section 6 open, and they should stay open until those runs are recorded.

**Recommended next steps.** Nothing has to change before integration. REV-020 is one clause, REV-012 is cosmetic, and REV-016 stays by the owner's decision.

### EVAL-006

**The three open findings are resolved, and one suggestion is new**

- **Verdict** approved
- **Reviewed** 2026-12-14 on d96b230, uncommitted
- **Limit** I did not run the block with the find of macOS or BSD.
- **Limit** Remote CI, the release as 0.2.0 from a commit marked as breaking, and the installation of the published binary are later phases.

#### Findings

- **Resolved** [REV-012](#rev-012): Lines 11, 16 and 23 of `docs/getting-started/comparison.md` no longer use "spec" for the document, and each new label is true of all five tools under the marks that the row keeps. This was the last of the five places.
- **Resolved** [REV-016](#rev-016): The block now removes only links and creates a link only where nothing exists. A real directory under `.claude/skills/` stays untouched and nothing is nested in it, and the page says so.
- **Resolved** [REV-020](#rev-020): `docs/project/documentation.md:29` now says what a record keeps, in the words of rule 7, and no other sentence calls a record frozen.

##### REV-021

**The link block links a directory that holds no skill**

- **Severity** suggestion

The loop of the block at `docs/workflow/harness.md:40` takes every path that matches `.agents/skills/faber-*`. Two layouts show it. `docs/guides/upgrades.md:78` says that a team file in the directory of a retired skill stays, and the directory with it. With a `NOTES.md` in `.agents/skills/faber-specify/`, the update removed `SKILL.md`, and the block then created `.claude/skills/faber-specify` again, for nine links where the page promises "the current ones". In a project with no Faber skill the pattern matches nothing, and the block creates a dangling link named `faber-*`. The loop line is as old as the block, and I had not tried either layout in my earlier passes. I expect no harm to an agent from either, but did not verify that. One line at the top of the loop closes both, `[ -f "$skill/SKILL.md" ] || continue`. I ran the nine layouts with it, and only these two results changed, to eight links and to none.

#### Criteria

- **Passed** AC-01: `faber spec new expire-stale-reservations` exited 1 and named `2026-12/13-expire-stale-reservations`, with no date and with `--date 2026-12-13`, and the hash of the tree did not change. `--date 2026-12-14` started a second spec. `TestSpecIsCreatedOnce` and `TestSpecFlow` passed through the non-empty runner.
- **Passed** AC-02: `requirements new`, `research new`, `plan new` and `review new expire-stale-reservation` each exited 1 with "no spec matches", and the text of `faber status` and the directories under `specs/` were the same before and after. `TestRecordsNeedAnExistingSpec` passed through the non-empty runner.
- **Passed** AC-03: On a spec that held only research, `faber plan new` named `faber requirements new 2026-12/01-compare-queue-backends`. That command with `--compact` wrote a draft whose track line reads "standard (compact)", and a second run exited 1 with "already exists". `TestRequirementsJoinASpecThatHasNone` passed through the non-empty runner.
- **Passed** AC-04: For each of the four words the build has the skill directory, the record key in `faber status --json` and a command group with `new`, `list`, `show` and `check`. `faber spec list`, `faber spec show`, `faber spec check` and `faber initiative new` exited 64. `TestOneWordPerRecord` and `TestShippedSkillOperations` passed through the non-empty runner.
- **Passed** AC-05: With a retired skill recorded in the manifest, the preview printed `Would remove` and the update printed `Removed .agents/skills/faber-retired/SKILL.md`. For an edited copy the update printed `Conflict`, exited 1 and left the hash of the tree unchanged, and `--force` removed it. `TestUpdateNamesWhatItRemoves` and `make test-upgrade` passed.
- **Passed** AC-06: With `src/main.go`, `AGENTS.md` and a team skill listed in the manifest, `check`, `update`, `update --dry-run`, `update --force`, `status`, `spec new`, `requirements list`, `config show` and `init` each exited 1 with "outside the files Faber installs", and the hash of the tree was unchanged. `TestManagedNamespace` and `TestUpdateNeverRemovesAFileOfTheProject` passed through the non-empty runner.
- **Passed** AC-07: An intact harness from the published 0.1.0 binary exited 0 with 6 passed, "managed files to update: 11" and the hint. A 0.2.0 harness with `faber-review/` deleted together with its manifest line exited 1 from the builds stamped `0.2.0` and `v0.2.0`. `TestCheckAcceptsAHarnessFromAnEarlierRelease` and `TestCheckHoldsAReleaseToItsOwnManifest` passed through the non-empty runner.
- **Passed** AC-08: In a repository adopted with the published 0.1.0 binary, holding the three records of `2026-12/12-consistent-artifact-commands` as they are in `d96b230`, the check of the 0.2.0 build passed before the update. The update printed `Removed .agents/skills/faber-specify/SKILL.md` and "Applied 12 changes.", and left one dangling link. The block of the page as it now stands left 8 links and none dangling. The rename and the marker returned the requirements, the plan and the review to `recognized`, and the check passed with "11 managed files verified".

#### Checks

**Revision.** Working diff F on d96b230.

The three minor findings that the fifth evaluation left open are closed, and none of them only moved. No blocker, major or minor finding is open. One suggestion is new (REV-021). It concerns two layouts that I had not tested before, and it does not hold integration.

This is my sixth pass and a short one. I compared a hash of every file of the checkout with the list from the end of my fifth pass. Three files changed and nothing else: `docs/project/documentation.md`, `docs/getting-started/comparison.md` and `docs/workflow/harness.md`. No Go file, skill, harness file or record of an earlier spec is among them. `git diff HEAD --shortstat` gives 112 files changed, 2341 insertions and 1025 deletions. I worked in a fresh copy outside the repository, identical to the checkout by `diff -rq` before and after the runs.

**A correction to the earlier evaluations.** The fourth and fifth evaluations say that the owner left the link block as it was. The implementer has told me since that this had been its own call and not a decision of the owner. An evaluation is not rewritten, so those sentences stand as written and this paragraph corrects them.

**The sentence about records.** `docs/project/documentation.md:29` now reads: "A record keeps the decisions and the results of its day, and the documentation has to stay true." That is what rule 7 says a record keeps. I searched the documentation, the README, the skills, both copies of `specs/README.md` and the help text again. No sentence calls a record frozen, and the statements that I judged consistent in the fifth evaluation are unchanged.

**The comparison rows.** Lines 11, 16 and 23 now read "Write requirements and tasks in Markdown", "Validate document structure via CLI" and "Review the code against the requirements". The marks did not change, so I checked each label against each of the five tools. For Faber I used this tree. For the other four I had the public pages that the page cites read on 2026-12-14 through a fetch tool, and the quotations below are as that tool returned them.

Line 11 holds for all five. Each writes what must be true and a list of tasks in Markdown: `requirements.md` and `plan.md` in Faber, `spec.md` and `tasks.md` in Spec Kit, the spec deltas and `tasks.md` of a change in OpenSpec, the design doc and the plan in Superpowers, `requirements.md` and `tasks.md` in Kiro. The table lower on the page names the same files under "What must be true is written in".

Line 16 holds. Faber has `requirements check`, `plan check` and `review check`, and OpenSpec has `openspec validate`, which "Checks changes and specs for structural issues." The pages of Superpowers and Kiro name no terminal command that validates a document. Spec Kit has one command that validates a file, `specify workflow overlay add`, and the file is a YAML overlay of a workflow. That is configuration and not a document of the feature workflow, so the wider word "document" does not turn the dash of Spec Kit into a mark.

Line 23 holds. The Faber review skill audits the diff against `requirements.md`. The Spec Kit quickstart has a step that "Checks the codebase against the spec, plan, and tasks." OpenSpec has a verify skill outside its core set, which matches "Optional". Superpowers reviews each task for "spec compliance". Kiro does it when asked through `#spec`, which matches "On request".

In the matrix "spec" now names a document only on line 15, "Merge requirement deltas into a living spec". OpenSpec alone has a mark there and the word is its own. The OpenSpec note on line 38 sets "the current spec" beside "A Faber spec" on purpose. I do not count either as a leftover. `scripts/test-comparison.sh` reads no label. It does fail on a table wider than a 1280 px window, and the new labels have 40, 35 and 40 characters where the longest label already in the table has 43.

**The link block.** I took the block from the page as it stands and ran it with GNU find 4.11 under `bash`, `bash -euo pipefail` and `sh`, in nine layouts made with a build of this tree stamped 0.2.0 and with the published 0.1.0 binary. Every run exited 0.

A stale link: in a project adopted with 0.1.0 and linked, the update left `faber-specify` dangling and no link for `faber-requirements`. The block left eight links, none dangling, and each resolves to a `SKILL.md`.

A current link: it is dropped and created again with the same target, and a second run leaves the same listing. In a copy of this repository the listing of `.claude/skills` is the same before the block, after it and after `make skills-link`.

A real directory: `.claude/skills/faber-review/` stays with its content and nothing is nested in it, which is the case of REV-016. A real directory named after a retired skill stays too, as the new sentence says. When `.claude/skills` is itself a link to `.agents/skills`, nothing under `.agents` changes. The earlier block, run in the same layout, put a link inside each of the eight skill directories.

A link that is not a Faber skill: a link under any other name stays, dangling or not, and so does a regular file under the `faber-` prefix. A link under the prefix that points somewhere else is dropped and not created again, unless `.agents/skills/` holds a directory of that name, in which case the new link points there. The ownership table on the same page gives the prefix to Faber, so I accept this. A team that keeps a link of its own under that prefix loses it.

`docs/guides/upgrades.md:78`, `docs/guides/troubleshooting.md:31` and `README.md:158` still describe the block correctly, and the heading that they link to is unchanged. No test runs the block, so this lab is the evidence for it.

**What I ran.** In the copy, `make ci-fast` passed with 0 lint issues and 91.1% coverage. It includes `make docs-check`, where `TestDocsSidebar`, `TestDocsReferences` and `TestDocumentedWorkflow` each passed through the non-empty runner. `TestSkillsCanonicalSync`, `TestHarnessPortableText`, `TestDocsAssetsSync` and the eleven tests that the criteria below name passed the same way, and `make test-upgrade` passed. I rebuilt the builds stamped `0.2.0` and `v0.2.0` from the copy and replayed one scenario per criterion, with the link step now running the block of the page. The output matches the fifth pass line by line, apart from the hashes of the trees. `./bin/faber check` on this repository reports 6 passed and 11 managed files verified. I did not repeat the four mutants, because no Go file changed.

**The split into commits.** The implementer keeps a second worktree with the first two of three planned commits and asked, as an option, whether the rest of this diff is vocabulary. I compared the tree of `7ff1438` with this checkout under `internal` and `scripts`. `scripts` is identical. In the packages of the check, the manifest, the update, the portal and the contract tests the rest is names only: one fixture file name, the language helpers that moved to `internal/lang`, and one skill name in a list. `internal/audit/export_test.go` is byte-identical and shows as deleted in `git diff` only because it is untracked here. No check rule and no removal code is left for the third commit. The rest is more than names, though. In `internal/cli` and `internal/spec` it carries the command behaviour of the first four criteria, together with the two package moves, and in the harness templates it carries the renamed skill and the new rule 7. I did not build or test either commit on its own.

**Not verified here.** `make vuln` needs the network. I started no server, so the three browser checks of M04.CLOSE01 are the implementer's, who reports running them and `make ci-full` on this tree. I did not run the block with the find of macOS or BSD. I did not check how an agent treats a linked directory that holds no `SKILL.md`. For the four other tools I rely on what the fetch tool returned from their public pages on one day, some of them at the main branch and not at the versions that the page cites.  The plan keeps M04.CLOSE01 and the two boxes of section 6 open.

**Recommended next steps.** Nothing has to change before integration. REV-021 is optional: take the line, or leave the block as it is.

### EVAL-007

**The last suggestion is resolved, and nothing is open**

- **Verdict** approved
- **Reviewed** 2026-12-14 on d96b230, uncommitted
- **Limit** I ran the block under `bash` with GNU find only.
- **Limit** Remote CI, the release as 0.2.0 from a commit marked as breaking, and the installation of the published binary are later phases.

#### Findings

- **Resolved** [REV-021](#rev-021): The loop now skips a path that holds no `SKILL.md`. A retired skill directory that a team file keeps is no longer linked, a project with no Faber skill gets no link, and the other seven layouts give the same result as before.

#### Criteria

- **Passed** AC-01: `faber spec new expire-stale-reservations` exited 1 and named `2026-12/13-expire-stale-reservations`, with no date and with `--date 2026-12-13`, and the hash of the tree did not change. `--date 2026-12-14` started a second spec. `TestSpecIsCreatedOnce` and `TestSpecFlow` passed through the non-empty runner.
- **Passed** AC-02: `requirements new`, `research new`, `plan new` and `review new expire-stale-reservation` each exited 1 with "no spec matches", and the text of `faber status` and the directories under `specs/` were the same before and after. `TestRecordsNeedAnExistingSpec` passed through the non-empty runner.
- **Passed** AC-03: On a spec that held only research, `faber plan new` named `faber requirements new 2026-12/01-compare-queue-backends`. That command with `--compact` wrote a draft whose track line reads "standard (compact)", and a second run exited 1 with "already exists". `TestRequirementsJoinASpecThatHasNone` passed through the non-empty runner.
- **Passed** AC-04: For each of the four words the build has the skill directory, the record key in `faber status --json` and a command group with `new`, `list`, `show` and `check`. `faber spec list`, `faber spec show`, `faber spec check` and `faber initiative new` exited 64. `TestOneWordPerRecord` and `TestShippedSkillOperations` passed through the non-empty runner.
- **Passed** AC-05: With a retired skill recorded in the manifest, the preview printed `Would remove` and the update printed `Removed .agents/skills/faber-retired/SKILL.md`. For an edited copy the update printed `Conflict`, exited 1 and left the hash of the tree unchanged, and `--force` removed it. `TestUpdateNamesWhatItRemoves` and `make test-upgrade` passed.
- **Passed** AC-06: With `src/main.go`, `AGENTS.md` and a team skill listed in the manifest, `check`, `update`, `update --dry-run`, `update --force`, `status`, `spec new`, `requirements list`, `config show` and `init` each exited 1 with "outside the files Faber installs", and the hash of the tree was unchanged. `TestManagedNamespace` and `TestUpdateNeverRemovesAFileOfTheProject` passed through the non-empty runner.
- **Passed** AC-07: An intact harness from the published 0.1.0 binary exited 0 with 6 passed, "managed files to update: 11" and the hint. A 0.2.0 harness with `faber-review/` deleted together with its manifest line exited 1 from the builds stamped `0.2.0` and `v0.2.0`. `TestCheckAcceptsAHarnessFromAnEarlierRelease` and `TestCheckHoldsAReleaseToItsOwnManifest` passed through the non-empty runner.
- **Passed** AC-08: In a repository adopted with the published 0.1.0 binary, holding the three records of `2026-12/12-consistent-artifact-commands` as they are in `d96b230`, the check of the 0.2.0 build passed before the update. The update printed `Removed .agents/skills/faber-specify/SKILL.md` and "Applied 12 changes.", and left one dangling link. The block of the page, with its new line, left 8 links and none dangling. The rename and the marker returned the requirements, the plan and the review to `recognized`, and the check passed with "11 managed files verified".

#### Checks

**Revision.** Working diff G on d96b230.

Nothing is open. REV-021 is closed with the line that I had suggested, all eight criteria pass, and no finding of any severity is left open in this record.

This is my seventh pass. I compared a hash of every file of the checkout with the list from the end of my sixth pass. One file changed, `docs/workflow/harness.md`, by one added line: `[ -f "$skill/SKILL.md" ] || continue`, now line 41 and the first line of the loop. `git diff HEAD --shortstat` gives 112 files changed, 2342 insertions and 1025 deletions, one insertion more than diff F. I worked in a fresh copy outside the repository, identical to the checkout by `diff -rq` before and after the runs.

**The block.** I took lines 38 to 44 of the page byte for byte and ran the nine layouts of the sixth evaluation again, with GNU find 4.11 and the same two binaries. In the two layouts of REV-021 the block now behaves. With a `NOTES.md` in `.agents/skills/faber-specify/`, the update removed `SKILL.md` and the block left eight links and none named `faber-specify`. In a project with no Faber skill the block created `.claude/skills` and left it empty. In the other seven layouts the output is the same, line by line, as with the block of diff F. Every run exited 0, and the two layouts where the loop skips a path also exited 0 under `bash -euo pipefail` and under `sh`. In a copy of this repository the listing of `.claude/skills` is the same before and after the block. The sentence after the block did not change and now holds in all nine layouts.

**What I ran.** In the copy, `make ci-fast` passed with 0 lint issues and 91.1% coverage. It includes `make docs-check`, where `TestDocsSidebar`, `TestDocsReferences` and `TestDocumentedWorkflow` each passed through the non-empty runner. `TestSkillsCanonicalSync`, `TestHarnessPortableText`, `TestDocsAssetsSync` and the eleven tests that the criteria below name passed the same way, and `make test-upgrade` passed. The builds stamped `0.2.0` and `v0.2.0`, rebuilt from the copy, are byte-identical to those of the sixth pass, so nothing that the binary embeds changed. I replayed one scenario per criterion with them, and the link step ran the block of the page. The output matches the sixth pass line by line, apart from the hashes of the trees. `./bin/faber check` on this repository reports 6 passed and 11 managed files verified.

**Not verified here.** `make vuln` needs the network. I started no server, so the three browser checks of M04.CLOSE01 are the implementer's, who reports running them and `make ci-full` on this tree. I ran the block under `bash` with GNU find only. zsh, the default shell of macOS, and the find of macOS or BSD are not on this machine. I expect the block to work there, since it uses nothing that those lack, but I did not run it. This approval is for the working tree as it stands. I did not review the three planned commits one by one, and the tree of the last one should equal this tree.  The plan keeps M04.CLOSE01 and the two boxes of section 6 open until those runs are recorded.

**Recommended next steps.** Nothing has to change, and nothing is open.
