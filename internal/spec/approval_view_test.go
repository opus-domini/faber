package spec

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const comparedHeader = "# A\n\n> Track: standard\n> Decision: PENDING\n"

func TestCompareText(t *testing.T) {
	const body = "\n## 1. Scope\n\nWords before the list.\n\n- G-01: One\n- FR-01 (G-01): Two\n  - More of two\n\nWords after the list.\n\n## 2. Work\n\n### M01: Start\n\n- M01.TASK01: Three\n\n#### DEC-01\n\n**Title**\n" +
		"\n#### AMD-01\n\n**Change**\n\n- Changes FR-01\n- **Changed** 2026-01-01\n- **Proposed by** Ana\n- **Proposal source** PR\n" +
		"- **Confirmed by** Eva\n- **Confirmed** 2026-01-02\n- **Source** Talk\n\n**Why** It helps.\n\n#### AMD-02\n\n- **Proposed by** Bob\n"
	hash := func(digit string) string { return "sha256:" + strings.Repeat(digit, 64) }
	entry := func(state, by string) string {
		return "\n> Gate: " + state + "\n> By: " + by + "\n> Date: 2026-01-01\n> Source: PR\n> Reviewed: " + hash("1") + "\n> Bound: " + hash(strconv.Itoa((int(by[0])+len(state))%10)) + "\n"
	}
	ana, amended := entry("approved", "Ana"), entry("proposed AMD-01", "Ana")
	renewed := strings.NewReplacer("2026-01-01", "2026-01-02", "Source: PR", "Source: Talk", hash("3"), hash("7")).Replace(entry("renewal AMD-01", "Eva"))
	header := func(lines string) []TextChange {
		return []TextChange{{Where: "Header", Added: strings.Split(strings.Trim(lines, "\n"), "\n")}}
	}
	line := func(where, removed, added string) TextChange {
		c := TextChange{Where: where}
		if removed != "" {
			c.Removed = []string{removed}
		}
		if added != "" {
			c.Added = []string{added}
		}
		return c
	}
	change := func(old, now string) string { return comparedHeader + strings.Replace(body, old, now, 1) }
	requirements, scope := []string{GateProposed, GateRenew}, []string{GateApproved, GateProposed, GateRenew}
	approved := strings.Replace(comparedHeader, "PENDING", "APPROVED", 1)
	for _, tc := range []struct {
		name, before, after string
		own                 []string
		result              string
		changes             []TextChange
	}{
		{"same", approved + ana, approved + ana, requirements, ComparedSame, nil},
		{"decision", approved + ana, comparedHeader + ana, requirements, ComparedHeader, nil},
		{"amended", approved + ana, strings.Replace(comparedHeader, "PENDING", "RENEWAL REQUIRED", 1) + ana + amended + renewed, requirements, ComparedHeader, nil},
		{"amended with other line endings", approved + ana, strings.ReplaceAll(comparedHeader+ana+amended, "\n", "\r\n"), requirements, ComparedSpacing, nil},
		{"scope approved again", approved + ana, approved + ana + amended + entry("approved", "Bob"), scope, ComparedHeader, nil},
		{"first approval of a scope", approved, approved + ana, scope, ComparedHeader, nil},
		{"decision by hand", approved, strings.Replace(comparedHeader, "PENDING", "Yes", 1), requirements, ComparedChanged, header("> Decision: Yes")},
		{"name by hand", approved + ana, approved + strings.Replace(ana, "Ana", "Bob", 1), requirements, ComparedChanged, []TextChange{line("Header", "> By: Ana", "> By: Bob")}},
		{"approval by hand above", approved + ana, approved + entry("approved", "Bob") + ana, requirements, ComparedChanged, header(entry("approved", "Bob"))},
		{"approval by hand below", approved + ana, approved + ana + entry("approved", "Bob"), requirements, ComparedChanged, header(entry("approved", "Bob"))},
		{"amendment by hand above", approved + ana, approved + amended + ana, requirements, ComparedChanged, header(amended)},
		{"amendment that the record does not declare", approved + ana, approved + ana + entry("proposed AMD-03", "Ana"), requirements, ComparedChanged, header(entry("proposed AMD-03", "Ana"))},
		{"amendment of another person", approved + ana, approved + ana + entry("proposed AMD-01", "Bob"), requirements, ComparedChanged, header(entry("proposed AMD-01", "Bob"))},
		{"amendment on another day", approved + ana, approved + ana + strings.Replace(amended, "2026-01-01", "2026-01-02", 1), requirements, ComparedChanged, header(strings.Replace(amended, "2026-01-01", "2026-01-02", 1))},
		{"amendment from another place", approved + ana, approved + ana + strings.Replace(amended, "Source: PR", "Source: Talk", 1), requirements, ComparedChanged, header(strings.Replace(amended, "Source: PR", "Source: Talk", 1))},
		{"confirmation by the person who proposed", approved + ana, approved + ana + amended + strings.Replace(renewed, "Eva", "Ana", 1), requirements, ComparedChanged, header(strings.Replace(renewed, "Eva", "Ana", 1))},
		{"approval that names an amendment", approved + ana, approved + ana + entry("approved AMD-01", "Bob"), scope, ComparedChanged, header(entry("approved AMD-01", "Bob"))},
		{"decision in a plan", ana, "> Decision: APPROVED\n" + ana, nil, ComparedChanged, header("> Decision: APPROVED")},
		{"amendment in a plan", approved + ana, approved + ana + amended, nil, ComparedChanged, header(amended)},
		{"earlier approval removed", approved + entry("approved", "Bob") + ana, approved + ana, requirements, ComparedChanged,
			[]TextChange{{Where: "Header", Removed: strings.Split(strings.Trim(entry("approved", "Bob"), "\n"), "\n")}}},
		{"line inside an entry", approved + ana, approved + strings.Replace(ana, "> Source", "> Note: Hidden\n> Source", 1), requirements, ComparedChanged, []TextChange{line("Header", "", "> Note: Hidden")}},
		{"scope in an entry", approved + ana, approved + ana + strings.Replace(amended, "> Bound", "> Scope: FR-02 is gone\n> Bound", 1), requirements, ComparedChanged,
			header(strings.Replace(amended, "> Bound", "> Scope: FR-02 is gone\n> Bound", 1))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, changes := compareText([]byte(tc.before+body), []byte(tc.after+body), tc.own)
			if result != tc.result || !reflect.DeepEqual(changes, tc.changes) {
				t.Fatalf("got %s %+v\nwant %s %+v", result, changes, tc.result, tc.changes)
			}
		})
	}
	for _, tc := range []struct {
		name, after, result string
		changes             []TextChange
	}{
		{"entry below the header", comparedHeader + strings.Replace(body, "Words after", "> By: Ana\n\nWords after", 1), ComparedChanged, []TextChange{line("1. Scope", "", "> By: Ana")}},
		{"decision below the header", change("Words after", "> Decision: PENDING\n\nWords after"), ComparedChanged, []TextChange{line("1. Scope", "", "> Decision: PENDING")}},
		{"spaces on an empty line", change("before the list.\n\n", "before the list.\n   \n"), ComparedSpacing, nil},
		{"spaces", change("Words before", " Words  before"), ComparedSpacing, nil},
		{"blank line and line endings", strings.ReplaceAll(comparedHeader+body+"\n", "\n", "\r\n"), ComparedSpacing, nil},
		{"words joined", change("Words before", "Wordsbefore"), ComparedChanged, []TextChange{line("1. Scope", "Words before the list.", "Wordsbefore the list.")}},
		{"section", change("Words after", "Text after"), ComparedChanged, []TextChange{line("1. Scope", "Words after the list.", "Text after the list.")}},
		{"line under a declaration", change("More of two", "Less of two"), ComparedChanged, []TextChange{line("FR-01", "  - More of two", "  - Less of two")}},
		{"plan item", change("Three", "Four"), ComparedChanged, []TextChange{line("M01.TASK01", "- M01.TASK01: Three", "- M01.TASK01: Four")}},
		{"choice", change("**Title**", "**Other**"), ComparedChanged, []TextChange{line("DEC-01", "**Title**", "**Other**")}},
		{"milestone", change("M01: Start", "M01: End"), ComparedChanged, []TextChange{line("M01", "### M01: Start", "### M01: End")}},
		{"declaration removed", change("- G-01: One\n", ""), ComparedChanged, []TextChange{line("G-01", "- G-01: One", "")}},
		{"two in a row", change("- G-01: One\n- FR-01 (G-01): Two\n", "- G-01: Uno\n- FR-01 (G-01): Dos\n"), ComparedChanged,
			[]TextChange{line("G-01", "- G-01: One", "- G-01: Uno"), line("FR-01", "- FR-01 (G-01): Two", "- FR-01 (G-01): Dos")}},
		{"line moved to another declaration", change("- G-01: One\n- FR-01 (G-01): Two\n  - More of two\n", "- G-01: One\n  - More of two\n- FR-01 (G-01): Two\n"), ComparedChanged,
			[]TextChange{line("G-01", "", "  - More of two"), line("FR-01", "  - More of two", "")}},
		{"declaration moved", change("- G-01: One\n- FR-01 (G-01): Two\n  - More of two\n", "- FR-01 (G-01): Two\n  - More of two\n- G-01: One\n"), ComparedChanged,
			[]TextChange{line("G-01", "- G-01: One", ""), line("G-01", "", "- G-01: One")}},
		{"declaration indented into another", change("- FR-01 (G-01): Two\n  - More of two\n", "  - FR-01 (G-01): Two\n  - More of two\n"), ComparedChanged,
			[]TextChange{{Where: "FR-01", Removed: []string{"- FR-01 (G-01): Two", "  - More of two"}}, {Where: "G-01", Added: []string{"  - FR-01 (G-01): Two", "  - More of two"}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, changes := compareText([]byte(comparedHeader+body), []byte(tc.after), requirements)
			if result != tc.result || !reflect.DeepEqual(changes, tc.changes) {
				t.Fatalf("got %s %+v\nwant %s %+v", result, changes, tc.result, tc.changes)
			}
		})
	}
}

// Criteria often share their steps. A change in one of them must not show up
// under another.
func TestCompareSharedSteps(t *testing.T) {
	const steps = "  - When a second guest asks\n  - Then the service refuses\n"
	const before = "## 5. Rules\n\n- FR-01: Refuse\n\n## 7. Criteria\n\n- AC-04: First\n" + steps + "- AC-05: Second\n  - Given another server\n" + steps
	compare := func(after string) []TextChange {
		_, changes := compareText([]byte(before), []byte(strings.Replace(after, "Refuse\n", "Reject\n", 1)), nil)
		return changes
	}
	rule := TextChange{Where: "FR-01", Removed: []string{"- FR-01: Refuse"}, Added: []string{"- FR-01: Reject"}}
	last := []string{"  - When a second guest asks", "  - Then the service refuses"}
	head, _, _ := strings.Cut(before, "- AC-05")
	if got, want := compare(head), []TextChange{rule, {Where: "AC-05", Removed: append([]string{"- AC-05: Second", "  - Given another server"}, last...)}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
	if got, want := compare(before+"- AC-06: Third\n"+steps), []TextChange{rule, {Where: "AC-06", Added: append([]string{"- AC-06: Third"}, last...)}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
}

// A parameter of an outline can have the name of an HTML element that hides
// text. The names below it still count.
func TestCompareBelowAParameter(t *testing.T) {
	const before = "<!-- faber:requirements v6 -->\n## 7. Criteria\n\n- AC-01: One\n\n  #### Scenario Outline: Pick\n\n  - When a guest picks <template>\n  - Then it opens\n\n## 10. Choices\n\nWords.\n\n#### DEC-01\n\nWhy.\n"
	_, changes := compareText([]byte(before), []byte(strings.NewReplacer("Words.", "Text.", "Why.", "Because.").Replace(before)), nil)
	want := []TextChange{{Where: "10. Choices", Removed: []string{"Words."}, Added: []string{"Text."}}, {Where: "DEC-01", Removed: []string{"Why."}, Added: []string{"Because."}}}
	if !reflect.DeepEqual(changes, want) {
		t.Fatalf("got %+v\nwant %+v", changes, want)
	}
}

// A heading keeps the name that a reader sees, also when it is a link.
func TestCompareUnderALinkedHeading(t *testing.T) {
	const before = "## 2. Context\n\n### [Clock](https://example.com/a)\n\nOne.\n\n### See [the lock](https://example.com/b)\n\nTwo.\n\n### ![plan](b.png)\n\nThree.\n"
	_, changes := compareText([]byte(before), []byte(strings.NewReplacer("One.", "Uno.", "Two.", "Dos.", "Three.", "Tres.").Replace(before)), nil)
	want := []TextChange{{Where: "Clock", Removed: []string{"One."}, Added: []string{"Uno."}}, {Where: "See the lock", Removed: []string{"Two."}, Added: []string{"Dos."}},
		{Where: "![plan](b.png)", Removed: []string{"Three."}, Added: []string{"Tres."}}}
	if !reflect.DeepEqual(changes, want) {
		t.Fatalf("got %+v\nwant %+v", changes, want)
	}
}

// Both sides differ in more lines than a table can hold. The answer stays true
// although it no longer looks for the lines in between that both sides keep.
func TestCompareLongText(t *testing.T) {
	var before, after strings.Builder
	for i := range 5000 {
		if i == 2500 {
			before.WriteString("in between\n")
			after.WriteString("in between\n")
		}
		_, _ = fmt.Fprintf(&before, "old %d\n", i)
		_, _ = fmt.Fprintf(&after, "new %d\n", i)
	}
	result, changes := compareText([]byte("## 1. One\nkept\n"+before.String()+"kept too\n"), []byte("## 1. One\nkept\n"+after.String()+"kept too\n"), nil)
	if result != ComparedChanged || len(changes) != 1 || len(changes[0].Removed) != 5001 || len(changes[0].Added) != 5001 {
		t.Fatal(result, len(changes))
	}
}

// FuzzCompareText rebuilds what both versions keep. The order and the holder of
// every line count, or a moved line would look like no change.
func FuzzCompareText(f *testing.F) {
	const steps = "  - When a\n  - Then b\n"
	f.Add(comparedHeader+"\n## 1. A\n\n- FR-01: a\n- FR-02: b\n", comparedHeader+"\n## 1. A\n\n- FR-02: b\n- FR-01: a\n")
	f.Add("a\na\nb\n", "a\nb\nb\r\n\n")
	f.Add("> Gate: approved\n> By: a\n## x\n", "> Gate: approved\n> By: a\n> By: b\n## x")
	f.Add("## 1. A\n- FR-01: a\n- FR-02: b\n  - c\n", "## 1. A\n- FR-01: a\n  - c\n- FR-02: b\n")
	f.Add("## 1. A\n- FR-01: a\n- AC-01: b\n"+steps+"- AC-02: c\n"+steps, "## 1. A\n- FR-01: x\n- AC-01: b\n"+steps)
	f.Add("## 1. A\n- FR-01: a\n- FR-02: b\n", "## 1. A\n- FR-01: a\n  - FR-02: b\n")
	f.Fuzz(func(t *testing.T, before, after string) {
		result, changes := compareText([]byte(before), []byte(after), nil)
		if (result == ComparedSame) != (before == after) || (result == ComparedChanged) != (len(changes) > 0) {
			t.Fatal(result, changes)
		}
		written := func(text string) []textLine {
			return slices.DeleteFunc(authoredLines([]byte(text), false, nil), func(l textLine) bool { return l.text == "" })
		}
		old, now := written(before), written(after)
		if result != ComparedChanged {
			if !slices.EqualFunc(old, now, func(a, b textLine) bool {
				return a.where == b.where && strings.Join(strings.Fields(a.text), " ") == strings.Join(strings.Fields(b.text), " ")
			}) {
				t.Fatalf("%s hides a change\n%q\n%q", result, before, after)
			}
			return
		}
		// Every line that is listed comes from its version, under its holder.
		take := func(lines []textLine, where string, list []string) []textLine {
			for _, text := range list {
				i := slices.IndexFunc(lines, func(l textLine) bool { return l.where == where && l.text == text })
				if i < 0 {
					t.Fatalf("%q is not a line under %q", text, where)
				}
				lines = slices.Delete(slices.Clone(lines), i, i+1)
			}
			return lines
		}
		keptOld, keptNow := old, now
		for _, c := range changes {
			if len(c.Removed)+len(c.Added) == 0 {
				t.Fatal("a change without lines")
			}
			keptOld, keptNow = take(keptOld, c.Where, c.Removed), take(keptNow, c.Where, c.Added)
		}
		count := func(lines []textLine) map[string]int {
			total := map[string]int{}
			for _, l := range lines {
				total[l.where+"\x00"+l.text]++
			}
			return total
		}
		if !maps.Equal(count(keptOld), count(keptNow)) {
			t.Fatalf("the rest differs\n%v\n%v", keptOld, keptNow)
		}
		// Two versions can keep as many lines as their longest common run in the
		// same order. Keeping more means that a moved line was not listed.
		if longest := commonRun(old, now); len(keptOld) != longest {
			t.Fatalf("%d lines are not listed, and only %d are in both versions in the same order\n%q\n%q", len(keptOld), longest, before, after)
		}
	})
}

// commonRun measures the longest common run of lines on its own.
func commonRun(old, now []textLine) int {
	row := make([]int, len(now)+1)
	for _, a := range old {
		corner := 0
		for j, b := range now {
			above := row[j+1]
			if a.where == b.where && a.text == b.text {
				row[j+1] = corner + 1
			} else {
				row[j+1] = max(above, row[j])
			}
			corner = above
		}
	}
	return row[len(now)]
}

func TestCommonLinesIsLongest(t *testing.T) {
	lines := func(s string) (out []textLine) {
		for _, r := range s {
			out = append(out, textLine{text: string(r)})
		}
		return out
	}
	for _, tc := range []struct {
		old, now string
		want     int
	}{{"", "a", 0}, {"abc", "abc", 3}, {"abcbdab", "bdcaba", 4}, {"xaxbxc", "abc", 3}, {"abc", "xyz", 0}} {
		pairs := commonLines(lines(tc.old), lines(tc.now))
		if len(pairs) != tc.want {
			t.Fatalf("%q %q: %v, want %d pairs", tc.old, tc.now, pairs, tc.want)
		}
		if !slices.IsSortedFunc(pairs, func(a, b [2]int) int { return max(a[0]-b[0], a[1]-b[1]) }) {
			t.Fatal(pairs)
		}
		for _, p := range pairs {
			if tc.old[p[0]] != tc.now[p[1]] {
				t.Fatal(pairs)
			}
		}
	}
}
