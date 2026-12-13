# ADR 0004 — Verified adoption and workspace ownership

- **Status:** Accepted
- **Date:** 2026-12-12

## 1. Context

Engineers, agents and scripts rely on the exit status of `faber init`. Installing shared files can leave a project with exposed local material. Ignoring a directory cannot protect files already tracked by Git or grant permission to remove its contents.

## 2. Decision

Use one plan for preview and application. `init` adopts a project once: it installs the shared files, prepares the checkout and verifies the result. `update` evolves the [managed baseline](0002-file-ownership.md), and `work prepare` makes a later checkout ready. Each successful adoption or update must pass the same audit as `check`.

| Resource | Write authority |
|---|---|
| Shared files | Use exclusive creation and compare prior hashes before replacement. Persist the manifest last. |
| Root `.gitignore` | Keep effective rules. When adopting or preparing a checkout, create the file or append `/.work/` if the change is unambiguous. Preserve earlier bytes and permissions. |
| [Local workspace](0003-records-and-workspace.md) | Establish ownership with a checkout-local marker when the temporary directory is empty. Put a lost ignore rule back only around a workspace that carries the marker. Recheck ownership and tracking before cleanup. |

Query Git read-only in a checkout. Outside Git, verify the local directive structurally. Allow a new clone to pass independent checks before it has created disposable material.

## 3. Alternatives considered

A separate readiness command would duplicate planning and could disagree with the selected operation. Letting `init` run again on an adopted project, whether to upgrade it, to change a language or to prepare a clone, would give one command several jobs: a routine checkout setup could change the team's shared workflow, and nobody could tell from the command which job a run performed. Replacing a team's ignore file could erase unrelated edits.

## 4. Consequences

Adoption takes one command, and a later clone takes one more for its local workspace. A second `init` is refused and writes nothing. An ambiguous policy, unmanaged temporary files or a Git checkout without a working Git executable can require intervention. A failed batch may leave completed writes, which the CLI reports for inspection before retrying.

[ADR Index](./)
