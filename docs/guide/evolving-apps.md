# Evolving Generated Apps

After `faber new` scaffolds your repository, your team owns 100% of the application code. This playbook shows how humans and AI agents add real features vertically across layers without fighting `depguard`, how to run the daily verification loop, how to handle known sharp edges, and when to use escape hatches cleanly.

## Vertical Feature Workflow

Build each non-trivial feature from the pure core outward so every layer compiles and passes tests at each step without crossing package boundaries:

```mermaid
%%{init: {'flowchart': {'nodeSpacing': 22, 'rankSpacing': 36, 'padding': 10, 'subGraphTitleMargin': {'top': 8, 'bottom': 14}}}}%%
flowchart TB
  subgraph SG_CORE["1. Core and Persistence"]
    direction LR
    DOM["1. internal/domain<br/>Entity, rules, sentinels"]
    PORT["2. internal/storage<br/>Port + engine adapter"]
    SVC["3. internal/service<br/>Optional orchestration"]
    DOM --> PORT --> SVC
  end

  subgraph SG_DELIVER["2. Delivery and Verification"]
    direction LR
    TRANS["4. internal/api or cli<br/>DTO/route or Cobra cmd"]
    WEB["5. web/ (--web)<br/>UI + build-web"]
    GATE["6. Verification Gate<br/>make fix &amp;&amp; make ci-fast"]
    TRANS --> WEB --> GATE
    TRANS -. "no --web" .-> GATE
  end

  SG_CORE --> SG_DELIVER

  classDef domain fill:#047857,stroke:#34d399,color:#f8fafc,stroke-width:1.5px
  classDef neutral fill:#334155,stroke:#94a3b8,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#4338ca,stroke:#818cf8,color:#f8fafc,stroke-width:1.5px
  classDef readonly fill:#0f766e,stroke:#2dd4bf,color:#f8fafc,stroke-width:1.5px

  class DOM domain
  class PORT,WEB neutral
  class SVC,TRANS core
  class GATE readonly
```

For feature specification, planning, review, and proportionality tracks (`fast`, `standard`, `architectural`), follow the SDLC workflow in [Operating Model](/overview/sdlc-model.md).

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
  - Update `fakeStore` in `internal/api/server_test.go` (and `stubStore` in `internal/daemon/daemon_test.go` for non-SQLite engines), and test real queries in `internal/storage/<engine>/store_test.go` using `:memory:` or `t.TempDir()` (SQLite) or `<PREFIX>_TEST_{POSTGRES,MYSQL,MARIADB}_DSN` (networked engines).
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

Projects with `--cli` propagate the Agent-First CLI contract (`internal/cli/cli.go`): grouped help output, semantic exit codes (`0`, `1`, `64`), and guaranteed JSON error envelopes on `stdout`.

- **Do this:**
  - Create `internal/cli/<cmd>.go` returning `*cobra.Command` and register it via `addGrouped(root, groupCore, ...)` in `internal/cli/cli.go` (adding `groupCore` to `root.AddGroup(...)` if `--api` was not enabled).
  - Enforce positional arguments with `noArgs` or `exactArgs(n)` and wrap invalid flag or argument errors with `<pkg>.ErrUsage` so `ExitCode(err)` automatically returns `64`.
  - Support `--json` writing to `cmd.OutOrStdout()` via `writeJSON(...)`; `execute()` automatically wraps returned errors in `cliErrorEnvelope` on `stdout` with empty `stderr` whenever `wantsJSON(args)` is true.
  - Test in `internal/cli/cli_test.go` through `execute(ctx, &out, &errBuf, args)` asserting exit codes (`0`, `1`, `64`), valid JSON on `stdout`, and empty `stderr` in `--json` mode.
- **Don't do this:**
  - Don't call `os.Exit` or write directly to `os.Stdout`/`os.Stderr` inside subcommands (breaks `bytes.Buffer` tests and JSON error envelopes).
  - Don't introduce TUI frameworks (`bubbletea`/`lipgloss`/`huh`) into non-interactive commands.

### Evolve the Embedded `web/` SPA and Omarchy Plugin

- **Embedded `web/` SPA (`--web`):**
  - **Do this:** Run `make run` (Go API on `127.0.0.1:8080`) in one terminal and `make dev-web` (Vite HMR on `127.0.0.1`, proxying `/api` and `/healthz` via `web/vite.config.ts`) in another. Add Vitest tests in `web/src/*.test.tsx` and verify the full embedded pipeline with `make test-web` and `make build-web` (or `make ci-fast`).
  - **Don't do this:** Don't edit `internal/ui/dist/` by hand (Vite runs with `emptyOutDir: true` and overwrites it), and don't run `make run` after editing `web/src/` expecting updated assets without running `make dev-web` or `make build-web`.
- **Embedded Omarchy Plugin (`--omarchy`):**
  - **Do this:** Edit `internal/omarchy/plugin/{manifest.json,Service.qml,BarWidget.qml}`, keep `internal/omarchy/embed_test.go` asserting every embedded file, and deploy locally with `make install-omarchy` (builds, installs to `$(INSTALLED_BIN)`, stamps `@APP_BIN@`, and triggers `omarchy-shell shell rescanPlugins`).
  - **Don't do this:** Don't hardcode absolute binary paths in QML files; keep the `@APP_BIN@` placeholder so `make install-omarchy` stamps the active install path cleanly.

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

- **Do this:** Seed edge cases with `f.Add(...)` (replayed deterministically on every `make test` and `make ci-fast`), run active fuzzing on demand via `make fuzz FUZZ_TIME=30s`, and test real boundaries (`httptest`, SQLite `:memory:`, `t.TempDir()`, `bytes.Buffer`).
- **Don't do this:** Don't pad `COVERAGE_MIN=65` with assertion-free calls or getter tests (flagged as `MAJOR` under Anti-Test-Theater review).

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

For the complete `Makefile` target table and all 14 `faber check` rules, see [Audit Rules and Makefile](/reference/audit-and-makefile.md#makefile-targets-reference).

## Common Failure Modes and Fixes

These are the most frequent sharp edges teams hit in their first week inside a generated repository:

### 1. Hitting `depguard` or Strict Linters on Feature #1

- **Symptom:** `make lint` fails with `domain-is-leaf`, `<engine>-adapter-boundary`, or strict linter errors (`revive` missing doc comments on exported symbols, `noctx` on HTTP/exec calls, `gocyclo` > 15, `goconst` >= 4 repeated literals, `bodyclose`, `exhaustive`).
- **Fix:** Move multi-port orchestration out of `internal/domain` into `internal/service/`; translate `sql.ErrNoRows` or `pgx.ErrNoRows` inside `internal/storage/<engine>/`; keep SQL migrations under `internal/storage/<engine>/`. When a specific line legitimately needs a linter exemption, satisfy `nolintlint` with both the linter name and a reason: `//nolint:gosec // controlled internal path`.

### 2. `--web` Overwrites `internal/ui/dist/` or Returns 404 on Client Routes

- **Symptom A (tracked `internal/ui/dist/` churn and stale embeds):** `web/vite.config.ts` emits to `../internal/ui/dist` (`emptyOutDir: true`). `.gitignore` ignores `web/node_modules/` and `web/dist/` but intentionally tracks `internal/ui/dist/` so a fresh `git clone` compiles `//go:embed all:dist` before `npm install`. Running `make build` or `make ci-fast` overwrites `internal/ui/dist/index.html` and drops hashed bundles into `git status`.
- **Fix A:** Never delete `internal/ui/dist/` completely (breaks `go test ./...`). Either restore the placeholder (`git checkout -- internal/ui/dist && git clean -fd internal/ui/dist`) if your CI builds web assets per release, or commit built bundles deliberately when shipping embedded snapshots. During active UI development, run `make run` + `make dev-web` so you never stare at the placeholder HTML.
- **Symptom B (client-side SPA route returns 404 on refresh):** Starter `internal/api/server.go` mounts `s.mux.Handle("GET /", http.FileServerFS(ui.DistFS()))`, which returns `404` when refreshing client-side routes such as `/flags/42`.
- **Fix B:** Replace the starter static handler with a fallback helper in `internal/api/server.go` once you add a client-side router:

```go
func spaHandler(distFS fs.FS) http.Handler {
	fileServer := http.FileServerFS(distFS)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clean := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if clean == "" {
			clean = "index.html"
		}
		if _, err := fs.Stat(distFS, clean); errors.Is(err, fs.ErrNotExist) &&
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
- **Fix:** Add these PRAGMAs inside `sqlite.Open` in `internal/storage/sqlite/store.go` once you introduce relational tables and file-backed concurrency (skipping `WAL` for `:memory:` DSNs):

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
- **Fix:** Register every new `.md` page under `docs/` in `docs/_sidebar.md` (or inside a linked directory `README.md`, such as `docs/adr/README.md`). Never link from `docs/` into `../specs/` (living docs must remain self-contained). Keep disposable HTML previews and screenshots in `.work/tmp/previews/` and durable visuals in `docs/assets/<topic>/`, never inside `specs/`.

### 5. Empty `go test -run`, Initial `make tidy`, and `GOTOOLCHAIN`

- **Symptom A:** `go test -run '^TestTypo$' ./...` prints `[no tests to run]` and exits `0`, hiding a typo.
- **Fix A:** Always run focused test filters through `./scripts/go-test-nonempty.sh <TestPrefix> -run '^<TestPrefix>$' <pkg>`.
- **Symptom B:** `make ci-fast` fails `tidy-check` right after `faber new` on projects with `--cli` or `--storage`.
- **Fix B:** Run `make tidy` once after `faber new` to materialize `go.sum`.
- **Symptom C:** `make` attempts to download `go<version>` on an air-gapped or restricted network because `Makefile` sets `export GOTOOLCHAIN := go<version>`.
- **Fix C:** Install the pinned Go release via `mise install`, pre-install the matching toolchain, or override `GOTOOLCHAIN=local make test-short` when working offline.

## Escape Hatches and Deviations

Knowing what belongs to your team vs what `faber` manages removes hesitation when your application outgrows a starter default:

| Zone | Who owns it | How to change it safely |
|---|---|---|
| **Application code and config** (`cmd/`, `internal/{domain,api,cli,storage,daemon,ui,omarchy}`, `pkg/`, `web/`, `Makefile` body, `.golangci.yml`, `.github/workflows/ci.yml`) | **Your team (100%)** | Edit freely. `faber update` never touches these files. |
| **13 managed harness files** (8 `sdlc-*` skills with companion assets/scripts, `specs/README.md`, `scripts/go-test-nonempty.sh`, `internal/contract/docs_test.go`) | **Faber (`faber update`)** | Upgrade safely with 3-way SHA-256 protection; local edits are preserved (flagged as conflicts) unless `--force` is passed. |
| **Hard `faber check` invariants** (14 base rules + enabled capability checks) | **Shared CI contract** | Keep satisfied (`go.mod`, `mise.toml`, `.golangci.yml` v2 + `depguard`, `ci-fast`/`ci-full`/`docs-check` targets, `.work/` gitignored, text-only `specs/`, Docsify + `TestDocsSidebar`, and driver isolation for declared storage capabilities). |

Common intentional deviations and how to keep `faber check` green:
- **Swap the HTTP router:** Replace `http.ServeMux` inside `internal/api/server.go` with `github.com/go-chi/chi/v5` (or another `http.Handler` router) while preserving `Server.Handler()`, `ReadHeaderTimeout`, graceful shutdown, and DTO isolation.
- **Change or add a storage engine:** Update the adapter package under `internal/storage/<engine>/`, update the driver `deny` rule in `.golangci.yml`, and update `project.capabilities` in `.faber.json` so `cap-<engine>-depguard` audits the right driver.
- **Tune quality gates:** Raise `COVERAGE_MIN` (or set `COVERAGE_PKGS`) in `Makefile`, add or tune linters in `.golangci.yml` (keeping `version: "2"` and `depguard` enabled), or add extra jobs to `.github/workflows/ci.yml` (keeping `ci-fast` and `persist-credentials: false`).
- **Record durable deviations:** Document any permanent architectural deviation (such as adopting a framework, adding a second database, or splitting the SPA out of the binary) as a new ADR under `docs/adr/` and add it to the table in `docs/adr/README.md` so `TestDocsSidebar` passes.

## Keeping the Harness Updated

As `faber` improves the 8 `sdlc-*` skills, `specs/README.md`, `scripts/go-test-nonempty.sh`, and `internal/contract/docs_test.go`, keep your repository compliant and current without risking business code:

```bash
# Audit compliance in CI or locally (strictly read-only)
faber check . --json

# Preview available upgrades and detect any local harness edits
faber update . --dry-run

# Apply safe 3-way SHA-256 upgrades (preserves local edits unless --force)
faber update .
```

For the full 3-way SHA-256 decision tree and conflict handling, see [CLI Commands: faber update](/reference/cli.md#faber-update). To see how the 8 `sdlc-*` skills fit into day-to-day PR delivery, continue to [Operating Model](/overview/sdlc-model.md).

---

Next: [Operating Model](/overview/sdlc-model.md)
