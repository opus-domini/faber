# Your first session

> **Tutorial** · **1 Start** · [2 Requirements](../guides/first-feature.md) · [3 Plan](../guides/plan-a-feature.md) · [4 Test and record](../guides/record-evidence.md) · [5 Hand off](../workflow/sessions.md#resume-without-guessing)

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
Hint: Try `faber spec new expire-stale-reservations --compact`
```

That is the whole installation. [Adopt a repository](adoption.md) explains each file.

```text
faber-lab/
├── .agents/skills/    Eight faber-* skills for your agent
├── .faber.json        Version, languages and file hashes
├── .gitignore         One rule that keeps .work/ out of Git
├── .work/             Local scratch space
└── specs/README.md    Where each change keeps its records
```

## Create the first spec

`--compact` selects the four-section template. The examples use English. If the project uses a different language, set `faber config set --lang en` in the lab **before** creating a spec. Changing the setting leaves existing text untouched.

```bash
faber spec new expire-stale-reservations --compact
```

```text
2026-12/13-expire-stale-reservations
```

The **spec ID** combines the start date and slug. The example starts on December 13, 2026, so its records share `specs/2026-12/13-expire-stale-reservations/`. Keep the actual ID printed in your terminal. Every command also takes the slug alone while it is unique.

## See what is missing

```bash
faber requirements check expire-stale-reservations
```

```text
Faber requirements check · 2026-12/13-expire-stale-reservations
  requirements.md  partial  sha256:0039d0c2…
    L10  incomplete  Complete this line, or remove it
    L12  incomplete  Complete G-01
    L14  incomplete  Complete NG-01
    L18  incomplete  Complete FR-01
    L22  incomplete  Complete AC-01
    L23  incomplete  Complete the Given step
    L24  incomplete  Complete the When step
    L25  incomplete  Complete the Then step
    L29  incomplete  Complete the area of IMP-01
    L29  incomplete  Complete IMP-01
    L31  incomplete  Complete RISK-01
    L32  incomplete  Complete Mitigation text
```

`partial` means the structure is there and the content is not. The command exits 1 until the record is `recognized`, so a script or an agent cannot mistake a draft for finished requirements.

Faber has two kinds of check. Keep them apart.

| Command | Question it answers | Here |
|---|---|---|
| `faber check` | Is the installed workflow intact? | `6 passed, 0 failed` |
| `faber requirements check <id>` | Is this record complete and consistent? | `partial` |

A recognized draft can still await approval. The owner decides whether the rule is right, and the lab [records that decision with `faber approve` in step 2](../guides/first-feature.md#approve-the-scope).

## Watch the records change

To follow along, open a second terminal in the lab directory and run `faber ui expire-stale-reservations`. Open the printed address. The draft opens in **Read**. **Plan** unlocks when the plan passes its check. **Review** needs at least one evaluation.

Leave the tab open while you work through the tutorial. By default the UI checks for changes every 30 seconds while visible. Choose **Read again** to refresh sooner. After the test, [compare the two criteria in Trace](../guides/spec-ui.md#check-the-reservation-rule). Stop the server with Ctrl+C.

**Next:** [2 · Write the requirements](../guides/first-feature.md)
