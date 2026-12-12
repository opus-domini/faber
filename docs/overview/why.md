# Why Faber?

Faber started with a recurring problem in my own Go projects. I would improve a Make target, tighten a package boundary or find a better way to test a service. The next project inherited the improvement. The projects I had already shipped kept the old version until I went back and repeated the work.

As I began working with AI agents, I noticed a second kind of repetition. I kept explaining when to investigate, when to wait for a decision, what a plan needed to cover and what counted as evidence. A useful decision in one conversation could disappear when a new session began.

I wanted to write down what had been working, give people a way to try it, and make the most important checks executable.

## What should travel between projects?

Imagine a small command-line tool and an HTTP service with a database. Both maintainers want a test to fail when a documentation page disappears. Neither should need to adopt the other's application layout to share that check.

| Decision | Where it belongs | Who can change it |
|---|---|---|
| How a fresh service starts and stops | The scaffold that `faber new` copies once | The application team after generation |
| How to catch a filter that silently runs zero tests | The test runner in the shared harness | The maintainer reviews the change through `faber update --dry-run` |
| Which tests the build requires | Each project's Makefile and CI | The application team |
| What an agent may implement next | The agreed scope, design and current authorization | The person responsible for the change |

The distinction matters on upgrade. A stronger test runner helps only after the project calls it. [Walk through that change](/guide/upgrades.md#wire-the-documentation-test), including the part Faber leaves for you.

## What is worth adopting?

Start with the smallest useful experiment. Generate a [service](/getting-started/quickstart.md) and make a request. Or [preview adoption](/getting-started/adoption.md) on a repository you know. Pick a rule your team cares about, break it deliberately in a disposable copy and see which check catches it.

Faber assumes Go, Git, Make and a team willing to maintain its own integration. If you use another build system, read the [audit requirements](/reference/audit-and-makefile.md) first. You can still use the [decision and review process](/overview/sdlc-model.md) without installing the CLI.

The best test of a shared practice is whether someone else can explain the decision, reproduce the check and change it when the project outgrows it.
