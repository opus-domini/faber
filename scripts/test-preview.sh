#!/usr/bin/env bash
# Read a copy outside the checkout, offline, with no portal or adjacent files.
set -euo pipefail
mkdir -p .work/tmp
work="$(mktemp -d "$PWD/.work/tmp/preview.XXXXXXXX")"
session="$(agent-browser session id --scope worktree --prefix faber-preview-test)"
browser() { agent-browser --session "$session" "$@"; }
trap 'browser close >/dev/null 2>&1 || true; rm -rf "$work"' EXIT
project="$work/orders"
git init -q "$project"
cli() { bin/faber -C "$project" "$@"; }
cli init --specs-lang en >/dev/null
id=2026-01/05-check-busy-orders
dir="$project/specs/$id"
mkdir -p "$dir"
render() { cli preview render "$id" >/dev/null; }
path=".work/tmp/previews/$id/index.html"
copy="file://$work/copied.html"
check() { browser eval "(() => { if (!($1)) throw Error('$2'); })()"; }
press() {
	browser eval "document.getElementById('$1').focus()"
	browser press Enter
}
browser set offline on
browser set viewport 1440 900
cat >"$dir/research.md" <<'MD'
<!-- faber:research v1 -->
# Study
## 1. Summary
Research only.
MD
render
browser open "file://$project/$path"
check 'document.querySelector("article").textContent.includes("Research only.")' 'Research alone'
browser open "file://$project/$path#plan"
check 'document.querySelector(".view").textContent.includes("Absent")' 'Missing plan'
cat >"$dir/requirements.md" <<'MD'
<!-- faber:requirements v1 -->
# Orders

> Track: standard (compact)

## 1. Purpose
Reduce wait time while retaining the original language.

> A quotation about an order.

| Orders | Wait |
| --- | --- |
| 1 | 10 |

~~~mermaid
graph LR
 A --> B
~~~

<script>window.compromised = true</script>

![image](https://example.invalid/pixel) [local](file:///etc/passwd) `fetch("never")`

## 2. Rules
- FR-01: Batch orders.
- NFR-01: Retain measurements.

## 3. Criteria
- AC-01: One batch.
- AC-02: Two batches.

## 4. Impact
Orders only.
MD
cat >"$dir/review.md" <<'MD'
<!-- faber:review v1 -->
# Review
> Phase: local
> Revision: first
> Verdict: APPROVED

## 1. Scope
All orders.
## 2. Evidence
Inspected.
## 3. Criteria
- AC-01: PASS — one completed batch
- AC-02: PASS — two completed batches

## 4. Findings
None.
## 5. Conclusion
First revision only.
## Re-evaluation (2026-01-05)
> Phase: local
> Revision: second
> Verdict: CHANGES_REQUESTED

- AC-01: FAIL — order missing
- AC-02: PASS — repeat

## Re-evaluation (2026-01-05)
> Phase: local
> Revision: third
> Verdict: PENDING

- AC-01: PENDING — ...
- AC-02: PENDING — ...

Last paragraph of the review.
MD
{
	cat <<'MD'
<!-- faber:plan v1 -->
# Busy orders

## 1. Summary
Queue requests.
## 2. Architecture
A worker.
## 3. Docs
Manual.
## 4. Execution
Repeat the checks.

~~~
- [ ] M01.TASK99: Ignore this.
~~~

## 5. Milestones
MD
	for i in {01..19}; do
		title="Process orders with long titles and multiple line breaks at small widths"
		if [[ $i == 17 ]]; then title="Batch reconciliation"; fi
		printf '\n### M%s: %s\n\n' "$i" "$title"
		tasks=1 validations=1 closures=1
		if [[ $i == 19 ]]; then tasks=9 validations=6 closures=4; fi
		if [[ $i == 17 ]]; then closures=4; fi
		for ((n=1;n<=tasks;n++)); do
			mark=x
			if [[ $i == 19 && $n == 9 ]]; then mark=" "; fi
			printf -- '- [%s] M%s.TASK%02d: Collect sample %s.\n' "$mark" "$i" "$n" "$n"
		done
		for ((n=1;n<=validations;n++)); do
			mark=x ac=AC-02
			if [[ $i == 01 || $i == 19 && $n == 6 ]]; then ac="AC-01, AC-02"; fi
			if [[ $i == 02 || $i == 19 && $n -gt 4 ]]; then mark=" "; fi
			printf -- '- [%s] M%s.VAL%02d (%s): Check sample %s.\n' "$mark" "$i" "$n" "$ac" "$n"
		done
		for ((n=1;n<=closures;n++)); do
			mark=x
			if [[ $i == 02 || $i == 19 || $i == 17 && $n -gt 2 ]]; then mark=" "; fi
			printf -- '- [%s] M%s.CLOSE%02d: Close sample %s.\n' "$mark" "$i" "$n" "$n"
		done
	done
	cat <<'MD'

## 6. Final validation
- [ ] Verify the whole plan.
- [ ] Verify documentation.

## Evidence

- 2026-01-05 · Completed M01.TASK01, M01.VAL01 · local · one · Mention M01.CLOSE01
- 2026-01-05 · Reopened M01.VAL01 · local · two · Repeat once.

## Other notes

Unrelated text.

## Evidence

Unstructured evidence remains visible.

- 2026-01-05 · Completed M01.VAL01 · local · three · Done again.
- 2026-01-05 · Completed M19.VAL06 · local · first · Recorded.
- 2026-01-05 · Reopened M19.VAL06 · local · second · Try the last validation again.
MD
} >"$dir/plan.md"
cli plan check "$id" >/dev/null
render
cli preview check "$path" >/dev/null
cp "$project/$path" "$work/copied.html"
for width in 1440 360; do
	browser set viewport "$width" 900
	browser open "$copy#requirements"
	check 'document.querySelector("article table") && document.querySelector("article blockquote") && document.querySelector(".language-mermaid") && !window.compromised && !document.querySelector("article a,article img, article script") && !performance.getEntriesByType("resource").length' 'Inert reader'
	press chapter-1
	check '!document.querySelector("article").textContent.includes("Orders only")' 'Chapter isolation'
	press tab-plan
	check 'document.getElementById("summary-final").textContent.includes("2 open") && document.getElementById("summary-plan").textContent.includes("11 open")' 'Separate totals'
	press focus
	press filter-true
	prefix=choose
	if [[ $width == 360 ]]; then prefix=picker; press index-open; fi
	browser fill "#$prefix-search" reconciliation
	check 'document.querySelectorAll(".index input")[0].value === "reconciliation" || document.querySelector("dialog .index input").value === "reconciliation"' 'Search'
	press "$prefix-M17"
	check 'document.getElementById("group-CLOSE").textContent.includes("2 / 4") && !document.querySelector(".waiting")' 'Closure without waiting'
	if [[ $width == 360 ]]; then press index-open; fi
	browser fill "#$prefix-search" ""
	check 'document.getElementById("'$prefix'-list").children.length===19' 'All milestones'
	press "$prefix-M19"
	check '["8 / 9","4 / 6","0 / 4"].every((v,i)=>document.querySelectorAll(".group")[i].textContent.includes(v)) && document.querySelectorAll(".checklist-row").length===1' 'Dense groups'
	press group-CLOSE
	check 'document.querySelector(".waiting") && document.querySelectorAll(".checklist-row").length===4' 'Waiting on tasks'
	for n in {1..4}; do
		press "row-M19.CLOSE0$n"
		check 'document.querySelector(".detail").textContent.includes("Close sample '"$n"'.") && !document.querySelector(".steps")' 'Each closure opens independently'
	done
	press group-VAL
	press row-M19.VAL06
	check 'document.querySelector(".reason").textContent.includes("Try the last validation") && document.documentElement.scrollWidth<=innerWidth' 'Independent detail'
	press event-line
	check 'document.querySelector(".highlight").textContent.includes("Reopened M19.VAL06")' 'Source line'
	browser press Escape
	press trace-AC-01
	check 'document.querySelectorAll(".branch").length===2 && document.querySelectorAll(".branch.chosen").length===1 && document.documentElement.scrollWidth<=innerWidth' 'Criterion trace'
	press node-M01.VAL01
	check 'document.querySelector(".branch .chain").children.length===3' 'Batch across sections'
	press from-trace
	check 'document.querySelector(".waiting").textContent.includes("outside") && document.getElementById("filter-true").getAttribute("aria-pressed")==="true"' 'Linked marked item outside filter'
	press back
	press back
	check 'document.activeElement.id==="trace-AC-01" && document.querySelector(".detail").textContent.includes("M19.VAL06") && document.querySelectorAll(".checklist-row").length===2' 'Restored selection and focus'
	browser set media dark
	check 'getComputedStyle(document.body).backgroundColor==="rgb(12, 18, 29)"' 'System theme'
	browser focus '#theme'
	browser press ArrowDown
	browser press Enter
	check 'getComputedStyle(document.body).backgroundColor!=="rgb(12, 18, 29)"' 'Explicit light'
	browser set media light
	browser select '#theme' dark
	check 'getComputedStyle(document.body).backgroundColor==="rgb(12, 18, 29)" && document.querySelector(".detail").textContent.includes("M19.VAL06")' 'Explicit dark'
	browser select '#theme' system
	press tab-evidence
	check 'document.querySelector(".log").textContent.includes("Unstructured evidence") && !document.querySelector(".log").textContent.includes("Unrelated text.") && document.querySelectorAll(".log h2").length===2' 'Evidence order'
	press tab-review
	check 'Array.from(document.querySelectorAll(".revision")).map(x=>x.innerText).every((s,i)=>s.includes(["APPROVED","CHANGES_REQUESTED","PENDING"][i])) && document.querySelectorAll(".revision").length===3' 'Same-day evaluations'
	press review-0
	check 'document.querySelector(".review").textContent.includes("one completed batch")' 'First result'
	press review-1
	check 'document.querySelector(".review").textContent.includes("order missing")' 'Second result'
	press review-read
	check 'document.querySelector("article").textContent.includes("Last paragraph") && document.documentElement.scrollWidth<=innerWidth' 'Complete review'
	browser open "$copy#trace?ac=AC-02"
	press node-M19.VAL06
	check 'document.querySelector(".inspector").innerText.includes("M19.VAL06") && document.querySelector(".inspector > .row").getBoundingClientRect().top>=0 && document.querySelector(".inspector > .row").getBoundingClientRect().bottom<=innerHeight' 'Selected passage must stay visible at the end of a large tree'
	browser open "$copy#plan?item=M19.VAL99"
	check 'document.querySelector(".view .notice").textContent.includes("M19.VAL99") && document.querySelector(".checklist")' 'Stale item'
done

# An edit is invisible until publication, even if the browser reloads.
browser open "file://$project/$path#plan?item=M19.TASK09"
digest="$(sha256sum "$dir/plan.md" | cut -d' ' -f1)"
sed -i 's/\[ \] M19.TASK09: Collect sample 9./[x] M19.TASK09: New sample./' "$dir/plan.md"
browser reload
check 'document.querySelector(".detail").textContent.includes("Collect sample 9.")' 'Frozen source'
press sources
check "document.querySelector('dialog').textContent.includes('$digest')" 'Frozen digest'
render
browser reload
check 'document.querySelector(".detail").textContent.includes("New sample.") && document.getElementById("group-TASK").textContent.includes("9 / 9")' 'Refreshed plan'
press sources
digest="$(sha256sum "$dir/plan.md" | cut -d' ' -f1)"
check "document.querySelector('dialog').textContent.includes('$digest')" 'Refreshed digest'
cp "$dir/plan.md" "$work/original.md"
for state in partial invalid unrecognized; do
	case "$state" in
		partial) sed 's/M19.TASK09: New sample./M19.TASK09: .../' "$work/original.md" ;;
		invalid) sed 's/M19.TASK09:/M19.TASK08:/' "$work/original.md" ;;
		unrecognized) tail -n +2 "$work/original.md" ;;
	esac >"$dir/plan.md"
	render
	browser reload
	check "document.querySelector('#summary-plan').textContent.toLowerCase().includes('$state') && !document.querySelector('.checklist,.meter') && document.querySelector('#summary-requirements').textContent.includes('2 criteria')" 'Unreliable plan'
	press go-read
	check 'document.querySelector("article").textContent.includes("Collect sample 1.")' 'Retained source'
	press tab-plan
done
cp "$work/original.md" "$dir/plan.md"
cli config set --specs-lang pt-BR >/dev/null
render
browser open "file://$project/$path#requirements"
browser reload
check 'document.documentElement.lang==="pt-BR" && document.getElementById("tab-plan").textContent==="Plano" && document.querySelector("article").textContent.includes("Reduce wait time")' 'Language'
printf 'Offline preview verified at both widths.\n'
