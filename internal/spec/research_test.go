package spec_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/internal/spec"
)

const clocks = `<!-- faber:research v8 en -->
# Research — compare expiry clocks

- **Examined** 2026-12-13 on 65d2842

## 1. Answer

**Which clock decides that a reservation expired?**

The database clock. Two clocks decide today:

- Checkout reads its own.
- The API reads the database.

- **Limit** Nothing ran under production load.
- **Limit** Offline clients were not examined.

## 2. Recommendations and Open Points

### Clocks

- REC-01 (REF-01): **Fix** — Checkout trusts the clock of its own server
  - In 3 of 200 runs both callers accepted the same seat.

- REC-02 (REF-01, REF-02): **Adopt** — Read the database clock once per request
  - Against: One more argument in four callers.

### Rest

- REC-03: **Keep** — The hourly cleanup
- REC-04: **Open** — Does a payment that started before the
  deadline count?

## 3. Sources

- REF-01: Two-client run, 2026-12-13.
- REF-02: [Manual](https://example.org/clocks), version 18.

## 4. Evidence

### Runs

| Run | Seats sold twice |
| --- | --- |
| 1 | 3 |
`

func (p project) research(text string) *spec.Document {
	p.t.Helper()
	if err := p.root.MkdirAll("specs/"+id, 0o700); err != nil {
		p.t.Fatal(err)
	}
	p.write(spec.Research, text)
	return p.document(spec.Research)
}

func TestResearchReading(t *testing.T) {
	p := newProject(t)
	for _, text := range []string{clocks, strings.ReplaceAll(clocks, "\n", "\r\n"), strings.Replace(clocks, "Which clock decides", "Which `clock` decides", 1)} {
		d := p.research(text)
		if !d.Valid() || len(d.Issues) != 0 {
			t.Fatal(d.Issues)
		}
		a := d.Answer
		if a == nil || !strings.HasSuffix(a.Question, "a reservation expired?") || a.Date != "2026-12-13" || a.Revision != "65d2842" || a.Line != 8 ||
			!slices.Equal(a.Limits, []string{"Nothing ran under production load.", "Offline clients were not examined."}) || a.Text.Start != 10 || a.Text.End != 14 {
			t.Fatalf("%+v", a)
		}
		if !slices.Equal(d.References, []spec.Source{{ID: "REF-01", Line: 36, Text: "Two-client run, 2026-12-13."}, {ID: "REF-02", Line: 37, Text: "[Manual](https://example.org/clocks), version 18."}}) || len(d.Recommendations) != 4 {
			t.Fatal(d.References, d.Recommendations)
		}
		fix, open := d.Recommendations[0], d.Recommendations[3]
		if fix.Word != "Fix" || fix.Title != "Checkout trusts the clock of its own server" || !slices.Equal(fix.Sources, []string{"REF-01"}) ||
			open.Title != "Does a payment that started before the deadline count?" || len(open.Sources) != 0 || open.Sources == nil {
			t.Fatalf("%+v %+v", fix, open)
		}
	}
	for name, text := range map[string]string{
		"no evidence":       strings.SplitAfter(clocks, "version 18.\n")[0],
		"no limit":          strings.Replace(clocks, "- **Limit** Nothing ran under production load.\n- **Limit** Offline clients were not examined.\n\n", "", 1),
		"nobody wrote when": strings.Replace(clocks, "2026-12-13 on 65d2842", "Unrecorded", 1),
		"an own section":    clocks + "\n## Notes\n\nFree text.\n",
	} {
		if d := p.research(text); !d.Valid() {
			t.Error(name, d.Issues)
		}
	}
}

// Each edit breaks one rule of the format, and the refusal names its line.
func TestResearchProblems(t *testing.T) {
	p := newProject(t)
	for _, tc := range []struct {
		name, from, to, says string
		line                 int
	}{
		{"no day", "- **Examined** 2026-12-13 on 65d2842\n", "", "Examined", 1},
		{"impossible day", "2026-12-13 on", "2026-13-40 on", "**Examined** YYYY-MM-DD on the revision", 4},
		{"plain question", "**Which clock decides that a reservation expired?**", "Which clock decides?", "question in bold", 8},
		{"question in the answer", "expired?**\n", "expired?** The database clock.\n", "question in bold", 8},
		{"no blank line after the question", "expired?**\n\n", "expired?**\n", "a blank line after it", 8},
		{"subheading in the answer", "- Checkout reads its own.", "### Why\n\n- Checkout reads its own.", "without subheadings", 12},
		{"hidden answer", clocks[strings.Index(clocks, "The database clock."):strings.Index(clocks, "- **Limit**")], "&#x3164;\n\n", "no visible words", 10},
		{"text after a limit", "- **Limit** Offline clients were not examined.\n", "- **Limit** Offline clients were not examined.\n\nMore text.\n", "one line for each limit", 18},
		{"another field", "- **Limit** Offline", "- **Limits** Offline", "one line for each limit", 16},
		{"a limit in the plural", "- **Limit** Nothing", "- **Limits** Nothing", "one line for each limit", 15},
		{"a translated limit", "- **Limit** Nothing", "- **Limite** Nothing", "one line for each limit", 15},
		{"unknown word", "**Fix** —", "**Maybe** —", "Fix, Adopt, Open, Keep, Defer, Reject", 22},
		{"lowercase word", "**Fix** —", "**fix** —", "Fix, Adopt, Open, Keep, Defer, Reject", 22},
		{"no word", "**Keep** — The hourly", "The hourly", "Fix, Adopt, Open, Keep, Defer, Reject", 30},
		{"long title", "Checkout trusts", strings.Repeat("a", 101) + " trusts", "REC-01", 22},
		{"item without an ID", "- REC-03: **Keep** —", "- **Keep** —", "Give each item of this section an ID, as - REC-01", 30},
		{"source without an ID", "- REF-02: [Manual]", "- [Manual]", "Give each item of this section an ID, as - REF-01", 37},
		{"indented recommendation", "- REC-02 (", "  - REC-02 (", "without indentation", 25},
		{"indented source", "- REF-02: ", "  - REF-02: ", "without indentation", 37},
		{"another section before the evidence", "## 4. Evidence", "## Notes\n\nText.\n\n## 4. Evidence", "Expected ## 4.", 39},
		{"retired source", "\n## 1. Answer", "\n- Retired: REF-03\n\n## 1. Answer", "Remove this line", 6},
		{"unknown source", "(REF-01, REF-02)", "(REF-01, REF-09)", "Section 3 has no REF-09", 25},
		{"repeated source", "(REF-01, REF-02)", "(REF-01, REF-01)", "Duplicate target REF-01", 25},
		{"requirement as a source", "(REF-01, REF-02)", "(FR-01)", "Section 3 has no FR-01", 25},
		{"repeated number", "REC-03", "REC-02", "Duplicate REC-02", 30},
		{"source that cites", "- REF-02: ", "- REF-02 (REF-01): ", "without other IDs", 37},
		{"recommendation in another section", "- REF-02: [Manual](https://example.org/clocks), version 18.", "- REF-02: Manual.\n- REC-09: **Keep** — The rest", "REC-09", 38},
	} {
		d := p.research(strings.Replace(clocks, tc.from, tc.to, 1))
		if d.State != markdown.Invalid || !slices.ContainsFunc(d.Issues, func(i markdown.Issue) bool { return i.Line == tc.line && strings.Contains(i.Message, tc.says) }) {
			t.Errorf("%s: %s %v", tc.name, d.State, d.Issues)
		}
	}
	for name, change := range map[string][2]string{
		"question":  {"**Which clock decides that a reservation expired?**", "**...**"},
		"answer":    {clocks[strings.Index(clocks, "The database clock."):strings.Index(clocks, "- **Limit**")], "...\n\n"},
		"limit":     {"Nothing ran under production load.", "..."},
		"title":     {"The hourly cleanup", "..."},
		"fact":      {"In 3 of 200 runs both callers accepted the same seat.", "..."},
		"source":    {"Two-client run, 2026-12-13.", "..."},
		"no point":  {clocks[strings.Index(clocks, "### Clocks"):strings.Index(clocks, "## 3.")], "Nothing.\n\n"},
		"no answer": {clocks[strings.Index(clocks, "The database clock."):strings.Index(clocks, "- **Limit**")], ""},
	} {
		if d := p.research(strings.Replace(clocks, change[0], change[1], 1)); d.State != markdown.Partial {
			t.Errorf("%s: %s %v", name, d.State, d.Issues)
		}
	}
}

// A person decides on a record knowing what the research asked for and nothing
// answers. What the text says stays valid either way.
func TestUnansweredRecommendations(t *testing.T) {
	ids := func(list []spec.Recommendation) string {
		var out []string
		for _, rec := range list {
			out = append(out, rec.ID)
		}
		return strings.Join(out, " ")
	}
	p := newProject(t)
	scope := p.draft(spec.Requirements)
	p.write(spec.Research, clocks)
	check := func(kind, want string) {
		t.Helper()
		r := p.inspect()
		d := r.Records[kind]
		if !d.Valid() || ids(d.Unanswered) != want {
			t.Fatalf("%s: want %q, got %q %v", kind, want, ids(d.Unanswered), d.Issues)
		}
		none := func(string, func([]byte) bool) ([]byte, error) { return nil, nil }
		if v := r.ViewApproval(kind, none); v.Unanswered == nil || ids(v.Unanswered) != want {
			t.Fatalf("the view of %s lists %q", kind, ids(v.Unanswered))
		}
	}
	check(spec.Requirements, "REC-01 REC-02 REC-04")

	// Prose names no item, so a link there answers nothing.
	p.write(spec.Requirements, strings.Replace(scope, "Use a fake clock.", "Use a fake clock, as in [REC-01](research.md).", 1))
	check(spec.Requirements, "REC-01 REC-02 REC-04")

	answered := strings.NewReplacer("- FR-01: Confirm timeouts", "- FR-01: Confirm timeouts [REC-01, REC-02](research.md)",
		"- IMP-01: Keep the existing timeout message.", "- IMP-01: Keep the message.\n  - Before: See [REC-03](research.md).\n  - After: See [REC-03](research.md).").Replace(scope)
	p.write(spec.Requirements, answered)
	check(spec.Requirements, "REC-04")
	r := p.inspect()
	for i, want := range []string{"FR-01", "FR-01", "IMP-01", ""} {
		if got := strings.Join(r.Records[spec.Research].Recommendations[i].AnsweredBy, " "); got != want {
			t.Fatalf("REC-0%d is answered by %q, want %q", i+1, got, want)
		}
	}

	// The scope is decided. The plan has the last word, and what the scope
	// answers counts there.
	plan := p.draft(spec.Plan)
	check(spec.Requirements, "")
	check(spec.Plan, "REC-04")
	p.write(spec.Plan, strings.Replace(plan, "- M01.TASK01: Confirm timeouts", "- M01.TASK01: Confirm timeouts [REC-04](research.md)", 1))
	check(spec.Plan, "")
	p.write(spec.Requirements, answered)
	check(spec.Requirements, "")
	p.approve(spec.Requirements)
	p.write(spec.Plan, strings.Replace(plan, "- M01.TASK01: Confirm timeouts", "- M01.TASK01: Confirm timeouts [REC-09](research.md)", 1))
	if d := p.document(spec.Plan); d.Valid() || !slices.ContainsFunc(d.Issues, func(i markdown.Issue) bool { return i.Message == "research.md has no REC-09" }) {
		t.Fatal(d.Issues)
	}
	p.write(spec.Plan, plan)
	p.approve(spec.Plan)
	check(spec.Plan, "")
}

// Nobody knows what a research leaves open while it fails its check, and the
// record that waits for a decision says so.
func TestUnreadResearch(t *testing.T) {
	p := newProject(t)
	p.draft(spec.Requirements)
	p.approve(spec.Requirements)
	p.draft(spec.Plan)
	none := func(string, func([]byte) bool) ([]byte, error) { return nil, nil }
	for state, text := range map[string]string{
		markdown.Invalid:      strings.Replace(clocks, "**Fix** —", "**Maybe** —", 1),
		markdown.Partial:      strings.Replace(clocks, "The hourly cleanup", "...", 1),
		markdown.Unrecognized: strings.Replace(clocks, "research v8", "research v7", 1),
	} {
		p.write(spec.Research, text)
		r := p.inspect()
		if d := r.Records[spec.Plan]; !d.Valid() || len(d.Unanswered) != 0 || d.UnreadResearch != state || r.ViewApproval(spec.Plan, none).UnreadResearch != state {
			t.Fatal(state, d.UnreadResearch, d.Unanswered, d.Issues)
		}
		if d := r.Records[spec.Requirements]; d.UnreadResearch != "" {
			t.Fatal("a decided record has nothing left to compare")
		}
	}
}

// Some research needs no source beyond the code of the project, and its
// evidence is free text, where a line can open with an ID.
func TestResearchFreedom(t *testing.T) {
	p := newProject(t)
	alone := strings.NewReplacer(" (REF-01)", "", " (REF-01, REF-02)", "").Replace(clocks)
	alone = strings.Replace(alone, alone[strings.Index(alone, "- REF-01:"):strings.Index(alone, "## 4.")], "Only the code of this project.\n\n", 1)
	if d := p.research(alone); !d.Valid() || len(d.References) != 0 {
		t.Fatal(d.Issues)
	}
	p.research(clocks + "\n- REF-01: three seats.\n- REC-09 fell.\n")
	r := p.inspect()
	if d := r.Records[spec.Research]; !d.Valid() || len(d.References) != 2 || len(d.Recommendations) != 4 {
		t.Fatal(d.Issues)
	}
	fields, err := r.DraftFields(spec.Research)
	if err != nil {
		t.Fatal(err)
	}
	named := map[string]int{}
	for _, f := range fields {
		named[f.ID]++
		if f.ID == "evidence" && !strings.Contains(f.Text, "- REC-09 fell.") {
			t.Fatal("the reader of a section gets it whole", f.Text)
		}
	}
	if named["evidence"] != 1 || named["REF-01"] != 1 || named["REC-09"] != 0 {
		t.Fatal(named)
	}
}

// Only an item that still counts answers a recommendation.
func TestAnswersThatCount(t *testing.T) {
	p := newProject(t)
	scope := p.draft(spec.Requirements)
	p.write(spec.Research, clocks)
	cite := strings.Replace(answer, "#### DEC-01\n\n**Choose ELK**", "#### DEC-01\n\n**Choose ELK [REC-02,REC-04](research.md)**", 1)
	by := func(id string) string {
		t.Helper()
		d := p.document(spec.Research)
		at := slices.IndexFunc(d.Recommendations, func(rec spec.Recommendation) bool { return rec.ID == id })
		return strings.Join(d.Recommendations[at].AnsweredBy, " ")
	}
	p.write(spec.Requirements, scope+question+cite)
	if by("REC-02") != "DEC-01" || by("REC-04") != "DEC-01" {
		t.Fatal(by("REC-02"), by("REC-04"), p.document(spec.Requirements).Issues)
	}
	p.write(spec.Requirements, scope+question+cite+strings.NewReplacer("DEC-01", "DEC-02", "- Answers [Q-01](#q-01)", "- Supersedes [DEC-01](#dec-01)\n- Answers [Q-01](#q-01)").Replace(answer))
	if d := p.document(spec.Requirements); by("REC-02") != "" || !d.Valid() {
		t.Fatal(by("REC-02"), d.Issues)
	}
	p.write(spec.Requirements, scope+"\n#### SHA-256\n\nSee [REC-01](research.md).\n")
	if by("REC-01") != "" {
		t.Fatal(by("REC-01"))
	}
}
