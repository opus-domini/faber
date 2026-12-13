# Changelog

## [0.0.3](https://github.com/opus-domini/faber/compare/v0.0.2...v0.0.3) (2026-12-13)


### Features

* **check:** name the harness version and the content languages ([4158c3b](https://github.com/opus-domini/faber/commit/4158c3bfa31fb38eb2cf1657f237e465dc2828cb))
* **cli:** print every report in one aligned layout ([8c6894a](https://github.com/opus-domini/faber/commit/8c6894a90286eb2dca713c0768c3df7089e03684))
* **skills:** ask the CLI instead of reading the manifest ([c1774a5](https://github.com/opus-domini/faber/commit/c1774a51e58f0e439e59de4512fe444de3da6caf))


### Bug Fixes

* **preview:** refuse an unprotected workspace and an unnamed source ([314c131](https://github.com/opus-domini/faber/commit/314c131d5ae43c873679821524258d0383846f7e))


### Documentation

* make examples independent of the Faber version ([28611cf](https://github.com/opus-domini/faber/commit/28611cf54655dfa1aaa58d3a6260c263a73e1922))

## [0.0.2](https://github.com/opus-domini/faber/compare/v0.0.1...v0.0.2) (2026-12-13)

This release makes the diagrams readable at normal zoom and gives a plain message for a flag value of the wrong type.

### Features

- A documentation site created with `faber docs init` draws sequence diagrams in the site's colors and at the same text size as its flowcharts. A site that already exists keeps its own theme file.

### Bug Fixes

- A flag value of the wrong type gets a plain message, such as `must be an integer`, instead of a Go parsing error.

### Documentation

- The workflow diagram in the README and on the [documentation home](https://opus-domini.github.io/faber/) is drawn in two rows and stays readable without zooming.
- Seven new diagrams, among them [the review loop](https://opus-domini.github.io/faber/#/workflow/review?id=close-the-loop), [the states of a record](https://opus-domini.github.io/faber/#/reference/cli?id=record-states) and [what a release signature covers](https://opus-domini.github.io/faber/#/internals/releasing?id=verify-a-downloaded-release).

[Installation guide](https://opus-domini.github.io/faber/#/getting-started/installation) · [Tutorial](https://opus-domini.github.io/faber/#/getting-started/quickstart)

## 0.0.1 (2026-12-13)

Faber gives engineers and AI agents a shared workflow for changing software in an existing repository. Keep your own language, build system and tests.

### Features

- Run `faber init` to install eight `faber-*` skills, prepare a private workspace and verify the installation.
- Create and check specifications, research, plans, reviews and architecture decisions with the CLI.
- Record test evidence against acceptance criteria. Resume work with `faber status` and keep earlier findings when reviewing a fix.
- Add an optional documentation site with `faber docs init` and [compare engineering workflows](https://opus-domini.github.io/faber/#/getting-started/comparison).

[Installation guide](https://opus-domini.github.io/faber/#/getting-started/installation) · [Tutorial](https://opus-domini.github.io/faber/#/getting-started/quickstart)
