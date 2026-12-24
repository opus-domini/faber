<!-- faber:requirements v8 en -->

# Requirements — serve spec interface

- **Track** architectural
- **Status** unrecorded

The owner chose the local interface on 2026-12-15. Section 10 preserves the proposed defaults.

Scope references added on 2026-12-18. The original decisions, evidence and line citations describe the records at the time of the work.

## 1. Summary and Problem

`faber preview render` writes the snapshot of a spec: one HTML file under `.work/tmp/previews/`, opened from disk, with the records, the plan, the trace of each criterion, the evidence and the reviews. The spec `2026-12/15-visualize-engineering-records` delivered it, and ADR 0011 recorded its shape: one file, offline, with a page written by hand in HTML, CSS and JavaScript.

Three things are wrong with that shape for the person who follows a spec.

- **The file is frozen.** A plan changes with every `faber plan record`. The reader runs the command again and reloads to see one more mark.
- **It holds one spec.** Going from one spec to another means going back to the terminal for another file. `faber status` lists the specs, and no page does.
- **The page is hard to grow.** It is 1,480 lines of CSS and 1,402 lines of JavaScript with no types, no components and no test of its own. Its only tests drive a browser. On 2026-12-15 the owner approved a redesign of every view on a design canvas of fourteen screens. Four of its seven milestones were built on the hand-written page, in a branch that was not merged, and each view needed its own list, detail, filter and restoring of place written from nothing.

On 2026-12-15 the owner decided to replace the snapshot. Faber serves an **interface**: an application built with React, embedded in the binary and served on the loopback address by one command, as the other Go products of the organization do. The interface is the one way to read a spec in a browser. It lists the specs of the project and shows each one in the six views the owner approved. An offline file can later be exported from it. That export is not part of this spec.

This record states the decision as behavior that can be checked: the command, the server and what it refuses, the data, the views, the build that puts the interface in the binary, and the removal of the snapshot. It restates the approved redesign in words, so it stands without the canvas and without the branch.

## 2. Current Context (Repository Evidence)

The facts below are those of `main` at `164d559`.

- **The snapshot is a file that a command writes.** `preview.Render` requires the prepared workspace (`internal/preview/render.go:36`) and writes `.work/tmp/previews/<id>/index.html` (`render.go:39`). The help of the command says how to refresh it: "Rerun and reload the same URL to see changes" and "No browser or server starts" (`internal/cli/render.go:17`). A checkout without the workspace marker is refused, although reading a spec writes nothing but the page.
- **The page is embedded source.** `render.go:62` to `render.go:77` embed `index.html`, `style.css` and four scripts. They are joined into one inline script, whose hash goes into the content security policy (`render.go:147`). There is no package manifest, no type check and no unit test of the page. `scripts/test-preview.sh` (464 lines) drives a browser over the file.
- **Record content is inert.** `internal/preview/reader.go:26` renders links, images, automatic links and raw HTML as literal text. The page loads nothing and runs nothing from a record.
- **The page has no list.** `faber status` lists the nine specs of this repository in the terminal. A snapshot holds the one spec it was rendered for.
- **ADR 0011 declined a server.** `docs/internals/adr/0011-offline-spec-snapshots.md:26` lists "Serve a repository catalog" among the alternatives: "A running process and a browsing scope across multiple specs add lifecycle and access decisions a single reading does not need." Line 16 says that "The binary supplies the reader, styles and script." The owner's decision reverses the first and changes the second.
- **Faber already serves on loopback.** `portal.Serve` (`internal/portal/portal.go:142`) listens on `127.0.0.1`, serves `docs/` with `http.FileServerFS`, prints `Serving documentation at http://<address>/` and stops on cancellation. `faber docs serve` takes `--port`, 3000 by default and 0 for a free one (`internal/cli/operations.go:148`), and refuses `--json` (`internal/cli/cli.go:284`). That server checks neither the method nor the `Host` of a request.
- **The facts are an inspection.** `faber status <id> --json` prints the report of `internal/spec`. `describe` in `internal/preview/render.go` adds what the page shows: the rendered content, the source, the sections, the criteria, the milestones, the items, the evidence entries and the evaluations of each record. The page lacks three facts the approved redesign shows: the purpose of the spec, the decisions an evaluation records for earlier findings, and the passage of a finding.
- **The build is Go alone.** `make build` needs Go. `CONTRIBUTING.md:22` says of the tools of the gate that "Nothing else is required for `make ci-fast`". Node is in `mise.toml` only to install `agent-browser`, the driver of the browser checks. `.goreleaser.yaml` runs no hook before the build, and `release.yml` sets up Go, Syft and Cosign.
- **Every version is governed.** ADR 0010 and `internal/versions` fail `make ci-fast` when a file that ships or builds Faber names a version the inventory does not list, and `make versions-check` refuses a release with a pin behind its latest stable version. The inventory already reads npm packages: Docsify, Prism, Mermaid and `agent-browser`. Dependabot reads `gomod` and `github-actions`, with seven days of cooldown.
- **A required check runs the browser suite.** The job `Snapshot in a browser` (`.github/workflows/ci.yml:82`) runs `make test-preview` on every pull request, and the ruleset of `main` requires it beside `Fast CI Gate (PR)`.
- **The shipped harness names the command.** The skill `faber-preview` and its copy under `internal/templates/assets/harness/` tell an agent to run `faber preview render` and say "Do not start a server". The template of `specs/README.md` names the command too. `faber preview check`, in `internal/portal/preview.go`, verifies a mockup and does not depend on the snapshot.
- **No release carries the snapshot.** The latest release is `v0.4.2`, and its tree has no `internal/preview`. Removing `faber preview render` breaks no installed binary.

## 3. Goals

- G-01: **One command opens every spec of the project in a browser.**
- G-02: **The reader sees the records as they are now**, without rendering anything again.
- G-03: **A spec reads in the six views the owner approved**: Overview, Read, Plan, Trace, Evidence and Review.
- G-04: **The interface is made of typed components with tests of their own.**
- G-05: **An adopter still needs one binary and nothing else**: no Node, no network, no file beside it.
- G-06: **There is one way to read a spec in a browser.** The snapshot and its command go.

```mermaid
flowchart LR
    W["web/<br/>React, TypeScript, Tailwind"] -->|"make build"| D["bundle<br/>generated, not committed"]
    D -->|"go:embed"| B["faber binary"]
    B -->|"faber ui"| S["server on 127.0.0.1<br/>GET only, read only"]
    S -->|"the interface"| R["browser"]
    R -->|"GET /api/..."| S
    S -->|"the inspection of faber status"| F["specs/ of the project"]
```

```text
The project                                One spec, every view
+----------------------------------------+ +-----------------------------------------------------------------+
| FABER  project           Read 14:10  ↻ | | FABER  2026-12/15-slug          Read 14:10  ↻   Sources   Theme |
+----------------------------------------+ +-----------------------------------------------------------------+
| filter by ID or title                  | | title  [Criteria 23] [Plan 15 of 15] [Final 2 of 2] [Review]    |
| 2026-12/15-slug  title    15 of 15  OK | | Overview | Read | Plan | Trace | Evidence | Review              |
| 2026-12/14-slug  title     9 of 12     | +-----------------------------------------------------------------+
| 2026-12/13-slug  unrecognized          | | the view                                                        |
+----------------------------------------+ +-----------------------------------------------------------------+
```

## 4. Out of Scope (Non-Goals)

- NG-01: **An offline file.** The interface exports nothing in this spec. A later spec can add an export of one spec as one file.
- NG-02: **Writing.** The interface changes no record, no mark and no file. Marking an item stays with `faber plan record`.
- NG-03: **Anything beyond loopback.** No other network interface, no authentication, no TLS. A reader on another machine forwards the port.
- NG-04: **A background service.** The command serves while it runs. Nothing installs, starts or stops a daemon, and the command opens no browser.
- NG-05: **More than one project in one process.**
- NG-06: **The portal.** `faber docs serve` and the Docsify site stay as they are. Neither server links to the other.
- NG-07: **Mockups.** `faber preview check` and the mockups of the skill stay as they are.
- NG-08: **Search in the text of the records, pushed updates, notifications.** The interface reads again when asked. No watcher follows the files.
- NG-09: **A print layout or a PDF.**
- NG-10: **The addresses of the snapshot.** No release carried `#plan?m=...`, so the interface does not read them.
- NG-11: **The grammar of the records** and what `internal/spec` reads from them, apart from the three facts of FR-06.

## 5. Functional Requirements

The command and the server:

- FR-01 (G-01): Add `faber ui [id-or-slug]` to the spec commands. It finds the adopted project as every command does, serves the interface on `127.0.0.1` until interrupted and prints one line, `Serving the interface at <address>`. `--port` chooses the port as in `faber docs serve`: a number, or 0 for a free one. With an ID or a unique slug, resolved by the rules of `faber status`, the printed address is that of the spec. An argument that resolves to no spec is refused with the message of `faber status` before anything listens. An interruption stops the server and exits 0. Like `faber docs serve`, the command refuses `--json`.
- FR-02 (G-01): The server answers `GET` and `HEAD` alone, and only a request whose `Host` is `127.0.0.1` or `localhost` at the port it listens on. It refuses every other request before it reads anything of the project. It sends no header that lets a page of another origin read an answer.
- FR-03 (G-01): The server reads the project and writes nothing: no file in the project or under `.work/`, and no Git operation. It needs no prepared workspace. It reads through the confined root the other commands use, and rejects a symlink in a path it reads.
- FR-04 (G-05): A binary built without the interface refuses `faber ui` with one message that says how to get one that has it, exits 1 and listens on nothing. Every other command of that binary works.
- FR-05 (G-06): Remove `faber preview render`, the page of the snapshot and its files. `faber preview` keeps `check`, and its help no longer describes a snapshot.

The data:

- FR-06 (G-01): Serve the list of the specs and each spec as JSON under `/api/`, from the same inspection as `faber status` and the checks. A spec carries what the snapshot carried: for each record its path, state, digest, diagnostics, title, sections, rendered content and source text; the criteria; the milestones, the items and the final checks with their marks, lines and declared criteria; the evidence entries; the evaluations with verdict, phase, revision, results and findings. It also carries three facts the inspection gains: the purpose of the spec, which is the first paragraph of the summary of its requirements, with its line; the decisions each evaluation records for earlier findings; and the passage of each finding. A path under `/api/` that names nothing answers 404 as JSON.
- FR-07 (G-02): Every answer reflects the files as they are when the request arrives. The interface shows the time it last read a spec. It reads again when the reader asks with one control, and when the window gets the attention of the reader back. Reading again keeps the view, the selection and the filters.
- FR-08: Record content stays data. The server renders it as the snapshot does, with links, images and raw HTML as literal text, and the interface shows it without running or loading anything a record names.

The project:

- FR-09 (G-01): The address `/` lists the specs of the project, newest first. Each row shows the dated ID, the title, the state of each record, the marked and total items of the plan, and the latest verdict with its revision, wherever the inspection gives them. A text filter narrows the list by ID or title. A spec whose records are not recognized is listed with the state of each record and no count. A project with no spec says so and names `faber spec new`. Each row opens its spec.

One spec:

- FR-10: Draw the same frame above every view of a spec: the bar of the page (the brand, which leads to the list; the dated ID; the time of the last reading with the control to read again; Sources; Theme), one line for the spec (its title and four indicators: Criteria, Plan, Final checks, Review) and the tabs. Each indicator shows its count or its verdict and leads to its view. Nothing else sits between the top of the page and the view.
- FR-11 (G-03): Open a spec on the Overview. It shows, in this order: one sentence on the latest evaluation, with its verdict, revision and open findings; the purpose of the spec with the line it comes from; each milestone with its marked and open counts and how many times it was reopened; the final checks, apart from the milestones; each record with its path and what the inspection counted in it; every evaluation with its verdict, revision, findings and results; and the latest four evidence entries with a way to all of them. Every part leads to the view that holds its detail.
- FR-12: When the latest completed evaluation left findings open, list them on the Overview before the purpose, each with its ID, severity and title. When the latest evaluation is pending, say so and show the last completed one beside it, without lending it the pending revision.
- FR-13 (G-03): Order the tabs as Overview, Read, Plan, Trace, Evidence and Review, for the pointer and for the keyboard. Every view has an address under `/specs/<YYYY-MM>/<DD-slug>`: the Overview at that address, then `/read/<record>`, `/plan`, `/trace`, `/evidence` and `/review`. The address also carries every selection and every filter. Opening an address in another tab shows the same view, selection and filters, and so does reloading. The Back and Forward of the browser undo and redo each choice, and restore the place and the focus the reader left. An address that names a spec, an item, a criterion, an entry or an evaluation that does not exist opens the nearest view that does, with one notice that says what was not found.
- FR-14 (G-03): In Read, show each record in full: headings, lists, tables, quotations and code blocks, with an outline of its headings and the source Markdown on request. A diagnostic and every reference to a line lead to that line. A record that is absent says so.
- FR-15 (G-03): In the Plan, at a width that holds them, set the milestone index, the checklist of the chosen milestone and the detail of the chosen item side by side: three columns while the checklist keeps at least 420 px, and two with the index as a searchable selector under that. The page has one vertical scroll. A column scrolls on its own only when it is taller than the room under the frame, and the detail of the chosen item stays on the screen wherever its row is.
- FR-16: The checklist of a milestone is one list in three sections, tasks, validations and closure checks, each with its count, under a filter of all, open and reopened items that shows how many each choice holds. The final checks use the same rows, outside the count of the milestones. The detail of an item shows its mark, its text and its line; each criterion it declares, with the result the latest completed evaluation gave it, the revision of that evaluation and a way to its trace; and its evidence entries in record order, with the reason of a reopening in full. An item that declares no criterion or has no entry says so.
- FR-17 (G-03): Show the trace of a criterion as one view, in four steps: the criterion, the validations that declare it, the evidence entries of each validation, and the results each evaluation gave the criterion. Every entry shows its action in words, its line and its phase. The results stand apart from the entries, each with its revision and its verdict, and no line connects a result to an entry.
- FR-18 (G-03): Show the evidence as a table in record order, with the line, the action, the items, the phase, the revision and the start of the text of each entry. Two filters narrow it, by phase and by action, and each choice shows how many entries it holds. The chosen entry opens beside the table with its whole text and the items it names, each leading to the Plan. An entry that is not in the form `faber plan record` writes stays in the table under no action.
- FR-19 (G-03): In the Review, list the evaluations in record order and show one at a time. Its findings are rows of one line, with ID, severity and title, in two groups: the findings open at that evaluation and the findings it decided, each with its decision. A row opens the passage of the finding and the text of the decision. Of the criteria, the results that are not a pass are listed with their explanation. The passes stand behind their count and open on request.

- FR-20: Give every state one tone, one icon and its own word, as the table below sets. A token of a record is printed as the record writes it. A tone is never the only sign of a state.

  | Tone | Meaning | States |
  |---|---|---|
  | Green | done or approved | a marked item, `Completed`, `PASS`, `APPROVED`, `RESOLVED` |
  | Amber | the work goes on | `Reopened`, an item that waits for another, `DEFERRED`, `CHANGES_REQUESTED`, `PARTIAL`, `MAJOR` |
  | Red | failed or blocked | `FAIL`, `MISSING`, `BLOCKED`, `BLOCKER` |
  | Grey | not started, or informative | an open item, `PENDING`, `OPEN`, `MINOR`, `SUGGESTION` |
  | Blue | selection and links | never a state |

- FR-21: Mark a selection in one way everywhere: a tinted ground with blue ink, for a row, an entry, a node, an evaluation and a segment of a filter. A tab is marked by an underline. No state or selection is marked by a colored stripe along one edge.
- FR-22: Lock a view when the inspection gives it nothing to show. Plan and Evidence need a recognized plan. Trace needs recognized requirements and a recognized plan. Review needs at least one evaluation. The Overview is locked when no record is recognized, and the spec then opens in Read. A locked tab is not a link, carries a lock beside its name and says why in words. One notice says which views are locked and why, and leads to the diagnostics in Sources. An address that names a locked view opens the entry of the spec with that notice.
- FR-23: At 760 px and under, keep the six views in a bar fixed to the bottom of the screen and the time of the last reading in the bar of the page. A view shows its list first. Choosing an item of a milestone, an evidence entry, a finding or a node opens its detail as a screen of its own, with a way back and a way to the previous and the next of the same list, within its filter. Going back restores the place and the focus the reader left. Every control is at least 44 px wide and 44 px tall.
- FR-24 (G-02): Sources shows the path, state, digest, lines and diagnostics of each record, with the state marks of the views. Theme offers System, Light and Dark, changes nothing else on the screen and is remembered for the next visit.
- FR-25: Write every label of the interface in English and in Brazilian Portuguese. The interface follows the language of the specs of the project, as the template of the records does.

The build:

- FR-26 (G-04): Keep the source of the interface in `web/`: React, TypeScript in strict mode and Tailwind, built by Vite into the directory that the binary embeds. The built bundle is generated and never committed, and a placeholder keeps the Go package compiling in a clone that has not built it. `make build` builds the interface and then the binary, and a release is built the same way.
- FR-27 (G-04): `make ci-fast` also checks the types, the lint, the format and the unit tests of the interface, with a minimum of coverage. A browser suite drives the served interface with `agent-browser` in place of `make test-preview`, and every pull request runs it as a required check.

When a reading fails:

- FR-28 (G-02): A reading that fails keeps the view, the selection, the last facts and the time they were read, and says why in one notice: the server does not answer, with the command that starts it again, or the inspection failed, with its message. The notice goes when a reading succeeds. A failed reading never leads elsewhere. Only the first reading of an address that names no spec leads to the list (FR-13).

## 6. Non-Functional Requirements and Invariants

- NFR-01 (G-05): A release binary carries the whole interface. Running it needs no Node, no file beside the binary and no network. A page of the interface requests nothing outside the address it was served from: no script, style, font or image of another origin.
- NFR-02 (G-02): The interface derives nothing from Markdown. Every count, link and state on it comes from the inspection that `faber status` and the checks share, and for the same files the API and `faber status --json` agree. Two readings of unchanged records give the same answer, apart from the time of the reading.
- NFR-03: A checkbox reports a mark, a validation link reports coverage and a verdict belongs to its stated revision. The interface never infers that a test ran, that the current checkout is approved, that work may proceed, or a percentage of completion for a spec.
- NFR-04: Nothing a record contains runs or loads in the browser. The server sends a content security policy that allows scripts and styles of its own origin alone, and no inline script.
- NFR-05 (G-05): Nothing about the project leaves the machine. The server listens on loopback alone, and neither it nor the interface sends a request elsewhere.
- NFR-06: In both themes, the ink and the icon of every state have a contrast of at least 4.5 to 1 against their ground, and the ring of the focus at least 3 to 1 against what surrounds it.
- NFR-07: Every control is reachable by keyboard in the order it is read. After every choice the focus is visible and inside the screen, at 360 × 640, 360 × 900, 1366 × 768 and 1440 × 900.
- NFR-08: No view scrolls sideways at 360 or at 1440 px. A wide table or a block of code scrolls inside its own box.
- NFR-09: Nothing on a page moves on its own. A transition is off for a reader who asks for reduced motion.
- NFR-10: ADR 0010 holds for the interface. Every direct dependency in `web/package.json` is written as an exact version, listed in the inventory and compared by `make versions-check`, and a dependency the bundle carries counts as one a browser loads. The lockfile is committed and every build installs from it alone. Node is pinned where the other tools are. Dependabot reads the npm manifest with the same cooldown.
- NFR-11 (G-05): The plan names every direct dependency of the interface and what it is for. The binary grows by at most 2 MB over the 11.9 MB of today.
- NFR-12 (G-04): A test of the interface asserts what a reader can observe. Each check of the browser suite is shown to fail when the behavior it names is taken away.

## 7. Acceptance Criteria

The command and the server:

- AC-01 (FR-01): Start and stop the local interface
  - Given an adopted project with two specs
  - When `faber ui --port 0` runs
  - Then it prints `Serving the interface at http://127.0.0.1:<port>/`
  - And a `GET` of that address answers 200 with the interface
  - And `/api/specs` lists both IDs, the newer first
  - When the process is interrupted
  - Then it exits 0 and the port no longer accepts a connection
  - When I run `faber ui <slug>`
  - Then it prints the address `/specs/<YYYY-MM>/<DD-slug>` of that spec

- AC-02 (FR-01): Reject invalid UI invocations

  #### Scenario Outline: Exit codes for invalid arguments

  - Given an adopted project
  - When I run `faber ui <arguments>`
  - Then the command exits with code `<code>`

  ##### Examples:

  | arguments    | code |
  | ------------ | ---- |
  | --port 70000 | 64   |
  | --json       | 64   |
  | no-such-spec | 1    |

  #### Scenario: Unknown spec

  - Given an adopted project with no matching spec
  - When I run `faber ui no-such-spec`
  - Then I see the same message as `faber status no-such-spec`
  - And no listener starts

  #### Scenario: Unadopted directory

  - Given I am outside an adopted project
  - When I run `faber ui`
  - Then I see the same project error as for other commands

  #### Scenario: Occupied port

  - Given the requested port is in use
  - When I run `faber ui` on that port
  - Then the command exits with code 1
  - And the error names the port

- AC-03 (FR-02, NFR-05): Confine access to the local server
  - Constraint: A connection to an address of the machine that is not loopback is refused. Binding to every interface fails this check even if all others pass.
  - Given the server on port P
  - When I send a request with `Host: example.com`
  - Then it answers 403 and its body holds no byte of the project
  - When I send `POST`, `PUT`, `DELETE` and `OPTIONS` to `/api/specs`
  - Then each answers 405
  - When I send a `GET` with `Origin: https://example.com`
  - Then it gets no `Access-Control-Allow-Origin`
  - When I request an ID containing `..`, plain or encoded
  - Then it answers 404 and reads no file outside `specs/`

- AC-04 (FR-03): Serve without preparing or modifying the checkout
  - Given a clone that never ran `faber work prepare`
  - When I run `faber ui`
  - Then the interface is served
  - When I open every view of two specs
  - Then `git status --porcelain` prints nothing
  - And no file of the project or `.work/` was created or changed

- AC-05 (FR-04): Explain a binary built without the interface
  - Given a binary built with `go build ./cmd/faber` in a clean clone
  - When I run `faber ui`
  - Then it exits 1 and explains that the binary lacks the interface and how to get one that has it
  - But it opens no port
  - And `faber status` and `faber check` work in that binary

- AC-06 (FR-05): Retain only the mockup check
  - Constraint: No file under `docs/`, shipped skill or template names `faber preview render`, apart from ADR 0011 and the changelog.
  - When I run `faber preview render expire-stale-reservations`
  - Then it exits 64 as an unknown command
  - When I run `faber preview check`
  - Then it accepts a valid mockup
  - But it refuses one that loads a remote script

The data:

- AC-07 (FR-06, NFR-02): Match the API to the inspected records
  - Given `2026-12/14-latest-stable-versions`
  - When I compare the API answer with `faber status <id> --json`
  - Then the state and digest of each record, the criteria, items and marks agree
  - And the spec carries the first paragraph of its summary as its purpose with the line it starts on
  - When I compare the API list with `faber status --json`
  - Then the IDs are the same in the opposite order

- AC-08 (FR-07): Refresh the plan in place
  - Given a spec open in the Plan with an open item chosen
  - When `faber plan record` marks that item in another terminal
  - And the reader presses the control to read again
  - Then the row shows the mark and the counts of the milestone and spec line change
  - And the digest of `plan.md` in Sources is the new one and the time of the last reading moves
  - And the chosen milestone, item and filter are the same
  - But the command was not restarted
  - When the window loses focus and regains it
  - Then the view reads again

- AC-09 (FR-08, NFR-04): Display hostile text without executing it
  - Given requirements whose text holds `<script>window.ran = 1</script>`, `<img src="https://example.com/x.png" onerror="window.ran = 1">` and a link to `javascript:window.ran = 1`
  - When Read, the Overview and Sources show that record
  - Then `window.ran` is undefined, the browser made no request to another host, and the three texts are on the page as written.

- AC-10 (FR-02, NFR-04): Restrict requests to the local origin
  - Constraint: Every server answer carries a content security policy whose `default-src` is `'self'` and which allows no inline script.
  - When I open the list and six views of a spec in both themes
  - Then the browser makes requests to `http://127.0.0.1:<port>` alone

The project:

- AC-11 (FR-09): List specs without inventing progress

  #### Scenario: Browse and filter three specs

  - Given one spec has 9 of 12 plan items marked and a latest verdict of `CHANGES_REQUESTED`
  - And a second has requirements only
  - And a third has no recognized record
  - When I open the list
  - Then all three appear newest first
  - And the first shows its title, `9 of 12` and an amber verdict
  - And the second shows its title without a plan count
  - And the third says `unrecognized` for its records
  - But the third shows no zero
  - When I type part of a title
  - Then the matching row remains
  - When I select any row
  - Then that row opens its spec
  - When I select the Faber brand
  - Then the list returns with the filter preserved

  #### Scenario: An empty project

  - Given the project has no specs
  - When I open the list
  - Then it says there are no specs
  - And it names `faber spec new`

One spec:

- AC-12 (FR-10): Keep each view near the top of the screen

  #### Scenario Outline: View position

  - Given `2026-12/15-visualize-engineering-records`
  - When I open each of the six views at `<viewport>`
  - Then the view starts at most `<top>` px from the top

  ##### Examples:

  | viewport | top |
  | --- | --- |
  | 1366 × 768 | 180 |
  | 360 × 640 | 200 |

  #### Scenario: Desktop Plan

  - When I open the Plan of the same spec at 1366 × 768
  - Then the checklist of the chosen milestone and the detail of the chosen item are on screen without scrolling

- AC-13 (FR-11): Inspect the overview and return to it
  - Given `2026-12/14-latest-stable-versions`
  - When its address opens
  - Then the Overview shows the purpose with its line in `requirements.md` and 21 criteria
  - And it shows each milestone's marked and open counts and the final checks apart
  - And it shows each of the three records, each evaluation with its own verdict and revision, and the latest four evidence entries
  - When I follow each indicator of the spec line and each part of the Overview
  - Then each opens its view
  - And Back returns to the Overview with focus where it was

- AC-14 (FR-12, NFR-03): Summarize the latest completed evaluation
  - Given a spec whose first evaluation is `APPROVED`
  - And the second is `CHANGES_REQUESTED` with two findings open and one criterion `FAIL`
  - And the third is pending
  - When the Overview opens
  - Then its first sentence is amber and names the second evaluation, its revision, two open findings and the failed criterion
  - And the two findings are listed above the purpose
  - And the pending evaluation is grey and carries no verdict of another
  - But the earlier approval colors nothing but its own row

- AC-15 (FR-13): Restore navigation and report missing targets
  - Given `2026-12/14-latest-stable-versions` with milestone `M05` and item `M05.VAL03` chosen in Plan
  - When I copy the address and open it in another tab
  - Then the same milestone and item are chosen
  - When I reload
  - Then they remain chosen
  - When I make three consecutive choices
  - Then three browser Backs undo them with the previous position and focus each time
  - And three Forwards redo them
  - When I open an address naming `M99.TASK01`
  - Then the Plan opens with a notice naming it
  - When I open `/specs/2026-12/01-no-such-spec`
  - Then the list opens with a notice

- AC-16 (FR-14): Navigate the original record in Read
  - Constraint: A diagnostic leads to its line. For a spec without research, Read says that `research.md` is absent.
  - When I open the requirements of `2026-12/15-visualize-engineering-records` in Read
  - Then the outline shows all ten sections and each leads to its heading
  - When I request the source
  - Then it matches the file byte for byte

- AC-17 (FR-15, FR-16): Keep a dense plan and its evidence in view

  #### Scenario Outline: Arrange the plan

  - Given the test plan contains 19 milestones
  - And one milestone has nine tasks, six validations and four closure checks
  - When I open that milestone at `<viewport>`
  - Then `<columns>` appear side by side in separate columns
  - And only the `<navigation>` is shown for milestone navigation
  - And the three sections show 9, 6 and 4 items
  - And the filter shows the counts of open and reopened items
  - When I select the last closure check
  - Then its detail stays on screen

  ##### Examples:

  | viewport    | columns                              | navigation |
  | ----------- | ------------------------------------ | ---------- |
  | 1440 × 900  | the index, checklist and item detail | side index |
  | 1117 × 1279 | the checklist and item detail        | selector   |

  #### Scenario Outline: Inspect a reopened validation

  - Given a viewport of `<viewport>`
  - When I inspect `M05.VAL03` of `2026-12/14-latest-stable-versions`
  - Then I see its mark and all three entries in order without scrolling the page
  - And the full reason for reopening, the linked criterion and its latest result fit in that view
  - And one action opens the trace of that criterion

  ##### Examples:

  | viewport    |
  | ----------- |
  | 1366 × 768  |
  | 1117 × 1279 |

- AC-18 (FR-17): Trace validations separately from review verdicts
  - When I trace `AC-08` of `2026-12/14-latest-stable-versions`
  - Then both validations are reachable and only `M05.VAL03` shows a reopening
  - And each of its three entries shows its action in words, line and phase
  - And the result `PASS` and verdict `CHANGES_REQUESTED` at `f0254f2` appear in the reviews step with no line to any entry
  - And the keyboard reaches the criterion, each validation, each entry and each result in that order
  - And every one leads to its source

- AC-19 (FR-18): Filter evidence by phase and action
  - Given plan evidence with two phases, completions, reopenings and one entry outside the recorded form
  - When I inspect the filters
  - Then the phase counts add up to the row count, as do the action counts including the entry outside the form
  - When I choose `Reopened`
  - Then only reopenings remain
  - When I also choose a phase
  - Then only their intersection remains
  - When I clear both
  - Then every row returns in record order
  - When I choose a row
  - Then its whole text opens beside the table and each item it names opens in the Plan

- AC-20 (FR-19): Read findings and results for one evaluation
  - Given the Review of `2026-12/15-visualize-engineering-records` at 1440 × 900
  - When I open the third evaluation
  - Then it lists its sixteen findings in rows of at most 48 px each
  - When I open the fourth evaluation
  - Then it groups the five findings open at that review separately from the fourteen it resolved
  - And of its 23 results, `AC-13: FAIL` is listed with its explanation and the 22 passes stand behind their count
  - When I open a row
  - Then I see the passage of that finding as the record wrote it

- AC-21 (FR-20, NFR-06): Distinguish every state in both themes
  - Constraint: Every pair of ink and ground measures at least 4.5 to 1.
  - Given a review using `PASS`, `FAIL`, `MISSING` and `DEFERRED`, the four verdicts, four severities and three decisions
  - And a plan with marked, open, reopened and waiting items
  - When I read each view in light and dark themes
  - Then every state has the tone and icon of FR-20 and prints its token as written
  - But `FAIL` and `DEFERRED` never share a tone
  - When I remove the colors
  - Then each state is still distinguishable by its icon and word

- AC-22 (FR-21): Apply one selection style
  - Given a width of 1440 px
  - When I choose a spec row, milestone, item, evidence entry, trace node, evaluation and filter segment
  - Then the seven chosen elements have the same ground and ink
  - And the current tab has an underline and no ground
  - But no element has a colored border on one edge alone

- AC-23 (FR-22): Limit navigation to readable records
  - Constraint: Each locked tab states its reason and never takes focus as a link.
  - Constraint: No view reports zero for work it could not read.

  #### Scenario: Requirements only

  - Given the spec has requirements only
  - When I open the spec
  - Then Overview opens
  - And Plan, Trace, Evidence and Review are locked
  - When I open the Plan address directly
  - Then Overview opens with a notice

  #### Scenario: Unrecognized plan

  - Given the requirements are recognized
  - But the plan lacks its format marker
  - When I open the spec
  - Then Plan, Trace and Evidence are locked
  - And the notice names `plan.md`
  - But Overview still shows the criteria and review

  #### Scenario: No recognized record

  - Given no record is recognized
  - When I open the spec
  - Then it opens in Read with one notice
  - And every other tab is locked

- AC-24 (FR-23, NFR-08): Preserve selection and focus on small screens
  - Constraint: Every control measures at least 44 × 44 px.
  - Constraint: The page never scrolls sideways.
  - Constraint: Focus stays visible and on screen after every action.

  #### Scenario Outline: Navigate a milestone on a phone

  - Given a viewport of `<viewport>`
  - When I open each of the six views
  - Then the view bar is visible without scrolling
  - And the last read time is visible
  - When I select the fifth item in a milestone
  - Then the detail replaces the list
  - And it shows the position of the item
  - When I choose Next
  - Then I see the sixth item
  - When I choose Previous
  - Then I see the fifth item again
  - When I go back
  - Then the list returns to its previous position with focus on the fifth row
  - But it does not jump to the top
  - When I show only open items
  - And I choose Next
  - Then navigation skips a marked item

  ##### Examples:

  | viewport  |
  | --------- |
  | 360 × 640 |
  | 390 × 844 |

- AC-25 (FR-24): Inspect sources and retain preferences
  - Constraint: Final checks use the rows and marks of a milestone and stay outside the milestone count.
  - When I open Sources in both themes and at both widths
  - Then each record shows its path, state, digest, lines and diagnostics with the state marks of the views
  - When I choose among System, Light and Dark
  - Then the selection and filters stay in place and a reload keeps the chosen theme

- AC-26 (FR-25): Use the configured language

  #### Scenario: Portuguese

  - Given a project configured for `pt-BR`
  - When I read the list and the six views
  - Then every label is in Portuguese
  - But every record token stays as written

  #### Scenario: English

  - Given a project configured for `en`
  - When I inspect its labels
  - Then none is in Portuguese

- AC-27 (NFR-07): Keep keyboard focus visible through a round trip

  #### Scenario Outline: Keyboard navigation

  - Given a viewport of `<viewport>`
  - When I open a spec from the list using only the keyboard
  - And I move through the six tabs in order and choose a milestone and an item
  - And I open the trace of its criterion and return
  - Then focus stays visible at every step

  ##### Examples:

  | viewport |
  | --- |
  | 1366 × 768 |
  | 360 × 640 |

The build:

- AC-28 (FR-26, NFR-01): Build and clean the embedded interface
  - Given a clean clone with the pinned Go and Node
  - When I run `make build`
  - Then it builds the interface followed by `bin/faber`, whose `faber ui` serves it
  - And `git status --porcelain` prints nothing afterwards
  - When I run `make clean`
  - Then it leaves the placeholder alone
  - And `go build ./...` passes before and after

- AC-29 (FR-27): Identify the file that breaks the web checks

  #### Scenario Outline: Report each fault

  - Given the web package has `<fault>`
  - When I run `make ci-fast`
  - Then the check fails
  - And it names the file

  ##### Examples:

  | fault                         |
  | ----------------------------- |
  | a component type error        |
  | a failing UI unit test        |
  | an unformatted file in web/   |
  | coverage below the UI minimum |

  #### Scenario: The delivered tree

  - Given the delivered tree
  - When I run `make ci-fast`
  - Then the check passes

- AC-30 (NFR-10): Check direct web dependencies
  - When I run `make ci-fast` with a dependency in `web/package.json` written as a range or missing from the inventory
  - Then it fails in both cases
  - When I run `make versions-check`
  - Then it prints one row for each direct dependency with its latest stable version

- AC-31 (NFR-11): Limit binary growth to 2 MB
  - Constraint: The delivered binary may be at most 2 MB larger than the binary of `main` at `164d559`. Build both with `make build`.

- AC-32 (FR-27, NFR-12): Require the browser suite on pull requests
  - Constraint: The browser suite passes on the served interface at 1440 and 360 px. The pull request shows it as a required check.
  - Constraint: For each behavior of AC-08 through AC-27, removing that behavior makes a check of the suite fail for the reason it names.

When a reading fails:

- AC-33 (FR-28): Keep the Plan in view through an outage

  #### Scenario: Lose the server

  - Given the Plan is open with an item selected
  - When the server stops
  - And the window regains focus
  - Then the view, item and facts remain visible
  - And the last read time stays unchanged
  - And a single notice says the server is not responding and names `faber ui`

  #### Scenario: Recover after an inspection error

  - Given the Plan is still open after the outage
  - And the server is running again
  - But a symbolic link is present under `specs/`
  - When I press the control to read again
  - Then the view stays open
  - And the notice shows the inspection message
  - When I remove the link
  - And I read again
  - Then the notice disappears
  - And the facts match the files on disk

## 8. Expected Impacts (Architecture, Contracts, CLI/API, Docs)

- IMP-01: **A new ADR supersedes ADR 0011.** It records that a spec is read in an interface the binary serves on loopback, built with React and embedded at build time, and what the earlier decision keeps: Markdown is the source, record content is inert, and the reader does not depend on the portal. ADR 0011 changes its status and nothing else.

- IMP-02: **CLI.** `faber ui` joins the spec commands. `faber preview render` goes, with its JSON. `faber preview` keeps `check` and a shorter help.

- IMP-03: **Packages.** A package under `internal/` embeds the bundle and holds the server and the API. It is the second one to import `net/http`, after `internal/portal`. The page files of `internal/preview` go. What the API reuses of that package, the rendering of a record and its description, moves or stays as the plan decides. `depguard` gets the new allow-list, and `AGENTS.md` the new boundary.

- IMP-04: **Build and release.** `web/` is new: its manifest, its lockfile and its source. The `Makefile` builds the interface before the binary, and gains its checks and its browser suite. `mise.toml` and the workflows pin Node. `Fast CI Gate (PR)` sets Node up. The browser job and `make test-preview` are replaced, and the ruleset of `main` requires the new job: a change of the repository settings that needs the owner. `.goreleaser.yaml` builds the interface before it compiles, and `release.yml` sets Node up. `.gitignore` ignores the bundle and the modules. Dependabot reads `web/`. The inventory of versions lists the direct dependencies.

- IMP-05: **Harness.** The skill `faber-preview` reads a spec through the interface and keeps the mockups. Its shipped copy, the template of `specs/README.md` and the digests in `.faber.json` follow, and a team gets them with `faber update`.

- IMP-06: **Documentation.** Through `faber-docs`: the reference of the CLI, the page of the skills, the lifecycle, the architecture, the guide to releases, the installation guide and `CONTRIBUTING.md`, which now need Node to build from source, and the `README.md`.

- IMP-07: **Release.** Release 0.4.3 has not shipped. Its notes must describe the interface and not the snapshot that never left `main`.

## 9. Risks and Mitigations

- RISK-01: **The server stops while the page stays open.** A reader who pressed Ctrl+C, or whose checkout is in the middle of a `git checkout`, comes back to a page that can no longer read.
  - Mitigation (FR-28): Keep what the page last read and say why it cannot read again, instead of an error page or a jump to the list.
  - Check (AC-33): Stop the server with the Plan already open and try to read again.

- RISK-02: **The file that could be sent to someone is gone.** The owner accepts it for now. The export of section 4 is the way back, and the new ADR records it.

- RISK-03: **A second toolchain in a repository that builds with Go alone.** A contributor now needs Node to build the interface.
  - Mitigation (FR-04): `mise.toml` pins Node, `go build` still compiles without it, and a missing interface produces a clear refusal.
  - Check (AC-05): Run a binary built without the interface.

- RISK-04: **Dependencies that move every week.** ADR 0010 refuses a release with a pin behind, and the libraries of a React application release often.
  - Mitigation (NFR-11): Keep the direct dependencies few and named. Dependabot proposes them grouped, and a hold remains the one exception.

- RISK-05: **Code from npm runs at build time and in the reader's browser.**
  - Mitigation: The lockfile carries an integrity hash for every package and a build installs from it alone. A release counts after seven days.
  - Mitigation (NFR-04): Let the page run only what the binary serves.

- RISK-06: **A server on a developer's machine can be reached by a page of another site.**
  - Mitigation (FR-02, NFR-05): Listen on loopback, check `Host`, accept only `GET` and `HEAD` and grant no cross-origin access.
  - Check (AC-03): Verify that a non-loopback connection is refused. Under `/api/specs` expect 403 for a foreign host, 405 for disallowed methods and 404 for a spec ID with a plain or encoded `..` segment. A `GET` with a foreign `Origin` can succeed. Its response must omit `Access-Control-Allow-Origin`.
  - Mitigation (FR-03): Serve the records without preparing or writing to the checkout.
  - Check (AC-04): Open every view of two specs in a fresh clone. Verify a clean `git status --porcelain` and no new or changed files in the project or `.work/`.

> **Historical wording from 2026-12-15.** The original summary grouped the access and write checks. The [first evaluation](review.md#eval-001) assessed them separately.
>
> **A server on a developer's machine can be reached by a page of another site.** The server answers loopback alone, checks `Host`, refuses every method but `GET` and `HEAD`, sends no cross-origin permission and can write nothing. AC-03 checks each of these with a request that must fail.

- RISK-07: **A plan can hold private working evidence.**
  - Mitigation (NFR-05): Nothing leaves the machine and the interface has no way to publish.

- RISK-08: **A rewrite can lose behavior that was verified.**
  - Mitigation (NFR-12): The acceptance criteria of the views are those of the approved redesign, and NFR-12 asks each check of the browser suite to fail on the behavior it names.

- RISK-09: **A page can look current and be stale.**
  - Mitigation (FR-07): Show the time of the last reading beside the control to read again. Read again when the reader comes back to the window.
  - Check (AC-08): Refresh the Plan in place.

- RISK-10: **The binary grows.**
  - Mitigation (NFR-11): Set the ceiling.
  - Check (AC-31): Measure binary growth.

## 10. Decisions and Open Questions

### Decisions

#### DEC-18

**Replace the snapshot with a local interface**

- **Affects** FR-01, NG-01, RISK-02
- **Origin** historical
- **Decided by** Owner
- **Date** 2026-12-15

The owner chose to replace the offline snapshot. See section 1 and the [implementation plan](plan.md) for the selected interface.

### Open questions at drafting time

#### Q-01

**What is the command called?**

- **Origin** draft
- **Outcome** unrecorded

**Suggested** Default: `faber ui`, one short word beside `faber status`, its counterpart in the terminal. Alternatives: `faber spec serve`, symmetrical with `faber docs serve`; `faber serve`, which reads as a second `docs serve`; `faber open`, which hides that a process keeps running. The name reaches every page, the skill and the habit of every user, and is hard to change after a release.

#### Q-02

**Where does the work start?**

- **Origin** draft
- **Outcome** unrecorded

**Suggested** Default: from `main`, with this record standing alone, and the unmerged branch of the redesign kept as a local reference until the interface lands. Alternative: start from that branch and land its records and its four milestones with a note that this spec replaces the rest.

#### Q-03

**Is the bundle committed?**

- **Origin** draft
- **Outcome** unrecorded

**Suggested** Default: no. It is generated by `make build`, by the gate and by the release. A plain `go build` then gives a binary that refuses `faber ui`. Committing it would let `go build` carry the interface, at the price of generated files in every diff and a check that they match the source.

#### Q-04

**Which port?**

- **Origin** draft
- **Outcome** unrecorded

**Suggested** Default: 3100, beside the 3000 of the portal.

#### Q-05

**Does the command open the browser?**

- **Origin** draft
- **Outcome** unrecorded

**Suggested** Default: no. It prints the address, as `faber docs serve` does, and a terminal makes it a link.

#### Q-06

**When does the interface read again?**

- **Origin** draft
- **Outcome** unrecorded

**Suggested** Default: on the control and when the window gets the attention back. No watcher and no pushed update.

#### Q-07

**Which component library?**

- **Origin** draft
- **Outcome** unrecorded

**Suggested** Default: accessible primitives for the dialog, the menu and the tabs from one library, and the project's own components over Tailwind tokens for the rest. The plan names each dependency.

#### Q-08

**Which fonts?**

- **Origin** draft
- **Outcome** unrecorded

**Suggested** Default: those of the system. The binary carries none and the page loads none.

#### Q-09

**Does the SBOM of a release name the npm packages of the bundle?**

- **Origin** draft
- **Outcome** unrecorded

**Suggested** Default: yes, from the lockfile, the dependencies the bundle carries and not those of the build.

#### Q-10

**What are the suite and its check called?**

- **Origin** draft
- **Outcome** unrecorded

**Suggested** Default: `make test-ui` and `Interface in a browser`.

#### DEC-19

**Specify what survives a failed read**

- **Affects** FR-28, AC-33
- **Decided by** unrecorded
- **Date** unrecorded
- **Origin** historical

**Before** The interface had no specified behavior for a failed read.

**After** Keep the last facts and selection in view and explain the failure.

**Why** The plan challenge exposed an undefined state during an outage.

**Impact** Plan decision 17 submitted the change for approval. Exercise the outage in AC-33. The text records no separate confirmation.

This was AMD-01 until the records changed their format. Nobody recorded a confirmation. Source: Plan decision 17.
