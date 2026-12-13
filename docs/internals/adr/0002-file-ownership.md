# ADR 0002 — Ownership and safe updates

- **Status:** Accepted
- **Date:** 2026-12-12

## 1. Context

Teams need to update shared instructions without losing repository-specific guidance. Overwriting a locally edited skill could silently change an agent's authority.

## 2. Decision

Record the installed version, languages and SHA-256 digest of each [managed file](../../reference/manifest.md#managed-files). Check all proposed writes against the recorded baseline, the local file and the incoming content.

| Local state | Action |
|---|---|
| Missing | Create the managed file |
| Matches incoming content | Keep it and refresh the baseline if needed |
| Matches the recorded baseline | Apply the new version |
| Differs from both | Stop the batch and report the conflict |

Confine operations to the selected repository. Reject symlinked destinations. Publish each complete file atomically and write the manifest last.

## 3. Alternatives considered

Replacing entire directories would put custom skills at risk. Guessing ownership from a filename would treat an unrelated file as safe to replace.

## 4. Consequences

A team can preview changes and keep local policy in its own instructions. A known conflict stops the batch before writes. An interrupted batch may leave some files updated. Inspect the diff before [retrying](../../guides/upgrades.md).

[ADR Index](./)
