# The synthetic specs of scripts/test-ui.sh, written into "$project". Sourced, never run.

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
# and whose third is pending.
busy_orders() {
	local id=2026-12/15-check-busy-orders
	requirements "$id" "Check busy orders" 3
	{
		plan_head "$id" "Check busy orders"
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
# Independent review — Check busy orders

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

# A spec with requirements alone.
rotate_keys() {
	requirements 2026-12/14-rotate-keys "Rotate keys" 2
}

# A spec with no recognized record: requirements written before the format.
legacy_notes() {
	mkdir -p "$project/specs/2026-11/03-legacy-notes"
	printf '# Notes from before\n\nWritten before the records had a format.\n' >"$project/specs/2026-11/03-legacy-notes/requirements.md"
}
