# Your first session

> **Tutorial** · **1 Start** · [2 Specify](../guides/first-feature.md) · [3 Plan](../guides/plan-a-feature.md) · [4 Test and record](../guides/record-evidence.md) · [5 Hand off](../workflow/sessions.md#resume-without-guessing)

In about fifteen minutes you take one small decision from a request to recorded evidence, in an empty directory. You need only [the `faber` binary](installation.md). An agent is optional.

**The example.** A reservation expires at noon. A cleanup job removes expired rows five minutes later. Should checkout still accept the reservation at exactly 12:00:00?

## Start a disposable project

Create an empty directory **outside any existing checkout** and adopt it.

```bash
mkdir faber-lab && cd faber-lab
faber init
```

```text
Faber init · /home/you/faber-lab
Installed 8 skills in .agents/skills/ and the records guide at specs/README.md.
Protected .work/ and created .faber.json.
All 6 checks passed. Faber is ready.
Example: faber spec new expire-stale-reservations --compact
```

That is the whole installation. [Adopt a repository](adoption.md) explains each file.

```text
faber-lab/
├── .agents/skills/    Eight faber-* skills for your agent
├── .faber.json        Version, languages and file hashes
├── .gitignore         One rule that keeps .work/ out of Git
├── .work/             Local scratch space
└── specs/README.md    Where the records of each change live
```

## Create the first record

```bash
faber spec new expire-stale-reservations --compact
```

```text
2026-12/13-expire-stale-reservations
```

The line it prints is the **initiative ID**: the start date and the slug. One initiative is one change, and its records share the directory `specs/2026-12/13-expire-stale-reservations/`. Every command accepts the full ID or just the slug while only one initiative uses it.

`--compact` selects the four-section template, enough for a small change. The examples use the English template. If your environment sets another language, run `faber init --lang en` in the lab.

## See what is missing

```bash
faber spec check expire-stale-reservations
```

```text
specs/2026-12/13-expire-stale-reservations/spec.md · partial sha256:f69fc9c8…
  specs/2026-12/13-expire-stale-reservations/spec.md:7  incomplete  Complete the empty section
  specs/2026-12/13-expire-stale-reservations/spec.md:11  incomplete  Complete FR-01
  specs/2026-12/13-expire-stale-reservations/spec.md:13  incomplete  Complete NFR-01
  specs/2026-12/13-expire-stale-reservations/spec.md:17  incomplete  Complete AC-01
  specs/2026-12/13-expire-stale-reservations/spec.md:19  incomplete  Complete the final section
```

`partial` means the structure is there and the content is not. The command exits 1 until the record is `recognized`, so a script or an agent cannot mistake a draft for a finished spec.

Faber has two kinds of check. Keep them apart.

| Command | Question it answers | Here |
|---|---|---|
| `faber check` | Is the installed workflow intact? | `6 passed, 0 failed` |
| `faber spec check <id>` | Is this record complete and consistent? | `partial` |

Neither one says whether the rule is right. That stays with a person.

**Next:** [2 · Specify the feature](../guides/first-feature.md)
