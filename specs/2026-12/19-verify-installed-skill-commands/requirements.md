<!-- faber:requirements v6 -->
# Requirements — verify installed skill commands

> Record · en · `specs/2026-12/19-verify-installed-skill-commands/requirements.md`
> Track: standard (compact)
> Decision: The owner requested implementation of the eight-skill consensus and independent review on 2026-12-19.

## 1. Problem and Scope (Including Out of Scope)

The [editor study](../18-author-requirements-with-agents/research.md) found agents omitting publication guards when a skill described how to construct a command. The follow-up audit reproduced two accepted edits that could not be reconciled even with the original evidence. A fresh clone could also pass the ignore check and then have its temporary directory populated before preparation.

- G-01: Give an agent enough context to select a complete, testable command and recognize when to stop.
- NG-01: Preserve the explicit request gate for editing. Leave authority, adoption criteria and the open study finding with the original spec.

## 2. Requirements (FR / NFR)

- FR-01 (G-01): Check the saved base and recovery report budget before publishing a guarded edit.
- FR-02 (G-01): Give each of the eight installed skills complete calls beside their preconditions, results and recovery decisions. Protect temporary material before creating it.
- FR-03 (G-01): Identify declared rules without a covering criterion and expose actionable session state without requiring a whole history.
- FR-04 (G-01): Check the disposable preview, real source and local resource paths in Go.
- NFR-01: Exercise the instructions delivered by adoption in temporary projects. Keep history, unrelated work and local-only data intact.

## 3. Acceptance Criteria

- AC-01 (FR-01, NFR-01): Recover a published edit

  - Given a complete eligible base and intact evidence with no intervening changes
  - When an edit reaches a size boundary
  - Then it either fails before publication or can be reconciled in full
  - And a missing receipt leaves the effects observable with uncertainty

- AC-02 (FR-02, NFR-01): Exercise distributed commands

  - When the suite installs all eight skills in a disposable project
  - Then it executes their examples with controlled arguments and checks actual outcomes
  - And missing guards, stale state, unprepared workspaces and pending reviews cannot silently pass as completed work

- AC-03 (FR-03): Read the gaps in a spec

  - When a reader checks a valid spec with an unlinked rule and review history
  - Then the rule is identified by ID and line without failing the check
  - And session status distinguishes digests, open work, the last complete verdict and a pending round

- AC-04 (FR-04, NFR-01): Inspect a mockup offline

  - Given an ignored disposable preview
  - When the banner has no real source or a resource is missing, outside the preview tree or remote
  - Then the CLI refuses the file
  - But a self-contained mockup naming an existing source gets a file URL

## 4. Impacts and Risks (Code, Docs, and Open Questions)

- IMP-01: Update the managed instructions, tests, help and guides together.
- IMP-02: A successful structural check cannot authorize an edit.
- IMP-03: Static inspection still needs a visual check.
- IMP-04: No installation, publication or remote changes are part of this work.
