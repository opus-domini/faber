package ui

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/spec"
)

// hostile holds what a record may carry and the interface must only show.
const hostile = `<!-- faber:requirements v1 -->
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

## 2. Rules

- FR-01: Show this.
- NFR-01: Offline.

## 3. Check

- AC-01: Read this offline.

## 4. Impact

{#chosen-id} Read only.
`

func TestRecordsStayInert(t *testing.T) {
	criteria := []Passage{{ID: "AC-01", Text: "Read this offline.", Line: 32}}
	body, err := formatRecord([]byte(hostile), 1, criteria)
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
	// The purpose and a passage go through the same renderer.
	purpose, err := fragment([]byte(hostile), 8, 9)
	if err != nil || !strings.Contains(purpose, "&lt;script&gt;") || strings.Contains(purpose, "<script") || strings.Contains(purpose, "<img") || !strings.Contains(purpose, `<p data-line="8">`) {
		t.Fatalf("purpose: %s %v", purpose, err)
	}
}

// Every block carries the line it starts at, so a reference to a line finds it.
func TestRenderedBlocksCarryTheirLine(t *testing.T) {
	body, err := formatRecord([]byte(hostile), 1, nil)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(hostile, "\n")
	marks := regexp.MustCompile(`<(h[1-6]|p|li|ul|ol|blockquote|table) data-line="(\d+)"`).FindAllStringSubmatch(body, -1)
	if len(marks) < 12 {
		t.Fatalf("only %d marked blocks: %s", len(marks), body)
	}
	for _, m := range marks {
		n, _ := strconv.Atoi(m[2])
		line := strings.TrimSpace(lines[n-1])
		if line == "" {
			t.Errorf("<%s> marked at blank line %d", m[1], n)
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
				if item.ID != w.ID || item.Line != w.Line || item.Checked != w.Checked || item.Text != w.Text {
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
	if answer.Purpose.Line != 9 || !strings.Contains(answer.Purpose.HTML, "A reservation that nobody confirms holds its seat forever.") || strings.Contains(answer.Purpose.HTML, "<table") {
		t.Fatalf("purpose: %+v", answer.Purpose)
	}
	// The passage of a finding is its body, inert, at its lines.
	review := answer.Records.Review
	if len(review.Findings) != 2 || review.Findings[0].Passage.Line != review.Findings[0].Line+1 ||
		!strings.Contains(review.Findings[0].Passage.HTML, "&lt;img src=x onerror=") || strings.Contains(review.Findings[0].Passage.HTML, "<img") ||
		!strings.Contains(review.Findings[0].Passage.HTML, "Reproduction") || strings.Contains(review.Findings[0].Passage.HTML, "Name the clock") {
		t.Fatalf("passage: %+v", review.Findings)
	}
	if d := review.Evaluations[1].Decisions; len(d) != 2 || d[1] != (Decision{ID: "REV-002", Status: "PARTIAL", Text: "Renamed in the sweep and not in the tests.", Line: d[1].Line}) {
		t.Fatalf("decisions: %+v", d)
	}
}
