# ADR 0009 — The portal has two owners

- **Status:** Accepted
- **Date:** 2026-12-14

## 1. Context

`faber docs init` created the portal once and left every file to the team. `faber update` never wrote under `docs/`, so a fix to the theme or to a script reached only the portals created after it. Each repository kept the generation of the portal it started with.

One file made a shared rule impossible. `docs/index.html` held what only a team can decide, such as the title, the logo and the repository link, next to what only Faber can keep right: the Docsify and Prism versions, their integrity hashes and the list of scripts. Updating the second part meant rewriting the first.

Faber's own site already treated the theme and the scripts as shipped files. A contract test held them equal to the embedded ones, a guarantee no other repository had.

## 2. Decision

The portal has two owners, divided by path.

| Owner | Files | Written |
|---|---|---|
| The team | `docs/index.html`, the sidebar, the home page, the decision catalog, every Markdown page and every asset of its own | Once, by `faber docs init`, when the file is missing. Never rewritten. |
| Faber | The files directly inside `docs/assets/faber/`: the theme, the loader and the scripts | By `faber docs init`, then by every `faber update`. |

`docs/index.html` loads one script, `docs/assets/faber/portal.js`. That loader carries the versions, the integrity hashes, the list of scripts and the request for the two web fonts, and it reads the team's settings from `docs/index.html`. A setting of the team wins over the shipped one. A team changes the site in `docs/index.html` and in files it loads from there, never in a portal file.

The portal files are [managed files](../../reference/manifest.md#managed-files), the same bytes in every repository. `faber docs init` records them in `.faber.json`. From then on the rules of [ADR 0002](0002-file-ownership.md) apply to them in the same batch as the skills: an untouched file is replaced, an edited one is a conflict that stops the whole update, and `faber check` holds each one to its digest.

Faber owns a portal only where the manifest says so.

- A site the manifest does not record is never written, whatever it keeps at those paths.
- `faber docs init` refuses a `docs/index.html` that is not the file it creates while the manifest records no portal. It compares bytes and never reads the file to guess where it came from.
- `faber docs eject` stops recording the portal and touches no file.

The manifest schema becomes 4 with the same fields. A release that knows only schema 3 then refuses the file and names the upgrade. Left at 3, it would report the portal paths as damage to repair.

## 3. Alternatives considered

| Alternative | Why not |
|---|---|
| Keep the portal as files written once | Every fix stops at the portals that exist. The repositories drift apart, and nobody can say which generation a site runs. |
| A separate `faber docs update` | One job split across two commands. Someone who runs `faber update` expects everything Faber installed to be current. |
| Manage `docs/index.html` too, with a marked region for the team | A merge inside one file. A title or a logo would sit beside text Faber rewrites, and one misplaced edit would be a conflict. |
| Generate `docs/index.html` from settings in `.faber.json` | The manifest would turn into the configuration of a site, and a team would lose plain HTML for what HTML already does. |
| Let the manifest accept a fixed list of portal paths | The code that validates a manifest would need the name of every file any release shipped, because an update still has to remove one that a release retired. One directory is the rule a skill's files already follow. The price is small and known: a manifest edited by hand can name a team's file inside `docs/assets/faber/`, which is one more reason the directory is reserved. |
| Recognize a portal of an earlier release and convert it | It guesses ownership from content. A page that a team edited could be taken for one Faber wrote. |
| Ship a style sheet for the team's overrides | A file that exists only to be edited comes back each time someone deletes it. A team links its own. |

## 4. Consequences

A fix to the theme or to a script reaches every recorded portal with the next `faber update`, and `faber check` in CI shows when someone edited a portal file.

A repository with a recorded portal has nineteen managed files where it had eleven. An edit to one of the eight is a conflict: the team moves it to a file of its own, or [takes the portal back](../../project/documentation.md#take-the-portal-back) and maintains the site alone.

A portal created before this decision stays the team's until the team [hands it over](../../guides/upgrades.md#hand-an-earlier-portal-to-faber). The steps are manual on purpose: they are the moment a team says which of its files Faber may replace.

`docs/assets/faber/` is a reserved name. A team keeps its own files anywhere else under `docs/assets/`, because a later release may ship a file of any name in that directory.

The loader requests the web fonts, so the theme itself asks the network for nothing. A team that may not call Google Fonts sets `portal.fonts` to `false` in `docs/index.html` and keeps a portal that Faber updates. With the request inside the theme, the way out would be to eject the whole portal.

The first page a reader opens waits for the loader to finish its queue of scripts, because a script added by another script does not hold the renderer back. The site still needs JavaScript to show a page. The title, the description, the icon and the social preview stay static HTML in `docs/index.html`.

[ADR Index](./)
