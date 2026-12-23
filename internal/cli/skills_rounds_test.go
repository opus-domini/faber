package cli

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/opus-domini/faber/internal/spec"
)

const (
	reviewIndexRead = "review show <id> --index --json"
	reviewRoundRead = "review show <id> --round <round> --json"
	reviewItemRead  = "review show <id> --round <round> --item <subject> --json"
	reviewRestart   = `review reassess <id> --expect <review> --phase <phase> --revision "<snapshot>"`
)

// Exercise execution, review transitions and draft edits through the
// installed examples.
func (s *installedCommands) records() {
	t := s.t
	s.values["<phase>"] = "local"
	s.values["<snapshot>"] = "diff A"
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
	s.cover("review new", "EVAL", "new")
	pending := s.run("review show <id>")
	cliResult(t, 1, s.args("review new <id> --json")...)
	assertFile(t, s.record("review"), pending)
	cliResult(t, 1, s.args("review check <id>")...)
	if help := s.run("review edit --help"); strings.Contains(help, "--save") || !strings.Contains(help, "withdraw-finding") {
		t.Fatal(help)
	}
	index := s.readReview(reviewIndexRead)
	if !index.Eligible || index.Pending == nil || index.Pending.ID != "EVAL-001" || index.Latest != nil || index.Digest != digest(pending) {
		t.Fatal(index)
	}
	s.cover("review show", "EVAL", "index")
	s.values["<round>"] = "EVAL-002"
	cliResult(t, 1, s.args(reviewRoundRead)...)
	s.values["<round>"] = "EVAL-001"
	s.testDraftFinding()
	s.editNextOnly()
	s.missingReviewReceipt()
	s.completeFirstReview()
	s.repairAndReview()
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

func (s *installedCommands) proposedField(id string) spec.ReviewField {
	s.t.Helper()
	s.values["<subject>"] = id
	f := s.readReview(reviewItemRead)
	if !f.Eligible || f.Pending == nil || f.Pending.ID != s.values["<round>"] || len(f.Pending.Fields) != 1 || f.Pending.Fields[0].ID != id {
		s.t.Fatal(f)
	}
	s.cover("review show", "EVAL", "item")
	return f.Pending.Fields[0]
}

func (s *installedCommands) editReview(grants, input string, addedIDs ...string) string {
	s.t.Helper()
	p := s.exercise("review", "review edit", "<id>", "specs/"+s.values["<id>"]+"/review.md", grants, input, addedIDs...)
	body := s.run("review show <id>")
	if p.Archive != "" || len(p.Proposal.Files) != 1 || body != p.Proposal.Files[0].After {
		s.t.Fatal("review changed another path or differs from the inspected bytes")
	}
	return body
}

func (s *installedCommands) testDraftFinding() {
	t := s.t
	// Correct the date twice to avoid assuming the date the command chose.
	date := s.proposedField("date").Value
	for _, pair := range [][2]string{{date, "2010-01-01"}, {"2010-01-01", date}} {
		s.editReview(`{"op":"set-field","target":"date","selector":{"round":"EVAL-001"}},
{"op":"index","target":"EVAL-001","selector":{"round":"EVAL-001"}}`, fmt.Sprintf(`[{"op":"set-field","round":"EVAL-001","field":"date","old":%q,"text":%q}]`, pair[0], pair[1]))
		if got := s.proposedField("date"); got.Value != pair[1] {
			t.Fatal(got)
		}
	}
	for _, verb := range []string{"edit", "reconcile"} {
		if help := cliResult(t, 0, "review", verb, "--help"); strings.Contains(help, "saved project-relative") || strings.Contains(help, `"target":"G"`) {
			t.Fatal(help)
		}
		cliResult(t, 64, "-C", s.root, "review", verb, s.values["<id>"], "--from", archiveFile, "--review", "other", "--json")
	}
	s.editReview(`{"op":"add-finding","target":"REV","selector":{"round":"EVAL-001"}}`,
		`[{"op":"add-finding","round":"EVAL-001","title":"Suspected drift","severity":"MINOR","evidence":"Two clocks disagreed."}]`, "REV-001")
	f := s.proposedField("REV-001")
	if f.Title != "Suspected drift" || f.Severity != "MINOR" {
		t.Fatal(f)
	}
	s.editReview(`{"op":"set-finding","target":"REV-001","selector":{"round":"EVAL-001"},"links":[{"relation":"Cites","id":"EV-001"}]}`,
		fmt.Sprintf(`[{"op":"set-finding","round":"EVAL-001","id":"REV-001","old":%q,"title":"Test clock","severity":"SUGGESTION","evidence":"One clock was simulated.","sources":["EV-001"]}]`, f.Value))
	f = s.proposedField("REV-001")
	if f.Title != "Test clock" || f.Severity != "SUGGESTION" || !strings.Contains(f.Value, "One clock was simulated.") {
		t.Fatal(f)
	}
	body := s.editReview(`{"op":"withdraw-finding","target":"REV-001","selector":{"round":"EVAL-001"},"links":[{"relation":"Uncites","id":"EV-001"}]},
{"op":"retire","target":"REV-001","selector":{"round":"EVAL-001"}}`,
		fmt.Sprintf(`[{"op":"withdraw-finding","round":"EVAL-001","id":"REV-001","old":%q}]`, f.Value))
	if !strings.Contains(body, "- Retired: REV-001") || strings.Contains(body, "Test clock") {
		t.Fatal(body)
	}
	cliResult(t, 1, s.args(reviewItemRead)...)
	assertFile(t, s.record("review"), body)
}

func (s *installedCommands) editNextOnly() {
	s.t.Helper()
	before := s.run("review show <id>")
	after := s.editReview(`{"op":"set-field","target":"next","selector":{"round":"EVAL-001"}}`,
		`[{"op":"set-field","round":"EVAL-001","field":"next","old":"","text":"Investigate the boundary."}]`)
	want := strings.TrimRight(before, "\n") + "\n\nInvestigate the boundary.\n\n"
	if after != want || s.proposedField("verdict").Value != "" {
		s.t.Fatal("setting next alone must preserve the pending review", after)
	}
}

func (s *installedCommands) completeFirstReview() {
	t := s.t
	before := s.readReview(reviewIndexRead)
	body := s.editReview(`{"op":"set-field","target":"phase","selector":{"round":"EVAL-001"}},
{"op":"set-field","target":"revision","selector":{"round":"EVAL-001"}},
{"op":"set-field","target":"summary","selector":{"round":"EVAL-001"}},
{"op":"set-field","target":"verification","selector":{"round":"EVAL-001"}},
{"op":"set-result","target":"AC-01","selector":{"round":"EVAL-001"},"links":[{"relation":"Cites","id":"EV-001"}]},
{"op":"set-result","target":"AC-02","selector":{"round":"EVAL-001"}},
{"op":"set-field","target":"findings","selector":{"round":"EVAL-001"}},
{"op":"add-finding","target":"REV","selector":{"round":"EVAL-001"}},
{"op":"set-field","target":"next","selector":{"round":"EVAL-001"}},
{"op":"complete","target":"EVAL-001","selector":{"round":"EVAL-001"}},
{"op":"index","target":"EVAL-001","selector":{"round":"EVAL-001"}}`,
		`[
{"op":"set-field","round":"EVAL-001","field":"phase","old":"","text":"local"},
{"op":"set-field","round":"EVAL-001","field":"revision","old":"","text":"diff A"},
{"op":"set-field","round":"EVAL-001","field":"summary","old":"Checking noon.","text":"The boundary still fails."},
{"op":"set-field","round":"EVAL-001","field":"verification","old":"","text":"Compared real outcomes at and after noon."},
{"op":"set-result","round":"EVAL-001","id":"AC-01","old":"","status":"FAIL","evidence":"The passing test omitted noon.","sources":["EV-001"]},
{"op":"set-result","round":"EVAL-001","id":"AC-02","old":"","status":"PASS","evidence":"The late hold expired."},
{"op":"set-field","round":"EVAL-001","field":"findings","old":"","text":"One blocking issue remains."},
{"op":"add-finding","round":"EVAL-001","title":"Inclusive cutoff","severity":"BLOCKER","evidence":"Noon is still accepted. Reject it."},
{"op":"set-field","round":"EVAL-001","field":"next","old":"Investigate the boundary.","text":"Reject noon and retest."},
{"op":"complete","round":"EVAL-001","old":"","verdict":"BLOCKED"}
]`, "REV-002")
	if !strings.Contains(body, "#### REV-002: Inclusive cutoff [BLOCKER]") || !strings.Contains(body, "BLOCKED | 1 |") || !strings.Contains(body, "[EV-001](execution.md#ev-001)") {
		t.Fatal(body)
	}
	const update = "review index <id> --expect <current-review> --json"
	s.values["<current-review>"] = before.Digest
	cliResult(t, 1, s.args(update)...)
	assertFile(t, s.record("review"), body)
	s.values["<current-review>"] = s.summary().Records[spec.Review].Digest
	s.run(update)
	s.cover("review index", "EVAL", "index")
	assertFile(t, s.record("review"), body)
	s.run("review check <id>")
	state := s.summary()
	if state.Latest == nil || state.Latest.Verdict != "BLOCKED" || state.Pending != nil || !slices.Equal(state.Latest.Open, []string{"REV-002"}) {
		t.Fatal(state)
	}
	s.values["<subject>"] = "REV-002"
	recorded := s.readReview(reviewItemRead)
	if recorded.Eligible || recorded.Recorded == nil || len(recorded.Recorded.Fields) != 1 || recorded.Recorded.Fields[0].ID != "REV-002" {
		t.Fatal(recorded)
	}
	s.refusedReview(1, "review", `{"op":"withdraw-finding","target":"REV-002","selector":{"round":"EVAL-001"}},{"op":"retire","target":"REV-002","selector":{"round":"EVAL-001"}}`, fmt.Sprintf(`[{"op":"withdraw-finding","round":"EVAL-001","id":"REV-002","old":%q}]`, recorded.Recorded.Fields[0].Value))
	s.values["<review>"] = state.Records[spec.Review].Digest
	cliResult(t, 1, s.args(reviewRestart+" --json")...)
	assertFile(t, s.record("review"), body)
}

func (s *installedCommands) repairAndReview() {
	t := s.t
	prior := s.run("review show <id>")
	s.event(`[{"op":"title","text":"Noon is still accepted"},{"op":"reopen","ids":["M01.VAL01"],"findings":["REV-002"],"text":"The cutoff test missed noon."}]`)
	s.cover("execution record", "item", "reopen")
	if ids := s.summary().OpenItems; !slices.Equal(ids, []string{"M01.VAL01", "M01.CLOSE01", "FINAL01", "FINAL02"}) {
		t.Fatal(ids)
	}
	s.event(`[{"op":"title","text":"The repair is incomplete"},{"op":"fail","ids":["M01.VAL01"],"text":"Noon passed once."},{"op":"text","text":"Two runs:\n\n- noon refused\n- noon accepted"}]`)
	s.cover("execution record", "item", "fail")
	s.cover("execution record", "EV", "text")
	s.values["<snapshot>"] = "diff B"
	s.event(`[{"op":"title","text":"Noon is refused"},{"op":"pass","ids":["M01.VAL01","M01.CLOSE01"],"findings":["REV-002"],"text":"The repaired check rejects noon."},
{"op":"pass","ids":["FINAL01","FINAL02"],"text":"The suite passed again."},{"op":"lift","entries":["EV-001"],"ids":["M01.VAL01"],"text":"ran in three time zones."}]`)
	s.cover("execution record", "item", "lift")
	s.event(`[{"op":"title","text":"The local clock was UTC"},{"op":"observe","ids":["M01"],"text":"The local clock was UTC."}]`)
	s.cover("execution record", "group", "observe")
	s.event(`[{"op":"title","text":"The clock was simulated"},{"op":"correct","entries":["EV-006"],"text":"The simulated clock was UTC."}]`)
	s.cover("execution record", "EV", "correct")
	execution := s.run("execution show <id>")
	if strings.Count(execution, " (REV-002): ") != 2 || !strings.Contains(execution, "- **Repairs** [EV-003](#ev-003), [EV-004](#ev-004)\n") ||
		!strings.Contains(execution, "- **Corrects** [EV-006](#ev-006): The simulated clock was UTC.") || strings.Contains(strings.Split(execution, "## 2. Evidence")[0], "**Limit**") {
		t.Fatal(execution)
	}
	if state := s.summary(); state.OpenItems == nil || len(state.OpenItems) != 0 || state.Latest == nil || !slices.Equal(state.Latest.Open, []string{"REV-002"}) {
		t.Fatal(state)
	}
	assertFile(t, s.record("review"), prior)
	s.run(reviewRestart + " --dry-run --json")
	assertFile(t, s.record("review"), prior)
	s.run(reviewRestart + " --json")
	s.cover("review reassess", "EVAL", "reassess")
	state := s.summary()
	if state.Latest == nil || state.Latest.Verdict != "BLOCKED" || state.Pending == nil || state.Pending.Revision != "diff B" {
		t.Fatal(state)
	}
	s.values["<review>"] = state.Records[spec.Review].Digest
	s.values["<snapshot>"] = "diff C"
	cliResult(t, 1, s.args(reviewRestart+" --json")...)
	if s.summary().Records[spec.Review].Digest != s.values["<review>"] {
		t.Fatal("pending review was overwritten")
	}
	s.values["<round>"] = "EVAL-002"
	s.previewSample("review", "review edit", "<id>", 1)
	s.refusedReview(64, "execution", `{"op":"set-decision","target":"REV-002","selector":{"round":"EVAL-002"}}`, `[{"op":"set-decision","round":"EVAL-002","id":"REV-002","old":"","status":"RESOLVED","evidence":"The repair ran."}]`)
	s.refusedReview(1, "review", `{"op":"complete","target":"EVAL-002","selector":{"round":"EVAL-002"}},{"op":"index","target":"EVAL-002","selector":{"round":"EVAL-002"}}`, `[{"op":"complete","round":"EVAL-002","old":"","verdict":"APPROVED"}]`)
	s.editReview(`{"op":"set-result","target":"AC-01","selector":{"round":"EVAL-002"},"links":[{"relation":"Cites","id":"EV-004"}]},
{"op":"set-decision","target":"REV-002","selector":{"round":"EVAL-002"},"links":[{"relation":"Cites","id":"EV-004"}]}`,
		`[
{"op":"set-result","round":"EVAL-002","id":"AC-01","old":"","status":"PASS","evidence":"The regression check now rejects a request at noon.","sources":["EV-004"]},
{"op":"set-decision","round":"EVAL-002","id":"REV-002","old":"","status":"RESOLVED","evidence":"The repaired test now checks noon.","sources":["EV-004"]}
]`)
	if proposed := s.proposedField("REV-002"); proposed.Status != "RESOLVED" || len(proposed.Links) != 2 || proposed.Links[1].ID != "EV-004" {
		t.Fatal(proposed)
	}
	if f := s.readReview(reviewRoundRead); f.Pending == nil || f.Pending.ID != "EVAL-002" || f.Latest == nil || f.Latest.ID != "EVAL-001" || f.Latest.Verdict != "BLOCKED" || !slices.Equal(f.Latest.Open, []string{"REV-002"}) {
		t.Fatal(f)
	}
	s.cover("review show", "EVAL", "round")
	cliResult(t, 1, s.args("review check <id>")...)
	s.completeReassessment(prior)
	assertFile(t, s.record("execution"), execution)
}

func (s *installedCommands) completeReassessment(prior string) {
	t := s.t
	body := s.editReview(`{"op":"set-field","target":"summary","selector":{"round":"EVAL-002"}},
{"op":"set-field","target":"verification","selector":{"round":"EVAL-002"}},
{"op":"set-result","target":"AC-02","selector":{"round":"EVAL-002"},"links":[{"relation":"Cites","id":"EVAL-001"}]},
{"op":"set-field","target":"next","selector":{"round":"EVAL-002"}},
{"op":"complete","target":"EVAL-002","selector":{"round":"EVAL-002"}},
{"op":"index","target":"EVAL-002","selector":{"round":"EVAL-002"}}`,
		`[
{"op":"set-field","round":"EVAL-002","field":"summary","old":"","text":"The deadline now holds."},
{"op":"set-field","round":"EVAL-002","field":"verification","old":"","text":"Checked the repaired boundary and reran the late request."},
{"op":"set-result","round":"EVAL-002","id":"AC-02","old":"","status":"PASS","evidence":"The same late request still expires.","sources":["EVAL-001"]},
{"op":"set-field","round":"EVAL-002","field":"next","old":"","text":"Review the integration results."},
{"op":"complete","round":"EVAL-002","old":"","verdict":"APPROVED"}
]`)
	s.run("review check <id>")
	if !strings.HasPrefix(evaluationBodies(body), evaluationBodies(prior)) || !strings.Contains(body, "**Last complete** · [EVAL-002](#eval-002)") || !strings.Contains(body, "APPROVED | 0 |") {
		t.Fatal(body)
	}
	f := s.readReview(reviewRoundRead)
	if f.Eligible || f.Pending != nil || f.Recorded == nil || f.Latest == nil || f.Latest.Verdict != "APPROVED" || len(f.Latest.Open) != 0 {
		t.Fatal(f)
	}
	// Loss of the proposal and reply must not trigger a write or a false claim.
	s.values["<exit>"] = "unknown"
	before := projectTree(t)
	args := s.args("review reconcile <id> --from - --review <reference> --writer-status <exit> --json")
	out := callEdit(t, 1, "", args...)
	var report authorReconciliation
	if err := json.Unmarshal([]byte(out), &report); err != nil || report.OK || !report.MayStillWrite || report.Unavailable == "" || report.Receipt != "unverified" || len(report.Effects) > 0 || !maps.Equal(before, projectTree(t)) {
		t.Fatal(err, out)
	}
}

// A transition from a pending draft to a recorded verdict must not enable
// the executor to close a finding or the reviewer to erase one retroactively.
func (s *installedCommands) refusedReview(code int, role, grant, request string) {
	s.t.Helper()
	before := projectTree(s.t)
	s.values["<scope>"] = fmt.Sprintf(`{"origin":"Boundary test","role":%q,"destination":%q,"required":[%s],"exclude":[]}`, role, "specs/"+s.values["<id>"]+"/review.md", grant)
	args := s.args(`review edit <id> --input - --scope "<scope>" --dry-run --json`)
	callEdit(s.t, code, request, args...)
	if !maps.Equal(before, projectTree(s.t)) {
		s.t.Fatal("a refused review changed the project")
	}
}

// Retain the exact installed response outside the checkout. Without the
// receipt or a known writer outcome, matching effects still leave a gap.
func (s *installedCommands) missingReviewReceipt() {
	t := s.t
	s.values["<scope>"] = fmt.Sprintf(`{"origin":"Initial audit","role":"review","destination":%q,"required":[{"op":"set-field","target":"summary","selector":{"round":"EVAL-001"}}],"exclude":["complete"]}`, "specs/"+s.values["<id>"]+"/review.md")
	const request = `[{"op":"set-field","round":"EVAL-001","field":"summary","old":"","text":"Checking noon."}]`
	before := projectTree(t)
	raw := callEdit(t, 0, request, s.args(`review edit <id> --input - --scope "<scope>" --dry-run --json`)...)
	var preview authorPreview
	if err := json.Unmarshal([]byte(raw), &preview); err != nil || preview.Review == "" || len(preview.Proposal.Effects) != 1 || preview.Proposal.Effects[0].Target != "summary" || !maps.Equal(before, projectTree(t)) {
		t.Fatal(err, raw)
	}
	s.values["<reference>"] = preview.Review
	reply := callEdit(t, 0, raw, s.args("review edit <id> --from - --review <reference> --json")...)
	if !strings.Contains(reply, preview.Review) || s.proposedField("summary").Value != "Checking noon." {
		t.Fatal(reply)
	}
	s.values["<exit>"] = "unknown"
	after := projectTree(t)
	rawReport := callEdit(t, 1, raw, s.args("review reconcile <id> --from - --review <reference> --writer-status <exit> --json")...)
	var report authorReconciliation
	if err := json.Unmarshal([]byte(rawReport), &report); err != nil || report.OK || !report.MayStillWrite || report.Receipt != "missing" || report.CheckOK || len(report.Effects) != 1 || report.Effects[0].Status != "matches" || len(report.Files) != 1 || !report.Files[0].MatchesReviewed || !maps.Equal(after, projectTree(t)) {
		t.Fatal(err, rawReport)
	}
}
