# Application architecture

A customer asks, “Why does the CLI say a flag is active when the API says it expired?” Look for the place where each decides what **active** means. If the answer is two places, start there.

The [starter](/guide/project-blueprint.md) gives you a running service with diagnostics. This chapter designs the first business feature. Faber leaves the choice of business packages to the team.

[Build the working example](/guide/first-feature.md) to follow along with real HTTP, CLI and SQLite code.

## Organize by the decision

Give the rule a name that makes sense to a teammate discussing the product. In a flag service, `flags` is a useful name. A package called `services` tells the reader little about what will change when the expiry policy changes.

```text
internal/
  flags/           decides whether a flag is active
  api/             translates HTTP requests and responses
  cli/             parses arguments, prints results, wires the service
  storage/sqlite/  understands rows, SQL and driver errors
```

Keep the rule and its tests together. Pass the observation time as a value. The same instant must yield the same answer through either transport.

```go
type Flag struct {
    Enabled   bool
    ExpiresAt *time.Time
}

func (f Flag) Active(now time.Time) bool {
    return f.Enabled && (f.ExpiresAt == nil || now.Before(*f.ExpiresAt))
}
```

The strict comparison is a product choice. At exactly the expiration instant the flag is off. A disabled flag stays off even with a future expiration. A missing expiration leaves the enabled state in control. No timer, database connection or HTTP server is needed to check those cases.

## Draw two different arrows

At runtime the application asks SQLite for a record. At compile time the SQLite adapter imports the package that defines the record. The direction matters when a driver changes.

```mermaid
flowchart TD
  W["Composition in the CLI"]:::entry --> A["HTTP handler"]:::edge
  W --> S["SQLite adapter"]:::edge
  W --> F["flags<br/>Evaluate, Flag, Reader"]:::core
  A --> F
  S -->|"returns flags.Flag"| F
  F -.->|"runtime call through Reader"| S
  S --> DB["SQL driver"]:::edge
  classDef entry fill:#1d4ed8,stroke:#60a5fa,color:#f8fafc
  classDef edge fill:#4338ca,stroke:#818cf8,color:#f8fafc
  classDef core fill:#047857,stroke:#34d399,color:#f8fafc
```

Solid arrows show imports. The dashed arrow shows a call on a value supplied by the composition code. This is the useful part of ports and adapters for this example.

The code that **needs a lookup** can declare its contract in `internal/flags`.

```go
type Reader interface {
    Find(ctx context.Context, key string) (Flag, error)
}
```

One concrete connection can satisfy several small interfaces. The HTTP health endpoint needs a ping. The flag evaluator needs a lookup. The caller that opens a connection owns its lifetime. Adding a query should leave the health double alone.

Start with a function if you already have the record in memory. Introduce `Reader` only when a caller needs to fetch one. Translate a missing row into a meaningful error in the adapter. Leave HTTP status codes, JSON and CLI exit codes at the edges.

## Protect a new package

A new directory does not inherit another package's lint rules. Add a rule under `linters.settings.depguard.rules` using your module path. For this example, a rule like this catches a dependency on the adapter even if no SQL driver is imported directly.

```yaml
flags-boundary:
  files:
    - "**/internal/flags/**"
  deny:
    - pkg: example.com/flag-service/internal/storage
      desc: the caller supplies a flags.Reader
    - pkg: example.com/flag-service/internal/api
      desc: HTTP belongs at the edge
    - pkg: example.com/flag-service/internal/cli
      desc: the CLI calls flags
    - pkg: net/http
      desc: keep HTTP out of flag decisions
    - pkg: github.com/spf13/cobra
      desc: keep command parsing at the edge
    - pkg: database/sql
      desc: the adapter translates rows
```

In a disposable copy, introduce a valid use of `http.MethodGet` in `flags`. Run `make lint` and look for **the file, import and specific rule**. A compilation error from an import cycle would tell you nothing about this check. Remove the violation and rerun the gate. `faber check` inspects repository structure. It does not analyze the full import graph or prove that a rule is pure.

## When the shape should differ

- A CLI that transforms a local string may need only one function and a focused test.
- An existing project may group its packages under `internal/domain/`. Protect the actual paths and keep working.
- When a second domain appears, [review the direction of change](/application/evolution.md) before introducing a coordinator.

Read [the architecture decision](/adr/0008-application-boundaries.md) for rejected alternatives, or [Faber CLI internals](/architecture/overview.md) to see how this repository protects its own packages.
