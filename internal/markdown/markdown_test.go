package markdown_test

import (
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/markdown"
)

func check(body string) markdown.Report {
	r := markdown.Report{State: markdown.Recognized}
	r.CheckSections(markdown.Parse([]byte("## 1. First\n\n"+body+"\n\n## 2. Last\n\nDone.\n")), 2)
	return r
}

func TestSectionContent(t *testing.T) {
	for name, body := range map[string]string{
		"paragraph":            "Use a fake clock.",
		"mermaid":              "```mermaid\nflowchart LR\n  A --> B\n```",
		"tilde fence":          "~~~\ngo test ./...\n~~~",
		"indented code":        "    go test ./...",
		"quotation":            "> Decided with the platform team.",
		"quoted list":          "> - Decided with the platform team.",
		"html block":           "<details>\n<summary>Trace</summary>\n</details>",
		"table":                "| A | B |\n|---|---|\n| 1 | 2 |",
		"list":                 "- Keep the reservation table.",
		"nested under a label": "-\n  - Keep the reservation table.",
		"code in a list":       "- \n  ```\n  go test ./...\n  ```",
	} {
		t.Run(name, func(t *testing.T) {
			if r := check(body); !r.Valid() {
				t.Fatalf("expected content, got %+v", r.Issues)
			}
		})
	}
	for name, body := range map[string]string{
		"blank":              "",
		"ellipsis":           "...",
		"unicode ellipsis":   "…",
		"list placeholder":   "- ...",
		"star placeholder":   "* …",
		"number placeholder": "1. ...",
		"quoted placeholder": "> ...",
		"nested placeholder": "- ...\n  - ...",
		"empty item":         "-",
		"comment":            "<!-- describe the decision -->",
		"empty fence":        "```\n```",
		"blank fence":        "```\n\n   \n```",
		"rule":               "---",
		"subheading":         "### Details",
	} {
		t.Run(name, func(t *testing.T) {
			r := check(body)
			if r.State != markdown.Partial || len(r.Issues) != 1 || r.Issues[0].Line != 1 || r.Issues[0].Message != "Complete the empty section" {
				t.Fatalf("expected one empty section at line 1, got %s %+v", r.State, r.Issues)
			}
		})
	}
}

func TestNestedAndOpaqueLines(t *testing.T) {
	const source = "# Plan\r\n\r\n- [x] M01.TASK01: done\r\n  - [ ] M01.TASK02: hidden\r\n\r\n      1. deeper\r\n\r\n~~~md\r\n- [ ] M01.TASK03: example\r\n~~~\r\n\r\n> quoted\r\n> - [ ] M01.TASK04: quoted\r\n\r\n<div>\r\n- [ ] M01.TASK05: markup\r\n</div>\r\n"
	type row struct {
		number                      int
		raw                         string
		list, quote, nested, opaque bool
	}
	want := []row{
		{1, "# Plan", false, false, false, false},
		{3, "- [x] M01.TASK01: done", true, false, false, false},
		{4, "  - [ ] M01.TASK02: hidden", false, false, true, false},
		{6, "      1. deeper", false, false, true, false},
		{9, "", false, false, false, true},
		{12, "> quoted", false, true, false, false},
		{13, "> - [ ] M01.TASK04: quoted", false, false, true, false},
		{15, "", false, false, false, true},
	}
	lines := markdown.Parse([]byte(source))
	if len(lines) != len(want) {
		t.Fatalf("got %d lines, want %d: %+v", len(lines), len(want), lines)
	}
	for i, w := range want {
		l := lines[i]
		if got := (row{l.Number, l.Raw, l.List, l.Quote, l.Nested, l.Opaque}); got != w {
			t.Errorf("line %d: got %+v, want %+v", i, got, w)
		}
		if start := strings.Index(source, w.raw); w.raw != "" && l.Offset != start {
			t.Errorf("line %d: offset %d, want %d", i, l.Offset, start)
		}
	}
}

func TestSortKeepsReportingOrderWithinALine(t *testing.T) {
	r := markdown.Report{State: markdown.Recognized}
	r.Incomplete(7, "late")
	r.Problem(1, "first", "one")
	r.Incomplete(3, "middle")
	r.Problem(1, "second", "two")
	r.Sort()
	var got []string
	for _, issue := range r.Issues {
		got = append(got, issue.Code)
	}
	if strings.Join(got, ",") != "first,second,incomplete,incomplete" || r.Issues[2].Line != 3 || r.Issues[3].Line != 7 {
		t.Fatalf("unexpected order %+v", r.Issues)
	}
	if r.State != markdown.Invalid {
		t.Fatalf("sorting changed the state to %s", r.State)
	}
}

func FuzzParse(f *testing.F) {
	for _, s := range []string{"", "## 1. A\n\n```mermaid\nA-->B\n```\n", "- a\n  - b\n    - c\n", "> - q\n>   ```\n>   x\n>   ```\n", "<div>\n\n- x\n", "-\n  -\n", "\r\n- [ ] x\r\n\t- [ ] y"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 32768 {
			t.Skip()
		}
		data := []byte(s)
		lines := strings.Split(s, "\n")
		for _, l := range markdown.Parse(data) {
			if l.Number < 1 || l.Number > len(lines) || l.Offset < 0 || l.Offset > len(data) {
				t.Fatalf("line outside the source: %+v", l)
			}
			if l.Opaque && l.Raw != "" || !l.Opaque && l.Raw != strings.TrimSuffix(lines[l.Number-1], "\r") {
				t.Fatalf("line %d does not match the source: %+v", l.Number, l)
			}
			if l.Nested && (l.List || l.Quote || l.Level != 0) {
				t.Fatalf("nested line carries record syntax: %+v", l)
			}
		}
	})
}
