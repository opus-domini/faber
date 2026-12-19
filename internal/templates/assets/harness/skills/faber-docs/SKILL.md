---
name: faber-docs
description: Keeps the repository’s living documentation, examples and decisions in sync with verified product behavior, following the project’s own publishing and validation conventions. Use after a change is verified, when a lasting decision needs an ADR, or when documentation has drifted from the code.
---

# Faber Docs

Distill permanent engineering knowledge from a spec into the repository's living documentation (`docs/`, including ADRs, and `README.md`), ensuring complete parity with current code.

This skill edits **documentation only**; never modify product source code or business-logic tests.

Use the adopted project directory for `<root>`. Note `git status --short`, `git diff` and `git diff --cached` before starting.

## Ground rules

When invoking this skill:

- read the project instructions, the current navigation and ADR catalog, affected source code and the records of the relevant spec;
- write in the language of the page you edit; for a new page or decision, use the `docs-lang` that `faber -C "<root>" config show` prints;
- use the current implementation as the source of truth. Keep living documentation independent of the records in `specs/`;
- follow the existing site structure, navigation and decision catalog. Apply the Docsify conventions below only when the project uses that portal;
- synchronize navigation and decision links with the documentation you change;
- create or update an ADR beside the catalog whenever a structural architectural decision is made;
- run the documented navigation check and preview the affected pages using the team’s own commands;
- do not create commits or pushes without explicit instruction.

For an existing Faber portal, run `faber -C "<root>" docs check --json` and address navigation issues. Preview with `faber -C "<root>" docs serve --port 0`. Use the printed loopback address and stop your server when done. Follow the team's own checks and publishing workflow for its site.

Only when asked to add a portal, inspect `faber -C "<root>" docs init --dry-run --json`. Confirm the proposed starter pages, managed assets and manifest changes are in scope before running `faber -C "<root>" docs init --json`. Preserve existing pages. Stop on conflicts.

## Images and diagrams

- **Text and Mermaid first:** prefer Mermaid diagrams for architecture, workflows, states, and sequences so PR diffs stay reviewable and Git history carries no binaries.
- **Durable images only under `docs/assets/<topic>/`:** when a real screenshot or permanent visual asset is indispensable in living docs, store it under `docs/assets/<topic>/` with a descriptive `kebab-case` filename and optimized size, referenced via relative path.
- **Never from previews:** disposable previews under `.work/tmp/previews/` are never promoted to `docs/`; durable visuals in `docs/assets/<topic>/` come only from the implemented system.

## Mermaid on a Docsify portal

The portal draws every diagram with Mermaid's `base` theme. Do not add `theme: dark` frontmatter to a diagram, because it overrides that theme. Give nodes a semantic `classDef` with a dark fill and light text, which stays legible on the dark portal and in GitHub's light and dark previews:

````markdown
```mermaid
flowchart TD
  A["Component A"]:::entry --> B["Component B"]:::domain

  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc
  classDef domain fill:#10433f,stroke:#3dd9ae,color:#f8fafc
```
````

Reuse the colors the site already uses for the same meaning before adding new ones.

The portal uses Mermaid's built-in layered layout. GitHub can place the same diagram differently. Give each diagram an `accTitle` and an `accDescr`. Inspect the rendered page at laptop width. If the diagram shrinks to fit, shorten the labels or change the flow direction. Check that arrows and group titles stay legible in full screen too.

## Architecture decisions

For a lasting architectural decision on a Faber portal, inspect `faber -C "<root>" adr list --json`. Use a four-digit ID for `<adr>` in `faber -C "<root>" adr show <adr>`. Respect other catalog conventions.

For a new proposal, preview `faber -C "<root>" adr new <slug> --title "<decision>" --dry-run --json` with a short slug and descriptive title. Check the path, assigned ID and catalog before running `faber -C "<root>" adr new <slug> --title "<decision>" --json`. If interrupted, inspect the directory and catalog together. Report an unlisted file and reconcile its intended entry before creating another decision.

Complete the proposed decision. Include constraints, alternatives rejected on evidence, consequences and links to affected decisions. Use `faber -C "<root>" adr check <adr> --json` to check the four sections and catalog metadata. Change the document and catalog status together only after an explicit decision. Keep relative links and use `[ADR Index](./)` for the index. Check navigation with `faber -C "<root>" docs check --json` and inspect the real rendered desktop page.

## Validation

1. Run the project’s documentation check. If none exists, verify every changed link and record the coverage gap.
2. Compare global status, staged and unstaged changes and new files to the starting state to confirm clarity, no nonexistent commands or flags, and no out-of-scope edits. Include any authorized portal manifest change.

## Final response

Summarize the changed pages, verification commands, actual results and any unverified claims. Confirm the documentation-only scope.
