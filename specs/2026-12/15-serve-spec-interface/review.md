<!-- faber:review v8 en -->
# Independent review — serve spec interface

- **Requirements** [requirements.md](requirements.md)

## 1. Verdict

**The test gives the focus of the window, and only a missing executable bit stays open**

- **Verdict** APPROVED · [EVAL-006](#eval-006)
- **Reviewed** 2026-12-16 on 594aa17
- **Limit** The browser suite was not run. · [EVAL-006](#eval-006)
- **Limit** Remote CI, the ruleset, the merge and release 0.4.3 were outside it. · [EVAL-006](#eval-006)
- **Deferred** AC-32: The suite passes locally at 1440 and 360 px on the same bundle. The range adds no behavior that AC-08 to AC-27 name. Deferred to the pull request phase. It is complete when `Interface in a browser` passes on the pull request and the ruleset of `main` requires it, a change of settings that needs the owner. · [EVAL-006](#eval-006)

### Findings

- [ ] [REV-014](#rev-014) [MINOR]: Two commits of the range leave `scripts/test-ui.sh` without its executable bit
- [x] [REV-001](#rev-001) [MAJOR]: A view not loaded yet turns a stopped server into the browser's error page · resolved in [EVAL-002](#eval-002)
- [x] [REV-002](#rev-002) [MINOR]: The list hides a failed reading · resolved in [EVAL-002](#eval-002)
- [x] [REV-003](#rev-003) [MINOR]: The notice names a command that cannot bring the page back on another port · resolved in [EVAL-002](#eval-002)
- [x] [REV-004](#rev-004) [MINOR]: The documentation says `make build-go` gives a binary without the interface · resolved in [EVAL-002](#eval-002)
- [x] [REV-005](#rev-005) [MINOR]: An unknown address shows the router's untranslated "Not Found" · resolved in [EVAL-002](#eval-002)
- [x] [REV-006](#rev-006) [MINOR]: The traversal test asserts less than AC-03 states · resolved in [EVAL-002](#eval-002)
- [x] [REV-007](#rev-007) [MINOR]: The shipped bundle carries no notice of the third-party code it contains · resolved in [EVAL-002](#eval-002)
- [x] [REV-008](#rev-008) [SUGGESTION]: The ink of the selection mark is a dead declaration · resolved in [EVAL-002](#eval-002)
- [x] [REV-009](#rev-009) [SUGGESTION]: The non-loopback refusal of AC-03 has no direct check · resolved in [EVAL-002](#eval-002)
- [x] [REV-010](#rev-010) [MINOR]: An address that names no view loses its notice when the Overview of the spec is locked · resolved in [EVAL-003](#eval-003)
- [x] [REV-011](#rev-011) [MINOR]: The page of a spec whose first reading failed never reads again · resolved in [EVAL-003](#eval-003)
- [x] [REV-012](#rev-012) [MINOR]: The comment of `read` heads `serveCommand` · resolved in [EVAL-003](#eval-003)
- [x] [REV-013](#rev-013) [MINOR]: The mark of a selection has no blue ink, although FR-21 and the palette of the plan name one · resolved in [EVAL-003](#eval-003)
- [x] [REV-015](#rev-015) [MINOR]: Read again on a page whose first reading failed drops the focus · resolved in [EVAL-004](#eval-004)
- [x] [REV-016](#rev-016) [SUGGESTION]: The list under its notice offers no control to read again · resolved in [EVAL-004](#eval-004)
- [x] [REV-017](#rev-017) [MINOR]: Read again now leaves a view that its reading locks, and a reading on the focus of the window does not · resolved in [EVAL-005](#eval-005)
- [x] [REV-018](#rev-018) [MINOR]: The test of REV-017 names the focus of the window, which it never gives · resolved in [EVAL-006](#eval-006)

### Criteria

- **Deferred** AC-32 · [EVAL-006](#eval-006)
- **Passed** AC-01–AC-31, AC-33 · [EVAL-006](#eval-006)

### History

| Evaluation | Reviewed | Verdict | Open |
| --- | --- | --- | ---: |
| [EVAL-006](#eval-006) The test gives the focus of the window, and only a missing executable bit stays open | 2026-12-16 on 594aa17 | APPROVED | 1 |
| [EVAL-005](#eval-005) Both ways to read again keep the view, and one test does not give the focus that it names | 2026-12-16 on 724d38c | APPROVED | 2 |
| [EVAL-004](#eval-004) The focus stays, but reading again leaves a view that the new facts lock | 2026-12-16 on 96a5fc4 | APPROVED | 2 |
| [EVAL-003](#eval-003) The four are resolved, and reading again after a failure drops the focus | 2026-12-16 on dc145db | APPROVED | 3 |
| [EVAL-002](#eval-002) The nine findings are resolved, and four minor ones appear | 2026-12-16 on 13b00cb | APPROVED | 4 |
| [EVAL-001](#eval-001) A view not loaded yet turns a stopped server into the browser's error page | Unrecorded on e1c6050 | CHANGES_REQUESTED | 9 |

## 2. Evaluations

### EVAL-001

**A view not loaded yet turns a stopped server into the browser's error page**

- **Verdict** CHANGES_REQUESTED
- **Reviewed** Unrecorded on e1c6050
- **Limit** This review covers local verification only. Remote CI, the ruleset change, the merge and release 0.4.3 belong to later phases.

<!-- faber:reviewed content sha256:4ac8aae235f7fcb82daaf6983bc8c496879563de34b97f20bfe212404576f865 -->

Scope: `git diff 164d559...e1c6050` on `feat/serve-spec-interface`. That is 11 commits from 336d1f2 to e1c6050, 164 files changed, +20,834 and −4,189 lines. The change replaces `faber preview render` with `faber ui`, which has these parts:

- a loopback server in `internal/ui`: the guard, the policy, and a read-only JSON API over `internal/spec`;
- a React interface in `web/`, embedded at build time;
- a browser suite;
- CI and release jobs, the dependency inventory, the docs, and ADR 0012.

The checkout under review was clean at e1c6050 when the review started.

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

#### Findings

##### REV-001

**A view not loaded yet turns a stopped server into the browser's error page**

- **Severity** MAJOR

**Source.**

- `web/vite.config.ts:12` turns on `autoCodeSplitting`, so each view is a chunk that the browser fetches the first time it is opened.
- When a chunk fails to load, `lazyRouteComponent` of `@tanstack/react-router` calls `window.location.reload()` once.
- `scripts/test-ui.sh:536` (`outage`) never navigates after the stop.

**Proof.** In the lab, on the served worktree:
1. Open `/specs/2026-12/14-latest-stable-versions/plan?m=M05&item=M05.VAL03`. The page has loaded only the chunks of the Plan.
2. Stop the server by its PID and give the window focus. The notice appears, as AC-33 asks.
3. Choose the Review tab. The page reloads, and the browser shows "This site can't be reached … ERR_CONNECTION_REFUSED". The view, the selection, the facts, the time and the notice are gone.

Choosing any row of the list after the stop gives the same error page.

**Impact.**

- FR-28 says that "a failed reading never leads elsewhere".
- Section 9 of the requirements promises a notice "instead of an error page or a jump to the list".
- This is the case the requirement names: the reader stopped `faber ui`, or the agent stopped it, and the tab stays open.
- The unit tests build without code splitting, and the suite does not navigate after the stop, so nothing can catch it.

**Remedy.**

- Load the code of every view with the first page. Either turn `autoCodeSplitting` off, since the bundle is embedded and served from loopback and splitting saves nothing, or preload every route chunk at start.
- Extend `outage` so that after the stop it chooses a view not opened before and a row of the list. It should assert the notice, the kept view and the absence of a reload.

##### REV-002

**The list hides a failed reading**

- **Severity** MINOR
- **Where** `web/src/routes/index.tsx:34-99`

`Specs` renders the data of `useSuspenseQuery(specsQuery)` and never its error. `errorComponent` covers the first load alone.

**Proof.** In the lab, with the list open, I stopped the server by its PID and dispatched `focus`. `/api/specs` was requested again, two requests in all. The page kept its 10 rows and showed no notice.

**Impact.** FR-28 asks every failed reading to say why in one notice. The list instead presents stale rows as current.

- **Fix** Show `FailureNotice` on the list when its query holds an error beside its data, and assert it in the suite.

##### REV-003

**The notice names a command that cannot bring the page back on another port**

- **Severity** MINOR
- **Where** `web/src/words.ts:19` and `:257`, and `web/src/parts.tsx:79-80`.

**Proof.**

- The notice says "Run faber ui again, then read again." whatever port the page is on.
- `faber ui` alone listens on 3100. A page served on any other port, including the `--port 0` that the shipped `faber-preview` skill runs, can never read again after that command.
- `outage` passes only because it restarts on the same port (`scripts/test-ui.sh:554`).

**Impact.** FR-28 asks for "the command that starts it again". The command shown does not reach this page.

- **Fix** Name `faber ui --port <port of the page>` when the port of the page is not 3100. Have the skill restart a server it stopped on the same port.

##### REV-004

**The documentation says `make build-go` gives a binary without the interface**

- **Severity** MINOR

**Source.** Three documents say the binary of `make build-go` refuses `faber ui` or lacks the interface:
- `AGENTS.md:42`;
- `CONTRIBUTING.md:24`;
- `docs/reference/cli.md:245`.

The help of `Makefile:78` is the correct one: "it embeds the interface only if it was built".

**Proof.** In the worktree, `make build-go` after a `make build` produced a binary whose `faber ui` served the bundle. `//go:embed all:dist` (`internal/ui/server.go:32`) embeds whatever `internal/ui/dist/app/` holds.

**Impact.** A contributor who trusts the docs can serve a stale bundle against a newer API without knowing it.

- **Fix** Say what the help says: `make build-go` embeds the bundle already built, if there is one. Only `go build` in a clean clone, or after `make clean`, refuses `faber ui`.

##### REV-005

**An unknown address shows the router's untranslated "Not Found"**

- **Severity** MINOR

**Source.** Neither `web/src/routes/__root.tsx:12-16` nor `createRouter` in `web/src/app.tsx:26-31` defines a component for a path that matches no route.

**Proof.**

- `/nothing/here` renders the bare text "Not Found", with no bar, no brand and no notice.
- `/specs/2026-12/15-visualize-engineering-records/bogus` renders the spec line with the Overview tab marked as current, and "Not Found" below it.

**Impact.**

- FR-25 asks for every label in English and Brazilian Portuguese.
- FR-13 answers what does not exist with the nearest view and one notice.
- At the root, the page offers no way back.

- **Fix** Add a translated not-found that opens the nearest view (the list, or the Overview of the spec) with one notice, and a check.

##### REV-006

**The traversal test asserts less than AC-03 states**

- **Severity** MINOR

**Source.** `TestAPIRefusesPathsOutsideSpecs` (`internal/ui/server_test.go`) asserts no canary and no 200 under `/api/`, where AC-03 asks for 404.

**Proof.** With `curl --path-as-is`:

| Request | Answer |
|---|---|
| `/api/specs/../../go.mod` | 307 to `/go.mod`, which then answers 404 |
| `/api/specs/2026-12/../14-latest-stable-versions` | 307 to `/api/specs/14-latest-stable-versions`, which then answers 200 |
| the encoded forms | 404 |

No answer read a file outside `specs/`.

**Impact.** The security property holds, but the test would also accept answers the criterion excludes, and the criterion does not describe the redirect.

**Remedy.** Choose one of the two:
- answer 404 for a raw dot segment under `/api/` before the mux cleans it;
- word AC-03 and the docs as "refused or redirected to the cleaned path, never a file outside `specs/`".

In either case, assert the exact statuses in the test.

##### REV-007

**The shipped bundle carries no notice of the third-party code it contains**

- **Severity** MINOR

**Source.**

- `web/src/icons.tsx` keeps the ISC notice of Lucide and the MIT notice of Feather in its source.
- The build keeps no legal comment.
- The archives of `.goreleaser.yaml:35-44` carry Faber's `LICENSE` alone.

**Proof.** `grep` for `Copyright`, `@license` and `MIT` across `internal/ui/dist/app/assets/*.js` finds nothing. Yet the bundle contains React, React DOM, TanStack Router and Query (all MIT) and the icon shapes.

**Impact.** The MIT and ISC licenses ask for their notice in copies, and every release binary is a copy. The Go modules in the binary already ship the same way, so the gap predates this change, and this change widens it. An SBOM names the packages but is not the notice.

- **Fix** Generate a notices file from the lockfile and the Go modules. Embed and serve it, or add it to the archives, before release 0.4.3.

##### REV-008

**The ink of the selection mark is a dead declaration**

- **Severity** SUGGESTION

**Source.** `web/src/styles.css:80-83` sets `color: var(--color-blue-ink)` on `[data-chosen]` in `@layer components`. The `text-ink` utilities on the chosen elements override it, for example at `web/src/routes/index.tsx:112` and `web/src/views/plan.tsx:165`.

**Proof.** At 1440, every one of the seven selections of AC-22 measured ink rgb(20, 35, 58), the value of `--color-ink`. The chosen option of the theme menu, which has no ink utility, measured rgb(10, 92, 173).

**Impact.** AC-22 holds. The comment "One mark for every selection" is untrue for the theme menu, and the rule reads as if it decided the ink.

- **Fix** Drop the color from the rule, or the utilities from the chosen elements, so that one rule decides.

##### REV-009

**The non-loopback refusal of AC-03 has no direct check**

- **Severity** SUGGESTION

**Source.** `internal/cli/ui_test.go:90` asserts that the printed address starts with `http://127.0.0.1:`. The printed address comes from the listener (`internal/ui/server.go:82-87`).

**Proof.**

- A server bound to every interface prints another address and fails that test.
- A change that binds every interface and prints a fixed host would pass every test.
- I confirmed the refusal by hand on two non-loopback addresses of the machine.

- **Fix** In `TestUIServesUntilInterrupted`, dial a non-loopback address of the machine when one exists, and skip when none does.

#### Criteria

- **Passed** AC-01: `TestUIServesUntilInterrupted` (part of `make ci-fast`, exit 0) asserts the printed `http://127.0.0.1:<port>/`, 200 for `/`, two IDs with the newer first, exit 0 on interruption, a refused dial afterwards, and `/specs/<id>` for a slug. In the lab, a real SIGINT gave exit 0 and `curl` then got exit 7.
- **Passed** AC-02: In the lab, `faber ui no-such-spec` exits 1 with the same message as `faber status no-such-spec` (exit 1). `--port 70000` and `--json` exit 64. Outside a project, the command gives exit 1 and the error every command gives. A taken port gives exit 1 with "port \<P> is in use…" and its address. `TestUIRefusesBeforeListening` asserts that nothing listens.
- **Passed** AC-03: `Host: example.com` gets 403 with no project byte. `POST`, `PUT`, `DELETE` and `OPTIONS` get 405. `Origin` gets no `Access-Control-Allow-Origin`. Encoded `..` gets 404, and no file outside `specs/` was ever served. Non-loopback addresses of the machine refused the connection. Caveats: a plain `..` is first answered 307 by the path cleaning of `net/http` (REV-006), and the non-loopback clause has no direct automated check (REV-009).
- **Passed** AC-04: `TestServingWritesNothing` passes in `make ci-fast`. In the worktree, `git status --porcelain` stayed empty after every view of several specs was opened and after the full browser suite.
- **Passed** AC-05: In a checkout with no bundle, plain `go build ./cmd/faber` gave a binary whose `faber ui --port 0` exits 1 at once with the "built without the interface" message, which names how to get one with the interface. `faber status` and `faber check` exit 0 in that binary. `TestUIRefusesWithoutInterface` covers the same.
- **Passed** AC-06: `faber preview render expire-stale-reservations` exits 64. The `faber preview check` tests pass in `make ci-fast`. `git grep 'preview render'` finds ADR 0011 and ADR 0012 alone. ADR 0012 names the command as the history it supersedes.
- **Passed** AC-07: In the lab on `2026-12/14-latest-stable-versions`, the API and `faber status --json` agree on the state and digest of each record, 21 criteria, 52 items with their marks, and 5 final checks. The list is the reverse of the status order. The purpose starts at L9. `TestAPIAgreesWithStatus` passes.
- **Passed** AC-08: The suite check `read_again` passes in `make test-ui` (exit 0). It marks the chosen item with `faber plan record` and asserts the mark, the counts, the new digest in Sources and a later reading time, with the same view, item and filter, and a reading on focus.
- **Passed** AC-09: The suite check `hostile` passes: `window.ran` is undefined, no other host is contacted, and the three texts are present in Read, the Overview and Sources. `TestRecordsStayInert` passes.
- **Passed** AC-10: `served` and the policy assertion after every check pass. In the lab, the CSP `default-src 'self'; script-src 'self'; …` is on every answer, and every resource came from the origin of the page in both themes.
- **Passed** AC-11: The suite checks `list`, `filter` and `empty_project` pass: newest first, `9 of 12` with the amber verdict, no count without a plan, `unrecognized` with no zero, the filter kept by the brand, and `faber spec new` named.
- **Passed** AC-12: The suite checks `start`, `plan_start` and `views_start` pass at 1366 × 768 (180 px at most) and at 360 × 640 (200 px at most) for the six views.
- **Passed** AC-13: In the lab, the Overview of `2026-12/14-latest-stable-versions` shows the purpose at L9, 21 criteria, each milestone's counts and reopenings, the 5 final checks apart, 3 records, 3 evaluations with their own verdicts and revisions (f0254f2, 4a1663d, 69872f5), and the latest four entries. The suite check `overview` covers the links, Back and the focus.
- **Passed** AC-14: The suite check `standing` passes on three evaluations: the amber first sentence, the two findings above the purpose, the pending evaluation in grey, and an approval that colors only its own row.
- **Passed** AC-15: The suite check `addresses` passes. In the lab, the notices for an unknown item, criterion, entry, evaluation, record and line, and the list notice for an unknown spec, all appear.
- **Passed** AC-16: The suite check `read_record` passes: the ten sections of the outline, the source byte for byte, the diagnostic line, and an absent `research.md`.
- **Passed** AC-17: The suite checks `dense` and `detail_screens` pass at 1440 × 900, 1117 × 1279 and 1366 × 768.
- **Passed** AC-18: In the lab, the Trace of `AC-08` reaches `M04.VAL03` and `M05.VAL03`. Only `M05.VAL03` shows a reopening (Completed, Reopened, Completed). The step of the reviews lists PASS with CHANGES_REQUESTED at f0254f2, then 4a1663d and 69872f5. The suite check `trace_chain` covers the keyboard order and the sources.
- **Passed** AC-19: The suite check `evidence_filters` passes: the counts add up, `Reopened` and a phase intersect, clearing both restores record order, and the detail and its items open.
- **Passed** AC-20: In the lab at 1440 × 900, evaluation 4 shows 5 open findings and 14 resolved, with rows of at most 44 px. `AC-13: FAIL` is listed and "Show the 22 that pass" holds the rest. Evaluation 3 lists 16 open findings. The suite check `review_groups` covers the same.
- **Passed** AC-21: The unit test of contrast passes (4.5 or more for every pair). The suite check `every_state_marks` passes in both themes.
- **Passed** AC-22: In the lab at 1440, the seven selections (a list row, a milestone, an item, an entry, a trace node, an evaluation, a filter segment) all have ground rgb(227, 239, 252) and ink rgb(20, 35, 58). The suite check `one_selection` failed under my mutation of the ink of a row (see REV-008 for a dead declaration).
- **Passed** AC-23: The suite check `locks` passes.
- **Passed** AC-24: The suite checks `phone_item` and `detail_screens` pass. In the lab at 360 × 640, the list and the six views of `2026-12/15-visualize-engineering-records` have a `scrollWidth` of 360.
- **Passed** AC-25: The suite checks `sources` and `theme` pass, and a reload keeps the theme.
- **Passed** AC-26: The suite check `language` passes for `pt-BR` and `en`. The typed labels make a missing Portuguese label fail `tsc`. One exception is outside the views of the criterion: the router's default "Not Found" (REV-005).
- **Passed** AC-27: The suite check `keyboard_path` passes at 1366 × 768 and at 360 × 640.
- **Passed** AC-28: In a clean worktree, `go build ./...` gives 0. Then `make build` gives 0, and the binary serves the interface. `git status --porcelain` is empty. `make clean` keeps `internal/ui/dist/.gitkeep`, and `go build ./...` gives 0 afterwards.
- **Passed** AC-29: `make web-check`, which `make ci-fast` runs, exited 2 and named the file for each of four mutations: a type error (`src/chain.ts:56:9`), a failing unit test, an unformatted file (`src/chain.ts`) and coverage under its minimum. It passes on the delivered tree.
- **Passed** AC-30: A range (`^19.3.1`) fails `TestEveryPinnedEntryOfThisRepositoryNamesItsSource`, and an unlisted dependency fails `TestEveryWrittenVersionIsListed`, both in the `test-coverage` step of `make ci-fast`. `make versions-check` printed one row for each direct dependency with its latest stable version from npm. Without a token, its advisory lookups hit the GitHub rate limit (exit 2), so I did not observe the advisory half.
- **Passed** AC-31: Built by `make build`, e1c6050 gives 12,394,656 bytes and 164d559 gives 11,911,328 bytes: +483,328, under 2,000,000.
- **Deferred** AC-32: The suite passes locally at 1440 and 360 px, and the mutation I sampled (`one_selection`) failed for the reason it names. The rest of the mutation record of the plan was not re-run. Deferred to the pull request phase. It is complete when `Interface in a browser` passes on the pull request and the ruleset of `main` requires it, a change of settings that needs the owner.
- **Passed** AC-33: The suite check `outage` passes. In the lab, the notice "The server does not answer. Run faber ui again, then read again." appeared on the Plan after the stop, with the view and the facts kept. This criterion covers only the loaded Plan. The same failure outside it is REV-001, REV-002 and REV-003.

#### Checks

**Isolation and commands.**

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

**Requirements.**

- FR-01 to FR-27 and NFR-01 to NFR-12 map to the 33 criteria below.
- One gap is outside what the criteria test: FR-28 holds for the views already loaded, and not for a view whose code was never fetched or for the list (REV-001, REV-002, REV-003).
- I found no scope creep. The diff also removes `workspace.RequirePrepared`, which was dead code.
- The four final checks of the plan (L630 to L633) are unchecked. They belong to the pull request, the ruleset, `faber-docs` after the merge, and release 0.4.3.

**Architecture and boundaries.**

- `depguard` gives `internal/ui` its own strict allow-list: `internal/spec`, `internal/markdown`, `internal/manifest`, `internal/safefs`, `internal/lang` and `pkg/faber`, plus the stdlib and goldmark. It has no access to `internal/workspace` or `internal/portal`, and `make lint` passes.
- `cmd/versions` and `internal/versions` stay outside the product.
- `go.mod` ignores `./web`, and `release.go` makes a release build fail without the bundle.
- The API contract in `web/src/api.gen.ts` is generated from the Go structs and guarded by `TestAPIContract`. The golden JSON files feed both the Go tests and the web tests.
- The guard runs before any handler: Host, then Sec-Fetch-Site, then the method. Every answer carries the policy.

**Correctness and edge cases.**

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

**Security and supply chain.**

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

**Test quality.**

The Go tests of `internal/ui` and `internal/cli/ui_test.go` assert observable contracts and negative cases, and none is test theater. `FuzzAPIRequest` plants a canary outside `specs/`.

The web unit tests read the shared goldens.

The browser suite asserts concrete facts, and checks the policy after every check and before each page is left. I sampled one mutation of the suite and four of the web gate, and each failed for the reason it names.

Gaps:

- `outage` restarts the server on the same port and never navigates after the stop (REV-001, REV-003).
- The traversal test accepts any status but 200 (REV-006).
- The non-loopback clause of AC-03 is checked only through the printed address (REV-009).

The unit tests build with `autoCodeSplitting` off (`mode !== "test"`), so they cannot observe REV-001.

**Documentation and operability.**

The following agree with the behavior I observed:

- the CLI reference of `faber ui`;
- ADR 0012, and ADR 0011 with only its status changed;
- the skill `faber-preview`, whose shipped copy is identical to the one in this repository and names view segments, never a query key;
- `specs/README.md`, the guides and the README.

`git grep 'preview render'` under `docs/`, the templates, `.agents/`, `AGENTS.md`, `CONTRIBUTING.md`, `README.md` and `CHANGELOG.md` finds ADR 0011 and ADR 0012 alone. ADR 0012 names the superseded command in its context.

Drift: three documents say that `make build-go` gives a binary without the interface (REV-004).

**Recommended next steps.**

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

### EVAL-002

**The nine findings are resolved, and four minor ones appear**

- **Verdict** APPROVED
- **Reviewed** 2026-12-16 on 13b00cb
- **Limit** Remote CI, the ruleset, the merge and release 0.4.3 were outside it.

<!-- faber:reviewed content sha256:3c5eebbbc99d7a89015ffe863e7426d35f9503d2977057b06529ffeb8e2a6524 -->

#### Findings

- **Resolved** [REV-001](#rev-001): 82347bb drops `autoCodeSplitting`. The default of `@tanstack/router-plugin` leaves it off, and the build emits one script. In the lab, four tabs never shown before drew their views after the server stopped, and the page did not reload. The extended `outage` check opens the Review after the stop and asserts `window.kept`, and it fails when code splitting is turned back on. The unit tests now build as the bundle does.
- **Resolved** [REV-002](#rev-002): `web/src/routes/index.tsx` draws `FailureNotice` when the query holds an error beside its rows. Both of these fail when the notice is removed: the new unit test in `app.test.tsx`, and the `outage` steps "The list says that the server does not answer" and "The list keeps its rows under the notice". In the lab the 10 rows stayed under the notice.
- **Resolved** [REV-003](#rev-003): `serveCommand` names `faber ui` on port 3100 and `faber ui --port <P>` on any other port. It does so in the notice of a view, of the list and of the root error page, in both languages. `api.test.ts` fails when the port is dropped, and so does `outage`, which serves on a free port. The shipped skill and its copy now say to serve a page again on its own port. `.faber.json` carries the new digest, and `TestOwnManagedFilesAreTheShippedOnes` passes.
- **Resolved** [REV-004](#rev-004): `AGENTS.md`, `CONTRIBUTING.md` and `docs/reference/cli.md` now say that `make build-go` and a plain `go build` embed whatever bundle `internal/ui/dist/app/` holds. They refuse `faber ui` only in a fresh clone or after `make clean`. The installation guide and the architecture page now say the same. I confirmed both halves: after `make build` the bundle is embedded, and after `make clean` the plain binary refuses.
- **Resolved** [REV-005](#rev-005): `defaultNotFoundComponent` leads an address that names nothing to the list, or to the Overview of the spec it names, with a translated notice. Two unit tests and two steps of `addresses` fail without it. No page shows the router's "Not Found" any more. REV-010 covers one case the fix misses.
- **Resolved** [REV-006](#rev-006): `exact` in `internal/ui/server.go` answers 404 JSON to any path under `/api/` that `path.Clean` would change, before the mux can redirect it. `TestAPIRefusesPathsOutsideSpecs` now asserts exactly 404 for plain dot segments, `./`, `//` and the encoded forms, and asserts that the spec itself answers 200. Without `exact` the test fails on four 307 answers.
- **Resolved** [REV-007](#rev-007): `licenses.txt` now ships with the bundle.
- **Resolved** [REV-008](#rev-008): The rule `[data-chosen]` now sets the ground alone, and `one_selection` compares the chosen theme with the seven other selections. The check fails when the blue ink comes back. The ink that remains is the neutral one; REV-013 compares it with FR-21.
- **Resolved** [REV-009](#rev-009): `TestUIServesUntilInterrupted` dials the port on every address of the machine that is neither loopback nor link-local. A server that listens on every interface and still prints `127.0.0.1` fails it. On a machine with loopback alone, the test logs that it dialed nothing, so the clause goes unchecked on such a machine only.

##### REV-010

**An address that names no view loses its notice when the Overview of the spec is locked**

- **Severity** MINOR

**Source.**

- `Nowhere` in `web/src/app.tsx:49-58` navigates to `/specs/$month/$day` with `state: { nowhere }`.
- The `beforeLoad` of the Overview calls `guard` (`web/src/frame.tsx:45-59`). When the Overview is locked, `guard` throws a `redirect` to Read that carries no state.

**Proof.** In the `pt-BR` scratch project:
- `/specs/2026-11/03-legacy-notes/bogus`, a spec with no recognized record, opened `/specs/2026-11/03-legacy-notes/read/requirements` with the notice of the locks alone. Nothing said that `/bogus` names no view.
- `/specs/2026-12/14-rotate-keys/bogus`, a spec with requirements alone, showed both notices.

**Impact.**

- `docs/reference/cli.md:242`, a sentence added by a536c04, says that such an address opens the nearest view "with one notice that names what was not found".
- The reader of a spec in the oldest format, where a stale address is most likely, is not told.
- Carrying the state as it stands would not be enough, because the notice says "Here is the overview of this spec" and the page shown would be Read.

- **Fix** Carry `nowhere` through the redirect of `guard` and word the notice by the view it lands on, or send `Nowhere` to the entry view of the spec. Add a unit test on a spec whose Overview is locked.

##### REV-011

**The page of a spec whose first reading failed never reads again**

- **Severity** MINOR

**Source.** `ReadingFailed` (`web/src/parts.tsx:242-251`) is the `errorComponent` of `/specs/$month/$day` (`route.tsx:23`). It draws the bar without the control to read again. No query observes the spec, so the focus reads nothing either.

**Proof.** In the lab, with the server stopped, choosing a row of the list whose spec was never read gave this page with "The server does not answer. Run faber ui --port \<P> again, then read again." With `faber ui --port <P>` running again, the window got `focus` and `visibilitychange`, and the notice stayed with no view under it. Back, then Forward, drew the Overview.

**Impact.**

- Before the fixes, this page appeared only when the inspection failed on a first reading. The fix of REV-001 makes it the usual landing for a row chosen during an outage, and the `outage` check now ends on it.
- The notice asks the reader to read again, and FR-07 reads again when the window gets the attention back. Yet nothing on this page reads. Only a reload or a navigation does.
- FR-28 says that the notice goes when a reading succeeds. No facts are lost, because there were none.

- **Fix** Give that page the control to read again and let it react to the focus, for example with `router.invalidate()`. Extend `outage` to restart the server on that page and to assert that the notice goes and the Overview draws.

##### REV-012

**The comment of `read` heads `serveCommand`**

- **Severity** MINOR
- **Where** `web/src/api.ts:17-25`

82347bb inserted `serveCommand` and its comment between `read` and the comment that describes it.

**Impact.** `read` has lost its comment. `serveCommand` sits under two, and the first describes another function.

- **Fix** Move the two lines that describe `read` back above it.

##### REV-013

**The mark of a selection has no blue ink, although FR-21 and the palette of the plan name one**

- **Severity** MINOR

**Source.**

- FR-21 asks for "a tinted ground with blue ink".
- The palette of the plan (`plan.md:80`) gives Blue, for "selection and links", as `#0a5cad` on `#e3effc` in light and `#8cc4ff` on `#1b3a5c` in dark.
- 8e1c88b removes `color: var(--color-blue-ink)` from `[data-chosen]` (`web/src/styles.css:77-83`), and the comment of the rule now says that a selection keeps the ink of its text.

**Proof.**

- At e1c6050 the seven selections already had the neutral ink, rgb(20, 35, 58). The theme option was the one element with the blue ink.
- `one_selection` checks that the selections are alike. It passes with the neutral ink on all eight and would also pass with the blue ink on all eight.

**Impact.**

- AC-22 holds, and the neutral ink has more contrast. The drawn mark differs from FR-21 and from the palette in its ink alone.
- The first evaluation offered two remedies for REV-008. The one chosen settles the code against the wording of the requirement, and no record says that this departure is accepted.

**Remedy.** Choose one of the two:
- give every chosen element the blue ink, by dropping their ink utilities and putting the color back in the one rule;
- have the owner accept a mark of ground alone, and say so in the next record that describes the selection.

#### Criteria

- **Passed** AC-01: `TestUIServesUntilInterrupted` passed in `make ci-full` and alone. It asserts the printed address, 200 for `/`, both IDs with the newer first, exit 0 on interruption, a refused port afterwards and `/specs/<id>` for a slug.
- **Passed** AC-02: In the lab, `faber ui no-such-spec` exits 1 with the message of `faber status no-such-spec`. `--port 70000` and `--json` exit 64. A held port gives exit 1 and names its address. `TestUIRefusesBeforeListening` passes.
- **Passed** AC-03: Plain and encoded `..` now answer 404 JSON (REV-006), and no answer carried a file outside `specs/`. `Host: example.com` gets 403 and `POST` gets 405. `TestServerAnswersLoopbackHostsAlone`, `TestServerRefusesEveryOtherMethod` and `TestServerGrantsNoOtherOrigin` pass in `make ci-full`. A server bound to every interface now fails `TestUIServesUntilInterrupted` (REV-009).
- **Passed** AC-04: `TestServingWritesNothing` passes. `git status --porcelain` of the worktree stayed empty after the suite, the lab and every mutation.
- **Passed** AC-05: After `make clean`, a plain `go build ./cmd/faber` gives a binary whose `faber ui` exits 1 and names how to get the interface. Its `faber status` and `faber check` exit 0. `TestUIRefusesWithoutInterface` passes.
- **Passed** AC-06: No commit of the range touches the command tree. `git grep 'preview render'` over `docs/`, the templates, `.agents/`, `AGENTS.md`, `CONTRIBUTING.md`, `README.md`, `CHANGELOG.md` and `specs/README.md` still finds ADR 0011 and ADR 0012 alone, as in the first evaluation.
- **Passed** AC-07: `TestAPIAgreesWithStatus` passes. The range changes no answer of the API, only the refusal of paths that are not clean.
- **Passed** AC-08: The suite check `read_again` passes in `make test-ui` (exit 0).
- **Passed** AC-09: `hostile` passes, and so does `TestRecordsStayInert` in `make ci-full`.
- **Passed** AC-10: `served` and the assertion of the policy after every check pass. `/licenses.txt` carries the policy. The page in the lab loaded `theme.js` and one script, both from its own origin.
- **Passed** AC-11: `list`, `filter` and `empty_project` pass.
- **Passed** AC-12: `start`, `plan_start` and `views_start` pass.
- **Passed** AC-13: `overview` passes.
- **Passed** AC-14: `standing` passes.
- **Passed** AC-15: `addresses` passes, with its two new steps for an address that names no page and one that names no view. Both steps fail without the not-found component.
- **Passed** AC-16: `read_record` passes.
- **Passed** AC-17: `dense` and `detail_screens` pass.
- **Passed** AC-18: `trace_chain` passes.
- **Passed** AC-19: `evidence_filters` passes.
- **Passed** AC-20: `review_groups` passes.
- **Passed** AC-21: The unit test of contrast passes in `make ci-full`, and `every_state_marks` passes in both themes.
- **Passed** AC-22: `one_selection` passes on eight selections and fails when the theme takes another ink. REV-013 compares the ink with FR-21.
- **Passed** AC-23: `locks` passes.
- **Passed** AC-24: `phone_item` and `detail_screens` pass.
- **Passed** AC-25: `sources` and `theme` pass.
- **Passed** AC-26: `language` passes, and `labels.test` keeps every key translated. In the lab the two new notices read in Portuguese in a `pt-BR` project.
- **Passed** AC-27: `keyboard_path` passes.
- **Passed** AC-28: `make build` in the clean worktree gave 0 and an empty `git status --porcelain`. `make clean` keeps `internal/ui/dist/.gitkeep`, and `go build ./...` gives 0 afterwards.
- **Passed** AC-29: `make web-check` passes inside `make ci-full`. The range changes the gate only by the address of the test page. The three unit tests I broke failed under `vp test run`, the command that `web-check` runs. The four mutations of the gate in the first evaluation still stand.
- **Passed** AC-30: No dependency moved. `TestEveryWrittenVersionIsListed` and `TestEveryPinnedEntryOfThisRepositoryNamesItsSource` passed in the `test-coverage` step of `make ci-full`. I did not re-run `make versions-check`.
- **Passed** AC-31: Built by `make build`, `13b00cb` gives 12,402,848 bytes and `164d559` gives 11,911,328 bytes: +491,520, under 2,000,000.
- **Deferred** AC-32: The suite passes locally at 1440 and 360 px, and each of the eight mutations above failed the check it names. Deferred to the pull request phase. It is complete when `Interface in a browser` passes on the pull request and the ruleset of `main` requires it, a change of settings that needs the owner.
- **Passed** AC-33: `outage` passes, and now stops the server a second time. After that stop, a view never opened draws from the facts read, the list keeps its rows under the notice, and a spec never read says why in place, all without a reload. The notice names `faber ui --port <P>`. REV-011 covers that last page once the server is back.

#### Checks

**Independent verification.**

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
  - Each of those four tabs drew its view from the facts already read, under one notice: "The server does not answer. Run faber ui --port \<P> again, then read again."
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

This verdict covers the local tip.  No version moved, so I did not re-run `make versions-check` or `npm audit`. Chromium was the only browser.

**REV-007.**

- `build.license` writes the name, version, license and text of the 11 packages the bundle holds: the four direct dependencies and seven transitive ones.
- `iconNotices` appends the ISC notice of Lucide and the MIT notice of Feather from the head of `icons.tsx`. The build fails when either part is missing.
- The release job packs the whole directory, so the binary of every archive carries the file, and `faber ui` serves it at `/licenses.txt`.
- `served` asserts each direct dependency, the content type and both icon notices.

The notices of the Go modules in the binary still do not ship. That gap predates this spec, and the first evaluation already set it apart from this one.

**Recommended next steps.**

1. Fix REV-010 to REV-013 on this branch, or have the owner accept them, before the pull request is merged. None of them blocks this approval.
2. Open the pull request. AC-32 is complete when `Interface in a browser` passes on it and the ruleset of `main` requires that check, a change of settings that needs the owner.
3. Run `faber-docs` after the merge. Write the notes of release 0.4.3 with the owner's word.

This approval is for integration after the pull request checks. It authorizes no merge and no publication.

### EVAL-003

**The four are resolved, and reading again after a failure drops the focus**

- **Verdict** APPROVED
- **Reviewed** 2026-12-16 on dc145db
- **Limit** Remote CI, the ruleset, the merge and release 0.4.3 were outside it.

<!-- faber:reviewed content sha256:62df7b27558f36fa384f65122e25e42d3a6c087ebf47e2eeca18a9338239143e -->

#### Findings

- **Resolved** [REV-010](#rev-010): d0f6a8d gives `guard` the address that named no view and carries it as the state of both of its redirects. The route of the Overview passes `location.state.nowhere`.
- **Resolved** [REV-011](#rev-011): 61b962c adds `ReadAgain`, the control drawn on the page whose first reading failed (for a spec and for the list) and on `Unread`.
- **Resolved** [REV-012](#rev-012): c2f5d81 puts the two lines that describe `read` back above it. `serveCommand` keeps its own comment, alone.
- **Resolved** [REV-013](#rev-013): dc145db gives `[data-chosen]` the blue ground and the blue ink. The rule now stands outside the layers, so it decides over the ink and the hover utilities of each element.

##### REV-014

**Two commits of the range leave `scripts/test-ui.sh` without its executable bit**

- **Severity** MINOR

**Source.**

- 34a02a6 changes the mode of `scripts/test-ui.sh` from 100755 to 100644. 61b962c keeps it, and dc145db restores 100755.
- `Makefile:114` runs `./scripts/test-ui.sh`, and `.github/workflows/ci.yml:114` runs `make test-ui`.

**Proof.**

- Extracted from `git archive 34a02a6`, `./scripts/test-ui.sh` exits 126 with "Permission denied".
- `git diff a265db5..dc145db` shows no change of mode, so the tip is right.

**Impact.**

- `make test-ui` cannot run at 34a02a6 or at 61b962c. Those are the two commits whose browser steps carry the fixes of REV-010 and REV-011.
- A `git bisect run make test-ui` would mark them bad for a reason unrelated to the interface.
- No check of the tip can see it. The commits are still local.

- **Fix** Before the push, fold the restored mode of dc145db into 34a02a6. That rewrites local history, so it needs the owner's word. The alternative is to accept it, for example when the branch is squashed on merge.

##### REV-015

**Read again on a page whose first reading failed drops the focus**

- **Severity** MINOR

**Source.**

- `ReadAgain` (`web/src/parts.tsx:245`) calls `router.invalidate()`.
- The router turns the match in error back to pending, so `ReadingFailed` (`:272`) and its button are drawn anew. The focus that was on the button goes to the body.
- Nothing gives it back: `keepFocus` (`web/src/focus.ts`) acts only when the address changes.

**Proof.** In the lab at 1440 × 900, on the failed page of a spec never read, with the server stopped:
- `#read-again` had the focus and its ring. After Enter, `document.activeElement` was the body at once and still 1 s later, and the next Tab landed on the brand.
- With the server running again, Enter on the same control drew the Overview, and the focus was again on the body.
- On a Plan already read, during the same outage, Enter on `#read-again` kept the focus on the control with its ring.

**Impact.**

- NFR-07 asks that the focus be visible after every choice.
- A keyboard reader who presses the one control of that page loses their place each time the reading fails again. The control also behaves unlike the same control on a view.
- `keyboard_path` does not visit that page, and no check presses the control by keyboard.

- **Fix** After the reading settles, give the focus back to `#read-again` when the button held it and the focus has fallen to the body. The failed page and the bar of a view both carry that ID. Assert it in a unit test of `ReadingFailed`.

##### REV-016

**The list under its notice offers no control to read again**

- **Severity** SUGGESTION

**Source.** `Specs` (`web/src/routes/index.tsx:57`) draws `Bar` without `ReadAgain`. 61b962c gives the control only to the list whose first reading failed.

**Proof.** In the lab, with the rows read and the server stopped, the list showed "The server does not answer. Run faber ui --port \<P> again, then read again." above its 6 rows, with no `#read-again`. The same list with no rows had one.

**Impact.** The notice asks the reader to read again, and that list reads again only when the window gets the attention back. FR-07 names the control for a spec, so no requirement fails.

- **Fix** Draw `ReadAgain` in the bar of the list too, or accept the difference.

#### Criteria

- **Passed** AC-01: The range changes no Go file. `TestUIServesUntilInterrupted` passed in `make ci-full` at `dc145db`.
- **Passed** AC-02: `TestUIRefusesBeforeListening` and the tests of the refusals of `faber ui` passed in `make ci-full`. No code of the command changed.
- **Passed** AC-03: `TestAPIRefusesPathsOutsideSpecs`, `TestServerAnswersLoopbackHostsAlone`, `TestServerRefusesEveryOtherMethod`, `TestServerGrantsNoOtherOrigin` and the non-loopback dial of `TestUIServesUntilInterrupted` passed in `make ci-full`. The server is unchanged since the first re-evaluation probed it.
- **Passed** AC-04: `TestServingWritesNothing` passes. `git status --porcelain` of the worktree stayed empty after the suite, the mutations and every build.
- **Passed** AC-05: `TestUIRefusesWithoutInterface` passed in `make ci-full`. The range changes neither the embedding nor the `Makefile`.
- **Passed** AC-06: No commit of the range touches the command tree or a document.
- **Passed** AC-07: `TestAPIAgreesWithStatus` passes. The range changes no answer of the API.
- **Passed** AC-08: `read_again` passes in `make test-ui` (exit 0).
- **Passed** AC-09: `hostile` passes, and so does `TestRecordsStayInert` in `make ci-full`.
- **Passed** AC-10: `served` and the assertion of the policy after every check pass. The probe of `one_selection` sets its colors through the CSS object model, which the policy allows.
- **Passed** AC-11: `list`, `filter` and `empty_project` pass.
- **Passed** AC-12: `start`, `plan_start` and `views_start` pass.
- **Passed** AC-13: `overview` passes.
- **Passed** AC-14: `standing` passes.
- **Passed** AC-15: `addresses` passes with the new wording of the notice. A unit test now covers an address that names no view on a spec whose Overview is locked, and in the lab all three kinds of spec kept the notice.
- **Passed** AC-16: `read_record` passes.
- **Passed** AC-17: `dense` and `detail_screens` pass.
- **Passed** AC-18: `trace_chain` passes.
- **Passed** AC-19: `evidence_filters` passes.
- **Passed** AC-20: `review_groups` passes.
- **Passed** AC-21: The unit test of contrast passes in `make ci-full`, and `every_state_marks` passes in both themes. In the lab, each state inside a chosen element kept its tone in both themes. The blue ink on the blue ground measures 5.73 in light and 6.34 in dark.
- **Passed** AC-22: `one_selection` passes on eight selections and now asserts that they have the blue ground and ink of FR-21. Both mutations of the rule fail it. The check still asserts the underline of the current tab. In the lab every chosen element had the blue in both themes, and hovering a chosen row no longer takes the mark away.
- **Passed** AC-23: `locks` passes.
- **Passed** AC-24: `phone_item` and `detail_screens` pass. The failed page has a `scrollWidth` of 360 at 360 × 640.
- **Passed** AC-25: `sources` and `theme` pass.
- **Passed** AC-26: `language` passes, and `labels.test` keeps every key translated. Both wordings of the new notice were changed together.
- **Passed** AC-27: `keyboard_path` passes at 1366 × 768 and 360 × 640. REV-015 concerns a page outside its path.
- **Passed** AC-28: In the fresh worktree, `make ci-full` compiled and tested every package before any bundle existed, then `make build` gave 0, and `git status --porcelain` stayed empty. The range does not touch the build.
- **Passed** AC-29: `make web-check` passes inside `make ci-full`. Each of the five mutations I ran under `vp test run`, the command that `web-check` runs, failed a unit test.
- **Passed** AC-30: No dependency moved. `TestEveryWrittenVersionIsListed` and `TestEveryPinnedEntryOfThisRepositoryNamesItsSource` passed in `make ci-full`.
- **Passed** AC-31: Built by `make build`, `dc145db` gives 12,402,848 bytes and `164d559` gives 11,911,328 bytes: +491,520, under 2,000,000.
- **Deferred** AC-32: The suite passes locally at 1440 and 360 px, and each of the three browser mutations above failed the check it names. Deferred to the pull request phase. It is complete when `Interface in a browser` passes on the pull request and the ruleset of `main` requires it, a change of settings that needs the owner.
- **Passed** AC-33: `outage` passes. It now also restarts the server on the page of a spec never read and asserts that a `focus` draws the Overview without a reload. Taking the focus away from `ReadAgain` fails it.

#### Checks

**Independent verification.**

A reviewer who wrote none of these changes evaluated `dc145db`. The four findings of the first re-evaluation are resolved, and each fix has a check that fails when the fix is taken away. No criterion fails. AC-32 stays deferred to the pull request.

Two new MINOR findings and one SUGGESTION are open:

- two commits of the range leave `scripts/test-ui.sh` without its executable bit, so `make test-ui` cannot run at either of them (REV-014);
- pressing Read again on a page whose first reading failed drops the focus to the body (REV-015);
- the list under its notice offers no control to read again, while the list whose first reading failed now has one (REV-016).

None of them blocks approval for integration.

**Scope.**

- The range is `git diff a265db5..dc145db`: five commits after the one that records the first re-evaluation, 10 files, +128 and −29 lines. Only `scripts/test-ui.sh` and `web/src/` change.
- I read every diff and checked each against the text of its finding and against FR-07, FR-13, FR-21, FR-28, NFR-07, AC-15, AC-22 and AC-33.
- No Go file, manifest, lockfile, document or skill changed. `git diff --check a265db5..dc145db` exited 0.
- The branch moved to `11eb5ed` while this evaluation ran. That commit is outside this revision. It adds two sentences to `docs/reference/cli.md` about Read again and a failed reading. I read it, and it agrees with the behavior I observed.
- The four final checks of the plan (L630 to L633) are still open.

**Isolation.** The checkout was clean before the checks. Every command ran in a detached sibling worktree at `../.worktrees/faber/reeval2-dc145db`. Each mutation was restored from a saved copy, and `git status --porcelain` in the worktree was empty after each one and at the end. I stopped the lab server by its PID, closed the browser session and removed the worktree. The only file this evaluation changed in the checkout is this record.

| Command (worktree unless stated) | Exit | Observed |
|---|---|---|
| `mise exec -- make ci-full` | 0 | Go coverage 92.6% (minimum 75). `vp check`: 62 files formatted, 58 linted, no warning or type error. Web tests: 16 files, 184 tests. Web coverage 96.68 / 90.2 / 95.56 / 96.53. `docs-check`, `self-check`, `test-upgrade` and `govulncheck` ("No vulnerabilities found") passed. Its `make build` gave one script (`assets/index-*.js`, 448,524 bytes), one sheet and `licenses.txt` (15,705 bytes). `bin/faber` is 12,402,848 bytes. |
| `mise exec -- make test-ui` | 0 | "The interface passed 29 checks in a browser." |
| `./scripts/test-ui.sh` as `git archive 34a02a6` writes it, outside the worktree | 126 | "Permission denied" (REV-014) |

Mutations, each restored byte for byte:

| Mutation | Check | Exit | Observed |
|---|---|---|---|
| `[data-chosen]` without its `color` | `CHECK=one_selection make test-ui` | 2 | "A selection has the ground and ink rgb(227, 239, 252) ; rgb(20, 35, 58), not rgb(227, 239, 252) ; rgb(10, 92, 173), the blue of the palette." |
| `[data-chosen]`, with its color, back inside `@layer components` | `CHECK=one_selection make test-ui` | 2 | The same message: the `text-ink` utilities decide the ink again. |
| `ReadAgain` ignores the focus | `vp test run src/spec.test.tsx src/app.test.tsx`, then `CHECK=outage make test-ui` | 1, 2 | "reads a spec whose first reading failed again when the window gets the attention back" fails, then "Waited in vain: A spec never read draws once the server answers again". |
| `ReadingFailed` without the control | `vp test run src/spec.test.tsx src/app.test.tsx` | 1 | Two tests fail: the list read again by its control, and the spec read again on focus, which looks for the control. |
| `Unread` without the control | `vp test run src/app.test.tsx` | 1 | "says that the server does not answer when it never did, names faber ui, and reads again by its control" fails. |
| the Overview route passes no `nowhere` to `guard` | `vp test run src/spec.test.tsx` | 1 | "keep the notice of an address that names no view when the Overview is locked" fails. |
| `guard` drops the state of its redirect to Read | `vp test run src/spec.test.tsx` | 1 | The same test fails. |

Lab work, with the binary of the worktree serving a scratch project that holds six synthetic specs of the suite (busy orders, rotate keys, legacy notes, evening waitlist, every state, hostile markup). I used `agent-browser` at 1440 × 900 and 360 × 640.

- **An address that names no view.**
  - `/specs/2026-11/03-legacy-notes/bogus`, a spec with no recognized record, opened `…/read/requirements` with "No view at /specs/2026-11/03-legacy-notes/bogus in this spec." beside the notice of the locks.
  - `/specs/2026-12/14-rotate-keys/bogus`, a spec with requirements alone, opened the Overview with both notices.
  - `/specs/2026-12/15-check-busy-orders/bogus` opened the Overview with its one notice, and the Overview tab was the only current one.
- **The selection, in the light and the dark theme.** I checked every chosen element on the screen:
  - the list row after coming back from a spec, a milestone, an item, a filter of the Plan, an evidence entry and both of its filters, a node and the filter of the Trace, an evaluation and a finding;
  - in Read, the record, the outline heading and the chosen block: a paragraph, a header cell of a table and a line of the source;
  - the option of the theme, and the milestone in the menu of a phone at 360 px.

Each had the blue ground and the blue ink of the palette. Text inside them that carries its own ink keeps it: grey, green, amber and red. The contrast test covers each of those pairs. Hovering the chosen row kept the blue, and another row took the sunk ground. Before this range, `.record th` stood in the same layer as `[data-chosen]` and was more specific, so a chosen header cell kept the sunk ground. It now takes the blue one.
- **Outage.**
  - I stopped the server by its PID, and `curl` got exit 7.
  - From the list, a row of a spec never read gave the page whose first reading failed. That page showed the notice naming `faber ui --port <P>` and the control. `window.kept`, set before the stop, survived.
  - Read again with the server still stopped kept the notice and did not reload the page, but the focus went to the body (REV-015).
  - With `faber ui --port <P>` running again, Read again drew the Overview, the notice went, and the page did not reload.
  - A spec opened by its address, a stop, then the brand gave the list whose first reading failed: no rows, the notice and the control. After a restart, a `focus` event drew the 6 rows with no notice and no reload.
  - At 360 × 640 the failed page has a `scrollWidth` of 360, the control is inside the screen, and Tab reaches it after the brand with its ring.
  - On a Plan already read, during the same outage, Read again keeps the focus on itself.

This verdict covers `dc145db`, verified locally.  No version moved, so I did not re-run `make versions-check` or `npm audit`. Chromium was the only browser.

**REV-010.**

- The notice no longer names the view it lands on. It reads "No view at {path} in this spec." in English and "Não há visão em {path} nesta spec." in Portuguese, so it holds on Read too.
- A new unit test on the legacy golden asserts the path `…/read/requirements`, that notice and the notice of the locks. It fails when either the route or `guard` drops the state.
- 34a02a6 brings the step of `addresses` to the new wording, and `addresses` passes.
- The lab confirmed all three cases.

**REV-011.**

- It subscribes to the focus manager and calls `router.invalidate()` when the window gets the attention back. That call turns a match in error back to pending and runs its reading again.
- Unit tests cover the spec on focus, the list by its control and the root by its control.
- `outage` now restarts the server on the failed page, sends `focus`, and asserts that the Overview draws, the notice goes and the page never reloads.
- The three mutations above fail, and the lab confirmed it. REV-015 covers the focus after the control is pressed.

**REV-013.**

- `one_selection` compares the first selection with the blue of the palette, resolved in the page, after checking that all eight are alike.
- It fails both without the color and with the rule back in its layer.
- The remedy differs from the one proposed (dropping the utilities) and has the same effect: one rule decides. The lab confirmed it in both themes on every chosen element, and the contrast holds.

**Recommended next steps.**

1. Fix REV-015 on this branch, or have the owner accept it. Decide REV-014 before the push. REV-016 is optional. None of them blocks this approval.
2. Open the pull request. AC-32 is complete when `Interface in a browser` passes on it and the ruleset of `main` requires that check, a change of settings that needs the owner.
3. Run `faber-docs` after the merge. Write the notes of release 0.4.3 with the owner's word.

This approval is for integration after the pull request checks. It authorizes no merge and no publication.

### EVAL-004

**The focus stays, but reading again leaves a view that the new facts lock**

- **Verdict** APPROVED
- **Reviewed** 2026-12-16 on 96a5fc4
- **Limit** Remote CI, the ruleset, the merge and release 0.4.3 were outside it.

<!-- faber:reviewed content sha256:02d0371c158dce8d9a6060ffa031a7d74cf670d8ce4a68af7475bec72eb9b9cc -->

#### Findings

- **Open** [REV-014](#rev-014): `git ls-tree` still gives `scripts/test-ui.sh` the mode 100644 at 34a02a6 and 61b962c, so `make test-ui` cannot run at either commit. The tip has 100755. The commits are still local. Fixing them rewrites local history, which waits for the owner's decision. Squashing the branch on merge would also settle it. It does not block approval.
- **Resolved** [REV-015](#rev-015): `ReadAgain` (`web/src/parts.tsx:248`) awaits the queries and the routes. In the next frame it gives the focus to `#read-again` when the focus fell to the body.
- **Resolved** [REV-016](#rev-016): The bar of the list draws the same `ReadAgain` (`web/src/routes/index.tsx:58`).

##### REV-017

**Read again now leaves a view that its reading locks, and a reading on the focus of the window does not**

- **Severity** MINOR

**Source.**

- 96a5fc4 puts `ReadAgain` in the bar of a spec (`web/src/frame.tsx:114`). Its press runs `router.invalidate()` after the queries (`web/src/parts.tsx:263-271`).
- That runs the `beforeLoad` of the view again. When the new facts lock the view, `guard` (`web/src/frame.tsx:41-57`) throws a redirect to the entry of the spec, with `replace: true`.
- A reading on the focus of the window refetches the queries alone, as the control of the bar did at dc145db (`client.invalidateQueries()`). It runs no `guard`.

**Proof.** In the lab at 1366 × 768, on `/specs/2026-12/15-check-busy-orders/plan?m=M02&item=M02.TASK04`:
1. I took the format marker out of `plan.md` and pressed Read again by keyboard. The page went to `/specs/2026-12/15-check-busy-orders`, the Overview, with the notice of the locks and the focus on its title. The milestone and the item left the address. The redirect replaces the history entry, so Back cannot return to them.
2. With the marker back, I opened the same address again and took the marker out again. Then I gave the window the focus after a second. The address kept `/plan?m=M02&item=M02.TASK04`. The notice of the locks named Plan, Trace and Evidence, and the Plan showed no checklist.
3. With the marker back and another focus, the Plan drew with M02 and M02.TASK04 chosen.

**Impact.**

- FR-07 says that reading again keeps the view, the selection and the filters. `docs/reference/cli.md` and `docs/workflow/lifecycle.md` describe the control and the focus as the same reading.
- The two readings now differ when a reading locks the view in place. That happens after a hand edit that drops a marker, or after a `git checkout` to a branch where the record is absent, a case section 9 of the requirements names.
- After the control, a reader who restores the file finds the Overview, not the choice they had. After the focus, they find their choice.
- FR-22 sends an address that names a locked view to the entry, so the control can be read as right and the focus as wrong. No record decides this case, and no test covers either reading.
- AC-08 still holds. A mark that `faber plan record` writes keeps every record recognized.

**Remedy.** Choose one behavior for both readings, and cover it with a test. Either:
- keep the view in both: the bar of a spec already read reads its queries alone, as at dc145db, and only a page whose first reading failed runs its routes again;
- or lead to the entry in both, and say in FR-07 and in the two documents that a reading that locks the view leads to the entry.

#### Criteria

- **Passed** AC-01: The range changes no Go file. `TestUIServesUntilInterrupted` passed in `make ci-full` at `96a5fc4`.
- **Passed** AC-02: `TestUIRefusesBeforeListening` and the tests of the refusals of `faber ui` passed in `make ci-full`. No code of the command changed.
- **Passed** AC-03: `TestAPIRefusesPathsOutsideSpecs`, `TestServerAnswersLoopbackHostsAlone`, `TestServerRefusesEveryOtherMethod`, `TestServerGrantsNoOtherOrigin` and the non-loopback dial of `TestUIServesUntilInterrupted` passed in `make ci-full`. The server is unchanged since the first re-evaluation probed it.
- **Passed** AC-04: `TestServingWritesNothing` passes. `git status --porcelain` of the worktree stayed empty after the suite, the mutations, the builds and the lab, whose projects lay outside it.
- **Passed** AC-05: `TestUIRefusesWithoutInterface` passed in `make ci-full`. The range changes neither the embedding nor the `Makefile`.
- **Passed** AC-06: No commit of the range touches the command tree. The one document it changes, `docs/reference/cli.md`, does not name `faber preview render`.
- **Passed** AC-07: `TestAPIAgreesWithStatus` passes. The range changes no answer of the API.
- **Passed** AC-08: `read_again` passes in `make test-ui` (exit 0) through the new control, and fails when the control skips the queries. In the lab, Enter on the control kept the view, the milestone, the item, the address, the history and the focus with its ring. It read each answer once. REV-017 covers a reading that locks the view, which this criterion does not name.
- **Passed** AC-09: `hostile` passes, and so does `TestRecordsStayInert` in `make ci-full`.
- **Passed** AC-10: `served` and the assertion of the policy after every check pass, `outage` included. The lab pages asked their own origin alone.
- **Passed** AC-11: `list`, `filter` and `empty_project` pass with the control in the bar of the list.
- **Passed** AC-12: `start`, `plan_start` and `views_start` pass.
- **Passed** AC-13: `overview` passes.
- **Passed** AC-14: `standing` passes.
- **Passed** AC-15: `addresses` passes.
- **Passed** AC-16: `read_record` passes.
- **Passed** AC-17: `dense` and `detail_screens` pass.
- **Passed** AC-18: `trace_chain` passes.
- **Passed** AC-19: `evidence_filters` passes.
- **Passed** AC-20: `review_groups` passes.
- **Passed** AC-21: The unit test of contrast passes in `make ci-full`, and `every_state_marks` passes in both themes.
- **Passed** AC-22: `one_selection` passes. The range does not touch the selection.
- **Passed** AC-23: `locks` passes.
- **Passed** AC-24: `phone_item` and `detail_screens` pass. In the lab at 360 × 640, the list and the failed page have a `scrollWidth` of 360, and their control measures 44 × 44 inside the screen.
- **Passed** AC-25: `sources` and `theme` pass.
- **Passed** AC-26: `language` passes, and `labels.test` keeps every key translated. In the lab the new control of the list and the control of the failed page read "Ler de novo" in the `pt-BR` project.
- **Passed** AC-27: `keyboard_path` passes at 1366 × 768 and 360 × 640. In the lab, Tab on the list goes from the brand to Read again, then to Theme, with a visible ring.
- **Passed** AC-28: In the fresh worktree, `make ci-full` compiled and tested every package before any bundle existed. Then `make build` gave 0, and `git status --porcelain` stayed empty. The range does not touch the build.
- **Passed** AC-29: `make web-check` passes inside `make ci-full`. Each of the three mutations I ran under `vp test run`, the command that `web-check` runs, failed a unit test.
- **Passed** AC-30: No dependency moved. `TestEveryWrittenVersionIsListed` and `TestEveryPinnedEntryOfThisRepositoryNamesItsSource` passed in `make ci-full`.
- **Passed** AC-31: Built by `make build`, `96a5fc4` gives 12,402,848 bytes. `164d559` gave 11,911,328 bytes in the first re-evaluation, so the binary is +491,520 bytes, under 2,000,000.
- **Deferred** AC-32: The suite passes locally at 1440 and 360 px, and each of the three browser mutations above failed the check it names. Deferred to the pull request phase. It is complete when `Interface in a browser` passes on the pull request and the ruleset of `main` requires it, a change of settings that needs the owner.
- **Passed** AC-33: `outage` passes. It now presses the control by keyboard on the failed page of a third spec, with the server stopped and then running, and asserts the notice, the focus and that the page never reloads. Taking the refocus or the control of the list away fails it. The lab confirmed it in both languages.

#### Checks

**Independent verification.**

A reviewer who wrote none of these changes evaluated `96a5fc4`. REV-015 and REV-016 are resolved, and each fix has a check that fails when the fix is taken away. REV-014 stays open: fixing it rewrites local history, which waits for the owner's decision. No criterion fails. AC-32 stays deferred to the pull request.

One new MINOR finding is open. The bar of a spec now runs the routes again when Read again is pressed. So a reading that locks the view in place leads to the entry of the spec, while the same reading on the focus of the window keeps the view (REV-017). It does not block approval for integration.

**Scope.**

- The range is `git diff dc145db..96a5fc4`: three commits, 9 files, +244 and −44 lines.
  - 11eb5ed adds two sentences to `docs/reference/cli.md`.
  - 68327e3 commits the second re-evaluation of this record and nothing else.
  - 96a5fc4 changes `scripts/test-ui.sh` and six files of `web/src/`.
- I read every diff and checked each against the text of REV-014 to REV-016, and against FR-07, FR-13, FR-22, FR-25, FR-28, NFR-07, AC-08, AC-24, AC-26, AC-27 and AC-33.
- No Go file, manifest, lockfile or skill changed. `git diff --check dc145db..96a5fc4` exited 0.
- The four final checks of the plan (L630 to L633) are still open.

**Isolation.** The checkout was clean at `96a5fc4` before the checks. Every command ran in a detached sibling worktree at `../.worktrees/faber/reeval3-96a5fc4`. Each mutation was restored from a saved copy, and `git status --porcelain` in the worktree was empty after each one and at the end. The `make build` after the mutations gave the same script, `index-CGlLDKgF.js`, as the first build. I stopped the lab servers by their PIDs, closed the browser session and removed the worktree. The only file this evaluation changed in the checkout is this record.

| Command (worktree unless stated) | Exit | Observed |
|---|---|---|
| `mise exec -- make ci-full` | 0 | Go coverage 92.6% (minimum 75). `vp check`: 62 files formatted, 58 linted, no warning or type error. Web tests: 16 files, 185 tests. Web coverage 96.69 / 90.25 / 95.58 / 96.55. `docs-check`, `self-check`, `test-upgrade` and `govulncheck` ("No vulnerabilities found") passed. Its `make build` gave one script (448,561 bytes) and one sheet. `bin/faber` is 12,402,848 bytes. |
| `mise exec -- make test-ui` | 0 | "The interface passed 29 checks in a browser." |
| `git ls-tree <commit> scripts/test-ui.sh`, in the checkout | 0 | 100644 at 34a02a6 and 61b962c. 100755 at dc145db, 11eb5ed, 68327e3 and 96a5fc4 (REV-014). |

Mutations, each restored byte for byte:

| Mutation | Check | Exit | Observed |
|---|---|---|---|
| `ReadAgain` without its `requestAnimationFrame` that gives the focus back | `vp test run src/spec.test.tsx src/app.test.tsx`, then `CHECK=outage make test-ui` | 1, 2 | "keeps the focus on the control to read again of a spec whose first reading failed" fails with "expected '' to be 'read-again'", then "Waited in vain: Read again on a page that fails again keeps the focus on its control". |
| the bar of the list without `ReadAgain` | `vp test run src/app.test.tsx`, then `CHECK=outage make test-ui` | 1, 2 | "keeps its rows under one notice when a later reading fails…" finds no button "Read again", then "The list keeps its rows under the notice, with the control to read again" fails. |
| `ReadAgain` without `client.invalidateQueries()` | `CHECK=read_again make test-ui` | 2 | "Waited in vain: The row shows the mark". The routes alone do not read a spec already read again. |
| `ReadingFailed` without `attend` | `vp test run src/spec.test.tsx src/app.test.tsx` | 1 | "reads a spec whose first reading failed again when the window gets the attention back" fails. |

Lab work. The binary of the worktree served two scratch projects built with `scripts/ui-specs.sh`:

- one in `en`: busy orders, rotate keys, the dense plan, the evening waitlist and a third spec with requirements alone;
- one in `pt-BR`: busy orders, rotate keys and a third spec.

I used `agent-browser` at 1366 × 768, 1440 × 900 and 360 × 640.

- **AC-08 through the new control.**
  - I opened `…/15-check-busy-orders/plan?m=M02&item=M02.TASK04` and focused `#read-again`. I marked the item with `faber plan record` and pressed Enter.
  - The row showed the mark, and the time moved. The address and `history.length` stayed the same, and `window.kept` survived.
  - The focus stayed on `#read-again` and matched `:focus-visible`. `aria-busy` was back to `false`.
  - The page asked `/api/specs/<id>` and `/api/project` once each, so the routes run again but read nothing twice.
  - I scrolled the page by 30 px, chose another item, marked it, and pressed Read again. The page stayed at 30 px, and the focus stayed on the chosen row. Running the routes again did not move the scroll.
- **The list under its notice (REV-016).**
  - With the list read and the server stopped, a `focus` brought the notice naming `faber ui --port <P>` above the 5 rows. The bar now holds `#read-again`.
  - Enter on it kept the notice, the rows and the focus with its ring.
  - With the server back on the same port, Enter took the notice away. The focus stayed on the control, and the page asked `/api/project` and `/api/specs` once each.
- **The page of a spec never read (REV-015).**
  - With the server stopped, a row of the third spec gave its failed page. Enter on `#read-again` kept the notice and left the focus on the one `#read-again` of the page, with its ring.
  - Two more presses gave the same result. `window.kept` survived throughout.
  - With the server back, Enter drew the Overview without the notice. The focus was on the control of the bar of the spec, and the page asked `/api/project` and the spec once each.
  - With the server stopped, one press asked `/api/project` twice and the spec once. The extra request fails like the others and changes nothing on the page.
- **Portuguese and a phone, at 360 × 640.**
  - In the `pt-BR` project, the control of the list reads "Ler de novo" as its name and its title. It measures 44 × 44 inside the screen, and the page has a `scrollWidth` of 360.
  - Tab goes from the brand to Read again, with its ring, then to "Tema".
  - With the server stopped, the notice reads "O servidor não responde. Rode faber ui --port \<P> de novo e leia outra vez." on the list and on the failed page of the third spec. On that page, Enter kept the focus on "Ler de novo", visible and inside the screen.
  - With the server back, Enter drew the spec with the focus on its "Ler de novo", and the `scrollWidth` stayed 360.
- **When the focus is not on the control.** A press made while the focus is on the body, as a click does in a browser that does not focus a button on click, also leaves the focus on `#read-again`. The code checks only that the focus fell to the body, not that the control held it. The focus lands on the control just pressed, so I record no finding.
- **A reading that locks the view in place.** This is REV-017.

This verdict covers `96a5fc4`, verified locally.  No version moved, so I did not re-run `make versions-check` or `npm audit`. I did not rebuild `164d559`. Chromium was the only browser.

**REV-015.**

- The new unit test of `spec.test.tsx` presses the control on a failed page twice, once failing and once succeeding, and asserts the focus each time.
- `outage` gains a third spec and presses the control by keyboard, with the server stopped and then running.
- Both fail without the refocus. In the lab the focus stayed visible after each press, at 1440 × 900 and at 360 × 640, in both languages.
- The condition is broader than the remedy proposed (see the lab), with no harm I could find.

**REV-016.**

- `app.test.tsx` now takes the notice away by that control.
- `outage` asserts the control under the notice.
- Both fail without it. In the lab it read the list again by keyboard, and in the `pt-BR` project it reads "Ler de novo".
- Only failed pages attend to the focus of the window. The list and a spec already read still read again on focus through their queries, and `read_again` and `outage` still pass.

**Recommended next steps.**

1. Fix REV-017 on this branch, or have the owner choose the behavior and record it. Decide REV-014 before the push. Neither blocks this approval.
2. Open the pull request. AC-32 is complete when `Interface in a browser` passes on it and the ruleset of `main` requires that check, a change of settings that needs the owner.
3. Run `faber-docs` after the merge. Write the notes of release 0.4.3 with the owner's word.

This approval is for integration after the pull request checks. It authorizes no merge and no publication.

### EVAL-005

**Both ways to read again keep the view, and one test does not give the focus that it names**

- **Verdict** APPROVED
- **Reviewed** 2026-12-16 on 724d38c
- **Limit** Remote CI, the ruleset, the merge and release 0.4.3 were outside it.

<!-- faber:reviewed content sha256:5ab352402781080bd79069320bed038c0a0a079aed40e632b6361598bcd94c24 -->

#### Findings

- **Open** [REV-014](#rev-014): `git ls-tree` still gives `scripts/test-ui.sh` the mode 100644 at 34a02a6 and 61b962c, so `make test-ui` cannot run at either commit. The tip has 100755. The commits are still local. Fixing them rewrites local history, which waits for the owner's decision. Squashing the branch on merge would also settle it. It does not block approval.
- **Resolved** [REV-017](#rev-017): A page that has its facts now reads its queries alone on the control, as the focus of the window does.

##### REV-018

**The test of REV-017 names the focus of the window, which it never gives**

- **Severity** MINOR

**Source.** `web/src/spec.test.tsx:743-766`, "reading again › keeps the view and its address when the new facts lock it, and says so in place, as the attention of the window does". It presses `#read-again` twice and never dispatches a `focus`. No other unit test or browser check gives the focus while the new facts lock a view.

**Proof.** I made `ReadAgain` run `router.invalidate()` on every focus of the window, not only on failed pages. Every unit test still passed, and no browser check covers the case.
- A temporary test that gives the focus twice with the lock passed at `724d38c`.
- Under the mutation it failed: the second focus ran `guard` on the locked facts and led to the entry.

**Impact.**

- The parity that REV-017 asked for holds today. The lab showed it.
- Only the control side is pinned. A later change could bring the divergence of REV-017 back on the focus side with every check green.
- No criterion names a view that a reading locks, so FR-07, AC-08 and AC-32 still pass.

- **Fix** Give the focus in the same test or in a twin, after `invalidateQueries({ refetchType: "none" })` as the other tests of the focus do, and give it twice while the lock holds. Otherwise drop "as the attention of the window does" from its name.

#### Criteria

- **Passed** AC-01: The range changes no Go file. `TestUIServesUntilInterrupted` passed in `make ci-full` at `724d38c`.
- **Passed** AC-02: `TestUIRefusesBeforeListening` and the tests of the refusals of `faber ui` passed in `make ci-full`. No code of the command changed.
- **Passed** AC-03: `TestAPIRefusesPathsOutsideSpecs`, `TestServerAnswersLoopbackHostsAlone`, `TestServerRefusesEveryOtherMethod`, `TestServerGrantsNoOtherOrigin` and the non-loopback dial of `TestUIServesUntilInterrupted` passed in `make ci-full`. The server is unchanged since the first re-evaluation probed it.
- **Passed** AC-04: `TestServingWritesNothing` passes. `git status --porcelain` of the worktree stayed empty after the suite, the mutations, the builds and the lab, whose projects lay outside it.
- **Passed** AC-05: `TestUIRefusesWithoutInterface` passed in `make ci-full`. The range changes neither the embedding nor the `Makefile`.
- **Passed** AC-06: No commit of the range touches the command tree. The one paragraph it changes in `docs/reference/cli.md` does not name `faber preview render`.
- **Passed** AC-07: `TestAPIAgreesWithStatus` passes. The range changes no answer of the API.
- **Passed** AC-08: `read_again` passes in `make test-ui` (exit 0): the control shows the mark, the counts, the digest and the time, and keeps the milestone, the item and the filter, and a focus reads again. In the lab both ways also kept the address and the history when the new facts locked the Plan.
- **Passed** AC-09: `hostile` passes, and so does `TestRecordsStayInert` in `make ci-full`.
- **Passed** AC-10: `served` and the assertion of the policy after every check pass, `outage` included.
- **Passed** AC-11: `list`, `filter` and `empty_project` pass with the control in the bar of the list.
- **Passed** AC-12: `start`, `plan_start` and `views_start` pass.
- **Passed** AC-13: `overview` passes.
- **Passed** AC-14: `standing` passes.
- **Passed** AC-15: `addresses` passes.
- **Passed** AC-16: `read_record` passes.
- **Passed** AC-17: `dense` and `detail_screens` pass.
- **Passed** AC-18: `trace_chain` passes.
- **Passed** AC-19: `evidence_filters` passes.
- **Passed** AC-20: `review_groups` passes.
- **Passed** AC-21: The unit test of contrast passes in `make ci-full`, and `every_state_marks` passes in both themes.
- **Passed** AC-22: `one_selection` passes. The range does not touch the selection.
- **Passed** AC-23: `locks` passes. In the lab, opening the address of a Plan that lost its marker still led to the Overview with the notice.
- **Passed** AC-24: `phone_item` and `detail_screens` pass. In the lab at 360 × 640, the Plan locked in place kept a `scrollWidth` of 360, and its control measures 44 × 44 inside the screen.
- **Passed** AC-25: `sources` and `theme` pass.
- **Passed** AC-26: `language` passes, and `labels.test` keeps every key translated. In the lab the notice of a lock in place and the control read in Portuguese in the `pt-BR` project.
- **Passed** AC-27: `keyboard_path` passes at 1366 × 768 and 360 × 640. In the lab every press by keyboard left the focus visible on the control, on the Plan, the Overview, the list and a failed page.
- **Passed** AC-28: In the fresh worktree, `make ci-full` compiled and tested every package before any bundle existed, and its `make build` gave 0. `git status --porcelain` stayed empty. The range does not touch the build.
- **Passed** AC-29: `make web-check` passes inside `make ci-full`. Five of the six mutations I ran under `vp test run`, the command that `web-check` runs, failed a unit test. The sixth is REV-018.
- **Passed** AC-30: No dependency moved. `TestEveryWrittenVersionIsListed` and `TestEveryPinnedEntryOfThisRepositoryNamesItsSource` passed in `make ci-full`.
- **Passed** AC-31: Built by `make build`, `724d38c` gives 12,402,848 bytes. `164d559` gave 11,911,328 bytes in the first re-evaluation, so the binary is +491,520 bytes, under 2,000,000.
- **Deferred** AC-32: The suite passes locally at 1440 and 360 px. The range adds no behavior that AC-08 to AC-27 name. Deferred to the pull request phase. It is complete when `Interface in a browser` passes on the pull request and the ruleset of `main` requires it, a change of settings that needs the owner.
- **Passed** AC-33: `outage` passes in `make test-ui`: a focus with the server stopped keeps the view, the item, the facts and the time under one notice, and the control gives the message of the inspection, then takes the notice away. In the lab the failed page and the list kept the focus on their control, with the server stopped and running.

#### Checks

**Independent verification.**

A reviewer who wrote none of these changes evaluated `724d38c`. REV-017 is resolved: Read again and the focus of the window now read a page that has its facts the same way. Both keep the view, the choices and the address, and a view that the new facts lock says so in place. A unit test fails when the control runs the routes again. REV-015 and REV-016 stay resolved: the unit test of REV-015 still fails without the refocus, the bar of the list did not change, and the lab confirmed both. REV-014 stays open: fixing it rewrites local history, which waits for the owner. No criterion fails. AC-32 stays deferred to the pull request.

One new MINOR finding is open. The name of the new test says the focus of the window behaves the same, but the test never gives the focus. A change that sends the focus through the routes again passes every check (REV-018). It does not block approval for integration.

**Scope.**

- The range is `git diff 96a5fc4..724d38c`: two commits, 5 files, +187 and −14 lines.
  - 0b9fafd appends the third re-evaluation to this record. The diff of the record removes no line.
  - 724d38c changes `web/src/parts.tsx`, `web/src/routes/__root.tsx`, `web/src/spec.test.tsx` and one paragraph of `docs/reference/cli.md`: 4 files, +38 and −14 lines.
- I read both diffs adversarially, against the text of REV-015 to REV-017 and against FR-07, FR-22, FR-28, NFR-07, AC-08 and AC-33.
- No Go file, script, manifest, lockfile or skill changed. `git diff --check 96a5fc4..724d38c` exited 0.
- The four final checks of the plan (L630 to L633) are still open.

**The fix.**

- `ReadAgain` (`web/src/parts.tsx:249-271`) takes `failed` in place of `attend`.
- On a page that has its facts, the control awaits `client.invalidateQueries()` alone. No `beforeLoad` runs, so `guard` (`web/src/frame.tsx:41-57`) cannot lead away.
  - The focus of the window does the same through Query and `listenForAttention` (`web/src/app.tsx`).
  - A view that the new facts lock draws `Locked` in place (`web/src/views/plan.tsx:59`, and the same in Trace, Evidence and Review). The Overview draws its `LockNotice`.
- Only `ReadingFailed` (`web/src/parts.tsx:293`) and the root `Unread` (`web/src/routes/__root.tsx:48`) pass `failed`. They run `router.invalidate()` on the control and on the focus, as at `96a5fc4`.
  - The failed path no longer reads the queries first. In the lab a failed page no longer asked `/api/project` while the server was stopped, with no other change.
  - The refocus in the next frame is unchanged.
- The bars of the spec (`web/src/frame.tsx:114`) and of the list (`web/src/routes/index.tsx:58`) pass no flag.

**Isolation.** The checkout was clean at `724d38c` before the checks. Every command ran in a detached sibling worktree at `../.worktrees/faber/reeval4-724d38c`. Each mutation was restored from a saved copy, and `git status --porcelain` in the worktree was empty after each one and at the end. After the mutations, `make test-ui` built the same script, `index-CqVxn7M9.js`, as `make ci-full` before them. The lab projects lay outside the worktree. I stopped the lab servers by their PIDs, closed the browser session and removed the worktree. The only file this evaluation changed in the checkout is this record.

| Command (worktree unless stated) | Exit | Observed |
|---|---|---|
| `mise exec -- make ci-full` | 0 | Go coverage 92.6% (minimum 75). `vp check`: 62 files formatted, 58 linted, no warning or type error. Web tests: 16 files, 186 tests. Web coverage 97.01 / 90.38 / 95.85 / 96.9. `docs-check`, `self-check`, `test-upgrade` and `govulncheck` ("No vulnerabilities found.") passed. Its `make build` gave one script (448,558 bytes) and one sheet. `bin/faber` is 12,402,848 bytes. |
| `mise exec -- make test-ui` | 0 | "The interface passed 29 checks in a browser." |
| `git ls-tree <commit> scripts/test-ui.sh`, in the checkout | 0 | 100644 at 34a02a6 and 61b962c. 100755 at 0b9fafd and 724d38c (REV-014). |

Mutations, each run with `vp test run src/spec.test.tsx src/app.test.tsx` and restored byte for byte:

| Mutation | Exit | Observed |
|---|---|---|
| a page with its facts reads the queries, then the routes, as at `96a5fc4` | 1 | "reading again › keeps the view and its address when the new facts lock it…" fails: the address is no longer the Plan. |
| every press reads the queries alone, failed pages included | 1 | Three tests fail: "says that the server does not answer when it never did…", "reads the list again by its control when its first reading failed" and "keeps the focus on the control to read again of a spec whose first reading failed". |
| `ReadAgain` without the refocus in the next frame | 1 | "keeps the focus on the control to read again of a spec whose first reading failed" fails. |
| `ReadingFailed` without `failed` | 1 | Three tests fail: the list read again by its control, the focus on a failed spec, and a failed spec read again on the focus of the window. |
| the root `Unread` without `failed` | 1 | "says that the server does not answer when it never did, names faber ui, and reads again by its control" fails. |
| every page runs its routes again on the focus of the window | 0 | 65 tests pass (REV-018). A temporary test gave the focus in place of the control: two focuses with the lock, then one with the marker back. It passed at `724d38c` and failed under this mutation, because the second focus led to the entry. I deleted it. |

Lab work. The binary of the worktree served two scratch projects built with `scripts/ui-specs.sh`:

- one in `en`: busy orders, rotate keys and a third spec with requirements alone;
- one in `pt-BR`: busy orders and a third spec.

I used `agent-browser` at 1366 × 768 and 360 × 640.

- **A view that a reading locks, by the control (REV-017).**
  - I opened `…/15-check-busy-orders/plan?m=M02&item=M02.TASK04` and focused `#read-again`. I took the format marker out of `plan.md`, and `faber status` gave it as unrecognized. Then I pressed Enter.
  - The address stayed the same. The one notice read "Locked: Plan, Trace, Evidence. plan.md has no format marker. See the diagnostics in Sources". No checklist and no item were drawn, and the three tabs carried their locks.
  - The focus stayed on `#read-again` and matched `:focus-visible`, and `aria-busy` was back to `false`. `history.length` did not move, `window.kept` survived, and the page reported no error.
  - With the marker back, Enter drew the Plan with M02.TASK04 chosen, at the same address, with the focus on the control.
- **The same reading on the focus of the window.** With the marker out, a `focus` after a second brought the same notice in place and kept the address. A second `focus` kept it too. With the marker back, a `focus` drew the Plan with the item.
- **Opening the address (FR-22).** With the marker out, opening the same address led to `/specs/2026-12/15-check-busy-orders` with the notice of the locks, as before.
- **The Overview when no record is recognized any more.**
  - On the Overview I took the markers out of the three records, and `faber status` gave each as unrecognized. Then I pressed Enter on the control.
  - The Overview stayed at its address, with "Faber does not recognize the format of these records, so this page shows each one as written." Every tab but Read was locked. No indicator and no milestone were drawn, and the panel of the records listed the three as unrecognized.
  - The focus kept its ring, and the page reported no error. With the records back, Enter drew the whole Overview.
  - Opening such a spec leads to Read (FR-22). A reading in place says so instead, as `docs/reference/cli.md` now says.
- **The page of a spec never read (REV-015).**
  - With the server stopped, the row of the third spec gave its failed page, whose notice names `faber ui --port <P>`.
  - Enter on `#read-again` left the focus on the one control of the page, with its ring. The page asked the spec once and nothing else, where at `96a5fc4` it also asked `/api/project` twice. A second press left the focus there too.
  - With the server back on the same port, Enter drew the spec with the focus on the control of its bar, with its ring. The page asked the spec and `/api/project` once each, and `window.kept` survived.
- **The list under its notice (REV-016).**
  - With the list read and the server stopped, a `focus` brought the notice. Enter on the control kept the 3 rows, the one notice and the focus with its ring.
  - With the server back, Enter took the notice away and kept the focus. The page asked `/api/project` and `/api/specs` once each.
- **Portuguese and a phone, at 360 × 640.**
  - On the Plan of busy orders in the `pt-BR` project, I took the marker out and pressed Enter on "Ler de novo". The address stayed, and the notice read "Bloqueadas: Plano, Rastrear, Evidências. plan.md não tem o marcador de formato. Ver os diagnósticos em Fontes".
  - The focus stayed on the control with its ring, 44 × 44 inside the screen. The `scrollWidth` stayed 360.
  - With the marker back, Enter drew the checklist again with the focus on the control.
- **The documents.** The paragraph of `docs/reference/cli.md` agrees with every reading above. `docs/workflow/lifecycle.md` still says that a page reads again when its window comes back to the front or with Read again, which holds.

**REV-015 and REV-016, resolved at `96a5fc4`, still hold.**

- The refocus of REV-015 is unchanged. Its unit test and `outage` pass, and taking the refocus away still fails the unit test. In the lab the focus stayed on the control of a failed page, with the server stopped and running.
- The bar of the list keeps the `ReadAgain` of REV-016. `app.test.tsx` and `outage` pass, and in the lab the control read the list again under its notice.

This verdict covers `724d38c`, verified locally.  No version moved, so I did not run `make versions-check` or `npm audit`. Chromium was the only browser.

**REV-017.**

- Both keep the view, the choices, the address and the history, and a view the new facts lock says so in place. In the lab this held for the Plan and for the Overview, by the control and by the focus, in both languages.
- Opening the address of a locked view still leads to the entry with the notice, as FR-22 asks.
- The new unit test fails when the control runs the routes again. `docs/reference/cli.md` names the behavior.
- The focus side has no check of its own (REV-018).

**Recommended next steps.**

1. Pin the focus side of the test (REV-018), or narrow its name. It does not block this approval.
2. Decide REV-014 before the push: rewrite the two local commits, or squash the branch on merge.
3. Open the pull request. AC-32 is complete when `Interface in a browser` passes on it and the ruleset of `main` requires that check, a change of settings that needs the owner.
4. Run `faber-docs` after the merge. Write the notes of release 0.4.3 with the owner's word.

This approval is for integration after the pull request checks. It authorizes no merge and no publication.

### EVAL-006

**The test gives the focus of the window, and only a missing executable bit stays open**

- **Verdict** APPROVED
- **Reviewed** 2026-12-16 on 594aa17
- **Limit** The browser suite was not run.
- **Limit** Remote CI, the ruleset, the merge and release 0.4.3 were outside it.

<!-- faber:reviewed content sha256:a7134058428607a4a9248fe93afebf6ef8915408496351ea17c40830b0cbd3b3 -->

#### Findings

- **Open** [REV-014](#rev-014): `git ls-tree` still gives `scripts/test-ui.sh` the mode 100644 at 34a02a6 and 61b962c, so `make test-ui` cannot run at either commit. The tip has 100755. The commits are still local, and no remote branch contains them. The owner has not authorized rewriting history.
- **Resolved** [REV-018](#rev-018): The test now gives the focus of the window twice while the new facts lock the Plan.

#### Criteria

- **Passed** AC-01: The range changes no Go file. `TestUIServesUntilInterrupted` passed in `make ci-full` at `724d38c`, and nothing it reads has changed since.
- **Passed** AC-02: `TestUIRefusesBeforeListening` passed in `make ci-full` at `724d38c`. The range does not touch the command.
- **Passed** AC-03: The tests of the guard, the methods, the origins and the paths passed in `make ci-full` at `724d38c`. The range does not touch the server.
- **Passed** AC-04: `TestServingWritesNothing` passed at `724d38c`. `git status --porcelain` of the worktree stayed empty after every check and mutation of this evaluation.
- **Passed** AC-05: `TestUIRefusesWithoutInterface` passed at `724d38c`. The range changes neither the embedding nor the `Makefile`.
- **Passed** AC-06: The range touches neither the command tree nor any document.
- **Passed** AC-07: `TestAPIAgreesWithStatus` passed at `724d38c`. The range changes no answer of the API.
- **Passed** AC-08: `read_again` passed in `make test-ui` on the bundle that `594aa17` builds unchanged. The test of REV-018 now pins the focus side of the reading in place as well: the address and the item stay on both focuses.
- **Passed** AC-09: `hostile` and `TestRecordsStayInert` passed at `724d38c`, and the bundle is the same.
- **Passed** AC-10: `served` and the assertion of the policy after every check passed on the same bundle.
- **Passed** AC-11: `list`, `filter` and `empty_project` passed on the same bundle.
- **Passed** AC-12: `start`, `plan_start` and `views_start` passed on the same bundle.
- **Passed** AC-13: `overview` passed on the same bundle.
- **Passed** AC-14: `standing` passed on the same bundle.
- **Passed** AC-15: `addresses` passed on the same bundle.
- **Passed** AC-16: `read_record` passed on the same bundle.
- **Passed** AC-17: `dense` and `detail_screens` passed on the same bundle.
- **Passed** AC-18: `trace_chain` passed on the same bundle.
- **Passed** AC-19: `evidence_filters` passed on the same bundle.
- **Passed** AC-20: `review_groups` passed on the same bundle.
- **Passed** AC-21: The unit test of contrast passes in `make web-check` at `594aa17`, and `every_state_marks` passed in both themes on the same bundle.
- **Passed** AC-22: `one_selection` passed on the same bundle.
- **Passed** AC-23: `locks` passed on the same bundle. The unit test of the locks passes in `make web-check` at `594aa17`.
- **Passed** AC-24: `phone_item` and `detail_screens` passed on the same bundle.
- **Passed** AC-25: `sources` and `theme` passed on the same bundle.
- **Passed** AC-26: `language` passed on the same bundle, and `labels.test` passes in `make web-check` at `594aa17`.
- **Passed** AC-27: `keyboard_path` passed at 1366 × 768 and 360 × 640 on the same bundle.
- **Passed** AC-28: `make build-web` gave exit 0 in the fresh worktree at `594aa17`, after `npm ci`. `make build` passed inside `make ci-full` at `724d38c`, and the range does not touch the build.
- **Passed** AC-29: `make web-check` exits 0 at `594aa17`. Both product mutations of this evaluation fail a unit test under `vp test run`, the command that `web-check` runs, the one that REV-018 named among them.
- **Passed** AC-30: No dependency moved. `TestEveryWrittenVersionIsListed` and `TestEveryPinnedEntryOfThisRepositoryNamesItsSource` passed in `make ci-full` at `724d38c`.
- **Passed** AC-31: The range changes no Go file and gives the same bundle, so the binary measured at `724d38c` stands: 12,402,848 bytes against 11,911,328 at `164d559`, +491,520 bytes, under 2,000,000.
- **Deferred** AC-32: The suite passes locally at 1440 and 360 px on the same bundle. The range adds no behavior that AC-08 to AC-27 name. Deferred to the pull request phase. It is complete when `Interface in a browser` passes on the pull request and the ruleset of `main` requires it, a change of settings that needs the owner.
- **Passed** AC-33: `outage` passed in `make test-ui` on the same bundle. The unit tests of a failed reading and of the focus pass in `make web-check` at `594aa17`.

#### Checks

**Independent verification.**

A reviewer who wrote none of these changes evaluated `594aa17`. REV-018 is resolved: the test of REV-017 now gives the focus of the window twice while the new facts lock the view, as the finding asked. It fails, every time, under the mutation that the finding named. REV-014 stays open: fixing it rewrites local history, which the owner has not authorized. No criterion fails. AC-32 stays deferred to the pull request. No new finding.

**Scope.**

- The range is `git diff 724d38c..594aa17`: two commits, 2 files, +170 and −0 lines.
  - 0a13e77 appends the fourth re-evaluation to this record: +156 and −0, so no earlier line changed.
  - 594aa17 changes `web/src/spec.test.tsx` alone: +14 and −0, inside the test "reading again › keeps the view and its address when the new facts lock it, and says so in place, as the attention of the window does" (L744-778).
- No product file, Go file, script, `Makefile`, manifest, lockfile, skill or document changed. `git diff --check 724d38c..594aa17` exited 0.
- I read the new lines against the text of REV-018 and against FR-07, FR-22, AC-08 and AC-29.
- The four final checks of the plan (L630 to L633) are still open.

**The test.**

- After the two presses of `#read-again`, it serves the locked facts again and marks the queries stale with `invalidateQueries({ refetchType: "none" })`, as the other tests of the focus do. Then it dispatches a `focus` and waits for the notice "plan.md does not exist." in place.
- It dispatches a second `focus` with those facts already read, waits 100 ms in `act`, and asserts that the path is still the Plan and the search still `{ item: "M01.VAL01" }`.
- `listenForAttention` (`web/src/app.tsx:17-27`) calls `attend()` with no argument, so Query notifies its subscribers on every focus, the second one included. Under the mutation, the second focus therefore reaches the subscription of `ReadAgain` and runs `guard` (`web/src/frame.tsx:41-57`) on the locked facts.
- The second focus is what pins the parity. With it removed and the mutation in place, the test passed 5 times out of 5. On the first focus, `guard` still reads the earlier facts from the cache.
- The name of the test now holds: it presses the control and gives the focus.

**Determinism.** Every answer comes from the stubbed `fetch` of `test-serve.ts`, and the suite uses real timers. At `594aa17` the test passed 20 runs out of 20 on its own and in two runs of the whole suite. Under the mutation it failed 10 runs out of 10 with the wait of 100 ms, and 10 out of 10 with the wait cut to 0 ms. So the redirect it detects comes well inside the 100 ms, which leaves a wide margin on a slower machine. The logs carry no warning about `act`.

**Isolation.** The checkout was clean at `594aa17` before the checks. Every command ran in a detached sibling worktree at `../.worktrees/faber/reeval5-594aa17`. Each mutation was restored from a saved copy and compared byte for byte, and `git status --porcelain` in the worktree was empty after the mutations and at the end. I removed the worktree. The only file this evaluation changed in the checkout is this record.

| Command (worktree unless stated) | Exit | Observed |
|---|---|---|
| `mise exec -- make web-check` | 0 | `npm ci` first. `vp check`: 62 files formatted, 58 linted, no warning or type error. Web tests: 16 files, 186 tests. Web coverage 97.01 / 90.38 / 95.85 / 96.9, as at `724d38c`. |
| `cd web && mise exec -- npm exec --silent -- vp test run` | 0 | 16 files, 186 tests passed. |
| `vp test run src/spec.test.tsx -t "keeps the view and its address when the new facts lock it"`, 20 times | 0 | 1 passed and 49 skipped in each run. |
| `mise exec -- make build-web` | 0 | One script, `index-CqVxn7M9.js` of 448,558 bytes, and one sheet. That is the content-hashed name and size of the bundle that `make test-ui` passed at `724d38c`. |
| `git ls-tree <commit> scripts/test-ui.sh`, in the checkout | 0 | 100644 at 34a02a6 and 61b962c. 100755 at 724d38c and 594aa17 (REV-014). |

Mutations, each restored byte for byte:

| Mutation | Command | Result |
|---|---|---|
| every page runs its routes again on the focus of the window (`failed || true` at `web/src/parts.tsx:255`) | `vp test run src/spec.test.tsx src/app.test.tsx`, 10 times | Exit 1 in all 10 runs. 1 of 65 tests fails, the test of REV-018, at L776: the path is `/specs/2026-12/15-expire-stale-reservations`, the entry, not its Plan. |
| the same, with the wait after the second focus cut to 0 ms | the test alone, 10 times | Exit 1 in all 10 runs, at L776. |
| the same, with the second focus taken out of the test | the test alone, 5 times | Exit 0 in all 5 runs. The second focus is load-bearing. |
| the window no longer listens to `focus` (`web/src/app.tsx:20`) | `vp test run src/spec.test.tsx src/app.test.tsx` | Exit 1. 4 of 65 tests fail, the test of REV-018 among them at L770: no notice comes after the focus. |

No product code changed in the range, and `make build-web` gave the same bundle, byte for byte by its content hash, that `make test-ui` passed in the fourth re-evaluation ("The interface passed 29 checks in a browser."). I did not rebuild `bin/faber` or run `make ci-full`: no Go file, embedded asset or build file changed, so the results of `make ci-full` at `724d38c` still describe this revision. No version moved, so I did not run `make versions-check` or `npm audit`.

This verdict covers `594aa17`, verified locally.

No new finding. The range adds 14 lines to one test, and I found no defect, gap or drift in them.

**REV-014.**

- Rewriting from 34a02a6 would also orphan the revisions that the last four evaluations cite: dc145db, 96a5fc4, 724d38c and `594aa17`. Their mutations and lab work could then no longer be reproduced by revision.
- Squashing the branch on merge settles the mode on `main` without that cost, because the pull request keeps the commits.
- It does not block approval.

**REV-018.**

- The first focus draws the notice in place.
- The second, with those facts already read, keeps the path and the search.
- It fails 10 runs out of 10 when every page runs its routes on the focus, even with no wait. It passes 20 runs out of 20 at `594aa17`.
- Its name now matches what it does.

**Recommended next steps.**

1. Decide REV-014 before the push: rewrite the two local commits, which orphans the revisions cited here, or squash the branch on merge.
2. Open the pull request. AC-32 is complete when `Interface in a browser` passes on it and the ruleset of `main` requires that check, a change of settings that needs the owner.
3. Run `faber-docs` after the merge. Write the notes of release 0.4.3 with the owner's word.

This approval is for integration after the pull request checks. It authorizes no merge and no publication.
