# ADR 0004 — Verified adoption and workspace ownership

- **Status:** Accepted
- **Date:** 2026-12-12

## 1. Context

Engineers, agents and scripts rely on the exit status of `faber init`. Installing shared files can leave a project with exposed local material. Ignoring a directory cannot protect files already tracked by Git or grant permission to remove its contents.

## 2. Decision

Use one plan for preview and application. `init` prepares a checkout and verifies adoption. `update` evolves the [managed baseline](0002-file-ownership.md). Each successful application must pass the same audit as `check`.

| Resource | Write authority |
|---|---|
| Shared files | Use exclusive creation and compare prior hashes before replacement. Persist the manifest last. |
| Root `.gitignore` | Keep effective rules. During adoption only, create the file or append `/.work/` if the change is unambiguous. Preserve earlier bytes and permissions. |
| [Local workspace](0003-records-and-workspace.md) | Establish ownership with a checkout-local marker when the temporary directory is empty. Recheck ownership and tracking before cleanup. |

Query Git read-only in a checkout. Outside Git, verify the local directive structurally. Allow a new clone to pass independent checks before it has created disposable material.

## 3. Alternatives considered

A separate readiness command would duplicate planning and could disagree with the selected operation. An implicit upgrade on every initialization would let a routine checkout setup change the team's shared workflow. Replacing a team's ignore file could erase unrelated edits.

## 4. Consequences

The ordinary path takes one command. An ambiguous policy, unmanaged temporary files or a Git checkout without a working Git executable can require intervention. A failed batch may leave completed writes, which the CLI reports for inspection before retrying.

[ADR Index](./)
