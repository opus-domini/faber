package ui

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/spec"
)

func TestRenderedRequirementDeclarations(t *testing.T) {
	h, dir := handler(t)
	path := filepath.Join(dir, "specs", expireID, "requirements.md")
	read := func(source string) Document {
		t.Helper()
		if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
			t.Fatal(err)
		}
		var answer Spec
		decode(t, get(h, http.MethodGet, "/api/specs/"+expireID), http.StatusOK, &answer)
		return answer.Records.Requirements
	}
	source := `<!-- faber:requirements v8 en -->

# Requirements — Checkout

- **Track** standard (compact)
- **Status** pending

## 1. Problem and Scope (Including Out of Scope)

~~~markdown
- FR-01: Example in a fence.
~~~

## 2. Requirements (FR / NFR)

- FR-01: Read the **plan**.
  - As in NFR-02.
- NFR-01: Read it offline.

## 3. Acceptance Criteria

- AC-01 (FR-01): Read the plan
  - Constraint: Show the whole plan.

## 4. Impacts and Risks (Code, Docs, and Open Questions)

- **No impacts** Network support stays unchanged.
`
	source = strings.ReplaceAll(source, "\n", "\r\n")
	record := read(source)
	if record.Source != source || len(record.Rules) != 2 || record.Rules["FR-01"].Line != 16 ||
		record.Rules["NFR-01"].Line != 18 || strings.Count(record.HTML, "data-requirement=") != 2 ||
		!strings.Contains(record.HTML, `data-line="16" data-requirement="FR-01">FR-01: Read the <strong>plan</strong>`) ||
		!strings.Contains(record.HTML, `data-line="18" data-requirement="NFR-01"`) ||
		!strings.Contains(record.HTML, `data-line="22" data-criterion="AC-01"`) {
		t.Fatalf("marked the wrong declarations: %+v", record)
	}
	withScope := strings.NewReplacer("~~~\r\n\r\n## 2.", "~~~\r\n\r\n- G-01: Resume work.\r\n\r\n## 2.",
		"FR-01: Read the", "FR-01 (G-01): Read the").Replace(source) +
		"\r\n- RISK-01: Offline.\r\n  - Mitigation (FR-01): Keep the **plan**.\r\n  - Check (AC-01): Disconnect.\r\n"
	scoped := read(withScope)
	if scoped.Source != withScope || len(scoped.Scope) != 2 || len(scoped.Scope[1].Responses) != 2 ||
		len(scoped.ScopeLinks["AC-01"]) != 1 || scoped.ScopeLinks["AC-01"][0].ID != "RISK-01" ||
		!strings.Contains(scoped.HTML, `data-requirement="G-01"`) || !strings.Contains(scoped.HTML, `data-requirement="RISK-01"`) ||
		!strings.Contains(scoped.HTML, `Keep the <strong>plan</strong>`) {
		t.Fatalf("scope and Markdown disagree: %+v", scoped)
	}
	wrapped := read(strings.Replace(withScope, "Read the **plan**.", "Read the **plan**\r\n  except on Sundays.", 1))
	if wrapped.Rules["FR-01"].Text != "Read the **plan** except on Sundays." || wrapped.Rules["NFR-01"].Text != "Read it offline." {
		t.Fatalf("rule preview crossed a paragraph boundary: %+v", wrapped.Rules)
	}
	table := read(strings.NewReplacer(
		"Resume work.", "Resume | work\r\n  --- | ---\r\n  Next | Task",
		"Keep the **plan**.", "Keep | a seat\r\n    --- | ---\r\n    Noon | Free",
	).Replace(withScope))
	if len(table.Scope) != 2 || !strings.Contains(table.HTML, `data-requirement="G-01"`) ||
		strings.Count(table.HTML, "<table") != 2 || len(table.ScopeLinks["FR-01"]) != 2 {
		t.Fatalf("tables lost their declaration or links: %+v %s", table.Diagnostics, table.HTML)
	}
	badCheck := read(strings.Replace(withScope, "Check (AC-01)", "Check (AC-99)", 1))
	if len(badCheck.Scope) != 0 || len(badCheck.ScopeLinks) != 0 || strings.Contains(badCheck.HTML, "data-requirement=") ||
		len(badCheck.Diagnostics) == 0 || badCheck.Diagnostics[0].Line != scoped.Scope[1].Responses[1].Line {
		t.Fatalf("invalid risk still linked: %+v", badCheck)
	}
	for _, broken := range []string{
		strings.Replace(source, "NFR-01: Read it offline.", "NFR-01: ...", 1),
		strings.Replace(source, "AC-01 (FR-01)", "AC-01 (FR-99)", 1),
		strings.Replace(source, "requirements v8", "requirements v1", 1),
	} {
		got := read(broken)
		if got.Source != broken || len(got.Rules) != 0 || strings.Contains(got.HTML, "data-requirement=") ||
			strings.Contains(got.HTML, "data-criterion=") || !strings.Contains(got.HTML, "FR-01: Read") {
			t.Fatalf("expected plain record with no declaration markers: %+v", got)
		}
	}
}

// hostile holds what a record may carry and the interface must only show.
const hostile = `<!-- faber:requirements v1 en -->
# Hostile record

> Track: standard (compact)

## 1. Scope

The purpose <script>window.ran=1</script> with <img src=x onerror="window.ran=1"> and [a link](javascript:window.ran=1).

- **AC-01**: An example, not a declaration.

| Left | Center | Right |
| :--- | :---: | ---: |
| a | b | c |

<div style="color:red" onclick="window.ran=1">raw block</div>

~~~mermaid
graph LR
 A --> B
~~~

Literal </template> <b>text</b> <https://example.invalid> ![remote](https://example.invalid/image) [local](file:///tmp/test)

## 2. Requirements (FR / NFR)

- FR-01: Show this.
- NFR-01: Offline.

## 3. Check

- AC-01: Read this offline.

## 4. Impact

{#chosen-id} Read only.
`

func TestRecordCitations(t *testing.T) {
	const source = `[DEC-03](requirements.md#dec-03) [DEC-09](plan.md#dec-09) [EVAL-004](review.md#eval-004) [REV-012](review.md#rev-012)
[DEC-02](#dec-02) [accepted layout](#dec-01) [Q-01](#q-01) [REV-001](#rev-001)
[DEC-02](#dec-02/other) [Q-01](other.md#q-01) [DEC-03](../requirements.md#dec-03) [DEC-03](https://example.invalid/requirements.md#dec-03)`
	body, err := formatRecord([]byte(source), 1, nil)
	if err != nil || strings.Contains(body, "<a ") || strings.Count(body, "data-record-link=") != 8 {
		t.Fatal(body, err)
	}
	for _, target := range []string{
		"requirements.md#dec-03", "plan.md#dec-09", "review.md#eval-004", "review.md#rev-012",
		"#dec-02", "#dec-01", "#q-01", "#rev-001",
	} {
		if !strings.Contains(body, `data-record-link="`+target+`"`) {
			t.Errorf("missing citation %s in %s", target, body)
		}
	}
}

func TestRecordsStayInert(t *testing.T) {
	body, err := formatRecord([]byte(hostile), 1, map[int]string{32: "AC-01"})
	if err != nil {
		t.Fatal(err)
	}
	for _, token := range []string{"<table", "<blockquote", "language-mermaid", "&lt;script&gt;", "&lt;img src=x onerror=", "&lt;b&gt;", "&lt;div style=", "https://example.invalid/image", "file:///tmp/test", "javascript:window.ran=1"} {
		if !strings.Contains(body, token) {
			t.Errorf("missing %q", token)
		}
	}
	for _, token := range []string{"<script", "<a ", "<img", "</template>", "<b>", "<div", "onerror=\"", "onclick=\"", " id="} {
		if strings.Contains(body, token) {
			t.Errorf("active content %q in %s", token, body)
		}
	}
	if strings.Count(body, "data-criterion=") != 1 || !strings.Contains(body, `<li data-line="32" data-criterion="AC-01">AC-01: Read this offline.`) {
		t.Errorf("the criterion is not the declaration: %s", body)
	}
	// A comment shows nowhere, the marker of the format among them, and a raw block
	// is text at its own line.
	if strings.Contains(body, "faber:requirements") || !strings.Contains(body, `<pre data-line="16">&lt;div style=`) {
		t.Errorf("the marker or the raw block: %s", body)
	}
	// The purpose and a passage go through the same renderer.
	purpose, err := fragment([]byte(hostile), 8, 9)
	if err != nil || !strings.Contains(purpose, "&lt;script&gt;") || strings.Contains(purpose, "<script") || strings.Contains(purpose, "<img") || !strings.Contains(purpose, `<p data-line="8">`) {
		t.Fatalf("purpose: %s %v", purpose, err)
	}
}

// A block that is one comment shows nowhere, as in any reader of Markdown, and a
// block with anything beside its comment stays text.
func TestRenderedRecordsLeaveOutComments(t *testing.T) {
	for _, c := range []struct {
		source, shown, hidden string
	}{
		{"<!-- faber:plan v8 en -->\n# Title\n", `<h1 data-line="2">Title</h1>`, "faber:plan"},
		{"<!--\na note\nover lines\n-->\n\nText\n", `<p data-line="6">Text</p>`, "a note"},
		{"<!-- a --> beside it\n", `<pre data-line="1">&lt;!-- a --&gt; beside it`, "<!--"},
	} {
		body, err := formatRecord([]byte(c.source), 1, nil)
		if err != nil || !strings.Contains(body, c.shown) || strings.Contains(body, c.hidden) {
			t.Errorf("%q gave %q %v", c.source, body, err)
		}
	}
}

// A code span may wrap at a space or after a slash that ends a part of a path,
// and nowhere else: a name, a flag or a slug stays whole, a leading or a
// trailing slash never stands alone, and the text of the span is the record's. A
// piece too long for a narrow line is text, and breaks where the line ends.
func TestRenderedCodeBreaksOnlyAfterASlashOrAtASpace(t *testing.T) {
	for _, c := range []struct{ source, code string }{
		{"See `internal/ui/render.go`.", "<code><span>internal/</span><wbr><span>ui/</span><wbr><span>render.go</span></code>"},
		{"| `web/vite.config.ts` | `TestAPIRefusesPathsOutsideSpecs` |\n| - | - |", "<code><span>web/</span><wbr><span>vite.config.ts</span></code>"},
		{"A trailing slash: `docs/`, and none: `go.mod`.", "<code><span>docs/</span></code>"},
		{"Escaped: `a/<b>&c`.", "<code><span>a/</span><wbr><span>&lt;b&gt;&amp;c</span></code>"},
		{"Run `go test -count=1 ./internal/ui`.", "<code><span>go</span> <span>test</span> <span>-count=1</span> <span>./</span><wbr><span>internal/</span><wbr><span>ui</span></code>"},
		{"From `/specs/2026-12/15-serve-spec-interface`.", "<code><span>/specs/</span><wbr><span>2026-12/</span><wbr><span>15-serve-spec-interface</span></code>"},
		{"Twice: `a//b` and `two  spaces`.", "<code><span>a//</span><wbr><span>b</span></code>"},
		{"Twice: `a//b` and `two  spaces`.", "<code><span>two</span>  <span>spaces</span></code>"},
		{"At most: `REV-2026-12-04-capacity-tier-map`.", "<code><span>REV-2026-12-04-capacity-tier-map</span></code>"},
		{"Longer: `specs/REV-2026-12-04-capacity-tier-maps`.", "<code data-long=\"\"><span>specs/</span><wbr>REV-2026-12-04-capacity-tier-maps</code>"},
	} {
		body, err := formatRecord([]byte(c.source), 1, nil)
		if err != nil || !strings.Contains(body, c.code) {
			t.Errorf("%q gave %q %v", c.source, body, err)
		}
	}
	body, _ := formatRecord([]byte("`go.mod` and `TestAPIRefusesPathsOutsideSpecs` and `--diagram-loop-text`"), 1, nil)
	if strings.Contains(body, "<wbr>") || !strings.Contains(body, "<code><span>--diagram-loop-text</span></code>") {
		t.Errorf("a name without a slash took a break: %s", body)
	}
}

// Every block carries the line it starts at, so a reference to a line finds it.
func TestRenderedBlocksCarryTheirLine(t *testing.T) {
	body, err := formatRecord([]byte(hostile), 1, nil)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(hostile, "\n")
	marks := regexp.MustCompile(`<(h[1-6]|p|li|ul|ol|blockquote|table|pre) data-line="(\d+)"`).FindAllStringSubmatch(body, -1)
	if len(marks) < 13 || !strings.Contains(body, `<pre data-line="18"><code class="language-mermaid">graph LR`) {
		t.Fatalf("only %d marked blocks: %s", len(marks), body)
	}
	for _, m := range marks {
		n, _ := strconv.Atoi(m[2])
		line := strings.TrimSpace(lines[n-1])
		if line == "" {
			t.Errorf("<%s> marked at blank line %d", m[1], n)
		}
	}
	// A block of code carries its line, fenced or indented, and keeps its language.
	for _, c := range []struct{ source, block string }{
		{"Text\n\n```go\nx := 1\n```\n", "<pre data-line=\"3\"><code class=\"language-go\">x := 1\n</code></pre>"},
		{"Text\n\n    indented <b>\n", "<pre data-line=\"3\"><code>indented &lt;b&gt;\n</code></pre>"},
	} {
		if block, err := formatRecord([]byte(c.source), 1, nil); err != nil || !strings.Contains(block, c.block) {
			t.Errorf("%q gave %q %v", c.source, block, err)
		}
	}
	// A fragment keeps the lines of the record.
	part, err := fragment([]byte(hostile), 32, 33)
	if err != nil || !strings.Contains(part, `data-line="32"`) {
		t.Fatalf("fragment: %s %v", part, err)
	}
	for _, c := range []struct{ start, end int }{{0, 3}, {500, 0}, {9, 9}, {9, 8}} {
		if part, err := fragment([]byte(hostile), c.start, c.end); err != nil || part != "" {
			t.Errorf("lines %d to %d: %q %v", c.start, c.end, part, err)
		}
	}
	if part, _ := fragment([]byte(hostile), 36, 0); !strings.Contains(part, "Read only.") {
		t.Errorf("to the end of the file: %q", part)
	}
}

// An item of a checklist shows a box marked or not, which no reader can change,
// in place of the brackets of its source, tight or loose, and only at the start
// of an item.
func TestRenderedChecklistShowsItsBoxes(t *testing.T) {
	source := "- [x] M01.TASK01: Done.\n- [ ] M01.TASK02: Open, see [x] here.\n\nNot an item: [x].\n\n- [ ] Loose.\n\n  More.\n"
	body, err := formatRecord([]byte(source), 1, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, shown := range []string{
		`<li data-line="1"><input checked="" disabled="" type="checkbox"> M01.TASK01: Done.</li>`,
		`<li data-line="2"><input disabled="" type="checkbox"> M01.TASK02: Open, see [x] here.</li>`,
		`<p data-line="4">Not an item: [x].</p>`,
		"<li data-line=\"6\">\n<p data-line=\"6\"><input disabled=\"\" type=\"checkbox\"> Loose.</p>",
	} {
		if !strings.Contains(body, shown) {
			t.Errorf("missing %q in %s", shown, body)
		}
	}
	if strings.Count(body, "<input") != strings.Count(body, `<input disabled="" type="checkbox">`)+strings.Count(body, `<input checked="" disabled="" type="checkbox">`) || strings.Count(body, "<input") != 3 {
		t.Errorf("a box a reader could change: %s", body)
	}
}

// The interface places the row of an item, the opening and the close of an
// evaluation by these lines, so each has to name its own part of the record.
func TestAPILocatesTheWork(t *testing.T) {
	h, _ := handler(t)
	var answer Spec
	decode(t, get(h, http.MethodGet, "/api/specs/"+expireID), http.StatusOK, &answer)
	execution := strings.Split(answer.Records.Execution.Source, "\n")
	items := slices.Concat(answer.Records.Plan.Items, answer.Records.Plan.Final)
	if len(items) == 0 {
		t.Fatal("no items to locate")
	}
	for _, item := range items {
		box := map[bool]string{true: "- [x] ", false: "- [ ] "}[*item.Checked]
		if item.Mark < 1 || !strings.HasPrefix(execution[item.Mark-1], box+item.ID) || !strings.HasSuffix(execution[item.Mark-1], item.Entry+"](#"+strings.ToLower(item.Entry)+")") == (item.Entry != "") {
			t.Errorf("%s: line %d is not its box", item.ID, item.Mark)
		}
	}
	for _, event := range answer.Records.Execution.Events {
		if execution[event.Line-1] != "### "+event.ID || execution[event.Line+1] != "**"+event.Title+"**" {
			t.Errorf("%s: line %d is not its heading", event.ID, event.Line)
		}
		for _, outcome := range event.Outcomes {
			if !strings.HasPrefix(execution[outcome.Line-1], "- **"+outcome.Word+"** ") {
				t.Errorf("%s: line %d is not %s", event.ID, outcome.Line, outcome.Word)
			}
		}
	}
	review := strings.Split(answer.Records.Review.Source, "\n")
	for i, want := range []struct{ text, checks string }{
		{"The sweep works, and a confirmed seat can still be released.", "Tests, then a reading of the scheduler."},
		{"", "I ran the sweep twice."},
	} {
		e := answer.Records.Review.Evaluations[i]
		if review[e.Line-1] != "### "+e.ID || review[e.Line+1] != "**"+e.Title+"**" {
			t.Errorf("%s: line %d is not its heading", e.ID, e.Line)
		}
		for want, got := range map[string]Fragment{want.text: e.Text, want.checks: e.Checks} {
			if want == "" {
				if got != (Fragment{}) {
					t.Errorf("%s opens with %+v, and it has no text", e.ID, got)
				}
				continue
			}
			if review[got.Line-1] != want || !strings.HasPrefix(got.HTML, fmt.Sprintf(`<p data-line="%d">%s</p>`, got.Line, want)) {
				t.Errorf("%s: line %d is not %q: %s", e.ID, got.Line, want, got.HTML)
			}
		}
		for _, r := range e.Results {
			if !strings.HasPrefix(review[r.Line-1], "- **"+r.Word+"** "+r.IDs[0]) {
				t.Errorf("%s: line %d is not %s", e.ID, r.Line, r.Word)
			}
		}
		for _, d := range e.Decisions {
			if !strings.HasPrefix(review[d.Line-1], "- **"+d.Word+"** ["+d.IDs[0]) {
				t.Errorf("%s: line %d is not %s", e.ID, d.Line, d.Word)
			}
		}
	}
	for _, f := range answer.Records.Review.Findings {
		if review[f.Line-1] != "##### "+f.ID || review[f.End-1] != "##### REV-002" && review[f.End-1] != "#### Criteria" {
			t.Errorf("%s: lines %d to %d are not its text", f.ID, f.Line, f.End)
		}
	}
}

// styled finds a style attribute in a tag. Record text is escaped, so "&lt;div style=" is text.
var styled = regexp.MustCompile(`<[a-zA-Z][^<>]*\sstyle\s*=`)

// The policy refuses a style attribute, so no rendered record may carry one,
// and an aligned table keeps its alignment through the align attribute.
func TestRenderedRecordsCarryNoStyle(t *testing.T) {
	body, err := formatRecord([]byte(hostile), 1, nil)
	if err != nil {
		t.Fatal(err)
	}
	if styled.MatchString(body) {
		t.Fatalf("a style attribute: %s", body)
	}
	if !strings.Contains(body, "&lt;div style=") {
		t.Fatal("the raw block with its style is no longer shown as text")
	}
	for _, align := range []string{`<th align="left"`, `<th align="center"`, `<th align="right"`, `<td align="right"`} {
		if !strings.Contains(body, align) {
			t.Errorf("missing %s in %s", align, body)
		}
	}
	// The whole answer of the fixture holds the same: its requirements align a table.
	h, _ := handler(t)
	w := get(h, http.MethodGet, "/api/specs/"+expireID)
	var answer Spec
	decode(t, w, http.StatusOK, &answer)
	if !strings.Contains(answer.Records.Requirements.HTML, `align="right"`) {
		t.Fatalf("the aligned table of the fixture: %s", answer.Records.Requirements.HTML)
	}
	for _, r := range []Document{answer.Records.Requirements, answer.Records.Research, answer.Records.Plan, answer.Records.Review} {
		if styled.MatchString(r.HTML) {
			t.Errorf("%s carries a style attribute", r.Kind)
		}
	}
}

// The answer of the API carries what faber status --json carries for each record.
func TestAPIAgreesWithStatus(t *testing.T) {
	h, _ := handler(t)
	root, _ := project(t)
	entries, err := spec.Discover(root)
	if err != nil {
		t.Fatal(err)
	}
	var list SpecList
	decode(t, get(h, http.MethodGet, "/api/specs"), http.StatusOK, &list)
	if len(list.Specs) != len(entries) {
		t.Fatalf("%d specs, status lists %d", len(list.Specs), len(entries))
	}
	for i, e := range entries {
		if got := list.Specs[len(list.Specs)-1-i].ID; got != e.ID {
			t.Fatalf("position %d: %s, status lists %s", i, got, e.ID)
		}
		report, err := spec.Inspect(root, e)
		if err != nil {
			t.Fatal(err)
		}
		// Read the report as faber status <id> --json prints it.
		data, err := json.Marshal(report)
		if err != nil {
			t.Fatal(err)
		}
		var status struct {
			Records map[string]struct {
				State    string      `json:"state"`
				Digest   string      `json:"digest"`
				Criteria []string    `json:"criteria"`
				Items    []spec.Item `json:"items"`
				Final    []spec.Item `json:"final_checks"`
			} `json:"records"`
		}
		if err := json.Unmarshal(data, &status); err != nil {
			t.Fatal(err)
		}
		var answer Spec
		decode(t, get(h, http.MethodGet, "/api/specs/"+e.ID), http.StatusOK, &answer)
		for kind, got := range map[string]Document{spec.Requirements: answer.Records.Requirements, spec.Research: answer.Records.Research, spec.Plan: answer.Records.Plan, spec.Review: answer.Records.Review} {
			want := status.Records[kind]
			if got.State != want.State || got.Digest != want.Digest {
				t.Errorf("%s %s: %s %s, status %s %s", e.ID, kind, got.State, got.Digest, want.State, want.Digest)
			}
			var criteria []string
			for _, c := range got.Criteria {
				criteria = append(criteria, c.ID)
			}
			if strings.Join(criteria, ",") != strings.Join(want.Criteria, ",") {
				t.Errorf("%s %s criteria: %v, status %v", e.ID, kind, criteria, want.Criteria)
			}
			for j, item := range append(got.Items, got.Final...) {
				w := append(want.Items, want.Final...)[j]
				if item.ID != w.ID || item.Line != w.Line || item.Checked == nil || *item.Checked != w.Checked || item.Phase != w.Phase || item.Text != w.Text {
					t.Errorf("%s item %d: %+v, status %+v", e.ID, j, item, w)
				}
			}
			if len(got.Items)+len(got.Final) != len(want.Items)+len(want.Final) {
				t.Errorf("%s %s: %d items, status %d", e.ID, kind, len(got.Items)+len(got.Final), len(want.Items)+len(want.Final))
			}
		}
	}
	// The purpose of the fixture is its first paragraph, at its line.
	var answer Spec
	decode(t, get(h, http.MethodGet, "/api/specs/"+expireID), http.StatusOK, &answer)
	if answer.Purpose.Line != 17 || !strings.Contains(answer.Purpose.HTML, "A reservation that nobody confirms holds its seat forever.") || strings.Contains(answer.Purpose.HTML, "<table") {
		t.Fatalf("purpose: %+v", answer.Purpose)
	}
	// The text of a finding is what lies between its fields, inert.
	review := answer.Records.Review
	first := review.Findings[0]
	if len(review.Findings) != 2 || first.Where != "`internal/sweep/sweep.go:41`" || first.Fix != "Hold the row while the sweep decides." ||
		!strings.Contains(first.Text.HTML, "&lt;img src=x onerror=") || strings.Contains(first.Text.HTML, "<img") ||
		!strings.Contains(first.Text.HTML, "<strong>Read</strong> the seat again.") || strings.Contains(first.Text.HTML, "Hold the row") || strings.Contains(first.Text.HTML, "sweep.go") {
		t.Fatalf("finding: %+v", review.Findings)
	}
	if first.Word != "Resolved" || first.Raised != "EVAL-001" || first.Evaluation != "EVAL-002" || review.Findings[1].Word != "Partial" {
		t.Fatalf("standing: %+v", review.Findings)
	}
	if d := review.Evaluations[1].Decisions; len(d) != 2 || !slices.Equal(d[1].IDs, []string{"REV-002"}) || d[1].Word != "Partial" || d[1].Text != "Renamed in the sweep and not in the tests." || !slices.Equal(d[0].Sources, []string{"EV-003"}) {
		t.Fatalf("decisions: %+v", d)
	}
	if j := review.Judgements; len(j) != 2 || j[0].ID != "AC-01" || j[0].Evaluation != "EVAL-001" || j[1].Word != "Passed" || j[1].Evaluation != "EVAL-002" {
		t.Fatalf("judgements: %+v", j)
	}
}

// The status of a file outlives an edit, so the answer carries the state of the
// approval beside the text.
func TestAPISaysWhenAnApprovalIsOver(t *testing.T) {
	h, dir := handler(t)
	folder := filepath.Join(dir, "specs", filepath.FromSlash(expireID))
	scope := filepath.Join(folder, "requirements.md")
	approved, err := os.ReadFile(scope)
	if err != nil {
		t.Fatal(err)
	}
	states := func(want ...string) {
		t.Helper()
		var s Spec
		if err := json.Unmarshal(get(h, http.MethodGet, "/api/specs/"+expireID).Body.Bytes(), &s); err != nil {
			t.Fatal(err)
		}
		if got := []string{s.Records.Requirements.Approval, s.Records.Plan.Approval, s.Records.Execution.Approval}; !slices.Equal(got, want) {
			t.Fatalf("got %q, want %q", got, want)
		}
		if !strings.Contains(s.Records.Requirements.Source, "- **Status** approved\n") {
			t.Fatal("the text of the file changed")
		}
	}
	states("approved", "approved", "")
	if err := os.WriteFile(scope, append(slices.Clone(approved), "One more line.\n"...), 0o600); err != nil {
		t.Fatal(err)
	}
	states("invalid", "invalid", "")
	for _, name := range []string{"execution.md", "review.md"} {
		if err := os.Remove(filepath.Join(folder, name)); err != nil {
			t.Fatal(err)
		}
	}
	states("reopened", "reopened", "")
	if err := os.WriteFile(scope, approved, 0o600); err != nil {
		t.Fatal(err)
	}
	states("approved", "approved", "")
}
