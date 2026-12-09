# Evolving Generated Apps

This playbook is for teams and agents adding features to a repository created by `faber new`. It covers layer-by-layer recipes that keep `depguard` green, the daily verification loop, common failure modes, what your team owns, and how to upgrade the [managed harness files](/reference/manifest.md#managed-files). Proportionality tracks and the spec, plan, and review workflow live in [Operating Model](/overview/sdlc-model.md).

## Vertical Feature Workflow

The diagram shows the order in which a non-trivial feature touches each layer. Read each row left to right, top row first; solid arrows give the required order, and dotted arrows lead to optional steps:

```mermaid
%%{init: {'flowchart': {'nodeSpacing': 22, 'rankSpacing': 36, 'padding': 10, 'subGraphTitleMargin': {'top': 8, 'bottom': 14}}}}%%
flowchart TB
  subgraph SG_CORE["Core and Persistence"]
    direction LR
    DOM["1. internal/domain<br/>Entity, rules, sentinels"]
    PORT["2. internal/storage<br/>Port + adapter (--storage)"]
    SVC["3. internal/service<br/>Orchestration"]
    DOM --> PORT
    PORT -. "optional" .-> SVC
  end

  subgraph SG_DELIVER["Delivery and Verification"]
    direction LR
    TRANS["4. internal/api and/or cli<br/>DTO + route, Cobra cmd"]
    WEB["5. web/ (--web)<br/>UI + build-web"]
    GATE{{"6. Verification Gate<br/>make fix &amp;&amp; make ci-fast"}}
    TRANS -. "optional" .-> WEB
    WEB --> GATE
    TRANS --> GATE
  end

  SG_CORE --> SG_DELIVER

  classDef domain fill:#047857,stroke:#34d399,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#4338ca,stroke:#818cf8,color:#f8fafc,stroke-width:1.5px
  classDef neutral fill:#334155,stroke:#94a3b8,color:#f8fafc,stroke-width:1.5px
  classDef gate fill:#b45309,stroke:#fbbf24,color:#fefce8,stroke-width:2px

  class DOM,PORT domain
  class TRANS core
  class SVC,WEB neutral
  class GATE gate
```

*Build from the pure core outward so each step compiles and passes on its own; every path ends at `make fix && make ci-fast`. A step marked with a flag exists only with that capability, and step 3 is a package you add when a workflow coordinates several ports. Legend: green = pure core and storage port, indigo = delivery layer, slate = optional step, amber = gate.*

## Evolution Recipes

Each recipe maps directly to files scaffolded by `faber new`.

### Add a Domain Entity or Service

Keep pure business rules in `internal/domain/` (`domain-is-leaf` blocks imports from `cli`, `api`, `storage`, `daemon`, `ui`, and `omarchy`). When a workflow needs to coordinate multiple ports (for example, storage plus an external API client or transaction boundary), introduce a dedicated orchestration package such as `internal/service/` or `internal/app/` that imports `internal/domain` and `internal/storage` instead of stuffing business logic into HTTP handlers.

- **Do this:**
  - Define domain structs, constructors, validation rules, and sentinel errors (such as `var ErrNotFound = errors.New("not found")`) in `internal/domain/<entity>.go`.
  - Inject non-deterministic inputs (`now time.Time`, ID generators) just like `domain.CheckHealth(..., now time.Time)` so tests stay deterministic.
  - Keep `pkg/<pkg>/` minimal (version metadata and shared sentinel errors like `ErrUsage`).
- **Don't do this:**
  - Don't import `internal/storage`, `database/sql`, `net/http`, or `cobra` inside `internal/domain/`.
  - Don't dump private service models into `pkg/<pkg>/`, where `pkg-no-internal` blocks internal imports and external callers can couple to them.

### Add a Storage Query or Migration

With `--storage`, `internal/storage/store.go` owns the persistence port (`storage.Store`) and `internal/storage/<engine>/` is the sole package permitted to import `database/sql` or the database driver (`<engine>-adapter-boundary`).

- **Do this:**
  - Extend `internal/storage/store.go` (or embed focused repository interfaces into `Store`) accepting `context.Context` first and returning `internal/domain` types.
  - Keep SQL queries, schema migrations (for example, `//go:embed migrations/*.sql` under `internal/storage/<engine>/`), and driver error translation inside `internal/storage/<engine>/`. Map `sql.ErrNoRows` or `pgx.ErrNoRows` to `domain.ErrNotFound` inside the adapter.
  - Keep `var _ storage.Store = (*Store)(nil)` so interface drift fails at compile time.
  - Update `fakeStore` in `internal/api/server_test.go` (and `stubStore` in `internal/daemon/daemon_test.go` for non-SQLite engines).
  - Test real queries in `internal/storage/<engine>/store_test.go`: use `:memory:` or `t.TempDir()` for SQLite, and `<ENV_PREFIX>_TEST_{POSTGRES,MYSQL,MARIADB}_DSN` for networked engines. `<ENV_PREFIX>` is the project name upper-cased with `-` replaced by `_` (`flag-service` -> `FLAG_SERVICE`).
- **Don't do this:**
  - Don't return `*sql.Rows`, `sql.NullString`, or `pgx.Rows` from `internal/storage/store.go`.
  - Don't check `errors.Is(err, sql.ErrNoRows)` or `pgx.ErrNoRows` inside `internal/api` or `internal/service`; `<engine>-adapter-boundary` rejects `database/sql` and driver imports outside `internal/storage/<engine>/`.

### Add an HTTP Endpoint Without Leaking Domain Models

`internal/api/server.go` mounts routes on Go 1.22+ `http.ServeMux` and isolates wire payloads in `internal/api/dto.go`.

- **Do this:**
  - Define request and response DTO structs plus explicit `to<Entity>Response(domain.<Entity>)` mappers in `internal/api/dto.go` (or `internal/api/<resource>.go`).
  - Register method and path patterns in `Server.routes()` (for example, `s.mux.HandleFunc("GET /api/v1/flags/{id}", s.handleGetFlag)`), pass `r.Context()` into `s.store`, and map domain sentinels (`domain.ErrNotFound`) to HTTP status codes (`400`, `404`, `409`, `500`).
  - Test against `srv.Handler()` in `internal/api/server_test.go` using `httptest.NewRequestWithContext` and `httptest.NewRecorder()` covering valid requests, malformed payloads, and storage errors.
- **Don't do this:**
  - Don't serialize new `internal/domain` structs directly on external HTTP endpoints where wire formats or internal fields may diverge.
  - Don't use `http.NewRequest` without context (`noctx`) or forget to close response bodies in tests (`bodyclose`).

### Add a Cobra Command Keeping the Agent-First Contract

Projects with `--cli` propagate the Agent-First CLI contract (`internal/cli/cli.go`): grouped help output, semantic exit codes (`0`, `1`, `64`), and JSON error envelopes on `stdout` when `--json` is passed.

- **Do this:**
  - Create `internal/cli/<cmd>.go` returning `*cobra.Command`, and register it in `newRoot()` in `internal/cli/cli.go` with `addGrouped(root, groupCore, ...)`. Without `--api`, `groupCore` does not exist yet: first declare `groupCore = "core"` in the group `const` block next to `groupSetup`, then add `&cobra.Group{ID: groupCore, Title: "CORE COMMANDS"}` to `root.AddGroup(...)`.
  - Enforce positional arguments with `noArgs` or `exactArgs(n)` and wrap invalid flag or argument errors with `<pkg>.ErrUsage` so `ExitCode(err)` automatically returns `64`.
  - Support `--json` writing to `cmd.OutOrStdout()` via `writeJSON(...)`; `execute()` automatically wraps returned errors in `cliErrorEnvelope` on `stdout` with empty `stderr` whenever `wantsJSON(args)` is true.
  - Test in `internal/cli/cli_test.go` through `execute(ctx, &out, &errBuf, args)` asserting exit codes (`0`, `1`, `64`), valid JSON on `stdout`, and empty `stderr` in `--json` mode.
- **Don't do this:**
  - Don't call `os.Exit` or write directly to `os.Stdout`/`os.Stderr` inside subcommands (breaks `bytes.Buffer` tests and JSON error envelopes).
  - Don't introduce TUI frameworks (`bubbletea`/`lipgloss`/`huh`) into non-interactive commands.

### Evolve the Embedded `web/` SPA (`--web`)

With `--web`, Vite builds `web/` into `internal/ui/dist/`, which `internal/ui` embeds and `internal/api` serves at `/`.

- **Do this:**
  - Run `make run` (Go API on `127.0.0.1:8080`) in one terminal and `make dev-web` (Vite HMR on `127.0.0.1`, proxying `/api` and `/healthz` via `web/vite.config.ts`) in another.
  - Add Vitest tests in `web/src/*.test.tsx` and verify the full embedded pipeline with `make test-web` and `make build-web` (or `make ci-fast`).
- **Don't do this:**
  - Don't edit `internal/ui/dist/` by hand; Vite empties and rewrites it on every build (`emptyOutDir: true`).
  - Don't expect `make run` to show `web/src/` edits: it serves the last build embedded from `internal/ui/dist/`, so run `make build-web` first or use `make dev-web` for live reload.

### Evolve the Embedded Omarchy Plugin (`--omarchy`)

With `--omarchy`, the bar plugin lives in `internal/omarchy/plugin/`, is embedded by `internal/omarchy`, and is deployed by `make install-omarchy`.

- **Do this:**
  - Edit `internal/omarchy/plugin/{manifest.json,Service.qml,BarWidget.qml}` and keep `internal/omarchy/embed_test.go` asserting every embedded file.
  - Deploy locally with `make install-omarchy` (builds, installs to `$(INSTALLED_BIN)`, stamps `@APP_BIN@`, and triggers `omarchy-shell shell rescanPlugins`).
- **Don't do this:**
  - Don't hardcode absolute binary paths in QML files; keep the `@APP_BIN@` placeholder so `make install-omarchy` stamps the active install path.

### Add Behavioral Tests and Your First Native `Fuzz*` Target

Generated projects ship starter unit and boundary tests plus a wired `make fuzz` target, but **zero starter `Fuzz*` functions**. Whenever you add a parser, validator, query builder, or decoder that accepts untrusted input, add a native Go fuzzer directly in that package (zero extra dependencies):

```go
func FuzzParseFlagKey(f *testing.F) {
	f.Add("checkout-v2")
	f.Add("")
	f.Add("../invalid")

	f.Fuzz(func(t *testing.T, raw string) {
		key, err := domain.ParseFlagKey(raw)
		if err != nil {
			return
		}
		if key == "" {
			t.Fatalf("ParseFlagKey(%q) returned empty key without error", raw)
		}
	})
}
```

- **Do this:**
  - Seed edge cases with `f.Add(...)`; they replay deterministically on every `make test` and `make ci-fast`.
  - Run active fuzzing on demand with `make fuzz FUZZ_TIME=30s`.
  - When `make fuzz` finds a failing input, Go writes it to `testdata/fuzz/<FuzzName>/` in that package; fix the bug and commit that file so every `make test` and `make ci-fast` replays it as a regression seed.
  - Test real boundaries (`httptest`, SQLite `:memory:`, `t.TempDir()`, `bytes.Buffer`).
- **Don't do this:**
  - Don't reach the 65% `COVERAGE_MIN` floor with assertion-free calls or getter-only tests; `sdlc-review` flags them as `MAJOR` under Anti-Test-Theater.

## Verification Loop in Practice

Use these commands during daily feature work in a generated repository:

```bash
# 1. Run one focused test without silent zero-test false positives
./scripts/go-test-nonempty.sh TestCheckHealth -run '^TestCheckHealth$' ./internal/domain

# 2. Fast inner loop (-short -race -shuffle=on)
make test-short

# 3. Exercise native Fuzz* targets on demand (default FUZZ_TIME=15s)
make fuzz FUZZ_TIME=30s

# 4. Inspect uncovered branches locally (.work/tmp/coverage.html, prints file:// URL)
make coverage-html

# 5. Format, tidy, and run the exact Pull Request CI gate locally
make fix && make ci-fast
```

For the complete `Makefile` target table, see [Audit Rules and Makefile: Makefile Targets Reference](/reference/audit-and-makefile.md#makefile-targets-reference); for the base invariants, see [Audit Rules and Makefile: Base Invariants](/reference/audit-and-makefile.md#base-invariants).

### Run the Service Locally

`make run` exists only with `--api`, `--web`, or `--daemon`. It runs `go run ./cmd/<name>` plus the subcommand below and blocks in the foreground; `<name>` is the project name, `--web` implies `--api`, and `--omarchy` implies `--cli`. The first matching row applies:

| Capabilities | Subcommand | Listen address | Database (with `--storage`) |
|---|---|---|---|
| `--cli` with `--daemon` | `daemon` | `--addr` flag (with `--api`) | `--db` flag (SQLite) or `--dsn` flag |
| `--cli` with `--api` | `serve` | `--addr` flag | `--db` flag (SQLite) or `--dsn` flag |
| `--daemon` without `--cli` | None | Fixed (with `--api`) | Fixed `<name>.db` (SQLite) or `$<ENV_PREFIX>_DSN` |
| `--api` without `--cli` or `--daemon` | None | `$<ENV_PREFIX>_ADDR` | `$<ENV_PREFIX>_DB` (SQLite) or `$<ENV_PREFIX>_DSN` |

The address defaults to `127.0.0.1:8080`, the SQLite path to `<name>.db`, and `--dsn` to `$<ENV_PREFIX>_DSN`.

- **Check it:** with `--api`, run `curl http://127.0.0.1:8080/healthz` from another terminal to get the health JSON (`/api/v1/status` serves the same); with storage, a failed ping returns `503` and status `degraded`.
- **SQLite file:** `<name>.db` is relative to the working directory, so `make run` creates it in the repository root. The generated `.gitignore` ignores `/<name>.db` and its `-journal`, `-wal`, and `-shm` sidecar files, but not a different path you pass with `--db` or `<ENV_PREFIX>_DB`. For throwaway sessions, use `:memory:`: with `--cli`, run the subcommand directly with `--db :memory:`; without `--cli` or `--daemon`, set `<ENV_PREFIX>_DB=:memory:` before `make run`.
- **Networked engines:** set the DSN before `make run`, for example `BILLING_API_DSN='postgres://user:pass@127.0.0.1:5432/billing' make run` for a project named `billing-api`. Without it, the process exits with `postgres dsn must not be empty` (or the `mysql`/`mariadb` equivalent).
- **Flags:** `make run` passes no arguments; to change `--addr`, `--db`, or `--dsn`, run the subcommand directly, for example `go run ./cmd/<name> serve --addr 127.0.0.1:9090`.

## Common Failure Modes and Fixes

These are the most frequent sharp edges teams hit in their first week inside a generated repository:

### 1. Hitting `depguard` or Strict Linters on Feature #1

- **Symptom:** `make lint` fails with `domain-is-leaf`, `<engine>-adapter-boundary`, or strict linter errors (`revive` missing doc comments on exported symbols, `noctx` on HTTP/exec calls, `gocyclo` > 15, `goconst` >= 4 repeated literals, `bodyclose`, `exhaustive`).
- **Fix:** Move multi-port orchestration out of `internal/domain` into `internal/service/`; translate `sql.ErrNoRows` or `pgx.ErrNoRows` inside `internal/storage/<engine>/`; keep SQL migrations under `internal/storage/<engine>/`. When a specific line legitimately needs a linter exemption, name the linter and give a reason: `//nolint:gosec // controlled internal path`. The generated `nolintlint` uses default settings, which flag unused and malformed directives but require neither a linter name nor a reason; to make both mandatory, set `require-specific: true` and `require-explanation: true` under `linters.settings.nolintlint` in `.golangci.yml`.

### 2. `--web` Overwrites `internal/ui/dist/` or Returns 404 on Client Routes

- **Symptom A (tracked `internal/ui/dist/` churn and stale embeds):** `web/vite.config.ts` emits to `../internal/ui/dist` (`emptyOutDir: true`). `.gitignore` ignores `web/node_modules/` and `web/dist/` but intentionally tracks `internal/ui/dist/` so a fresh `git clone` compiles `//go:embed all:dist` before `npm install`. Running `make build` or `make ci-fast` overwrites `internal/ui/dist/index.html` and drops hashed bundles into `git status`.
- **Fix A:** Never delete `internal/ui/dist/` completely (breaks `go test ./...`). If your CI builds web assets per release, restore the committed placeholder before you commit:

  ```bash
  git checkout -- internal/ui/dist && git clean -fd internal/ui/dist
  ```

  Otherwise, commit built bundles deliberately when you ship embedded snapshots. During active UI development, run `make run` and `make dev-web` side by side so you never stare at the placeholder HTML.
- **Symptom B (client-side SPA route returns 404 on refresh):** Starter `internal/api/server.go` mounts `s.mux.Handle("GET /", http.FileServerFS(ui.DistFS()))`, which returns `404` when refreshing client-side routes such as `/flags/42`.
- **Fix B:** Once you add a client-side router, add this fallback helper to `internal/api/server.go` (new imports: `io/fs`, `path`, `strings`) and replace the starter's `GET /` line in `Server.routes()` with `s.mux.Handle("GET /", spaHandler(ui.DistFS()))`. It serves `index.html` only for extension-less paths outside `/api/`, so missing hashed assets still return `404`:

  ```go
  func spaHandler(distFS fs.FS) http.Handler {
  	fileServer := http.FileServerFS(distFS)
  	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
  		clean := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
  		if clean == "" {
  			clean = "index.html"
  		}
  		if _, err := fs.Stat(distFS, clean); errors.Is(err, fs.ErrNotExist) &&
  			path.Ext(clean) == "" &&
  			!strings.HasPrefix(r.URL.Path, "/api/") {
  			r = r.Clone(r.Context())
  			r.URL.Path = "/"
  		}
  		fileServer.ServeHTTP(w, r)
  	})
  }
  ```

### 3. SQLite Starter Omits `WAL` Mode and `foreign_keys = ON`

- **Symptom:** Starter `internal/storage/sqlite/store.go` sets `db.SetMaxOpenConns(1)` and `PRAGMA busy_timeout = 5000;` (safe for `:memory:` tests), but does not enable WAL journaling or foreign-key enforcement.
- **Fix:** Add these PRAGMAs inside `sqlite.Open` in `internal/storage/sqlite/store.go` (plus `import "strings"`) once you introduce relational tables and file-backed concurrency, skipping `WAL` for `:memory:` DSNs. `foreign_keys` is per-connection, so this only holds while the starter's `db.SetMaxOpenConns(1)` keeps a single connection. Before raising the pool size for concurrent WAL readers, move the PRAGMAs into the DSN instead (`file:app.db?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)`), which `modernc.org/sqlite` applies to every new connection:

  ```go
  if _, err := db.ExecContext(ctx, `PRAGMA foreign_keys = ON;`); err != nil {
  	_ = db.Close()
  	return nil, fmt.Errorf("configure sqlite foreign_keys: %w", err)
  }
  if dsn != ":memory:" && !strings.Contains(dsn, "mode=memory") {
  	if _, err := db.ExecContext(ctx, `PRAGMA journal_mode = WAL;`); err != nil {
  		_ = db.Close()
  		return nil, fmt.Errorf("configure sqlite wal: %w", err)
  	}
  }
  ```

### 4. Mixing `specs/`, `docs/`, and `.work/`

- **Symptom:** `make docs-check` (`TestDocsSidebar`) fails with `is orphaned` or `escapes docs root`, or `faber check` fails `specs-no-binaries`.
- **Fix:** Register every new `.md` page under `docs/` in `docs/_sidebar.md` (or inside a linked directory `README.md`, such as `docs/adr/README.md`). Never link from `docs/` into `../specs/` (living docs must remain self-contained). Keep disposable HTML previews in `.work/tmp/previews/` and screenshots in `.work/tmp/screenshots/`, and durable visuals in `docs/assets/<topic>/`, never inside `specs/`.

### 5. Empty `go test -run`, Initial `make tidy`, and `GOTOOLCHAIN`

- **Symptom A:** `go test -run '^TestTypo$' ./...` prints `[no tests to run]` and exits `0`, hiding a typo.
- **Fix A:** Always run focused test filters through `./scripts/go-test-nonempty.sh <TestPrefix> -run '^<TestPrefix>$' <pkg>`.
- **Symptom B:** `make ci-fast` fails `tidy-check` right after `faber new` on projects with `--cli` or `--storage`.
- **Fix B:** Run `make tidy` once after `faber new` to materialize `go.sum`.
- **Symptom C:** `make` attempts to download `go<version>` on an air-gapped or restricted network because `Makefile` sets `export GOTOOLCHAIN := go<version>`.
- **Fix C:** Install the pinned Go release with `mise install`, or pre-install the matching toolchain. To work offline with your installed Go, pass the override as a make variable: `make test-short GOTOOLCHAIN=local`. An environment prefix such as `GOTOOLCHAIN=local make ...` is ignored because the Makefile's `export GOTOOLCHAIN := go<version>` takes precedence. `local` only works when the installed Go is at least the `go` version declared in `go.mod`.
- **Symptom D:** `make lint`, `make fmt`, or `make ci-fast` stops with an error such as `can't load config: the Go language version (go1.26) used to build golangci-lint is lower than the targeted Go version (1.27.4)`, even though `golangci-lint` is on `PATH`.
- **Fix D:** `golangci-lint` refuses to load its config when the module's `go` directive names a newer Go minor version than the Go it was built with; patch differences are compatible. Run `faber doctor` anywhere inside the module: it reports the `golangci-lint` version and the Go it was built with, and fails when that Go is older than the module's target. Then run `mise install` there, which provisions the `golangci-lint` release pinned in `mise.toml`, and make sure mise's tools come before a system-packaged `golangci-lint` on `PATH`.

## Escape Hatches and Deviations

Knowing what belongs to your team vs what `faber` manages removes hesitation when your application outgrows a starter default:

| Zone | Owner and safe change |
|---|---|
| **Application code, config, and docs** (`cmd/`, `internal/` except the contract test, `pkg/`, `web/`, `docs/` with the Docsify theme and plugins, `AGENTS.md`, `Makefile`, `.golangci.yml`, the CI workflow `ci.yml`) | **Owner:** your team. Edit freely; `faber update` never writes these files. `faber check` still audits several of them, for example the `Makefile` gates, `depguard` in `.golangci.yml`, and the `make ci-fast` step in `ci.yml`. |
| **13 managed harness files** ([Manifest (.faber.json)](/reference/manifest.md#managed-files)) | **Owner:** `faber`, through `faber update`. Don't edit in place. A local edit to a managed file is never overwritten without `--force`: `faber update` reports it as a `conflict` and exits `1`, and `faber check` fails `faber-manifest` until the file is reverted or replaced with `faber update --force`. Put team-specific guidance in `AGENTS.md` or in a skill outside the `sdlc-*` set ([Manifest (.faber.json): Editing Rules](/reference/manifest.md#editing-rules)). |
| **Audit rules** ([base invariants](/reference/audit-and-makefile.md#base-invariants) plus the [capability rules](/reference/audit-and-makefile.md#capability-specific-rules) enabled in `.faber.json`) | **Owner:** your team, audited by `faber check`. Keep them passing and run `faber check .` before merging. Generated CI runs `make ci-fast`, not `faber check`; to enforce the rules in CI, add the pinned step from [Quickstart: GitHub Actions CI Integration](/getting-started/quickstart.md#github-actions-ci-integration). |

Common intentional deviations and how to keep `faber check` green:

- **Swap the HTTP router:** Replace `http.ServeMux` inside `internal/api/server.go` with `github.com/go-chi/chi/v5` (or another `http.Handler` router) while preserving `Server.Handler()`, `ReadHeaderTimeout`, graceful shutdown, and DTO isolation.
- **Change or add a storage engine:** Update the adapter package under `internal/storage/<engine>/`, update the driver `deny` rule in `.golangci.yml`, and set the matching `storage:<engine>` token in `project.capabilities` ([Manifest (.faber.json)](/reference/manifest.md#fields)) so `cap-<engine>-depguard` audits the right driver. A misspelled token silently drops its rule; re-run `faber check` and confirm the expected `cap-*` ID appears.
- **Tune quality gates:** Raise `COVERAGE_MIN` (or set `COVERAGE_PKGS`) in `Makefile`, add or tune linters in `.golangci.yml` (keeping `version: "2"` and `depguard` enabled), or add extra jobs to `.github/workflows/ci.yml` (keeping the `make ci-fast` step and `persist-credentials: false`, which `ci-workflow` checks).
- **Record durable deviations:** Document any permanent architectural deviation (such as adopting a framework, adding a second database, or splitting the SPA out of the binary) as a new ADR under `docs/adr/` and add it to the table in `docs/adr/README.md` so `TestDocsSidebar` passes.

## Keeping the Harness Updated

As `faber` improves the 13 [managed harness files](/reference/manifest.md#managed-files), keep your repository compliant and current without risking business code. Upgrades ship inside the `faber` binary: `faber update` compares your files with the templates embedded in the installed release and downloads nothing, so install the target release first:

```bash
# 1. Install the release you are upgrading to (set <version>); it should be newer than faber_version in .faber.json
curl -fsSL https://raw.githubusercontent.com/opus-domini/faber/main/install.sh | bash -s -- --version <version>
faber version

# 2. Preview, then apply (exit 1 = partial apply: conflicting files kept, faber_version not promoted)
faber update . --dry-run
faber update .

# 3. Re-audit with the same binary; fix any failing team-owned file by following its hint
faber check .
```

- **Resolve conflicts:** a `conflict` line names a managed file that differs from the new template and from its `.faber.json` baseline, or has no baseline. Move any team-specific guidance into `AGENTS.md` or a skill outside the `sdlc-*` set, then revert the file and re-run `faber update .`, or overwrite it with `faber update . --force`. [CLI Commands: faber update](/reference/cli.md#faber-update) gives the full 3-way decision tree.
- **Fix new audit rules:** a release can add or tighten an audit rule that checks a team-owned file, which `faber update` does not write, so step 3 can fail even after a conflict-free update. Follow the failed finding's `hint`; for example, a repository scaffolded by v0.1.0 fails `docs-docsify` until you add an empty `docs/.nojekyll`.
- **Commit together:** commit the managed files and `.faber.json` in one pull request. If your CI installs `faber` ([Quickstart: GitHub Actions CI Integration](/getting-started/quickstart.md#github-actions-ci-integration)), bump its `--version` pin to the same release in that pull request.
- **Why the pin matters:** `faber check` audits against the binary that runs it, so a newer CI binary fails any managed file, skill, or audit rule its release adds that your repository does not yet meet, and an older one reports a downgrade as "update(s) available" ([Audit Rules and Makefile: Base Invariants](/reference/audit-and-makefile.md#base-invariants)).

`faber update` writes only the managed files and `.faber.json`. Everything else `faber new` wrote, including `docs/` with the Docsify theme and plugins, `AGENTS.md`, `README.md`, and `mise.toml`, keeps the content of the release that created it. To pick up template improvements there, scaffold a throwaway reference project with your project's name, Go module path (`<module>`), capability flags, and locale flags, then compare and merge by hand. Set `--docs-lang` and `--specs-lang` to `docs_lang` and `specs_lang` from `.faber.json`; otherwise the reference can render in another language, and the diff shows translations instead of template changes:

```bash
# Use your own name, module, capability, and locale flags; keep the reference outside your repository
faber new <name> --dir /tmp/<name>-ref --module <module> --cli --api --storage \
  --docs-lang en --specs-lang en --git-init=false --non-interactive
diff -ru /tmp/<name>-ref/docs/assets docs/assets
```

---

Next: [Operating Model](/overview/sdlc-model.md)
