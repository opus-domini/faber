# shellcheck shell=bash disable=SC2016,SC2154
# The synthetic specs of scripts/test-ui.sh, written into "$project", which the caller sets.
# Sourced, never run. Backticks in single quotes are Markdown.

# requirements <id> <title> <criteria>: compact requirements with that many criteria.
requirements() {
	local id="$1" title="$2" n="$3" dir="$project/specs/$1"
	mkdir -p "$dir"
	{
		printf '<!-- faber:requirements v7 en -->\n# Requirements — %s\n\n' "$title"
		printf -- '- **Track** standard (compact)\n- **Status** pending\n\n'
		printf '## 1. Problem and Scope (Including Out of Scope)\n\n%s, read in a browser.\n\n' "$title"
		printf '## 2. Requirements (FR / NFR)\n\n- FR-01: Show %s.\n\n- NFR-01: Answer in one second.\n\n' "$title"
		printf '## 3. Acceptance Criteria\n\n'
		for i in $(seq 1 "$n"); do printf -- '- AC-%02d (FR-01, NFR-01): Criterion %d of %s holds.\n  - When I open the list\n  - Then I see the expected order within one second.\n' "$i" "$i" "$title"; done
		printf '\n## 4. Impacts and Risks (Code, Docs, and Open Questions)\n\n- No impacts: This exercise keeps the interface.\n'
	} >"$dir/requirements.md"
}

# plan_head <id> <title>: the sections of a plan before its milestones.
plan_head() {
	printf '<!-- faber:plan v8 en -->\n# Implementation plan — %s\n\n' "$2"
	printf -- '- **Requirements** [requirements.md](requirements.md)\n- **Status** pending\n\n'
	printf '## 1. Summary and Goal\n\nDone.\n\n## 2. Decisions and Boundaries\n\nNone.\n\n'
	printf '## 3. Strategy and Order\n\nIn order.\n\n## 4. Milestones\n\n'
}

# Publish one reviewed fixture operation from stdin, keeping the reviewed
# bytes outside the served project. Check that only the selected file changes.
fixture_edit() {
	local id="$1" kind="$2" grant="$3" path="specs/$1/$2.md" scope reference receipt status=0
	local -a editor=(bin/faber -C "$project" "$kind" edit "$id")
	printf -v scope '{"origin":"UI fixture","role":"%s","destination":"%s","required":[%s],"exclude":["create"]}' "$kind" "$path" "$grant"
	"${editor[@]}" --input - --scope "$scope" --dry-run --json >"$work/fixture.json"
	reference="$(python3 - "$work/fixture.json" "$project" "$path" <<'PY'
import json, pathlib, sys
preview = json.loads(pathlib.Path(sys.argv[1]).read_bytes())
record, = preview["proposal"]["files"]
if record["path"] != sys.argv[3] or record["before"].encode() != (pathlib.Path(sys.argv[2]) / sys.argv[3]).read_bytes():
    raise SystemExit("Unexpected fixture proposal")
print(preview["review"])
PY
)"
	receipt="$("${editor[@]}" --from - --review "$reference" --json <"$work/fixture.json")" || status=$?
	bin/faber -C "$project" "$kind" reconcile "$id" --from - --review "$reference" \
		--writer-status "$status" --receipt "$receipt" --json <"$work/fixture.json" >/dev/null
}

# digest <id> <kind>: the digest of the record as it is now.
digest() {
	bin/faber -C "$project" status "$1" --json | python3 -c 'import json,sys;print(json.load(sys.stdin)["records"][sys.argv[1]]["digest"])' "$2"
}

# Approve both records. The plan names the digest that the requirements have
# after their own approval.
start_execution() {
	local id="$1" now
	local -a approve=(bin/faber -C "$project" approve "$id" --by "Fixture owner" --source "UI fixture")
	now="$(digest "$id" requirements)"
	"${approve[@]}" --expect "$now" >/dev/null
	now="$(digest "$id" requirements)"
	"${approve[@]}" --requirements "$now" --expect "$(digest "$id" plan)" >/dev/null
	bin/faber -C "$project" execution new "$id" >/dev/null
}

# event <id> <title> (<operation> <items> <text>)...: one entry of evidence, written
# through the same guarded batches the UI will read. The items are separated by commas.
event() {
	local id="$1" now
	shift
	now="$(digest "$id" execution)"
	python3 - "$@" <<'PY' | bin/faber -C "$project" execution record "$id" --expect "$now" --input - >/dev/null
import json, sys
title, *rest = sys.argv[1:]
batch = [{"op": "title", "text": title}]
for op, ids, text in zip(*[iter(rest)] * 3, strict=True):
    batch.append({"op": op, **({"ids": ids.split(",")} if ids else {}), **({"text": text} if text else {})})
json.dump(batch, sys.stdout)
PY
}

# evaluation <id>: one evaluation of the review, from the operations on stdin. It is written
# through the same command that a reviewer runs, on the project as it is now.
evaluation() {
	local id="$1" facts
	[ -f "$project/specs/$id/review.md" ] || bin/faber -C "$project" review new "$id" >/dev/null
	facts="$(bin/faber -C "$project" status "$id" --summary --json)"
	bin/faber -C "$project" review record "$id" --expect "$(jq -r .records.review.digest <<<"$facts")" \
		--read "$(jq -r .project <<<"$facts")" --input - >/dev/null
}

# The spec of AC-11 and AC-14: 9 of 12 items marked, and a review whose first evaluation
# approves and whose second asks for changes with two findings open and one criterion
# failing. Its title takes two lines in the bar of a phone.
busy_orders() {
	local id=2026-12/15-check-busy-orders title="Check busy orders before the evening rush"
	requirements "$id" "$title" 3
	{
		plan_head "$id" "$title"
		cat <<'MD'
### M01: Count the busy orders

#### M01 Tasks

- M01.TASK01: Count the orders.
- M01.TASK02: Name the busy ones.

#### M01 Validations

- M01.VAL01 (AC-01): Run `TestCount`.
- M01.VAL02 (AC-02): Run `TestBusy`.

#### M01 Closure criteria

- M01.CLOSE01: Run the fast checks.

### M02: Show them

#### M02 Tasks

- M02.TASK01: Draw the list.
- M02.TASK02: Draw the counts.
- M02.TASK03: Draw the filter.
- M02.TASK04: Draw the empty list.

#### M02 Validations

- M02.VAL01 (AC-03): Run `TestList`.
- M02.VAL02 (AC-02): Run `TestBusyAgain`.

#### M02 Closure criteria

- M02.CLOSE01: Run the fast checks.

## 5. Final Validation

### Local

- FINAL01: Verify all criteria against the final revision.
MD
	} >"$project/specs/$id/plan.md"
	start_execution "$id"
	event "$id" 'The busy orders are counted' 'done' M01.TASK01,M01.TASK02 '' pass M01.VAL01,M01.VAL02,M01.CLOSE01 '`make ci-fast` passed.'
	event "$id" 'The list, the counts and the filter are drawn' 'done' M02.TASK01,M02.TASK02,M02.TASK03 '' pass M02.VAL01 '`TestList` passed.'
	evaluation "$id" <<'JSON'
[{"op":"title","text":"The count of the busy orders holds"},{"op":"verdict","text":"APPROVED"},
 {"op":"limit","text":"Nobody counted the orders of a whole week."},
 {"op":"pass","ids":["AC-01"],"text":"`TestCount` passed."},
 {"op":"pass","ids":["AC-02"],"text":"`TestBusy` passed."},
 {"op":"pass","ids":["AC-03"],"text":"`TestList` passed."},
 {"op":"checks","text":"I ran the three tests."}]
JSON
	evaluation "$id" <<'JSON'
[{"op":"title","text":"On CI a busy order is counted twice"},{"op":"verdict","text":"CHANGES_REQUESTED"},
 {"op":"limit","text":"The empty list was not read, because it is not drawn yet."},
 {"op":"text","text":"The list is right on the laptop and wrong on the runner."},
 {"op":"finding","ids":["REV-001"],"severity":"MAJOR","title":"A busy order is counted twice","where":"`orders/count.go:41`","text":"The count reads the orders twice.","fix":"Read them once."},
 {"op":"finding","ids":["REV-002"],"severity":"MINOR","title":"Name the count `busy`","where":"`orders/count.go:12`","text":"A clearer name.","fix":"Rename it."},
 {"op":"pass","ids":["AC-01"],"text":"`TestCount` passed on CI."},
 {"op":"fail","ids":["AC-02"],"findings":["REV-001"],"text":"A busy order is counted twice."},
 {"op":"carry","ids":["AC-03"],"text":"The list did not change."},
 {"op":"checks","text":"I ran the suite on the runner."}]
JSON
}

# The dense plan of AC-17 and AC-24: 19 milestones, and M07 with nine tasks, six
# validations and four closure checks. In M07 the fifth and the seventh tasks and the last
# three validations are open, the fifth task and the second validation were reopened, and
# the closure checks wait for them.
dense_plan() {
	local id=2026-12/11-dense-plan i t
	requirements "$id" "Dense plan" 6
	{
		plan_head "$id" "Dense plan"
		for i in $(seq -w 1 19); do
			if [ "$i" = 07 ]; then
				printf '### M07: Count every seat of the evening\n\n#### M07 Tasks\n\n'
				for t in 1 2 3 4 5 6 7 8 9; do
					printf -- '- M07.TASK%02d: Count the seats of row %d, then name the ones held for the evening.\n' "$t" "$t"
				done
				printf '\n#### M07 Validations\n\n'
				for t in 1 2 3 4 5 6; do
					printf -- '- M07.VAL%02d (AC-%02d): Run `TestRow%d` and read the count of row %d.\n' "$t" "$t" "$t" "$t"
				done
				printf '\n#### M07 Closure criteria\n\n'
				for t in 1 2 3 4; do
					printf -- '- M07.CLOSE%02d: Close check %d of the evening count.\n' "$t" "$t"
				done
				printf '\n'
			else
				printf '### M%s: Step %s of the dense plan\n\n' "$i" "$i"
				printf -- '#### M%s Tasks\n\n- M%s.TASK01: Do step %s.\n\n#### M%s Validations\n\n- M%s.VAL01 (AC-01): Check step %s.\n\n#### M%s Closure criteria\n\n- M%s.CLOSE01: Close step %s.\n\n' "$i" "$i" "$i" "$i" "$i" "$i" "$i" "$i" "$i"
			fi
		done
		cat <<'MD'
## 5. Final Validation

### Local

- FINAL01: Verify all criteria against the final revision.
MD
	} >"$project/specs/$id/plan.md"
	start_execution "$id"
	for i in $(seq -w 1 19); do
		if [ "$i" != 07 ]; then
			event "$id" "Step $i holds" 'done' "M$i.TASK01" '' pass "M$i.VAL01,M$i.CLOSE01" "Step $i passed."
		fi
	done
	event "$id" 'Eight rows are counted' 'done' M07.TASK01,M07.TASK02,M07.TASK03,M07.TASK04,M07.TASK05,M07.TASK06,M07.TASK08,M07.TASK09 '' pass M07.VAL03 '`make check` passed.'
	event "$id" 'The fifth row counts a seat twice' reopen M07.TASK05 'The fifth row counts a seat twice when it is held and released in the same minute, so the count is wrong.'
	event "$id" 'The first two rows match the floor plan' pass M07.VAL01,M07.VAL02 'TestRow1 and TestRow2 passed: the count of row 1 and the count of row 2 match the seats the floor plan lists, held seats included, and a seat released in the same minute counts once. The floor plan of the terrace was read as well, and its three rows match. The run took 0.4 s on the laptop of the lab.'
	event "$id" 'The second row is one short on CI' reopen M07.VAL02 'TestRow2 failed on CI: the runner sits in another time zone, so a seat held at 23:59 counted for the next evening and the count of row 2 was one short.'
	event "$id" 'The count reads the time zone of the restaurant' pass M07.VAL02 'TestRow2 passed on CI after the count read the time zone of the restaurant: the count of row 2 matches the floor plan on the runner and on the laptop, and a seat held at 23:59 counts for its own evening. The run took 0.5 s on the runner and 0.4 s on the laptop of the lab.'
	evaluation "$id" <<'JSON'
[{"op":"title","text":"Every row counts its seats once"},{"op":"verdict","text":"APPROVED"},
 {"op":"pass","ids":["AC-01","AC-02","AC-03","AC-04","AC-05","AC-06"],"text":"`TestRow1` to `TestRow6` passed on CI."},
 {"op":"checks","text":"I ran the tests of the six rows."}]
JSON
}

# waitlist_evaluations: the operations of the five evaluations, one array per line. The
# first judges each of the 23 criteria on its own line, and the others carry what did not
# change. The titles of the findings have every length.
waitlist_evaluations() {
	python3 - <<'PY'
import json

criteria = [f"AC-{n:02d}" for n in range(1, 24)]
number = lambda finding: int(finding[4:])
rev = lambda first, last: [f"REV-{n:03d}" for n in range(first, last + 1)]


def finding(id, first):
    n = number(id)
    title = f"The call of party {n} waits"
    if n % 3 == 0:
        title += " for the table, then for the waiter, then for the host to read the list"
    severity = "MAJOR" if id == first else "SUGGESTION" if n % 4 == 0 else "MINOR"
    text = f"Party {n} is called after the table is free. The host reads the list again before calling, so the call waits."
    return {"op": "finding", "ids": [id], "severity": severity, "title": title, "where": f"`waitlist/call.go:{n}`", "text": text, "fix": "Call the party at once."}


def evaluation(title, verdict, raised=(), resolved=(), kept=(), judged=None):
    ops = [{"op": "title", "text": title}, {"op": "verdict", "text": verdict}]
    ops += [finding(id, raised[0]) for id in raised]
    ops += [{"op": "resolve", "ids": [id], "text": f"Party {number(id)} is called at once."} for id in resolved]
    ops += [{"op": "open", "ids": [id], "text": "The call still waits for the host."} for id in kept]
    if judged is None:
        judged = [{"op": "pass", "ids": [id], "text": f"`TestWaitlist{id[3:]}` passed."} for id in criteria]
    ops += judged
    left = [id for id in criteria if not any(id in op["ids"] for op in judged)]
    if left:
        ops.append({"op": "carry", "ids": left, "text": "The code behind these criteria did not change."})
    print(json.dumps(ops + [{"op": "checks", "text": "I ran the suite of the waitlist."}]))


hold = {"op": "pass", "ids": ["AC-08"], "text": "`TestHold` and `TestHoldAgain` passed."}
phone = "The waitlist passed at 1440 and 360 px, but at 360 px choosing a party moves the focus out of the screen, so the reader of a phone loses the place."
evaluation("A party held twice is called twice", "CHANGES_REQUESTED", raised=rev(1, 2))
evaluation("Each party is called once", "APPROVED", resolved=rev(1, 2), judged=[hold])
evaluation("The call of sixteen parties waits for the host", "CHANGES_REQUESTED", raised=rev(3, 18), judged=[hold])
evaluation("Fourteen calls are immediate, and a phone loses the place", "CHANGES_REQUESTED", raised=rev(19, 21), resolved=rev(3, 16), kept=rev(17, 18),
           judged=[{"op": "fail", "ids": ["AC-13"], "findings": ["REV-019"], "text": phone}, hold])
evaluation("Every party is called at once", "APPROVED", resolved=rev(17, 21), judged=[hold, {"op": "pass", "ids": ["AC-13"], "text": "`TestWaitlist13` passed at 360 px."}])
PY
}

# The spec of AC-18, AC-19 and AC-20, after the shapes of two real ones. AC-08 is declared
# by two validations, and the second alone was reopened: its three entries are a
# pass, the reopening and a pass again. The evidence holds two reopenings, a limit and one
# observation. Of five evaluations,
# the first asks for changes with AC-08 passing, the third leaves sixteen findings open, and
# the fourth leaves five open, resolves fourteen and fails AC-13 alone.
evening_waitlist() {
	local id=2026-12/10-evening-waitlist i others="" operations
	requirements "$id" "Seat the evening waitlist" 23
	for i in $(seq 3 23); do
		[ "$i" = 8 ] || others+="$(printf 'AC-%02d, ' "$i")"
	done
	{
		plan_head "$id" "Seat the evening waitlist"
		cat <<MD
### M01: Hold the waitlist

#### M01 Tasks

- M01.TASK01: Keep the parties of the waitlist in the order they came.

#### M01 Validations

- M01.VAL01 (AC-01): Run \`TestOrder\`.
- M01.VAL02 (AC-08): Run \`TestHold\` and read the held parties.

#### M01 Closure criteria

- M01.CLOSE01: Run the fast checks.

### M02: Call the next party

#### M02 Tasks

- M02.TASK01: Call the next party when a table is free.

#### M02 Validations

- M02.VAL01 (AC-02): Run \`TestCall\`.
- M02.VAL02 (AC-08): Run \`TestHoldAgain\` on CI.

#### M02 Closure criteria

- M02.CLOSE01: Run the fast checks.

### M03: Let a party leave

#### M03 Tasks

- M03.TASK01: Drop a party that leaves.

#### M03 Validations

- M03.VAL01 (${others%, }): Run the suite of the waitlist.

#### M03 Closure criteria

- M03.CLOSE01: Run the fast checks.

## 5. Final Validation

### Local

- FINAL01: Verify all criteria against the final revision.
MD
	} >"$project/specs/$id/plan.md"
	start_execution "$id"
	event "$id" 'The waitlist keeps the order of arrival' 'done' M01.TASK01 '' pass M01.VAL01,M01.VAL02,M01.CLOSE01 '`make ci-fast` passed and `TestHold` read the held parties.'
	event "$id" 'The next party is called' 'done' M02.TASK01 '' pass M02.VAL01,M02.VAL02,M02.CLOSE01 '`TestCall` and `TestHoldAgain` passed on the laptop.' limit M02.VAL02 'one restaurant.'
	event "$id" 'A party held twice is called twice' reopen M02.VAL02 'TestHoldAgain failed on CI: a party held twice was called twice, once for each hold.'
	event "$id" 'A hold reads the party a single time' pass M02.VAL02,M02.CLOSE01 '`TestHoldAgain` passed on CI.'
	event "$id" 'A party that leaves is dropped' 'done' M03.TASK01 '' pass M03.VAL01,M03.CLOSE01 'The suite of the waitlist passed.'
	event "$id" 'A party that leaves stays on the list' reopen M03.TASK01,M03.VAL01 'A party that leaves stays on the list until the evening ends.'
	event "$id" 'A party that leaves is dropped at once' 'done' M03.TASK01 '' pass M03.VAL01,M03.CLOSE01 'The suite of the waitlist passed.'
	event "$id" 'The final validation ran by hand' observe FINAL 'The final validation ran by hand on the floor of the restaurant, with the waitlist of a Friday.'
	while IFS= read -r operations; do
		evaluation "$id" <<<"$operations"
	done < <(waitlist_evaluations)
}

# A spec at the length of a real one, for the desk at every width: a title of two lines,
# criteria of several sentences, a table whose cells hold long paths, items that write
# long code spans and one that holds a list of fifteen tests, entries of several lines and
# findings with long titles, a long passage and a long decision.
long_evening() {
	local id=2026-12/08-long-evening n dir
	dir="$project/specs/$id"
	mkdir -p "$dir"
	{
		printf '<!-- faber:requirements v7 en -->\n# Requirements — Book every table of a long evening, from the first call of the host to the last bill of the bar\n\n'
		printf -- '- **Track** standard (compact)\n- **Status** pending\n\n'
		cat <<'MD'
## 1. Problem and Scope (Including Out of Scope)

The booking of an evening is written in `internal/booking/evening/tables/assign.go:118` and read again by the host at every call, so a party that waits sees its place move when another one leaves. The tables and the place where each one writes its seats:

| Table | Where its seats are written | Seats | Held | Watched by |
| :--- | :--- | ---: | ---: | :--- |
| Terrace | `internal/booking/evening/floor/terrace/plan.go:42`, with a `sha384` hash | 12 | 4 | nothing |
| Window | `internal/booking/evening/floor/window.go:7` | 6 | 2 | the host, every evening |
| Bar | `internal/booking/evening/floor/bar.go:19` and `internal/booking/evening/floor/bar_test.go:88` | 8 | 0 | nothing |

Out of scope: the menu, the kitchen and the bill itself.

## 2. Requirements (FR / NFR)

- FR-01: Assign each party the first free table that holds it, in the order the parties came, and never move a party that is already seated.

- NFR-01: Answer the host in under one second with forty parties on the list.

## 3. Acceptance Criteria

- AC-01 (FR-01, NFR-01): Keep the waitlist in order
  - Given an evening with forty parties on the waitlist and the three tables of the floor plan
  - When `TestAssignKeepsTheOrderOfTheWaitlistAcrossTheWholeEvening` runs with `-race -shuffle=on`
  - Then every party is seated in the order it came
  - And a party that leaves frees its table at once
  - But the order the host reads never changes between two calls

- AC-02 (FR-01, NFR-01): Keep every seated party in place
  - Constraint: A party already seated is never moved: `TestAssignNeverMovesASeatedParty` seats twelve parties, frees the terrace twice and checks that the twelve keep their tables.

- AC-03 (FR-01, NFR-01): Report the floor plan
  - Constraint: The terrace, the window and the bar each write their seats in one place, `internal/booking/evening/floor/`, and a change of the floor plan changes the count the host reads in the same minute.

- AC-04 (FR-01, NFR-01): Answer within one second
  - Constraint: The response time must stay below one second.

  #### Scenario Outline: Check the time on each machine

  - Given forty parties on the waitlist
  - When the host asks for a table on the `<machine>`
  - Then the answer arrives in under one second

  ##### Examples:

  | machine    |
  | ---------- |
  | lab laptop |
  | CI runner  |

- AC-05 (NFR-01): Refuse a second hold
  - Constraint: A party held twice is called once, and its second hold is refused with a message that names the first.

- AC-06 (NFR-01): Close the evening
  - Constraint: The last bill of the bar closes the evening, and the waitlist starts empty the next day.

## 4. Impacts and Risks (Code, Docs, and Open Questions)

- IMP-01: The host reads the waitlist on a tablet, so the order must not move under a finger.
MD
	} >"$dir/requirements.md"
	# Keep the approved inputs and their execution pins intact in every reading.
	if [ "${1:-}" = navigation ]; then
		python3 - "$dir/requirements.md" <<'PY'
import pathlib, sys
file = pathlib.Path(sys.argv[1])
text = file.read_text().replace("## 2. Requirements", "```mermaid\nflowchart LR\nA --> B\n```\n\n## 2. Requirements")
text = text.replace("The response time must stay below one second.", "The [Plan](plan.md) sets a limit of one second.")
# Leave enough lines after the criterion to align it in both modes.
text += "".join(f"\nRisk {i} for the waitlist.\n" for i in range(1, 21))
file.write_text(text)
PY
	elif [ "${1:-}" = diagrams ]; then
		cat >>"$dir/requirements.md" <<'MD'

```mermaid
flowchart LR
    W["Waiting<br/>for a table"] --> S[Seated]
    click S "https://example.invalid/table"
```

```mermaid
not a diagram <img src="https://example.invalid/pixel">
```

~~~mermaid
sequenceDiagram
    Host->>Party: Your table is ready
~~~

```text
flowchart LR
    A --> B
```
MD
	fi
	{
		plan_head "$id" "Book every table of a long evening" | sed \
			-e 's/^None\.$/### Boundaries\n\n- **`internal\/booking\/evening\/tables`** — Keeps the order of arrival, and holds one table for each party.\n- **Host** — Reads the order and calls each party./' \
			-e 's/^In order\.$/- **Branch** `long-evening`, from `main`\n\nIn order.\n\n### Open risks\n\n- A slow floor plan can delay the first call./'
		cat <<'MD'
### M01: Assign every table of the evening, from the terrace to the bar, in the order the parties came

- **Delivers** A table for each party of the evening, in the order the host reads.

#### M01 Tasks

- M01.TASK01: Assign parties in arrival order.

  In `internal/booking/evening/tables`, add `AssignInOrder`, `Party.Arrival`, the end line of a booking and `Summarize`: one pass over the waitlist that keeps the order of arrival, never moves a party that is already seated and frees the table of a party that leaves at once. The pass, in order:
  - read the floor plan once for the evening;
  - read the waitlist in the order the parties came;
  - drop each party that left since the last call;
  - free the table of each party it dropped;
  - keep each party that is seated at its table;
  - find, for the next party, the first free table that holds it;
  - hold that table for the party until the host calls it;
  - refuse a second hold, naming the first;
  - count the seats of each table and the held ones;
  - write the order the host reads;
  - answer the host;
  - wait for the next call.
- M01.TASK02: Write the tests.
  - `TestAssignKeepsTheOrderOfArrival`, with forty parties;
  - `TestAssignNeverMovesASeatedParty`, which frees the terrace twice;
  - `TestAssignFreesTheTableOfAPartyThatLeaves`;
  - `TestAssignRefusesASecondHold`, whose message names the first;
  - `TestAssignReadsTheFloorPlanOnce`;
  - `TestAssignAnswersInUnderOneSecond`, on the laptop and on CI;
  - `TestSummarizeCountsTheSeatsOfEachTable`;
  - `TestSummarizeKeepsTheHeldSeats`;
  - `TestTerraceWritesItsSeatsInOnePlace`;
  - `TestWindowWritesItsSeatsInOnePlace`;
  - `TestBarWritesItsSeatsInOnePlace`;
  - `TestTheLastBillClosesTheEvening`;
  - `TestTheNextDayStartsEmpty`;
  - `FuzzWaitlist`, which reads any order of arrivals and leaves;
  - `FuzzFloorPlan`, which reads any floor plan the host can write.

#### M01 Validations

- M01.VAL01 (AC-01, AC-02): Run `TestAssignKeepsTheOrderOfTheWaitlistAcrossTheWholeEvening` and `TestAssignNeverMovesASeatedParty` with `-race -shuffle=on`, and read the order of the forty parties against the waitlist the host wrote by hand.
- M01.VAL02 (AC-03): Change the floor plan of the terrace and read the count the host sees in the same minute.

#### M01 Closure criteria

- M01.CLOSE01: Run the fast checks.

### M02: Close the evening at the last bill

#### M02 Tasks

- M02.TASK01: Close the evening when the bar writes its last bill, and start the next day with an empty waitlist.

#### M02 Validations

- M02.VAL01 (AC-04, AC-05, AC-06): Run `TestAssignAnswersInUnderOneSecond`, `TestAssignRefusesASecondHold` and `TestTheLastBillClosesTheEvening` on the laptop and on CI.

#### M02 Closure criteria

- M02.CLOSE01: Run the fast checks.

## 5. Final Validation

### Local

- FINAL01: Verify all criteria against the final revision.
  - at the tag of the release;
  - on CI, under the policy of the server.
- FINAL02: Recheck documentation and outstanding work for this phase.
MD
	} >"$dir/plan.md"
	start_execution "$id"
	event "$id" 'Tables keep the order of arrival and a second hold is refused in `internal/booking/evening`' 'done' M01.TASK01,M01.TASK02 'go test ./internal/booking/...: TestAssignKeepsTheOrderOfArrival, TestAssignNeverMovesASeatedParty, TestAssignFreesTheTableOfAPartyThatLeaves and TestAssignRefusesASecondHold pass, the two fuzz targets ran for a minute each without a failure, and the coverage of internal/booking/evening/tables is 94.6%.'
	event "$id" 'Forty parties are answered in under a second' 'done' M02.TASK01 '' pass M02.VAL01,M02.CLOSE01 'make ci-fast exit 0 on the runner: the forty parties are answered in 0.41 s, a second hold is refused with a message that names the first, and the last bill of the bar closes the evening.'
	event "$id" 'The answer to the host is late on the runner' reopen M02.VAL01 'TestAssignAnswersInUnderOneSecond took 1.3 s on the runner of CI, whose clock is slower than the laptop of the lab, so the answer to the host was late.'
	event "$id" 'The floor plan is read once per evening' pass M02.VAL01,M02.CLOSE01 'TestAssignAnswersInUnderOneSecond takes 0.52 s on the runner once the floor plan is read once per evening instead of once per call, and 0.18 s on the laptop of the lab.'
	evaluation "$id" <<'JSON'
[{"op":"title","text":"The order holds, and the answer to the host is late on the runner of CI"},{"op":"verdict","text":"CHANGES_REQUESTED"},
 {"op":"limit","text":"The clock of the runner was not changed, so the answer to the host was measured on the laptop of the lab alone."},
 {"op":"finding","ids":["REV-001"],"severity":"MAJOR","title":"On the runner of CI a party that leaves frees its table one call late, so the next party waits","where":"`internal/booking/evening/tables/assign.go:118-131`","text":"The table of a party that leaves is freed after the next call of the host, not at once. On the runner of CI, whose clock is slower than the laptop of the lab, the next party waits a whole call for a table that is already free, and the host reads the order of the previous call.\n\nThe check below seats forty parties and lets every fifth one leave.","fix":"Free the table in the same pass that drops the party, and add a check that a table is free before the next call starts."},
 {"op":"finding","ids":["REV-002"],"severity":"MINOR","title":"The summary counts the held seats of the terrace twice when a hold is renewed in the same minute","where":"`Summarize`","text":"It adds the held seats of each hold, so a hold renewed in the same minute counts twice.","fix":"Count each seat once."},
 {"op":"finding","ids":["REV-003"],"severity":"SUGGESTION","title":"The message of a second hold names the party but not the table it holds","where":"`Hold`","text":"The host has to look the table up.","fix":"Name the table too."},
 {"op":"fail","ids":["AC-01"],"findings":["REV-001"],"text":"The forty parties keep their order on the laptop, but on the runner of CI a party that leaves frees its table one call late, so the next party waits for a table that is already free and the host reads the order of the previous call."},
 {"op":"pass","ids":["AC-02"],"text":"`TestAssignNeverMovesASeatedParty` seats twelve parties and frees the terrace twice; the twelve keep their tables at every call of the host."},
 {"op":"pass","ids":["AC-03"],"text":"The three tables write their seats under `internal/booking/evening/floor/`, and a change of the terrace reaches the host in the same minute."},
 {"op":"defer","ids":["AC-04"],"text":"The answer takes 0.41 s on the laptop; the runner of CI is measured after the change of its clock."},
 {"op":"pass","ids":["AC-05","AC-06"],"text":"A second hold is refused with a message that names the first, and the last bill of the bar closes the evening."},
 {"op":"checks","text":"Tests, the floor plan and the clock of the runner.\n\n| Check | Laptop | Runner |\n| --- | ---: | ---: |\n| `TestAssignFreesTheTableOfAPartyThatLeaves` | 0.18 s | 1.3 s |"}]
JSON
	evaluation "$id" <<'JSON'
[{"op":"title","text":"The table is freed at once, and the next evening starts with the waitlist of the day before"},{"op":"verdict","text":"CHANGES_REQUESTED"},
 {"op":"finding","ids":["REV-004"],"severity":"MAJOR","title":"The next evening starts with yesterday's waitlist","where":"`internal/booking/evening/close.go:22`","text":"Closing the last bill keeps the parties that left after the final call. The host calls them again the next day.","fix":"Clear the waitlist at closing."},
 {"op":"resolve","ids":["REV-001"],"text":"The table of a party that leaves is freed in the same pass that drops the party: `TestAssignFreesTheTableOfAPartyThatLeaves` seats forty parties, lets every fifth one leave between two calls and checks after each call that the next party takes the table the leaver freed, on the laptop of the lab and on the runner of CI, with `-race -shuffle=on` and a clock slowed by half. The order the host reads after every call is the order the parties came, and no party waits for a table that is already free."},
 {"op":"open","ids":["REV-002"],"text":"The held seats of the terrace still count twice when a hold is renewed in the same minute."},
 {"op":"resolve","ids":["REV-003"],"text":"The message names the table."},
 {"op":"pass","ids":["AC-01"],"text":"A party that leaves frees its table in the same pass on the laptop and on the runner of CI."},
 {"op":"carry","ids":["AC-02","AC-03","AC-05"],"text":"`git diff` is empty for the seats, the floor plan and the hold."},
 {"op":"pass","ids":["AC-04"],"text":"0.52 s on the runner of CI and 0.18 s on the laptop."},
 {"op":"fail","ids":["AC-06"],"findings":["REV-004"],"text":"The last bill of the bar closes the evening, but the waitlist of the next day starts with the parties that left after the last call of the host."},
 {"op":"checks","text":"I ran the suite on the runner."}]
JSON
}

# The spec of AC-21, which uses every state: in the plan a marked, a reopened, an open and a
# waiting item, and in the review the five results, the three verdicts, the four severities
# and the three decisions.
every_state() {
	local id=2026-12/09-every-state
	requirements "$id" "Mark every state" 4
	{
		plan_head "$id" "Mark every state"
		cat <<'MD'
### M01: Draw every state

#### M01 Tasks

- M01.TASK01: Draw the marked item.
- M01.TASK02: Draw the reopened item.
- M01.TASK03: Draw the open item.

#### M01 Validations

- M01.VAL01 (AC-01, AC-02): Run `TestMarks`.
- M01.VAL02 (AC-03, AC-04): Run `TestStates`.

#### M01 Closure criteria

- M01.CLOSE01: Run the fast checks.

## 5. Final Validation

### Local

- FINAL01: Verify all criteria against the final revision.
MD
	} >"$project/specs/$id/plan.md"
	start_execution "$id"
	event "$id" 'Marks and states are drawn' 'done' M01.TASK01,M01.TASK02 '' pass M01.VAL01,M01.VAL02 '`TestMarks` and `TestStates` passed.'
	event "$id" 'A reopened item loses its mark' reopen M01.TASK02 'The reopened item lost its mark on CI.'
	evaluation "$id" <<'JSON'
[{"op":"title","text":"Every state is drawn on the laptop"},{"op":"verdict","text":"APPROVED"},
 {"op":"limit","text":"The icons were read at one size."},
 {"op":"finding","ids":["REV-001"],"severity":"SUGGESTION","title":"Draw the icons a little larger","where":"`icons.go:2`","text":"They read better.","fix":"Add two pixels."},
 {"op":"finding","ids":["REV-002"],"severity":"MINOR","title":"Name the waiting state","where":"`marks.go:14`","text":"A clearer word.","fix":"Call it waiting."},
 {"op":"pass","ids":["AC-01","AC-02","AC-03"],"text":"`TestMarks`, `TestReopened` and `TestOpen` passed."},
 {"op":"defer","ids":["AC-04"],"text":"The waiting item waits for the next release."},
 {"op":"checks","text":"I ran the tests."}]
JSON
	evaluation "$id" <<'JSON'
[{"op":"title","text":"On CI the reopened item has no mark"},{"op":"verdict","text":"CHANGES_REQUESTED"},
 {"op":"finding","ids":["REV-003"],"severity":"MAJOR","title":"The reopened item has no mark","where":"`marks.go:9`","text":"The reopened item is drawn as open.","fix":"Draw its own mark."},
 {"op":"resolve","ids":["REV-002"],"text":"The state is named Waiting."},
 {"op":"carry","ids":["AC-01","AC-03"],"text":"The marks did not change."},
 {"op":"fail","ids":["AC-02"],"findings":["REV-003"],"text":"The reopened item has no mark on CI."},
 {"op":"defer","ids":["AC-04"],"text":"Still for the next release."},
 {"op":"checks","text":"I ran the tests on CI."}]
JSON
	evaluation "$id" <<'JSON'
[{"op":"title","text":"No mark is drawn on a phone, which stops the work"},{"op":"verdict","text":"BLOCKED"},
 {"op":"finding","ids":["REV-004"],"severity":"BLOCKER","title":"The marks are not drawn on a phone","where":"`marks.go:3`","text":"No mark is drawn.","fix":"Draw them."},
 {"op":"partial","ids":["REV-003"],"text":"The mark is drawn on the laptop alone."},
 {"op":"open","ids":["REV-001"],"text":"The icons have the size they had."},
 {"op":"pass","ids":["AC-01"],"text":"`TestMarks` passed on CI."},
 {"op":"fail","ids":["AC-02"],"findings":["REV-003"],"text":"The reopened item still has no mark on CI."},
 {"op":"missing","ids":["AC-03"],"findings":["REV-004"],"text":"No test reads the open item on a phone."},
 {"op":"defer","ids":["AC-04"],"text":"Still for the next release."},
 {"op":"checks","text":"I ran the tests on CI and on a phone."}]
JSON
}

# A compact record with multiple targets, untrusted text and an unanswered risk.
scope_record() {
	local dir="$project/specs/$1"
	mkdir -p "$dir"
	cat >"$dir/requirements.md" <<'MD'
<!-- faber:requirements v7 en -->
# Requirements — Reserve a seat

- **Track** standard (compact)
- **Status** pending

## 1. Scope

- G-01: Keep seats available.
- NG-01: Changing the cleanup schedule.

## 2. Requirements

- FR-01 (G-01): Check the deadline.
- NFR-01 (G-01): Never extend a reservation.

## 3. Criteria

- AC-01 (FR-01, NFR-01): Refuse a late reservation
  - Constraint: Reject at the deadline.
- AC-02 (FR-01): Check both clients
  - Constraint: Both clients must refuse.

## 4. Risks

- No impacts: Both clients already share the interface.

- RISK-01: A late request can double book a seat.
  - Mitigation (FR-01, NFR-01): Check `sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef`. ![external](https://example.invalid/no.png)
  - Mitigation: Explain the delay. <img src="/not-a-request">
  - Check (AC-01, AC-02): Compare both callers.
- RISK-02: Customers might still see the old row.
MD
}

# A research beside those requirements. One rule answers its first point.
research_record() {
	local dir="$project/specs/$1"
	sed -i 's/Check the deadline\.$/Check the deadline [REC-01](research.md)./' "$dir/requirements.md"
	cat >"$dir/research.md" <<'MD'
<!-- faber:research v8 pt-BR -->
# Pesquisa — relógio do prazo

- **Examined** 2026-12-13 on 65d2842

## 1. Resposta

**Qual relógio decide que uma reserva venceu?**

O relógio do banco. Hoje dois decidem:

- A tela de pagamento lê o próprio.
- A API lê o do banco.

- **Limit** Nada rodou com a carga de produção.
- **Limit** `sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef` não foi examinado.

## 2. Recomendações e pontos em aberto

- REC-01 (REF-01): **Fix** — A tela de pagamento confia no relógio do próprio servidor
  - `internal/checkout/deadline_of_a_reservation_that_nobody_confirmed.go:41` compara com a hora local.

- REC-02 (REF-01, REF-02): **Adopt** — Ler o relógio do banco uma vez por requisição
  - Contra: um argumento a mais em quatro chamadas.

- REC-03: **Open** — Um pagamento que começou antes do prazo vale?

## 3. Fontes

- REF-01: Duzentas execuções com dois clientes, falhas incluídas.
- REF-02: Manual do banco, funções de data e hora.
MD
}

# Exercise table headers in the first paragraph of both a declaration and its responses.
scope_tables() {
	local dir="$project/specs/$1" token
	mkdir -p "$dir"
	printf -v token '%0900d' 0
	cat >"$dir/requirements.md" <<MD
<!-- faber:requirements v7 en -->
# Requirements — Seat limits

- **Track** standard (compact)
- **Status** pending

## 1. Scope

- G-01: Keep seats available | Time
  --- | ---
  One seat | At noon

## 2. Requirements

- FR-01 (G-01): Check the deadline | Time
  --- | ---
  Deadline | Noon
$(printf -- '- FR-%02d (G-01): Verify the reservation on the specified day.\n' {2..53})
- FR-${token:0:48}54 (G-01): Check the time zone.
- NFR-01 (G-01): Never extend a reservation
  except on weekends. $token
  - Note: This is a separate paragraph.

## 3. Criteria

- AC-01 (FR-01, NFR-01): Refuse a late reservation
  - Constraint: Reject at the deadline.
- AC-02 (FR-01): Check both clients
  - Constraint: Both clients must refuse.

## 4. Risks

- No impacts: Both clients already share the interface.

- RISK-01: A late request | Consequence
  --- | ---
  Too late | Double booking
  - Mitigation (FR-01, NFR-01): Check the deadline | Protect the seat
    --- | ---
    On time | Keep the original booking.
  - Check (AC-01, AC-02): Compare both callers | Result
    --- | ---
    Late | Refused
MD
}

# A spec with requirements alone.
rotate_keys() {
	requirements 2026-12/14-rotate-keys "Rotate keys" 2
	cat >>"$project/specs/2026-12/14-rotate-keys/requirements.md" <<'CHOICES'

#### Q-01

**When should the team revisit automatic rotation for all keys?**

- **For** Owner

**Impact** Replacing all keys at once interrupts access.

**Suggested** Wait for the pilot.

#### DEC-01

**Wait for the pilot**

- Defers [Q-01](#q-01)
- Affects FR-01
- **Decided by** Owner
- **Date** 2026-12-14

A second key may still be in use.

**Revisit when** Both clients accept the new key
and approve sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef.

#### AMD-01

**Retain the previous key during the rollout even if the first client has already switched**

- Changes FR-01, AC-01, AC-02
- **Changed** 2026-12-14
- **Confirmed by** Owner
- **Confirmed** 2026-12-15
- **Source** Owner response

**Before** One key.

**After** Keep two keys during the rollout.

**Why** An old client may still need it. <img src="https://example.invalid/key">

**Impact** Exercise both clients and review the overlap.
CHOICES
}

# Four outstanding entries. The last one leads to another record.
delegated_rotation() {
	local id=2026-12/14-rotate-keys
	rotate_keys
	cat >>"$project/specs/$id/requirements.md" <<'MD'

#### Q-02

**Should the application notify the client?**

- **For** Plan

**Impact** Notifications need consent.

#### Q-03

**Should we log the notification?**

- **For** Plano

**Impact** Logs require a retention policy.

#### Q-04

**Which test will exercise the second key?**

- **Delegated to** Plan

**Impact** Keep the old key until the test passes.
MD
	{
		plan_head "$id" "Rotate keys" | sed '/^## 3\./,$d'
		cat <<'MD'
#### DEC-02

**Wait for the first pilot**

- Defers [Q-04](requirements.md#q-04)
- Affects FR-01
- **Decided by** Designer
- **Date** 2026-12-14

The second client needs the pilot key.

**Revisit when** The first pilot ends.

MD
		plan_head "$id" "Rotate keys" | sed -n '/^## 3\./,$p'
		cat <<'MD'
### M01: Rotate both keys

#### M01 Tasks

- M01.TASK01: Rotate the key.

#### M01 Validations

- M01.VAL01 (AC-01, AC-02): Check both keys.

#### M01 Closure criteria

- M01.CLOSE01: Run the checks.

## 5. Final Validation

### Local

- FINAL01: Retest both clients.
MD
	} >"$project/specs/$id/plan.md"
}

# The second spec of AC-23: recognized requirements and review beside a plan that lost its
# format marker.
unmarked_plan() {
	local id=2026-12/13-hold-seats
	requirements "$id" "Hold seats" 2
	{
		plan_head "$id" "Hold seats" | sed 1d
		printf '### M01: Hold a seat\n\n- [x] M01.TASK01: Hold it.\n'
	} >"$project/specs/$id/plan.md"
	evaluation "$id" <<'JSON'
[{"op":"title","text":"A seat is held and released"},{"op":"verdict","text":"APPROVED"},
 {"op":"pass","ids":["AC-01","AC-02"],"text":"`TestHold` and `TestRelease` passed."},
 {"op":"checks","text":"I ran both tests."}]
JSON
}

# Two reviews that no command writes: one converted from a record that kept neither a verdict
# nor a date, and one that a person broke by hand.
kept_reviews() {
	local id=2026-11/20-import-old-notes broken=2026-11/21-break-the-review
	requirements "$id" "Import old notes" 1
	cat >"$project/specs/$id/review.md" <<'MD'
<!-- faber:review v8 en -->
# Independent review — Import old notes

- **Requirements** [requirements.md](requirements.md)

## 1. Verdict

**The import was read in part**

- **Verdict** Unrecorded · [EVAL-001](#eval-001)
- **Reviewed** Unrecorded on the second draft
- **Limit** none stated · [EVAL-001](#eval-001)

### Findings

No findings.

### Criteria

No criterion has a result.

### History

| Evaluation | Reviewed | Verdict | Open |
| --- | --- | --- | ---: |
| [EVAL-001](#eval-001) The import was read in part | Unrecorded on the second draft | Unrecorded | — |

## 2. Evaluations

### EVAL-001

**The import was read in part**

- **Verdict** Unrecorded
- **Reviewed** Unrecorded on the second draft

#### Checks

Someone read the notes.
MD
	bin/faber -C "$project" review check "$id" >/dev/null
	requirements "$broken" "Break the review" 1
	evaluation "$broken" <<'JSON'
[{"op":"title","text":"The name is unclear"},{"op":"verdict","text":"APPROVED"},
 {"op":"finding","ids":["REV-001"],"severity":"MINOR","title":"Name it","where":"`name.go:1`","text":"Nobody knows it.","fix":"Rename it."},
 {"op":"pass","ids":["AC-01"],"text":"`TestName` passed."},{"op":"checks","text":"I ran the test."}]
JSON
	sed -i '/^Nobody knows it\.$/d' "$project/specs/$broken/review.md"
}

# The record of AC-09: requirements whose purpose holds a script, an image that runs one and
# a link to one, and an aligned table.
hostile_markup() {
	local id=2026-12/12-hostile-markup dir="$project/specs/2026-12/12-hostile-markup"
	requirements "$id" "Hostile markup" 1
	python3 - "$dir/requirements.md" <<'PY'
import pathlib, sys
p = pathlib.Path(sys.argv[1])
s = p.read_text()
s = s.replace("Hostile markup, read in a browser.", 'The purpose holds <script>window.ran = 1</script>, <img src="https://example.com/x.png" onerror="window.ran = 1"> and [a link](<javascript:window.ran = 1>).')
s = s.replace("## 4. Impacts and Risks (Code, Docs, and Open Questions)\n\n- No impacts: This exercise keeps the interface.\n", "## 4. Impacts and Risks (Code, Docs, and Open Questions)\n\n- No impacts: This exercise keeps the interface.\n\n| Risk | Cost | Answer |\n|:-----|-----:|:------:|\n| A script runs | 9 | inert |\n")
p.write_text(s)
PY
}

# A spec with no recognized record: requirements written before the format.
legacy_notes() {
	mkdir -p "$project/specs/2026-11/03-legacy-notes"
	printf '# Notes from before\n\nWritten before the records had a format.\n' >"$project/specs/2026-11/03-legacy-notes/requirements.md"
}

# Exercise a real guarded correction before serving the read-only record.
edited_deadline() {
	local id="$1" file="$project/specs/$1/requirements.md"
	bin/faber -C "$project" spec new check-the-deadline --date 2026-12-18 --compact >/dev/null
	cat >"$file" <<'MD'
<!-- faber:requirements v7 en -->
# Check the deadline

- **Track** standard (compact)
- **Status** pending

## 1. Scope

Keep reservations fair.

## 2. Requirements

- FR-01: Reject payment at or after noon.
- NFR-01: Read the clock once.

## 3. Criteria

- AC-01 (FR-01, NFR-01): Charge a reservation

  #### Scenario Outline: Pay at the boundary

  - When I pay at <time>
  - Then payment is <result>

  ##### Examples:

  | time | result |
  | --- | --- |
  | 11:59 | accepted |
  | 12:00 |  accepted  |
  | 12:01 | rejected |

## 4. Impacts

- IMP-01: Update the checkout guide.
MD
	sed 's/12:00 |  accepted/12:00 |  rejected/' "$file" >"$work/expected.md"
	fixture_edit "$id" requirements '{"op":"replace-cell","target":"AC-01","selector":{"outline":"Pay at the boundary","column":"result","key":"time","value":"12:00"}}' <<'JSON'
[{"op":"replace-cell","id":"AC-01","outline":"Pay at the boundary","where":{"time":"12:00"},"column":"result","old":"accepted","new":"rejected"}]
JSON
	cmp "$file" "$work/expected.md"
	bin/faber -C "$project" requirements check "$id" >/dev/null
}

# impact_record <id> <shape> <language> [plan state or broken-source].
# The same consequences have an independent source, plan and execution state.
impact_record() {
	local id="$1" shape="$2" lang="$3" state="${4:-complete}" dir="$project/specs/$1"
	local track="standard (compact)" title="Release old holds" text="Checkout must keep the original deadline through retries, reconnects, a repeated confirmation and a change of device."
	local source=FR-01 target=IMP-01 close="Run the fast checks."
	if [ "$lang" = pt-BR ]; then
		title="Liberar reservas antigas"
		text="O pagamento deve preservar o prazo original em novas tentativas, reconexões, confirmações repetidas e trocas de dispositivo."
	fi
	if [ "$shape" = full ]; then track=architectural; fi
	case "$state" in
		broken-source) source=FR-99 ;;
		invalid) target=IMP-09 ;;
		partial) close=... ;;
	esac
	mkdir -p "$dir"
	{
		printf '<!-- faber:requirements v7 %s -->\n# Requirements — %s\n\n' "$lang" "$title"
		printf -- '- **Track** %s\n- **Status** pending\n\n' "$track"
		printf '%s\n\n' '- Retired: IMP-09' '## 1. Scope' "$title."
		if [ "$shape" = full ]; then
			printf '%s\n\n' '## 2. Context' 'New checkout.' '## 3. Goals' 'One deadline.' '## 4. Limits' 'No extensions.' '## 5. Rules'
		else
			printf '## 2. Rules\n\n'
		fi
		printf '%s\n\n' '- FR-01: Check the deadline.'
		if [ "$shape" = full ]; then printf '## 6. Quality\n\n'; fi
		printf '%s\n\n' '- NFR-01: Read the clock once.'
		if [ "$shape" = full ]; then printf '## 7. Criteria\n\n'; else printf '## 3. Criteria\n\n'; fi
		printf '%s\n' '- AC-01 (FR-01, NFR-01): Charge a reservation' '  - Constraint: Reject at the deadline.'
		if [ "$shape" = full ]; then printf '\n## 8. Impacts\n\n'; else printf '\n## 4. Impacts\n\n'; fi
		printf -- '- IMP-01 (%s, NFR-01): **Checkout** — %s\n  `booking/confirmations/confirmTheOriginalDeadlineWheneverTheCustomerCompletesTheReservation`\n' "$source" "$text"
		printf '%s\n' '- IMP-02: A new support guide describes the timeout.'
		if [ "$shape" = full ]; then
			printf '\n## 9. Risks\n\nClock drift.\n\n## 10. Choices\n\nConfirm with the operator.\n'
		fi
	} >"$dir/requirements.md"
	if [ "$state" = missing ] || [ "$state" = broken-source ]; then return; fi
	{
		plan_head "$id" "$title"
		cat <<MD
### M01: Apply the timeout

#### M01 Tasks

- M01.TASK01 ($target): Check the payment deadline.
- M01.TASK02 (IMP-01): Display the original deadline.

#### M01 Validations

- M01.VAL01 (AC-01): Test payment at noon.

#### M01 Closure criteria

- M01.CLOSE01: $close

## 5. Final Validation

### Local

- FINAL01: Verify the final revision.
MD
	} >"$dir/plan.md"
	if [ "$state" = unreadable ]; then chmod 000 "$dir/plan.md"; fi
}
