# Generated App Blueprint

When you run `faber new`, Faber scaffolds a composable Go application with Ports and Adapters boundaries enforced mechanically by `depguard`, static `CGO_ENABLED=0` builds, and a pre-wired testing and CI baseline. This guide covers the architecture of **generated applications** (for Faber's own CLI binary internals, see [Faber CLI Internals](/architecture/overview.md)).

## Layers and Capabilities

Every generated repository starts from a 44-file base Golden Path (`30` project files, `13` canonical managed harness files, and `.faber.json`) and composes up to 6 optional capabilities without generating dead packages for features you did not ask for.

Two capabilities imply their runtime prerequisite automatically:
- `--web` auto-enables `--api` because the HTTP server serves the embedded `internal/ui` bundle.
- `--omarchy` auto-enables `--cli` because `internal/omarchy/plugin/Service.qml` probes `[appBin, "version"]`.

| Flag | Files added | Generated paths | Auto-implies and direct `go.mod` deps |
|---|---|---|---|
| *(base)* | `44` (`30` + `13` harness + `.faber.json`) | `cmd/<name>/main.go`, `pkg/<pkg>/{version,version_test}.go`, `internal/domain/{health,health_test}.go`, `internal/contract/docs_test.go`, `scripts/go-test-nonempty.sh`, `specs/README.md`, `.agents/skills/sdlc-*/` (8 skills, 10 files), `docs/` (Docsify + ADR 0001), `go.mod`, `mise.toml`, `.golangci.yml`, `Makefile`, `.github/workflows/ci.yml`, `AGENTS.md`, `README.md`, `LICENSE`, `.editorconfig`, `.gitignore`, `.faber.json` | Zero third-party Go deps. Pins Go `1.27.4`, `golangci-lint` `2.15.0`, and `govulncheck` `1.10.0`. |
| `--cli` | `+6` | `internal/cli/{cli,help,version,doctor,completion,cli_test}.go` | `github.com/spf13/cobra v1.10.2` |
| `--api` | `+3` | `internal/api/{dto,server,server_test}.go` | Zero extra Go deps (stdlib `net/http`) |
| `--storage [engine]` | `+3` | `internal/storage/store.go` (port) + `internal/storage/<engine>/{store,store_test}.go` (`sqlite` default when value omitted, `postgres`, `mysql`, `mariadb`) | `sqlite`: `modernc.org/sqlite v1.63.0`; `postgres`: `github.com/jackc/pgx/v5 v5.11.0`; `mysql`/`mariadb`: `github.com/go-sql-driver/mysql v1.9.3` |
| `--web` | `+11` (`+3` if `--api` omitted) | `internal/ui/{embed.go,dist/index.html}`, `web/{package.json,tsconfig.json,vite.config.ts,vitest.config.ts,index.html,.gitignore,src/{main.tsx,App.tsx,App.test.tsx}}` | Auto-enables `--api`. Pins Node `26.14.0` + npm `12.2.3` in `mise.toml` (and Node `26.14.0` in `ci.yml`); React `19.2`, Vite `7`, Vitest `4`, TypeScript `5.9` in `web/package.json`. |
| `--daemon` | `+3` | `internal/daemon/{daemon,daemon_test}.go`, `packaging/systemd/<name>.service` | Zero extra Go deps |
| `--omarchy` | `+5` (`+6` if `--cli` omitted) | `internal/omarchy/{embed,embed_test}.go`, `internal/omarchy/plugin/{manifest.json,Service.qml,BarWidget.qml}` | Auto-enables `--cli`. Zero extra Go deps. |

Verified file counts: `44` files for base, `56` files for `--cli --api --storage`, and `75` files with all 6 capabilities enabled.

### Package Layers and Composition Roots

Dependencies flow inward from composition roots (`cmd/<name>`, `internal/cli`, `internal/daemon`) and transport adapters (`internal/api`) toward the pure leaf core (`internal/domain`, `pkg/<pkg>`) and persistence port (`internal/storage`). Concrete database adapters (`internal/storage/<engine>`) implement `storage.Store` and are opened only at composition roots:

```mermaid
%%{init: {'flowchart': {'nodeSpacing': 16, 'rankSpacing': 40, 'padding': 10, 'subGraphTitleMargin': {'top': 8, 'bottom': 14}}}}%%
flowchart TB
  subgraph SG_ENTRY["1. Composition Roots"]
    CMD["cmd/&lt;name&gt;<br/>Signal ctx + wiring"]
    CLI["internal/cli<br/>Cobra, --json, 0/1/64"]
    DAEMON["internal/daemon<br/>Lifecycle + systemd"]
    CMD --> CLI
    CLI --> DAEMON
  end

  subgraph SG_ADAPT["2. Transport and Adapters"]
    API["internal/api<br/>net/http + DTOs"]
    ADAPTER["internal/storage/&lt;engine&gt;<br/>SQL and driver only"]
    OMARCHY["internal/omarchy<br/>QML bar plugin"]
  end

  subgraph SG_CORE["3. Core, Port, and UI"]
    PORT["internal/storage<br/>Store interface"]
    DOMAIN["internal/domain<br/>Pure leaf"]
    PKG["pkg/&lt;pkg&gt;<br/>Version, ErrUsage"]
    UI["internal/ui + web/<br/>SPA //go:embed"]
  end

  CLI -->|"serve"| API
  DAEMON -->|"hosts"| API
  CLI -. "opens" .-> ADAPTER
  DAEMON -. "opens" .-> ADAPTER
  CLI -. "probed by" .-> OMARCHY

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

*Primary cross-layer edges shown: `internal/cli` also imports `internal/domain` and `pkg/<pkg>`, `internal/storage` references `internal/domain` types as features grow, and when `--cli` and `--daemon` are omitted, `cmd/<name>/main.go` acts directly as the composition root (opening `internal/storage/<engine>` and wiring `internal/api` or calling `internal/domain` and `pkg/<pkg>`). Out of band, `internal/contract/docs_test.go` verifies `docs/_sidebar.md` integrity without importing application code. Legend: blue = entrypoint/composition root, indigo = HTTP transport, green = pure core/port, slate = driven/embedded adapter.*

## Enforced Boundaries (depguard)

Generated repositories configure `golangci-lint` v2 (`version: "2"`, `default: none`, `gofmt`) with **23 explicitly enabled linters** and **2 base + 1 storage `depguard` rules**. Unlike Faber's own CLI repository (which enforces 8 CLI-specific rules including `cmd-layer`; see [Faber CLI Internals](/architecture/overview.md)), generated apps intentionally omit a `cmd-layer` rule because `cmd/<name>/main.go` serves directly as the composition root when `--cli` and `--daemon` are not enabled.

| Rule | Scope (`files`) | Blocked imports (`deny`) | What it prevents |
|---|---|---|---|
| `pkg-no-internal` | `**/pkg/<pkg>/**` | `<module>/internal` | Keeps public metadata (`Version`, `Commit`) and shared sentinels (`ErrUsage`) dependency-free and safe to import externally. |
| `domain-is-leaf` | `**/internal/domain/**` | `<module>/internal/{cli,api,storage,daemon,ui,omarchy}` | Blocks transport, CLI, storage, daemon, UI, and desktop plugin packages from leaking into pure business rules. |
| `<engine>-adapter-boundary` *(when `--storage` enabled)* | `!$test`, `!**/internal/storage/<engine>/**` | `database/sql` and the engine driver (`modernc.org/sqlite`, `github.com/jackc/pgx/v5`, or `github.com/go-sql-driver/mysql`) | Isolates raw SQL, driver errors, and connection pools inside `internal/storage/<engine>/`. Audited by `faber check` rule `cap-<engine>-depguard`. |

Two subtle details matter on real PRs:
- **Composition roots stay driver-free:** `cmd/<name>`, `internal/cli`, and `internal/daemon` may import `internal/storage/<engine>` to call `<engine>.Open(ctx, dsn)` and inject the resulting `storage.Store`, yet `depguard` still blocks them from importing `database/sql` or the raw driver.
- **Test exclusions stay tight:** `_test.go` files relax only `goconst`, `gocyclo`, `gosec`, and `errcheck`. `depguard`, `noctx`, `bodyclose`, `errorlint`, `exhaustive`, `govet`, `revive`, and `staticcheck` remain active across the module (with `<engine>-adapter-boundary` scoped to `!$test`).

## Design Choices and Rationales

Every default in a generated Faber project is an explicit engineering trade-off chosen for low dependency churn, fast deterministic tests, and AI-agent legibility, paired with a clean escape hatch if your workload outgrows it.

| Choice | Why Faber picks it | Known trade-off | Clean escape hatch |
|---|---|---|---|
| **Stdlib `net/http` (`ServeMux` + DTOs)** | Go 1.22+ method/path routing, zero HTTP framework CVE churn, native `http.Handler`/`httptest`, built-in `ReadHeaderTimeout: 5s`, zero framework version drift for AI agents. | No built-in middleware chaining or parameter binding helpers out of the box. | Swap `s.mux` inside `internal/api/server.go` for `go-chi/chi` (still returns `http.Handler` from `Server.Handler()`). |
| **`CGO_ENABLED=0` + pure-Go drivers (`modernc.org/sqlite`, `pgx/v5`, `go-sql-driver/mysql`)** | Single static `-trimpath` binaries with zero C compiler/glibc runtime, trivial cross-compilation, sub-millisecond SQLite `:memory:` `-race` tests. | `modernc.org/sqlite` is slightly slower than CGO `mattn/go-sqlite3` under extreme write contention; starter SQLite omits WAL/FK PRAGMAs. | Enable WAL/FK PRAGMAs in `sqlite.Open` (see [Evolving Generated Apps](/guide/evolving-apps.md)), switch to `--storage postgres`, or opt into CGO in `Makefile`. |
| **Mechanical `depguard` (`golangci-lint` v2)** | Turns layer drift into a deterministic compile/lint failure before code review, freeing humans from policing imports. | Extra ceremony on small prototypes when translating driver errors or placing multi-port services. | Add `internal/service/` for orchestration or customize rules in `.golangci.yml` while keeping driver isolation intact. |
| **Isolated DTOs (`internal/api/dto.go`)** | External JSON schemas outlive internal domain refactors and block accidental field or secret leaks. | Small boilerplate mapper functions (`to<Entity>Response`) per endpoint. | Keep internal-only CLI diagnostics direct where safe; reserve DTO isolation for external HTTP and versioned APIs. |
| **Zero-TUI Cobra CLI (`--cli`)** | 1 direct dependency (`cobra`), ~6 MB static binary, zero OSC 10/11 PTY hangs, guaranteed `--json` error envelopes, semantic exit codes `0`/`1`/`64`. | No interactive TUI menus, arrow-key pickers, or live terminal dashboards. | Add a TUI strictly behind an opt-in interactive subcommand while preserving `--json` and non-interactive paths. |
| **Embedded `web/` SPA (`internal/ui`)** | Single-binary deployment with zero Node or Nginx runtime in production; `make ci-fast` verifies Go + Vite + Vitest together. | `make build-web` writes into tracked `internal/ui/dist/`; no SSR or starter SPA history fallback. | Add a `DistFS()` history fallback in `internal/api/server.go` or split into a separate frontend deploy if SSR is required. |
| **`COVERAGE_MIN ?= 65` + Anti-Test-Theater** | Avoids Goodhart's Law under AI agents (getter padding, mock mirrors) while blocking untested packages via `-race -shuffle=on` and boundary tests. | Module-wide 65% can hide an under-tested package if another package is at 95%. | Raise `COVERAGE_MIN` or set `COVERAGE_PKGS` in `Makefile`, and require per-feature `AC-*` boundary tests plus `Fuzz*` targets. |
| **Pinned toolchain (`mise.toml` + `Makefile`)** | Eliminates local-vs-CI tool skew across `go`, `golangci-lint`, `govulncheck`, and optional `node`/`npm`. | `GOTOOLCHAIN` tries to download the pinned Go version if missing locally on offline machines. | Run `mise install`, pre-install the matching Go release, or override `GOTOOLCHAIN=local` in air-gapped environments. |

### Pure Domain vs Public `pkg/<pkg>`

`pkg/<pkg>` (where `<pkg>` strips hyphens from the project name, so `flag-service` yields `pkg/flagservice`) is the narrow, dependency-free external surface for build metadata (`Version()`, `Commit()` stamped via `-ldflags`) and shared CLI sentinel errors (`ErrUsage`). Service-only applications should keep `pkg/<pkg>` tiny rather than placing business models there.

`internal/domain` holds private business entities, invariants, and pure logic (for example, `CheckHealth` takes an injected `now time.Time` for deterministic tests). Notice one deliberate template boundary: `domain.HealthStatus` retains `json:` struct tags so `internal/cli/doctor.go` can serialize diagnostic `doctor --json` output directly, whereas `internal/api/dto.go` maps `domain.HealthStatus` into a separate `api.HealthResponse` struct (adding RFC3339 string formatting and transport-only `storage` state). When adding new domain entities, keep them tag-free and map them through explicit transport DTOs whenever external wire schemas can evolve independently.

### Stdlib `net/http` and Isolated DTOs

`internal/api/server.go` builds directly on Go 1.22+ `http.ServeMux` method and pattern routing (`GET /healthz`, `GET /api/v1/status`), binds via context-aware `net.ListenConfig` (satisfying `noctx`), sets `ReadHeaderTimeout: 5s` against Slowloris attacks (`gosec` G112), and implements graceful context shutdown with a 5-second drain window. Splitting `Handler()`, `Serve(ctx, ln)`, and `Run(ctx)` lets unit tests hit `srv.Handler()` via `httptest` in microseconds while lifecycle tests exercise real ephemeral TCP listeners (`127.0.0.1:0`).

### Pure-Go Storage Engines and `CGO_ENABLED=0`

`Makefile` builds every generated binary with `CGO_ENABLED=0` and `-trimpath`, keeping container images minimal and cross-compilation free of C toolchains. Each `--storage` engine lives exclusively under `internal/storage/<engine>/` and asserts `var _ storage.Store = (*Store)(nil)` at compile time:
- **`sqlite` (`modernc.org/sqlite`):** default when `--storage` is passed without a value. Configures `SetMaxOpenConns(1)` and `PRAGMA busy_timeout = 5000;` so concurrent writes serialize cleanly and `:memory:` tests run under `-race` with zero external services.
- **`postgres` (`github.com/jackc/pgx/v5/pgxpool`):** uses native `pgxpool` instead of `database/sql` wrappers, enforces a 5-second default `ConnectTimeout` in `ParseConfig`, keeps `Ping`/`Close` nil-safe, and supports optional live database tests via `<PREFIX>_TEST_POSTGRES_DSN`.
- **`mysql` and `mariadb` (`github.com/go-sql-driver/mysql`):** builds connections through `mysql.NewConnector` + `sql.OpenDB`, forces `ParseTime = true` to avoid `time.Time` scan errors, enforces a 5-second dial timeout, bounds pool settings (`25` max open, `5` max idle, `30m` lifetime), and keeps `internal/storage/mariadb/` distinct so SQL dialects can diverge cleanly. Live tests opt in via `<PREFIX>_TEST_MYSQL_DSN` or `<PREFIX>_TEST_MARIADB_DSN`.

### Zero-TUI Agent-First CLI

Projects generated with `--cli` inherit the exact contract documented in [ADR 0004](/adr/0004-zero-tui-agent-first-cli.md) and [Agent-First CLI Contract](/reference/cli.md#agent-first-cli-contract): grouped Cobra commands (`SETUP`, `CORE` for `serve`, `SERVICE` for `daemon`, `ADDITIONAL` for `version`/`completion`/`help`), zero TUI frameworks (`bubbletea`/`lipgloss`/`huh`), `wantsJSON(args)` error wrapping so even invalid flags or unknown commands emit valid JSON on `stdout` with empty `stderr`, semantic exit codes (`0`, `1`, `64` via `<pkg>.ErrUsage`), and injectable `io.Writer` streams for fast `bytes.Buffer` tests.

### Embedded `web/` SPA via `internal/ui`

In projects generated with `--web`, the Vite + React + TypeScript SPA lives in `web/` and compiles into `internal/ui/dist` (`emptyOutDir: true` in `web/vite.config.ts`), which `internal/ui/embed.go` embeds via `//go:embed all:dist` and exposes through `ui.DistFS()`:
- **Why `web/` instead of `frontend/`:** follows standard Go repository layout (`web/` alongside `cmd/`, `internal/`, and `pkg/`) and keeps 1:1 naming across the flag (`--web`), directory (`web/`), `Makefile` targets (`dev-web`, `build-web`, `test-web`), and `.gitignore` (`web/node_modules/`, `web/dist/`).
- **Single-binary delivery and CI parity:** a starter placeholder `internal/ui/dist/index.html` lets `go test ./...` compile before `npm install`, while `make build` depends on `build-web` and `make ci-fast` executes `test-web build-web` so CI and release binaries embed fresh, tested assets without duplicating commands in `.github/workflows/ci.yml`.

### Embedded Omarchy Plugin and Systemd Daemon

- **`--omarchy` (`internal/omarchy`):** embeds `plugin/{manifest.json,Service.qml,BarWidget.qml}` via `//go:embed plugin` so desktop integration ships inside the same repository and binary. `make install-omarchy` installs the binary to `$(INSTALLED_BIN)`, replaces `@APP_BIN@` in the plugin files under `~/.config/omarchy/plugins/<plugin-id>/`, and triggers `omarchy-shell shell rescanPlugins` when available.
- **`--daemon` (`internal/daemon` + `packaging/systemd/<name>.service`):** coordinates long-running lifecycle and graceful `SIGINT`/`SIGTERM` shutdown alongside a ready-to-install user systemd unit (`ExecStart=%h/.local/bin/<name>[ daemon]`). `daemon.Config` exposes both `DSN` and an injectable `Store storage.Store` so tests run cleanly without starting external databases.

### Pinned Toolchain with `mise.toml`

`mise.toml` pins exact local versions for `go`, `golangci-lint`, and `govulncheck` (plus `node` and `npm` when `--web` is enabled), aligned with `Makefile` (`GOTOOLCHAIN`, `GOLANGCI_LINT_VERSION`, `GOVULNCHECK_VERSION`) and `.github/workflows/ci.yml` (`go-version-file: go.mod`). `faber check` enforces alignment via the `mise-toml` rule so humans, agents, and CI run the same toolchain.

## Generated Testing Baseline

Every generated layer ships with a concrete behavioral starter test running under `go test -race -shuffle=on`:

| Layer / Capability | Starter test file | Verified boundary |
|---|---|---|
| `pkg/<pkg>` *(base)* | `pkg/<pkg>/version_test.go` | Default `Version()` non-empty and `Commit()` accessible |
| `internal/domain` *(base)* | `internal/domain/health_test.go` | Deterministic `CheckHealth` with injected `time.Time` and default fallbacks |
| `internal/contract` *(base, managed)* | `internal/contract/docs_test.go` | `TestDocsSidebar` confined via `os.OpenRoot`, zero broken links or orphan `.md` pages |
| `internal/cli` (`--cli`) | `internal/cli/cli_test.go` | In-memory `bytes.Buffer` tests for `version`, grouped `--help`, `doctor --json`, exit `64`, and `cliErrorEnvelope` |
| `internal/api` (`--api`) | `internal/api/server_test.go` | `httptest` on `/healthz` and `/api/v1/status`, degraded `503` via `fakeStore`, real ephemeral TCP graceful shutdown |
| `internal/storage/<engine>` (`--storage`) | `internal/storage/<engine>/store_test.go` | SQLite `:memory:` + `t.TempDir()` + empty DSN rejection; Postgres/MySQL/MariaDB `ParseConfig`, canceled-context `Open`, nil-safety, and optional `*_TEST_*_DSN` live ping |
| `internal/daemon` (`--daemon`) | `internal/daemon/daemon_test.go` | Context cancellation and clean shutdown (`:memory:` for SQLite; `stubStore{}` for networked engines) |
| `web/` (`--web`) | `web/src/App.test.tsx` | Vitest suite wired into `make test-web` and `make ci-fast` |
| `internal/omarchy` (`--omarchy`) | `internal/omarchy/embed_test.go` | Verifies `manifest.json`, `Service.qml`, and `BarWidget.qml` are embedded and non-empty |

Three practical boundaries to keep in mind for generated repos:
- **`/cmd/` is excluded from coverage:** `make test-coverage` builds `-coverpkg` using `go list ./... | grep -v '/cmd/'` so thin signal-handling entrypoints stay thin rather than pulling business logic into `main.go`.
- **`COVERAGE_MIN ?= 65` is a module-wide sanity floor:** one heavily tested package can mask an under-tested package unless every new feature adds behavioral tests across its real boundaries.
- **Zero starter `Fuzz*` targets:** generated projects wire `make fuzz` (`FUZZ_TIME ?= 15s`), which prints `No Fuzz* targets found.` until you add your first native `Fuzz*` target for parsers, decoders, or untrusted inputs.

For the underlying testing philosophy (Goodhart's Law, the 5-layer pyramid, and the Anti-Test-Theater rule), see [Agentic Verification Pyramid](/overview/sdlc-model.md#agentic-verification-pyramid).

## Greenfield vs Brownfield

Adopting Faber on an existing Go repository does **not** force you to rewrite your packages into `internal/domain` or `internal/api`.

| Dimension | Greenfield (`faber new`) | Brownfield (`faber init`) |
|---|---|---|
| **What Faber writes** | Full project layout (44 to 75 total files, including the 13 managed harness files and `.faber.json`) | **Only** the 13 managed harness files + `.faber.json` (never edits Go code, CI, `.golangci.yml`, `Makefile`, `.gitignore`, or legacy skills) |
| **Package layout required** | Starts with the layered blueprint above; team owns 100% of business code afterward | Any Go module layout with `go.mod` at root (`faber check` never requires `internal/domain` or `internal/api` paths) |
| **`faber check` tolerances** | Audits all 14 base invariants plus enabled capability rules | Accepts custom `depguard` rule names denying the storage driver, accepts `frontend/package.json` alongside `web/package.json`, and accepts legacy `packaging/omarchy/manifest.json` alongside `internal/omarchy/plugin/manifest.json` |

For the complete `faber init` ownership diagram, preflight conflict guarantees, and residual checklist workflow, see [CLI Commands: faber init](/reference/cli.md#faber-init) and [Audit Rules and Makefile](/reference/audit-and-makefile.md).

---

Next: [Evolving Generated Apps](/guide/evolving-apps.md)
