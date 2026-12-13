# Prove a check works

A green result is useful only when you know what would turn it red. Each experiment here breaks something on purpose, in a disposable copy, and watches the check catch it.

```mermaid
flowchart LR
  accTitle: A check counts once you have seen it fail
  accDescr: Run the check as written and see it pass. Break the behavior on purpose in a disposable copy. If the check fails, restore the behavior and see it pass again. If it still passes, the check proves nothing yet.
  A("<b>1 · Run it as written</b><br/>It passes"):::entry --> B("<b>2 · Break it on purpose</b><br/>In a disposable copy"):::action --> Q{{"Does the<br/>check fail?"}}:::gate
  Q -->|Yes| C("<b>3 · Restore it</b><br/>It passes again"):::core
  Q -->|No| D("<b>The check proves nothing yet</b><br/>Fix the check first"):::stop
  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px
  classDef action fill:#302d60,stroke:#a6a1ff,color:#f8fafc,stroke-width:1.5px
  classDef gate fill:#513619,stroke:#ffbe52,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
  classDef stop fill:#522137,stroke:#fd8095,color:#f8fafc,stroke-width:1.5px
```

| Experiment | The check under test |
|---|---|
| [Mutate the rule](#mutate-the-rule) | A boundary test |
| [Break a managed file](#break-a-managed-file) | `faber check` |
| [Miss the test](#miss-the-test) | The project's test gate |
| [Keep the status, break the response](#keep-the-status-break-the-response) | An HTTP assertion |

## Mutate the rule

The tutorial's [boundary test](record-evidence.md#test-the-boundary) passes with a strict comparison. Change `-lt` to `-le` and it must fail at noon. Restore it and it must pass again.

If the mutated rule still passed, the test would not be testing the boundary. Record a result only after you have seen all three runs.

## Break a managed file

In a fresh disposable directory, edit a file Faber manages and run the repository check. Save the original first.

```bash
faber init
cp specs/README.md .work/tmp/original.md
printf '\nLocal edit\n' >> specs/README.md
faber check
```

Expect `faber-manifest` to fail and name the changed path. `faber update --dry-run` lists the same file as a conflict. Restore it with `cp .work/tmp/original.md specs/README.md` and look for six passes again.

## Miss the test

In a real project, give the test runner a deliberately misspelled test name. Many runners exit 0 when nothing matches. Confirm that the project's gate rejects a run with zero matches or a skipped case, then restore the name and confirm a real pass.

## Keep the status, break the response

In a test copy, keep an HTTP error status and change the response body to report success. An assertion on the status alone misses the contradiction. Add an assertion on the returned value and repeat the experiment.

[Review a real change](../workflow/review.md#after-implementing-audit-the-diff)
