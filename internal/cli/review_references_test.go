package cli

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func TestReviewPreservesMarkdownReferences(t *testing.T) {
	prepareWorkflow(t, false)
	cliResult(t, 0, "review", "new", workflowID)
	const earlier = "Compared ![clock][figure] with the [expected result][guide]."
	first := strings.Replace(initialReview, "Checked the exact boundary.", earlier, 1)
	applyReview(t, "EVAL-001", first, initialReviewGrant)
	cliResult(t, 0, "review", "check", workflowID)
	cliResult(t, 0, "review", "reassess", workflowID, "--expect", digest(readFile(t, reviewFile)), "--phase", "local", "--revision", "diff B")

	const round = "EVAL-002"
	set := func(field, old, text string) string {
		t.Helper()
		data, err := json.Marshal([]map[string]string{{"op": "set-field", "round": round, "field": field, "old": old, "text": text}})
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	const peer = "Compared ![new clock][sample] with the [new result][notes]."
	applyReview(t, round, set("verification", "", peer), "set-field verification")
	draft := readFile(t, reviewFile)
	const grant = "set-field summary"
	scope := reviewGrant(t, round, grant)
	for _, tc := range []struct{ name, old, next string }{
		{"new image in completed round", "", "[figure]: diagram.png"},
		{"new image in pending field", "", "[sample]: diagram.png"},
		{"new link in completed round", "", "[guide]: expected.md"},
		{"new link in pending field", "", "[notes]: expected.md"},
		{"changed image", "[figure]: old.png", "[figure]: new.png"},
		{"removed image", "[sample]: old.png", ""},
		{"changed link title", `[guide]: expected.md "Original"`, `[guide]: expected.md "Changed"`},
		{"changed image title", `[sample]: old.png "Original"`, `[sample]: old.png "Changed"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			old := ""
			if tc.old != "" {
				old = "Existing summary.\n\n" + tc.old
			}
			body := strings.Replace(draft, "### 1. Executive Summary\n\n### 2.", "### 1. Executive Summary\n\n"+old+"\n\n### 2.", 1)
			putFile(t, reviewFile, body)
			next := strings.TrimSpace("New summary.\n\n" + tc.next)
			out := reviewPreview(t, 1, set("summary", old, next), scope)
			if !strings.Contains(out, "unverified") {
				t.Fatal(out)
			}
		})
	}

	// Unchanged references can move when the index or a neighboring field grows.
	// The author may also change links and images within the selected field.
	const shared = "\n\n[figure]: diagram.png\n[notes]: expected.md"
	const old = "See ![clock][local].\n\n[local]: old.png" + shared
	const next = "See [![clock][local]](guide.md).\n\n[local]: new.png" + shared
	body := strings.Replace(draft, "### 1. Executive Summary\n\n### 2.", "### 1. Executive Summary\n\n"+old+"\n\n### 2.", 1)
	putFile(t, reviewFile, body)
	batch := strings.TrimSuffix(set("summary", old, next), "]") + "," + strings.TrimPrefix(set("revision", "diff B", "diff B with notes"), "[")
	applyReview(t, round, batch, grant+",set-field revision,index EVAL-002")
	if saved := readFile(t, reviewFile); !strings.Contains(saved, next) || !strings.Contains(saved, earlier) || !strings.Contains(saved, peer) {
		t.Fatal(saved)
	}
}

func TestReviewIndexKeepsReferences(t *testing.T) {
	prepareWorkflow(t, false)
	approveFixture(t, "plan")
	cliResult(t, 0, "execution", "new", workflowID)
	const execution = workflowDir + "execution.md"
	cliResult(t, 0, "execution", "record", workflowID, "--expect", digest(readFile(t, execution)),
		"--phase", "local", "--revision", "diff A", "--observe", "M01", "--evidence", "Checked the boundary.")
	cliResult(t, 0, "review", "new", workflowID)
	first := strings.Replace(initialReview, "The request passed at noon.", "The request passed at noon [ EV-001 ][proof].", 1)
	applyReview(t, "EVAL-001", first, initialReviewGrant)
	const marker = "<!-- faber:index -->"
	const definition = "[proof]: execution.md#ev-001\n\n"
	original := readFile(t, reviewFile)
	stale := strings.Replace(original, marker+"\n", marker+"\n"+definition, 1)
	putFile(t, reviewFile, stale)
	checkProof := func() {
		t.Helper()
		if f := selectedReview(t, "--index"); f.Latest == nil || !slices.Equal(f.Latest.Sources["AC-01"], []string{"EV-001"}) {
			t.Fatal("expected a reference to the original execution event", f.Latest)
		}
	}
	checkProof()
	for _, flags := range [][]string{{"--dry-run"}, {}} {
		args := append([]string{"review", "index", workflowID, "--expect", digest(stale), "--json"}, flags...)
		if out := cliResult(t, 1, args...); !strings.Contains(out, "cannot safely refresh") {
			t.Fatal(out)
		}
		assertFile(t, reviewFile, stale)
	}
	cliResult(t, 1, "review", "reassess", workflowID, "--expect", digest(stale), "--phase", "local", "--revision", "diff B")
	assertFile(t, reviewFile, stale)

	// A reference outside the index survives a normal refresh and reassessment.
	restored := strings.Replace(original, marker, definition+marker, 1)
	putFile(t, reviewFile, strings.Replace(restored, "**Last complete**", "**Stale**", 1))
	if body := indexReview(t, workflowID); body != restored {
		t.Fatal("index refresh changed the review outside the table", body)
	}
	checkProof()
	cliResult(t, 0, "review", "reassess", workflowID, "--expect", digest(restored), "--phase", "local", "--revision", "diff B")
	checkProof()
}

func TestReviewReconcileClaimVisibility(t *testing.T) {
	prepareWorkflow(t, false)
	cliResult(t, 0, "review", "new", workflowID)
	applyReview(t, "EVAL-001", initialReview, initialReviewGrant)
	cliResult(t, 0, "review", "reassess", workflowID, "--expect", digest(readFile(t, reviewFile)), "--phase", "local", "--revision", "diff B")
	const input = `[
{"op":"set-result","round":"EVAL-002","id":"AC-01","old":"","status":"PASS","evidence":"![clock][image]"},
{"op":"set-decision","round":"EVAL-002","id":"REV-001","old":"","status":"RESOLVED","evidence":"![clock][image]"},
{"op":"set-result","round":"EVAL-002","id":"AC-02","old":"","status":"PASS","evidence":"The clock passed. ![clock][image]"}
]`
	p, raw, receipt := applyReview(t, "EVAL-002", input, "set-result AC-01,set-decision REV-001,set-result AC-02")
	body := readFile(t, reviewFile)
	const summary = "### 1. Executive Summary\n\n### 2."
	peer := strings.Replace(body, summary, "### 1. Executive Summary\n\nSee the examples.\n\n[image]: clock.png\n\n### 2.", 1)
	putFile(t, reviewFile, peer)
	result := reconcileDraftEdit(t, "review", raw, p.Review, receipt, 1)
	if len(result.Effects) != 3 {
		t.Fatal(result.Effects)
	}
	for i, id := range []string{"AC-01", "REV-001", "AC-02"} {
		field := selectedReview(t, "--round", "EVAL-002", "--item", id).Pending.Fields[0]
		want := authorMismatch
		if id == "AC-02" {
			want = authorMatches
		}
		if field.Complete != (want == authorMatches) || result.Effects[i].Status != want {
			t.Errorf("%s: complete %t, got %s, want %s", id, field.Complete, result.Effects[i].Status, want)
		}
	}
}

func TestReviewReconcileProseVisibility(t *testing.T) {
	prepareWorkflow(t, false)
	cliResult(t, 0, "review", "new", workflowID)
	const input = `[
{"op":"set-field","round":"EVAL-001","field":"summary","old":"","text":"Timing: ![clock][image]."},
{"op":"set-field","round":"EVAL-001","field":"next","old":"","text":"![clock][image]"},
{"op":"add-finding","round":"EVAL-001","title":"Check the legend","severity":"MINOR","evidence":"![clock][image]"}
]`
	p, raw, receipt := applyReview(t, "EVAL-001", input, "set-field summary,set-field next,add-finding REV")
	body := readFile(t, reviewFile)
	for _, label := range []string{"other", "image"} {
		const verification = "### 2. Verification by Axis"
		updated := strings.Replace(body, verification, verification+"\n\nChecked the clock.\n\n["+label+"]: clock.png", 1)
		putFile(t, reviewFile, updated)
		result := reconcileDraftEdit(t, "review", raw, p.Review, receipt, 1)
		if len(result.Effects) != 3 {
			t.Fatal(result.Effects)
		}
		for i, id := range []string{"summary", "next", "REV-001"} {
			field := selectedReview(t, "--round", "EVAL-001", "--item", id).Pending.Fields[0]
			want := authorMatches
			if label == "image" && id != "summary" {
				want = authorMismatch
			}
			if field.Complete != (want == authorMatches) || result.Effects[i].Status != want {
				t.Errorf("%s with definition %s: complete %t, got %s, want %s", id, label, field.Complete, result.Effects[i].Status, want)
			}
		}
	}
}

func TestReviewReconcileVisibility(t *testing.T) {
	prepareWorkflow(t, false)
	cliResult(t, 0, "review", "new", workflowID)
	applyReview(t, "EVAL-001", initialReview, initialReviewGrant)
	cliResult(t, 0, "review", "reassess", workflowID, "--expect", digest(readFile(t, reviewFile)), "--phase", "local", "--revision", "diff B")
	const input = `[
{"op":"set-result","round":"EVAL-002","id":"AC-01","old":"","status":"PASS","evidence":"Noon was refused.","sources":["EVAL-001"]},
{"op":"set-decision","round":"EVAL-002","id":"REV-001","old":"","status":"RESOLVED","evidence":"The boundary test passed."},
{"op":"set-field","round":"EVAL-002","field":"revision","old":"diff B","text":"diff C"}
]`
	const grants = "set-result AC-01 Cites=EVAL-001,set-decision REV-001,set-field revision,index EVAL-002"
	p, raw, receipt := applyReview(t, "EVAL-002", input, grants)
	body := readFile(t, reviewFile)
	date := selectedReview(t, "--index").Latest.Date
	for i, id := range []string{"AC-01", "REV-001", "revision"} {
		t.Run(id, func(t *testing.T) {
			putFile(t, reviewFile, body)
			line := selectedReview(t, "--round", "EVAL-002", "--item", id).Pending.Fields[0].Source
			// A field stays in its list, so only its value can hide.
			hidden := strings.Replace(body, line, "\n<div hidden>\n\n"+line+"\n\n</div>\n", 1)
			if id == "revision" {
				hidden = strings.Replace(body, line, "- **Revision** <span hidden>diff C</span>", 1)
			}
			putFile(t, reviewFile, hidden)
			if f := selectedReview(t, "--round", "EVAL-002", "--item", id); f.Pending.Fields[0].Complete {
				t.Fatal("unexpected visible field", id)
			}
			result := reconcileDraftEdit(t, "review", raw, p.Review, receipt, 1)
			if result.CheckOK || len(result.Effects) != 4 {
				t.Fatal(result.Effects)
			}
			for j, effect := range result.Effects {
				want := authorMatches
				if j == i {
					want = authorMismatch
				}
				if effect.Status != want {
					t.Fatalf("hidden %s, effect %s: got %s, want %s", id, effect.ID, effect.Status, want)
				}
			}
		})
	}
	// A later date disqualifies the proof. The field and citation remain visible.
	predated := strings.Replace(body, "- **Date** "+date, "- **Date** 2999-01-01", 1)
	putFile(t, reviewFile, predated)
	if out := cliResult(t, 1, "review", "check", workflowID, "--json"); !strings.Contains(out, `"code": "proof"`) {
		t.Fatal(out)
	}
	result := reconcileDraftEdit(t, "review", raw, p.Review, receipt, 1)
	if result.CheckOK || result.Effects[0].Status != authorMatches || result.Effects[0].Links[0].Status != authorMatches {
		t.Fatal(result)
	}
}
