package cli

import (
	"strings"
	"testing"
)

func TestReviewChangesRequested(t *testing.T) {
	const empty = `{"op":"set-field","round":"EVAL-001","field":"findings","old":"","text":"No findings."}`
	const second = `{"op":"add-finding","round":"EVAL-001","title":"Missing legend","severity":"MINOR","evidence":"The legend omits the time zone."}`
	for _, tc := range []struct {
		name, severity      string
		anotherMinor, valid bool
	}{
		{"none", "", false, false},
		{"suggestion", "SUGGESTION", false, false},
		{"minor and suggestion", "SUGGESTION", true, false},
		{"single minor", "MINOR", false, false},
		{"multiple minor", "MINOR", true, true},
		{"major", "MAJOR", false, true},
		{"blocker", "BLOCKER", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			prepareWorkflow(t, false)
			cliResult(t, 0, "review", "new", workflowID)
			findings, grants := strings.Replace(initialFinding, "MAJOR", tc.severity, 1), "add-finding REV"
			if tc.severity == "" {
				findings, grants = empty, "set-field findings"
			}
			if tc.anotherMinor {
				findings += "," + second
				grants += ",add-finding REV"
			}
			input := strings.NewReplacer(initialFinding, findings, `"FAIL"`, `"PASS"`).Replace(initialReview)
			grant := strings.Replace(initialReviewGrant, "add-finding REV", grants, 1)
			if tc.valid {
				applyReview(t, "EVAL-001", input, grant)
				cliResult(t, 0, "review", "check", workflowID)
				return
			}
			raw := reviewPreview(t, 1, input, reviewGrant(t, "EVAL-001", grant))
			if !strings.Contains(raw, "invalid_review") || !strings.Contains(raw, "open") {
				t.Fatal(raw)
			}
		})
	}
}

func TestReviewPendingVerdict(t *testing.T) {
	prepareWorkflow(t, false)
	cliResult(t, 0, "review", "new", workflowID)
	const round = "EVAL-001"
	const verdict = "CHANGES_REQUESTED"
	// A person recorded a verdict without the supporting fields. The
	// reviewer must acknowledge that value even if the verdict stands.
	draft, _, _ := applyReview(t, round, initialReviewDraft+"]", initialReviewFields+",index EVAL-001")
	putFile(t, reviewFile, strings.NewReplacer("- **Verdict** PENDING", "- **Verdict** "+verdict, "Checked the exact boundary.", "...").Replace(draft.Proposal.Files[0].After))
	f := selectedReview(t, "--round", round, "--item", "verdict")
	if f.Pending == nil || f.Latest != nil || len(f.Pending.Fields) != 1 || f.Pending.Fields[0].Value != verdict {
		t.Fatalf("expected a pending verdict with its original value: %+v", f)
	}
	const change = `[
{"op":"set-field","round":"EVAL-001","field":"verification","old":"","text":"Verified the boundary with the team."},
{"op":"complete","round":"EVAL-001","old":"","verdict":"CHANGES_REQUESTED"}
]`
	const grants = "set-field verification,complete EVAL-001,index EVAL-001"
	raw := reviewPreview(t, 1, change, reviewGrant(t, round, grants))
	if !strings.Contains(raw, "stale_value") {
		t.Fatal(raw)
	}
	input := strings.Replace(change, `"old":"","verdict"`, `"old":"CHANGES_REQUESTED","verdict"`, 1)
	applyReview(t, round, input, grants)
	cliResult(t, 0, "review", "check", workflowID)
	f = selectedReview(t, "--index")
	if f.Pending != nil || f.Latest == nil || f.Latest.Verdict != verdict {
		t.Fatalf("verdict was not completed with its evidence: %+v", f)
	}
}
