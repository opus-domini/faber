# Troubleshooting a generated application

Check the first failing command and the repository's own Makefile. [Infrastructure recipes](/guide/evolving-apps.md) explain how to run the service locally.

## Common Failure Modes and Fixes

Use the symptom to find the relevant project file and reproduce the failure.

### 1. Hitting `depguard` or Strict Linters on Feature #1

- **Symptom:** `make lint` fails with a package rule, `<engine>-adapter-boundary`, or strict linter errors (`revive` missing doc comments on exported symbols, `noctx` on HTTP/exec calls, `gocyclo` > 15, `goconst` >= 4 repeated literals, `bodyclose`, `exhaustive`).
- **Fix:** Move coordination into a package named after the operation. Translate `sql.ErrNoRows` or `pgx.ErrNoRows` inside `internal/storage/<engine>/`; keep SQL migrations under `internal/storage/<engine>/`. When a specific line legitimately needs a linter exemption, name the linter and give a reason: `//nolint:gosec // controlled internal path`. The generated `nolintlint` uses default settings, which flag unused and malformed directives but require neither a linter name nor a reason; to make both mandatory, set `require-specific: true` and `require-explanation: true` under `linters.settings.nolintlint` in `.golangci.yml`.

### 2. `--web` Overwrites `internal/ui/dist/` or Returns 404 on Client Routes

- **Symptom A (tracked `internal/ui/dist/` churn and stale embeds):** `web/vite.config.ts` emits to `../internal/ui/dist` (`emptyOutDir: true`). `.gitignore` ignores `web/node_modules/` and `web/dist/` but intentionally tracks `internal/ui/dist/` so a fresh `git clone` compiles `//go:embed all:dist` before `npm install`. Running `make build` or `make ci-fast` overwrites `internal/ui/dist/index.html` and drops hashed bundles into `git status`.
- **Fix A:** Never delete `internal/ui/dist/` completely (breaks `go test ./...`). Agree on whether the team versions the output. Use a disposable checkout to reproduce the build without overwriting work under review.

  Commit built bundles deliberately when you ship embedded snapshots. During active UI development, run `make run` and `make dev-web` side by side so you never stare at the placeholder HTML.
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
- **Fix A:** Always run focused test filters through `./scripts/go-test-nonempty.sh <TestPrefix> -count=1 -run '^<TestPrefix>$' <pkg>`.
- **Symptom B:** `make ci-fast` fails `tidy-check` right after `faber new` on projects with `--cli` or `--storage`.
- **Fix B:** Run `make tidy` once after `faber new` to materialize `go.sum`.
- **Symptom C:** `make` attempts to download `go<version>` on an air-gapped or restricted network because `Makefile` sets `export GOTOOLCHAIN := go<version>`.
- **Fix C:** Install the pinned Go release with `mise install`, or pre-install the matching toolchain. To work offline with your installed Go, pass the override as a make variable: `make test-short GOTOOLCHAIN=local`. An environment prefix such as `GOTOOLCHAIN=local make ...` is ignored because the Makefile's `export GOTOOLCHAIN := go<version>` takes precedence. `local` only works when the installed Go is at least the `go` version declared in `go.mod`.
- **Symptom D:** `make lint`, `make fmt`, or `make ci-fast` stops with an error such as `can't load config: the Go language version (go1.26) used to build golangci-lint is lower than the targeted Go version (1.27.4)`, even though `golangci-lint` is on `PATH`.
- **Fix D:** `golangci-lint` refuses to load its config when the module's `go` directive names a newer Go minor version than the Go it was built with; patch differences are compatible. Run `faber doctor` anywhere inside the module: it reports the `golangci-lint` version and the Go it was built with, and fails when that Go is older than the module's target. Then run `mise install` there, which provisions the `golangci-lint` release pinned in `mise.toml`, and make sure mise's tools come before a system-packaged `golangci-lint` on `PATH`.
