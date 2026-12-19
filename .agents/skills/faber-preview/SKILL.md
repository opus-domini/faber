---
name: faber-preview
description: Shows an existing spec, with plan progress, evidence and review history, in the interface faber ui serves on this machine. Builds a separate mockup when a person wants to compare proposed designs or interactions. Leaves code, specs and docs untouched.
---

# Faber Preview

The CLI serves an interface on this machine that lists the specs of the project and shows each one as its records are on disk. A preview is disposable HTML under `.work/tmp/previews/`: a mockup you write to show a proposal the records do not hold.

Read the project instructions. Use the adopted project directory for `<root>`. Resolve `<id>` with `faber -C "<root>" status`. Keep previews disposable and local to this checkout. Never read or write `.work/notes/`. Leave product code, tests, `specs/`, `docs/`, branches and commits untouched. Start only the spec interface described below.

## Read existing work

When asked to read a spec, follow a plan, inspect evidence or see a review, run `faber -C "<root>" ui <id> --port 0`.

It serves until it is interrupted. Start it in the background when you can, wait for the line `Serving the interface at <address>`, and check that the process still runs before you return the address. If you cannot keep it running, give the person the command to run instead. To open a particular view, append its segment to the address.

| Request | Segment |
|---|---|
| Overview | None |
| Read the requirements | `/read/requirements` |
| Read the research | `/read/research` |
| Follow the plan | `/plan` |
| Trace a criterion | `/trace` |
| Inspect evidence | `/evidence` |
| Read the review | `/review` |

For example, “show me the plan” means serving the spec and returning its address followed by `/plan`. Reuse an instance you started only after verifying the checkout. Start from its loopback origin and use `/specs/<id>` followed by the segment. Verify the displayed ID and view before handing off.

Explain that each page reads the records as they are on disk, and that its control reads them again after a change. A checkbox reports a mark and a verdict applies only to its recorded revision. Neither authorizes work. Stop only the server you started for this request, when the person is done with it. An open page reads only from the port of its address, so serve it again on that port.

If the command fails, report the diagnostic. Use a full ID for an ambiguous slug once the intended spec is clear. Never substitute a mockup for the interface.

## Compare hypothetical designs

Before writing under `.work/`, confirm `work-gitignored` passes in `faber -C "<root>" check --json`. Inspect `faber -C "<root>" work prepare --dry-run --json`. An empty `prepared` list on success means ready. If paths are missing, run `faber -C "<root>" work prepare --json` only for authorized paths. Stop workspace writes on failure or missing authority. Leave existing files and ignore rules intact. Never read or write `.work/notes/`. Read-only analysis can continue in memory.

After preparation, use a separate file for each proposed screen or flow under `.work/tmp/previews/<slug>/<view>.html`.

1. Read the source with `faber -C "<root>" requirements show <id>` or `faber -C "<root>" plan show <id>`. Use a separate turn or delegated context when supported to keep large HTML out of the planning context.
2. Copy `.agents/skills/faber-preview/assets/preview-shell.html` as a file and reuse its design tokens. Keep the `data-faber-preview="non-authoritative"` banner. Replace its placeholder with the actual source path.
3. Show only the states or options that help the person decide. Use the language of the source record. Label simulated data clearly.
4. Keep the file offline with inline CSS, SVG and classic scripts. Avoid modules, remote fonts, external scripts and network calls. When comparing generated images, keep local image references inside `.work/tmp/previews/`.
5. Run `faber -C "<root>" preview check .work/tmp/previews/<slug>/<view>.html --json`. Fix any failures before presenting the mockup. If Git does not ignore `.work/`, stop and report it. Verify the source path in the visible banner and exercise interactions offline in a local browser when available. Report any verification gap and keep screenshots under `.work/tmp/screenshots/`.
6. Return the `url` from the check, describe the options and identify any simulated states. Remind the person to record accepted decisions in `requirements.md` or `plan.md` before approval or regeneration.

## Keep Markdown authoritative

Never promote preview HTML to `specs/` or `docs/`. Implementation must use the recorded decisions and never copy code from a preview or read one as requirements. Workspace cleanup removes the previews.
