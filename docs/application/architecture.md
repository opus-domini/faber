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

**Who imports whom?** Follow the solid arrows to the packages Go needs at compile time. The CLI wires the HTTP handler to a SQLite store. All three packages import `flags`.

**Who calls whom?** Read the sequence from top to bottom. During a lookup, `Evaluate` calls `Find` through the supplied `Reader`. The adapter returns a `Flag`. The evaluator checks whether it is active. For the `always` fixture in the [example service](/guide/first-feature.md), it returns `true`.

<div class="mermaid-pair">

```mermaid
flowchart TB
  accTitle: Go imports
  accDescr: The CLI imports the API, SQLite and flags. Both the API and SQLite depend on flags. The flags package imports neither of them.
  CLI("<b>cli</b><br/>Wire the service"):::entry
  API("api"):::action
  SQL("storage/sqlite"):::data
  F("<b>flags</b><br/>Flag · Reader · Evaluate"):::core
  CLI --> API
  CLI --> F
  CLI --> SQL
  API --> F
  SQL --> F
  classDef entry fill:#123650,stroke:#58bff2,color:#f8fafc,stroke-width:1.5px
  classDef action fill:#302d60,stroke:#a6a1ff,color:#f8fafc,stroke-width:1.5px
  classDef core fill:#10433f,stroke:#3dd9ae,color:#f8fafc,stroke-width:1.5px
  classDef data fill:#243448,stroke:#9baec7,color:#f8fafc,stroke-width:1.5px
```

```mermaid
sequenceDiagram
  accTitle: One lookup
  accDescr: The HTTP handler calls Evaluate. The evaluator asks the SQLite store to find a flag through Reader and returns the decision to the handler.
  participant A as Handler
  participant F as flags
  participant S as SQLite
  A->>F: Evaluate
  F->>S: Find
  S-->>F: Flag
  F-->>A: true
```

</div>

Changing the SQL driver affects the adapter. Changing the expiry policy affects `flags`. The interface between them lets you test each change on its own.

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
