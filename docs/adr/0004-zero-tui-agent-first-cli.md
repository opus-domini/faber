# ADR 0004: Zero-TUI Agent-First CLI (Zero-Dep ANSI & Stdlib Wizard)

- **Status:** Accepted
- **Date:** 2026-12-06

## 1. Context

The `faber` CLI executes focused, sub-second commands (`new`, `init`, `check`, `update`, `doctor`, `version`, `completion`) designed for both human terminals and automated CI or AI agent sessions. While evaluating ergonomic improvements for textual output and the `faber new` wizard, adopting the `charmbracelet` TUI stack (`bubbletea`, `lipgloss`, and `huh`) was considered.

Technical evaluation uncovered four structural risks incompatible with `faber`'s design goals:

1. **Supply-chain expansion and binary bloat:** `go.mod` maintains 1 direct dependency (`github.com/spf13/cobra`) and 2 indirect modules, yielding a ~6 MB static `CGO_ENABLED=0` binary. As documented in [ADR 0002](/adr/0002-managed-manifest-and-updates.md), even a TOML parser was rejected to protect this minimal surface. Adding `bubbletea` + `lipgloss` + `huh` would pull dozens of transitive modules (`charmbracelet/x/*`, `termenv`, `rivo/uniseg`, `golang.org/x/{sys,term,text}`), expanding `govulncheck` alerts, build time, and API churn merely to style short output and run an occasional wizard.
2. **Scrollback loss from alt-screen UIs:** `faber check`, `faber init`, `faber update`, and `faber doctor` print `hint:`, paths, and next steps that engineers copy from scrollback or pipe (`faber check | grep FAIL`). Alt-screen interfaces erase terminal scrollback on exit, and spinners pollute redirected logs.
3. **PTY traps inside AI agent harnesses:** agent runners routinely allocate pseudo-TTYs (`ModeCharDevice != 0`). `termenv`/`lipgloss`-based libraries enter raw mode and send OSC 10/11 background-color queries that can hang or leak escape sequences (`^[]11;rgb:...`) into captured output. In addition, launching a wizard automatically whenever `faber new <name>` ran without capability flags surprised both humans and agents expecting a plain base project.
4. **Testability regression:** existing CLI tests (`internal/cli/cli_test.go`) exercise the wizard and every command in milliseconds using `strings.NewReader` and `bytes.Buffer`, with zero flaky terminal snapshot harnesses.

## 2. Decision

Reject `bubbletea`, `lipgloss`, and `huh` (keeping zero new dependencies in `go.mod`) and adopt minimalist pure-stdlib ergonomics aligned with the Agent-First contract:

- **Zero-dep ANSI styling (`internal/cli/style.go`):** compact helper with zero OSC 10/11 probes and zero alt-screen, enabled solely when `stdout` is a TTY, `!asJSON`, `NO_COLOR == ""`, `CLICOLOR != "0"`, and `TERM != "dumb"`. Highlights operational labels (`PASS`, `FAIL`, `WARN`, `conflict`, `TODO`, and `hint:`) for fast human scanning while emitting deterministic plain text in pipes, CI, and `--json`.
- **Strict PTY guards on `faber new` (`shouldRunWizard`):** requires **both** `stdin` and `stdout` to be TTYs, `TERM != "dumb"`, and none of `CI=true`, `FABER_NON_INTERACTIVE=1`, `--non-interactive`, or `--json`. Passing `<name>` (`faber new my-app`) **never** auto-launches the wizard; interactive mode opens only when `faber new` runs with zero arguments in a valid TTY or when `--interactive` is passed explicitly.
- **Hardened stdlib wizard (`internal/cli/new.go`):** preserves in-memory testable `bufio.Scanner` I/O while adding inline validation with retry loops (up to 3 attempts on invalid input instead of aborting with exit `64`), a BCP-47 language prompt, two-step numeric storage selection (`Include storage adapter? (y/N)` keeping `none`, then numbered `1) sqlite [default]` through `4) mariadb`, accepting `1-4` or engine name), explicit capability implication hints (`--web` implies `--api`; `--omarchy` implies `--cli`), and final confirmation (`Proceed? (Y/n)`) before writing to disk.
- **Contract propagation to generated `--cli` projects:** `internal/templates/assets/cli/cli.go.tmpl` inherits `wantsJSON` and `cliErrorEnvelope`, ensuring valid JSON on `stdout` even on error (`0`, `1`, `64`) in CLIs scaffolded by `faber`.

## 3. Alternatives Considered

- **Full `bubbletea` + `lipgloss` + `huh` stack:** provides rich interactive widgets but introduces dozens of transitive dependencies, OSC 10/11 PTY hang risks in agent runners, scrollback loss, and heavier test maintenance.
- **Inline-only `huh` (without alt-screen):** mitigates scrollback loss yet still pulls `bubbletea`/`lipgloss`/`termenv` transitively and inherits the same supply-chain and PTY blast radius for a single form. Worth revisiting only if genuinely complex interactive workflows (such as visual 3-way conflict resolution) are needed in the future.
- **100% monochrome plain-text output:** removes all styling code but makes scanning failures (`FAIL`, `conflict`, `WARN`) slower across long `faber check` and `faber init` reports in human terminals.

## 4. Consequences

- **Positive:** `go.mod` retains 1 direct dependency and a ~6 MB static binary; zero OSC 10/11 hangs or unexpected wizard triggers on `faber new <name>`; crisp human readability with native `NO_COLOR` support; fast deterministic in-memory unit tests; generated `--cli` repos inherit the exact same `--json` contract.
- **Trade-offs:** the wizard uses linear numbered prompts rather than arrow-key checkboxes, prioritizing PTY safety, pipe/test ergonomics, and a minimal dependency footprint.

---

Back to [ADR Index](/adr/) | Related: [CLI Commands](/reference/cli.md), [Architecture and Boundaries](/architecture/overview.md)
