# shellcheck shell=bash disable=SC2016,SC2154
# The synthetic specs of scripts/test-ui.sh, written into "$project", which the caller sets.
# Sourced, never run. Backticks in single quotes are Markdown.

# requirements <id> <title> <criteria>: compact requirements with that many criteria.
requirements() {
	local id="$1" title="$2" n="$3" dir="$project/specs/$1"
	mkdir -p "$dir"
	{
		printf '<!-- faber:requirements v1 -->\n# Requirements — %s\n\n' "$title"
		printf '> Draft · en · `specs/%s/requirements.md`\n> Track: standard (compact)\n\n' "$id"
		printf '## 1. Problem and Scope (Including Out of Scope)\n\n%s, read in a browser.\n\n' "$title"
		printf '## 2. Requirements (FR / NFR)\n\n- FR-01: Show %s.\n\n- NFR-01: Answer in one second.\n\n' "$title"
		printf '## 3. Acceptance Criteria\n\n'
		for i in $(seq 1 "$n"); do printf -- '- AC-%02d: Criterion %d of %s holds.\n' "$i" "$i" "$title"; done
		printf '\n## 4. Impacts and Risks (Code, Docs, and Open Questions)\n\nNone.\n'
	} >"$dir/requirements.md"
}

# plan_head <id> <title>: the sections of a plan before its milestones.
plan_head() {
	printf '<!-- faber:plan v1 -->\n# Implementation plan — %s\n\n' "$2"
	printf '> Draft · en · `specs/%s/plan.md`\n> Requirements: `specs/%s/requirements.md`\n\n' "$1" "$1"
	printf '## 1. Executive Summary and Target State\n\nDone.\n\n## 2. Architectural Decisions and Boundaries\n\nNone.\n\n'
	printf '## 3. Impact on docs and ADRs\n\nNone.\n\n## 4. Execution Strategy and Ordering\n\nIn order.\n\n## 5. Implementation Milestones\n\n'
}

# The spec of AC-11 and AC-14: 9 of 12 items marked, and a review whose first evaluation
# approves, whose second asks for changes with two findings open and one criterion failing,
# and whose third is pending. Its title takes two lines in the bar of a phone.
busy_orders() {
	local id=2026-12/15-check-busy-orders title="Check busy orders before the evening rush"
	requirements "$id" "$title" 3
	{
		plan_head "$id" "$title"
		cat <<'MD'
### M01: Count the busy orders

- [x] M01.TASK01: Count the orders.
- [x] M01.TASK02: Name the busy ones.
- [x] M01.VAL01 (AC-01): Run `TestCount`.
- [x] M01.VAL02 (AC-02): Run `TestBusy`.
- [x] M01.CLOSE01: Run the fast checks.

### M02: Show them

- [x] M02.TASK01: Draw the list.
- [x] M02.TASK02: Draw the counts.
- [x] M02.TASK03: Draw the filter.
- [ ] M02.TASK04: Draw the empty list.
- [x] M02.VAL01 (AC-03): Run `TestList`.
- [ ] M02.VAL02 (AC-02): Run `TestBusyAgain`.
- [ ] M02.CLOSE01: Run the fast checks.

## 6. Final Integrated Validation

- [ ] Verify all criteria against the final revision.

## Evidence

- 2026-12-15 · Completed M01.TASK01, M01.TASK02, M01.VAL01, M01.VAL02, M01.CLOSE01 · local · a1b2c3d · make ci-fast passed

- 2026-12-15 · Completed M02.TASK01, M02.TASK02, M02.TASK03, M02.VAL01 · local · b2c3d4e · TestList passed
MD
	} >"$project/specs/$id/plan.md"
	cat >"$project/specs/$id/review.md" <<MD
<!-- faber:review v1 -->
# Independent review — Check busy orders before the evening rush

> Draft · en · \`specs/$id/review.md\`
> Requirements: \`specs/$id/requirements.md\`
> Phase: local
> Revision: a1b2c3d
> Verdict: APPROVED

## 1. Executive Summary

The count holds.

## 2. Verification by Axis

Tests.

## 3. AC Traceability

- AC-01: PASS — \`TestCount\` passed.

- AC-02: PASS — \`TestBusy\` passed.

- AC-03: PASS — \`TestList\` passed.

## 4. Findings

None.

## 5. Recommended Next Steps

Ship it.

## Re-evaluation (2026-12-16)

> Phase: ci
> Revision: f0254f2
> Verdict: CHANGES_REQUESTED

- AC-01: PASS — \`TestCount\` passed on CI.

- AC-02: FAIL — A busy order is counted twice.

- AC-03: PASS — \`TestList\` passed on CI.

### REV-001: A busy order is counted twice [MAJOR]

The count reads the orders twice.

### REV-002: Name the count \`busy\` [MINOR]

A clearer name.

## Re-evaluation (2026-12-17)

> Phase: ci
> Revision: 9c8b7a6
> Verdict: PENDING

- AC-01: PENDING — ...

- AC-02: PENDING — ...

- AC-03: PENDING — ...

- REV-001: OPEN — ...

- REV-002: OPEN — ...
MD
}

# The dense plan of AC-17 and AC-24: 19 milestones, and M07 with nine tasks, six
# validations and four closure checks. In M07 the fifth and the seventh tasks and the last
# three validations are open, the fifth task and the second validation were reopened, and
# the closure checks wait for them.
dense_plan() {
	local id=2026-12/11-dense-plan i mark t
	requirements "$id" "Dense plan" 6
	{
		plan_head "$id" "Dense plan"
		for i in $(seq -w 1 19); do
			if [ "$i" = 07 ]; then
				printf '### M07: Count every seat of the evening\n\n'
				for t in 1 2 3 4 5 6 7 8 9; do
					mark=x
					case "$t" in 5 | 7) mark=' ' ;; esac
					printf -- '- [%s] M07.TASK%02d: Count the seats of row %d, then name the ones held for the evening.\n' "$mark" "$t" "$t"
				done
				for t in 1 2 3 4 5 6; do
					mark=x
					[ "$t" -gt 3 ] && mark=' '
					printf -- '- [%s] M07.VAL%02d (AC-%02d): Run `TestRow%d` and read the count of row %d.\n' "$mark" "$t" "$t" "$t" "$t"
				done
				for t in 1 2 3 4; do
					printf -- '- [ ] M07.CLOSE%02d: Close check %d of the evening count.\n' "$t" "$t"
				done
				printf '\n'
			else
				printf '### M%s: Step %s of the dense plan\n\n' "$i" "$i"
				printf -- '- [x] M%s.TASK01: Do step %s.\n- [x] M%s.VAL01 (AC-01): Check step %s.\n- [x] M%s.CLOSE01: Close step %s.\n\n' "$i" "$i" "$i" "$i" "$i" "$i"
			fi
		done
		cat <<'MD'
## 6. Final Integrated Validation

- [ ] Verify all criteria against the final revision.

## Evidence

- 2026-12-14 · Completed M07.TASK01, M07.TASK02, M07.TASK03, M07.TASK04, M07.TASK05 · local · a1b2c3d · make check passed

- 2026-12-15 · Reopened M07.TASK05 · local · b2c3d4e · The fifth row counts a seat twice when it is held and released in the same minute, so the count is wrong.

- 2026-12-15 · Completed M07.VAL01, M07.VAL02 · local · c3d4e5f · TestRow1 and TestRow2 passed: the count of row 1 and the count of row 2 match the seats the floor plan lists, held seats included, and a seat released in the same minute counts once. The floor plan of the terrace was read as well, and its three rows match. The run took 0.4 s on the laptop of the lab.

- 2026-12-15 · Reopened M07.VAL02 · ci · d4e5f6a · TestRow2 failed on CI: the runner sits in another time zone, so a seat held at 23:59 counted for the next evening and the count of row 2 was one short.

- 2026-12-16 · Completed M07.VAL02 · ci · e5f6a7b · TestRow2 passed on CI after the count read the time zone of the restaurant: the count of row 2 matches the floor plan on the runner and on the laptop, and a seat held at 23:59 counts for its own evening. The run took 0.5 s on the runner and 0.4 s on the laptop of the lab.
MD
	} >"$project/specs/$id/plan.md"
	cat >"$project/specs/$id/review.md" <<MD
<!-- faber:review v1 -->
# Independent review — Dense plan

> Draft · en · \`specs/$id/review.md\`
> Requirements: \`specs/$id/requirements.md\`
> Phase: ci
> Revision: e5f6a7b
> Verdict: APPROVED

## 1. Executive Summary

The rows count.

## 2. Verification by Axis

Tests.

## 3. AC Traceability

- AC-01: PASS — \`TestRow1\` passed.

- AC-02: PASS — \`TestRow2\` passed on CI.

- AC-03: PASS — \`TestRow3\` passed.

- AC-04: PASS — \`TestRow4\` passed.

- AC-05: PASS — \`TestRow5\` passed.

- AC-06: PASS — \`TestRow6\` passed.

## 4. Findings

None.

## 5. Recommended Next Steps

Count the evening.
MD
}

# waitlist_results [failing]: the 23 results of an evaluation, each a pass but the one named.
waitlist_results() {
	local n
	for n in $(seq 1 23); do
		if [ "$(printf 'AC-%02d' "$n")" = "${1:-}" ]; then
			printf -- '- AC-%02d: FAIL — The waitlist passed at 1440 and 360 px, but at 360 px choosing a party moves the focus out of the screen, so the reader of a phone loses the place.\n\n' "$n"
		else
			printf -- '- AC-%02d: PASS — `TestWaitlist%02d` passed.\n\n' "$n" "$n"
		fi
	done
}

# waitlist_findings <first> <last>: findings with titles of every length, the first major.
waitlist_findings() {
	local n severity title
	for n in $(seq "$1" "$2"); do
		severity=MINOR
		[ "$n" = "$1" ] && severity=MAJOR
		[ $((n % 4)) = 0 ] && severity=SUGGESTION
		title="The call of party $n waits"
		[ $((n % 3)) = 0 ] && title="The call of party $n waits for the table to be cleared, then for the waiter to see it, then for the host to read the list again, which takes a minute of the evening"
		printf '### REV-%03d: %s [%s]\n\nParty %d is called after the table is free. The host reads the list again before calling, so the call waits.\n\n' "$n" "$title" "$severity" "$n"
	done
}

# The spec of AC-18, AC-19 and AC-20, after the shapes of two real ones. AC-08 is declared
# by two validations, and the second alone was reopened, on CI: its three entries are a
# completion, the reopening and a completion again. The evidence holds two phases, two
# reopenings and one entry outside the form faber plan record writes. Of five evaluations,
# the first asks for changes at f0254f2 with AC-08 passing, the third leaves sixteen
# findings open, and the fourth leaves five open, resolves fourteen and fails AC-13 alone
# of its 23 results.
evening_waitlist() {
	local id=2026-12/10-evening-waitlist i others=""
	requirements "$id" "Seat the evening waitlist" 23
	for i in $(seq 3 23); do
		[ "$i" = 8 ] || others+="$(printf 'AC-%02d, ' "$i")"
	done
	{
		plan_head "$id" "Seat the evening waitlist"
		cat <<MD
### M01: Hold the waitlist

- [x] M01.TASK01: Keep the parties of the waitlist in the order they came.
- [x] M01.VAL01 (AC-01): Run \`TestOrder\`.
- [x] M01.VAL02 (AC-08): Run \`TestHold\` and read the held parties.
- [x] M01.CLOSE01: Run the fast checks.

### M02: Call the next party

- [x] M02.TASK01: Call the next party when a table is free.
- [x] M02.VAL01 (AC-02): Run \`TestCall\`.
- [x] M02.VAL02 (AC-08): Run \`TestHoldAgain\` on CI.
- [x] M02.CLOSE01: Run the fast checks.

### M03: Let a party leave

- [x] M03.TASK01: Drop a party that leaves.
- [x] M03.VAL01 (${others%, }): Run the suite of the waitlist.
- [x] M03.CLOSE01: Run the fast checks.

## 6. Final Integrated Validation

- [ ] Verify all criteria against the final revision.

## Evidence

- 2026-12-09 · Completed M01.TASK01, M01.VAL01, M01.VAL02, M01.CLOSE01 · local · a1b2c3d · make ci-fast passed and TestHold read the held parties.

- 2026-12-09 · Completed M02.TASK01, M02.VAL01, M02.VAL02, M02.CLOSE01 · local · b2c3d4e · TestCall and TestHoldAgain passed on the laptop.

- 2026-12-10 · Reopened M02.VAL02, M02.CLOSE01 · ci · f0254f2 · TestHoldAgain failed on CI: a party held twice was called twice, once for each hold.

- 2026-12-10 · Completed M02.VAL02, M02.CLOSE01 · ci · c3d4e5f · TestHoldAgain passed on CI once a hold reads the party a single time.

- 2026-12-10 · Completed M03.TASK01, M03.VAL01, M03.CLOSE01 · local · d4e5f6a · The suite of the waitlist passed.

- 2026-12-11 · Reopened M03.TASK01, M03.VAL01, M03.CLOSE01 · local · e5f6a7b · A party that leaves stays on the list until the evening ends.

- 2026-12-11 · Completed M03.TASK01, M03.VAL01, M03.CLOSE01 · local · 6a7b8c9 · A party that leaves is dropped at once, and the suite of the waitlist passed.

- The final validation ran by hand on the floor of the restaurant, with the waitlist of a Friday.
MD
	} >"$project/specs/$id/plan.md"
	{
		cat <<MD
<!-- faber:review v1 -->
# Independent review — Seat the evening waitlist

> Draft · en · \`specs/$id/review.md\`
> Requirements: \`specs/$id/requirements.md\`
> Phase: local
> Revision: f0254f2
> Verdict: CHANGES_REQUESTED

## 1. Executive Summary

The waitlist holds, and a party held twice is called twice.

## 2. Verification by Axis

Tests.

## 3. AC Traceability

MD
		waitlist_results
		printf '## 4. Findings\n\n'
		waitlist_findings 1 2
		printf '## 5. Recommended Next Steps\n\nCall each party once.\n\n'
		printf '## Re-evaluation (2026-12-11)\n\n> Phase: local\n> Revision: 4a1663d\n> Verdict: APPROVED\n\n'
		waitlist_results
		printf -- '- REV-001: RESOLVED — A hold reads the party once.\n\n- REV-002: RESOLVED — The call waits no more.\n\n'
		printf '## Re-evaluation (2026-12-12)\n\n> Phase: local\n> Revision: a55d3f2\n> Verdict: CHANGES_REQUESTED\n\n'
		waitlist_results
		waitlist_findings 3 18
		printf '## Re-evaluation (2026-12-13)\n\n> Phase: local\n> Revision: 69a869e\n> Verdict: CHANGES_REQUESTED\n\n'
		waitlist_results AC-13
		for n in $(seq 3 16); do printf -- '- REV-%03d: RESOLVED — Party %d is called at once.\n\n' "$n" "$n"; done
		printf -- '- REV-017: OPEN — The call still waits for the host.\n\n- REV-018: OPEN — The call still waits for the waiter.\n\n'
		waitlist_findings 19 21
		printf '## Re-evaluation (2026-12-14)\n\n> Phase: ci\n> Revision: 8fc6872\n> Verdict: APPROVED\n\n'
		waitlist_results
		for n in $(seq 17 21); do printf -- '- REV-%03d: RESOLVED — Party %d is called at once.\n\n' "$n" "$n"; done
	} >"$project/specs/$id/review.md"
}

# A spec at the length of a real one, for the desk at every width: a title of two lines,
# criteria of several sentences, a table whose cells hold long paths, items that write
# long code spans and one that holds a list of fifteen tests, entries of several lines and
# a revision written in words, findings with long titles, a long passage and a long decision.
long_evening() {
	local id=2026-12/08-long-evening n dir
	dir="$project/specs/$id"
	mkdir -p "$dir"
	{
		printf '<!-- faber:requirements v1 -->\n# Requirements — Book every table of a long evening, from the first call of the host to the last bill of the bar\n\n'
		printf '> Draft · en · `specs/%s/requirements.md`\n> Track: standard (compact)\n\n' "$id"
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

- AC-01: Given an evening with forty parties on the waitlist and the three tables of the floor plan, when `TestAssignKeepsTheOrderOfTheWaitlistAcrossTheWholeEvening` runs with `-race -shuffle=on`, then every party is seated in the order it came, a party that leaves frees its table at once, and the host reads the same order after every call.

- AC-02: A party already seated is never moved: `TestAssignNeverMovesASeatedParty` seats twelve parties, frees the terrace twice and checks that the twelve keep their tables.

- AC-03: The terrace, the window and the bar each write their seats in one place, `internal/booking/evening/floor/`, and a change of the floor plan changes the count the host reads in the same minute.

- AC-04: With forty parties the host gets an answer in under one second on the laptop of the lab and on the runner of CI.

- AC-05: A party held twice is called once, and its second hold is refused with a message that names the first.

- AC-06: The last bill of the bar closes the evening, and the waitlist starts empty the next day.

## 4. Impacts and Risks (Code, Docs, and Open Questions)

The host reads the waitlist on a tablet, so the order must not move under a finger.
MD
	} >"$dir/requirements.md"
	{
		plan_head "$id" "Book every table of a long evening"
		cat <<'MD'
### M01: Assign every table of the evening, from the terrace to the bar, in the order the parties came

- [x] M01.TASK01: In `internal/booking/evening/tables`, add `AssignInOrder`, `Party.Arrival`, the end line of a booking and `Summarize`: one pass over the waitlist that keeps the order of arrival, never moves a party that is already seated and frees the table of a party that leaves at once. The pass, in order:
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
- [x] M01.TASK02: Write the tests:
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
- [ ] M01.VAL01 (AC-01, AC-02): Run `TestAssignKeepsTheOrderOfTheWaitlistAcrossTheWholeEvening` and `TestAssignNeverMovesASeatedParty` with `-race -shuffle=on`, and read the order of the forty parties against the waitlist the host wrote by hand.
- [ ] M01.VAL02 (AC-03): Change the floor plan of the terrace and read the count the host sees in the same minute.
- [ ] M01.CLOSE01: Run the fast checks.

### M02: Close the evening at the last bill

- [x] M02.TASK01: Close the evening when the bar writes its last bill, and start the next day with an empty waitlist.
- [x] M02.VAL01 (AC-04, AC-05, AC-06): Run `TestAssignAnswersInUnderOneSecond`, `TestAssignRefusesASecondHold` and `TestTheLastBillClosesTheEvening` on the laptop and on CI.
- [x] M02.CLOSE01: Run the fast checks.

## 6. Final Integrated Validation

- [ ] Verify all criteria against the final revision:
  - at the tag of the release;
  - on CI, under the policy of the server.
- [ ] Recheck documentation and outstanding work for this phase.

## Evidence

- 2026-12-07 · Completed M01.TASK01, M01.TASK02 · local · working diff A on d96b230 · go test ./internal/booking/...: TestAssignKeepsTheOrderOfArrival, TestAssignNeverMovesASeatedParty, TestAssignFreesTheTableOfAPartyThatLeaves and TestAssignRefusesASecondHold pass, the two fuzz targets ran for a minute each without a failure, and the coverage of internal/booking/evening/tables is 94.6%.

- 2026-12-07 · Completed M02.TASK01, M02.VAL01, M02.CLOSE01 · ci · 3c4d5e6 · make ci-fast exit 0 on the runner: the forty parties are answered in 0.41 s, a second hold is refused with a message that names the first, and the last bill of the bar closes the evening.

- 2026-12-08 · Reopened M02.VAL01 · ci · 4d5e6f7 · TestAssignAnswersInUnderOneSecond took 1.3 s on the runner of CI, whose clock is slower than the laptop of the lab, so the answer to the host was late.

- 2026-12-08 · Completed M02.VAL01 · ci · 5e6f7a8 · TestAssignAnswersInUnderOneSecond takes 0.52 s on the runner once the floor plan is read once per evening instead of once per call, and 0.18 s on the laptop of the lab.
MD
	} >"$dir/plan.md"
	{
		printf '<!-- faber:review v1 -->\n# Independent review — Book every table of a long evening\n\n'
		printf '> Draft · en · `specs/%s/review.md`\n> Requirements: `specs/%s/requirements.md`\n> Phase: local\n> Revision: working diff A on d96b230\n> Verdict: CHANGES_REQUESTED\n\n' "$id" "$id"
		cat <<'MD'
## 1. Executive Summary

The order holds, and the answer to the host is late on CI.

## 2. Verification by Axis

Tests, the floor plan and the clock of the runner.

## 3. AC Traceability

- AC-01: FAIL — The forty parties keep their order on the laptop, but on the runner of CI a party that leaves frees its table one call late, so the next party waits for a table that is already free and the host reads the order of the previous call.

- AC-02: PASS — `TestAssignNeverMovesASeatedParty` seats twelve parties and frees the terrace twice; the twelve keep their tables at every call of the host.

- AC-03: PASS — The three tables write their seats under `internal/booking/evening/floor/`, and a change of the terrace reaches the host in the same minute.

- AC-04: DEFERRED — The answer takes 0.41 s on the laptop; the runner of CI is measured after the change of its clock.

- AC-05: PASS — A second hold is refused with a message that names the first.

- AC-06: PASS — The last bill of the bar closes the evening.

## 4. Findings

### REV-001: A party that leaves frees its table one call late on the runner of CI, so the next party waits for a table that is already free [MAJOR]

`internal/booking/evening/tables/assign.go:118-131` frees the table of a party that leaves after the next call of the host, not at once. On the runner of CI, whose clock is slower than the laptop of the lab, the next party waits a whole call for a table that is already free, and the host reads the order of the previous call.

Free the table in the same pass that drops the party, and add a check that a table is free before the next call starts.

### REV-002: The summary of the evening counts the held seats of the terrace twice when a hold is renewed in the same minute [MINOR]

`Summarize` adds the held seats of each hold, so a hold renewed in the same minute counts twice.

### REV-003: The message of a second hold names the party but not the table it holds [SUGGESTION]

The host has to look the table up.

## 5. Recommended Next Steps

Free the table at once.

## Re-evaluation (2026-12-08)

> Phase: ci
> Revision: 5e6f7a8
> Verdict: CHANGES_REQUESTED

- AC-01: PASS — A party that leaves frees its table in the same pass on the laptop and on the runner of CI.

- AC-02: PASS — `TestAssignNeverMovesASeatedParty` passed.

- AC-03: PASS — `TestTerraceWritesItsSeatsInOnePlace` passed.

- AC-04: PASS — 0.52 s on the runner of CI and 0.18 s on the laptop.

- AC-05: PASS — `TestAssignRefusesASecondHold` passed.

- AC-06: FAIL — The last bill of the bar closes the evening, but the waitlist of the next day starts with the parties that left after the last call of the host.

- REV-001: RESOLVED — At 5e6f7a8 the table of a party that leaves is freed in the same pass that drops the party: `TestAssignFreesTheTableOfAPartyThatLeaves` seats forty parties, lets every fifth one leave between two calls and checks after each call that the next party takes the table the leaver freed, on the laptop of the lab and on the runner of CI, with `-race -shuffle=on` and a clock slowed by half. The order the host reads after every call is the order the parties came, and no party waits for a table that is already free.

- REV-002: OPEN — The held seats of the terrace still count twice when a hold is renewed in the same minute.

- REV-003: RESOLVED — The message names the table.
MD
	} >"$dir/review.md"
}

# The spec of AC-21, which uses every state: in the plan a marked, a reopened, an open and a
# waiting item, and in the review the four results, the four verdicts, the four severities
# and the three decisions.
every_state() {
	local id=2026-12/09-every-state
	requirements "$id" "Mark every state" 4
	{
		plan_head "$id" "Mark every state"
		cat <<'MD'
### M01: Draw every state

- [x] M01.TASK01: Draw the marked item.
- [ ] M01.TASK02: Draw the reopened item.
- [ ] M01.TASK03: Draw the open item.
- [x] M01.VAL01 (AC-01, AC-02): Run `TestMarks`.
- [x] M01.VAL02 (AC-03, AC-04): Run `TestStates`.
- [ ] M01.CLOSE01: Run the fast checks.

## 6. Final Integrated Validation

- [ ] Verify all criteria against the final revision.

## Evidence

- 2026-12-08 · Completed M01.TASK01, M01.TASK02, M01.VAL01, M01.VAL02 · local · a1b2c3d · TestMarks and TestStates passed.

- 2026-12-09 · Reopened M01.TASK02 · ci · b2c3d4e · The reopened item lost its mark on CI.
MD
	} >"$project/specs/$id/plan.md"
	cat >"$project/specs/$id/review.md" <<MD
<!-- faber:review v1 -->
# Independent review — Mark every state

> Draft · en · \`specs/$id/review.md\`
> Requirements: \`specs/$id/requirements.md\`
> Phase: local
> Revision: a1b2c3d
> Verdict: BLOCKED

## 1. Executive Summary

Every state is drawn, and a blocker stops the work.

## 2. Verification by Axis

Tests.

## 3. AC Traceability

- AC-01: PASS — \`TestMarks\` passed.

- AC-02: FAIL — The reopened item has no mark.

- AC-03: MISSING — No test reads the open item.

- AC-04: DEFERRED — The waiting item waits for the next release.

## 4. Findings

### REV-001: The marks are not drawn at all [BLOCKER]

No mark is drawn.

### REV-002: The reopened item has no mark [MAJOR]

The reopened item is drawn as open.

### REV-003: Name the waiting state [MINOR]

A clearer word.

### REV-004: Draw the icons a little larger [SUGGESTION]

They read better.

## 5. Recommended Next Steps

Draw the marks.

## Re-evaluation (2026-12-09)

> Phase: ci
> Revision: b2c3d4e
> Verdict: CHANGES_REQUESTED

- AC-01: PASS — \`TestMarks\` passed on CI.

- AC-02: FAIL — The reopened item still has no mark on CI.

- AC-03: MISSING — Still no test reads the open item.

- AC-04: DEFERRED — Still for the next release.

- REV-001: RESOLVED — The marks are drawn.

- REV-002: PARTIAL — The mark is drawn on the laptop alone.

- REV-003: OPEN — The word is not chosen yet.

- REV-004: OPEN — Not yet.

## Re-evaluation (2026-12-10)

> Phase: ci
> Revision: c3d4e5f
> Verdict: APPROVED

- AC-01: PASS — \`TestMarks\` passed on CI.

- AC-02: PASS — \`TestReopened\` passed on CI.

- AC-03: PASS — \`TestOpen\` passed on CI.

- AC-04: DEFERRED — For the next release.

- REV-002: RESOLVED — The mark is drawn on CI too.

- REV-003: RESOLVED — The state is named Waiting.

- REV-004: OPEN — Kept for later.

## Re-evaluation (2026-12-11)

> Phase: ci
> Revision: d4e5f6a
> Verdict: PENDING

- AC-01: PENDING — ...

- AC-02: PENDING — ...

- AC-03: PENDING — ...

- AC-04: PENDING — ...

- REV-004: OPEN — ...
MD
}

# A spec with requirements alone.
rotate_keys() {
	requirements 2026-12/14-rotate-keys "Rotate keys" 2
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
	cat >"$project/specs/$id/review.md" <<MD
<!-- faber:review v1 -->
# Independent review — Hold seats

> Draft · en · \`specs/$id/review.md\`
> Requirements: \`specs/$id/requirements.md\`
> Phase: local
> Revision: 3c4d5e6
> Verdict: APPROVED

## 1. Executive Summary

The seat holds.

## 2. Verification by Axis

Tests.

## 3. AC Traceability

- AC-01: PASS — \`TestHold\` passed.

- AC-02: PASS — \`TestRelease\` passed.

## 4. Findings

None.

## 5. Recommended Next Steps

Ship it.
MD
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
s = s.replace("## 4. Impacts and Risks (Code, Docs, and Open Questions)\n\nNone.\n", "## 4. Impacts and Risks (Code, Docs, and Open Questions)\n\n| Risk | Cost | Answer |\n|:-----|-----:|:------:|\n| A script runs | 9 | inert |\n")
p.write_text(s)
PY
}

# A spec with no recognized record: requirements written before the format.
legacy_notes() {
	mkdir -p "$project/specs/2026-11/03-legacy-notes"
	printf '# Notes from before\n\nWritten before the records had a format.\n' >"$project/specs/2026-11/03-legacy-notes/requirements.md"
}
