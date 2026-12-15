---
name: faber-preview
description: Shows an existing spec, with plan progress, evidence and review history, as the snapshot faber preview render writes. Builds a separate mockup when a person wants to compare proposed designs or interactions. Leaves code, specs and docs untouched.
---

# Faber Preview

A preview is disposable HTML under `.work/tmp/previews/`. A snapshot is the preview the CLI writes from the records of a spec. A mockup is the preview you write to show a proposal the records do not hold.

Read the project instructions. Use `faber status` to find a dated ID if needed. Keep previews disposable and local to this checkout. Never read or write `.work/notes/`. Leave product code, tests, `specs/`, `docs/`, branches and commits untouched. Do not start a server.

## Read existing work

When asked to read a spec, follow a plan, inspect evidence or see a review, render the snapshot.

```sh
faber preview render <id-or-slug>
```

Return the printed `file://` URL. To open a particular view, append the requested fragment.

| Request | Fragment |
|---|---|
| Overview | None |
| Read the requirements | `#requirements` |
| Read the research | `#research` |
| Follow the plan | `#plan` |
| Trace a criterion | `#trace` |
| Inspect evidence | `#evidence` |
| Read the review | `#review` |

For example, “show me the plan” means running `faber preview render <id-or-slug>` and returning its URL with `#plan`. Keep the URL encoding intact. The CLI owns `.work/tmp/previews/<YYYY-MM>/<DD-slug>/index.html`. Never edit that file or recreate the snapshot yourself.

Explain that every view includes the **entire spec**, including original Markdown. To refresh it, rerun the command and reload the same URL. A checkbox reports a mark and a verdict applies only to its recorded revision. Neither authorizes work.

If the command fails, report the diagnostic. Use a full ID for an ambiguous slug once the intended spec is clear. A fresh checkout may need `faber work prepare`. Never bypass workspace checks or substitute a mockup for a failed render.

## Compare hypothetical designs

For proposed screens, alternative flows, CLI examples or architecture diagrams, create a separate mockup under `.work/tmp/previews/<slug>/<view>.html`. Keep it outside the dated snapshot directory.

1. Read the source with `faber requirements show <id>` or `faber plan show <id>`. Use a separate turn or delegated context when supported to keep large HTML out of the planning context.
2. Copy `.agents/skills/faber-preview/assets/preview-shell.html` as a file and reuse its design tokens. Keep the `data-faber-preview="non-authoritative"` banner. Replace its placeholder with the actual source path.
3. Show only the states or options that help the person decide. Use the language of the source record. Label simulated data clearly.
4. Keep the file offline with inline CSS, SVG and classic scripts. Avoid modules, remote fonts, external scripts and network calls. When comparing generated images, keep local image references inside `.work/tmp/previews/`.
5. Run `faber preview check .work/tmp/previews/<slug>/<view>.html`. Fix any failures before presenting the mockup. If Git does not ignore `.work/`, stop and report it. Optionally inspect the file in a local browser and keep screenshots under `.work/tmp/screenshots/`.
6. Return the URL printed by the check, describe the options and identify any simulated states. Remind the person to record accepted decisions in `requirements.md` or `plan.md` before approval or regeneration.

## Keep Markdown authoritative

Never promote preview HTML to `specs/` or `docs/`. Implementation must use the recorded decisions and never copy code from a preview or read one as requirements. Workspace cleanup removes the previews.
