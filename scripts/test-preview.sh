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
visible_focus() {
	check "document.activeElement.matches('$1:focus-visible') && document.activeElement.getBoundingClientRect().top >= 0 && document.activeElement.getBoundingClientRect().bottom <= innerHeight" "Visible focus on $1"
}
return_from_view() {
	browser press Shift+Tab
	browser press Shift+Tab
	visible_focus '#back'
	browser press Enter
}
browser set offline on
browser set viewport 1440 900
printf '<!-- faber:research v1 -->\n## 1. Summary\nResearch only.\n' >"$dir/research.md"
render
browser open "file://$project/$path"
check 'document.querySelector("h1").textContent==="Check busy orders"' 'A record without a heading leaves the folder name as the title'
cat >"$dir/research.md" <<'MD'
<!-- faber:research v1 -->
# Research — the `queue` study
## 1. Summary
Research only.
MD
render
browser reload
check 'document.querySelector("article").textContent.includes("Research only.")' 'Research alone'
check '(h=>h.textContent==="the queue study" && h.querySelector("code").textContent==="queue")(document.querySelector("h1"))' 'The heading of the first record names the spec, letter for letter'
browser open "file://$project/$path#plan"
check 'document.querySelector(".view").textContent.includes("Absent")' 'Missing plan'
cat >"$dir/requirements.md" <<'MD'
<!-- faber:requirements v1 -->
# Orders

> Track: standard (compact)

## 1. Purpose
Reduce wait time while retaining the original language.

- **AC-01**: Example only.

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
- AC-02: Two `batches` &amp; no &#95;gap&#95;.

## 4. Impact
Orders only.

### Staffing
### Budget
### Payments
### Dates
### Support
### Follow-up
Check the last chapter.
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
			text="Collect sample $n."
			if [[ $i == 01 ]]; then text='Collect `sample` 1.'; fi
			printf -- '- [%s] M%s.TASK%02d: %s\n' "$mark" "$i" "$n" "$text"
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
	check 'document.querySelectorAll("#read-AC-01").length===1 && document.getElementById("read-AC-01").parentElement.textContent.includes("One batch.")' 'Trace only the inspected declaration'
	check 'document.querySelector("h1").textContent==="Orders" && document.getElementById("book-plan").textContent==="plan.md" && document.getElementById("tab-plan").textContent==="Plan"' 'The record names the spec, and the reader names files'
	check '(l=>l.scrollWidth<=l.clientWidth+1 && l.offsetHeight<30)(document.querySelector("#summary-review .label")) && !/Inter/.test(getComputedStyle(document.body).fontFamily)' 'Whole label in a typeface the system has'
	check 'document.querySelector("li[data-criterion=AC-02]").textContent.startsWith("AC-02: Two batches & no _gap_.")' 'Criterion in the reader'
	press read-AC-01
	check 'document.querySelectorAll(".branch").length===2' 'Both declared validations'
	return_from_view
	visible_focus '#read-AC-01'
	browser focus '#chapter-9'
	browser press Tab
	visible_focus '#chapter-10'
	browser press Enter
	visible_focus 'article h3'
	check '(h=>{const text=document.createRange(); text.selectNodeContents(h); return text.getBoundingClientRect().left-h.getBoundingClientRect().left>3})(document.activeElement)' 'The ring of the focus, 3 px wide, stays off the first letter of a chapter'
	check 'document.activeElement.textContent==="Follow-up" && document.querySelector("article").textContent.includes("Check the last chapter.")' 'Last chapter'
	press chapter-1
	check '!document.querySelector("article").textContent.includes("Orders only")' 'Chapter isolation'
	press tab-plan
	check 'document.getElementById("summary-final").textContent.includes("2 open") && document.getElementById("summary-plan").textContent.includes("11 open")' 'Separate totals'
	check '(b=>b.textContent==="Focus" && b.getAttribute("aria-pressed")==="false" && document.querySelector(".intro"))(document.getElementById("focus"))' 'Focus off'
	press focus
	check '(b=>b.textContent==="Focus" && b.getAttribute("aria-pressed")==="true" && !document.querySelector(".intro"))(document.getElementById("focus"))' 'Focus keeps its name when pressed'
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
	if [[ $width == 360 ]]; then
		for n in {1..19}; do browser press Tab; done
		visible_focus '#picker-M19'
		picker_top="$(browser eval 'document.getElementById("picker-list").scrollTop')"
		browser press Enter
	else
		press "$prefix-M19"
	fi
	check '["8 / 9","4 / 6","0 / 4"].every((v,i)=>document.querySelectorAll(".group")[i].textContent.includes(v)) && document.querySelectorAll(".checklist-row").length===1' 'Dense groups'
	press group-CLOSE
	check 'document.querySelector(".waiting") && document.querySelectorAll(".checklist-row").length===4' 'Waiting on tasks'
	for n in {1..4}; do
		press "row-M19.CLOSE0$n"
		check 'document.querySelector(".detail").textContent.includes("Close sample '"$n"'.") && !document.querySelector(".steps")' 'Each closure opens independently'
	done
	if [[ $width == 360 ]]; then
		check '(b=>b.scrollHeight<=b.clientHeight+1)(document.querySelector(".checklist .scroll")) && (r=>r.top<innerHeight-40 && r.bottom>0)(document.querySelector(".detail").getBoundingClientRect())' 'One column: the list scrolls with the page and the detail follows the selection'
	fi
	press group-VAL
	press row-M19.VAL06
	check 'document.querySelector(".reason").textContent.includes("Try the last validation") && document.documentElement.scrollWidth<=innerWidth' 'Independent detail'
	check 'document.querySelector(".trail-title path").getAttribute("d")===document.querySelector("#tab-evidence path").getAttribute("d") && [...document.querySelectorAll("main *")].every(n=>Number.isInteger(parseFloat(getComputedStyle(n).fontSize)))' 'Evidence icon and whole type sizes'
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
	if [[ $width == 360 ]]; then
		press index-open
		check "document.getElementById('picker-list').scrollTop === $picker_top && $picker_top > 0" 'Picker position after trace'
		check '((list,row)=>row.ariaPressed==="true" && row.getBoundingClientRect().bottom<=list.getBoundingClientRect().bottom && row.getBoundingClientRect().top>=list.getBoundingClientRect().top)(document.getElementById("picker-list"),document.getElementById("picker-M19"))' 'Active milestone inside picker'
		browser press Escape
	fi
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
	browser eval 'document.querySelector(".entry summary").focus()'
	browser press Enter
	browser press Tab
	browser press Tab
	visible_focus '.entry[open] button[id$="M01.VAL01"]'
	browser press Enter
	check 'document.querySelector(".detail").textContent.includes("M01.VAL01") && document.querySelector(".reason").textContent.includes("Mention M01.CLOSE01")' 'Batched completion in the plan'
	return_from_view
	visible_focus '.entry[open] button[id$="M01.VAL01"]'
	if [[ $width == 1440 ]]; then
		check '[".entry[open] p",".note p"].every(s=>(w=>w>300 && w<800)(document.querySelector(".log "+s).getBoundingClientRect().width))' 'Evidence keeps the measure of the reader'
	fi
	press tab-review
	check 'Array.from(document.querySelectorAll(".revision")).map(x=>x.innerText).every((s,i)=>s.includes(["APPROVED","CHANGES_REQUESTED","PENDING"][i])) && document.querySelectorAll(".revision").length===3' 'Same-day evaluations'
	press review-0
	check 'document.querySelector(".review").textContent.includes("one completed batch")' 'First result'
	press review-1
	check 'document.querySelector(".review").textContent.includes("order missing")' 'Second result'
	press review-read
	check 'document.querySelector("article").textContent.includes("Last paragraph") && document.documentElement.scrollWidth<=innerWidth' 'Complete review'
	browser open "$copy#trace?ac=AC-02"
	check '(p=>p.textContent==="Two batches & no _gap_." && p.querySelectorAll("code").length===1 && p.querySelector("code").textContent==="batches")(document.querySelector(".ac .excerpt p"))' 'A passage reads as it does in the reader'
	press node-M19.VAL06
	check 'document.querySelector(".inspector").innerText.includes("M19.VAL06") && document.querySelector(".inspector > .row").getBoundingClientRect().top>=0 && document.querySelector(".inspector > .row").getBoundingClientRect().bottom<=innerHeight' 'Selected passage must stay visible at the end of a large tree'
	browser open "$copy#plan?item=M19.VAL99"
	check 'document.querySelector(".view .notice").textContent.includes("M19.VAL99") && document.querySelector(".checklist")' 'Stale item'
	browser open "$copy#plan?item=M01.TASK01"
	check '(row=>row.querySelector("code").textContent==="sample" && row.textContent.endsWith("Collect sample 1.") && document.querySelector(".detail .excerpt code").textContent==="sample")(document.getElementById("row-M01.TASK01"))' 'Code span in a plan passage'
	if [[ $width == 360 ]]; then
		# A phone is shorter than nine rows and their detail.
		browser set viewport 360 640
		browser open "$copy#plan?item=M19.TASK09"
		check 'document.querySelectorAll(".checklist-row").length===9 && document.querySelector(".detail").getBoundingClientRect().top>innerHeight' 'One column: the detail of a long group starts below the screen'
		press row-M19.TASK01
		visible_focus '#item-head'
		check 'document.activeElement.textContent.includes("M19.TASK01") && document.documentElement.scrollWidth<=innerWidth' 'One column: the focus goes to the chosen item'
		check '(h=>h.firstElementChild.getBoundingClientRect().left-h.getBoundingClientRect().left>3 && h.getBoundingClientRect().right-h.lastElementChild.getBoundingClientRect().right>3)(document.activeElement)' 'One column: the ring of the focus, 3 px wide, stays off the item'
		browser press Tab
		visible_focus '#item-line'
		browser set viewport 360 900
		# A long criterion gains its Read more control one frame after it is drawn, with the criterion still on the screen.
		# The browser scrolls by whole pixels, so the passage may end a fraction of one under the edge.
		cp "$dir/requirements.md" "$work/requirements.md"
		sed -i 's/^- AC-01: One batch\.$/& Every order of a busy hour leaves in one batch, and the batch closes when the hour ends, however many orders the hour brought and whatever the kitchen still has to cook./' "$dir/requirements.md"
		render
		browser open "file://$project/$path#trace?ac=AC-01"
		check 'document.getElementById("criterion-text") && document.querySelector(".inspector > .row").getBoundingClientRect().top>innerHeight' 'One column: a long criterion is clamped and its inspector starts below the screen'
		press node-M01.VAL01
		check 'document.activeElement.id==="node-M01.VAL01" && document.querySelector(".ac .excerpt p").getBoundingClientRect().bottom>0 && (r=>r.top>=0 && r.bottom<innerHeight+1)(document.querySelector(".inspector > .row").getBoundingClientRect())' 'One column: the inspected passage stays in view under a long criterion'
		cp "$work/requirements.md" "$dir/requirements.md"
		render
	fi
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
		invalid) sed 's/M19.TASK09:/M19.TASK08:/;s/M19.CLOSE04:/M19.CLOSE03:/' "$work/original.md" ;;
		unrecognized) tail -n +2 "$work/original.md" ;;
	esac >"$dir/plan.md"
	render
	browser reload
	check "document.querySelector('#summary-plan').textContent.toLowerCase().includes('$state') && !document.querySelector('.checklist,.meter') && document.querySelector('#summary-requirements').textContent.includes('2 criteria')" 'Unreliable plan'
	issues="$(cli status "$id" --json | python3 -c 'import json,sys; print(json.dumps(json.load(sys.stdin)["records"]["plan"]["diagnostics"]))')"
	check "((issues,buttons)=>issues.length>0 && issues.length===buttons.length && issues.every((d,i)=>buttons[i].textContent==='L'+d.line+d.message))($issues,document.querySelectorAll('.view .diagnostic'))" 'Diagnostic links agree with status'
	browser focus '#go-read'
	browser press Tab
	browser press Enter
	check "document.querySelector('.highlight').dataset.line===String(${issues}[0].line)" 'Diagnostic opens the exact source line'
	browser press Escape
	press go-read
	check 'document.querySelector("article").textContent.includes("Collect sample 1.")' 'Retained source'
	press tab-plan
done
cp "$work/original.md" "$dir/plan.md"

# A review has a free-form scope. An unfinished evaluation cannot complete itself
# by including an approval token, or change the earlier evaluation's decision.
browser set viewport 1440 900
sed '/^## Re-evaluation/,$d; s/^> Revision: first$/> Revision: base 1111111 to head 2222222/' "$dir/review.md" >"$work/approved.md"
cp "$work/approved.md" "$dir/review.md"
render
browser open "file://$project/$path#trace?ac=AC-01"
browser reload
check 'document.querySelector("#summary-review").innerText.includes("base 1111111 to head 2222222") && document.querySelector("#summary-review").innerText.includes("0 open at review")' 'Clean approval still names the revision'
sed 's/^None\.$/### REV-001: Rename `batch` [MINOR]\n\nClarify the batch name./' "$work/approved.md" >"$dir/review.md"
cli review check "$id"
render
browser reload
check '["#summary-review","#open-findings","#revision-0"].every(s=>document.querySelector(s).innerText.includes("base 1111111 to head 2222222") && document.querySelector(s).innerText.includes("REV-001"))' 'Keep both ends of the range'
# An open finding is named, graded and one step from its passage.
press tab-review
check '(f=>["REV-001","MINOR","Rename batch"].every(s=>f.innerText.includes(s)) && f.querySelector("code").textContent==="batch")(document.querySelector(".review .finding"))' 'An open finding shows its severity and title'
press finding-line-REV-001
check 'document.querySelector(".highlight").textContent==="### REV-001: Rename `batch` [MINOR]"' 'Finding source line'
browser press Escape
press finding-REV-001
check '(a=>a.includes("Clarify the batch name.") && !a.includes("All orders."))(document.querySelector("article").textContent)' 'A finding opens as a chapter of the review'
press back
check 'document.activeElement.id==="finding-REV-001"' 'Return to the finding'
browser open "file://$project/$path#trace?ac=AC-01"
cp "$work/approved.md" "$dir/review.md"
cat >>"$dir/review.md" <<'MD'
## Re-evaluation (2026-01-05)
> Phase: local
> Verdict: APPROVED

- AC-01: PASS — first batch
- AC-02: PENDING — ...
MD
render
browser reload
check 'document.querySelector("#revision-0").innerText.includes("APPROVED") && ["#summary-review","#revision-1"].every(s=>document.querySelector(s).innerText.includes("Partial") && !/approved|open at review/i.test(document.querySelector(s).innerText))' 'Only complete evaluations show verdicts'
press tab-review
check 'document.querySelector(".review").innerText.includes("Incomplete evaluation") && document.querySelector(".review").innerText.includes("Missing revision") && !/approved|open at review/i.test(document.querySelector(".review").innerText)' 'Explain missing scope in the review'
press review-read
check 'document.querySelector("article").innerText.includes("AC-02: PENDING") && document.querySelector("article").innerText.match(/APPROVED/g).length===2' 'Preserve both original tokens in Markdown'

# Use the real writer through to the visible passage. The separator can appear
# in any field and should never change the metadata or truncate the reason.
cli plan record "$id" --done M19.VAL06 --expect "sha256:$digest" --phase 'local · integration' --revision 'base · head' --evidence 'repeat · `only`' >/dev/null
printf 'Old plan, caf\351\n' >"$dir/research.md"
original="$(cli research show "$id" | base64)"
render
browser open "file://$project/$path#plan?item=M19.VAL06"
browser reload
press next-event
check 'document.querySelector(".reason .meta").textContent.endsWith("local · integration · base · head") && document.querySelector(".reason p").textContent==="repeat · `only`" && !document.querySelector(".reason code")' 'Round trip evidence boundaries, with the text as it was typed'
browser open "file://$project/$path#research"
check "document.querySelector('.view .encoding summary').innerText.includes('Invalid UTF-8') && document.querySelector('.view .encoding code').textContent==='$original'" 'Show the original bytes alongside the decoding warning'
press markdown
check "document.querySelector('.raw .encoding code').textContent==='$original' && document.querySelector('.line').textContent.includes('caf')" 'Raw passage retains original bytes'
browser press Escape
cli config set --specs-lang pt-BR >/dev/null
render
browser open "file://$project/$path#requirements"
browser reload
check 'document.documentElement.lang==="pt-BR" && document.getElementById("tab-plan").textContent==="Plano" && document.querySelector("article").textContent.includes("Reduce wait time")' 'Language'

# A spec that predates the format is a reader of Markdown. The page says so once.
old=2026-01/06-fila-de-pedidos
mkdir -p "$project/specs/$old"
printf '# eBPF na fila de pedidos ##\n\nReduzir a espera.\n\n- AC-01: Um lote.\n' >"$project/specs/$old/requirements.md"
printf '# Plano da fila\n\n- [ ] Medir.\n' >"$project/specs/$old/plan.md"
cli preview render "$old" >/dev/null
for width in 1440 360; do
	browser set viewport "$width" 900
	browser open "file://$project/.work/tmp/previews/$old/index.html"
	check 'document.querySelector("h1").textContent==="eBPF na fila de pedidos" && !document.querySelector(".metric") && (document.querySelector(".intro").innerText.match(/reconhec/gi)||[]).length===1 && document.documentElement.scrollWidth<=innerWidth' 'An unrecognized spec states its condition once'
	check 'document.getElementById("book-plan").textContent==="plan.md" && document.querySelector(".toc .meta").textContent==="Não reconhecido"' 'State in Portuguese'
	check '(d=>d.lang==="en" && d.closest(".panel").querySelector("p.meta").textContent.includes("em inglês"))(document.querySelector(".view .diagnostic span[lang]"))' 'Diagnostics are marked as English'
	press tab-plan
	check 'document.querySelector(".view").innerText.includes("Não reconhecido") && document.getElementById("go-read")' 'The plan tab leads to the record'
done
printf 'Offline preview verified at both widths.\n'
