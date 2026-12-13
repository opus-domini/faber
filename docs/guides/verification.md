# Prove a check works

A green result is useful only when you know what would turn it red. Each experiment here breaks something on purpose, in a disposable copy, and watches the check catch it.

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
