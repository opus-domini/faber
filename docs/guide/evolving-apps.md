# Infrastructure recipes

Choose the smallest boundary for the change. Start with [the rule and its caller](/application/architecture.md), then add only the adapters you need. Use [troubleshooting](/guide/troubleshooting.md) for build and runtime failures.

## Add a query without changing unrelated callers

1. Write the caller against a focused interface such as `flags.Reader`. Pass `context.Context` first. Keep the lifetime of the connection with the code that opened it.
2. Implement the query in `internal/storage/<engine>/`. Keep SQL, driver types and migration logic there. Translate `sql.ErrNoRows` or `pgx.ErrNoRows` into a meaningful domain error.
3. Add a compile-time check such as `var _ flags.Reader = (*Store)(nil)` in the adapter. Never add a flag query to a health double.
4. Test the query on SQLite with `:memory:` or `t.TempDir()`. For networked engines use a dedicated test database and the corresponding `<ENV_PREFIX>_TEST_{POSTGRES,MYSQL,MARIADB}_DSN`. Missing credentials leave that integration unverified.
5. Wire one store into the callers in the composition code. Test missing records separately from database failures. For changes spanning two writes, [decide who owns the transaction](/application/evolution.md#keep-a-transaction-inside-one-adapter).

## Transport and integration recipes

### Add an HTTP Endpoint Without Leaking Domain Models

`internal/api/server.go` mounts routes on Go 1.22+ `http.ServeMux` and isolates wire payloads in `internal/api/dto.go`.

- **Do this:**
  - Define request and response DTO structs plus explicit `to<Entity>Response(flags.<Entity>)` mappers in `internal/api/dto.go` (or `internal/api/<resource>.go`).
  - Register method and path patterns in `Server.routes()` (for example, `s.mux.HandleFunc("GET /api/v1/flags/{id}", s.handleGetFlag)`), pass `r.Context()` into the evaluator, and map domain sentinels (`flags.ErrNotFound`) to HTTP status codes (`400`, `404`, `409`, `500`).
  - Test against `srv.Handler()` in `internal/api/server_test.go` using `httptest.NewRequestWithContext` and `httptest.NewRecorder()` covering valid requests, malformed payloads, and storage errors.
- **Don't do this:**
  - Don't serialize business structs directly on external HTTP endpoints where wire formats or internal fields may diverge.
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
		key, err := flags.ParseFlagKey(raw)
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
./scripts/go-test-nonempty.sh TestCheckHealth -count=1 -run '^TestCheckHealth$' ./internal/health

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

Read [Upgrade safely](/guide/upgrades.md) before changing the CLI pin. The guide covers version ordering, stopped updates, retired files and the change to `docs-check` for projects with a direct Go test filter.

`faber update` writes only the managed files and `.faber.json`. Everything else `faber new` wrote, including `docs/` with the Docsify theme and plugins, `AGENTS.md`, `README.md`, and `mise.toml`, keeps the content of the release that created it. To pick up template improvements there, scaffold a throwaway reference project with your project's name, Go module path (`<module>`), capability flags, and locale flags, then compare and merge by hand. Set `--docs-lang` and `--specs-lang` to `docs_lang` and `specs_lang` from `.faber.json`; otherwise the reference can render in another language, and the diff shows translations instead of template changes:

```bash
# Use your own name, module, capability, and locale flags; keep the reference outside your repository
faber new <name> --dir /tmp/<name>-ref --module <module> --cli --api --storage \
  --docs-lang en --specs-lang en --git-init=false --non-interactive
diff -ru /tmp/<name>-ref/docs/assets docs/assets
```

---

Next: [Operating Model](/overview/sdlc-model.md)
