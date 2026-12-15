# ADR 0011 — Render a spec as one offline snapshot

- **Status:** Superseded by 0012
- **Date:** 2026-12-15

## 1. Context

A reader following a long plan needs to see which checks remain open, why a validation was reopened and what a reviewer actually evaluated. These facts live in separate Markdown passages. A new mockup for each reading can change how they are counted or which passages appear connected. A project may have no documentation site.

## 2. Decision

Keep `faber status` as the terminal and JSON query. Add `faber preview render <id-or-slug>` to read the same inspection as a snapshot: one HTML file that works offline. This extends the whole-spec access described in [ADR 0008](0008-one-word-per-record.md). The four record names and commands stay intact.

Each inspection retains the bytes it hashed. The renderer uses those bytes for reading, diagnostics and links. Only explicit validation references and item lists in recorded events create associations. A verdict belongs to one evaluation of one revision. Neither a mark nor an evaluation authorizes an action, as established in [ADR 0005](0005-executable-engineering-workflow.md).

The binary supplies the reader, styles and script. Record markup is inert. The snapshot needs no nearby files or network. Publish atomically at a stable, dated address under `.work/tmp/previews/`, following [ADR 0003](0003-records-and-workspace.md) and [ADR 0004](0004-verified-adoption.md).

A preview is disposable HTML under `.work/tmp/previews/`. The snapshot is the preview Faber writes from records. A mockup is the preview a person or an agent writes to show a proposal the records do not hold. It stays a separate file, and `faber preview check` verifies either one.

## 3. Alternatives considered

| Alternative | Reason to decline |
|---|---|
| Ask an agent to lay out every existing spec | Reading an unchanged record would depend on a new interpretation every time. |
| Add the view to the documentation portal | The portal is optional. It also publishes material the team intends to share, while a plan can contain private working evidence. |
| Serve a repository catalog | A running process and a browsing scope across multiple specs add lifecycle and access decisions a single reading does not need. |

## 4. Consequences

Every fragment exposes the same complete file. A reader must check its contents before sharing. Rendering again and reloading shows later changes. The timestamp records generation time. Each digest identifies one file, with no guarantee that concurrent edits to several files happened together.

The binary carries additional presentation assets. Browser tests must exercise an isolated copy with the network disabled. A malformed record keeps its source and diagnostics. The view omits totals and relationships it cannot establish.

[ADR Index](./)
