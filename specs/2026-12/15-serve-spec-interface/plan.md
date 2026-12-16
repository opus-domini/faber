<!-- faber:plan v1 -->
# Implementation plan — serve spec interface

> Draft · en · `specs/2026-12/15-serve-spec-interface/plan.md`
> Requirements: `specs/2026-12/15-serve-spec-interface/requirements.md`

## 1. Executive Summary and Target State

After this plan, `faber ui [id-or-slug]` serves an interface on `127.0.0.1`. The interface is a React application built from `web/` and embedded in the binary at build time. It lists the specs of the project and shows each one in six views, and every page reads the records as they are on disk at that moment. `faber preview render`, its page and its browser suite are gone. `faber preview check` and the mockups stay.

```mermaid
flowchart LR
    subgraph Repository
        W["web/<br/>React, TypeScript, Tailwind"]
        G["internal/ui<br/>server, API, bundle"]
        S["internal/spec<br/>the inspection and its summary"]
    end
    W -->|"make build-web<br/>Vite"| D["internal/ui/dist/app<br/>generated, ignored by Git"]
    D -->|"go:embed all:dist"| G
    G -->|"Inspect, Summarize"| S
    C["faber ui"] -->|"Serve"| G
    G -->|"GET and HEAD<br/>127.0.0.1 only"| B["browser"]
```

**The command.** `faber ui` sits among the spec commands, beside `faber status`. The terminal command lists specs and shows where one stands, and `faber ui` shows the same facts in a browser.

```text
$ faber ui
Serving the interface at http://127.0.0.1:3100/
$ faber ui expire-stale-reservations --port 0
Serving the interface at http://127.0.0.1:41877/specs/2026-12/13-expire-stale-reservations
```

**The server.** It answers `GET` and `HEAD` alone, on the two names of loopback at the port it bound. It reads through the confined root of the project and writes nothing.

| Path | Answer |
|---|---|
| `/api/project` | `{"name", "language"}`: the base name of the project directory and the language of its specs, read from `.faber.json` on every request |
| `/api/specs` | The specs, newest first. Each carries its ID, title, the state of each record and its summary |
| `/api/specs/{month}/{day}` | One spec: its summary and its four records. The rendered purpose and each finding's passage are inert HTML fragments |
| `/api/...` | 404 as JSON for a spec that does not exist or an ID of the wrong shape. 500 as JSON, with the message of the inspection, for any other failure |
| `/assets/<hashed name>` | A file of the bundle, `Cache-Control: public, max-age=31536000, immutable` |
| Another path with a file extension | The file of the bundle with `Cache-Control: no-cache` (`/theme.js`, `/favicon.svg`), or 404 when the bundle has none |
| Any other path | `index.html` of the bundle, `Cache-Control: no-cache`. The router of the interface reads the path |

**The interface.** Each address names a view, and its query names the selection and the filters.

| Address | View | Query |
|---|---|---|
| `/` | The specs of the project | `q`: the text filter |
| `/specs/<YYYY-MM>/<DD-slug>` | Overview | none |
| `…/read/<record>` | Read | `line`, `source` |
| `…/plan` | Plan | `m`, `item`, `filter` (`open`, `reopened`) |
| `…/trace` | Trace | `ac`, `filter` (`failing`) |
| `…/evidence` | Evidence | `entry` (the line), `phase`, `action` |
| `…/review` | Review | `rv` (the line), `finding` |

**The frame and the views** are those the owner approved on 2026-12-15, stated in FR-10 to FR-24. The numbers they leave to the plan are set here. A window of 760 px and under is laid out as a phone. That includes a narrow desktop window: half of a 1440 px screen beside a terminal, about 720 px.

| Part | Over 760 px | 760 px and under |
|---|---|---|
| Bar of the page | 48 px: brand, dated ID, time of the reading with the control to read again, Sources, Theme | At most 80 px: brand, title in at most two lines, time of the reading, Sources, Theme |
| Line of the spec | 56 px: title and four indicators | None. The indicators are on the Overview |
| Tabs | 44 px, links, the current one underlined | A bar of 56 px fixed to the bottom, six views, icon over name |
| The view starts at | 180 px at most at 1366 × 768 | 200 px at most at 360 × 640 |
| Plan | Three columns from 1160 px (index 240 px or more, checklist 420 px or more, detail 400 px or more). Two under that, with the selector | The list, then the item as a screen of its own |

**The states.** One table in `web/src/states.ts` gives every token its tone, icon and word. The palette is the one the owner approved. The last column is the lowest contrast of the ink against its own ground, the panel, the sunk ground and the selected ground, in both themes. A token outside the table is grey and printed as written.

| Tone | States | Icon | Light ink and ground | Dark ink and ground | Lowest contrast |
|---|---|---|---|---|---|
| Green | a marked item, `Completed`, `PASS`, `APPROVED`, `RESOLVED`, a recognized record | Check in a circle | `#0b6e5f` on `#e2f3ef` | `#5fe0c6` on `#12332f` | 5.28 |
| Amber | `Reopened`, `CHANGES_REQUESTED` | Arrow turning back | `#8a4b00` on `#fbefdc` | `#ffc06b` on `#3a2b12` | 5.84 |
| Amber | an item that waits for another, `DEFERRED`, `PARTIAL`, a partial record | Clock | as above | as above | 5.84 |
| Red | `FAIL`, an invalid record | Cross in a circle | `#a8261d` on `#fbe7e4` | `#ffa095` on `#3f1d1a` | 5.93 |
| Red | `MISSING` | Warning triangle | as above | as above | 5.93 |
| Red | `BLOCKED` | Barred circle | as above | as above | 5.93 |
| Grey | an open item, `PENDING`, `OPEN`, an incomplete evaluation, an absent or unrecognized record | Empty circle | `#40536b` on `#e9eef5` | `#b3c2d6` on `#1c2a3e` | 6.42 |
| By severity | `BLOCKER` red, `MAJOR` amber, `MINOR` and `SUGGESTION` grey | Flag | | | |
| Blue | selection and links, never a state | | `#0a5cad` on `#e3effc` | `#8cc4ff` on `#1b3a5c` | 5.73 |

The neutral colors are the page (`#f3f6fa`, `#0c121d`), the panel (`#ffffff`, `#141f30`), the sunk ground (`#eef2f7`, `#101a29`), the line (`#d5dde8`, `#2b3d55`) and the ink (`#14233a`, `#ebf1fb`). The lock marks a locked view and nothing else.

## 2. Architectural Decisions and Boundaries

1. **One new package, `internal/ui`, replaces `internal/preview`.**
   - `internal/ui` holds the embedded bundle, the server, the API and the rendering of a record.
   - The rendering moves from `internal/preview/reader.go`: `formatRecord`, the inert renderer and the marks of criteria. The page files, `Render`, `describe` and the snapshot go, and `internal/preview` is removed.
   - Its allow-list in `.golangci.yml` replaces that of `internal/preview`. It names the standard library, `pkg/faber`, `internal/ui`, `internal/spec`, `internal/markdown`, `internal/safefs`, `internal/lang`, `internal/manifest` and goldmark. It leaves out `internal/workspace` and `internal/portal`, so the linter keeps the server from writing and from depending on the portal.
   - The allow-list of `internal/cli` already covers every package under `internal/` (`.golangci.yml:217`) and does not change.

2. **The bundle is generated and embedded, never committed.**
   - Vite writes `internal/ui/dist/app/` and empties that directory alone. `internal/ui/dist/.gitkeep` is tracked, and `.gitignore` ignores `/internal/ui/dist/app/`.
   - `internal/ui/bundle.go` holds `//go:embed all:dist` and serves `fs.Sub(dist, "app")`. The interface is built when `app/index.html` exists.
   - `go.mod` gains `ignore ./web`, so `./...`, `go mod tidy` and the linters never walk `node_modules`.
   - The server takes its files as an `fs.FS`, and the command gets them through a new field of `runtimeDeps` (`internal/cli/cli.go:39`). A test then gives a bundle of its own, or none, whatever the checkout has built.

3. **The command resolves before it listens.**
   - **Before listening.** `faber ui` opens the project with the root every command uses, and reads the language through `projectInfo`, which gives the error of an unadopted project. It resolves the argument with `spec.Resolve` and checks `--port`: 0 to 65535, a usage error otherwise.
   - **A binary built without the interface** gets exit 1 and a message that names both ways to get one: the release installer, or `make build` in a clone.
   - **Then it listens**, and only then. It never takes the lock of `withWriter`, because it writes nothing.
   - **A port already taken** gets exit 1 and this message: `Port 3100 is in use. If faber ui already serves this project, its address is http://127.0.0.1:3100/. Otherwise choose another port with --port, or --port 0 for a free one.`
   - **Native output.** The check that refuses `--json` (`internal/cli/cli.go:283`) reads a mark on the command instead of its name, and `docs serve`, `completion` and `ui` carry it.
   - **Stopping.** The server stops when the context of `Execute` ends, which the interrupt signal cancels (`cmd/faber/main.go:13`). An interruption exits 0, as `faber docs serve` does.

4. **The guard comes before anything reads the project.** It checks, in order:
   - **The host.** `r.Host` must be `127.0.0.1:<bound port>` or `localhost:<bound port>`, compared without regard to case. A host without a port counts as port 80. Anything else gets 403 with a fixed body.
   - **The fetch metadata.** A request whose `Sec-Fetch-Site` is `cross-site` or `same-site` gets 403. The exception is a top-level navigation: `Sec-Fetch-Mode: navigate` and `Sec-Fetch-Dest: document`, on `GET` or `HEAD`, outside `/api/`. That lets the printed address be followed from a chat or a pull request. A request without the header passes: the tests, `curl` and the proxy of development send none.
   - **The method.** `GET` or `HEAD`; anything else gets 405 with `Allow: GET, HEAD`.
   - **The handler.**

   Every answer carries these headers:
   - `Content-Security-Policy: default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'`;
   - `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, `Cross-Origin-Resource-Policy: same-origin` and `Cross-Origin-Opener-Policy: same-origin`;
   - a `Content-Type` from a fixed table of the extensions the bundle uses, because the MIME tables of the system can override those of Go.

   No answer carries `Access-Control-Allow-Origin`, and the API answers with `Cache-Control: no-store`. The server listens on `127.0.0.1` alone. React sets a `style` property through the DOM, which the policy allows.

5. **The facts come from `internal/spec`, and `internal/ui` renders them.**
   - **What `internal/spec` gains.**
     - `ErrNoSpec`, which `notFound` (`internal/spec/spec.go:216`) wraps.
     - `Evaluation.Decisions`: the ID, status, text and line of each decision the inspection accepts, with `json:"-"` so that `faber status --json` is unchanged.
     - The end line of each finding.
     - The line range of the purpose: the first paragraph at the top level of section 1 of the requirements, read from `markdown.Line`.
     - `Summarize(Report) Summary`, a function over the whole report. It gives the marked and total items per milestone and for the spec, the reopenings per item and per milestone, and the latest completed evaluation.
   - **One summary, two answers.** Both answers of the API carry the same summary, and the interface draws it and never recomputes it. Joins and filters that one view alone draws stay in TypeScript with unit tests: the chain of a criterion, the counts of the filters of the evidence and the groups of findings.
   - **One renderer.** `internal/ui` renders the purpose and each finding's passage, from their line ranges, with the renderer of whole records. Links, images, automatic links and raw HTML stay literal text. Tables align through the `align` attribute (`TableCellAlignAttribute`), so no rendered HTML carries ` style=`. Headings get no automatic ID, which keeps record text from defining an element ID. Read leads to a line through `data-line`.
   - **Errors.** The API answers 404 for `ErrNoSpec` and `faber.ErrUsage`, and 500 for any other error, with its message and none of the bytes of a file.
   - **The time of a reading** is taken by the interface when the answer arrives, so two answers for unchanged files are the same bytes.

6. **The interface follows the stacks of Vite+ and TanStack, and each dependency is named.** The owner chose both on 2026-12-15, after the challenge: Vite+ because it already carries Oxlint and Oxfmt, and the patterns of TanStack as his other Go products use them. Every version is exact, and `web/package-lock.json` is committed. Four packages are bundled, under `dependencies`:

   | Package | Why |
   |---|---|
   | `react`, `react-dom` | The components |
   | `@tanstack/react-router` | Routes from files, a validated query per view, the history of every choice, loaders and the restoring of scroll |
   | `@tanstack/react-query` | Reading the API: the time of the last reading, reading again on the control and when the window gets the attention back, and the last facts kept when a reading fails |

   Eleven are for building and testing, under `devDependencies`:

   | Package | Why |
   |---|---|
   | `vite-plus` | One toolchain: `vp dev`, `vp build` (Vite 8 with Rolldown), `vp check` (Oxfmt, Oxlint and the type check of tsrs) and `vp test` (Vitest) |
   | `@vitejs/plugin-react` | JSX, and fast refresh in `make web-dev` |
   | `@tanstack/router-plugin` | Writes `web/src/routeTree.gen.ts` from the files of `web/src/routes/` |
   | `tailwindcss`, `@tailwindcss/vite` | The styles |
   | `@vitest/coverage-v8`, `jsdom` | The coverage of the unit tests, and the DOM they run in |
   | `@testing-library/react`, `@testing-library/dom` | Components rendered in tests. The second is a required peer of the first |
   | `@types/react`, `@types/react-dom` | The types of React |

   **How Vite+ is set up.**
   - `web/package.json` has `overrides` that point `vite` to `@voidzero-dev/vite-plus-core` and `vitest` to the version Vite+ carries, as Vite+ asks of an install by hand, so every plugin resolves the one copy.
   - No other `vite`, `vitest`, `oxlint`, `oxfmt` or `typescript` is installed, because Vite+ brings its own, and the tests import from `vite-plus/test`.
   - `web/vite.config.ts`, with `defineConfig` from `vite-plus`, is the only configuration: the plugins, the server of development, the build, `lint` with `typeAware` and `typeCheck`, `fmt` and `test`. There is no `vitest.config.ts`.
   - The `Makefile` runs the local `vp` through `npm exec`, with the Node of decision 12. The action `setup-vp` and a global `vp` are not used, so CI and a clone take one path.

   **Routes from files.** `web/src/routes/` holds `__root.tsx`, `index.tsx`, the frame of a spec and one file per view. `routeTree.gen.ts` is committed, as TanStack does and as the other Go products of the organization do, and left out of the format and the lint. A build that would change it leaves the tree dirty, which M02.VAL01 checks.

   A package the source imports is under `dependencies`, and that section is the one the bundle carries.

   Four things were left out on purpose:
   - **An icon package.** The fifteen icons of the states, the lock and the controls are components in `web/src/icons.tsx`, copied from Lucide with its ISC notice. `lucide-react` published 46 releases in 90 days.
   - **A library of components**, which the requirements suggested. Sources is a native `<dialog>` opened with `showModal()`, which traps the focus, closes on Escape and returns the focus. Theme is three radio buttons in a native popover. The tabs are links, because each view is an address. A library of primitives would add packages, and its scroll lock injects a `<style>` element that the policy of decision 4 refuses.
   - **`@testing-library/user-event` and `@testing-library/jest-dom`.** The browser suite proves the keyboard, and the unit tests assert on the DOM.
   - **The devtools of the router and of the queries.** They are for development and would enter the bundle.

7. **Go is the one source of the contract.**
   - The API has explicit structs in `internal/ui`: no embedded types, no `omitempty`, and slices that are never nil.
   - A test in `internal/ui/contract_test.go` writes `web/src/api.gen.ts` from those structs by reflection, and fails when the committed file differs. `go test ./internal/ui -run TestAPIContract -update` rewrites it, so the generator lives in a test and no product code carries it.
   - A token of a record is typed as `string`, and `states.ts` gives an unknown one the grey of decision 1's table.
   - Golden JSON files under `internal/ui/testdata/api/` hold the values of the answers for a fixture project, for the Go tests.

8. **Every choice is an address.**
   - **Choosing.** A selection or a filter is written to the query with `navigate`, which adds an entry to the history. Back and Forward then undo and redo it. The text filter of the list is the exception: it replaces the entry as it is typed, so Back leaves the list instead of undoing one letter at a time, and the brand of a spec still leads back with the filter as it was. (Read in M03.)
   - **Previous and Next** on the screen of an item on a phone replace the entry instead, so Back leads to the list, as AC-24 asks.
   - **Scroll and focus.** The router restores the scroll of the page and of each column that has a `data-scroll-restoration-id`. The interface keeps, per entry of the history, the ID of the element that had the focus, and gives the focus back after the view is drawn. When nothing was kept, the title of the view gets it. `document.title` names the view, the spec and Faber.
   - **What does not exist.** A spec that does not exist sends the first reading to `/` with a notice. An item, a criterion, an entry, an evaluation or a finding that does not exist opens its view with a notice that names it.
   - **A locked view** sends the reader to the Overview, where the notice of the locks stands, or to Read when the Overview is locked too.

9. **Reading again keeps everything else, and a failed reading changes nothing.**
   - **Reading.** Each answer of the API is a query of TanStack Query, and the loader of each route waits for it with `ensureQueryData`, so a view draws with its facts. The time shown is `dataUpdatedAt` of the answer drawn. The control in the bar calls `invalidateQueries`. The `focusManager` listens to `focus` and to `visibilitychange`, because Query listens to the second alone and a window behind a terminal stays visible. The selection and the filters are in the address, so a new reading changes the facts and nothing else.
   - **Failing (FR-28).** A query keeps its last data when a reading fails and gives the error, and `retry` is off, so the notice comes at once. A failed `fetch` says that the server does not answer and names `faber ui`. A 500 gives the message of the inspection. Neither leads elsewhere.

10. **Styles and the theme come from one place.**
    - `web/src/styles.css` imports Tailwind, declares the palette of section 1 as custom properties in `@theme`, each color once with `light-dark()`, and adds no other color. `color-scheme` picks the side: the system's, or the one `[data-theme]` sets. The components use the tokens through Tailwind classes. (Corrected in M02: the plan first said that the colors were overridden under `[data-theme=dark]`, which would leave the dark scheme of the system without its colors.)
    - `web/public/theme.js`, a classic script loaded in `<head>` and served with `no-cache`, sets the theme before the first drawing from `localStorage` (`faber.theme`: `system`, `light` or `dark`). System follows `prefers-color-scheme`.
    - The fonts are those of the system, and the icon of the page is `web/public/favicon.svg`.
    - Every transition is off under `prefers-reduced-motion: reduce`, and nothing moves on its own.

11. **The labels come from one place.** `web/src/labels.ts` holds `en` and `pt-BR`, and the second is typed as `Record<keyof typeof en, string>`, so a label missing from either side fails `tsc`. The language comes from `/api/project`, where `lang.Template` decides it, as it does for the templates of the records. A token of a record is never translated.

12. **Node builds the bundle and nothing else.**
    - **Where it is written.** `NODE_VERSION` is written in the `Makefile`, as the versions of the tools are. Copies sit in `mise.toml` and in the `env:` of `ci.yml` and `release.yml`, one in each file, and `TestCopiesOfAVersionAgree` keeps them equal.
    - **The check.** `check-node` refuses another version and names both, as `check-agent-browser` does.
    - **The latest stable Node** is the newest version without a prerelease tag in `https://nodejs.org/dist/index.json`, which may be a Current line and not an LTS one. A younger release flagged `security` there counts at once.
    - **Without Node**, a plain `go build` gives a binary that refuses `faber ui` and runs everything else.
    - The pinned Node must satisfy what Vite+ requires (`^22.18.0 || ^24.11.0 || >=26.0.0` in 1.10.0). `vp env` is not used.

13. **The inventory lists each package, and the lockfile is checked.**
    - **One row per direct dependency.** `internal/versions/inventory.go` gains a row for each of the fifteen direct dependencies, with its `Place` in `web/package.json` (for example `Before: "\"react\": \""`) and its repository for advisories. The rows of the four bundled packages carry `Browser: true`. Node gains a row of the new `Node` kind.
    - **What follows Vite+.** The two versions of `overrides` and that of `@vitest/coverage-v8` are not chosen: they are those `vite-plus` declares. Their rows hold to the row of `vite-plus`, and an offline check of `make ci-fast` compares them with the dependencies of `vite-plus` in the lockfile, so a bump of Vite+ without them fails and names them.
    - **What the rows catch.** `web/package.json` joins the files of the scope, so the scan of unlisted versions fails on a dependency without a row. The reader of a place already refuses a range, because the version it reads must start right after the text before it (`internal/versions/read.go:15`).
    - **The lockfile.** An offline check of `make ci-fast` reads `web/package-lock.json`: every package must resolve from `https://registry.npmjs.org/` with a `sha512` integrity. `make versions-check` looks up the advisories of every package of the lockfile that is not a development one, because the bundle carries the dependencies of its dependencies.
    - **Dependabot** gains `npm` in `/web`: weekly, one group, seven days of cooldown.

14. **No npm code runs where a release is signed.**
    - **Install scripts are off.** Every install runs `npm ci --ignore-scripts`, and `web/.npmrc` holds `ignore-scripts=true`. Vite+ and Tailwind install their native binaries as optional dependencies, one per platform, which need no script.
    - **A separate job builds the bundle.** `release.yml` gains a job `interface` with `contents: read`, no `id-token` and no cache of npm. It builds the bundle with `make build-web` and uploads it as an artifact with its SHA-256.
    - **GoReleaser only checks it.** The job `goreleaser` downloads that artifact into `internal/ui/dist/app/`, checks the SHA-256, and fails without `app/index.html`. `.goreleaser.yaml` runs no hook. Its build refuses to start without `app/index.html`, and `make release-check` and `make release-snapshot` depend on `build-web`, so a local snapshot passes the same check.
    - **SBOMs.** Each release gains an SBOM of the interface, made by Syft from `web/package-lock.json`, which names the packages the lockfile installs outside development: those the bundle carries, and `@types/react` and `csstype`, the type declarations that TanStack Query and Store name as optional peers, which npm marks `devOptional` and Syft cannot tell from the rest. Each SBOM is listed in the checksums. (Corrected in M02, when the first SBOM was read.)

15. **Only what serves the interface builds it.**
    - `make build` runs `build-web` and then `build-go`.
    - `scripts/test-upgrade.sh` and `scripts/test-portal.sh` call `build-go`, because they never open the interface. The job `Harness upgrades` therefore stays Go-only, and proves on every pull request that a binary without the interface runs every other command.

16. **The shipped skill names only what is stable.**
    - **What it names.** The skill `faber-preview` names `faber ui` and the six path segments of the views, never a query key, because a team's skill and its binary can be of different releases.
    - **When it returns an address.** It returns an address only after the agent has seen the printed line with the process still running. Otherwise it gives the person the command. Its sentence "Do not start a server" becomes "Start no server other than `faber ui`."
    - **The tests.** `ui` joins the required operations of `TestShippedSkillOperations` (`internal/cli/support_test.go:172`) and of `TestAdvertisedOperations` (`support_test.go:121`), and the browser suite opens every path the skill names.

17. **Readings of the requirements.** Planning found six points to read precisely. The owner approves them with this plan.
    - **Section 10, the library of components.** The suggested default named one library of primitives for the dialog, the menu and the tabs. Decision 6 uses the platform's own dialog and popover, and links for the tabs, for the reasons it gives.
    - **FR-13 and AC-24.** FR-13 says that Back and Forward undo and redo each choice, and AC-24 asks that Back return to the list after Next and Previous. Decision 8 makes Previous and Next replace the entry and every other choice add one.
    - **FR-28 and AC-33 are new.** The challenge of this plan found that a reading that fails had no behavior. They were added to the requirements with this plan, for the owner's approval.
    - **AC-01 in M01.** The command serves a bundle given by the test until M02 builds the real one. M02 checks AC-01 again with it.
    - **AC-10 after every check.** The policy could be broken by any view, so the suite asserts after each check that no policy was breached and no request left the server. The milestone of the whole validates it again.
    - **AC-32, the required check.** The job `Interface in a browser` replaces `Snapshot in a browser`, which the ruleset of `main` requires today. The pull request cannot merge until the ruleset names the new job. That change of the repository settings needs the owner's word, and happens after the new job has passed on the pull request.

### Adversarial Consensus Summary
- **Isolation Tier:** `Tier 1 (parallel isolated)`. Three read-only reviewers (architecture and maintainability; runtime, security and failure modes; scope, minimalism and daily value) read the requirements, the first draft of this plan and the code of `main` at `164d559` without seeing each other. One cross-examination round followed, on twelve resolutions: 24 accepted, 12 modified, none rejected.
- **Decision:** A read-only server in `internal/ui` behind a guard of host, fetch metadata and method, with a strict policy and no inline style. Facts from `internal/spec`, rendered inert by one renderer. A contract generated from Go. Every package in the inventory, the lockfile checked, no install script, and the bundle built outside the job that signs. Eight milestones.
- **The owner's direction after the challenge (2026-12-15):** Vite+ as the toolchain, which carries Oxlint and Oxfmt, and the patterns of TanStack: routes from files and TanStack Query. This replaces the reviewers' Biome and their hand-written reading, and it makes four bundled packages and eleven for the build. Query gives FR-07 and FR-28 from its own behavior (reading on focus, the time of the reading, the last data kept on an error) instead of code of the interface.
- **Rejected Alternatives:**
  - A router written on the History API: the owner asked for standard solutions, and TanStack Router published 9 releases in 90 days.
  - A `Packages` field in the inventory: explicit rows need no new mechanism, keep holds working and make a missing dependency a failure of the existing scan.
  - Type checking the golden JSON in TypeScript: imported JSON widens literals and skips the check of extra fields. A file generated from the Go structs is exact.
  - Building the bundle in a hook of GoReleaser: npm code would run in the job that holds the signing identity.
  - Refusing every cross-site request: it would refuse the reader who follows the printed address from a chat.
  - `lucide-react`, `user-event` and `jest-dom`: releases every week for little that copied icons, the suite and plain DOM assertions do not give.
  - Biome in place of `oxlint` and `oxfmt`: the reviewers preferred one stable tool to a formatter at 0.x; the owner chose Vite+, which carries both and pins them itself.
- **Accepted Trade-offs and Mitigations:**
  - About 70 releases a quarter across the fifteen packages, so nearly every release of Faber moves some version first -> the weekly issue names them, Dependabot groups them, and ADR 0012 says so plainly.
  - Node in the build of a Go repository -> pinned in one place with checked copies, refused when it differs, and absent from the job `Harness upgrades` and from a plain `go build`.
  - Code from npm in the reader's browser -> the lockfile resolves from the registry with `sha512`, no install script runs, advisories are compared for the whole tree the bundle carries, and the policy runs only what the binary serves.
  - A long-lived process started by an agent can die with its command -> the skill returns an address only while the process runs.
- **Residual Dissent and Falsifiers:**
  - Vite+ and Tailwind build with install scripts off, and the plugins of React, TanStack Router and Tailwind work on the Vite that Vite+ carries. This is checked in M02; a package that needs its script reopens decision 14.
  - Oxfmt is still at 0.x inside Vite+. A change of format between releases shows as a failing `vp check` on the bump that brings it.
  - Syft lists the packages the bundle carries and not those of development. This is checked in M02 with `make release-snapshot`; if it cannot, the SBOM of the interface is the owner's decision again.
  - TanStack Router and TanStack Query add no inline script or style in an application without a server renderer. The check after every step of the suite falsifies it at once.
  - If the weekly bumps of the npm packages hold releases of Faber for more than a week, twice, ADR 0012 is reopened.

## 3. Impact on docs and ADRs

**ADR 0012, "Serve a spec in an interface on loopback".** It is created with `faber adr new` in M01 and accepted with that milestone. It records:
- the decision of the owner on 2026-12-15;
- the shape of decisions 1 to 7 and 12 to 15;
- the two new sources of versions (Node, and the packages of the interface) and the rule for each;
- what ADR 0011 keeps: Markdown is the source, record content is inert, the reader does not depend on the portal, and nothing about a spec leaves the machine.

Its alternatives are the offline file, committing the bundle, a server reachable beyond loopback, a library of components, serving from the portal and building the bundle inside GoReleaser. ADR 0011 changes its status to "Superseded by 0012", in its file and in the catalog, and nothing else.

**The shipped harness changes in M01.** `TestShippedSkillOperations` fails when a shipped skill names a command that does not exist, so the skill changes with the removal of `faber preview render`. The skill `faber-preview` follows decision 16, the template of `specs/README.md` names `faber ui`, and their copies in this repository and the digests in `.faber.json` follow through `bin/faber update`. `scripts/test-upgrade.sh:37` and `:38` check the new sentences of the skill.

**The instructions of this repository change with the milestone that changes their facts.** In M01, `AGENTS.md` describes `internal/ui` in place of `internal/preview` and the skill by `faber ui`, and `AGENTS.md` and `CONTRIBUTING.md` drop `make test-preview`. M01 also replaces, in `docs/internals/architecture.md:103` and `:105`, the names of the two tests it removes (`TestSnapshot`, `TestPreviewRender`), because `TestDocsReferences` fails on a cited test that does not exist; M08 rewrites the rest of that page. In M02, they gain `web/`, Node, `make test-ui`, `make web-check`, `make web-dev`, `make build-go` and the rule that a package the source imports is under `dependencies`.

**The living documentation changes in M08.**
- `docs/reference/cli.md`: a section `faber ui`, which defines the interface as what that command serves, and gives the address, the views, the query of each view, `--port` and the refusals. `faber preview render` goes from the table of commands (line 40), its section (lines 253 to 276) and the table of JSON fields (line 413), and `faber preview` keeps `check`.
- How to follow a spec in a browser, in `docs/workflow/lifecycle.md:77`, `docs/reference/skills.md` (lines 29, 38, 40 and 103), `docs/reference/manifest.md:96`, `docs/project/workspace.md:22` and `README.md` (lines 136 and 152).
- `docs/internals/architecture.md` (lines 38, 56, 103 and 105): the package `internal/ui`, `web/`, the flow of section 1 and the tests that prove the server.
- `docs/internals/releasing.md`: the job that builds the bundle, the SBOM of the interface and Node.
- `docs/getting-started/installation.md`, "Build from source": Node joins Go.

`CHANGELOG.md` is history and is not edited. Release-please writes the notes of 0.4.3 from the commits. Before that release is merged, its notes are corrected to describe the interface and not the snapshot that never left `main`. That happens outside this plan, with the owner.

## 4. Execution Strategy and Ordering

Branch `feat/serve-spec-interface`, from `main` at `164d559`. The requirements and this plan are its first commits. The paused branch `feat/snapshot-redesign` stays local and untouched as a reference until this change is merged.

1. M01 builds the server and the API in Go, moves the facts into `internal/spec`, removes the snapshot, changes the shipped skill and records ADR 0012. On this branch the skill names `faber ui` while `make build` still gives a binary that refuses it, until M02.
2. M02 sets up the toolchain, the build, the inventory, the supply chain, CI and the release, with an empty shell.
3. M03 delivers the list of specs, Theme, the language and the foundation of the browser suite.
4. M04 delivers one spec: the frame, the states, the Overview, Read, Sources, the locks, the addresses and the failed readings.
5. M05 delivers the Plan at every width.
6. M06 delivers the Trace, the Evidence and the Review at every width.
7. M07 checks the interface as a whole.
8. M08 updates the living documentation.

Each milestone ends with `make ci-fast` passing and, from M03 on, `make test-ui` as well. When authorized, it ends with one local commit in Conventional Commits.

**A focused Go test** runs as `scripts/go-test-nonempty.sh <Name> -count=1 -run '^<Name>$' <package>`, which fails when no test matches.

**The browser suite.**
- **How it runs.** `scripts/test-ui.sh` replaces `scripts/test-preview.sh`. It creates a scratch project under `.work/tmp/` and writes the synthetic specs its checks need. It starts `bin/faber -C <project> ui --port 0`, reads the address from the first line, checks with `agent-browser`, and stops the server by its PID when it exits.
- **The synthetic specs:**
  - a plan of 19 milestones with one of nine tasks, six validations and four closure checks;
  - a spec that uses every state;
  - requirements alone;
  - a plan without its marker;
  - a spec with no recognized record;
  - a record with hostile text and an aligned table;
  - a project in `pt-BR`.
- **After every check**, it asserts that no policy was breached and no request left the server.
- **One named check.** `CHECK=<name>` runs one check alone, for the mutations.
- **Its baseline.** The suite of `main` is the inventory of the behaviors that stay. A behavior it checks is checked again unless the requirements remove it.

**The negative control is a mutation.** The interface is new, so the earlier page proves nothing. For each validation of the browser, a disposable helper under `.work/tmp/ui/` does four things:
1. applies one textual change to the source that takes the behavior away;
2. runs the check the validation names, with `CHECK`;
3. records whether it failed;
4. restores the file byte for byte.

A check that passes under its mutation proves nothing and is rewritten. The Go and TypeScript tests get the same treatment where a validation says so.

**The lab of real specs.** `specs/` is not a fixture: no script of the repository reads it. The criteria that name a dated spec are measured in a scratch project under `.work/tmp/ui-lab/`:
1. `git init` and `bin/faber init --specs-lang en`;
2. copy in the specs the criteria name;
3. start `bin/faber ui --port 0`.

The numbers go into the evidence. The suite proves the same behavior on its synthetic specs.

**One browser suite at a time.** `test-ui.sh` names its `agent-browser` session after the worktree. Never run it while another session runs a browser suite in the same checkout.

**Publication is outside the milestones.** The pull request, the change of the ruleset and the merge each need the owner's word. So do release 0.4.3 and the correction of its notes.

## 5. Implementation Milestones

### M01: The server, the API, the facts and the end of the snapshot

- [x] M01.TASK01: In `internal/spec`, add `ErrNoSpec`, `Evaluation.Decisions`, the end line of a finding, the line range of the purpose, and `Summarize` (decision 5). Add `TestReviewKeepsEachDecision`, `TestPurposeIsTheFirstParagraphOfTheSummary`, `TestFindingEndsBeforeTheNextHeading` and `TestSummarizeCountsAndTheLatestEvaluation`.
- [x] M01.TASK02: Create `internal/ui`. Move the rendering of a record from `internal/preview` with its tests, render tables with the alignment attribute, and render the purpose and the passages. Add the structs and the three handlers of `/api/` with their errors, then `TestAPIContract`, which writes `web/src/api.gen.ts`, and the golden files. Delete `internal/preview`.
- [x] M01.TASK03: In `internal/ui`, add the bundle and its placeholder (decision 2) and `ignore ./web` to `go.mod`. Add the handler of the bundle: the cache headers, the fixed content types, 404 for a missing file with an extension, and `index.html` for any other path. Add the guard of decision 4 and `Serve`: listen on `127.0.0.1:<port>`, print the line, stop on cancellation, and give the message of a taken port.
- [x] M01.TASK04: In `internal/cli`, add `faber ui` to the spec commands with `--port` (default 3100), by decision 3. Add the field of `runtimeDeps` and the mark of native output, and add `ui` to the required operations of decision 16. Remove `render.go`, `render_test.go` and the snapshot from the help of `faber preview`. Remove `scripts/test-preview.sh`, the target `test-preview` and the job `snapshot` of `ci.yml`, and update `.golangci.yml`.
- [x] M01.TASK05: Write the tests:
  - `TestServerAnswersLoopbackHostsAlone`, including no host, no port, upper case and a trailing dot;
  - `TestServerRefusesOtherSites`, where a top-level navigation passes and a cross-site fetch of the API does not;
  - `TestServerRefusesEveryOtherMethod`;
  - `TestServerGrantsNoOtherOrigin`;
  - `TestServerSendsItsPolicy`;
  - `TestAPIListsSpecsNewestFirst`;
  - `TestAPIAgreesWithStatus`;
  - `TestAPIRefusesPathsOutsideSpecs`;
  - `TestAPISeparatesMissingFromBroken`: a symbolic link to a spec directory, a symbolic link as a record and a FIFO as a record each give 500 with the message;
  - `TestAPIServesConcurrentReaders` under `-race`;
  - `TestServingWritesNothing`, on a fixture made read-only;
  - `TestBundleFallsBackToItsPage`;
  - `TestRenderedRecordsCarryNoStyle`;
  - `TestUIServesUntilInterrupted`, `TestUIRefusesBeforeListening` and `TestUIRefusesWithoutInterface`;
  - `FuzzAPIRequest`. It reads raw request bytes through `http.ReadRequest` into the guarded handler and asserts a status among 200, 206, 307, 400, 403, 404, 405 and 416, and that no body holds a canary planted outside `specs/` and outside `.faber.json`.
- [x] M01.TASK06: Create ADR 0012 with `bin/faber adr new` and write it as section 3 says. Mark ADR 0011 superseded in its file and in the catalog.
- [x] M01.TASK07: Rewrite the shipped skill `faber-preview` by decision 16. Update the template of `specs/README.md` and `scripts/test-upgrade.sh:37` and `:38`, then run `bin/faber update` on this repository. Update `AGENTS.md`, `CONTRIBUTING.md` and the two rows of `docs/internals/architecture.md` as section 3 says.
- [x] M01.VAL01 (AC-01): `scripts/go-test-nonempty.sh TestUIServesUntilInterrupted -count=1 -run '^TestUIServesUntilInterrupted$' ./internal/cli` passes with a bundle of one page and a project of two specs.
  - It covers the line printed with the host `127.0.0.1`, 200 on the address, both IDs from `/api/specs` with the newer first, exit 0 on cancellation, the port refusing afterwards, and the address of a spec for a slug.
  - With the cancellation ignored, it fails by its deadline.
- [x] M01.VAL02 (AC-02): `scripts/go-test-nonempty.sh TestUIRefusesBeforeListening -count=1 -run '^TestUIRefusesBeforeListening$' ./internal/cli` passes.
  - It covers exit 1 with the message of `faber status` for an unknown spec, 64 for `--port 70000` and for `--json`, the error of an unadopted directory, and exit 1 with the message of a taken port. In each case nothing new listens.
  - With the resolution moved after `Listen`, it fails on the unknown spec.
- [x] M01.VAL03 (AC-03): `TestServerAnswersLoopbackHostsAlone`, `TestServerRefusesOtherSites`, `TestServerRefusesEveryOtherMethod`, `TestServerGrantsNoOtherOrigin` and `TestAPIRefusesPathsOutsideSpecs` pass, each through `scripts/go-test-nonempty.sh` in `./internal/ui`. `FuzzAPIRequest` runs for 30 s without a failure.
  - With the check of the host removed, the first fails on `Host: example.com`.
  - With the listener bound to `0.0.0.0`, `TestUIServesUntilInterrupted` fails on the printed host.
- [x] M01.VAL04 (AC-04): `scripts/go-test-nonempty.sh TestServingWritesNothing -count=1 -run '^TestServingWritesNothing$' ./internal/ui` passes. In a read-only project without the workspace marker, it requests every answer of two specs, and every answer succeeds.
  - With a temporary file written by the handler of a spec, it fails.
  - In the lab, after the same requests, `git status --porcelain` prints nothing.
- [x] M01.VAL05 (AC-05): `scripts/go-test-nonempty.sh TestUIRefusesWithoutInterface -count=1 -run '^TestUIRefusesWithoutInterface$' ./internal/cli` passes with a bundle that holds only `.gitkeep`.
  - It covers exit 1, the message with both ways to get the interface, no port opened, and `faber status` working in the same run.
  - A binary from `go build ./cmd/faber` in a clean worktree of the branch prints the same refusal.
- [x] M01.VAL06 (AC-06): `bin/faber preview render x` exits 64 as an unknown command.
  - `scripts/go-test-nonempty.sh TestEmbeddedPreview -count=1 -run '^TestEmbeddedPreview$' ./internal/cli` still passes: a valid mockup is accepted, and one that loads a remote script is refused.
  - `TestShippedSkillOperations`, `TestAdvertisedOperations`, `TestHarnessPortableText` and `TestOwnManagedFilesAreTheShippedOnes` pass, each through `scripts/go-test-nonempty.sh`.
  - `make test-upgrade` passes, and an adopter updated by it gets the new skill.
  - With the sentence that names `faber preview render` put back in the shipped skill, `TestShippedSkillOperations` fails and names it.
- [x] M01.VAL07 (AC-07): `scripts/go-test-nonempty.sh TestAPIAgreesWithStatus -count=1 -run '^TestAPIAgreesWithStatus$' ./internal/ui` passes. For a fixture project, the state, digest, criteria, items and marks of each record are the same in the API and in the JSON of the inspection, and the list holds its IDs newest first.
  - With the order of the list reversed, it fails.
  - In the lab, the same comparison for `2026-12/14-latest-stable-versions` with `curl` and `bin/faber status --json` agrees, and the answer gives the purpose and its line.
- [x] M01.VAL08 (AC-09, AC-10): `TestServerSendsItsPolicy` and `TestRenderedRecordsCarryNoStyle` pass through `scripts/go-test-nonempty.sh`. The first covers a page, an asset, an answer of the API and a refusal.
  - The moved tests of the inert renderer pass on a record, a purpose and a passage that hold a script tag, an image with `onerror` and a `javascript:` link: the HTML holds each as text.
  - With `'unsafe-inline'` added to `script-src`, the first fails. With the default alignment of tables, the second fails.
- [x] M01.CLOSE01: `make ci-fast` and `make test-upgrade` exit 0 after the last edit, `git diff --check` is clean, `bin/faber adr check 0012` passes, and the evidence is recorded.

### M02: The toolchain, the supply chain and the release

- [x] M02.TASK01: Create `web/` with the packages of decision 6 at their latest stable versions, written exactly, the `overrides` of Vite+, the committed lockfile and `.npmrc`. Add:
  - a strict `tsconfig.json` with `noUncheckedIndexedAccess`;
  - `vite.config.ts`, the only configuration (decision 6):
    - the plugins of TanStack Router, Tailwind and React;
    - output to `../internal/ui/dist/app` with `emptyOutDir`;
    - a server of development on `127.0.0.1` with `strictPort`, and a proxy of `/api` to `127.0.0.1:3100` with `changeOrigin`;
    - `lint` with `typeAware` and `typeCheck`, and `fmt`, both ignoring `routeTree.gen.ts` and `api.gen.ts`;
    - `test` with jsdom, and coverage under `.work/tmp/web-coverage/` with a minimum of 80 for statements, branches, functions and lines;
  - an empty shell from `web/src/routes/` and the router with its query client, which renders the frame of the list, with `theme.js`, `favicon.svg`, `labels.ts`, `styles.css`, `icons.tsx` with its notice, and the generated `api.gen.ts` and `routeTree.gen.ts`.
- [x] M02.TASK02: In the `Makefile`:
  - add `NODE_VERSION` and `check-node`;
  - add `web/node_modules/.package-lock.json`, a file target that runs `npm ci --ignore-scripts` when the manifest or the lockfile changes;
  - add `build-web`, a file target on the sources of `web/`, and `build-go`, and make `build` run both;
  - add `web-check` to `ci-fast`: `vp check` (format, lint and types) and `vp test run --coverage`; and add `vp check --fix` to `fix`;
  - add `web-dev`, and add `test-ui`, which depends on `build`;
  - make `release-check` and `release-snapshot` depend on `build-web`;
  - make `clean` remove `internal/ui/dist/app`.

  Point `scripts/test-upgrade.sh` and `scripts/test-portal.sh` to `build-go`. In `.gitignore`, add the bundle and the modules. In `mise.toml`, add Node. Update `AGENTS.md` and `CONTRIBUTING.md` as section 3 says.
- [x] M02.TASK03: In `internal/versions`, add the `Node` kind and its row, and one row per direct dependency (decision 13), with tests on recorded answers, among them an alpha at the top of the index of Node. Add the offline check of the lockfile, and the advisories of its packages that are not development ones. Add `web/package.json` to the scope, and `npm` in `/web` to `.github/dependabot.yml`.
- [x] M02.TASK04: In `ci.yml`, set up Node from `NODE_VERSION`, with the cache of npm keyed on the lockfile, in `Fast CI Gate (PR)`. Add the job `Interface in a browser`, which runs `make test-ui` in the Chrome of the runner. In `release.yml`, add the job `interface` and the download and check of its artifact in `goreleaser` (decision 14). In `.goreleaser.yaml`, add the refusal without the bundle and the SBOM of the interface.
- [x] M02.VAL01 (AC-28, AC-01): In a clean worktree of the branch with the pinned Go and Node, `make build` builds the interface and then `bin/faber`.
  - `bin/faber ui --port 0` answers 200 with the built `index.html`, and `/theme.js` and `/favicon.svg` with their types.
  - Afterwards, `git status --porcelain` prints nothing and `go list ./...` names no package under `web/`.
  - After `make clean`, `internal/ui/dist/.gitkeep` is there and `go build ./...` passes.
  - `make build` passes with install scripts off, and the plugins of React, TanStack Router and Tailwind load on the Vite of Vite+.
  - With `bin/faber ui` serving on 3100, one request from `make web-dev` to `/api/project` answers 200.
- [x] M02.VAL02 (AC-29): `make web-check` passes, and the generated `api.gen.ts` equals what `TestAPIContract` writes. Four mutations each make `make web-check` fail and name the file:
  - a type error in a component;
  - a failing assertion;
  - a file of `web/src` out of format;
  - the minimum of coverage raised above the measured value.

  A field renamed in a struct of the API makes `TestAPIContract` fail until `api.gen.ts` is written again, and `tsc` then fails where the field is used.
- [x] M02.VAL03 (AC-30): `go test ./internal/versions` passes.
  - With `react` written as `^` plus its version, `make ci-fast` fails and names the package.
  - With the `vitest` override moved off the version `vite-plus` declares, the check of what follows Vite+ fails and names it.
  - With the row of `react` removed, it fails and names its version as unlisted.
  - With one `resolved` address of the lockfile moved to another host, the check of the lockfile fails and names the package.
  - `make versions-check` prints one row per direct dependency and one for Node, and states the advisories of the packages of the bundle.
- [x] M02.VAL04 (AC-31): `bin/faber` built by `make build` is at most 2,000,000 bytes larger than the binary of `main` at `164d559` built the same way, which is 11,911,328 bytes (measured in M02 from `git archive 164d559`; the plan first rounded it to 11,940,000). Both sizes are recorded.
- [x] M02.CLOSE01: These pass after the last edit:
  - `make ci-fast` exits 0;
  - `make release-check` passes;
  - `make release-snapshot` writes both SBOMs, and the one of the interface names `react` and no package of development;
  - `git diff --check` is clean.

  The evidence is recorded.

### M03: The list of specs

- [x] M03.TASK01: Build the list of specs (FR-09), Theme and the language of the labels, with their unit tests.
- [x] M03.TASK02: Write `scripts/test-ui.sh` as section 4 says, with its project, its server, `CHECK`, the assertion of the policy after every check, and the first checks:
  - the list, its filter and its order;
  - the empty project;
  - Theme kept after a reload.
- [x] M03.TASK03: Measure the time of `/api/specs` on a synthetic project of 200 specs, and record it.
- [x] M03.VAL01 (AC-11): `make test-ui` passes the checks of the list. Three specs appear, newest first:
  - the first shows `9 of 12` and an amber `CHANGES_REQUESTED`;
  - the second shows no count of a plan;
  - the third shows `unrecognized` with no zero.

  The filter leaves the matching row. Each row opens its spec, and the brand leads back with the filter as it was. The empty project names `faber spec new`. With the list sorted oldest first, the check of the order fails.
- [x] M03.VAL02 (AC-10): `make test-ui` passes, with no breach of the policy and no request to another host after any check. With an image of another host added to the list, the assertion fails after the first check. With a `<style>` element added by the shell, it fails too.
- [x] M03.CLOSE01: `make ci-fast` and `make test-ui` exit 0 after the last edit, `git diff --check` is clean, and the evidence is recorded.

### M04: One spec: the frame, the states, the Overview, Read and Sources

- [x] M04.TASK01: Add the route files of a spec and the validated query of each view (decision 8), the notices for what does not exist, and the restoring of the focus. Draw the frame of section 1 at both widths, with the tabs as links.
- [x] M04.TASK02: Add `states.ts`, the component that draws a state, and the one style of a selection. Add the unit test of contrast, which reads the tokens of `styles.css` and computes, in both themes:
  - the contrast of each ink against its own ground, the panel, the sunk ground and the selected ground;
  - the contrast of the ring of the focus against what surrounds it.
- [x] M04.TASK03: Build:
  - the Overview (FR-11, FR-12);
  - Read, with its outline, its source and the way to a line through `data-line` (FR-14);
  - Sources and Theme (FR-24);
  - the locks (FR-22);
  - reading again and a failed reading (FR-07, FR-28, decision 9).

  Add the unit tests of the sentence of the latest evaluation, of the lock rule, of the parts of the Overview and of the two notices of a failed reading.
- [x] M04.TASK04: Give every label of this milestone its Brazilian Portuguese, and add the checks of the suite for this milestone's criteria at the sizes they name.
- [x] M04.VAL01 (AC-12): `make test-ui` passes the checks of the start of the Overview and of Read: 180 px at most at 1366 × 768 and 200 px at most at 360 × 640, with a title of two lines. With 40 px added above the tabs, the check at 1366 × 768 fails and names the start.
- [x] M04.VAL02 (AC-13): In the lab, on `2026-12/14-latest-stable-versions`, the Overview shows:
  - the purpose with its line;
  - 21 criteria;
  - the counts of each milestone;
  - the final checks apart;
  - the three records;
  - each evaluation with its own verdict and revision;
  - four evidence entries.

  `make test-ui` passes the checks that each indicator and each part opens its view, and that Back returns to the Overview with the focus where it was. With the focus not restored, the check of the way back fails.
- [x] M04.VAL03 (AC-14): `make test-ui` passes on the review of three evaluations:
  - the sentence is amber and names the second evaluation, its revision, two open findings and the failed criterion;
  - the two findings stand above the purpose;
  - the pending evaluation is grey with no verdict;
  - the approval colors only its row.

  With the latest completed evaluation taken from the first in `Summarize`, `TestSummarizeCountsAndTheLatestEvaluation` and the check fail.
- [x] M04.VAL04 (AC-15): `make test-ui` passes:
  - the address of an item, opened in a new tab and after a reload, shows the same choice;
  - three choices are undone by three Backs and redone by three Forwards, each with the place and the focus of before;
  - an unknown item and an unknown spec each give their notice.

  With choices written by replacing the entry, the check of the three Backs fails.
- [x] M04.VAL05 (AC-16): `make test-ui` passes the checks of Read:
  - the outline of the requirements leads to each heading;
  - the source equals the file;
  - a diagnostic leads to its line;
  - an absent research says so.

  In the lab, the requirements of `2026-12/15-visualize-engineering-records` show ten sections.
- [x] M04.VAL06 (AC-23): `make test-ui` passes on the three specs: the locked tabs of each, the view each opens, the notice and the record it names, the address of a locked Plan, and no count of zero. With the lock of the Trace left out of the rule, its unit test and the check fail.
- [x] M04.VAL07 (AC-25, AC-26): `make test-ui` passes the checks of Sources in both themes and at both widths, and of Theme with its three choices kept after a reload.
  - On the `pt-BR` project, every label of the frame, the Overview, Read and Sources is in Portuguese and every token is as written. On the `en` project, no label is in Portuguese.
  - `tsc` fails when a label is removed from `pt-BR`.
- [x] M04.VAL08 (AC-09): `make test-ui` passes on the hostile record in Read, on the Overview and in Sources:
  - `window.ran` is undefined;
  - the three texts are shown as written;
  - the aligned table keeps its alignment;
  - no policy is breached.

  With the inert rendering of raw HTML removed in Go, the check fails on the text.
- [x] M04.VAL09 (AC-21): The unit test of contrast passes, with 4.5 or more for every ink and 3 or more for the ring of the focus.
  - With the light ink of amber set to `#c98a2b`, it fails and names amber on its ground.
  - The unit test of `states.ts` gives every token of FR-20 its tone, icon and word, and an unknown token its grey.
- [x] M04.VAL10 (AC-33): `make test-ui` passes:
  - with the server stopped and the focus given back, the item, the facts and the time stay, with the notice that names `faber ui`;
  - with a symbolic link under `specs/`, the notice gives the message of the inspection;
  - once it is removed, the notice goes.

  With the failed reading sent to the list, the check fails.
- [x] M04.CLOSE01: `make ci-fast` and `make test-ui` exit 0 after the last edit, `git diff --check` is clean, and the evidence is recorded.

### M05: The Plan at every width

- [x] M05.TASK01: Lay the Plan out as section 1 says: one scroll for the page, and each column that holds the index or the detail sticky, with a scroll of its own only when it is taller than the room under the frame.
- [x] M05.TASK02: Build the checklist (FR-16): one list in three sections with their counts, the filter with the count of each choice, and the final checks outside the count of the milestones. Build the detail of an item: its criteria with their latest results, its entries in record order, and the reason of a reopening in full.
- [x] M05.TASK03: At 760 px and under, show the list, then the item as a screen of its own. It has Back, its place in the list, and Previous and Next within the filter by decision 8. The way back restores the place and the focus.
- [x] M05.TASK04: Add the unit tests of the filter and of the waiting of a closure check, and the checks of the suite for this milestone's criteria, at 720 × 900 as well.
- [x] M05.VAL01 (AC-17): `make test-ui` passes on the plan of 19 milestones:
  - three columns at 1440 × 900;
  - two at 1117 × 1279, with the selector;
  - the detail of the last closure check stays on the screen;
  - the sections show 9, 6 and 4.

  In the lab, at 1366 × 768 and 1117 × 1279, `M05.VAL03` of `2026-12/14-latest-stable-versions` shows its mark, three entries in order, the reason of the reopening in full, and its criterion with its latest result, with the page not scrolled. One action opens the trace. With the detail not sticky, the check of the last closure check fails.
- [x] M05.VAL02 (AC-24): `make test-ui` passes at 360 × 640, 390 × 844 and 720 × 900:
  - the fifth item replaces the list and says its place;
  - Next and Previous move it;
  - Back returns to the list at the place it was left, with the focus on the fifth row;
  - with only open items shown, Next skips a marked one;
  - every control measures 44 by 44 px or more, and nothing scrolls sideways.

  With Next adding an entry to the history, the check of Back fails.
- [x] M05.VAL03 (AC-08): `make test-ui` passes. With an open item chosen, `bin/faber plan record` marks it in the scratch project, and the control to read again is pressed:
  - the row shows the mark;
  - the counts change;
  - Sources shows the new digest;
  - the time moves.

  The milestone, the item, the filter and the server are the same. A focus of the window reads again too. With the control reading only the list, the check fails.
- [x] M05.VAL04 (AC-12): `make test-ui` passes the checks of the start of the Plan at 1366 × 768 and at 360 × 640, with the checklist and the detail on the screen at 1366 × 768.
- [x] M05.CLOSE01: `make ci-fast` and `make test-ui` exit 0 after the last edit, `git diff --check` is clean, and the evidence is recorded.

### M06: The Trace, the Evidence and the Review at every width

- [x] M06.TASK01: Build the Trace (FR-17): the list of criteria with its filter, and the chain of the chosen criterion in four steps. Each entry shows its action in words, its line and its phase, and the results stand apart.
- [x] M06.TASK02: Build the Evidence (FR-18):
  - the table in record order;
  - the two filters with their counts;
  - a choice for the entries outside the recorded form;
  - the chosen entry beside the table, with the items it names.
- [x] M06.TASK03: Build the Review (FR-19):
  - the evaluations in record order, one shown at a time;
  - its findings in two groups, with their decisions;
  - the passage of a finding;
  - the results that are not a pass, and the passes behind their count.
- [x] M06.TASK04: At 760 px and under, give the three views their two screens on the parts of M05. Add the unit tests of the chain, of the filters and of the groups of findings, and the checks of the suite for this milestone's criteria, at 720 × 900 as well.
- [x] M06.VAL01 (AC-18): In the lab, on `AC-08` of `2026-12/14-latest-stable-versions`, the Trace shows:
  - two validations;
  - the reopening on `M05.VAL03` alone;
  - the action, line and phase of its three entries;
  - `PASS` with `CHANGES_REQUESTED` at `f0254f2`, in the step of the reviews.

  `make test-ui` passes the same checks on the synthetic spec, with no element that joins a result to an entry, and with the keyboard reaching each part in order. With the results drawn inside the entries, the check fails.
- [x] M06.VAL02 (AC-19): `make test-ui` passes the checks of the filters at 1440 × 900 and 720 × 900:
  - the counts of each filter add up to the rows;
  - a choice of each leaves their intersection;
  - clearing both restores the record order;
  - each item of the chosen entry opens in the Plan.

  With the entry outside the form left out of the counts, the check of the sums fails.
- [x] M06.VAL03 (AC-20): In the lab at 1440 × 900, on `2026-12/15-visualize-engineering-records`:
  - the third evaluation lists sixteen findings in rows of 48 px or less;
  - the fourth shows five open and fourteen resolved, `AC-13: FAIL` with its explanation, and 22 passes behind their count;
  - an opened finding shows its passage as written.

  `make test-ui` passes the same checks on the synthetic review. With rows of two lines, the check of the height fails.
- [x] M06.VAL04 (AC-24, AC-12): `make test-ui` passes the checks of the two screens of the three views at 360 × 640 and 390 × 844, and of the start of each view at both sizes.
- [x] M06.CLOSE01: `make ci-fast` and `make test-ui` exit 0 after the last edit, `git diff --check` is clean, and the evidence is recorded.

### M07: The interface as a whole

- [x] M07.TASK01: In the suite:
  - read every state of the spec that uses them all, in each view, in both themes;
  - choose the seven selections of AC-22;
  - walk the keyboard path of AC-27;
  - check the six views at 360 × 640, 390 × 844 and 720 × 900, with the focus after every choice;
  - check that nothing moves under reduced motion.
- [x] M07.TASK02: Give every label its Brazilian Portuguese, and check the `pt-BR` project across the six views. Remove what M01 to M06 left unused, in Go and in `web/`.
- [x] M07.VAL01 (AC-21): `make test-ui` passes:
  - every state has its tone, icon and token in each view and in both themes;
  - `FAIL` and `DEFERRED` never share a tone;
  - with the colors removed by a style of the test, every state keeps its icon and its word.

  With `DEFERRED` set to red in `states.ts`, the check and the unit test fail.
- [x] M07.VAL02 (AC-22): `make test-ui` passes:
  - the seven chosen elements have the same ground and ink;
  - the current tab has an underline and no ground;
  - no element has a colored border on one edge alone.

  With a border on the left of a chosen row, the check fails.
- [x] M07.VAL03 (AC-27): `make test-ui` passes the keyboard path at 1366 × 768 and at 360 × 640, with the focus visible and inside the screen at every step. With the ring of the focus removed from the links, the check fails.
- [x] M07.VAL04 (AC-24, AC-26, AC-12): `make test-ui` passes:
  - the six views are checked at both phone sizes and in a narrow desktop window;
  - every label of the six views is in Portuguese in the `pt-BR` project, and in English in the `en` one;
  - the start of each view is measured at 1366 × 768 and at 360 × 640.
- [x] M07.VAL05 (AC-10): `make test-ui` passes with the assertion of the policy after every check of the six views. With a `<style>` element injected by one view, the check that follows that view fails.
- [x] M07.VAL06 (AC-31): The size of `bin/faber` is measured again against 11,911,328 bytes, and stays within 2,000,000 more.
- [x] M07.VAL07 (AC-32): Every validation of M03 to M07 has recorded its mutation and the check that failed. The list is complete: each of AC-08 to AC-27 names at least one.
- [x] M07.CLOSE01: `make ci-fast` and `make test-ui` exit 0 after the last edit, `git diff --check` is clean, and the evidence is recorded.

### M08: The living documentation

- [x] M08.TASK01: Update the pages of section 3 and `README.md`:
  - how to follow a spec in a browser;
  - the section `faber ui` of the reference;
  - the package and the flow in the architecture;
  - the job of the bundle, the SBOM and Node in the guide to releases;
  - Node in the build from source.
- [x] M08.VAL01 (AC-06): `grep -rn 'preview render'` finds nothing outside ADR 0011 and ADR 0012 in `docs/`, `internal/templates/`, `.agents/`, `AGENTS.md`, `CONTRIBUTING.md`, `README.md` and `specs/README.md`.
  - `make docs-check` passes.
  - `scripts/go-test-nonempty.sh TestDocsReferences -count=1 -run '^TestDocsReferences$' ./internal/contract` passes once the anchor `#faber-preview-render` is gone.
- [x] M08.CLOSE01: `make ci-fast`, `make test-ui` and `make test-upgrade` exit 0 after the last edit, `git diff --check` is clean, and the evidence is recorded.

## 6. Final Integrated Validation

- [x] `make ci-full` and `make test-ui` pass on the last commit of the branch, and every criterion of the requirements is checked against it, in the lab and in the suite.
- [x] On the pull request, `Fast CI Gate (PR)`, `Harness upgrades` and `Interface in a browser` pass. With the owner's word, the ruleset of `main` requires `Interface in a browser` in place of `Snapshot in a browser`.
- [x] An independent review of the diff is recorded in `review.md`, and `faber-docs` has checked the documentation against the merged behavior.
- [x] The notes of release 0.4.3 describe the interface before that release is merged, with the owner's word.

## Evidence

- 2026-12-15 · Completed M01.TASK01, M01.TASK02, M01.TASK03, M01.TASK04, M01.TASK05, M01.TASK06, M01.TASK07, M01.VAL01, M01.VAL02, M01.VAL03, M01.VAL04, M01.VAL05, M01.VAL06, M01.VAL07, M01.VAL08, M01.CLOSE01 · local · working-diff · go test ./internal/spec: TestReviewKeepsEachDecision, TestPurposeIsTheFirstParagraphOfTheSummary, TestFindingEndsBeforeTheNextHeading, TestSummarizeCountsAndTheLatestEvaluation and TestNoSpecIsNotABrokenProject pass; six mutations of internal/spec (the claim condition of a finding end, a heading of any level, a quoted purpose, the first evaluation as the latest, a plan counted when not valid, the purpose guard) each failed its test. scripts/go-test-nonempty.sh passed 1 test each for the three TestUI&#42; tests, TestEmbeddedPreview, TestShippedSkillOperations and TestAdvertisedOperations in ./internal/cli, the fifteen server, API and render tests plus TestAPIServesConcurrentReaders under -race in ./internal/ui, and TestHarnessPortableText and TestOwnManagedFilesAreTheShippedOnes in ./internal/contract. FuzzAPIRequest ran 30 s, 4.7 million executions, no failure; its allowed statuses were measured by widening the set one at a time (206 and 416 for a range, 307 for a path the mux cleans, 400 for the target &#42;), and TASK05 now names that set. Twelve mutations, each restored and compared with cmp, failed their test: cancellation ignored (the server did not stop), a Listen before the resolution (an unknown spec named the taken port), the host check off (IPv6 loopback answered 200), the listener on 0.0.0.0 (printed http://&#91;::&#93;:port/), navigation reaching /api/, a write with its error ignored and a write that needs to succeed (serving changed the project), the shipped skill naming faber preview render again, the list in discovery order, script-src with unsafe-inline, the default table alignment (a style attribute) and links rendered (an &lt;a&gt; tag). Two weak spots found by them were fixed first: the printed address comes from the listener, and the no-write test also compares a writable tree. Lab: a binary with a one-page bundle served a committed copy of the fixture, every answer 200, git status --porcelain empty, exit 0 on SIGTERM; for 2026-12/14-latest-stable-versions the API agrees with faber status --json on the state, digest, 21 criteria and 52 + 5 items of each record and gives the purpose at line 9. A binary built by go build from a copy of the files Git would commit refused faber ui with both ways to get the interface, exit 1, and faber status listed 10 specs. bin/faber preview render x exited 64. make ci-fast exited 0 (coverage 92.6%, self-check 6 passed), make test-upgrade exited 0 and compares the updated faber-preview skill with the shipped one, git diff --check is clean, and bin/faber adr check 0012 reports recognized.

- 2026-12-15 · Completed M02.TASK01, M02.TASK02, M02.TASK03, M02.TASK04, M02.VAL01, M02.VAL02, M02.VAL03, M02.VAL04, M02.CLOSE01 · local · working-diff · Go 1.27.5, Node 26.15.0. make ci-fast exit 0 after the last edit (Go coverage 92.5%; web-check: vp check on 18 files, 22 tests, coverage 92/90/90.9/91.66 against 80). VAL01 in a clean worktree holding the exact tree (../.worktrees/faber/m02-clean): make build ran npm ci --ignore-scripts then vp build then go build; bin/faber ui --port 0 answered 200 for / (equal to the built index.html), /theme.js (text/javascript) and /favicon.svg (image/svg+xml), all no-cache; git status --porcelain was the same before and after; go list ./... gave 17 packages, none under web/; after make clean, dist/.gitkeep stayed and go build ./... passed; make web-dev on 5173 answered 200 for /api/project from bin/faber ui --port 3100; npm ls shows every plugin on vite@npm:@voidzero-dev/vite-plus-core@8.4.2000 and vitest 5.1.2. VAL02: TestAPIContract passes; a type error in routes/index.tsx, a failing assertion in app.test.tsx, labels.ts out of format and statements raised to 95 each made make web-check exit 2 and name the file (.work/tmp/m02-web-mutations.log); Project.name renamed to title made TestAPIContract fail, -update rewrote api.gen.ts, then vp check failed with TS2339 at src/routes/&#95;&#95;root.tsx:20 (.work/tmp/m02-rename.log). VAL03: go test ./internal/versions passes (Node index recorded with v27.0.0-alpha.0.3.0 at its top gives 26.15.0, a security release counts at once); react written ^19.3.1 made make ci-fast fail naming web/package.json:8 react; the vitest override at 5.1.1 failed naming vitest follows vite-plus; the row of react removed failed naming web/package.json:8 19.3.1; scheduler resolved from another host failed naming scheduler@0.28.0; make versions-check exit 0: Node and the 17 rows of web/package.json, three following vite-plus 1.10.0, 9 packages carried in the bundle, 53 current, 0 advisories. VAL04: bin/faber 12,247,200 bytes against 11,911,328 for git archive 164d559 built with make build, +335,872. CLOSE01: make release-check exit 0; make release-snapshot exit 0 wrote four archive SBOMs and faber-0.4.3-snapshot-interface.sbom.json, all five in the checksums, the interface one names react and 18 other packages and no development one (it names @types/react and csstype, marked devOptional); the snapshot binary serves / with 200; a build with -tags release fails without dist/app/index.html; make test-ui exit 0, and a wrong sheet, a wrong brand, another project and an inline style each failed it (.work/tmp/m02-ui-mutations.log); make test-upgrade exit 0; git diff --check clean.

- 2026-12-15 · Reopened M02.VAL03, M02.CLOSE01 · local · working-diff · The previous line miscounts the packages carried in the bundle: make versions-check lists 11, not 9. M02.CLOSE01 reopens with it.

- 2026-12-15 · Completed M02.VAL03, M02.CLOSE01 · local · working-diff · make versions-check exit 0 (.work/tmp/m02-versions-check.log): Node and the 17 rows of web/package.json, three following vite-plus 1.10.0, 11 packages carried in the bundle (@tanstack/history, query-core, react-store, router-core, store, cookie-es, isbot, scheduler, seroval, seroval-plugins, use-sync-external-store), 53 current, 0 advisories. The four mutations and the checks of CLOSE01 in the line before the previous one stand: no file changed since.

- 2026-12-15 · Completed M03.TASK01, M03.TASK02, M03.TASK03, M03.VAL01, M03.VAL02, M03.CLOSE01 · local · working-diff · make ci-fast exit 0 (Go coverage 92.5%; web: 69 tests, coverage 95.48/89.1/92.59/95.38); make test-ui exit 0, 5 checks (served, list, filter, empty&#95;project, theme) with the policy asserted after each: nothing refused, every resource from the origin of the page, no error; no faber server left listening after a full run or a refused CHECK name. The list reads the specs newest first as the server gives them, with 9 of 12 and an amber CHANGES&#95;REQUESTED, no count for requirements alone, unrecognized and no zero for the legacy spec; Theme keeps Dark after a reload; labels in en and pt-BR (labels.test.ts: same keys, every Portuguese label translated). Mutations, each run with CHECK and restored byte for byte (.work/tmp/m03-mutations&#42;.log): the list reversed failed list (newest first); CHANGES&#95;REQUESTED grey failed list (amber); a count without a recognized plan failed list (no count); the filter reading the ID alone failed filter (matching row); the brand without the filter failed filter (filter as it was); the empty project without faber spec new failed empty&#95;project; Theme not stored failed theme (kept after a reload); an image of example.com in the list and a &lt;style&gt; element in the shell each failed served with The policy refused part of the page. TASK03: /api/specs on 200 synthetic specs (112,503 bytes) answers in 0.040 s median over 11 readings (min 0.037, max 0.042), one spec in 0.007 s (.work/tmp/m03-measure.log). git diff --check clean.

- 2026-12-15 · Completed M04.TASK01, M04.TASK02, M04.TASK03, M04.TASK04, M04.VAL01, M04.VAL02, M04.VAL03, M04.VAL04, M04.VAL05, M04.VAL06, M04.VAL07, M04.VAL08, M04.VAL09, M04.VAL10, M04.CLOSE01 · local · working-diff · make ci-fast exit 0 (Go coverage 92.5%; web: 110 tests, coverage 95.35/87.54/94.38/95.1, with the unit tests of contrast, of one spec through the router, of the queries, of the facts and of the plural labels); make test-ui exit 0, 15 checks with the policy asserted after each (served, list, filter, empty&#95;project, theme, start, overview, standing, addresses, read&#95;record, locks, sources, language, hostile, outage). The suite reads a project in en with five synthetic specs (the busy spec with a title of two lines on a phone, requirements alone, a plan without its marker beside a recognized review, a hostile record with an aligned table, no recognized record) and one in pt-BR. Each validation failed under its mutation, restored byte for byte (.work/tmp/m04-mutations.log): VAL01, 40 px above the tabs, the start at 206 px, more than 180; VAL02, focus not restored, Back returns without the focus on line-indicator-criteria; VAL03, the latest evaluation taken from the first in Summarize, TestSummarizeCountsAndTheLatestEvaluation and the standing check fail; VAL04, choices that replace the entry, Back does not undo the choice; VAL05, the source without its line ends, not the file; VAL06, the Trace not locked by the plan, facts.test and the locks check fail; VAL07, a pt-BR label removed fails tsc with TS2741, a title written in English fails the language check on pt-BR, Sources without the digest fails; VAL08, raw HTML left to goldmark, the three texts are not on the page; VAL09, the light amber ink at #c98a2b, amber-ink on amber-ground in light 2.58; VAL10, a failed reading sent to the list, no notice in the view. In the lab (.work/tmp/ui-lab): the view starts at 166 px at 1366 x 768 and at 87 px at 360 x 640 with a title of two lines; the Overview of 2026-12/14-latest-stable-versions shows the purpose at requirements.md L9, 21 criteria, seven milestones with their counts and reopenings, the final checks 5 of 5 apart, three records, three evaluations with their own verdict and revision (f0254f2, 4a1663d, 69872f5) and the entries of lines 275, 273, 271 and 269; the requirements of 2026-12/15-visualize-engineering-records show ten sections in the outline. git diff --check clean.

- 2026-12-15 · Completed M05.TASK01, M05.TASK02, M05.TASK03, M05.TASK04, M05.VAL01, M05.VAL02, M05.VAL03, M05.VAL04, M05.CLOSE01 · local · working-diff · make ci-fast exit 0 (Go coverage 92.5%; web: 138 tests, coverage 95.77/87.7/95/95.63, with the unit tests of the checklist (state, waiting of a closure check, filter, groups, entries, latest result, place), of code spans and of the Plan through the router); make test-ui exit 0, 19 checks with the policy asserted after each (the 15 of M04, then dense, phone&#95;item, read&#95;again, plan&#95;start), the language check on two items of the Plan in en and pt-BR. The suite adds a dense plan of 19 milestones whose M07 has 9 tasks, 6 validations and 4 closure checks, with a review. Each validation failed under its mutation, restored byte for byte (.work/tmp/m05-mutations.log, .work/tmp/m05-mutations-filter.log): VAL01, the detail not sticky, the detail of M07.CLOSE04 leaves the screen; the reopening clamped, the check at 1366 x 768 fails; the toggle of an entry by its count of characters, the unit test of the toggle fails; VAL02, Next adding an entry, Back does not return to the list; Previous and Next outside the filter, the place 1 is not said; Next alone outside the filter, Next does not skip M07.TASK06; VAL03, the control reading only the list, the row does not show the mark; the focus listener removed, the focus does not read again; VAL04, the detail under the checklist, the checklist and the detail are not on the screen; TASK04, a closure check that never waits, checklist.test fails; a code span keeping its spaces, inline.test fails. In the lab (.work/tmp/m05-lab-val03.json): at 1366 x 768 and 1117 x 1279, with the page not scrolled, M05.VAL03 of 2026-12/14-latest-stable-versions shows its mark, AC-08 with PASS at 69872f5, its entries of lines 251, 263 and 265 in order on the screen and the reopening whole; one action opens /trace?ac=AC-08. git diff --check clean.

- 2026-12-15 · Completed M06.TASK01, M06.TASK02, M06.TASK03, M06.TASK04, M06.VAL01, M06.VAL02, M06.VAL03, M06.VAL04, M06.CLOSE01 · local · working-diff · make ci-fast exit 0 (Go coverage 92.6%; web: 170 tests, coverage 96.38/89.98/95.17/96.23, with the unit tests of the chain, of the two filters with their faceted counts, of the two groups of findings and of the three views through the router); make test-ui exit 0, 24 checks in 44 s with the policy asserted after each (the 19 of M05, then trace&#95;chain, evidence&#95;filters, review&#95;groups, views&#95;on&#95;a&#95;phone, views&#95;start), and the language check on the three views in en and pt-BR. Drift from the plan: FR-18 keeps an entry outside the form that faber plan record writes, so internal/spec now keeps it whole under no action, phase or revision; and AC-20 counts five open and fourteen resolved, so the Review groups the findings as open and resolved, a PARTIAL or OPEN decision staying with its open finding, and the Overview counts resolutions too. The suite adds 2026-12/10-evening-waitlist after the shapes of the two real specs. Lab at 1440 × 900: AC-08 of 2026-12/14-latest-stable-versions shows M04.VAL03 and M05.VAL03, the reopening on M05.VAL03 alone, its entries 251, 263 and 265 each with its action, line and phase, PASS with CHANGES&#95;REQUESTED at f0254f2 in the step of the reviews, no element joining a result to an entry, and the keyboard going criterion, validations, entries, results; 2026-12/15-visualize-engineering-records shows the 16 findings of evaluation 3 in rows of 44 px, 5 open and 14 resolved at evaluation 4, AC-13: FAIL with its explanation whole, Show the 22 that pass, and the passage of REV-024 as the record wrote it. Each validation failed under its mutation, restored byte for byte (.work/tmp/m06-mutations.log, .work/tmp/m06-mutations-first.log): VAL01, the results drawn inside the entries and a result the keyboard reaches first; VAL02, the entry outside the form left out of the counts, the phase ignored once an action is chosen, and an item opening the wrong milestone; VAL03, rows of two lines, every decision counted as resolved, the explanation cut to one line, and the passes shown before they are asked for; VAL04, the table kept beside an entry on a phone, the other findings kept beside the open one, and the Review starting 326 px down. git diff --check clean.

- 2026-12-15 · Completed M07.TASK01, M07.TASK02, M07.VAL01, M07.VAL02, M07.VAL03, M07.VAL04, M07.VAL05, M07.VAL06, M07.VAL07, M07.CLOSE01 · local · working-diff · make ci-fast exit 0 (Go coverage 92.6%; web: 177 tests, coverage 96.51/90.01/95.48/96.35); make test-ui exit 0, 29 checks with the policy asserted after each and now on every page a check leaves too: the 24 of M06, with views&#95;on&#95;a&#95;phone renamed detail&#95;screens and widened to the Plan and to 720 x 900 with the focus on the way back after each choice, then every&#95;state&#95;marks, one&#95;selection, keyboard&#95;path, six&#95;views and still. The suite adds 2026-12/09-every-state, whose plan and review use every state of FR-20. TASK01 found and fixed: the Overview tab stayed current under every view (now exact); the milestones opened past the right edge at 360 px (now an anchored area that stays on the screen and scrolls); the ring of the focus was cut at the edges of the two bars (now drawn inside them) and a control reached by Tab could sit under the bar of the views (scroll padding); a recognized record said its state by its icon alone (now in words for a screen reader); the line of a result measured 21 px wide; the list marks the spec the reader comes back from. TASK02: every label has its pt-BR (labels.test: same keys, each translated); removed the label chooseEvaluation, recordOf, the traceFilters constant and its type, eight exports nothing imports, and RequirePrepared with its test, unused since the snapshot left in M01 (deadcode finds nothing else outside internal/versions, whose checks run as tests by design); architecture.md cites TestCleanGuardsOnlyTheDeletion in its place. Each validation failed under its mutation, restored byte for byte (.work/tmp/m07-mutations.log): VAL01, DEFERRED red fails every&#95;state&#95;marks (DEFERRED is red with circle-x) and states.test, and an item state without its word fails the reading without colors; VAL02, a stripe on the left of a chosen row and the Overview tab current under every view; VAL03, the ring taken from the links, the ring drawn outside the bars, the milestones placed as before, and each scroll padding removed; VAL04, the focus left on the list after a choice, the line of a result under 44 px, and a text written in the Trace in place of a label; VAL05, a style element put in by the Evidence fails at the next page with The policy refused part of the Evidence; NFR-09, the brand moving on its own fails still. VAL06: bin/faber 12,394,656 bytes, 483,328 over 11,911,328, within 2,000,000. VAL07: each of AC-08 to AC-27 names a mutation that failed its check: AC-08 M05.VAL03; AC-09 M04.VAL08; AC-10 M03.VAL02 and M07.VAL05; AC-11 M03.VAL01; AC-12 M04.VAL01, M05.VAL04 and M06.VAL04; AC-13 M04.VAL02; AC-14 M04.VAL03; AC-15 M04.VAL04; AC-16 M04.VAL05; AC-17 M05.VAL01; AC-18 M06.VAL01; AC-19 M06.VAL02; AC-20 M06.VAL03; AC-21 M04.VAL09 and M07.VAL01; AC-22 M07.VAL02; AC-23 M04.VAL06; AC-24 M05.VAL02, M06.VAL04 and M07.VAL04; AC-25 the Theme of M03 and M04.VAL07; AC-26 M04.VAL07 and M07.VAL04; AC-27 M07.VAL03. git diff --check clean.

- 2026-12-15 · Completed M08.TASK01, M08.VAL01, M08.CLOSE01 · local · working-diff · The reference of the CLI gains a section faber ui (the address, the seven addresses of the views with their queries, Sources, the labels, the refusals with their exit codes 1 and 64 and their HTTP statuses 403 and 405, measured on bin/faber), drops faber preview render from the table of commands, its section and the table of JSON fields, and faber preview check defines a preview as a mockup. The lifecycle, the skills, the manifest, the workspace and README.md lead to faber ui; the architecture gains the package internal/ui, the arrow ui to spec, a section on the interface with its flow in Mermaid, and TestAPIContract among the claims; the guide to releases gains the SBOM of the interface, the release tag, the job interface and Node for the local targets, and names Interface in a browser; the installation builds with Go, Node and Make, and says what go build and go install lack. The shipped specs/README.md still said the skill reads an offline snapshot: it and its copy name faber ui, and bin/faber update moved its digest in .faber.json. In the portal, the sequence of the interface, the import map and the pair of the release pipeline read at 1440 px. VAL01: grep -rn &#39;preview render&#39; over docs/, internal/templates/, .agents/, AGENTS.md, CONTRIBUTING.md, README.md and specs/README.md finds nothing outside ADR 0011 and ADR 0012 (exit 1); make docs-check exit 0 (TestDocsReferences: 44 files, 385 links, 175 anchors, 105 cited tests); TestOwnManagedFilesAreTheShippedOnes and TestHarnessPortableText pass. CLOSE01: make ci-fast exit 0 (Go coverage 92.6%, web 177 tests), make test-ui exit 0 (29 checks), make test-upgrade exit 0, git diff --check clean.

- 2026-12-16 · Final validation · local · 594aa17 · make ci-full exit 0 (Go coverage 92.6%; web 186 tests, statements 97.01%; govulncheck clean; the harness upgrades pass) and make test-ui exit 0 (29 checks) on 594aa17, the last commit that changes code; the commits after it change review.md and plan.md alone. git diff --check main..HEAD is clean and bin/faber is 12,402,848 bytes, 491,520 over main. Six evaluations in review.md trace AC-01 to AC-33; the last, APPROVED at 594aa17, gives 32 PASS and AC-32 DEFERRED to the pull request. REV-001 to REV-018 are resolved, each with a test that fails without its fix, except REV-014: two local commits dropped the executable bit of scripts/test-ui.sh, and rewriting them would orphan the revisions that four evaluations cite. faber-docs checked docs/ and README.md against the behavior: docs/reference/cli.md now says how a page reads again and what a failed reading keeps, the section reads well on the portal at 1440 px, and make docs-check exits 0.
- 2026-12-16 · Final validation · ci · e802c6c · Pull request 39, run 49721452996: `Fast CI Gate (PR)`, `Harness upgrades` and `Interface in a browser` pass, the last in the Chrome of the runner. Its first two runs at f3acded failed the second Back of `addresses`: the router keeps the place of an entry only after it has seen the page scroll, and the key came before the next frame. 44e7ab3 makes a wait that fails say what the page showed (the focus was right and the place 0, not 40); e802c6c lets a frame pass between the scroll and the key, as a person's scroll does, and the check passes even when the choice follows that frame at once, and fails as on the runner without it. `make test-ui` passes 29 checks locally at e802c6c. The ruleset of main now requires `Fast CI Gate (PR)` and `Interface in a browser`, and nothing else in it changed.
- 2026-12-16 · Final validation · release · be5e373 · After pull request 39, the generated notes of release 0.4.3 (pull request 36) listed 65 entries, among them a command this spec removed and every fix of its review. They were rewritten by hand in the body of the pull request, from which the release takes its notes, and in the 0.4.3 section of CHANGELOG.md: the interface of faber ui leads, faber-preview reads a spec in it, and only fixes of released behavior remain. The owner approved them before the merge. Release v0.4.3 (run 49787840079) carries those notes, its checksums verify with cosign against release.yml, and its archives hold THIRD_PARTY_NOTICES.
