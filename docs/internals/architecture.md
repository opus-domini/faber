# How Faber works

Faber is one Go binary with the skills embedded in it. It reads and writes Markdown and JSON, so the repository it works on can contain any kind of software.

```mermaid
flowchart LR
  accTitle: How shared files reach a repository
  accDescr: Preflight compares the embedded files, recorded hashes and local content. Conflicts stop writes. Applied updates finish with a repository check.
  A["Embedded skills"]:::input --> B["Preflight"]:::action
  C["Recorded hashes"]:::input --> B
  D["Local content"]:::input --> B
  B -->|Conflict| E["Stop before writes"]:::stop
  B -->|Preview| P["Show plan"]:::input
  B -->|Apply| F["Publish files<br/>Manifest last"]:::action
  F --> V["Verify result"]:::action
  classDef input fill:#123650,stroke:#58bff2,color:#f8fafc
  classDef action fill:#10433f,stroke:#3dd9ae,color:#f8fafc
  classDef stop fill:#522137,stroke:#fd8095,color:#f8fafc
```

## Package map

| Location | Responsibility |
|---|---|
| `cmd/faber` and `internal/cli` | Entrypoint, command groups, exit status and JSON |
| `internal/templates` | Embedded skills, records guide and portal assets |
| `internal/updater` and `internal/manifest` | Adoption, hash comparison and version ordering |
| `internal/workspace` and `internal/audit` | Workspace protection, cleanup and shared verification |
| `internal/markdown` | Top-level source lines, numbered sections and structural diagnostics |
| `internal/initiative` | Dated identity, traceability and guarded edits |
| `internal/portal` | Site creation, navigation, decision catalogs, preview checks and local server |
| `internal/safefs` | Confined paths, symlink checks and atomic file replacement |

`depguard` holds one strict allow-list per package, so an import that is not listed fails `make lint`. A new dependency between packages is always a visible edit to `.golangci.yml`.

Preflight rejects known conflicts across the whole batch before the first write. Each managed file is replaced atomically, and the manifest is written last. The `.gitignore` rule is appended, never rewritten. If an I/O failure interrupts a batch, inspect the working diff and repeat the preview before retrying.

The [workflow decision](adr/0005-executable-engineering-workflow.md) explains why the Markdown records are authoritative. The CLI parses top-level Markdown blocks, reports source lines and ignores checklist examples in code blocks.

## Claims and their proofs

Every claim this documentation makes about the mechanics has a test that would fail if it stopped being true.

| Claim | Proof |
|---|---|
| Dated records preserve task references, checked work and prior reviews | `TestPlanTrace`, `TestRecordGuardedBatch` and `TestIndependentReview` (`internal/cli`) |
| Published examples become valid records and expose open client checks | `TestDocumentedWorkflow` (`internal/cli`) |
| Skills call supported commands | `TestShippedSkillOperations` (`internal/cli`) |
| Adoption does not require an application toolchain | `TestIndependentAdoption` (`internal/updater`) |
| Conflicting edits block the batch | `TestUpdateProtectsLocalModificationAndRespectsForce` (`internal/updater`) |
| A blocked plan leaves files intact | `TestOperationReports` (`internal/cli`) |
| Git policy protects prior work | `TestAdoptionGitPolicy` (`internal/workspace`) |
| Managed content matches embedded assets | `TestSkillsCanonicalSync` (`internal/contract`) |
| Concurrent writers cannot replace the same draft | `TestConcurrentCreation` (`internal/initiative`) |
| Existing site content survives portal setup | `TestExistingSite` (`internal/cli`) |
| Cleaning spares private notes and references | `TestWorkClean` (`internal/cli`) |
| CLI reports failures in JSON | `TestHarnessCLI` (`internal/cli`) |
| Commands find the nearest adopted project, and `init` never climbs | `TestNearestProjectSelection` (`internal/cli`) |
| `--json` works before or after the command | `TestOutputFlagOrdering` (`internal/cli`) |
| A preview names every change and writes nothing | `TestPlanWording` (`internal/cli`) |

These tests prove the mechanics. They cannot prove that a handoff works between people. To assess that, [ask a different agent to recover the decision](../workflow/sessions.md#resume-without-guessing) without the original chat.

## Reproduce an upgrade

Run `make test-upgrade`. The exercise builds two versioned binaries, changes a managed file in an isolated repository and tests conflict detection, safe replacement, repeat updates and downgrade refusal.

Next: [Releasing and verification](releasing.md)
