# The engineering harness

A Go service and a small CLI need different code. Both maintainers want to know whether the documentation test they requested actually ran. The harness is the set of instructions, tools and checks that makes a shared practice repeatable across repositories.

Start with the [failure you can reproduce](/guide/verification.md). A test is renamed, a filter selects nothing and the package still passes. The runner checks that the requested test passed. A person's review still has to ask whether the test would catch the wrong behavior.

## Three jobs, three lifetimes

| Part | When you encounter it | What stays with the team |
|---|---|---|
| Scaffold | `faber new` writes the starting tree once | The application, dependencies, package layout and build |
| Managed harness | `faber init` proposes shared files and `faber update` evolves them | Whether to accept a change and how to integrate it |
| Development lifecycle | A person and an agent decide how to approach a change | The decisions, authorization and evidence for that change |

### What is actually managed?

Faber tracks [13 paths](/reference/manifest.md#managed-files) in `.faber.json`. Eight skill instructions describe the work. Two preview resources support the optional visual review. A named-test runner and a sidebar test make two checks executable. The last file, `specs/README.md`, tells collaborators where records live.

The broader working environment includes **team-owned** `AGENTS.md`, the Makefile, lint rules, CI and documentation. A generated project starts with these connected. An existing repository needs a maintainer to connect the pieces. Put local instructions in `AGENTS.md` so an upgrade can replace the shared skills cleanly.

```mermaid
flowchart TB
  accTitle: From instructions to evidence
  accDescr: Shared skills and local instructions inform a human decision. The project runs shared checks alongside local tests and sends the evidence to independent review.
  S("<b>Shared</b><br/>SDLC skills"):::action --> H{{"<b>Human approval</b><br/>Scope and design"}}:::gate
  L("<b>Local</b><br/>AGENTS.md"):::entry --> H
  H --> P("Implement the plan"):::data
  P --> M("Project Makefile and CI"):::entry
  M --> T("<b>Shared checks</b><br/>Runner · sidebar"):::action
  M --> I("<b>Local checks</b><br/>Lint · tests"):::entry
  T --> R(["Independent review"]):::core
  I --> R
  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px
  classDef action fill:#302d60,stroke:#a6a1ff,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
  classDef data fill:#243448,stroke:#9baec7,color:#f8fafc,stroke-width:1.5px
  classDef gate fill:#513619,stroke:#ffbe52,color:#f8fafc,stroke-width:1.5px
```

The shared skills and checks travel through the manifest. The local files determine what CI actually runs. A reviewer can inspect a test result. Only a person can say which scope and design they approved.

## Follow one improvement into an older repository

1. Start with `faber update . --dry-run --json`. Inspect managed changes, local conflicts and the advice for your Makefile.
2. Suppose the runner changes but the project still calls `go test -run` directly. Applying the upgrade alone leaves the old behavior. [Connect the target](/guide/upgrades.md#wire-the-documentation-test) without dropping other project checks.
3. In a disposable copy, misspell the filter. Require a nonzero exit. Restore the filter, verify a pass, then break a sidebar link to check the assertion itself.

An upgrade with an unresolved conflict stops before writing the batch. Review the local change before retrying. Updating the application architecture is a [separate decision](/application/evolution.md).

## Choose the right evidence

| Question | Check | Blind spot |
|---|---|---|
| Are shared files intact against their recorded hashes? | `faber check .` | Local Make recipes can still bypass the runner. |
| Are forbidden imports rejected? | `make lint` with a compilable violation | Unlisted packages may be unprotected. |
| Did the right test catch the failure? | `make docs-check` with a missing page | Body links and rendering need separate verification in the starter. |
| Did the team approve this change? | Recover the decision and the revision it covered | A file, a checkbox or a successful test cannot supply permission. |

Run the [development lifecycle](/overview/sdlc-model.md) for a change or start with a [conversation you can adapt](/overview/sessions.md). The generated CI runs independently of the Faber binary. [Add the structural audit explicitly](/getting-started/quickstart.md#github-actions-ci-integration) when desired.
