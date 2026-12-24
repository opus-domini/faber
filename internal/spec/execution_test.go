package spec_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/internal/spec"
)

// executing is a project with an approved plan of one milestone and the two
// final checks, and an execution without evidence.
func executing(t *testing.T) project {
	t.Helper()
	p := newProject(t)
	p.draft(spec.Requirements)
	p.draft(spec.Plan)
	p.draft(spec.Execution)
	return p
}

// readable gives the record after a check that its state is recognized.
func (p project) readable() *spec.Document {
	p.t.Helper()
	d := p.document(spec.Execution)
	if !d.Valid() {
		p.t.Fatalf("invalid record: %v\n%s", issues(d), d.Source())
	}
	return d
}

func op(name, text string, ids ...string) spec.EntryEdit {
	return spec.EntryEdit{Op: name, IDs: ids, Text: text}
}

func title(text string) spec.EntryEdit { return spec.EntryEdit{Op: "title", Text: text} }

// entry is what one call records: a title and one operation, with its IDs.
func entry(title, op, text string, ids ...string) []spec.EntryEdit {
	return []spec.EntryEdit{{Op: "title", Text: title}, {Op: op, IDs: ids, Text: text}}
}

func (p project) tryRecord(edits ...spec.EntryEdit) (spec.Edit, error) {
	p.t.Helper()
	r := p.inspect()
	return r.Record(p.root, spec.Change{Expected: r.Records[spec.Execution].Digest, Revision: "abc1234"}, edits)
}

func (p project) record(edits ...spec.EntryEdit) spec.Edit {
	p.t.Helper()
	edit, err := p.tryRecord(edits...)
	if err != nil {
		p.t.Fatal(err)
	}
	return edit
}

// finish does and checks all the work of the first milestone.
func finish(title, text string) []spec.EntryEdit {
	return append(entry(title, "done", "", "M01.TASK01"), spec.EntryEdit{Op: "pass", IDs: []string{"M01.VAL01", "M01.CLOSE01"}, Text: text})
}

func TestExecutionStartsWithEveryItemOpen(t *testing.T) {
	p := executing(t)
	body := p.read(spec.Execution)
	const want = `## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Confirm timeouts | 0 of 3 | M01.TASK01, M01.VAL01, M01.CLOSE01 |
| FINAL: Final Validation | 0 of 2 | FINAL01, FINAL02 |

### M01: Confirm timeouts

- [ ] M01.TASK01: Confirm timeouts
- [ ] M01.VAL01 (AC-01): Confirm timeouts
- [ ] M01.CLOSE01: Confirm timeouts

### FINAL: Final Validation

- [ ] FINAL01: Verify all criteria against the final revision
- [ ] FINAL02: Verify that the documentation and the open risks match the result

## 2. Evidence
`
	if !strings.HasSuffix(body, want) {
		t.Fatalf("got\n%s", body)
	}
	if d := p.readable(); len(d.Evidence) != 0 || len(d.Limits) != 0 {
		t.Fatal("a new record came with evidence", d.Evidence, d.Limits)
	}
}

// One entry follows the other through a failure, a reopening and a repair. The
// record is what a person reads, so the whole of it is compared.
func TestExecutionHistory(t *testing.T) {
	p := executing(t)
	req, plan := p.read(spec.Requirements), p.read(spec.Plan)
	today := time.Now().Format(time.DateOnly)
	p.record(title("The deadline itself is refused"),
		op("text", "Run on one clock.\n\n```sh\nmake test # EV-001\n```"),
		op("pass", "`make test`: 12 passed.", "M01.VAL01"),
		op("limit", "one time zone only.", "M01.VAL01"),
		op("done", "", "M01.TASK01"))
	p.record(title("The milestone is closed and the suite is green"),
		op("pass", "Both callers agree.", "M01.CLOSE01"),
		op("pass", "`make ci`: green.", "FINAL02", "FINAL01"))
	p.record(title("The check drops the hour"),
		op("reopen", "It compares the day only, as EV-001 did not say.", "M01.VAL01", "M01.TASK01"))
	p.record(title("The hour is still dropped"), op("fail", "11 passed and 1 failed.", "M01.VAL01"))
	edit := p.record(title("The hour counts"),
		op("done", "", "M01.TASK01"),
		op("pass", "`make test`: 13 passed.", "M01.VAL01"),
		spec.EntryEdit{Op: "lift", Entries: []string{"EV-001"}, IDs: []string{"M01.VAL01"}, Text: "ran in three time zones."},
		spec.EntryEdit{Op: "correct", Entries: []string{"EV-001"}, Text: "the suite had 11 tests, not 12."})

	want := `## 1. Progress

<!-- Faber computes this section from the plan and section 2. -->

| Milestone | Done | Open |
| --- | ---: | --- |
| M01: Confirm timeouts | 2 of 3 | M01.CLOSE01 |
| FINAL: Final Validation | 0 of 2 | FINAL01, FINAL02 |

### M01: Confirm timeouts

- [x] M01.TASK01: Confirm timeouts · [EV-005](#ev-005)
- [x] M01.VAL01 (AC-01): Confirm timeouts · [EV-005](#ev-005)
- [ ] M01.CLOSE01: Confirm timeouts · reopened in [EV-003](#ev-003)

### FINAL: Final Validation

- [ ] FINAL01: Verify all criteria against the final revision · reopened in [EV-003](#ev-003)
- [ ] FINAL02: Verify that the documentation and the open risks match the result · reopened in [EV-003](#ev-003)

## 2. Evidence

### EV-001

**The deadline itself is refused**

- **Recorded** DAY on abc1234
- **Done** M01.TASK01
- **Passed** M01.VAL01: ` + "`make test`" + `: 12 passed.
- **Limit** M01.VAL01: one time zone only.

Run on one clock.

` + "```sh\nmake test # EV-001\n```" + `

### EV-002

**The milestone is closed and the suite is green**

- **Recorded** DAY on abc1234
- **Passed** M01.CLOSE01: Both callers agree.
- **Passed** FINAL01, FINAL02: ` + "`make ci`" + `: green.

### EV-003

**The check drops the hour**

- **Recorded** DAY on abc1234
- **Reopened** M01.TASK01, M01.VAL01: It compares the day only, as [EV-001](#ev-001) did not say.
- **Also reopened** M01.CLOSE01, FINAL01, FINAL02

### EV-004

**The hour is still dropped**

- **Recorded** DAY on abc1234
- **Failed** M01.VAL01: 11 passed and 1 failed.

### EV-005

**The hour counts**

- **Recorded** DAY on abc1234
- **Repairs** [EV-003](#ev-003), [EV-004](#ev-004)
- **Done** M01.TASK01
- **Passed** M01.VAL01: ` + "`make test`" + `: 13 passed.
- **Lifted** [EV-001](#ev-001) M01.VAL01: ran in three time zones.
- **Corrects** [EV-001](#ev-001): the suite had 11 tests, not 12.
`
	body := p.read(spec.Execution)
	if !strings.HasSuffix(body, strings.ReplaceAll(want, "DAY", today)) {
		t.Fatalf("got\n%s", body)
	}
	if p.read(spec.Requirements) != req || p.read(spec.Plan) != plan {
		t.Fatal("recording changed the plan or the requirements")
	}
	lines := strings.Split(body, "\n")
	for _, u := range edit.Updates {
		if !u.Checked || !strings.HasPrefix(lines[u.Line-1], "- [x] "+u.ID) {
			t.Error("wrong update", u, lines[u.Line-1])
		}
	}
	r := p.inspect()
	task, closure := r.Records[spec.Plan].Items[0], r.Records[spec.Plan].Items[2]
	if len(edit.Updates) != 2 || !task.Checked || task.Outcome != "Done" || task.Entry != "EV-005" || closure.Checked || closure.Outcome != "Also reopened" || closure.Entry != "EV-003" {
		t.Fatalf("%+v %+v %+v", edit.Updates, task, closure)
	}
	if limits := r.Records[spec.Execution].Limits; len(limits) != 0 {
		t.Fatal("a lifted limit still stands", limits)
	}
}

func TestExecutionRefusesWhatTheHistoryDoesNotAllow(t *testing.T) {
	p := executing(t)
	p.record(title("The deadline is refused"), op("done", "", "M01.TASK01"), op("limit", "one time zone.", "M01.TASK01"))
	before := p.read(spec.Execution)
	lift := func(entry, id string) spec.EntryEdit {
		return spec.EntryEdit{Op: "lift", Entries: []string{entry}, IDs: []string{id}, Text: "ran in two."}
	}
	for name, tc := range map[string]struct {
		why  string
		edit []spec.EntryEdit
	}{
		"no title":                    {"title", []spec.EntryEdit{op("pass", "Ran.", "M01.VAL01")}},
		"two titles":                  {"one title", []spec.EntryEdit{title("One"), title("Two"), op("pass", "Ran.", "M01.VAL01")}},
		"a title alone":               {"at least one item", []spec.EntryEdit{title("One")}},
		"ids on a text":               {"takes only a text", []spec.EntryEdit{title("One"), op("text", "Ran.", "M01"), op("pass", "Ran.", "M01.VAL01")}},
		"an unknown operation":        {"choose title, text, done", []spec.EntryEdit{title("One"), op("complete", "Ran.", "M01.VAL01")}},
		"an unknown item":             {"the plan has no M02.VAL01", []spec.EntryEdit{title("One"), op("pass", "Ran.", "M02.VAL01")}},
		"no items":                    {"subjects", []spec.EntryEdit{title("One"), op("pass", "Ran.")}},
		"a check without a result":    {"say what was seen", []spec.EntryEdit{title("One"), op("pass", "", "M01.VAL01")}},
		"a reopening without a cause": {"say what was seen", []spec.EntryEdit{title("One"), op("reopen", "", "M01.TASK01")}},
		"a check that is done":        {"is a check", []spec.EntryEdit{title("One"), op("done", "", "M01.VAL01")}},
		"a task that passes":          {"is a task", []spec.EntryEdit{title("One"), op("pass", "Ran.", "M01.TASK01")}},
		"a task done twice":           {"already marked", []spec.EntryEdit{title("One"), op("done", "", "M01.TASK01")}},
		"a repeated item":             {"repeated", []spec.EntryEdit{title("One"), op("pass", "Ran.", "M01.VAL01", "M01.VAL01")}},
		"two results for one item":    {"two results", []spec.EntryEdit{title("One"), op("pass", "Ran.", "M01.VAL01"), op("fail", "Ran.", "M01.VAL01")}},
		"an open item reopened":       {"nothing to reopen", []spec.EntryEdit{title("One"), op("reopen", "Broke.", "M01.VAL01")}},
		"one wrong line of two":       {"already marked", []spec.EntryEdit{title("One"), op("pass", "Ran.", "M01.VAL01"), op("done", "", "M01.TASK01")}},
		"a closure over open work":    {"M01.CLOSE01 needs M01.VAL01 first", []spec.EntryEdit{title("One"), op("pass", "Ran.", "M01.CLOSE01")}},
		"a limit without its text":    {"text of the same line", []spec.EntryEdit{title("One"), op("limit", "", "M01.VAL01"), op("text", "Ran.")}},
		"a limit on a milestone":      {"the plan has no M01", []spec.EntryEdit{title("One"), op("limit", "one zone.", "M01")}},
		"a limit nobody stated":       {"no limit that still stands", []spec.EntryEdit{title("One"), lift("EV-001", "M01.VAL01")}},
		"a limit of a later entry":    {"no limit that still stands", []spec.EntryEdit{title("One"), lift("EV-002", "M01.TASK01")}},
		"a correction of itself":      {"no earlier EV-002", []spec.EntryEdit{title("One"), {Op: "correct", Entries: []string{"EV-002"}, Text: "No."}}},
		"a correction with items":     {"subjects", []spec.EntryEdit{title("One"), {Op: "correct", Entries: []string{"EV-001"}, IDs: []string{"M01"}, Text: "No."}}},
		"an unknown milestone":        {"the plan has no M02", []spec.EntryEdit{title("One"), op("observe", "Ran.", "M01", "M02")}},
	} {
		_, err := p.tryRecord(tc.edit...)
		if err == nil || !strings.Contains(err.Error(), tc.why) {
			t.Errorf("%s: want %q, got %v", name, tc.why, err)
		}
		if p.read(spec.Execution) != before {
			t.Fatalf("%s changed the record", name)
		}
	}
	p.record(title("The check ran"), op("pass", "Ran.", "M01.VAL01"))
	if _, err := p.tryRecord(title("The check broke"), op("fail", "Broke.", "M01.VAL01")); err == nil || !strings.Contains(err.Error(), "M01.VAL01 is marked. Reopen it, with what failed") {
		t.Error("a marked check failed without a reopening:", err)
	}
}

// What a reopening takes along follows from the plan, so nobody lists it.
func TestReopeningTakesTheClosureAndTheFinalChecksAlong(t *testing.T) {
	closed := func(t *testing.T) project {
		p := executing(t)
		p.record(finish("Closed", "Ran.")...)
		p.record(title("Integrated"), op("pass", "Ran.", "FINAL01"))
		return p
	}
	also := func(p project, edits ...spec.EntryEdit) []string {
		p.t.Helper()
		p.record(append(edits, title("Broken"))...)
		d := p.readable()
		for _, o := range d.Evidence[len(d.Evidence)-1].Outcomes {
			if o.Word == "Also reopened" {
				return o.IDs
			}
		}
		return nil
	}
	if got := also(closed(t), op("reopen", "Broke.", "M01.TASK01")); !slices.Equal(got, []string{"M01.CLOSE01", "FINAL01"}) {
		t.Error("work:", got)
	}
	if got := also(closed(t), op("reopen", "Broke.", "M01.CLOSE01")); !slices.Equal(got, []string{"FINAL01"}) {
		t.Error("a closure:", got)
	}
	if got := also(closed(t), op("reopen", "Broke.", "FINAL01")); got != nil {
		t.Error("a final check:", got)
	}
	if got := also(closed(t), op("reopen", "Broke.", "M01.TASK01"), op("reopen", "Broke too.", "M01.CLOSE01", "FINAL01")); got != nil {
		t.Error("all stated with their cause:", got)
	}
	// A newer result keeps the final check out of the cascade.
	if got := also(closed(t), op("reopen", "Broke.", "M01.CLOSE01"), op("pass", "Ran after it.", "FINAL01")); got != nil {
		t.Error("a check that ran again:", got)
	}
}

func TestExecutionLimitsStandUntilLifted(t *testing.T) {
	p := executing(t)
	p.record(title("One zone"), op("done", "", "M01.TASK01"), op("limit", "one time zone.", "M01.VAL01", "M01.TASK01"), op("limit", "no load.", "FINAL01"))
	p.record(title("Two zones"), spec.EntryEdit{Op: "lift", Entries: []string{"EV-001"}, IDs: []string{"M01.TASK01"}, Text: "ran in two."})
	d := p.readable()
	if len(d.Limits) != 2 || !slices.Equal(d.Limits[0].IDs, []string{"M01.VAL01"}) || d.Limits[0].Entry != "EV-001" || d.Limits[1].Text != "no load." {
		t.Fatalf("%+v", d.Limits)
	}
	const shown = "| FINAL: Final Validation | 0 of 2 | FINAL01, FINAL02 |\n\n" +
		"- **Limit** M01.VAL01: one time zone. · [EV-001](#ev-001)\n- **Limit** FINAL01: no load. · [EV-001](#ev-001)\n\n### M01"
	if !strings.Contains(d.Source(), shown) {
		t.Fatal(d.Source())
	}
}

// Every hand edit that would make the record say something else is refused.
func TestExecutionRefusesTamperedHistory(t *testing.T) {
	p := executing(t)
	p.record(title("The deadline is refused"), op("done", "", "M01.TASK01"), op("pass", "Ran.", "M01.VAL01"), op("limit", "one zone.", "M01.VAL01"))
	p.record(title("The hour is dropped"), op("reopen", "It compares the day.", "M01.VAL01"))
	p.record(title("The hour counts"), op("pass", "Ran again.", "M01.VAL01"))
	body := p.read(spec.Execution)
	for _, pair := range [][2]string{
		{"### EV-002", "### EV-009"},
		{"### EV-003", "### EV-002"},
		{"- **Repairs** [EV-002](#ev-002)\n", ""},
		{"- **Repairs** [EV-002](#ev-002)", "- **Repairs** [EV-001](#ev-001)"},
		{"- **Reopened** M01.VAL01: It compares the day.\n", ""},
		{"- **Reopened** M01.VAL01", "- **Reopened** M02.VAL01"},
		{"- **Reopened** M01.VAL01", "- **Broke** M01.VAL01"},
		{"- **Reopened** M01.VAL01: It", "- **Reopened** M01.VAL01 it"},
		{"**The hour counts**", "The hour counts"},
		{"**The hour counts**", "**The hour** counts"},
		{"**The hour counts**", "**" + strings.Repeat("long ", 21) + "title**"},
		{"## 2. Evidence\n", "## 2. Evidence\n\nA note.\n"},
		{"## 2. Evidence", "## 2. Proof"},
		{"Ran again.", "Ran <b>again</b>."},
		{"Ran again.\n", "Ran again.\n- a loose item\n"},
		{"Ran again.\n", "Ran again.\n\n~~~\nleft open\n"},
		{"Ran again.\n", "Ran again.\n\nSee:\n\n- [x] M01.CLOSE01\n"},
		{"Ran again.\n", "Ran again.\n\n#### A heading\n"},
	} {
		if !strings.Contains(body, pair[0]) {
			t.Fatalf("the record has no %q\n%s", pair[0], body)
		}
		p.write(spec.Execution, strings.Replace(body, pair[0], pair[1], 1))
		r := p.inspect()
		if d := r.Records[spec.Execution]; d.State != markdown.Invalid || len(d.Issues) == 0 || spec.Summarize(r).Plan {
			t.Errorf("trusted %q", pair)
		}
	}
	p.write(spec.Execution, strings.Replace(body, "### EV-001", "### EV-007", 1))
	if got := issues(p.document(spec.Execution)); !slices.Equal(got, []string{"event: Expected EV-001 here. Entries follow each other and none is removed"}) {
		t.Error(got)
	}
}

// Section 1 follows from the plan and the log. An edit there says nothing, so
// the record is only out of date and the next entry writes the section again.
func TestExecutionWritesItsProgressAgain(t *testing.T) {
	p := executing(t)
	p.record(title("The deadline is refused"), op("done", "", "M01.TASK01"), op("pass", "Ran.", "M01.VAL01"), op("limit", "one zone.", "M01.VAL01"))
	body := p.read(spec.Execution)
	for _, tc := range []struct{ old, new, dropped string }{
		{"- [ ] M01.CLOSE01", "- [x] M01.CLOSE01", "- [x] M01.CLOSE01: Confirm timeouts"},
		{"| 2 of 3 |", "| 3 of 3 |", "| M01: Confirm timeouts | 3 of 3 | M01.CLOSE01 |"},
		{"(AC-01): Confirm timeouts", "(AC-01): Ignore timeouts", "- [x] M01.VAL01 (AC-01): Ignore timeouts · [EV-001](#ev-001)"},
		{"- **Limit** M01.VAL01: one zone. · [EV-001](#ev-001)\n\n", "", ""},
		{"### FINAL: Final Validation", "A note.\n\n### FINAL: Final Validation", "A note."},
	} {
		if !strings.Contains(body, tc.old) {
			t.Fatalf("the record has no %q\n%s", tc.old, body)
		}
		p.write(spec.Execution, strings.Replace(body, tc.old, tc.new, 1))
		r := p.inspect()
		if d := r.Records[spec.Execution]; d.State != markdown.Partial || len(d.Issues) != 1 || d.Issues[0].Code != "computed" || d.Issues[0].Line < 12 {
			t.Errorf("%q: %s %v", tc.new, d.State, d.Issues)
		}
		edit := p.record(entry("Looked again", "observe", "Nothing changed.", "M01")...)
		var want []string
		if tc.dropped != "" {
			want = []string{tc.dropped}
		}
		section, _, _ := strings.Cut(body, "## 2.")
		if !slices.Equal(edit.Dropped, want) || !strings.HasPrefix(p.read(spec.Execution), section) {
			t.Errorf("%q: dropped %q", tc.new, edit.Dropped)
		}
	}
	// The way a file is wrapped or spaced is no difference.
	p.write(spec.Execution, strings.Replace(body, "| --- | ---: | --- |", "|-----------|------:|:--|", 1))
	if d := p.document(spec.Execution); !d.Valid() {
		t.Error("a formatter broke the record", d.Issues)
	}
}

func TestExecutionRefusesConcurrentEdits(t *testing.T) {
	p := executing(t)
	r := p.inspect()
	for _, kind := range []string{spec.Plan, spec.Requirements, spec.Execution} {
		before := p.read(kind)
		p.write(kind, before+"\n")
		_, err := r.Record(p.root, spec.Change{Expected: r.Records[spec.Execution].Digest}, entry("Ran", "observe", "Ran.", "M01"))
		if err == nil || p.read(kind) != before+"\n" {
			t.Errorf("overwrote a concurrent edit to %s", kind)
		}
		if kind != spec.Execution && p.document(spec.Execution).Valid() {
			t.Error("accepted a stale baseline", kind)
		}
		p.write(kind, before)
	}
}

// The text of an entry is Markdown. It keeps what the author wrote, and it can
// neither hide something nor look like a part of the record.
func TestExecutionKeepsTheTextOfAnEntry(t *testing.T) {
	for _, text := range []string{
		"Read `_x_`, *twice* and [the guide](../guide.md) at <https://example.com>.",
		"One.\n\n- first: EV-9\n- second\n\nLast · with a dot.",
		"The output:\n\n```text\n### EV-002\n\n- [x] M01.VAL01\n<b>\n## 2. Evidence\n```",
		"Escaped \\<b> and \\# and 1\\. stay.",
		"Per run:\n\n| Run | Result |\n| --- | ---: |\n| `a` | 3 of 3 |\n| b | 2 of 3 |\n\nEnd.",
		"A tab\tand an emoji 👩\u200d💻.",
	} {
		p := executing(t)
		p.record(title("Kept `as written`"), op("observe", "Ran.", "M01"), op("text", text))
		p.record(title("After it"), op("observe", "Ran.", "FINAL"))
		if e := p.readable().Evidence[0]; e.Text != text || e.Title != "Kept `as written`" {
			t.Errorf("want %q, got %q", text, e.Text)
		}
	}
	for _, text := range []string{
		"<b>bold</b>", "Hidden <!-- note -->", "![image](x.png)", "# Heading", "Setext\n===", "- opens with a list",
		"| a | b |\n| - | - |\n| 1 | <b>2</b> |", "Do:\n\n- [ ] this", "```\nleft open", "Ran.\n\n<div>\n\n### EV-002", "\u200b", "...", "&hellip;",
		"Ran.\n\n[ref]: https://example.com", "Ran.\n\n---",
	} {
		p := executing(t)
		before := p.read(spec.Execution)
		if _, err := p.tryRecord(title("Refused"), op("observe", "Ran.", "M01"), op("text", text)); err == nil || p.read(spec.Execution) != before {
			t.Errorf("accepted the text %q: %v", text, err)
		}
		if _, err := p.tryRecord(title("Refused"), op("observe", text, "M01")); err == nil || p.read(spec.Execution) != before {
			t.Errorf("accepted the line %q: %v", text, err)
		}
	}
	for _, name := range []string{"", "Two\nlines", "**Bold**", "Hidden <!-- x -->", strings.Repeat("a", 101), "..."} {
		p := executing(t)
		if _, err := p.tryRecord(title(name), op("observe", "Ran.", "M01")); err == nil {
			t.Errorf("accepted the title %q", name)
		}
	}
}

func TestCorrectionsStandBesideTheMarksTheyConcern(t *testing.T) {
	p := executing(t)
	p.record(title("The deadline itself is refused"), op("pass", "`make test`: 12 passed.", "M01.VAL01"), op("done", "", "M01.TASK01"))
	fix := func(text string) spec.EntryEdit {
		return spec.EntryEdit{Op: "correct", Entries: []string{"EV-001"}, Text: text}
	}
	p.record(title("The count was wrong"), fix("the suite had 11 tests, not 12."))
	p.record(title("The command was wrong too"), fix("it was `make check`."), fix("it ran twice."))
	const corrected = "(AC-01): Confirm timeouts · [EV-001](#ev-001), corrected in [EV-002](#ev-002), [EV-003](#ev-003)\n"
	if body := p.read(spec.Execution); !strings.Contains(body, corrected) {
		t.Fatal(body)
	}
	// A newer result stands on its own.
	p.record(title("The suite passes again"), op("pass", "`make check`: 13 passed.", "M01.VAL01"))
	body := p.read(spec.Execution)
	if strings.Contains(body, corrected) || !strings.Contains(body, "(AC-01): Confirm timeouts · [EV-004](#ev-004)\n") ||
		!strings.Contains(body, "M01.TASK01: Confirm timeouts · [EV-001](#ev-001), corrected in") {
		t.Fatal(body)
	}
}

func TestExecutionLinksEarlierEntries(t *testing.T) {
	p := executing(t)
	p.record(title("First"), op("observe", "Ran.", "M01"))
	p.record(title("Second"), op("observe", "Repeats EV-001 and [EV-001](#ev-001), not `EV-001`, EV-002 or REV-001.", "M01"))
	const want = "Repeats [EV-001](#ev-001) and [EV-001](#ev-001), not `EV-001`, EV-002 or REV-001."
	if got := p.readable().Evidence[1].Outcomes[0].Text; got != want {
		t.Fatal(got)
	}
}

func TestExecutionInPortuguese(t *testing.T) {
	p := newProject(t)
	p.draft(spec.Requirements)
	p.draft(spec.Plan)
	p.approve(spec.Plan)
	if err := (spec.Record{ID: id, Kind: spec.Execution}).Create(p.root, spec.Options{Language: "pt-BR"}, false); err != nil {
		t.Fatal(err)
	}
	p.record(title("O prazo é respeitado"), op("done", "", "M01.TASK01"), op("pass", "Rodou.", "M01.VAL01"))
	p.record(title("A hora some"), op("reopen", "Compara só o dia.", "M01.TASK01"))
	p.record(title("Ainda some"), op("fail", "Não passou.", "FINAL01"))
	d := p.readable()
	for _, want := range []string{
		"## 1. Progresso\n\n<!-- O Faber calcula esta seção a partir do plano e da seção 2. -->\n\n| Marco | Feito | Em aberto |", "| 1 de 3 | M01.TASK01, M01.CLOSE01 |", "· reaberto em [EV-002](#ev-002)",
		"· falhou em [EV-003](#ev-003)", "\n## 2. Evidências\n", "- **Reopened** M01.TASK01: Compara só o dia.",
	} {
		if !strings.Contains(d.Source(), want) {
			t.Errorf("no %q in\n%s", want, d.Source())
		}
	}
}

// A repair answers for the reopening and for every attempt that failed since.
func TestRepairsNameEveryOpenCause(t *testing.T) {
	p := executing(t)
	p.record(finish("Closed", "Ran.")...)
	p.record(title("Broken"), op("reopen", "Broke.", "M01.VAL01"))
	p.record(title("Still broken"), op("fail", "Broke again.", "M01.VAL01"))
	p.record(title("Fixed"), op("pass", "Ran.", "M01.VAL01"))
	p.record(title("Closed again"), op("pass", "Ran.", "M01.CLOSE01", "M01.VAL01"))
	p.record(title("Broken once more"), op("reopen", "Broke.", "M01.CLOSE01"))
	p.record(title("Fixed once more"), op("pass", "Ran.", "M01.CLOSE01"))
	var got []string
	for _, e := range p.readable().Evidence {
		got = append(got, strings.Join(e.Repairs, " "))
	}
	if want := []string{"", "", "", "EV-002 EV-003", "", "", "EV-006"}; !slices.Equal(got, want) {
		t.Fatalf("want %q, got %q", want, got)
	}
}
