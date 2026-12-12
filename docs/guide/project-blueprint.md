# Scaffolding a Go application

A scaffold is a starting point you can inspect. Run `faber new flag-service --cli --api --storage --dry-run` before creating it. Then [make the first request](/getting-started/quickstart.md) and trace it through three places.

1. **Entry point.** `cmd/flag-service/main.go` handles process lifetime and gives control to the CLI.
2. **Composition.** The `serve` command opens SQLite, arranges to close it and supplies the server with the dependency it needs.
3. **Transport.** `internal/api` maps the health result to an HTTP response. The database driver stays in `internal/storage/sqlite`.

The starter answers health requests. It has no flag policy yet. [Design your first domain](/application/architecture.md) and [decide how to grow it](/application/evolution.md). For an existing service, [preview adoption](/getting-started/adoption.md) to see the smaller set of files Faber manages.

## Decide what to generate

Start with the smallest set of capabilities you can exercise. Add HTTP if you need a network boundary, storage when records must survive a restart and a daemon for background work. Capabilities shape the first tree. Your team evolves the application afterward.

## Layers and Capabilities

Every generated repository starts from a 45-file base: 31 project files, the 13 [managed harness files](/reference/manifest.md#managed-files), and `.faber.json`. It then composes up to 6 optional capabilities without generating dead packages for features you did not ask for. In paths, `<name>` is the project name and `<pkg>` is that name without hyphens (`flag-service` yields `pkg/flagservice`).

Two capabilities imply their runtime prerequisite automatically:
- `--web` auto-enables `--api` because the HTTP server serves the embedded `internal/ui` bundle.
- `--omarchy` auto-enables `--cli` because `internal/omarchy/plugin/Service.qml` probes `[appBin, "version"]`.

| Flag | Files added | Generated paths | Auto-implies and direct `go.mod` deps |
|---|---|---|---|
| *(base)* | 45 | `cmd/<name>/main.go`, `pkg/<pkg>/{version, version_test}.go`, `internal/domain/{health, health_test}.go`, `docs/` (Docsify portal with a 404 page, plus ADR 0001), `go.mod`, `mise.toml`, `.golangci.yml`, `Makefile`, `.github/workflows/ci.yml`, `AGENTS.md`, `README.md`, `LICENSE`, `.editorconfig`, `.gitignore`, plus the 13 managed harness files and `.faber.json` | Zero third-party Go deps. Pins Go `1.27.5`, `golangci-lint` `2.15.0`, and `govulncheck` `1.10.0`. |
| `--cli` | +6 | `internal/cli/{cli, help, version, doctor, completion, cli_test}.go` | `github.com/spf13/cobra v1.10.2` |
| `--api` | +3 | `internal/api/{dto, server, server_test}.go` | Zero extra Go deps (stdlib `net/http`) |
| `--storage [engine]` | +3 | `internal/storage/store.go` (port) + `internal/storage/<engine>/{store, store_test}.go` (`sqlite` default when value omitted, `postgres`, `mysql`, `mariadb`) | `sqlite`: `modernc.org/sqlite v1.63.0`; `postgres`: `github.com/jackc/pgx/v5 v5.11.0`; `mysql`/`mariadb`: `github.com/go-sql-driver/mysql v1.9.3` |
| `--web` | +11 (+14 total if `--api` omitted) | `internal/ui/{embed.go, dist/index.html}`, `web/{package.json, tsconfig.json, vite.config.ts, vitest.config.ts, index.html, .gitignore, src/{main.tsx, App.tsx, App.test.tsx}}` | Auto-enables `--api`. Pins Node `26.14.0` + npm `12.2.3` in `mise.toml` (and Node `26.14.0` in `ci.yml`); React `19.2`, Vite `7`, Vitest `4`, TypeScript `5.9` in `web/package.json`. |
| `--daemon` | +3 | `internal/daemon/{daemon, daemon_test}.go`, `packaging/systemd/<name>.service` | Zero extra Go deps |
| `--omarchy` | +5 (+11 total if `--cli` omitted) | `internal/omarchy/{embed, embed_test}.go`, `internal/omarchy/plugin/{manifest.json, Service.qml, BarWidget.qml}` | Auto-enables `--cli`. Zero extra Go deps. |

File counts: 45 files for base, 57 for `--cli --api --storage`, and 76 with all 6 capabilities enabled. `faber new <name> --dry-run` prints the count for any flag combination, and adding `--json` lists each file.

Every generated repository also ships `.github/workflows/ci.yml` with two jobs:
- **`ci-fast`:** runs `make ci-fast` on pull requests and pushes to `main`, then uploads the coverage profile as an artifact kept for 7 days.
- **`ci-full`:** runs `make vuln` on pushes to `main`, after `ci-fast` passes.

The workflow sets `permissions: contents: read` and checks out with `persist-credentials: false`, but references third-party actions by major tag (`actions/checkout@v7`). A major tag is mutable and picks up each upstream `v7.x` release; if your supply-chain policy requires immutable references, pin each action to a full commit SHA, as `faber`'s own workflows do.

Generated CI does not run `faber check`; [Quickstart: GitHub Actions CI Integration](/getting-started/quickstart.md#github-actions-ci-integration) shows how to add it.

## Layers and Composition Roots

Dependencies flow inward through three layers. Composition roots (`cmd/<name>`, `internal/cli`, `internal/daemon`) wire the adapters: `internal/api` for HTTP transport and `internal/storage/<engine>` for persistence. Both depend on leaf packages that import nothing internal: the pure core (`internal/domain`, `pkg/<pkg>`), the persistence port (`internal/storage`), and the embedded UI (`internal/ui`). Concrete database adapters implement `storage.Store` and are opened only at composition roots.

The diagram shows the package imports of a repository generated with all 6 capabilities; each arrow points from a package to the package it imports or calls.

```mermaid
%%{init: {'flowchart': {'nodeSpacing': 16, 'rankSpacing': 40, 'padding': 10, 'subGraphTitleMargin': {'top': 8, 'bottom': 30}}}}%%
flowchart TB
  subgraph SG_DESKTOP["Desktop Companion"]
    OMARCHY["internal/omarchy/plugin/<br/>QML bar plugin, installed<br/>by make install-omarchy"]
  end

  subgraph SG_ENTRY["1. Composition Roots"]
    CMD["cmd/&lt;name&gt;<br/>Signal ctx + wiring"]
    CLI["internal/cli<br/>Cobra, --json, 0/1/64"]
    DAEMON["internal/daemon<br/>Lifecycle + systemd"]
    CMD --> CLI
    CLI --> DAEMON
  end

  subgraph SG_ADAPT["2. Adapters"]
    ADAPTER["internal/storage/&lt;engine&gt;<br/>SQL and driver only"]
    API["internal/api<br/>net/http + DTOs"]
  end

  subgraph SG_CORE["3. Leaf Packages"]
    PORT["internal/storage<br/>Store interface"]
    DOMAIN["internal/domain<br/>Pure business rules"]
    PKG["pkg/&lt;pkg&gt;<br/>Version, ErrUsage"]
    UI["internal/ui + web/<br/>SPA //go:embed"]
  end

  OMARCHY -. "probes binary" .-> CLI
  CLI -->|"serve"| API
  DAEMON -->|"hosts"| API
  DAEMON -->|"opens"| ADAPTER

  ADAPTER -->|"implements"| PORT
  API --> PORT
  API --> DOMAIN
  API --> PKG
  API --> UI

  classDef entry fill:#1d4ed8,stroke:#60a5fa,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#4338ca,stroke:#818cf8,color:#f8fafc,stroke-width:1.5px
  classDef domain fill:#047857,stroke:#34d399,color:#f8fafc,stroke-width:1.5px
  classDef neutral fill:#334155,stroke:#94a3b8,color:#f8fafc,stroke-width:1.5px

  class CMD,CLI,DAEMON entry
  class API core
  class DOMAIN,PKG,PORT domain
  class UI,OMARCHY,ADAPTER neutral
```

*Leaf packages import nothing internal, and only composition roots open the storage adapter. Legend: solid = Go import; dotted = runtime call, not an import (the installed plugin's `Service.qml` runs `<name> version`); blue = composition root, indigo = request-handling transport, green = pure core and port, slate = driven or embedded adapter. Omitted: `internal/cli` also imports the storage adapter (to open it in `serve`), `internal/domain`, and `pkg/<pkg>`; `internal/daemon` also imports the `internal/storage` port; `internal/contract` holds only a test that imports no application code.*

The composition root shifts with the capabilities you select:
- **With `--cli`:** `cmd/<name>` only calls `internal/cli`. Its `serve` command (with `--api`) starts `internal/api`, and its `daemon` command (with `--daemon`) runs `internal/daemon`. With `--storage`, `serve` and `internal/daemon` each open the storage adapter themselves.
- **With `--daemon` but no `--cli`:** `cmd/<name>` runs `internal/daemon` directly.
- **With neither:** `cmd/<name>` wires the app itself. With `--api` it starts `internal/api`, opening the adapter first when `--storage` is set. Otherwise it calls `internal/domain` and `pkg/<pkg>`; with `--storage` it also opens and pings the adapter (networked engines only when their DSN environment variable is set).

For the listen address and DSN each shape reads at runtime, see [Evolving Generated Apps: Run the Service Locally](/guide/evolving-apps.md#run-the-service-locally).

## Enforced Boundaries (depguard)

Generated repositories configure `golangci-lint` v2 (`version: "2"`, `default: none`, `gofmt`) with 23 explicitly enabled linters and up to 3 `depguard` rules: 2 in every repository and 1 more with `--storage`. The `faber` repository has 8 rules, including `cmd-layer` (see [Faber CLI Internals: Depguard Rules and Rationale](/architecture/overview.md#depguard-rules-and-rationale)). Generated repositories intentionally omit a `cmd-layer` rule because `cmd/<name>/main.go` is itself the composition root when `--cli` and `--daemon` are not enabled.

| Rule and scope (`files`) | Blocked imports (`deny`) | What it prevents |
|---|---|---|
| `pkg-no-internal`<br>`**/pkg/<pkg>/**` | `<module>/internal` | Keeps public metadata (`Version`, `Commit`) and shared sentinels (`ErrUsage`) dependency-free and safe to import externally. |
| `domain-is-leaf`<br>`**/internal/domain/**` | `<module>/internal/{cli, api, storage, daemon, ui, omarchy}` | Blocks transport, CLI, storage, daemon, UI, and desktop plugin packages from leaking into pure business rules. |
| `<engine>-adapter-boundary`<br>`!$test`, `!**/internal/storage/<engine>/**` | `database/sql` and the engine driver (`modernc.org/sqlite`, `github.com/jackc/pgx/v5`, or `github.com/go-sql-driver/mysql`) | *Only when `--storage` is enabled.* Isolates raw SQL, driver errors, and connection pools inside `internal/storage/<engine>/`. The [capability rule](/reference/audit-and-makefile.md#capability-specific-rules) `cap-<engine>-depguard` checks that `.golangci.yml` still denies the driver. |

Two subtle details matter on real PRs:
- **Composition roots stay driver-free:** `cmd/<name>`, `internal/cli`, and `internal/daemon` may import `internal/storage/<engine>` to call `<engine>.Open(ctx, dsn)` and inject the resulting `storage.Store`, yet `depguard` still blocks them from importing `database/sql` or the raw driver.
- **Test exclusions stay tight:** `_test.go` files relax only `goconst`, `gocyclo`, `gosec`, and `errcheck`. `depguard`, `noctx`, `bodyclose`, `errorlint`, `exhaustive`, `govet`, `revive`, and `staticcheck` remain active across the module (with `<engine>-adapter-boundary` scoped to `!$test`).

## Design Choices and Rationales

Every default in a generated Faber project is an explicit engineering trade-off chosen for low dependency churn, fast deterministic tests, and AI-agent legibility, paired with a clean escape hatch if your workload outgrows it.

| Choice | Why Faber picks it | Known trade-off | Clean escape hatch |
|---|---|---|---|
| **Stdlib `net/http` (`ServeMux` + DTOs)** | Go 1.22+ method/path routing, zero HTTP framework CVE churn, native `http.Handler`/`httptest`, built-in `ReadHeaderTimeout: 5s`, zero framework version drift for AI agents. | No built-in middleware chaining or parameter binding helpers out of the box. | Swap `s.mux` inside `internal/api/server.go` for `go-chi/chi` (still returns `http.Handler` from `Server.Handler()`). |
| **`CGO_ENABLED=0` + pure-Go drivers (`modernc.org/sqlite`, `pgx/v5`, `go-sql-driver/mysql`)** | Single static `-trimpath` binaries that build without a C compiler and run without glibc, trivial cross-compilation, and SQLite `:memory:` tests with zero external services. | `modernc.org/sqlite` is slightly slower than CGO `mattn/go-sqlite3` under extreme write contention; starter SQLite omits WAL/FK PRAGMAs; the `-race` test targets (and so `make ci-fast`) still need cgo and a C compiler on Linux. | Enable WAL/FK PRAGMAs in `sqlite.Open` (see [Evolving Generated Apps: SQLite Starter Omits WAL Mode](/guide/troubleshooting.md#_3-sqlite-starter-omits-wal-mode-and-foreign_keys-on)), switch to `--storage postgres`, or opt into CGO in `Makefile`. |
| **Mechanical `depguard` (`golangci-lint` v2)** | Turns layer drift into a deterministic `make lint` failure before code review, freeing humans from policing imports. | Extra ceremony on small prototypes when translating driver errors or placing multi-port services. | Add `internal/service/` for orchestration or customize rules in `.golangci.yml` while keeping driver isolation intact. |
| **Isolated DTOs (`internal/api/dto.go`)** | External JSON schemas outlive internal domain refactors and block accidental field or secret leaks. | Small boilerplate mapper functions (`to<Entity>Response`) per endpoint. | Keep internal-only CLI diagnostics direct where safe; reserve DTO isolation for external HTTP and versioned APIs. |
| **Zero-TUI Cobra CLI (`--cli`)** | One direct dependency (`cobra`) and no terminal user interface (TUI) framework, a ~5 MB static binary, no terminal color queries (OSC 10/11) that can hang an agent's pseudo-terminal (PTY), JSON error envelopes with `--json`, and exit codes `0`/`1`/`64`. | No interactive TUI menus, arrow-key pickers, or live terminal dashboards. | Add a TUI only behind an opt-in interactive subcommand while preserving `--json` and non-interactive paths. |
| **Embedded `web/` SPA (`internal/ui`)** | Single-binary deployment with zero Node or Nginx runtime in production; `make ci-fast` verifies Go + Vite + Vitest together. | `make build-web` writes into tracked `internal/ui/dist/`; no SSR or starter SPA history fallback. | Add a `DistFS()` history fallback in `internal/api/server.go` or split into a separate frontend deploy if SSR is required. |
| **`COVERAGE_MIN ?= 65` + Anti-Test-Theater** | A modest floor avoids Goodhart's Law under AI agents (getter padding, mock mirrors) while still failing `make test-coverage` when untested code drags the module-wide total below 65%; `-race -shuffle=on` separately detects data races and test-order dependence. | Module-wide 65% can hide an under-tested package if another package is at 95%. | Raise `COVERAGE_MIN` or set `COVERAGE_PKGS` in `Makefile`, and require per-feature `AC-*` boundary tests plus `Fuzz*` targets. |
| **Pinned toolchain (`mise.toml` + `Makefile`)** | After `mise install`, local runs and CI start on the same Go, `golangci-lint`, `govulncheck`, and optional Node versions (CI does not pin npm); without `mise`, only Go is forced, by `GOTOOLCHAIN` in the `Makefile`. `faber check` (`mise-toml`) checks later drift only between the `mise.toml` Go pin and `go.mod`. | `GOTOOLCHAIN` tries to download the pinned Go version if missing locally on offline machines. | Run `mise install` or pre-install the matching Go release. Offline, with a local Go at or above the `go.mod` version, pass the override as a make variable (`make test GOTOOLCHAIN=local`); an exported shell variable is ignored because the `Makefile` sets `export GOTOOLCHAIN :=`. |

### Pure Domain vs Public `pkg/` Package

`pkg/<pkg>` is the narrow, dependency-free external surface for build metadata (`Version()`, `Commit()` stamped via `-ldflags`) and shared CLI sentinel errors (`ErrUsage`). Service-only applications should keep `pkg/<pkg>` tiny rather than placing business models there.

`internal/domain` holds private business entities, invariants, and pure logic (for example, `CheckHealth` takes an injected `now time.Time` for deterministic tests). Notice one deliberate template boundary: `domain.HealthStatus` retains `json:` struct tags so `internal/cli/doctor.go` can serialize diagnostic `doctor --json` output directly, whereas `internal/api/dto.go` maps `domain.HealthStatus` into a separate `api.HealthResponse` struct (adding RFC3339 string formatting and transport-only `storage` state). When adding new domain entities, keep them tag-free and map them through explicit transport DTOs whenever external wire schemas can evolve independently.

### Stdlib `net/http` and Isolated DTOs

`internal/api/server.go` builds directly on Go 1.22+ `http.ServeMux` method and pattern routing (`GET /healthz`, `GET /api/v1/status`), binds via context-aware `net.ListenConfig` (satisfying `noctx`), sets `ReadHeaderTimeout: 5s` against Slowloris attacks (`gosec` G112), and implements graceful context shutdown with a 5-second drain window. Splitting `Handler()`, `Serve(ctx, ln)`, and `Run(ctx)` lets unit tests hit `srv.Handler()` via `httptest` in microseconds while lifecycle tests exercise real ephemeral TCP listeners (`127.0.0.1:0`).

### Pure-Go Storage Engines and `CGO_ENABLED=0`

`Makefile` builds every generated binary with `CGO_ENABLED=0` and `-trimpath`, keeping container images minimal and cross-compilation free of C toolchains. Each `--storage` engine lives exclusively under `internal/storage/<engine>/` and asserts `var _ storage.Store = (*Store)(nil)` at compile time:
- **`sqlite` (`modernc.org/sqlite`):** default when `--storage` is passed without a value. Configures `SetMaxOpenConns(1)` and `PRAGMA busy_timeout = 5000;` so concurrent writes serialize and `:memory:` tests run under `-race` with zero external services.
- **`postgres` (`github.com/jackc/pgx/v5/pgxpool`):** uses native `pgxpool` instead of `database/sql` wrappers, enforces a 5-second default `ConnectTimeout` in `ParseConfig`, keeps `Ping`/`Close` nil-safe, and supports optional live database tests via `<ENV_PREFIX>_TEST_POSTGRES_DSN`. `<ENV_PREFIX>` is the project name upper-cased with `-` replaced by `_`, so `flag-service` reads `FLAG_SERVICE_TEST_POSTGRES_DSN`; unlike `<pkg>`, hyphens become underscores instead of being stripped.
- **`mysql` and `mariadb` (`github.com/go-sql-driver/mysql`):** builds connections through `mysql.NewConnector` + `sql.OpenDB`, forces `ParseTime = true` to avoid `time.Time` scan errors, enforces a 5-second dial timeout, bounds pool settings (`25` max open, `5` max idle, `30m` lifetime), and keeps `internal/storage/mariadb/` distinct so SQL dialects can diverge. Live tests opt in via `<ENV_PREFIX>_TEST_MYSQL_DSN` or `<ENV_PREFIX>_TEST_MARIADB_DSN`.

### Zero-TUI Agent-First CLI

Projects generated with `--cli` inherit the core of the contract in [ADR 0004](/adr/0004-zero-tui-agent-first-cli.md) and [Agent-First CLI Contract](/reference/cli.md#agent-first-cli-contract):
- **Grouped help:** `SETUP` (`doctor`), `CORE` (`serve`, with `--api`), `SERVICE` (`daemon`, with `--daemon`), and `ADDITIONAL` (`version`, `completion`, `help`).
- **No TUI frameworks:** no `bubbletea`, `lipgloss`, or `huh`; `cobra` is the only direct dependency the CLI adds.
- **JSON even on failure:** with `--json` in the arguments, every error, including an unknown command or invalid flag, prints `{ok, error: {code, message, exit_code}}` on `stdout` and nothing on `stderr`; `wantsJSON(args)` makes that decision. Only `doctor` emits JSON on success.
- **Semantic exit codes:** `0`, `1`, and `64` (errors wrapping `<pkg>.ErrUsage`, plus unknown commands).
- **Testable streams:** commands write to injected `io.Writer` streams, so tests run against `bytes.Buffer`.

Unlike `faber` itself, generated CLIs have no error `hint`, no `--dry-run`, and no ANSI styling.

### Embedded `web/` SPA via `internal/ui`

In projects generated with `--web`, the Vite + React + TypeScript SPA lives in `web/` and compiles into `internal/ui/dist` (`emptyOutDir: true` in `web/vite.config.ts`), which `internal/ui/embed.go` embeds via `//go:embed all:dist` and exposes through `ui.DistFS()`:
- **Why `web/` instead of `frontend/`:** follows the common Go community convention (`web/` alongside `cmd/`, `internal/`, and `pkg/`) and keeps 1:1 naming across the flag (`--web`), directory (`web/`), `Makefile` targets (`dev-web`, `build-web`, `test-web`), and `.gitignore` (`web/node_modules/`, `web/dist/`).
- **Single-binary delivery and CI parity:** a starter placeholder `internal/ui/dist/index.html` lets `go test ./...` compile before `npm install`, while `make build` depends on `build-web` and `make ci-fast` executes `test-web build-web` so CI and release binaries embed fresh, tested assets without duplicating commands in `.github/workflows/ci.yml`.

### Embedded Omarchy Plugin and Systemd Daemon

- **`--omarchy` (`internal/omarchy`):** keeps the Quickshell bar plugin (`plugin/{manifest.json, Service.qml, BarWidget.qml}`) in the repository. `internal/omarchy` embeds it via `//go:embed plugin` behind `omarchy.PluginFS()`, which `embed_test.go` verifies. No non-test package imports `internal/omarchy`, so the plugin is not linked into the binary. `make install-omarchy` installs the binary to `$(INSTALLED_BIN)` and copies `internal/omarchy/plugin/*` from the source tree into `$(XDG_CONFIG_HOME)/omarchy/plugins/<plugin-id>/` (default `~/.config`), replacing `@APP_BIN@` with the installed binary path. It then triggers `omarchy-shell shell rescanPlugins` when available.
- **`--daemon` (`internal/daemon` + `packaging/systemd/<name>.service`):** coordinates long-running lifecycle and graceful `SIGINT`/`SIGTERM` shutdown alongside a ready-to-install user systemd unit (`ExecStart=%h/.local/bin/<name>[ daemon]`). `daemon.Config` exposes both `DSN` and an injectable `Store storage.Store` so tests run without starting external databases.

### Pinned Toolchain with `mise.toml`

`mise.toml` pins exact local versions for `go`, `golangci-lint`, and `govulncheck` (plus `node` and `npm` when `--web` is enabled). Two other files repeat those pins:
- **`Makefile`:** forces the Go pin with `export GOTOOLCHAIN :=` and repeats the lint and scanner pins in `GOLANGCI_LINT_VERSION` and `GOVULNCHECK_VERSION` under a `Keep in sync with mise.toml` comment; `make` checks only that those tools are installed, not their versions.
- **`.github/workflows/ci.yml`:** reads Go from `go.mod` (`go-version-file`) and installs the same `golangci-lint`, `govulncheck`, and Node versions explicitly.

`faber check` verifies only part of the Go leg: its `mise-toml` rule fails when the `mise.toml` Go pin disagrees with `go.mod`. Keeping the remaining pins aligned is a review responsibility: the `Makefile` Go pin (`GOTOOLCHAIN`) and the lint, vulnerability-scanner, and Node pins wherever they repeat.

## Generated Testing Baseline

The base and each capability ship a behavioral starter test; Go tests run under `go test -race -shuffle=on`, and the web test runs under Vitest:

| Starter test file | Verified boundary |
|---|---|
| `pkg/<pkg>/version_test.go` *(base)* | Unstamped `Version()` falls back to a non-empty default (`dev`) |
| `internal/domain/health_test.go` *(base)* | Deterministic `CheckHealth` with injected `time.Time` and default fallbacks |
| `internal/contract/docs_test.go` *(base, managed)* | `TestDocsSidebar`, confined via `os.OpenRoot`: no broken link in `docs/_sidebar.md` or a linked directory index, and no orphan `.md` page (body links and anchors are not checked) |
| `internal/cli/cli_test.go` (`--cli`) | In-memory `bytes.Buffer` tests for `version`, grouped `--help`, `doctor --json`, exit `64`, and `cliErrorEnvelope` |
| `internal/api/server_test.go` (`--api`) | `httptest` on `/healthz` and `/api/v1/status`, degraded `503` via `fakeStore`, real ephemeral TCP graceful shutdown |
| `internal/storage/<engine>/store_test.go` (`--storage`) | SQLite `:memory:` + `t.TempDir()` + empty DSN rejection; Postgres/MySQL/MariaDB `ParseConfig`, canceled-context `Open`, nil-safety, and optional `*_TEST_*_DSN` live ping |
| `internal/daemon/daemon_test.go` (`--daemon`) | Context cancellation and clean shutdown (`:memory:` for SQLite; `stubStore{}` for networked engines) |
| `web/src/App.test.tsx` (`--web`) | Vitest suite wired into `make test-web` and `make ci-fast` |
| `internal/omarchy/embed_test.go` (`--omarchy`) | Verifies `manifest.json`, `Service.qml`, and `BarWidget.qml` are embedded and non-empty |

Three practical boundaries to keep in mind for generated repos:
- **`/cmd/` is excluded from coverage:** `make test-coverage` builds `-coverpkg` from `go list ./... | grep -v '/cmd/'` because `main.go` only wires the process together (signals, environment, dependencies, `os.Exit`) and ships without unit tests. The flip side is that logic added to `main.go` escapes the gate, so keep behavior in `internal/` packages where tests reach it.
- **`COVERAGE_MIN ?= 65` is a module-wide sanity floor:** one heavily tested package can mask an under-tested package unless every new feature adds behavioral tests across its real boundaries.
- **Zero starter `Fuzz*` targets:** generated projects wire `make fuzz` (`FUZZ_TIME ?= 15s`), which prints `No Fuzz* targets found.` until you add your first native `Fuzz*` target for parsers, decoders, or untrusted inputs.

For the underlying testing philosophy (Goodhart's Law, the 5-layer pyramid, and the Anti-Test-Theater rule), see [Agentic Verification Pyramid](/overview/sdlc-model.md#agentic-verification-pyramid).

## Greenfield vs Brownfield

Adopting Faber on an existing Go repository does **not** force you to rewrite your packages into `internal/domain` or `internal/api`.

| Dimension | Greenfield (`faber new`) | Brownfield (`faber init`) |
|---|---|---|
| **What `faber` writes** | Full project layout (45 to 76 total files, including the 13 managed harness files and `.faber.json`) | **Only** the 13 managed harness files + `.faber.json` (never edits business code, CI, `.golangci.yml`, `Makefile`, `.gitignore`, or skills outside the `sdlc-*` set) |
| **Package layout required** | Starts with the layered blueprint above; team owns all business code afterward | Any Go module layout with `go.mod` at root (`faber check` never requires `internal/domain` or `internal/api` paths) |
| **`faber check` tolerances** | Audits every base invariant plus enabled capability rules | Accepts custom `depguard` rule names denying the storage driver, accepts `frontend/package.json` alongside `web/package.json`, and accepts legacy `packaging/omarchy/manifest.json` alongside `internal/omarchy/plugin/manifest.json` (see [Audit Rules and Makefile: Capability-Specific Rules](/reference/audit-and-makefile.md#capability-specific-rules)) |

For the complete `faber init` ownership diagram, preflight conflict guarantees, and residual checklist workflow, see [CLI Commands: faber init](/reference/cli.md#faber-init) and [Audit Rules and Makefile](/reference/audit-and-makefile.md). [ADR 0003](/adr/0003-brownfield-init.md) records why adoption is a separate command that installs only the managed harness files.

---

Next: [Evolving Generated Apps](/guide/evolving-apps.md)
