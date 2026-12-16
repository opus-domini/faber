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

## Re-evaluation (2026-12-16)

> Phase: local
> Revision: 13b00cb
> Verdict: APPROVED

### Independent verification

A reviewer who wrote none of these changes evaluated `13b00cb`. The nine findings of the first evaluation are resolved, and each fix has a check that fails when the fix is taken away. No criterion fails. AC-32 stays deferred to the pull request.

Four new MINOR findings are open:

- an address that names no view loses its notice when the Overview of the spec is locked (REV-010);
- the page of a spec whose first reading failed never reads again, and the fix of REV-001 makes that page the usual landing during an outage (REV-011);
- the comment of `read` heads `serveCommand` (REV-012);
- the mark of a selection has no blue ink, although FR-21 and the palette of the plan name one (REV-013).

None of them blocks approval for integration.

**Scope.**

- The range is `git diff 2f3db50..13b00cb`: nine commits, 25 files, +299 and −43 lines.
- I read every diff and checked each against the text of its finding and against FR-13, FR-21, FR-28, AC-03 and AC-33.
- No manifest, lockfile, `go.mod` or `go.sum` changed. `git diff --check 2f3db50..13b00cb` exited 0.
- The four final checks of the plan (L630 to L633) are still open.

**Isolation.** The checkout was clean at `13b00cb` before the checks. Every command ran in a detached sibling worktree at `../.worktrees/faber/reeval-13b00cb`. Each mutation was restored from a saved copy, and `git status --porcelain` in the worktree was empty after each one and at the end. I removed the worktree afterwards. The only file this evaluation changed in the checkout is this record.

| Command (worktree) | Exit | Observed |
|---|---|---|
| `mise exec -- make ci-full` | 0 | Go coverage 92.6% (minimum 75). `vp check`: 62 files formatted, 58 linted, no warning or type error. Web tests: 16 files, 181 tests. Web coverage 96.54 / 90.16 / 95.51 / 96.38. `docs-check`, `self-check`, `test-upgrade` and `govulncheck` ("No vulnerabilities found") passed. |
| `mise exec -- make test-ui` | 0 | "The interface passed 29 checks in a browser." |
| `scripts/go-test-nonempty.sh` with `-race -count=1`, one test at a time | 0 each | `TestAPIRefusesPathsOutsideSpecs`, `TestUIServesUntilInterrupted`, `TestUIRefusesBeforeListening`, `TestUIRefusesWithoutInterface`, `TestServingWritesNothing`, `TestAPIAgreesWithStatus`, `TestHarnessPortableText`, `TestOwnManagedFilesAreTheShippedOnes` |
| `go test -run '^$' -fuzz '^FuzzAPIRequest$' -fuzztime 30s ./internal/ui` | 0 | 5.58 M executions, 430 interesting inputs, no failure |
| `make build` | 0 | One script (`assets/index-*.js`, 448,056 bytes), one sheet and `licenses.txt` (15,705 bytes). `bin/faber` is 12,402,848 bytes. |
| `make build` of `164d559`, from `git archive` | 0 | 11,911,328 bytes |
| `make clean`, `go build ./...`, then `go build ./cmd/faber` | 0 / 0 / 0 | The plain binary's `faber ui --port 0` exits 1 with "this faber was built without the interface". Its `faber status` and `faber check` exit 0. `internal/ui/dist/.gitkeep` is kept. |

Mutations, each restored byte for byte:

| Mutation | Check | Exit | Observed |
|---|---|---|---|
| `autoCodeSplitting: true` in `web/vite.config.ts` | `CHECK=outage make test-ui` | 2 | "Waited in vain: A view not opened yet draws from the facts read" |
| the list without its `FailureNotice` | `vp test run src/app.test.tsx`, then `CHECK=outage make test-ui` | 1, 2 | The new list test fails, then "Waited in vain: The list says that the server does not answer". |
| `serveCommand` always `faber ui` | `vp test run src/api.test.ts`, then `CHECK=outage make test-ui` | 1, 2 | "expected 'faber ui' to be 'faber ui --port 40123'", then "Waited in vain: A notice says that the server does not answer and names faber ui on the port of the page". |
| no `defaultNotFoundComponent` | `vp test run src/app.test.tsx src/spec.test.tsx`, then `CHECK=addresses make test-ui` | 1, 2 | Both new unit tests fail, then "Waited in vain: The page of …/nothing/here draws its title". |
| `guard(port, mux)`, without `exact` | `TestAPIRefusesPathsOutsideSpecs` | 1 | Four addresses answer 307, one of them to `/api/outside.txt`. |
| listen on every interface while printing `127.0.0.1` | `TestUIServesUntilInterrupted` | 1 | "the server answers on …, an address that is not loopback" |
| `color: var(--color-blue-ink)` back on `[data-chosen]` | `CHECK=one_selection make test-ui` | 2 | "The chosen theme has the ground and ink rgb(227, 239, 252) ; rgb(10, 92, 173), not rgb(227, 239, 252) ; rgb(20, 35, 58)." |
| `iconNotices()` taken out of the plugins | `CHECK=served make test-ui` | 2 | "/licenses.txt lacks Copyright (c) 2026 Lucide Icons and Contributors" |

Lab work, with the binary of the worktree:

- **Server.** I probed `faber ui --port 0`, serving the worktree, with `curl --path-as-is`.
  - These paths answer 404 JSON with the policy: `/api/specs/../../go.mod`, `/api/specs/2026-12/../14-latest-stable-versions`, `/api/specs/2026-12/14-latest-stable-versions/..`, `/api/specs/./…`, `/api/specs//…`, `/api/specs/`, `/api/`, `..%2F..%2Fgo.mod`, `%2e%2e/go.mod` and `2026-12%2F14-latest-stable-versions`.
  - The spec itself and the list answer 200.
  - A `HEAD` of a dot path answers 404. A `POST` answers 405, and `Host: example.com` gets 403, so the guard still runs first.
  - `/licenses.txt` answers 200 as `text/plain; charset=utf-8`, with the policy and `no-cache`.
  - Outside `/api/`, `/specs/../../go.mod` is still redirected by the mux to `/go.mod`, which answers 404. The bundle holds no file of the project.
- **Refusals.**
  - `faber ui no-such-spec` exits 1 with the message of `faber status no-such-spec`, which also exits 1.
  - `--port 70000` and `--json` exit 64.
  - A port held by another process gives exit 1 and names its address.
- **Outage, in a browser.** I used `agent-browser` at 1440 × 900. I opened the Plan of `2026-12/14-latest-stable-versions` through the list, so the Review, Trace, Evidence and Read views had never been shown. Then I stopped the server.
  - Each of those four tabs drew its view from the facts already read, under one notice: "The server does not answer. Run faber ui --port <P> again, then read again."
  - `window.kept`, set before the stop, survived every step. The page had loaded two scripts, `theme.js` and the one bundle.
  - The brand then showed the list, with its 10 rows under the same notice.
  - A row of a spec never read opened its address with the notice, and the page did not reload.
  - With `faber ui --port <P>` running again, that last page kept its notice after `focus` and `visibilitychange` (REV-011). Back, then Forward, drew the Overview.
- **Not found, in a browser.**
  - `/nothing/here` opens the list with "No page at /nothing/here. Here are the specs of this project." `/specs/2026-12` does the same.
  - `/specs/2026-12/15-serve-spec-interface/bogus` opens the Overview with "No view at /specs/2026-12/15-serve-spec-interface/bogus. Here is the overview of this spec.", and the Overview tab is the only current one.
  - `/specs/2026-12/01-no-such/bogus` opens the list with the notice of a missing spec.
  - In a scratch project configured for `pt-BR`, `/nada/aqui` gives "Não há página em /nada/aqui. Estas são as specs deste projeto." For a spec with requirements alone, `…/bogus` gives "Não há visão em …" beside the notice of the locks.
  - A spec with no recognized record behaves differently: `…/bogus` opens Read with the notice of the locks alone (REV-010).

This verdict covers the local tip. Remote CI, the ruleset, the merge and release 0.4.3 were outside it. No version moved, so I did not re-run `make versions-check` or `npm audit`. Chromium was the only browser.

### Previous findings

- REV-001: RESOLVED — 82347bb drops `autoCodeSplitting`. The default of `@tanstack/router-plugin` leaves it off, and the build emits one script. In the lab, four tabs never shown before drew their views after the server stopped, and the page did not reload. The extended `outage` check opens the Review after the stop and asserts `window.kept`, and it fails when code splitting is turned back on. The unit tests now build as the bundle does.
- REV-002: RESOLVED — `web/src/routes/index.tsx` draws `FailureNotice` when the query holds an error beside its rows. Both of these fail when the notice is removed: the new unit test in `app.test.tsx`, and the `outage` steps "The list says that the server does not answer" and "The list keeps its rows under the notice". In the lab the 10 rows stayed under the notice.
- REV-003: RESOLVED — `serveCommand` names `faber ui` on port 3100 and `faber ui --port <P>` on any other port. It does so in the notice of a view, of the list and of the root error page, in both languages. `api.test.ts` fails when the port is dropped, and so does `outage`, which serves on a free port. The shipped skill and its copy now say to serve a page again on its own port. `.faber.json` carries the new digest, and `TestOwnManagedFilesAreTheShippedOnes` passes.
- REV-004: RESOLVED — `AGENTS.md`, `CONTRIBUTING.md` and `docs/reference/cli.md` now say that `make build-go` and a plain `go build` embed whatever bundle `internal/ui/dist/app/` holds. They refuse `faber ui` only in a fresh clone or after `make clean`. The installation guide and the architecture page now say the same. I confirmed both halves: after `make build` the bundle is embedded, and after `make clean` the plain binary refuses.
- REV-005: RESOLVED — `defaultNotFoundComponent` leads an address that names nothing to the list, or to the Overview of the spec it names, with a translated notice. Two unit tests and two steps of `addresses` fail without it. No page shows the router's "Not Found" any more. REV-010 covers one case the fix misses.
- REV-006: RESOLVED — `exact` in `internal/ui/server.go` answers 404 JSON to any path under `/api/` that `path.Clean` would change, before the mux can redirect it. `TestAPIRefusesPathsOutsideSpecs` now asserts exactly 404 for plain dot segments, `./`, `//` and the encoded forms, and asserts that the spec itself answers 200. Without `exact` the test fails on four 307 answers.
- REV-007: RESOLVED — `licenses.txt` now ships with the bundle.
  - `build.license` writes the name, version, license and text of the 11 packages the bundle holds: the four direct dependencies and seven transitive ones.
  - `iconNotices` appends the ISC notice of Lucide and the MIT notice of Feather from the head of `icons.tsx`. The build fails when either part is missing.
  - The release job packs the whole directory, so the binary of every archive carries the file, and `faber ui` serves it at `/licenses.txt`.
  - `served` asserts each direct dependency, the content type and both icon notices.

  The notices of the Go modules in the binary still do not ship. That gap predates this spec, and the first evaluation already set it apart from this one.
- REV-008: RESOLVED — The rule `[data-chosen]` now sets the ground alone, and `one_selection` compares the chosen theme with the seven other selections. The check fails when the blue ink comes back. The ink that remains is the neutral one; REV-013 compares it with FR-21.
- REV-009: RESOLVED — `TestUIServesUntilInterrupted` dials the port on every address of the machine that is neither loopback nor link-local. A server that listens on every interface and still prints `127.0.0.1` fails it. On a machine with loopback alone, the test logs that it dialed nothing, so the clause goes unchecked on such a machine only.

### REV-010: An address that names no view loses its notice when the Overview of the spec is locked [MINOR]

- **Source.**
  - `Nowhere` in `web/src/app.tsx:49-58` navigates to `/specs/$month/$day` with `state: { nowhere }`.
  - The `beforeLoad` of the Overview calls `guard` (`web/src/frame.tsx:45-59`). When the Overview is locked, `guard` throws a `redirect` to Read that carries no state.
- **Proof.** In the `pt-BR` scratch project:
  - `/specs/2026-11/03-legacy-notes/bogus`, a spec with no recognized record, opened `/specs/2026-11/03-legacy-notes/read/requirements` with the notice of the locks alone. Nothing said that `/bogus` names no view.
  - `/specs/2026-12/14-rotate-keys/bogus`, a spec with requirements alone, showed both notices.
- **Impact.**
  - `docs/reference/cli.md:242`, a sentence added by a536c04, says that such an address opens the nearest view "with one notice that names what was not found".
  - The reader of a spec in the oldest format, where a stale address is most likely, is not told.
  - Carrying the state as it stands would not be enough, because the notice says "Here is the overview of this spec" and the page shown would be Read.
- **Remedy.** Carry `nowhere` through the redirect of `guard` and word the notice by the view it lands on, or send `Nowhere` to the entry view of the spec. Add a unit test on a spec whose Overview is locked.

### REV-011: The page of a spec whose first reading failed never reads again [MINOR]

- **Source.** `ReadingFailed` (`web/src/parts.tsx:242-251`) is the `errorComponent` of `/specs/$month/$day` (`route.tsx:23`). It draws the bar without the control to read again. No query observes the spec, so the focus reads nothing either.
- **Proof.** In the lab, with the server stopped, choosing a row of the list whose spec was never read gave this page with "The server does not answer. Run faber ui --port <P> again, then read again." With `faber ui --port <P>` running again, the window got `focus` and `visibilitychange`, and the notice stayed with no view under it. Back, then Forward, drew the Overview.
- **Impact.**
  - Before the fixes, this page appeared only when the inspection failed on a first reading. The fix of REV-001 makes it the usual landing for a row chosen during an outage, and the `outage` check now ends on it.
  - The notice asks the reader to read again, and FR-07 reads again when the window gets the attention back. Yet nothing on this page reads. Only a reload or a navigation does.
  - FR-28 says that the notice goes when a reading succeeds. No facts are lost, because there were none.
- **Remedy.** Give that page the control to read again and let it react to the focus, for example with `router.invalidate()`. Extend `outage` to restart the server on that page and to assert that the notice goes and the Overview draws.

### REV-012: The comment of `read` heads `serveCommand` [MINOR]

- **Source.** `web/src/api.ts:17-25`. 82347bb inserted `serveCommand` and its comment between `read` and the comment that describes it.
- **Impact.** `read` has lost its comment. `serveCommand` sits under two, and the first describes another function.
- **Remedy.** Move the two lines that describe `read` back above it.

### REV-013: The mark of a selection has no blue ink, although FR-21 and the palette of the plan name one [MINOR]

- **Source.**
  - FR-21 asks for "a tinted ground with blue ink".
  - The palette of the plan (`plan.md:80`) gives Blue, for "selection and links", as `#0a5cad` on `#e3effc` in light and `#8cc4ff` on `#1b3a5c` in dark.
  - 8e1c88b removes `color: var(--color-blue-ink)` from `[data-chosen]` (`web/src/styles.css:77-83`), and the comment of the rule now says that a selection keeps the ink of its text.
- **Proof.**
  - At e1c6050 the seven selections already had the neutral ink, rgb(20, 35, 58). The theme option was the one element with the blue ink.
  - `one_selection` checks that the selections are alike. It passes with the neutral ink on all eight and would also pass with the blue ink on all eight.
- **Impact.**
  - AC-22 holds, and the neutral ink has more contrast. The drawn mark differs from FR-21 and from the palette in its ink alone.
  - The first evaluation offered two remedies for REV-008. The one chosen settles the code against the wording of the requirement, and no record says that this departure is accepted.
- **Remedy.** Choose one of the two:
  - give every chosen element the blue ink, by dropping their ink utilities and putting the color back in the one rule;
  - have the owner accept a mark of ground alone, and say so in the next record that describes the selection.

### Recommended next steps

1. Fix REV-010 to REV-013 on this branch, or have the owner accept them, before the pull request is merged. None of them blocks this approval.
2. Open the pull request. AC-32 is complete when `Interface in a browser` passes on it and the ruleset of `main` requires that check, a change of settings that needs the owner.
3. Run `faber-docs` after the merge. Write the notes of release 0.4.3 with the owner's word.

This approval is for integration after the pull request checks. It authorizes no merge and no publication.

### Acceptance criteria

- AC-01: PASS — `TestUIServesUntilInterrupted` passed in `make ci-full` and alone. It asserts the printed address, 200 for `/`, both IDs with the newer first, exit 0 on interruption, a refused port afterwards and `/specs/<id>` for a slug.
- AC-02: PASS — In the lab, `faber ui no-such-spec` exits 1 with the message of `faber status no-such-spec`. `--port 70000` and `--json` exit 64. A held port gives exit 1 and names its address. `TestUIRefusesBeforeListening` passes.
- AC-03: PASS — Plain and encoded `..` now answer 404 JSON (REV-006), and no answer carried a file outside `specs/`. `Host: example.com` gets 403 and `POST` gets 405. `TestServerAnswersLoopbackHostsAlone`, `TestServerRefusesEveryOtherMethod` and `TestServerGrantsNoOtherOrigin` pass in `make ci-full`. A server bound to every interface now fails `TestUIServesUntilInterrupted` (REV-009).
- AC-04: PASS — `TestServingWritesNothing` passes. `git status --porcelain` of the worktree stayed empty after the suite, the lab and every mutation.
- AC-05: PASS — After `make clean`, a plain `go build ./cmd/faber` gives a binary whose `faber ui` exits 1 and names how to get the interface. Its `faber status` and `faber check` exit 0. `TestUIRefusesWithoutInterface` passes.
- AC-06: PASS — No commit of the range touches the command tree. `git grep 'preview render'` over `docs/`, the templates, `.agents/`, `AGENTS.md`, `CONTRIBUTING.md`, `README.md`, `CHANGELOG.md` and `specs/README.md` still finds ADR 0011 and ADR 0012 alone, as in the first evaluation.
- AC-07: PASS — `TestAPIAgreesWithStatus` passes. The range changes no answer of the API, only the refusal of paths that are not clean.
- AC-08: PASS — The suite check `read_again` passes in `make test-ui` (exit 0).
- AC-09: PASS — `hostile` passes, and so does `TestRecordsStayInert` in `make ci-full`.
- AC-10: PASS — `served` and the assertion of the policy after every check pass. `/licenses.txt` carries the policy. The page in the lab loaded `theme.js` and one script, both from its own origin.
- AC-11: PASS — `list`, `filter` and `empty_project` pass.
- AC-12: PASS — `start`, `plan_start` and `views_start` pass.
- AC-13: PASS — `overview` passes.
- AC-14: PASS — `standing` passes.
- AC-15: PASS — `addresses` passes, with its two new steps for an address that names no page and one that names no view. Both steps fail without the not-found component.
- AC-16: PASS — `read_record` passes.
- AC-17: PASS — `dense` and `detail_screens` pass.
- AC-18: PASS — `trace_chain` passes.
- AC-19: PASS — `evidence_filters` passes.
- AC-20: PASS — `review_groups` passes.
- AC-21: PASS — The unit test of contrast passes in `make ci-full`, and `every_state_marks` passes in both themes.
- AC-22: PASS — `one_selection` passes on eight selections and fails when the theme takes another ink. REV-013 compares the ink with FR-21.
- AC-23: PASS — `locks` passes.
- AC-24: PASS — `phone_item` and `detail_screens` pass.
- AC-25: PASS — `sources` and `theme` pass.
- AC-26: PASS — `language` passes, and `labels.test` keeps every key translated. In the lab the two new notices read in Portuguese in a `pt-BR` project.
- AC-27: PASS — `keyboard_path` passes.
- AC-28: PASS — `make build` in the clean worktree gave 0 and an empty `git status --porcelain`. `make clean` keeps `internal/ui/dist/.gitkeep`, and `go build ./...` gives 0 afterwards.
- AC-29: PASS — `make web-check` passes inside `make ci-full`. The range changes the gate only by the address of the test page. The three unit tests I broke failed under `vp test run`, the command that `web-check` runs. The four mutations of the gate in the first evaluation still stand.
- AC-30: PASS — No dependency moved. `TestEveryWrittenVersionIsListed` and `TestEveryPinnedEntryOfThisRepositoryNamesItsSource` passed in the `test-coverage` step of `make ci-full`. I did not re-run `make versions-check`.
- AC-31: PASS — Built by `make build`, `13b00cb` gives 12,402,848 bytes and `164d559` gives 11,911,328 bytes: +491,520, under 2,000,000.
- AC-32: DEFERRED — The suite passes locally at 1440 and 360 px, and each of the eight mutations above failed the check it names. Deferred to the pull request phase. It is complete when `Interface in a browser` passes on the pull request and the ruleset of `main` requires it, a change of settings that needs the owner.
- AC-33: PASS — `outage` passes, and now stops the server a second time. After that stop, a view never opened draws from the facts read, the list keeps its rows under the notice, and a spec never read says why in place, all without a reload. The notice names `faber ui --port <P>`. REV-011 covers that last page once the server is back.
