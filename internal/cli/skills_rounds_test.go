package cli

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"

	"github.com/opus-domini/faber/internal/spec"
)

const (
	reviewIndexRead = "review show <id> --index --json"
	reviewItemRead  = "review show <id> --item <subject> --json"
)

// Exercise the entries of evidence and the evaluations through the installed
// examples, from a blocked review to its approval.
func (s *installedCommands) records() {
	t := s.t
	first := s.run("execution show <id>")
	cliResult(t, 1, s.args("execution new <id> --json")...)
	assertFile(t, s.record("execution"), first)
	s.event(s.sample("execution", 1))
	for _, action := range []string{"done", "pass", "limit"} {
		s.cover("execution record", "item", action)
	}
	s.cover("execution record", "EV", "title")
	s.event(`[{"op":"title","text":"The milestone is closed"},{"op":"pass","ids":["M01.CLOSE01"],"text":"The clock test passed."},
{"op":"pass","ids":["FINAL01","FINAL02"],"text":"The integration test passed."}]`)

	s.run("review list")
	s.run("review new <id> --json")
	s.cover("review new", "review", "new")
	draft := s.run("review show <id>")
	cliResult(t, 1, s.args("review new <id> --json")...)
	assertFile(t, s.record("review"), draft)
	cliResult(t, 1, s.args("review check <id>")...)
	if f := s.readReview(reviewIndexRead); f.NextFinding != "REV-001" || len(f.Evaluations) != 0 {
		t.Fatal(f)
	}
	s.cover("review show", "EVAL", "index")
	s.blockAndRepair()
	s.approveRepair()
}

func (s *installedCommands) readReview(command string) spec.ReviewFocus {
	s.t.Helper()
	var focus spec.ReviewFocus
	raw := s.run(command)
	if err := json.Unmarshal([]byte(raw), &focus); err != nil || focus.ID != s.values["<id>"] || focus.Path != "specs/"+focus.ID+"/review.md" || focus.Digest != digest(s.run("review show <id>")) {
		s.t.Fatal(err, raw)
	}
	return focus
}

func (s *installedCommands) reviewItem(id string) spec.ReviewItem {
	s.t.Helper()
	s.values["<subject>"] = id
	f := s.readReview(reviewItemRead)
	if f.Item == nil || f.Item.ID != id {
		s.t.Fatal(f)
	}
	s.cover("review show", "EVAL", "item")
	return *f.Item
}

// evaluation records one with the two calls that the skill shows.
func (s *installedCommands) evaluation(input string) spec.Edit {
	t := s.t
	t.Helper()
	state := s.summary()
	s.values["<review>"], s.values["<project>"] = state.Records[spec.Review].Digest, state.Project
	before, tree := s.run("review show <id>"), projectTree(t)
	const cmd = `review record <id> --expect <review> --read "<project>" --input -`
	preview := callEdit(t, 0, input, s.args(cmd+" --dry-run --json")...)
	if !maps.Equal(tree, projectTree(t)) {
		t.Fatal("the preview changed the project")
	}
	reply := callEdit(t, 0, input, s.args(cmd+" --json")...)
	if strings.Replace(preview, `"dry_run": true`, `"dry_run": false`, 1) != reply {
		t.Fatal("the preview differs from the record", preview, reply)
	}
	var edit spec.Edit
	if err := json.Unmarshal([]byte(reply), &edit); err != nil {
		t.Fatal(err)
	}
	s.run("review check <id>")
	after := s.run("review show <id>")
	_, old, _ := strings.Cut(before, "## 2. Evaluations")
	if !strings.Contains(after, strings.TrimRight(old, "\n")) || strings.Count(after, "\n### EVAL-") != strings.Count(before, "\n### EVAL-")+1 {
		t.Fatal(after)
	}
	// Nothing is lost to a second writer who holds the old digest.
	callEdit(t, 1, input, s.args(cmd+" --json")...)
	assertFile(t, s.record("review"), after)
	var requests []spec.ReviewEdit
	if err := json.Unmarshal([]byte(input), &requests); err != nil {
		t.Fatal(err)
	}
	for _, op := range requests {
		subject := "EVAL"
		switch {
		case strings.HasPrefix(strings.Join(op.IDs, ""), "AC"):
			subject = "AC"
		case len(op.IDs) > 0:
			subject = "REV"
		}
		s.cover("review record", subject, op.Op)
	}
	return edit
}

func (s *installedCommands) blockAndRepair() {
	t := s.t
	blocked := s.sample("review", 1)
	s.evaluation(blocked)
	state := s.summary()
	if state.Latest == nil || state.Latest.Verdict != "BLOCKED" || !slices.Equal(state.Latest.Open, []string{"REV-001"}) || state.NextFinding != "REV-002" {
		t.Fatal(state)
	}
	if item := s.reviewItem("REV-001"); !strings.Contains(item.Source, "A request at noon returns 0.") || len(item.Statements) != 1 {
		t.Fatal(item)
	}
	body := s.run("review show <id>")
	if !strings.Contains(body, "[EV-001](execution.md#ev-001) tested 11:59") {
		t.Fatal(body)
	}

	s.event(`[{"op":"title","text":"Noon is still accepted"},{"op":"reopen","ids":["M01.VAL01"],"findings":["REV-001"],"text":"The cutoff test missed noon."}]`)
	s.cover("execution record", "item", "reopen")
	if ids := s.summary().OpenItems; !slices.Equal(ids, []string{"M01.VAL01", "M01.CLOSE01", "FINAL01", "FINAL02"}) {
		t.Fatal(ids)
	}
	s.event(`[{"op":"title","text":"The repair is incomplete"},{"op":"fail","ids":["M01.VAL01"],"text":"Noon passed once."},{"op":"text","text":"Two runs:\n\n- noon refused\n- noon accepted"}]`)
	s.cover("execution record", "item", "fail")
	s.cover("execution record", "EV", "text")
	s.event(`[{"op":"title","text":"Noon is refused"},{"op":"pass","ids":["M01.VAL01","M01.CLOSE01"],"findings":["REV-001"],"text":"The repaired check rejects noon."},
{"op":"pass","ids":["FINAL01","FINAL02"],"text":"The suite passed again."},{"op":"lift","entries":["EV-001"],"ids":["M01.VAL01"],"text":"ran in three time zones."}]`)
	s.cover("execution record", "item", "lift")
	s.event(`[{"op":"title","text":"The local clock was UTC"},{"op":"observe","ids":["M01"],"text":"The local clock was UTC."}]`)
	s.cover("execution record", "group", "observe")
	s.event(`[{"op":"title","text":"The clock was simulated"},{"op":"correct","entries":["EV-006"],"text":"The simulated clock was UTC."}]`)
	s.cover("execution record", "EV", "correct")
	execution := s.run("execution show <id>")
	if strings.Count(execution, " (REV-001): ") != 2 || !strings.Contains(execution, "- **Repairs** [EV-003](#ev-003), [EV-004](#ev-004)\n") ||
		!strings.Contains(execution, "- **Corrects** [EV-006](#ev-006): The simulated clock was UTC.") || strings.Contains(strings.Split(execution, "## 2. Evidence")[0], "**Limit**") {
		t.Fatal(execution)
	}
	// Evidence of a repair closes the checks and never the finding.
	if state := s.summary(); state.OpenItems == nil || len(state.OpenItems) != 0 || !slices.Equal(state.Latest.Open, []string{"REV-001"}) {
		t.Fatal(state)
	}
	assertFile(t, s.record("review"), body)
}

func (s *installedCommands) approveRepair() {
	t := s.t
	const half = `[{"op":"title","text":"Noon is refused in one place"},{"op":"verdict","text":"CHANGES_REQUESTED"},{"op":"text","text":"Only the repair was read."},
{"op":"partial","ids":["REV-001"],"text":"The API refuses noon since EV-005. Checkout still accepts it."},
{"op":"fail","ids":["AC-01"],"findings":["REV-001"],"text":"Checkout accepted noon."},{"op":"defer","ids":["AC-02"],"text":"After release 2, with the new clock."},{"op":"checks","text":"I read the diff."}]`
	// The repair is not enough for this verdict while the blocker stays open.
	state := s.summary()
	s.values["<review>"], s.values["<project>"] = state.Records[spec.Review].Digest, state.Project
	const cmd = `review record <id> --expect <review> --read "<project>" --input - --json`
	callEdit(t, 1, half, s.args(cmd)...)
	carried := func(edit spec.Edit, want bool) {
		t.Helper()
		if len(edit.Warnings) != 0 || strings.Contains(edit.Appended, "- **Carried** AC-02 from [EVAL-003](#eval-003): ") != want {
			t.Fatal(edit)
		}
	}
	carried(s.evaluation(strings.NewReplacer(`"CHANGES_REQUESTED"`, `"BLOCKED"`).Replace(half)), false)
	carried(s.evaluation(`[{"op":"title","text":"Checkout still accepts noon"},{"op":"verdict","text":"BLOCKED"},{"op":"open","ids":["REV-001"],"text":"Nobody changed checkout."},
{"op":"fail","ids":["AC-01"],"findings":["REV-001"],"text":"Checkout accepted noon."},{"op":"pass","ids":["AC-02"],"text":"A hold from the day before expired."},{"op":"checks","text":"I ran both callers."}]`), false)
	carried(s.evaluation(s.sample("review", 2)), true)
	carried(s.evaluation(`[{"op":"title","text":"Both answers agree"},{"op":"verdict","text":"APPROVED"},{"op":"resolve","ids":["REV-002"],"text":"The reply says that the hold expired."},
{"op":"pass","ids":["AC-01"],"text":"Three requests around noon."},{"op":"carry","ids":["AC-02"],"text":"The day comparison did not change."},{"op":"checks","text":"I asked at 11:59, 12:00 and 12:01."}]`), true)
	f := s.readReview(reviewIndexRead)
	if len(f.Evaluations) != 5 || f.Evaluations[4].Verdict != "APPROVED" || len(f.Evaluations[4].Open) != 0 {
		t.Fatal(f)
	}
	if item := s.reviewItem("AC-02"); len(item.Statements) != 5 || item.Statements[4].From != "EVAL-003" {
		t.Fatal(item)
	}
	cliResult(t, 0, s.args("execution check <id>")...)
}
