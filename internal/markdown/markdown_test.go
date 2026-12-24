package markdown_test

import (
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/opus-domini/faber/internal/markdown"
)

func check(body string) markdown.Report {
	r := markdown.Report{State: markdown.Recognized}
	r.CheckSections(markdown.Parse([]byte("## 1. First\n\n"+body+"\n\n## 2. Last\n\nDone.\n")), []string{"First", ""})
	return r
}

func TestSectionContent(t *testing.T) {
	for name, body := range map[string]string{
		"paragraph":             "Use a fake clock.",
		"mermaid":               "```mermaid\nflowchart LR\n  A --> B\n```",
		"tilde fence":           "~~~\ngo test ./...\n~~~",
		"indented code":         "    go test ./...",
		"quotation":             "> Decided with the platform team.",
		"quoted list":           "> - Decided with the platform team.",
		"html block":            "<details>\n<summary>Trace</summary>\n</details>",
		"mixed markup":          "Read <script>work()</script> safely.",
		"visible block sibling": "<div><div hidden>Ignore</div>Read this.</div>",
		"table":                 "| A | B |\n|---|---|\n| 1 | 2 |",
		"list":                  "- Keep the reservation table.",
		"nested under a label":  "-\n  - Keep the reservation table.",
		"code in a list":        "- \n  ```\n  go test ./...\n  ```",
	} {
		t.Run(name, func(t *testing.T) {
			if r := check(body); !r.Valid() {
				t.Fatalf("expected content, got %+v", r.Issues)
			}
		})
	}
	for name, body := range map[string]string{
		"blank":                 "",
		"ellipsis":              "...",
		"formatted placeholder": "- **…**",
		"empty label":           "[](https://example.org)",
		"hidden inline":         " <span hidden>No longer shown</span>",
		"hidden siblings":       "<span hidden>First</span> <span hidden>Second</span>",
		"hidden nesting":        "<span hidden><span>First</span> Second</span>",
		"hidden block":          "<div hidden>Tested</div>",
		"template":              "<template>Tested</template>",
		"empty block":           "<div></div>",
		"embedded script":       "<script>work()</script>",
		"style":                 "<style>body {display:block}</style>",
		"non-visible example":   "~~~\n\u3164\n~~~",
		"fillers":               "\u200b\u3164&ZeroWidthSpace;&#xFEFF;",
		"unicode ellipsis":      "…",
		"list placeholder":      "- ...",
		"star placeholder":      "* …",
		"number placeholder":    "1. ...",
		"quoted placeholder":    "> ...",
		"nested placeholder":    "- ...\n  - ...",
		"empty item":            "-",
		"comment":               "<!-- describe the decision -->",
		"empty fence":           "```\n```",
		"blank fence":           "```\n\n   \n```",
		"rule":                  "---",
		"subheading":            "### Details",
	} {
		t.Run(name, func(t *testing.T) {
			r := check(body)
			if r.State != markdown.Partial || len(r.Issues) != 1 || r.Issues[0].Line != 1 || r.Issues[0].Message != "Complete the empty section" {
				t.Fatalf("expected one empty section at line 1, got %s %+v", r.State, r.Issues)
			}
		})
	}
}

func TestMixedVisibility(t *testing.T) {
	for _, body := range []string{
		"<script>run()</script>",
		"<span hidden><span>inside</span> tail</span>",
		"<span aria-hidden='true'>**bold** and [a reference](a.md)</span>",
		"<img hidden src='a.png'>",
		"<span style='display: none'>`abc` <https://example.org></span>",
	} {
		lines := markdown.Parse([]byte("Before " + body + " after"))
		if len(lines) != 1 || lines[0].WithLabels != "Before  after" || lines[0].Prose != "Before  after" {
			t.Errorf("lost visible words or exposed hidden text in %s: %+v", body, lines)
		}
		if !markdown.EmptyInline(body) || markdown.EmptyInline(body+" after") || markdown.EmptyInline("Before "+body) {
			t.Errorf("field visibility does not respect the bounds of %s", body)
		}
	}
}

func TestInlineFieldVisibility(t *testing.T) {
	for _, value := range []string{"", "…", "**...**", "\u3164", "&#8203;", "\u115f\u1160", "\uffa0", "&nbsp;", "[]()", "<span></span>", "<span hidden>Ready</span>", "Checked <span hidden>", "<span style='display:none'>Pass</span>", "…\ufe0f", "<!-- label -->"} {
		if !markdown.EmptyInline(value) {
			t.Errorf("accepted invisible %q", value)
		}
	}
	for _, value := range []string{"Árvore", "会計", "👩‍💻", "`&#8203;`", "`<!-- literal -->`", "<https://example.com>", "`[`", "[Read this](report.md)", "**100%**", "<!-- note --> Visible", "Checked <span hidden>detail</span>", "`<span hidden>`"} {
		if markdown.EmptyInline(value) {
			t.Errorf("lost visible content in %q", value)
		}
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

func TestQuoteBoundaries(t *testing.T) {
	const source = "> First\r\ncontinued\r\n>\r\n> - Nested\r\n>\r\n> Last\r\n\r\n> Separate\r\n"
	lines := markdown.Parse([]byte(source))
	if len(lines) != 5 || !lines[0].Quote || !lines[4].Quote || lines[4].Continued {
		t.Fatalf("lost blockquote boundaries: %+v", lines)
	}
	if !lines[1].Continued || !lines[2].Nested || lines[2].Quote || !lines[3].Quote || lines[3].Continued || lines[3].Number != 6 {
		t.Fatalf("lost paragraph or nesting information: %+v", lines)
	}
}

// kinds names what Parse says about each line it returns.
func kinds(source string) string {
	var out []string
	for _, l := range markdown.Parse([]byte(source)) {
		kind := "text"
		switch {
		case l.Opaque:
			kind = "opaque"
		case l.Nested:
			kind = "nested"
		case l.Level > 0:
			kind = "heading"
		case l.List:
			kind = "item"
		case l.Quote:
			kind = "quote"
		}
		out = append(out, strconv.Itoa(l.Number)+":"+kind)
	}
	return strings.Join(out, " ")
}

// These are the places where the CommonMark rules decide what a record line
// is. The first version of the parser read the first two another way: the
// list as items of the document, and the declaration as text.
func TestLinesAtTheEdgesOfCommonMark(t *testing.T) {
	for _, c := range []struct{ name, source, want string }{
		{"a list with another marker under an item that starts empty is nested", "*\n  - [ ] M01.TASK01: hidden\n- [ ] M01.TASK02: shown\n", "2:nested 3:item"},
		{"a declaration in lowercase is an HTML block", "<!doctype html>\n\ntext\n", "1:opaque 3:text"},
		{"a list with the same marker under an item that starts empty is nested", "-\n  - [ ] M01.TASK01: hidden\n- [ ] M01.TASK02: shown\n", "2:nested 3:item"},
		{"a declaration in uppercase is an HTML block", "<!DOCTYPE html>\n\ntext\n", "1:opaque 3:text"},
		{"a comment is no content", "<!-- note -->\n\ntext\n", "3:text"},
		{"a block tag opens an HTML block", "<details>\n- [ ] M01.TASK01: markup\n</details>\n", "1:opaque"},
		{"a block tag with other characters after its name is text", "<details-of-the-run> are below\n", "1:text"},
		{"a tag that is no block tag cannot interrupt a paragraph", "text\n<span>\nmore\n", "1:text 2:text 3:text"},
		{"a link definition is no content", "[ref]: https://example.org\n\ntext\n", "3:text"},
		{"a heading of two lines", "Title\nsecond\n===\n", "1:heading 2:heading"},
		{"the text of an item goes on without its marker", "- first\n  second\n", "1:item 2:item"},
		{"an item after a blank line is still an item", "- a\n\n- b\n\n  more\n", "1:item 3:item 5:nested"},
		{"an ordered list", "1. a\n2) b\n", "1:item 2:item"},
	} {
		if got := kinds(c.source); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestParseFromManyGoroutines(t *testing.T) {
	const source = "# Plan\n\n- [ ] M01.TASK01: a\n  - nested\n\n> quote\n\n```\ncode\n```\n\n<div>\nx\n</div>\n"
	want := kinds(source)
	var wg sync.WaitGroup
	for range 16 {
		wg.Go(func() {
			for range 100 {
				if got := kinds(source); got != want {
					t.Errorf("got %q, want %q", got, want)
					return
				}
			}
		})
	}
	wg.Wait()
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
	f.Add("> First\ncontinued\n>\n> - Nested\n>\n> Last\n\n> Separate\n")
	for _, s := range []string{"", "## 1. A\n\n```mermaid\nA-->B\n```\n", "- a\n  - b\n    - c\n", "> - q\n>   ```\n>   x\n>   ```\n", "<div>\n\n- x\n", "-\n  -\n", "\r\n- [ ] x\r\n\t- [ ] y"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 32768 {
			t.Skip()
		}
		data := []byte(s)
		lines := strings.Split(s, "\n")
		parsed := markdown.Parse(data)
		for _, l := range parsed {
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

func TestUnclosed(t *testing.T) {
	for _, tc := range []struct {
		name, text string
		line       int
	}{
		{"closed", "```go\nx\n\n```\n", 0},
		{"closed and empty", "```\n```", 0},
		{"a shorter mark inside", "````\n```\n````\n", 0},
		{"open to the end", "a\n\n```go\nx\n", 3},
		{"another mark", "~~~\n```\n", 1},
		{"with carriage returns", "a\r\n\r\n```\r\nx\r\n", 3},
		{"closed in an item", "- a\n\n  ```\n  x\n  ```\n\nb\n", 0},
		{"closed at the margin", "- a\n\n  ```\n  x\n```\n\nb\n", 3},
		{"two that balance", "- a\n  ```sh\n  x\n```\n- b\n  ```sh\n  y\n```\n- c\n", 2},
		{"two that balance around code at the margin", "- a\n  ```sh\nx\n```\n- b\n  ```sh\ny\n```\n- c\n", 2},
		{"ends with its item", "- a\n  ```\n  x\n- b\n", 2},
		{"with blank lines", "- a\n\n  ```\n\n  x\n\n  ```\n\n- b\n", 0},
		{"with tabs", "- a\n\n\t```\n\tx\n\t```\n", 0},
		{"an indented block", "a\n\n    ```\n    x\n", 0},
		{"in a nested item", "- a\n  - b\n\n    ```\n    x\n  ```\n\nc\n", 4},
		{"closed in a quotation", "> ```\n> x\n> ```\n", 0},
		{"open comment", "a\n\n<!-- b\n\nc\n", 3},
		{"closed comment", "<!-- a\n\nb -->\n", 0},
		{"comment in code", "```\n<!-- a\n```\n", 0},
	} {
		if got := markdown.Unclosed([]byte(tc.text)); got != tc.line {
			t.Errorf("%s: line %d, want %d", tc.name, got, tc.line)
		}
	}
}
