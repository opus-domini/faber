<!-- faber:requirements v2 -->
# Requirements — serve spec interface

> Record · en · `specs/2026-12/15-serve-spec-interface/requirements.md`
> Track: architectural
> Decision: The owner chose the local interface on 2026-12-15. Section 10 preserves the proposed defaults.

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

1. **One command opens every spec of the project in a browser.**
2. **The reader sees the records as they are now**, without rendering anything again.
3. **A spec reads in the six views the owner approved**: Overview, Read, Plan, Trace, Evidence and Review.
4. **The interface is made of typed components with tests of their own.**
5. **An adopter still needs one binary and nothing else**: no Node, no network, no file beside it.
6. **There is one way to read a spec in a browser.** The snapshot and its command go.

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

- **An offline file.** The interface exports nothing in this spec. A later spec can add an export of one spec as one file.
- **Writing.** The interface changes no record, no mark and no file. Marking an item stays with `faber plan record`.
- **Anything beyond loopback.** No other network interface, no authentication, no TLS. A reader on another machine forwards the port.
- **A background service.** The command serves while it runs. Nothing installs, starts or stops a daemon, and the command opens no browser.
- **More than one project in one process.**
- **The portal.** `faber docs serve` and the Docsify site stay as they are. Neither server links to the other.
- **Mockups.** `faber preview check` and the mockups of the skill stay as they are.
- **Search in the text of the records, pushed updates, notifications.** The interface reads again when asked. No watcher follows the files.
- **A print layout or a PDF.**
- **The addresses of the snapshot.** No release carried `#plan?m=...`, so the interface does not read them.
- **The grammar of the records** and what `internal/spec` reads from them, apart from the three facts of FR-06.

## 5. Functional Requirements

The command and the server:

- FR-01: Add `faber ui [id-or-slug]` to the spec commands. It finds the adopted project as every command does, serves the interface on `127.0.0.1` until interrupted and prints one line, `Serving the interface at <address>`. `--port` chooses the port as in `faber docs serve`: a number, or 0 for a free one. With an ID or a unique slug, resolved by the rules of `faber status`, the printed address is that of the spec. An argument that resolves to no spec is refused with the message of `faber status` before anything listens. An interruption stops the server and exits 0. Like `faber docs serve`, the command refuses `--json`.
- FR-02: The server answers `GET` and `HEAD` alone, and only a request whose `Host` is `127.0.0.1` or `localhost` at the port it listens on. It refuses every other request before it reads anything of the project. It sends no header that lets a page of another origin read an answer.
- FR-03: The server reads the project and writes nothing: no file in the project or under `.work/`, and no Git operation. It needs no prepared workspace. It reads through the confined root the other commands use, and rejects a symlink in a path it reads.
- FR-04: A binary built without the interface refuses `faber ui` with one message that says how to get one that has it, exits 1 and listens on nothing. Every other command of that binary works.
- FR-05: Remove `faber preview render`, the page of the snapshot and its files. `faber preview` keeps `check`, and its help no longer describes a snapshot.

The data:

- FR-06: Serve the list of the specs and each spec as JSON under `/api/`, from the same inspection as `faber status` and the checks. A spec carries what the snapshot carried: for each record its path, state, digest, diagnostics, title, sections, rendered content and source text; the criteria; the milestones, the items and the final checks with their marks, lines and declared criteria; the evidence entries; the evaluations with verdict, phase, revision, results and findings. It also carries three facts the inspection gains: the purpose of the spec, which is the first paragraph of the summary of its requirements, with its line; the decisions each evaluation records for earlier findings; and the passage of each finding. A path under `/api/` that names nothing answers 404 as JSON.
- FR-07: Every answer reflects the files as they are when the request arrives. The interface shows the time it last read a spec. It reads again when the reader asks with one control, and when the window gets the attention of the reader back. Reading again keeps the view, the selection and the filters.
- FR-08: Record content stays data. The server renders it as the snapshot does, with links, images and raw HTML as literal text, and the interface shows it without running or loading anything a record names.

The project:

- FR-09: The address `/` lists the specs of the project, newest first. Each row shows the dated ID, the title, the state of each record, the marked and total items of the plan, and the latest verdict with its revision, wherever the inspection gives them. A text filter narrows the list by ID or title. A spec whose records are not recognized is listed with the state of each record and no count. A project with no spec says so and names `faber spec new`. Each row opens its spec.

One spec:

- FR-10: Draw the same frame above every view of a spec: the bar of the page (the brand, which leads to the list; the dated ID; the time of the last reading with the control to read again; Sources; Theme), one line for the spec (its title and four indicators: Criteria, Plan, Final checks, Review) and the tabs. Each indicator shows its count or its verdict and leads to its view. Nothing else sits between the top of the page and the view.
- FR-11: Open a spec on the Overview. It shows, in this order: one sentence on the latest evaluation, with its verdict, revision and open findings; the purpose of the spec with the line it comes from; each milestone with its marked and open counts and how many times it was reopened; the final checks, apart from the milestones; each record with its path and what the inspection counted in it; every evaluation with its verdict, revision, findings and results; and the latest four evidence entries with a way to all of them. Every part leads to the view that holds its detail.
- FR-12: When the latest completed evaluation left findings open, list them on the Overview before the purpose, each with its ID, severity and title. When the latest evaluation is pending, say so and show the last completed one beside it, without lending it the pending revision.
- FR-13: Order the tabs as Overview, Read, Plan, Trace, Evidence and Review, for the pointer and for the keyboard. Every view has an address under `/specs/<YYYY-MM>/<DD-slug>`: the Overview at that address, then `/read/<record>`, `/plan`, `/trace`, `/evidence` and `/review`. The address also carries every selection and every filter. Opening an address in another tab shows the same view, selection and filters, and so does reloading. The Back and Forward of the browser undo and redo each choice, and restore the place and the focus the reader left. An address that names a spec, an item, a criterion, an entry or an evaluation that does not exist opens the nearest view that does, with one notice that says what was not found.
- FR-14: In Read, show each record in full: headings, lists, tables, quotations and code blocks, with an outline of its headings and the source Markdown on request. A diagnostic and every reference to a line lead to that line. A record that is absent says so.
- FR-15: In the Plan, at a width that holds them, set the milestone index, the checklist of the chosen milestone and the detail of the chosen item side by side: three columns while the checklist keeps at least 420 px, and two with the index as a searchable selector under that. The page has one vertical scroll. A column scrolls on its own only when it is taller than the room under the frame, and the detail of the chosen item stays on the screen wherever its row is.
- FR-16: The checklist of a milestone is one list in three sections, tasks, validations and closure checks, each with its count, under a filter of all, open and reopened items that shows how many each choice holds. The final checks use the same rows, outside the count of the milestones. The detail of an item shows its mark, its text and its line; each criterion it declares, with the result the latest completed evaluation gave it, the revision of that evaluation and a way to its trace; and its evidence entries in record order, with the reason of a reopening in full. An item that declares no criterion or has no entry says so.
- FR-17: Show the trace of a criterion as one view, in four steps: the criterion, the validations that declare it, the evidence entries of each validation, and the results each evaluation gave the criterion. Every entry shows its action in words, its line and its phase. The results stand apart from the entries, each with its revision and its verdict, and no line connects a result to an entry.
- FR-18: Show the evidence as a table in record order, with the line, the action, the items, the phase, the revision and the start of the text of each entry. Two filters narrow it, by phase and by action, and each choice shows how many entries it holds. The chosen entry opens beside the table with its whole text and the items it names, each leading to the Plan. An entry that is not in the form `faber plan record` writes stays in the table under no action.
- FR-19: In the Review, list the evaluations in record order and show one at a time. Its findings are rows of one line, with ID, severity and title, in two groups: the findings open at that evaluation and the findings it decided, each with its decision. A row opens the passage of the finding and the text of the decision. Of the criteria, the results that are not a pass are listed with their explanation. The passes stand behind their count and open on request.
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
- FR-24: Sources shows the path, state, digest, lines and diagnostics of each record, with the state marks of the views. Theme offers System, Light and Dark, changes nothing else on the screen and is remembered for the next visit.
- FR-25: Write every label of the interface in English and in Brazilian Portuguese. The interface follows the language of the specs of the project, as the template of the records does.

The build:

- FR-26: Keep the source of the interface in `web/`: React, TypeScript in strict mode and Tailwind, built by Vite into the directory that the binary embeds. The built bundle is generated and never committed, and a placeholder keeps the Go package compiling in a clone that has not built it. `make build` builds the interface and then the binary, and a release is built the same way.
- FR-27: `make ci-fast` also checks the types, the lint, the format and the unit tests of the interface, with a minimum of coverage. A browser suite drives the served interface with `agent-browser` in place of `make test-preview`, and every pull request runs it as a required check.

When a reading fails:

- FR-28: A reading that fails keeps the view, the selection, the last facts and the time they were read, and says why in one notice: the server does not answer, with the command that starts it again, or the inspection failed, with its message. The notice goes when a reading succeeds. A failed reading never leads elsewhere. Only the first reading of an address that names no spec leads to the list (FR-13).

## 6. Non-Functional Requirements and Invariants

- NFR-01: A release binary carries the whole interface. Running it needs no Node, no file beside the binary and no network. A page of the interface requests nothing outside the address it was served from: no script, style, font or image of another origin.
- NFR-02: The interface derives nothing from Markdown. Every count, link and state on it comes from the inspection that `faber status` and the checks share, and for the same files the API and `faber status --json` agree. Two readings of unchanged records give the same answer, apart from the time of the reading.
- NFR-03: A checkbox reports a mark, a validation link reports coverage and a verdict belongs to its stated revision. The interface never infers that a test ran, that the current checkout is approved, that work may proceed, or a percentage of completion for a spec.
- NFR-04: Nothing a record contains runs or loads in the browser. The server sends a content security policy that allows scripts and styles of its own origin alone, and no inline script.
- NFR-05: Nothing about the project leaves the machine. The server listens on loopback alone, and neither it nor the interface sends a request elsewhere.
- NFR-06: In both themes, the ink and the icon of every state have a contrast of at least 4.5 to 1 against their ground, and the ring of the focus at least 3 to 1 against what surrounds it.
- NFR-07: Every control is reachable by keyboard in the order it is read. After every choice the focus is visible and inside the screen, at 360 × 640, 360 × 900, 1366 × 768 and 1440 × 900.
- NFR-08: No view scrolls sideways at 360 or at 1440 px. A wide table or a block of code scrolls inside its own box.
- NFR-09: Nothing on a page moves on its own. A transition is off for a reader who asks for reduced motion.
- NFR-10: ADR 0010 holds for the interface. Every direct dependency in `web/package.json` is written as an exact version, listed in the inventory and compared by `make versions-check`, and a dependency the bundle carries counts as one a browser loads. The lockfile is committed and every build installs from it alone. Node is pinned where the other tools are. Dependabot reads the npm manifest with the same cooldown.
- NFR-11: The plan names every direct dependency of the interface and what it is for. The binary grows by at most 2 MB over the 11.9 MB of today.
- NFR-12: A test of the interface asserts what a reader can observe. Each check of the browser suite is shown to fail when the behavior it names is taken away.

## 7. Acceptance Criteria

The command and the server:

- AC-01 (FR-01): Given an adopted project with two specs, when `faber ui --port 0` runs, then it prints `Serving the interface at http://127.0.0.1:<port>/`, a `GET` of that address answers 200 with the interface, and `/api/specs` lists both IDs, the newer first. When the process is interrupted it exits 0 and the port no longer accepts a connection. `faber ui <slug>` prints the address `/specs/<YYYY-MM>/<DD-slug>` of that spec.
- AC-02 (FR-01): `faber ui no-such-spec` exits 1 with the message `faber status no-such-spec` gives, and nothing listens. `faber ui --port 70000` and `faber ui --json` exit 64. Outside an adopted project the command gives the error every command gives. With the port taken, it exits 1 and names the port.
- AC-03 (FR-02, NFR-05): Given the server on port P, a request with `Host: example.com` answers 403 and its body holds no byte of the project. `POST`, `PUT`, `DELETE` and `OPTIONS` on `/api/specs` answer 405. A `GET` with `Origin: https://example.com` gets no `Access-Control-Allow-Origin`. An ID with `..` in it, plain or encoded, answers 404 and reads no file outside `specs/`. A connection to an address of the machine that is not loopback is refused: a server bound to every interface fails this check while it passes all the others.
- AC-04 (FR-03): Given a clone that never ran `faber work prepare`, `faber ui` serves. After every view of two specs was opened, `git status --porcelain` prints nothing and no file of the project or of `.work/` was created or changed.
- AC-05 (FR-04): Given a binary built with `go build ./cmd/faber` in a clean clone, `faber ui` exits 1, says that this binary was built without the interface and how to get one that has it, and opens no port. `faber status` and `faber check` work in that binary.
- AC-06 (FR-05): `faber preview render expire-stale-reservations` exits 64 as an unknown command. `faber preview check` accepts a valid mockup and refuses one that loads a remote script, as before. No file under `docs/`, no shipped skill and no template names `faber preview render`, apart from ADR 0011 and the changelog.

The data:

- AC-07 (FR-06, NFR-02): For `2026-12/14-latest-stable-versions`, the state and the digest of each record, the criteria, the items and their marks are the same in the answer of the API and in `faber status <id> --json`. The list of the API holds the IDs of `faber status --json`, in the opposite order. The spec carries the first paragraph of its summary as its purpose, with the line it starts on.
- AC-08 (FR-07): Given a spec open in the Plan with an open item chosen, when `faber plan record` marks that item in another terminal and the reader presses the control to read again, then the row shows the mark, the counts of the milestone and of the spec line change, the digest of `plan.md` in Sources is the new one and the time of the last reading moves. The chosen milestone, the chosen item and the filter are the same, and the command was not restarted. Leaving the window and coming back reads again too.
- AC-09 (FR-08, NFR-04): Given requirements whose text holds `<script>window.ran = 1</script>`, `<img src="https://example.com/x.png" onerror="window.ran = 1">` and a link to `javascript:window.ran = 1`, when Read, the Overview and Sources show that record, then `window.ran` is undefined, the browser made no request to another host, and the three texts are on the page as written.
- AC-10 (FR-02, NFR-04): Every answer of the server carries a content security policy whose `default-src` is `'self'` and which allows no inline script. Opening the list and the six views of a spec, in both themes, makes requests to `http://127.0.0.1:<port>` alone.

The project:

- AC-11 (FR-09): Given a project with a spec whose plan has 9 of 12 items marked and whose latest evaluation is `CHANGES_REQUESTED`, a spec with requirements alone and a spec with no recognized record, the list shows the three, newest first. The first shows its title, `9 of 12` and its verdict with the amber tone. The second shows its title and no count for a plan. The third shows `unrecognized` for its records and no zero. Typing part of a title leaves the matching row. Each row opens its spec, and the brand of a spec leads back to the list with the filter as it was. A project with no spec says so and names `faber spec new`.

One spec:

- AC-12 (FR-10): Given `2026-12/15-visualize-engineering-records`, when its Plan opens at 1366 × 768, then the view starts at most 180 px from the top, and the checklist of the chosen milestone and the detail of the chosen item are on the screen without scrolling. At 360 × 640 the view starts at most 200 px from the top. The same holds for each of the six views.
- AC-13 (FR-11): Given `2026-12/14-latest-stable-versions`, when its address opens, then the Overview shows the purpose with its line in `requirements.md`, 21 criteria, the marked and open counts of each milestone, the final checks apart, each of the three records, each evaluation with its own verdict and revision, and the latest four evidence entries. Each indicator of the spec line and each part of the Overview opens its view, and Back returns to the Overview with the focus where it was.
- AC-14 (FR-12, NFR-03): Given a spec whose first evaluation is `APPROVED`, whose second is `CHANGES_REQUESTED` with two findings open and one criterion `FAIL`, and whose third is pending, when the Overview opens, then its first sentence is amber and names the second evaluation, its revision, two open findings and the failed criterion, and the two findings are listed above the purpose. The pending evaluation is grey and carries no verdict of another. The earlier approval colors nothing but its own row.
- AC-15 (FR-13): On `2026-12/14-latest-stable-versions`, choose milestone `M05` and item `M05.VAL03` in the Plan, copy the address and open it in another tab: the same milestone and item are chosen. Reload: they still are. Three choices in a row are undone by three Backs of the browser, each with the place and the focus of before, and redone by three Forwards. An address that names item `M99.TASK01` opens the Plan with a notice that names it. `/specs/2026-12/01-no-such-spec` opens the list with a notice.
- AC-16 (FR-14): In Read, the requirements of `2026-12/15-visualize-engineering-records` show their ten sections in the outline, and each one leads to its heading. The source on request is the file, byte for byte. A diagnostic of a record that has one leads to its line. For a spec without research, Read says that `research.md` is absent.
- AC-17 (FR-15, FR-16): Given the dense plan of the suite, with 19 milestones and a milestone of nine tasks, six validations and four closure checks, at 1440 × 900 the index, the checklist and the detail stand side by side, and at 1117 × 1279 the checklist and the detail do, with the selector in place of the index. Choosing the last closure check keeps its detail on the screen. The three sections show 9, 6 and 4, and the filter shows how many items are open and how many were reopened. At 1366 × 768 and 1117 × 1279, `M05.VAL03` of `2026-12/14-latest-stable-versions` shows its mark, its three entries in order, the reason of the reopening in full and the criterion it declares with its latest result, without scrolling the page, and one action opens the trace of that criterion.
- AC-18 (FR-17): Trace `AC-08` of `2026-12/14-latest-stable-versions`. Its two validations are reachable, `M05.VAL03` alone shows a reopening, and each of its three entries shows its action in words, its line and its phase. The result `PASS` and the verdict `CHANGES_REQUESTED` at `f0254f2` appear in the step of the reviews, with no line to any entry. The keyboard reaches the criterion, each validation, each entry and each result in that order, and every one leads to its source.
- AC-19 (FR-18): In the evidence of a plan with entries of two phases, completions, reopenings and one entry outside the recorded form, the counts of the phase filter add up to the number of rows, and so do the counts of the action filter with the entry outside the form. Choosing `Reopened` leaves the reopenings alone. Choosing a phase as well leaves their intersection. Clearing both restores every row in record order. Choosing a row opens its whole text beside the table, and each item it names opens in the Plan.
- AC-20 (FR-19): In the Review of `2026-12/15-visualize-engineering-records` at 1440 × 900, the third evaluation lists its sixteen findings in rows of at most 48 px each. The fourth evaluation shows five findings open at that review and fourteen it resolved, in two groups. Of its 23 results, `AC-13: FAIL` is listed with its explanation and the 22 passes stand behind their count. Opening a row shows the passage of the finding as the record wrote it.
- AC-21 (FR-20, NFR-06): Given a review that uses `PASS`, `FAIL`, `MISSING` and `DEFERRED`, the four verdicts, the four severities and the three decisions, and a plan with marked, open, reopened and waiting items, when each view is read in the light and in the dark theme, then every state has the tone and the icon of FR-20 and prints its token as written. `FAIL` and `DEFERRED` never share a tone. With the colors taken away, each state is still told apart by its icon and its word. Every pair of ink and ground measures at least 4.5 to 1.
- AC-22 (FR-21): At 1440 px, choose a row of the list of specs, a milestone, an item, an evidence entry, a node of the trace, an evaluation and a segment of a filter. The seven chosen elements have the same ground and the same ink. The current tab has an underline and no ground. No element has a colored border on one edge alone.
- AC-23 (FR-22): Open in turn a spec with requirements alone, a plan without its format marker beside recognized requirements, and a spec with no recognized record. In the first, Plan, Trace, Evidence and Review are locked and the Overview opens. In the second, Plan, Trace and Evidence are locked, the notice names `plan.md`, and the Overview still shows the criteria and the review. In the third, every tab but Read is locked and the spec opens in Read with one notice. A locked tab takes no focus as a link and states its reason. The address of the Plan of the first spec opens its Overview with the notice. No view shows a count of zero for work it could not read.
- AC-24 (FR-23, NFR-08): At 360 × 640 and 390 × 844, in each of the six views, the bar of the views is on the screen without scrolling and the time of the last reading is visible. Choose the fifth of the items of a milestone: its detail replaces the list and says its place in it. Next shows the sixth and Previous the fifth again. Back returns to the list at the place it was left, with the focus on the fifth row, never at the top. With only open items shown, Next skips a marked item. Every control measures at least 44 by 44 px, the page never scrolls sideways, and the focus is visible and inside the screen after each of these actions.
- AC-25 (FR-24): Open Sources in both themes and at both widths. Each record shows its path, state, digest, lines and diagnostics with the state marks of the views. Theme offers System, Light and Dark, keeps the selection and the filters, and a reload keeps the chosen theme. The final checks use the rows and the marks of a milestone and stay outside the count of the milestones.
- AC-26 (FR-25): In a project configured for `pt-BR`, every label of the list and of the six views is in Portuguese, and every token of a record stays as written. In a project configured for `en`, no label is in Portuguese.
- AC-27 (NFR-07): With the keyboard alone, from the list, a reader opens a spec, moves through the six tabs in their order, chooses a milestone and an item, opens the trace of its criterion and returns. The focus is visible at every step, at 1366 × 768 and at 360 × 640.

The build:

- AC-28 (FR-26, NFR-01): In a clean clone with the pinned Go and Node, `make build` builds the interface and then `bin/faber`, whose `faber ui` serves it. `git status --porcelain` prints nothing afterwards. `make clean` leaves the placeholder alone, and `go build ./...` passes before and after.
- AC-29 (FR-27): `make ci-fast` fails, and names the file, when a component has a type error, when a unit test of the interface fails, when a file of `web/` is not formatted and when the coverage of the interface is under its minimum. It passes on the delivered tree.
- AC-30 (NFR-10): `make ci-fast` fails when a dependency in `web/package.json` is written as a range, and when one is missing from the inventory. `make versions-check` prints one row for each direct dependency with its latest stable version.
- AC-31 (NFR-11): The binary of the delivered commit is at most 2 MB larger than the binary of `main` at `164d559`, both built by `make build`.
- AC-32 (FR-27, NFR-12): The browser suite passes on the served interface at 1440 and 360 px, and the pull request shows it as a required check. For each behavior of AC-08 to AC-27, a change that takes the behavior away makes a check of the suite fail for the reason it names.

When a reading fails:

- AC-33 (FR-28): Given a spec open in the Plan with an item chosen, when the server stops and the window gets the attention back, then the view, the item and the facts stay, the time of the last reading does not move, and one notice says that the server does not answer and names `faber ui`. Given the server running again and a symbolic link put under `specs/`, when the reader presses the control to read again, then the view stays and the notice gives the message of the inspection. When the link is removed and the reader reads again, the notice goes and the facts are those of the files.

## 8. Expected Impacts (Architecture, Contracts, CLI/API, Docs)

**A new ADR supersedes ADR 0011.** It records that a spec is read in an interface the binary serves on loopback, built with React and embedded at build time, and what the earlier decision keeps: Markdown is the source, record content is inert, and the reader does not depend on the portal. ADR 0011 changes its status and nothing else.

**CLI.** `faber ui` joins the spec commands. `faber preview render` goes, with its JSON. `faber preview` keeps `check` and a shorter help.

**Packages.** A package under `internal/` embeds the bundle and holds the server and the API. It is the second one to import `net/http`, after `internal/portal`. The page files of `internal/preview` go. What the API reuses of that package, the rendering of a record and its description, moves or stays as the plan decides. `depguard` gets the new allow-list, and `AGENTS.md` the new boundary.

**Build and release.** `web/` is new: its manifest, its lockfile and its source. The `Makefile` builds the interface before the binary, and gains its checks and its browser suite. `mise.toml` and the workflows pin Node. `Fast CI Gate (PR)` sets Node up. The browser job and `make test-preview` are replaced, and the ruleset of `main` requires the new job: a change of the repository settings that needs the owner. `.goreleaser.yaml` builds the interface before it compiles, and `release.yml` sets Node up. `.gitignore` ignores the bundle and the modules. Dependabot reads `web/`. The inventory of versions lists the direct dependencies.

**Harness.** The skill `faber-preview` reads a spec through the interface and keeps the mockups. Its shipped copy, the template of `specs/README.md` and the digests in `.faber.json` follow, and a team gets them with `faber update`.

**Documentation.** Through `faber-docs`: the reference of the CLI, the page of the skills, the lifecycle, the architecture, the guide to releases, the installation guide and `CONTRIBUTING.md`, which now need Node to build from source, and the `README.md`.

**Release.** Release 0.4.3 has not shipped. Its notes must describe the interface and not the snapshot that never left `main`.

## 9. Risks and Mitigations

**A second toolchain in a repository that builds with Go alone.** A contributor now needs Node to build the interface. `mise.toml` pins it, `go build` still compiles without it, and FR-04 makes the missing interface a clear refusal, not a broken page.

**Dependencies that move every week.** ADR 0010 refuses a release with a pin behind, and the libraries of a React application release often. NFR-11 keeps the direct dependencies few and named. Dependabot proposes them grouped, and a hold remains the one exception.

**Code from npm runs at build time and in the reader's browser.** The lockfile carries an integrity hash for every package and a build installs from it alone. A release counts after seven days. The policy of NFR-04 lets the page run only what the binary serves.

**A server on a developer's machine can be reached by a page of another site.** The server answers loopback alone, checks `Host`, refuses every method but `GET` and `HEAD`, sends no cross-origin permission and can write nothing. AC-03 checks each of these with a request that must fail.

**A plan can hold private working evidence.** Nothing leaves the machine, by NFR-05, and the interface has no way to publish.

**A rewrite can lose behavior that was verified.** The acceptance criteria of the views are those of the approved redesign, and NFR-12 asks each check of the browser suite to fail on the behavior it names.

**A page can look current and be stale.** FR-07 shows the time of the last reading beside the control to read again, and reads again when the reader comes back to the window.

**The server stops while the page stays open.** A reader who pressed Ctrl+C, or whose checkout is in the middle of a `git checkout`, comes back to a page that can no longer read. FR-28 keeps what the page last read and says why it cannot read again, instead of an error page or a jump to the list.

**The file that could be sent to someone is gone.** The owner accepts it for now. The export of section 4 is the way back, and the new ADR records it.

**The binary grows.** NFR-11 sets the ceiling and AC-31 measures it.

## 10. Decisions and Open Questions

### Decisions

The owner chose to replace the offline snapshot. See section 1 and the [implementation plan](plan.md) for the selected interface.

### Open questions at drafting time

- **What is the command called?** Default: `faber ui`, one short word beside `faber status`, its counterpart in the terminal. Alternatives: `faber spec serve`, symmetrical with `faber docs serve`; `faber serve`, which reads as a second `docs serve`; `faber open`, which hides that a process keeps running. The name reaches every page, the skill and the habit of every user, and is hard to change after a release.
- **Where does the work start?** Default: from `main`, with this record standing alone, and the unmerged branch of the redesign kept as a local reference until the interface lands. Alternative: start from that branch and land its records and its four milestones with a note that this spec replaces the rest.
- **Is the bundle committed?** Default: no. It is generated by `make build`, by the gate and by the release. A plain `go build` then gives a binary that refuses `faber ui`. Committing it would let `go build` carry the interface, at the price of generated files in every diff and a check that they match the source.
- **Which port?** Default: 3100, beside the 3000 of the portal.
- **Does the command open the browser?** Default: no. It prints the address, as `faber docs serve` does, and a terminal makes it a link.
- **When does the interface read again?** Default: on the control and when the window gets the attention back. No watcher and no pushed update.
- **Which component library?** Default: accessible primitives for the dialog, the menu and the tabs from one library, and the project's own components over Tailwind tokens for the rest. The plan names each dependency.
- **Which fonts?** Default: those of the system. The binary carries none and the page loads none.
- **Does the SBOM of a release name the npm packages of the bundle?** Default: yes, from the lockfile, the dependencies the bundle carries and not those of the build.
- **What are the suite and its check called?** Default: `make test-ui` and `Interface in a browser`.
