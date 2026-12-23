package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/internal/spec"
)

const (
	reviewFile         = workflowDir + "review.md"
	initialFinding     = `{"op":"add-finding","round":"EVAL-001","title":"Deadline accepted","severity":"MAJOR","evidence":"The request passed at noon."}`
	initialReviewDraft = `[
{"op":"set-field","round":"EVAL-001","field":"phase","old":"","text":"local"},
{"op":"set-field","round":"EVAL-001","field":"revision","old":"","text":"diff A"},
{"op":"set-field","round":"EVAL-001","field":"summary","old":"","text":"The deadline is inclusive."},
{"op":"set-field","round":"EVAL-001","field":"verification","old":"","text":"Checked the exact boundary."},
{"op":"set-result","round":"EVAL-001","id":"AC-01","old":"","status":"FAIL","evidence":"The request passed at noon."},
{"op":"set-result","round":"EVAL-001","id":"AC-02","old":"","status":"PASS","evidence":"The late request was refused."},
` + initialFinding + `,
{"op":"set-field","round":"EVAL-001","field":"next","old":"","text":"Fix the boundary."}`
	initialReview = initialReviewDraft + `,
{"op":"complete","round":"EVAL-001","old":"","verdict":"CHANGES_REQUESTED"}
]`
	initialReviewFields = "set-field phase,set-field revision,set-field summary,set-field verification,set-result AC-01,set-result AC-02,add-finding REV,set-field next"
	initialReviewGrant  = initialReviewFields + ",complete EVAL-001,index EVAL-001"
)

func reviewGrant(t *testing.T, round, grants string) string {
	t.Helper()
	s := authorScope{Origin: "independent reassessment", Role: "review", Destination: reviewFile, Exclude: []string{"create"}}
	for grant := range strings.SplitSeq(grants, ",") {
		fields := strings.Fields(grant)
		p := authorPermission{Op: fields[0], Target: fields[1], Selector: map[string]string{"round": round}}
		for _, link := range fields[2:] {
			relation, id, _ := strings.Cut(link, "=")
			p.Links = append(p.Links, authorLink{Relation: relation, ID: id})
		}
		s.Required = append(s.Required, p)
	}
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func reviewPreview(t *testing.T, code int, request, grant string) string {
	t.Helper()
	before := projectTree(t)
	out := callEdit(t, code, request, "review", "edit", workflowID, "--scope", grant, "--dry-run", "--input", "-", "--json")
	if !reflect.DeepEqual(before, projectTree(t)) {
		t.Fatal("review preview wrote to the checkout")
	}
	return out
}

func applyReview(t *testing.T, round, input, grants string) (authorPreview, string, string) {
	t.Helper()
	before := projectTree(t)
	raw := reviewPreview(t, 0, input, reviewGrant(t, round, grants))
	var v authorPreview
	if err := json.Unmarshal([]byte(raw), &v); err != nil || v.Review == "" || v.Archive != "" || len(v.Proposal.Files) != 1 || v.Proposal.Files[0].Path != reviewFile {
		t.Fatal(err, raw)
	}
	got := callEdit(t, 0, raw, "review", "edit", workflowID, "--from", "-", "--review", v.Review, "--json")
	assertFile(t, reviewFile, v.Proposal.Files[0].After)
	after := projectTree(t)
	if before[reviewFile] == after[reviewFile] {
		t.Fatal("unchanged review")
	}
	delete(before, reviewFile)
	delete(after, reviewFile)
	if !reflect.DeepEqual(before, after) {
		t.Fatal("a path other than review.md changed")
	}
	return v, raw, got
}

func selectedReview(t *testing.T, flags ...string) spec.ReviewFocus {
	t.Helper()
	args := append([]string{"review", "show", workflowID, "--json"}, flags...)
	var f spec.ReviewFocus
	raw := cliResult(t, 0, args...)
	if err := json.Unmarshal([]byte(raw), &f); err != nil || f.Path != reviewFile || f.Digest != digest(cliResult(t, 0, "review", "show", workflowID)) {
		t.Fatal(err, raw)
	}
	return f
}

func TestAuthorReview(t *testing.T) {
	t.Run("separate proposed claims from the official verdict", testReassessment)
	t.Run("visible evidence in new and handwritten drafts", testReviewVisibility)
	t.Run("each finding needs its own evidence", testMissingFindingEvidence)
	t.Run("dated citations and recovery after a broken link", testReviewCitationRecovery)
	t.Run("withdraw and reserve", testWithdrawReview)
	t.Run("pending links", testPendingReviewLinks)
	t.Run("preserve links to finding headings", testFindingAnchors)
	t.Run("reference definitions cannot change another field", testReviewReferenceIsolation)
	t.Run("missing and ambiguous targets", testAmbiguousReview)
	t.Run("unavailable reviews never report inferred rounds", testUnavailableReview)
	t.Run("refusals leave pending fields untouched", testReviewRefusals)
}

// The empty findings introduction ends where the first decision or finding
// begins. Editing both addresses separate fields regardless of request order.
func TestReviewFindingsBatchOrder(t *testing.T) {
	for _, op := range []string{"set-decision", "set-finding", "withdraw-finding"} {
		t.Run(op, func(t *testing.T) {
			prepareWorkflow(t, false)
			cliResult(t, 0, "review", "new", workflowID)
			round, grant := "EVAL-001", op+" REV-001"
			var change, want string
			if op == "set-decision" {
				first, _, _ := applyReview(t, round, initialReview, initialReviewGrant)
				cliResult(t, 0, "review", "reassess", workflowID, "--expect", digest(first.Proposal.Files[0].After), "--phase", "local", "--revision", "diff B")
				round = "EVAL-002"
				change = `{"op":"set-decision","round":"EVAL-002","id":"REV-001","old":"","status":"RESOLVED","evidence":"Noon was rejected."}`
				want = "- REV-001: RESOLVED — Noon was rejected."
			} else {
				applyReview(t, round, `[{"op":"add-finding","round":"EVAL-001","title":"Deadline","severity":"MAJOR","evidence":"Check noon."}]`, "add-finding REV")
				f := selectedReview(t, "--round", round, "--item", "REV-001").Pending.Fields[0]
				if op == "set-finding" {
					change = fmt.Sprintf(`{"op":"set-finding","round":"EVAL-001","id":"REV-001","old":%q,"title":"Boundary","severity":"MAJOR","evidence":"Noon was accepted."}`, f.Value)
					want = "#### REV-001: Boundary [MAJOR]\n\nNoon was accepted."
				} else {
					change = fmt.Sprintf(`{"op":"withdraw-finding","round":"EVAL-001","id":"REV-001","old":%q}`, f.Value)
					grant += ",retire REV-001"
					want = "- Retired: REV-001"
				}
			}
			before := readFile(t, reviewFile)
			prose := fmt.Sprintf(`{"op":"set-field","round":%q,"field":"findings","old":"","text":"Checked the deadline."}`, round)
			applyReview(t, round, "["+change+","+prose+"]", grant+",set-field findings")
			after := readFile(t, reviewFile)
			if !strings.Contains(after, "### 4. Findings\n\nChecked the deadline.\n\n") || !strings.Contains(after, want) || strings.Contains(after, "Check noon.") {
				t.Fatal(after)
			}
			putFile(t, reviewFile, before)
			applyReview(t, round, "["+prose+","+change+"]", "set-field findings,"+grant)
			assertFile(t, reviewFile, after)
		})
	}
}

func testUnavailableReview(t *testing.T) {
	prepareWorkflow(t, false)
	refuse := func(reason string) {
		t.Helper()
		for _, flags := range [][]string{{"--index"}, {"--round", "EVAL-001"}, {"--round", "EVAL-001", "--item", "AC-01"}} {
			args := append([]string{"review", "show", workflowID, "--json"}, flags...)
			refusedEdit(t, 1, reason, "", args...)
		}
	}
	refuse("record_absent")
	cliResult(t, 0, "review", "new", workflowID)
	body := readFile(t, reviewFile)
	for _, broken := range []string{
		"Unrecognized review.\n",
		strings.Replace(body, "## EVAL-001", "## EVAL-999", 1),
		body + "\xff",
		body + "\x00",
	} {
		putFile(t, reviewFile, broken)
		refuse("invalid_review")
		if raw := cliResult(t, 0, "review", "show", workflowID); raw != broken {
			t.Fatal("unfiltered show must preserve the original review")
		}
	}
}

func testMissingFindingEvidence(t *testing.T) {
	prepareWorkflow(t, false)
	cliResult(t, 0, "review", "new", workflowID)
	one, _, _ := applyReview(t, "EVAL-001", initialReview, initialReviewGrant)
	cliResult(t, 0, "review", "reassess", workflowID, "--expect", digest(one.Proposal.Files[0].After), "--phase", "local", "--revision", "diff B")
	const input = `[
{"op":"set-field","round":"EVAL-002","field":"summary","old":"","text":"The fix holds."},
{"op":"set-field","round":"EVAL-002","field":"verification","old":"","text":"Compared the clock."},
{"op":"set-field","round":"EVAL-002","field":"next","old":"","text":"Ship the fix."},
{"op":"set-result","round":"EVAL-002","id":"AC-01","old":"","status":"PASS","evidence":"Noon was refused."},
{"op":"set-result","round":"EVAL-002","id":"AC-02","old":"","status":"PASS","evidence":"The late request was refused."},
{"op":"set-decision","round":"EVAL-002","id":"REV-001","old":"","status":"RESOLVED","evidence":"The boundary test passed."},
{"op":"add-finding","round":"EVAL-002","title":"Clock labels","severity":"SUGGESTION","evidence":"The legend omits the time zone."},
{"op":"complete","round":"EVAL-002","old":"","verdict":"APPROVED"}
]`
	const grants = "set-field summary,set-field verification,set-field next,set-result AC-01,set-result AC-02,set-decision REV-001,add-finding REV,complete EVAL-002,index EVAL-002"
	v, raw, receipt := applyReview(t, "EVAL-002", input, grants)
	cliResult(t, 0, "review", "check", workflowID)
	for _, evidence := range []string{"", "<!-- missing -->", "**...**", "##### Label", "<span hidden>Missing</span>"} {
		putFile(t, reviewFile, strings.Replace(v.Proposal.Files[0].After, "The legend omits the time zone.", evidence, 1))
		cliResult(t, 1, "review", "check", workflowID)
		f := selectedReview(t, "--round", "EVAL-002", "--item", "REV-002")
		if f.Pending == nil || f.Pending.Fields[0].Complete || f.Latest == nil || f.Latest.ID != "EVAL-001" || !slices.Equal(f.Latest.Open, []string{"REV-001"}) {
			t.Fatal("evidence from a neighboring claim completed a finding", evidence, f)
		}
		result := reconcileDraftEdit(t, "review", raw, v.Review, receipt, 1)
		if result.CheckOK || !slices.ContainsFunc(result.Effects, func(e authorEffectResult) bool {
			return e.Op == "complete" && e.Status == authorPartial
		}) {
			t.Fatal(evidence, result)
		}
	}
}

func testReviewVisibility(t *testing.T) {
	prepareWorkflow(t, false)
	cliResult(t, 0, "review", "new", workflowID)
	scope := reviewGrant(t, "EVAL-001", initialReviewGrant)
	for _, invisible := range []string{"\u3164", "\u200b", "&#x3164;", "**...**", "<span hidden>Passed</span>", "<template>Passed</template>"} {
		for _, before := range []string{"Checked the exact boundary.", "The late request was refused."} {
			reviewPreview(t, 64, strings.Replace(initialReview, before, invisible, 1), scope)
		}
	}
	// Handwritten fields go through the same inspection before a guarded
	// completion. A heading or a neighboring result cannot supply the proof.
	body, _, _ := applyReview(t, "EVAL-001", initialReviewDraft+"]", initialReviewFields+",index EVAL-001")
	pending := body.Proposal.Files[0].After
	const complete = `[{"op":"complete","round":"EVAL-001","old":"","verdict":"CHANGES_REQUESTED"}]`
	grant := reviewGrant(t, "EVAL-001", "complete EVAL-001,index EVAL-001")
	for _, tc := range []struct{ subject, before, after string }{
		{"revision", "- **Revision** diff A", "- **Revision** <!-- missing -->"},
		{"phase", "- **Phase** local", "- **Phase** **...**"},
		{"verification", "Checked the exact boundary.", "<span hidden>Passed</span>"},
		{"verification", "Checked the exact boundary.", "<div hidden>Passed</div>"},
		{"AC-01", "FAIL — The request passed at noon.", "FAIL — \u3164."},
		{"REV-001", "\n\nThe request passed at noon.", "\n\n<!-- missing -->"},
		{"REV-001", "\n\nThe request passed at noon.", "\n\n**...**"},
	} {
		putFile(t, reviewFile, strings.Replace(pending, tc.before, tc.after, 1))
		f := selectedReview(t, "--round", "EVAL-001", "--item", tc.subject)
		if f.Pending == nil || f.Pending.Fields[0].Complete || f.Latest != nil {
			t.Fatalf("accepted %q for %s: %+v", tc.after, tc.subject, f.Pending)
		}
		reviewPreview(t, 1, complete, grant)
	}
	putFile(t, reviewFile, pending)
	one, _, _ := applyReview(t, "EVAL-001", complete, "complete EVAL-001,index EVAL-001")
	cliResult(t, 0, "review", "reassess", workflowID, "--expect", digest(one.Proposal.Files[0].After), "--phase", "local", "--revision", "diff B")
	const resolve = `[{"op":"set-decision","round":"EVAL-002","id":"REV-001","old":"","status":"RESOLVED","evidence":"<span hidden>Fixed.</span>"}]`
	reviewPreview(t, 64, resolve, reviewGrant(t, "EVAL-002", "set-decision REV-001"))
	latest := selectedReview(t, "--index").Latest
	if latest == nil || latest.ID != "EVAL-001" || !slices.Equal(latest.Open, []string{"REV-001"}) {
		t.Fatal("an invisible resolution changed the official finding", latest)
	}
}

func testReviewCitationRecovery(t *testing.T) {
	prepareWorkflow(t, false)
	cliResult(t, 0, "review", "new", workflowID)
	one, _, _ := applyReview(t, "EVAL-001", initialReview, initialReviewGrant)
	cliResult(t, 0, "review", "reassess", workflowID, "--expect", digest(one.Proposal.Files[0].After), "--phase", "local", "--revision", "diff B")
	const set = `{"op":"set-field","round":"EVAL-002","field":"summary","old":"","text":"Compared deadlines.\nThe earlier result still applies.","sources":["EVAL-001"]}`
	const grant = "set-field summary Cites=EVAL-001"
	dates := selectedReview(t, "--round", "EVAL-002", "--item", "date")
	date := dates.Pending.Fields[0].Value
	predates := fmt.Sprintf(`[{"op":"set-field","round":"EVAL-002","field":"date","old":%q,"text":"2000-01-01"},%s]`, date, set)
	if why := reviewPreview(t, 1, predates, reviewGrant(t, "EVAL-002", "set-field date,"+grant+",index EVAL-002")); !strings.Contains(why, "EVAL-001") {
		t.Fatal(why)
	}
	const verify = `{"op":"set-field","round":"EVAL-002","field":"verification","old":"","text":"Both clocks passed."}`
	v, raw, receipt := applyReview(t, "EVAL-002", "["+set+","+verify+"]", grant+",set-field verification")
	summary := selectedReview(t, "--round", "EVAL-002", "--item", "summary").Pending.Fields[0]
	if len(summary.Links) != 1 || summary.Links[0].Line != summary.Line+1 {
		t.Fatal("citation must point at the line containing the link", summary)
	}
	for _, tc := range []struct{ before, after, state, summary, link, verification string }{
		{"still applies. [EVAL-001](#eval-001)", "still applies. [EVAL-001](#typo)", "invalid", "mismatch", "mismatch", "matches"},
		{"still applies. [EVAL-001](#eval-001)", "still applies.", "partial", "mismatch", "missing", "matches"},
		{"<!-- faber:index -->", "<!-- missing -->", "invalid", "unknown", "unknown", "unknown"},
	} {
		broken := strings.Replace(v.Proposal.Files[0].After, tc.before, tc.after, 1)
		putFile(t, reviewFile, broken)
		var result struct {
			Check   markdown.Report
			Effects []authorEffectResult
			Receipt string
		}
		out := callEdit(t, 1, raw, "review", "reconcile", workflowID, "--from", "-", "--review", v.Review, "--writer-status", "0", "--receipt", receipt, "--json")
		if err := json.Unmarshal([]byte(out), &result); err != nil || result.Check.Digest != digest(broken) || result.Check.State != tc.state || result.Receipt != "matches" ||
			len(result.Effects) != 2 || result.Effects[0].Status != tc.summary || len(result.Effects[0].Links) != 1 || result.Effects[0].Links[0].Status != tc.link || result.Effects[1].Status != tc.verification {
			t.Fatal(err, out)
		}
		if tc.link == "mismatch" && !slices.ContainsFunc(result.Check.Issues, func(issue markdown.Issue) bool {
			return issue.Code == "proof" && issue.Line == summary.Links[0].Line
		}) {
			t.Fatal("missing diagnostic at the broken citation", out)
		}
		assertFile(t, reviewFile, broken)
	}
	// A historical first evaluation can explicitly lack a date.
	first := "- **Date** " + dates.Latest.Date
	putFile(t, reviewFile, strings.Replace(v.Proposal.Files[0].Before, first, "- **Date** Unrecorded", 1))
	indexReview(t, workflowID)
	if f := selectedReview(t, "--index"); f.Latest == nil || f.Latest.Date != "Unrecorded" {
		t.Fatal(f)
	}
	reviewPreview(t, 0, "["+set+"]", reviewGrant(t, "EVAL-002", grant))
}

func testReviewReferenceIsolation(t *testing.T) {
	prepareWorkflow(t, false)
	approveFixture(t, "plan")
	cliResult(t, 0, "execution", "new", workflowID)
	pin := digest(cliResult(t, 0, "execution", "show", workflowID))
	cliResult(t, 0, "execution", "record", workflowID, "--expect", pin, "--observe", "M01", "--phase", "local", "--revision", "diff A", "--evidence", "Observed the boundary.")
	cliResult(t, 0, "review", "new", workflowID)
	first := strings.Replace(initialReview, "The request passed at noon.", "The request passed at noon [ EV-001 ][sample].", 1)
	first = strings.Replace(first, "Checked the exact boundary.", "Checked the [clock][guide].", 1)
	v, _, _ := applyReview(t, "EVAL-001", first, initialReviewGrant)
	one := v.Proposal.Files[0].After
	cliResult(t, 0, "review", "check", workflowID)
	cliResult(t, 0, "review", "reassess", workflowID, "--expect", digest(one), "--phase", "local", "--revision", "diff B")
	if latest := selectedReview(t, "--index").Latest; latest == nil || len(latest.Sources) != 0 {
		t.Fatal("unexpected evidence in the completed evaluation", latest)
	}

	const setSummary = `[{"op":"set-field","round":"EVAL-002","field":"summary","old":%q,"text":%q}]`
	const grant = "set-field summary"
	scope := reviewGrant(t, "EVAL-002", grant)
	const reference = "\n\n[sample]: execution.md#ev-001"
	const definition = "Repeated the check." + reference
	// Neither proof nor ordinary links in earlier rounds can be supplied
	// retroactively. Reference labels are case insensitive in Markdown.
	for _, text := range []string{definition, "Verified.\n\n[GUIDE]: clock.md"} {
		if out := reviewPreview(t, 1, fmt.Sprintf(setSummary, "", text), scope); !strings.Contains(out, "earlier evaluation") {
			t.Fatal(out)
		}
	}
	// A reference local to the selected prose is still ordinary Markdown.
	const local = "Read the [policy][policy-note].\n\n[policy-note]: policy.md"
	applyReview(t, "EVAL-002", fmt.Sprintf(setSummary, "", local), grant)
	const verify = `[{"op":"set-field","round":"EVAL-002","field":"verification","old":"","text":"Checked [notes][peer]."}]`
	applyReview(t, "EVAL-002", verify, "set-field verification")
	if out := reviewPreview(t, 1, fmt.Sprintf(setSummary, local, "Verified.\n\n[peer]: notes.md"), scope); !strings.Contains(out, "verification") {
		t.Fatal(out)
	}

	// A handwritten draft may already contain a definition used by a
	// completed result. Editing the draft must not take that proof away.
	putFile(t, reviewFile, strings.Replace(readFile(t, reviewFile), local, definition, 1))
	if latest := selectedReview(t, "--index").Latest; latest == nil || !slices.Equal(latest.Sources["AC-01"], []string{"EV-001"}) {
		t.Fatal("fixture did not resolve the cross-round citation", latest)
	}
	if out := reviewPreview(t, 1, fmt.Sprintf(setSummary, definition, ""), scope); !strings.Contains(out, "earlier evaluation") {
		t.Fatal(out)
	}
	applyReview(t, "EVAL-002", fmt.Sprintf(setSummary, definition, "Verified again."+reference), grant)
	if !strings.HasPrefix(evaluationBodies(readFile(t, reviewFile)), evaluationBodies(one)) {
		t.Fatal("the first evaluation changed")
	}
}

func testReassessment(t *testing.T) {
	prepareWorkflow(t, false)
	cliResult(t, 0, "review", "new", workflowID)
	body := strings.ReplaceAll(cliResult(t, 0, "review", "show", workflowID), "\n", "\r\n")
	putFile(t, reviewFile, body)
	first, _, _ := applyReview(t, "EVAL-001", initialReview, initialReviewGrant)
	one := first.Proposal.Files[0].After
	if strings.Contains(strings.ReplaceAll(one, "\r\n", ""), "\n") || !strings.Contains(one, "CHANGES_REQUESTED | 1 |") || !strings.Contains(one, "#### REV-001: Deadline accepted [MAJOR]") {
		t.Fatal(one)
	}
	cliResult(t, 0, "review", "check", workflowID)
	cliResult(t, 0, "review", "reassess", workflowID, "--expect", digest(one), "--phase", "local", "--revision", "diff B")
	proposed := `[{"op":"set-result","round":"EVAL-002","id":"AC-01","old":"","status":"PASS","evidence":"The request now fails at noon.","sources":["EVAL-001"]},{"op":"set-decision","round":"EVAL-002","id":"REV-001","old":"","status":"RESOLVED","evidence":"The boundary test passed."}]`
	const permissions = "set-result AC-01 Cites=EVAL-001,set-decision REV-001"
	grant := reviewGrant(t, "EVAL-002", permissions)
	reviewPreview(t, 64, proposed, strings.Replace(grant, `"role":"review"`, `"role":"execution"`, 1))
	reviewPreview(t, 64, proposed, strings.Replace(grant, "EVAL-002", "EVAL-001", 1))
	applyReview(t, "EVAL-002", proposed, permissions)
	f := selectedReview(t, "--round", "EVAL-002", "--item", "REV-001")
	if !f.Eligible || f.Pending == nil || len(f.Pending.Fields) != 1 || f.Pending.Fields[0].Status != "RESOLVED" || f.Latest == nil || f.Latest.Verdict != "CHANGES_REQUESTED" || !slices.Equal(f.Latest.Open, []string{"REV-001"}) {
		t.Fatal(f)
	}
	ac := selectedReview(t, "--round", "EVAL-002", "--item", "AC-01").Pending.Fields[0]
	if ac.Status != "PASS" || len(ac.Links) != 2 || ac.Links[1].ID != "EVAL-001" || !strings.Contains(ac.Value, "[EVAL-001](#eval-001)") {
		t.Fatal(ac)
	}
	old := selectedReview(t, "--round", "EVAL-001", "--item", "AC-01")
	if old.Eligible || old.Recorded.Fields[0].Status != "FAIL" || old.Pending != nil {
		t.Fatal(old)
	}
	status := cliResult(t, 0, "status", workflowID, "--json")
	var report spec.Report
	if err := json.Unmarshal([]byte(status), &report); err != nil {
		t.Fatal(err)
	}
	rounds := report.Records[spec.Review].Evaluations
	if len(rounds) != 2 || rounds[1].Complete || rounds[1].Verdict != "PENDING" || !slices.Equal(rounds[1].Open, []string{"REV-001"}) || len(rounds[1].Decisions)+len(rounds[1].Results) != 0 {
		t.Fatal(rounds)
	}
	cliResult(t, 1, "review", "check", workflowID)
	reviewPreview(t, 1, `[{"op":"complete","round":"EVAL-002","old":"","verdict":"APPROVED"}]`, reviewGrant(t, "EVAL-002", "complete EVAL-002"))
	// A reviewer may only replace review.md in the original checkout. Leave
	// the spec directory writable for atomic staging and lock the project,
	// work area, all other inputs and their ancestors against modifications.
	for _, path := range []string{".", ".work", ".work/tmp", "specs", "specs/2026-01", scopeFile, workflowDir + "plan.md", ".faber.json"} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path, info.Mode().Perm()&^0o222); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := os.Chmod(path, info.Mode().Perm()); err != nil {
				t.Error(err)
			}
		})
	}
	const finish = `[
{"op":"set-field","round":"EVAL-002","field":"summary","old":"","text":"The fix holds."},
{"op":"set-field","round":"EVAL-002","field":"verification","old":"","text":"Compared the clock."},
{"op":"set-field","round":"EVAL-002","field":"next","old":"","text":"Ship the fix."},
{"op":"set-result","round":"EVAL-002","id":"AC-02","old":"","status":"PASS","evidence":"The late request still fails."},
{"op":"complete","round":"EVAL-002","old":"","verdict":"APPROVED"}
]`
	v, raw, receipt := applyReview(t, "EVAL-002", finish, "set-field summary,set-field verification,set-field next,set-result AC-02,complete EVAL-002,index EVAL-002")
	two := v.Proposal.Files[0].After
	if !strings.HasPrefix(evaluationBodies(two), evaluationBodies(one)) || !strings.Contains(two, "**Last complete** · [EVAL-002](#eval-002) · **Pending** · —") || !strings.Contains(two, "APPROVED | 0 |") {
		t.Fatal(two)
	}
	cliResult(t, 0, "review", "check", workflowID)
	f = selectedReview(t, "--index")
	if f.Eligible || f.Pending != nil || f.Latest.ID != "EVAL-002" || f.Latest.Verdict != "APPROVED" || len(f.Latest.Open) != 0 {
		t.Fatal(f)
	}
	before := projectTree(t)
	args := []string{"review", "reconcile", workflowID, "--from", "-", "--review", v.Review, "--writer-status", "0", "--receipt", receipt, "--json"}
	var reconciled authorReconciliation
	if err := json.Unmarshal([]byte(callEdit(t, 0, raw, args...)), &reconciled); err != nil || !reconciled.OK || len(reconciled.Effects) != 6 || !reconciled.CheckOK || !reconciled.Files[0].MatchesReviewed {
		t.Fatal(err, reconciled)
	}
	for _, effect := range reconciled.Effects {
		if effect.Status != "matches" || effect.Selector["round"] != "EVAL-002" {
			t.Fatal(effect)
		}
	}
	var lost authorReconciliation
	if err := json.Unmarshal([]byte(callEdit(t, 1, "", args...)), &lost); err != nil || lost.OK || lost.Unavailable == "" || lost.Receipt != "unverified" || len(lost.Effects) > 0 {
		t.Fatal(err, lost)
	}
	callEdit(t, 1, raw, "review", "edit", workflowID, "--from", "-", "--review", v.Review, "--json")
	if !reflect.DeepEqual(before, projectTree(t)) {
		t.Fatal("reconciliation or replay wrote to the checkout")
	}
	checkRoundOrder(t, two)
}

// An invalid round ID must not publish a complete verdict for the expected
// position, nor let a later round resolve findings from that broken history.
func checkRoundOrder(t *testing.T, body string) {
	t.Helper()
	for broken, id := range []string{"EVAL-001", "EVAL-002"} {
		putFile(t, reviewFile, strings.Replace(body, "## "+id, "## EVAL-999", 1))
		var report struct{ Record spec.Document }
		raw := cliResult(t, 1, "review", "check", workflowID, "--json")
		if err := json.Unmarshal([]byte(raw), &report); err != nil || len(report.Record.Evaluations) != 2 {
			t.Fatalf("missing evaluations for broken %s: %v", id, err)
		}
		for i, e := range report.Record.Evaluations {
			if e.Complete != (i < broken) || !e.Complete && (e.Verdict != "PENDING" || len(e.Decisions)+len(e.Results) > 0) {
				t.Errorf("incorrect result for %s after replacing %s: complete=%v verdict=%s", e.ID, id, e.Complete, e.Verdict)
			}
		}
	}
}

func testWithdrawReview(t *testing.T) {
	prepareWorkflow(t, true)
	cliResult(t, 0, "review", "new", workflowID)
	first, _, _ := applyReview(t, "EVAL-001", initialReview, initialReviewGrant)
	one := first.Proposal.Files[0].After
	cliResult(t, 0, "review", "reassess", workflowID, "--expect", digest(one), "--phase", "local", "--revision", "diff B")
	const add = `[{"op":"add-finding","round":"EVAL-002","title":"Recheck the minute","severity":"MINOR","evidence":"The clock varies."}]`
	reviewPreview(t, 64, strings.Replace(add, `"title"`, `"old":"","title"`, 1), reviewGrant(t, "EVAL-002", "add-finding REV"))
	reviewPreview(t, 64, add, reviewGrant(t, "EVAL-002", "add-finding REV Uncites=EVAL-001"))
	applyReview(t, "EVAL-002", add, "add-finding REV")
	f := selectedReview(t, "--round", "EVAL-002", "--item", "REV-002").Pending.Fields[0]
	if f.Title != "Recheck the minute" || f.Severity != "MINOR" || f.EndLine != f.Line+2 || !strings.HasSuffix(f.Value, "The clock varies.") {
		t.Fatal(f)
	}
	applyReview(t, "EVAL-002", fmt.Sprintf(`[{"op":"set-finding","round":"EVAL-002","id":"REV-002","old":%q,"title":"Recheck","severity":"MAJOR","evidence":"The minute differs.","sources":["EVAL-001"]}]`, f.Value), "set-finding REV-002 Cites=EVAL-001")
	f = selectedReview(t, "--round", "EVAL-002", "--item", "REV-002").Pending.Fields[0]
	const withdraw = `[{"op":"withdraw-finding","round":"EVAL-002","id":"REV-002","old":%q}]`
	request := fmt.Sprintf(withdraw, f.Value)
	const grant = "withdraw-finding REV-002 Uncites=EVAL-001"
	reviewPreview(t, 64, request, reviewGrant(t, "EVAL-002", grant))
	v, raw, receipt := applyReview(t, "EVAL-002", request, grant+",retire REV-002")
	const reservation = "- Retired: REV-002\n\n"
	two := v.Proposal.Files[0].After
	if !strings.Contains(two, reservation+"<!-- faber:index -->") || strings.Contains(two, "The minute differs.") {
		t.Fatal(v)
	}
	// The reservation belongs to the record. Only the selected evaluation
	// can establish withdrawal of the finding and its citation.
	for _, tc := range []struct{ body, withdrawal, citation, retirement string }{
		{two, "matches", "matches", "matches"},
		{strings.Replace(two, reservation, "", 1), "matches", "matches", "missing"},
		{v.Proposal.Files[0].Before, "mismatch", "mismatch", "mismatch"},
		{strings.ReplaceAll(v.Proposal.Files[0].Before, "REV-002", "REV-0002"), "unknown", "unknown", "unknown"},
		{strings.Replace(one, "<!-- faber:index -->", reservation+"<!-- faber:index -->", 1), "unknown", "unknown", "matches"},
		{one, "unknown", "unknown", "missing"},
		{strings.Replace(two, "- **Verdict** PENDING\n", "", 1), "matches", "matches", "matches"},
	} {
		putFile(t, reviewFile, tc.body)
		var result authorReconciliation
		out := callEdit(t, 1, raw, "review", "reconcile", workflowID, "--from", "-", "--review", v.Review, "--writer-status", "0", "--receipt", receipt, "--json")
		if err := json.Unmarshal([]byte(out), &result); err != nil || result.OK || len(result.Effects) != 2 ||
			result.Effects[0].Status != tc.withdrawal || len(result.Effects[0].Links) != 1 || result.Effects[0].Links[0].Status != tc.citation ||
			result.Effects[1].Status != tc.retirement {
			t.Fatal(err, out)
		}
		assertFile(t, reviewFile, tc.body)
	}
	// The reservation never joins the list of fields above the index.
	header, _, _ := strings.Cut(v.Proposal.Files[0].Before, "\n\n<!-- faber:index -->")
	putFile(t, reviewFile, strings.Replace(v.Proposal.Files[0].Before, header+"\n\n", header+"\n", 1))
	tight, _, _ := applyReview(t, "EVAL-002", request, grant+",retire REV-002")
	contains(t, tight.Proposal.Files[0].After, header+"\n\n"+reservation+"<!-- faber:index -->")

	putFile(t, reviewFile, two)
	applyReview(t, "EVAL-002", add, "add-finding REV")
	if f := selectedReview(t, "--round", "EVAL-002", "--item", "REV-003"); f.Pending.Fields[0].Title != "Recheck the minute" || len(f.Retired) != 1 {
		t.Fatal(f)
	}
}

func testReviewRefusals(t *testing.T) {
	prepareWorkflow(t, false)
	cliResult(t, 0, "review", "new", workflowID)
	const text = `{"op":"set-field","round":"EVAL-001","field":"summary","old":"","text":"Done."}`
	grant := reviewGrant(t, "EVAL-001", "set-field summary")
	if help := cliResult(t, 0, "review", "edit", "--help"); strings.Contains(help, "--save") || !strings.Contains(help, "Only review.md may change.") {
		t.Fatal(help)
	}
	before := projectTree(t)
	callEdit(t, 64, "["+text+"]", "review", "edit", workflowID, "--scope", grant, "--input", "-", "--save", archiveFile, "--json")
	if !reflect.DeepEqual(before, projectTree(t)) {
		t.Fatal("reviewer wrote a local archive")
	}
	for _, bad := range []string{
		"[" + text + "," + text + "]",
		"[" + strings.Replace(text, `"old":"",`, "", 1) + "]",
		"[" + strings.Replace(text, `"old":""`, `"old":null`, 1) + "]",
		"[" + strings.Replace(text, "Done.", `Done.\n\n#### REV-001: Hidden [MAJOR]`, 1) + "]",
		"[" + strings.Replace(text, "Done.", `Done.\n\n- AC-01: PASS — Hidden.`, 1) + "]",
		"[" + strings.Replace(text, "Done.", `<!-- hidden -->`, 1) + "]",
		"[" + strings.Replace(text, `"old":`, `"status":"PASS","old":`, 1) + "]",
	} {
		reviewPreview(t, 64, bad, grant)
	}
	for _, bad := range []string{
		strings.Replace(initialReview, `"status":"FAIL"`, `"status":"FAIL — extra"`, 1),
		strings.Replace(initialReview, `"severity":"MAJOR"`, `"severity":"MAJOR] extra [MAJOR"`, 1),
		strings.Replace(initialReview, `"id":"AC-01"`, `"id":""`, 1),
	} {
		reviewPreview(t, 64, bad, reviewGrant(t, "EVAL-001", initialReviewGrant))
	}
	reviewPreview(t, 1, "["+strings.Replace(text, `"old":""`, `"old":"Wrong"`, 1)+"]", grant)
	reviewPreview(t, 1, "["+strings.Replace(text, "EVAL-001", "EVAL-002", 1)+"]", grant)
	applyReview(t, "EVAL-001", initialReview, initialReviewGrant)
	reviewPreview(t, 1, `[{"op":"withdraw-finding","round":"EVAL-001","id":"REV-001","old":"#### REV-001: Deadline accepted [MAJOR]\n\nThe request passed at noon."}]`, reviewGrant(t, "EVAL-001", "withdraw-finding REV-001,retire REV-001"))
}

func testFindingAnchors(t *testing.T) {
	prepareWorkflow(t, false)
	cliResult(t, 0, "review", "new", workflowID)
	const add = `[{"op":"add-finding","round":"EVAL-001","title":"Clock skew","severity":"MINOR","evidence":"One clock was slow."}]`
	applyReview(t, "EVAL-001", add, "add-finding REV")
	finding := func() spec.ReviewField {
		return selectedReview(t, "--round", "EVAL-001", "--item", "REV-001").Pending.Fields[0]
	}
	withdraw := func() string {
		return fmt.Sprintf(`{"op":"withdraw-finding","round":"EVAL-001","id":"REV-001","old":%q}`, finding().Value)
	}
	change := func(title, severity string) string {
		return fmt.Sprintf(`[{"op":"set-finding","round":"EVAL-001","id":"REV-001","old":%q,"title":%q,"severity":%q,"evidence":"Measured a three-second delay."}]`, finding().Value, title, severity)
	}
	const grants = "withdraw-finding REV-001,retire REV-001"
	const cite = `{"op":"set-field","round":"EVAL-001","field":"summary","old":"","text":"See [the clock](#rev-001-clock-skew-minor)."}`
	const edit = "set-finding REV-001"
	for _, batch := range []string{cite + "," + withdraw(), withdraw() + "," + cite} {
		reviewPreview(t, 1, "["+batch+"]", reviewGrant(t, "EVAL-001", "set-field summary,"+grants))
	}
	rename := strings.Trim(change("Clock drift", "MAJOR"), "[]")
	for _, link := range []string{cite, strings.Replace(cite, "skew-minor", "drift-major", 1)} {
		for _, batch := range []string{link + "," + rename, rename + "," + link} {
			reviewPreview(t, 1, "["+batch+"]", reviewGrant(t, "EVAL-001", "set-field summary,"+edit))
		}
	}
	applyReview(t, "EVAL-001", "["+cite+"]", "set-field summary")
	check := func(file string) {
		t.Helper()
		incoming := finding().Incoming
		if len(incoming) != 1 || incoming[0].ID != file || incoming[0].Line == 0 {
			t.Fatal("missing Markdown reference", incoming)
		}
		if why := reviewPreview(t, 1, "["+withdraw()+"]", reviewGrant(t, "EVAL-001", grants)); !strings.Contains(why, file) {
			t.Fatal(why)
		}
	}
	check("review.md")
	for _, input := range []string{change("Clock skew", "MAJOR"), change("Clock drift", "MINOR")} {
		if why := reviewPreview(t, 1, input, reviewGrant(t, "EVAL-001", edit)); !strings.Contains(why, "review.md") {
			t.Fatal(why)
		}
	}
	applyReview(t, "EVAL-001", change("Clock skew", "MINOR"), edit)
	putFile(t, reviewFile, strings.Replace(readFile(t, reviewFile), "](#rev-001-", "](other.md#rev-001-", 1))
	body := readFile(t, scopeFile)
	putFile(t, scopeFile, body+"\n\nSee [the observation][clock].\n\n[clock]: ./review.md#rev-001-clock-skew-minor\n")
	check("requirements.md")
	putFile(t, scopeFile, body+"\n\n`[example](review.md#rev-001)` and [similar](review.md#rev-0010)\n")
	const research = workflowDir + "research.md"
	putFile(t, research, "# Research notes\n\n[Clock](review.md#rev-001-clock-skew-minor)\n")
	check("research.md")
	reviewPreview(t, 1, change("Clock drift", "MAJOR"), reviewGrant(t, "EVAL-001", edit))
	putFile(t, research, "# Research notes\n\n[Clock](review.md#rev-001)\n")
	applyReview(t, "EVAL-001", change("Clock drift", "MAJOR"), edit)
	check("research.md")
	putFile(t, research, "# Research notes\n")
	if len(finding().Incoming) != 0 {
		t.Fatal("code, another document or a different ID blocked withdrawal")
	}
	applyReview(t, "EVAL-001", "["+withdraw()+"]", grants)
}

func testPendingReviewLinks(t *testing.T) {
	prepareWorkflow(t, false)
	approveFixture(t, "plan")
	cliResult(t, 0, "execution", "new", workflowID)
	cliResult(t, 0, "review", "new", workflowID)
	const add = `[{"op":"add-finding","round":"EVAL-001","title":"Clock skew","severity":"MINOR","evidence":"One clock was slow."}]`
	applyReview(t, "EVAL-001", add, "add-finding REV")
	pin := digest(cliResult(t, 0, "execution", "show", workflowID))
	cliResult(t, 0, "execution", "record", workflowID, "--expect", pin, "--observe", "M01", "--phase", "local", "--revision", "diff A", "--evidence", "Recorded clock skew.", "--finding", "REV-001")
	f := selectedReview(t, "--round", "EVAL-001", "--item", "REV-001").Pending.Fields[0]
	if len(f.Incoming) != 1 || f.Incoming[0].ID != "EV-001" || f.Incoming[0].Line == 0 {
		t.Fatal(f)
	}
	withdraw := fmt.Sprintf(`[{"op":"withdraw-finding","round":"EVAL-001","id":"REV-001","old":%q}]`, f.Value)
	if why := reviewPreview(t, 1, withdraw, reviewGrant(t, "EVAL-001", "withdraw-finding REV-001,retire REV-001")); !strings.Contains(why, "EV-001") {
		t.Fatal(why)
	}
	const set = `[{"op":"set-field","round":"EVAL-001","field":"verification","old":"","text":"Compared both clocks.","sources":["EV-001"]}]`
	grant := reviewGrant(t, "EVAL-001", "set-field verification Cites=EV-001")
	reviewPreview(t, 64, set, reviewGrant(t, "EVAL-001", "set-field verification"))
	reviewPreview(t, 1, strings.Replace(set, "EV-001", "EV-999", 1), strings.Replace(grant, "EV-001", "EV-999", 1))
	applyReview(t, "EVAL-001", set, "set-field verification Cites=EV-001")
	field := selectedReview(t, "--round", "EVAL-001", "--item", "verification").Pending.Fields[0]
	if len(field.Links) != 1 || field.Links[0].ID != "EV-001" || field.Source != "Compared both clocks. [EV-001](execution.md#ev-001)" {
		t.Fatal(field)
	}
	clear := fmt.Sprintf(`[{"op":"set-field","round":"EVAL-001","field":"verification","old":%q,"text":""}]`, field.Value)
	reviewPreview(t, 64, clear, grant)
	applyReview(t, "EVAL-001", clear, "set-field verification Uncites=EV-001")
	field = selectedReview(t, "--round", "EVAL-001", "--item", "verification").Pending.Fields[0]
	if field.Value != "" || field.Complete || len(field.Links) != 0 {
		t.Fatal(field)
	}
	if text := cliResult(t, 0, "review", "show", workflowID, "--round", "EVAL-001", "--item", "REV-001"); !strings.Contains(text, "EV-001") || !strings.Contains(text, "Pending proposals") || strings.Contains(text, "Compared both clocks.") {
		t.Fatal(text)
	}
}

func testAmbiguousReview(t *testing.T) {
	prepareWorkflow(t, false)
	cliResult(t, 0, "review", "new", workflowID)
	cliResult(t, 64, "review", "show", workflowID, "--item", "AC-01", "--json")
	cliResult(t, 1, "review", "show", workflowID, "--round", "EVAL-001", "--item", "REV-001", "--json")
	cliResult(t, 1, "review", "show", workflowID, "--round", "EVAL-002", "--json")
	const line = "- AC-01: PENDING — ..."
	body := cliResult(t, 0, "review", "show", workflowID)
	putFile(t, reviewFile, strings.Replace(body, line, line+"\n"+line, 1))
	if out := cliResult(t, 1, "review", "show", workflowID, "--round", "EVAL-001", "--item", "AC-01", "--json"); !strings.Contains(out, "ambiguous_target") {
		t.Fatal(out)
	}
	const request = `[{"op":"set-result","round":"EVAL-001","id":"AC-01","old":"","status":"PASS","evidence":"The check passed."}]`
	reviewPreview(t, 1, request, reviewGrant(t, "EVAL-001", "set-result AC-01"))
}
