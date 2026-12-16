<!-- faber:review v1 -->
# Independent review — serve spec interface

> Draft · en · `specs/2026-12/15-serve-spec-interface/review.md`
> Requirements: `specs/2026-12/15-serve-spec-interface/requirements.md`
> Phase: local
> Revision: e1c6050
> Verdict: CHANGES_REQUESTED

## 1. Executive Summary

Scope: `git diff 164d559...e1c6050` on `feat/serve-spec-interface`. That is 11 commits from 336d1f2 to e1c6050, 164 files changed, +20,834 and −4,189 lines. The change replaces `faber preview render` with `faber ui`, which has these parts:

- a loopback server in `internal/ui`: the guard, the policy, and a read-only JSON API over `internal/spec`;
- a React interface in `web/`, embedded at build time;
- a browser suite;
- CI and release jobs, the dependency inventory, the docs, and ADR 0012.

The checkout under review was clean at e1c6050 when the review started. This review covers local verification only. Remote CI, the ruleset change, the merge and release 0.4.3 belong to later phases.

The server is sound:

- It listens on 127.0.0.1 alone.
- It refuses other hosts, cross-site requests and every method but `GET` and `HEAD`.
- It grants no cross-origin access, sends a strict policy on every answer, and writes nothing.
- A 30-second fuzz run found nothing.

Records stay inert in the browser. The build, the gate, the browser suite (29 checks), the upgrade suite and `govulncheck` all pass. The binary grows by 483,328 bytes.

The verdict is **CHANGES_REQUESTED** because of one MAJOR finding, REV-001:

- When the server has stopped, choosing a view whose code was not loaded yet reloads the page. The reader lands on the browser's own error page and loses the view, the facts and the notice.
- FR-28 and the risks of the requirements rule this out ("instead of an error page"), and no check covers it.

Six MINOR findings and two SUGGESTIONS follow. Two of the MINOR findings concern the same failure path:

- the list hides a failed reading (REV-002);
- the notice names a command that cannot reach a page served on another port (REV-003).

The others are:

- documentation drift about `make build-go` (REV-004);
- the router's untranslated "Not Found" (REV-005);
- a traversal test that asserts less than AC-03 states (REV-006);
- a bundle that ships without the notices of its third-party code (REV-007).

## 2. Verification by Axis

### Isolation and commands

The starting status was `feat/serve-spec-interface` at e1c6050 with a clean tree. I verified in a detached sibling worktree at `../.worktrees/faber/review-serve-spec-interface`, checked out at e1c6050. Every mutation listed below was restored byte for byte, and `git status --porcelain` in the worktree was empty after each one.

| Command (worktree unless stated) | Exit | Observed |
|---|---|---|
| `go build ./...` before any bundle existed | 0 | |
| plain `go build ./cmd/faber`, then `faber ui --port 0` | 1 | "this faber was built without the interface", with the install script and `make build` named |
| the same binary: `faber status` / `faber check` / `faber ui --json` | 0 / 0 / 64 | |
| `mise exec -- make ci-fast` | 0 | Go coverage 92.6% (minimum 75). `vp check`: 62 files formatted, 58 linted, no warning or type error. Web tests: 16 files, 177 tests. Web coverage 96.51 / 90.01 / 95.48 / 96.35. `docs-check` and `self-check` passed. |
| `mise exec -- make test-ui` | 0 | "The interface passed 29 checks in a browser." |
| `mise exec -- make test-upgrade` | 0 | managed updates, retired files, portal, ownership, idempotence and ordering verified |
| `mise exec -- make vuln` | 0 | "No vulnerabilities found." |
| `npm audit --audit-level=low` in `web/` | 0 | "found 0 vulnerabilities" |
| `go test -run '^$' -fuzz '^FuzzAPIRequest$' -fuzztime 30s ./internal/ui` | 0 | 4.27 M executions, 387 interesting inputs, no failure |
| `env -u GITHUB_TOKEN -u GH_TOKEN mise exec -- make versions-check` | 2 | 18 current, 0 behind, 0 advisories, 35 without an answer. Each "without an answer" is the GitHub API rate limit of a run without a token. Each direct web dependency has a row with its latest version from npm. |
| `make build` of e1c6050 and of `main` at 164d559 (from `git archive`) | 0 / 0 | 12,394,656 and 11,911,328 bytes |
| `make clean`, then `go build ./...` | 0 / 0 | `internal/ui/dist/.gitkeep` kept |

Mutations:

| Mutation | Exit | Observed |
|---|---|---|
| type error in `web/src/chain.ts` | 2 | `make web-check` names `src/chain.ts:56:9` |
| unformatted line in `web/src/chain.ts` | 2 | `make web-check` names `src/chain.ts` |
| `passes` inverted | 2 | `make web-check`: 2 tests of `chain.test.ts` and 1 of `spec.test.tsx` fail |
| statements threshold set to 99 | 2 | "Coverage for statements (96.51%) does not meet global threshold (99%)" |
| `"react": "^19.3.1"` | — | `TestEveryPinnedEntryOfThisRepositoryNamesItsSource` fails |
| an unlisted dev dependency | — | `TestEveryWrittenVersionIsListed` fails with "a version that the inventory does not list" |
| the ink of a list row changed to blue | 2 | `CHECK=one_selection make test-ui`: "The chosen #plan-m-M02 has the ground and ink …, not …" |

Lab work:

- **Server.** `bin/faber ui --port 0` served the worktree's specs. `curl` probed the guard. A real SIGINT ended the server with exit 0, and `curl` then got exit 7.
- **Browser.** An `agent-browser` session exercised the list and the six views at 1440 × 900 and 360 × 640, and the reading after the server stopped.

**Disclosure.** One command meant for the baseline ran `make build` in the reviewed checkout by mistake, because `mise exec -C` changed its directory. The bundle there was already up to date and was not rebuilt. `go build` rewrote the ignored `bin/faber` from the same HEAD. No tracked file changed, and `git status --short` showed nothing but this record afterwards.

### Requirements

- FR-01 to FR-27 and NFR-01 to NFR-12 map to the 33 criteria below.
- One gap is outside what the criteria test: FR-28 holds for the views already loaded, and not for a view whose code was never fetched or for the list (REV-001, REV-002, REV-003).
- I found no scope creep. The diff also removes `workspace.RequirePrepared`, which was dead code.
- The four final checks of the plan (L630 to L633) are unchecked. They belong to the pull request, the ruleset, `faber-docs` after the merge, and release 0.4.3.

### Architecture and boundaries

- `depguard` gives `internal/ui` its own strict allow-list: `internal/spec`, `internal/markdown`, `internal/manifest`, `internal/safefs`, `internal/lang` and `pkg/faber`, plus the stdlib and goldmark. It has no access to `internal/workspace` or `internal/portal`, and `make lint` passes.
- `cmd/versions` and `internal/versions` stay outside the product.
- `go.mod` ignores `./web`, and `release.go` makes a release build fail without the bundle.
- The API contract in `web/src/api.gen.ts` is generated from the Go structs and guarded by `TestAPIContract`. The golden JSON files feed both the Go tests and the web tests.
- The guard runs before any handler: Host, then Sec-Fetch-Site, then the method. Every answer carries the policy.

### Correctness and edge cases

- The address is printed from the listener.
- A taken port exits 1 and names the address.
- An interruption closes the server through `context.AfterFunc`.
- `ReadHeaderTimeout` is 5 s.
- `TestAPIServesConcurrentReaders` passes under `-race`.
- The API agrees with `faber status --json` on `2026-12/14-latest-stable-versions`: states, digests, 21 criteria, 52 items, 5 final checks, the purpose at L9, and the reverse order.

The edge cases that fail are those of a server that stopped:

- an unvisited view reloads into the browser's error page (REV-001);
- the list stays silent (REV-002);
- the command in the notice cannot reach a page on a port other than 3100 (REV-003).

An unknown path renders the router's default text (REV-005).

### Security and supply chain

Guard probes with `curl` against the served worktree:

| Request | Answer |
|---|---|
| `Host: example.com` | 403 |
| `POST`, `PUT`, `DELETE`, `OPTIONS` | 405 with `Allow: GET, HEAD` |
| `Origin: https://example.com` | no `Access-Control-*` header |

Traversal probes:

- Encoded `..` (`%2e%2e`, `..%2F`, `%2F` inside the ID) answers 404 JSON.
- A plain `..` sent with `--path-as-is` answers 307 to the cleaned path (REV-006).
- No answer carried a file from outside `specs/`.

The same port on two non-loopback addresses of the machine refused the connection (curl exit 7).

In the browser:

- The policy holds: no violation and no request to another origin across the views.
- Record content reaches the DOM only through three `dangerouslySetInnerHTML` sinks, and each one takes HTML that the server rendered inert (`TestRecordsStayInert`).

Supply chain:

- `.npmrc` sets `ignore-scripts=true`, `save-exact` and `engine-strict`.
- The offline lockfile check covers the registry, the `sha512` integrity and the consistency of the follows.
- Dependabot reads `web/` with a cooldown.
- The release builds the bundle in its own job with `contents: read` and no cache, and passes its SHA-256 to GoReleaser.
- The interface SBOM comes from the lockfile.
- One gap: the bundle drops every third-party notice (REV-007).

### Test quality

The Go tests of `internal/ui` and `internal/cli/ui_test.go` assert observable contracts and negative cases, and none is test theater. `FuzzAPIRequest` plants a canary outside `specs/`.

The web unit tests read the shared goldens.

The browser suite asserts concrete facts, and checks the policy after every check and before each page is left. I sampled one mutation of the suite and four of the web gate, and each failed for the reason it names.

Gaps:

- `outage` restarts the server on the same port and never navigates after the stop (REV-001, REV-003).
- The traversal test accepts any status but 200 (REV-006).
- The non-loopback clause of AC-03 is checked only through the printed address (REV-009).

The unit tests build with `autoCodeSplitting` off (`mode !== "test"`), so they cannot observe REV-001.

### Documentation and operability

The following agree with the behavior I observed:

- the CLI reference of `faber ui`;
- ADR 0012, and ADR 0011 with only its status changed;
- the skill `faber-preview`, whose shipped copy is identical to the one in this repository and names view segments, never a query key;
- `specs/README.md`, the guides and the README.

`git grep 'preview render'` under `docs/`, the templates, `.agents/`, `AGENTS.md`, `CONTRIBUTING.md`, `README.md` and `CHANGELOG.md` finds ADR 0011 and ADR 0012 alone. ADR 0012 names the superseded command in its context.

Drift: three documents say that `make build-go` gives a binary without the interface (REV-004).

## 3. AC Traceability

- AC-01: PASS — `TestUIServesUntilInterrupted` (part of `make ci-fast`, exit 0) asserts the printed `http://127.0.0.1:<port>/`, 200 for `/`, two IDs with the newer first, exit 0 on interruption, a refused dial afterwards, and `/specs/<id>` for a slug. In the lab, a real SIGINT gave exit 0 and `curl` then got exit 7.
- AC-02: PASS — In the lab, `faber ui no-such-spec` exits 1 with the same message as `faber status no-such-spec` (exit 1). `--port 70000` and `--json` exit 64. Outside a project, the command gives exit 1 and the error every command gives. A taken port gives exit 1 with "port <P> is in use…" and its address. `TestUIRefusesBeforeListening` asserts that nothing listens.
- AC-03: PASS — `Host: example.com` gets 403 with no project byte. `POST`, `PUT`, `DELETE` and `OPTIONS` get 405. `Origin` gets no `Access-Control-Allow-Origin`. Encoded `..` gets 404, and no file outside `specs/` was ever served. Non-loopback addresses of the machine refused the connection. Caveats: a plain `..` is first answered 307 by the path cleaning of `net/http` (REV-006), and the non-loopback clause has no direct automated check (REV-009).
- AC-04: PASS — `TestServingWritesNothing` passes in `make ci-fast`. In the worktree, `git status --porcelain` stayed empty after every view of several specs was opened and after the full browser suite.
- AC-05: PASS — In a checkout with no bundle, plain `go build ./cmd/faber` gave a binary whose `faber ui --port 0` exits 1 at once with the "built without the interface" message, which names how to get one with the interface. `faber status` and `faber check` exit 0 in that binary. `TestUIRefusesWithoutInterface` covers the same.
- AC-06: PASS — `faber preview render expire-stale-reservations` exits 64. The `faber preview check` tests pass in `make ci-fast`. `git grep 'preview render'` finds ADR 0011 and ADR 0012 alone. ADR 0012 names the command as the history it supersedes.
- AC-07: PASS — In the lab on `2026-12/14-latest-stable-versions`, the API and `faber status --json` agree on the state and digest of each record, 21 criteria, 52 items with their marks, and 5 final checks. The list is the reverse of the status order. The purpose starts at L9. `TestAPIAgreesWithStatus` passes.
- AC-08: PASS — The suite check `read_again` passes in `make test-ui` (exit 0). It marks the chosen item with `faber plan record` and asserts the mark, the counts, the new digest in Sources and a later reading time, with the same view, item and filter, and a reading on focus.
- AC-09: PASS — The suite check `hostile` passes: `window.ran` is undefined, no other host is contacted, and the three texts are present in Read, the Overview and Sources. `TestRecordsStayInert` passes.
- AC-10: PASS — `served` and the policy assertion after every check pass. In the lab, the CSP `default-src 'self'; script-src 'self'; …` is on every answer, and every resource came from the origin of the page in both themes.
- AC-11: PASS — The suite checks `list`, `filter` and `empty_project` pass: newest first, `9 of 12` with the amber verdict, no count without a plan, `unrecognized` with no zero, the filter kept by the brand, and `faber spec new` named.
- AC-12: PASS — The suite checks `start`, `plan_start` and `views_start` pass at 1366 × 768 (180 px at most) and at 360 × 640 (200 px at most) for the six views.
- AC-13: PASS — In the lab, the Overview of `2026-12/14-latest-stable-versions` shows the purpose at L9, 21 criteria, each milestone's counts and reopenings, the 5 final checks apart, 3 records, 3 evaluations with their own verdicts and revisions (f0254f2, 4a1663d, 69872f5), and the latest four entries. The suite check `overview` covers the links, Back and the focus.
- AC-14: PASS — The suite check `standing` passes on three evaluations: the amber first sentence, the two findings above the purpose, the pending evaluation in grey, and an approval that colors only its own row.
- AC-15: PASS — The suite check `addresses` passes. In the lab, the notices for an unknown item, criterion, entry, evaluation, record and line, and the list notice for an unknown spec, all appear.
- AC-16: PASS — The suite check `read_record` passes: the ten sections of the outline, the source byte for byte, the diagnostic line, and an absent `research.md`.
- AC-17: PASS — The suite checks `dense` and `detail_screens` pass at 1440 × 900, 1117 × 1279 and 1366 × 768.
- AC-18: PASS — In the lab, the Trace of `AC-08` reaches `M04.VAL03` and `M05.VAL03`. Only `M05.VAL03` shows a reopening (Completed, Reopened, Completed). The step of the reviews lists PASS with CHANGES_REQUESTED at f0254f2, then 4a1663d and 69872f5. The suite check `trace_chain` covers the keyboard order and the sources.
- AC-19: PASS — The suite check `evidence_filters` passes: the counts add up, `Reopened` and a phase intersect, clearing both restores record order, and the detail and its items open.
- AC-20: PASS — In the lab at 1440 × 900, evaluation 4 shows 5 open findings and 14 resolved, with rows of at most 44 px. `AC-13: FAIL` is listed and "Show the 22 that pass" holds the rest. Evaluation 3 lists 16 open findings. The suite check `review_groups` covers the same.
- AC-21: PASS — The unit test of contrast passes (4.5 or more for every pair). The suite check `every_state_marks` passes in both themes.
- AC-22: PASS — In the lab at 1440, the seven selections (a list row, a milestone, an item, an entry, a trace node, an evaluation, a filter segment) all have ground rgb(227, 239, 252) and ink rgb(20, 35, 58). The suite check `one_selection` failed under my mutation of the ink of a row (see REV-008 for a dead declaration).
- AC-23: PASS — The suite check `locks` passes.
- AC-24: PASS — The suite checks `phone_item` and `detail_screens` pass. In the lab at 360 × 640, the list and the six views of `2026-12/15-visualize-engineering-records` have a `scrollWidth` of 360.
- AC-25: PASS — The suite checks `sources` and `theme` pass, and a reload keeps the theme.
- AC-26: PASS — The suite check `language` passes for `pt-BR` and `en`. The typed labels make a missing Portuguese label fail `tsc`. One exception is outside the views of the criterion: the router's default "Not Found" (REV-005).
- AC-27: PASS — The suite check `keyboard_path` passes at 1366 × 768 and at 360 × 640.
- AC-28: PASS — In a clean worktree, `go build ./...` gives 0. Then `make build` gives 0, and the binary serves the interface. `git status --porcelain` is empty. `make clean` keeps `internal/ui/dist/.gitkeep`, and `go build ./...` gives 0 afterwards.
- AC-29: PASS — `make web-check`, which `make ci-fast` runs, exited 2 and named the file for each of four mutations: a type error (`src/chain.ts:56:9`), a failing unit test, an unformatted file (`src/chain.ts`) and coverage under its minimum. It passes on the delivered tree.
- AC-30: PASS — A range (`^19.3.1`) fails `TestEveryPinnedEntryOfThisRepositoryNamesItsSource`, and an unlisted dependency fails `TestEveryWrittenVersionIsListed`, both in the `test-coverage` step of `make ci-fast`. `make versions-check` printed one row for each direct dependency with its latest stable version from npm. Without a token, its advisory lookups hit the GitHub rate limit (exit 2), so I did not observe the advisory half.
- AC-31: PASS — Built by `make build`, e1c6050 gives 12,394,656 bytes and 164d559 gives 11,911,328 bytes: +483,328, under 2,000,000.
- AC-32: DEFERRED — The suite passes locally at 1440 and 360 px, and the mutation I sampled (`one_selection`) failed for the reason it names. The rest of the mutation record of the plan was not re-run. Deferred to the pull request phase. It is complete when `Interface in a browser` passes on the pull request and the ruleset of `main` requires it, a change of settings that needs the owner.
- AC-33: PASS — The suite check `outage` passes. In the lab, the notice "The server does not answer. Run faber ui again, then read again." appeared on the Plan after the stop, with the view and the facts kept. This criterion covers only the loaded Plan. The same failure outside it is REV-001, REV-002 and REV-003.

## 4. Findings

### REV-001: A view not loaded yet turns a stopped server into the browser's error page [MAJOR]

- **Source.**
  - `web/vite.config.ts:12` turns on `autoCodeSplitting`, so each view is a chunk that the browser fetches the first time it is opened.
  - When a chunk fails to load, `lazyRouteComponent` of `@tanstack/react-router` calls `window.location.reload()` once.
  - `scripts/test-ui.sh:536` (`outage`) never navigates after the stop.
- **Proof.** In the lab, on the served worktree:
  1. Open `/specs/2026-12/14-latest-stable-versions/plan?m=M05&item=M05.VAL03`. The page has loaded only the chunks of the Plan.
  2. Stop the server by its PID and give the window focus. The notice appears, as AC-33 asks.
  3. Choose the Review tab. The page reloads, and the browser shows "This site can't be reached … ERR_CONNECTION_REFUSED". The view, the selection, the facts, the time and the notice are gone.

  Choosing any row of the list after the stop gives the same error page.
- **Impact.**
  - FR-28 says that "a failed reading never leads elsewhere".
  - Section 9 of the requirements promises a notice "instead of an error page or a jump to the list".
  - This is the case the requirement names: the reader stopped `faber ui`, or the agent stopped it, and the tab stays open.
  - The unit tests build without code splitting, and the suite does not navigate after the stop, so nothing can catch it.
- **Remedy.**
  - Load the code of every view with the first page. Either turn `autoCodeSplitting` off, since the bundle is embedded and served from loopback and splitting saves nothing, or preload every route chunk at start.
  - Extend `outage` so that after the stop it chooses a view not opened before and a row of the list. It should assert the notice, the kept view and the absence of a reload.

### REV-002: The list hides a failed reading [MINOR]

- **Source.** `web/src/routes/index.tsx:34-99`. `Specs` renders the data of `useSuspenseQuery(specsQuery)` and never its error. `errorComponent` covers the first load alone.
- **Proof.** In the lab, with the list open, I stopped the server by its PID and dispatched `focus`. `/api/specs` was requested again, two requests in all. The page kept its 10 rows and showed no notice.
- **Impact.** FR-28 asks every failed reading to say why in one notice. The list instead presents stale rows as current.
- **Remedy.** Show `FailureNotice` on the list when its query holds an error beside its data, and assert it in the suite.

### REV-003: The notice names a command that cannot bring the page back on another port [MINOR]

- **Source.** `web/src/words.ts:19` and `:257`, and `web/src/parts.tsx:79-80`.
- **Proof.**
  - The notice says "Run faber ui again, then read again." whatever port the page is on.
  - `faber ui` alone listens on 3100. A page served on any other port, including the `--port 0` that the shipped `faber-preview` skill runs, can never read again after that command.
  - `outage` passes only because it restarts on the same port (`scripts/test-ui.sh:554`).
- **Impact.** FR-28 asks for "the command that starts it again". The command shown does not reach this page.
- **Remedy.** Name `faber ui --port <port of the page>` when the port of the page is not 3100. Have the skill restart a server it stopped on the same port.

### REV-004: The documentation says `make build-go` gives a binary without the interface [MINOR]

- **Source.** Three documents say the binary of `make build-go` refuses `faber ui` or lacks the interface:
  - `AGENTS.md:42`;
  - `CONTRIBUTING.md:24`;
  - `docs/reference/cli.md:245`.

  The help of `Makefile:78` is the correct one: "it embeds the interface only if it was built".
- **Proof.** In the worktree, `make build-go` after a `make build` produced a binary whose `faber ui` served the bundle. `//go:embed all:dist` (`internal/ui/server.go:32`) embeds whatever `internal/ui/dist/app/` holds.
- **Impact.** A contributor who trusts the docs can serve a stale bundle against a newer API without knowing it.
- **Remedy.** Say what the help says: `make build-go` embeds the bundle already built, if there is one. Only `go build` in a clean clone, or after `make clean`, refuses `faber ui`.

### REV-005: An unknown address shows the router's untranslated "Not Found" [MINOR]

- **Source.** Neither `web/src/routes/__root.tsx:12-16` nor `createRouter` in `web/src/app.tsx:26-31` defines a component for a path that matches no route.
- **Proof.**
  - `/nothing/here` renders the bare text "Not Found", with no bar, no brand and no notice.
  - `/specs/2026-12/15-visualize-engineering-records/bogus` renders the spec line with the Overview tab marked as current, and "Not Found" below it.
- **Impact.**
  - FR-25 asks for every label in English and Brazilian Portuguese.
  - FR-13 answers what does not exist with the nearest view and one notice.
  - At the root, the page offers no way back.
- **Remedy.** Add a translated not-found that opens the nearest view (the list, or the Overview of the spec) with one notice, and a check.

### REV-006: The traversal test asserts less than AC-03 states [MINOR]

- **Source.** `TestAPIRefusesPathsOutsideSpecs` (`internal/ui/server_test.go`) asserts no canary and no 200 under `/api/`, where AC-03 asks for 404.
- **Proof.** With `curl --path-as-is`:

  | Request | Answer |
  |---|---|
  | `/api/specs/../../go.mod` | 307 to `/go.mod`, which then answers 404 |
  | `/api/specs/2026-12/../14-latest-stable-versions` | 307 to `/api/specs/14-latest-stable-versions`, which then answers 200 |
  | the encoded forms | 404 |

  No answer read a file outside `specs/`.
- **Impact.** The security property holds, but the test would also accept answers the criterion excludes, and the criterion does not describe the redirect.
- **Remedy.** Choose one of the two:
  - answer 404 for a raw dot segment under `/api/` before the mux cleans it;
  - word AC-03 and the docs as "refused or redirected to the cleaned path, never a file outside `specs/`".

  In either case, assert the exact statuses in the test.

### REV-007: The shipped bundle carries no notice of the third-party code it contains [MINOR]

- **Source.**
  - `web/src/icons.tsx` keeps the ISC notice of Lucide and the MIT notice of Feather in its source.
  - The build keeps no legal comment.
  - The archives of `.goreleaser.yaml:35-44` carry Faber's `LICENSE` alone.
- **Proof.** `grep` for `Copyright`, `@license` and `MIT` across `internal/ui/dist/app/assets/*.js` finds nothing. Yet the bundle contains React, React DOM, TanStack Router and Query (all MIT) and the icon shapes.
- **Impact.** The MIT and ISC licenses ask for their notice in copies, and every release binary is a copy. The Go modules in the binary already ship the same way, so the gap predates this change, and this change widens it. An SBOM names the packages but is not the notice.
- **Remedy.** Generate a notices file from the lockfile and the Go modules. Embed and serve it, or add it to the archives, before release 0.4.3.

### REV-008: The ink of the selection mark is a dead declaration [SUGGESTION]

- **Source.** `web/src/styles.css:80-83` sets `color: var(--color-blue-ink)` on `[data-chosen]` in `@layer components`. The `text-ink` utilities on the chosen elements override it, for example at `web/src/routes/index.tsx:112` and `web/src/views/plan.tsx:165`.
- **Proof.** At 1440, every one of the seven selections of AC-22 measured ink rgb(20, 35, 58), the value of `--color-ink`. The chosen option of the theme menu, which has no ink utility, measured rgb(10, 92, 173).
- **Impact.** AC-22 holds. The comment "One mark for every selection" is untrue for the theme menu, and the rule reads as if it decided the ink.
- **Remedy.** Drop the color from the rule, or the utilities from the chosen elements, so that one rule decides.

### REV-009: The non-loopback refusal of AC-03 has no direct check [SUGGESTION]

- **Source.** `internal/cli/ui_test.go:90` asserts that the printed address starts with `http://127.0.0.1:`. The printed address comes from the listener (`internal/ui/server.go:82-87`).
- **Proof.**
  - A server bound to every interface prints another address and fails that test.
  - A change that binds every interface and prints a fixed host would pass every test.
  - I confirmed the refusal by hand on two non-loopback addresses of the machine.
- **Remedy.** In `TestUIServesUntilInterrupted`, dial a non-loopback address of the machine when one exists, and skip when none does.

## 5. Recommended Next Steps

1. Fix REV-001. Load every view's code with the page, and extend `outage` to navigate after the stop. Re-run `make ci-fast` and `make test-ui`.
2. Fix REV-002 and REV-003 together, since they share the same notice and the same check.
3. Correct the three documents of REV-004 and add the not-found of REV-005.
4. Decide REV-006: change the handler or reword the criterion.
5. Settle REV-007 before the notes of release 0.4.3 are written.
6. Request a re-evaluation with `faber review reassess`, naming the new revision.
7. The final checks of the plan remain for later phases:
   - the pull request checks and the ruleset change (AC-32), which need the owner;
   - `faber-docs` after the merge;
   - the notes of release 0.4.3.

   This review authorizes no merge and no publication.
