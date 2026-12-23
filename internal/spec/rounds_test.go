package spec_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/internal/spec"
)

func (p project) record(b spec.Batch) {
	p.t.Helper()
	r := p.inspect()
	c := spec.Change{Expected: r.Records[spec.Execution].Digest, Phase: "local", Revision: "diff B"}
	if _, err := r.Record(p.root, c, b); err != nil {
		p.t.Fatal(err)
	}
}

func TestReviewRoundTrip(t *testing.T) {
	p := newProject(t)
	p.draft(spec.Requirements)
	p.draft(spec.Plan)
	p.draft(spec.Execution)
	plan := p.read(spec.Plan)
	p.record(spec.Batch{Done: []string{"M01.TASK01", "M01.VAL01", "M01.CLOSE01"}, Evidence: "Expiry after one hour passed."})
	review := p.draft(spec.Review)
	body := strings.NewReplacer(
		"**Phase** Confirm timeouts", "**Phase** local",
		"**Revision** Confirm timeouts", "**Revision** diff B",
		"**Verdict** PENDING", "**Verdict** BLOCKED",
		"PENDING — Confirm timeouts", "FAIL — Two timers can release the same reservation.",
		"### 5.", "#### REV-001: Double release [BLOCKER]\n\nTwo timers both won.\n\n### 5.",
	).Replace(review)
	p.write(spec.Review, body)
	r := p.inspect()
	d := r.Records[spec.Review]
	if d.State != markdown.Partial || !d.Evaluations[0].Complete {
		t.Fatalf("expected a stale index only: %v", issues(d))
	}
	if _, err := r.IndexReview(p.root, "stale", false); err == nil {
		t.Fatal("index rewrote a different revision")
	}
	preview, err := r.IndexReview(p.root, d.Digest, true)
	if err != nil || p.read(spec.Review) != body || !strings.Contains(preview.Index, "| BLOCKED | 1 |") {
		t.Fatalf("dry run: %+v %v", preview, err)
	}
	first := p.indexReview()
	_, immutable, _ := strings.Cut(first, "\n## EVAL-001")
	p.record(spec.Batch{Reopen: []string{"M01.VAL01", "M01.CLOSE01"}, Findings: []string{"REV-001"}, Evidence: "Two timers raced."})
	p.record(spec.Batch{Done: []string{"M01.VAL01", "M01.CLOSE01"}, Findings: []string{"REV-001"}, Evidence: "Two timers ran.\n\nOnly one released the reservation."})
	if p.read(spec.Plan) != plan || p.read(spec.Review) != first {
		t.Fatal("execution changed a plan or review")
	}
	r = p.inspect()
	events := r.Records[spec.Execution].Evidence
	if len(events) != 3 || !slices.Equal(events[2].Findings, []string{"REV-001"}) || !strings.Contains(events[2].Text, "ran.\n\nOnly") {
		t.Fatalf("lost execution context: %+v", events)
	}
	c := spec.Change{Expected: r.Records[spec.Review].Digest, Phase: "local", Revision: "diff C"}
	if _, err = r.Reassess(p.root, c); err != nil {
		t.Fatal(err)
	}
	head, last, ok := strings.Cut(p.read(spec.Review), "\n## EVAL-002")
	if !ok || !strings.HasSuffix(head, immutable) || !strings.Contains(head, "**Last complete** · [EVAL-001](#eval-001) · **Pending** · [EVAL-002](#eval-002)") ||
		strings.Index(head, "| [EVAL-002]") >= strings.Index(head, "| [EVAL-001]") || !strings.Contains(last, "- REV-001: OPEN — ...") {
		t.Fatalf("history or pending index: %s %s", head, last)
	}
	last = strings.NewReplacer(
		"**Verdict** PENDING", "**Verdict** APPROVED",
		"### 1. Executive Summary", "### 1. Executive Summary\n\nThe race is fixed.",
		"### 2. Verification by Axis", "### 2. Verification by Axis\n\nThe timer ran twice.",
		"### 5. Recommended Next Steps", "### 5. Recommended Next Steps\n\nMonitor latency.",
		"PENDING — ...", "PASS — [EV-003](execution.md#ev-003) shows one release under contention.",
		"OPEN — ...", "RESOLVED — The race from [EVAL-001](#eval-001) no longer reproduces in [EV-003](execution.md#ev-003).",
	).Replace(last)
	p.write(spec.Review, head+"\n## EVAL-002"+strings.Replace(last, "Monitor latency.", "...", 1))
	draft := p.document(spec.Review)
	pending := draft.Evaluations[1]
	if draft.State != markdown.Partial || pending.Complete || pending.Verdict != "PENDING" ||
		!slices.Equal(pending.Open, []string{"REV-001"}) || len(pending.Results)+len(pending.Decisions)+len(pending.Sources) != 0 {
		t.Fatalf("draft issued a verdict or closed a prior finding: %+v %v", pending, issues(draft))
	}
	p.write(spec.Review, head+"\n## EVAL-002"+last)
	final := p.indexReview()
	d = p.document(spec.Review)
	if !d.Valid() || !strings.Contains(final, "| APPROVED | 0 |") || !strings.Contains(final, immutable) ||
		!slices.Equal(d.Evaluations[1].Sources["REV-001"], []string{"EVAL-001", "EV-003"}) {
		t.Fatalf("reassessment: %v", issues(d))
	}
	for old, bad := range map[string]string{
		"execution.md#ev-003":                 "execution.md#ev-001",
		"[EVAL-001](#eval-001) no":            "[EVAL-002](#eval-002) no",
		"shows one release under contention.": "[EV-003](execution.md#ev-003)",
		"### 3. AC Traceability":              "### 3. AC Traceability\n\n- REV-001: OPEN — misplaced",
		"The timer ran twice.":                "<!-- faber:index -->",
	} {
		p.write(spec.Review, strings.Replace(final, old, bad, 1))
		if p.document(spec.Review).State != markdown.Invalid {
			t.Errorf("accepted %s", bad)
		}
	}
	// Both decisions and criteria can be wrapped by the editor.
	wrapped := strings.NewReplacer("PASS — [EV-003]", "PASS — Tested twice with\n  [EV-003]", "race from [EVAL-001]", "race from\n  [EVAL-001]").Replace(final)
	p.write(spec.Review, wrapped)
	d = p.document(spec.Review)
	if !d.Valid() || !slices.Equal(d.Evaluations[1].Sources["AC-01"], []string{"EV-003"}) || !slices.Equal(d.Evaluations[1].Sources["REV-001"], []string{"EVAL-001", "EV-003"}) {
		t.Fatalf("lost wrapped proof: %v", issues(d))
	}
	for old, bad := range map[string]string{
		"PASS — Tested twice with\n  [EV-003](execution.md#ev-003) shows one release under contention.": "PASS — [EV-003](execution.md#ev-003). <!-- hidden -->",
		"Tested twice with\n  [EV-003](execution.md#ev-003) shows one release under contention.":        "[EV-003](execution.md#ev-003), [EV-001](execution.md#ev-001).",
		"The race from\n  [EVAL-001](#eval-001) no longer reproduces in [EV-003](execution.md#ev-003).": "[EV-003](execution.md#ev-003).",
		"**Verdict** APPROVED":                               "**Verdict** &hellip;",
		"**Revision** diff C\n":                              "**Revision** &zwnj;\n",
		"**Phase** local\n- **Revision** diff C\n":           "**Phase** local\n- **Revision** a&#8232;b\n",
		"**Revision** diff C":                                "**Revision** &#32;",
		"**Phase** local\n- **Revision** diff C":             "**Phase** local&#10;other\n- **Revision** diff C",
		"Tested twice with\n  [EV-003](execution.md#ev-003)": "Tested twice with\n  [EV-999](execution.md#ev-999)",
		"from\n  [EVAL-001](#eval-001)":                      "from\n  [EVAL-002](#eval-002)",
		"The timer ran twice.":                               "The timer ran twice. [EVAL-002](#eval-002)",
	} {
		p.write(spec.Review, strings.Replace(wrapped, old, bad, 1))
		d = p.document(spec.Review)
		if d.Valid() || d.Evaluations[1].Complete {
			t.Errorf("accepted %s", bad)
		}
	}
	for _, placeholder := range []string{
		"&#32;", "&hellip;", "<!-- hidden -->", "[**EV-999**](execution.md#ev-999)",
		"[EV-999](execution.md#ev-999", "[EV-999]\n  (execution.md#ev-999)", "[EV-999](execution.md#ev-\n  999)",
		"<!-- info --> Verified [EV-999](execution.md#ev-999).",
		"Verified by [EV-999][wrong].\n\n[wrong]: execution.md#ev-999",
	} {
		for _, reason := range []string{
			"[EV-003](execution.md#ev-003) shows one release under contention.",
			"The race from [EVAL-001](#eval-001) no longer reproduces in [EV-003](execution.md#ev-003).",
		} {
			p.write(spec.Review, strings.Replace(final, reason, placeholder, 1))
			d = p.document(spec.Review)
			if d.Valid() || d.Evaluations[1].Complete || !slices.Contains(d.Evaluations[1].Open, "REV-001") {
				t.Errorf("accepted invalid proof %q for %q", placeholder, reason)
			}
		}
	}
	p.write(spec.Review, strings.Replace(final, "The timer ran twice.", "Verified [EV-999](\n  execution.md#ev-999).", 1))
	if p.document(spec.Review).State != markdown.Invalid {
		t.Error("accepted a broken reference in shared evidence")
	}
	before := p.read(spec.Execution)
	for _, future := range []string{
		strings.ReplaceAll(final, "[EV-003](execution.md#ev-003)", "[EV-004](execution.md#ev-004)"),
		strings.Replace(final, "The timer ran twice.", "> The test uses [EV-004](execution.md#ev-004).", 1),
	} {
		p.write(spec.Review, future)
		r = p.inspect()
		if r.Records[spec.Review].State != markdown.Invalid {
			t.Fatal("review accepted an unrecorded event")
		}
		c = spec.Change{Phase: "local", Revision: "diff D", Expected: r.Records[spec.Execution].Digest}
		if _, err := r.Record(p.root, c, spec.Batch{Observe: "M01", Evidence: "Something else."}); err == nil || !strings.Contains(err.Error(), "unrecorded EV-004") || p.read(spec.Execution) != before {
			t.Fatalf("retroactive verification: %v", err)
		}
	}
	p.write(spec.Review, strings.Replace(wrapped, "The timer ran twice.", "Example: `[EV-999](execution.md#ev-999)`", 1))
	if d = p.document(spec.Review); !d.Valid() {
		t.Fatal(issues(d))
	}
	p.write(spec.Review, strings.Replace(final, "### 5.", "#### REV-001: Another bug [MINOR]\n\n### 5.", 1))
	r = p.inspect()
	if r.Records[spec.Execution].Valid() || !strings.Contains(strings.Join(issues(r.Records[spec.Execution]), " "), "declared review findings") {
		t.Fatal("ambiguous finding in execution")
	}
	p.write(spec.Review, final)
	p.write(spec.Execution, strings.ReplaceAll(p.read(spec.Execution), "REV-001", "REV-999"))
	r = p.inspect()
	if r.Records[spec.Execution].Valid() || r.Records[spec.Review].Valid() {
		t.Fatal("a broken event chain still supports approval")
	}
}

func TestExplicitRecordLinks(t *testing.T) {
	p := newProject(t)
	req := p.draft(spec.Requirements)
	p.write(spec.Requirements, req+"\nSee [REF-01](research.md).\n")
	if p.document(spec.Requirements).Valid() {
		t.Fatal("accepted a citation without research")
	}
	p.draft(spec.Research)
	if d := p.document(spec.Requirements); !d.Valid() || !slices.Equal(d.Coverage["AC-01"], []string{"FR-01", "NFR-01"}) {
		t.Fatalf("missing links: %#v %v", d.Coverage, issues(d))
	}
	for _, refs := range []string{"FR-01, FR-01", "FR-01, NFR-99", "FR-99"} {
		p.write(spec.Requirements, strings.Replace(req, "FR-01, NFR-01", refs, 1))
		if p.document(spec.Requirements).Valid() {
			t.Errorf("accepted %q", refs)
		}
	}
	p.write(spec.Requirements, req)
	plan := p.draft(spec.Plan)
	p.write(spec.Plan, strings.Replace(plan, "- FINAL02:", "### Local\n\n- FINAL02:", 1))
	if p.document(spec.Plan).Valid() {
		t.Fatal("ambiguous final phase anchor")
	}
	p.write(spec.Plan, plan)
	execution := p.draft(spec.Execution)
	r := p.inspect()
	for _, phase := range []string{"archive", "local"} {
		c := spec.Change{Expected: r.Records[spec.Execution].Digest, Phase: phase, Revision: "working tree"}
		b := spec.Batch{Observe: "M01", Evidence: "Observed a timeout."}
		if phase == "local" {
			b.Findings = []string{"REV-001"}
		}
		if _, err := r.Record(p.root, c, b); err == nil || p.read(spec.Execution) != execution {
			t.Errorf("allowed an ungrounded event for %s", phase)
		}
	}
}

func TestReviewRechecksSnapshot(t *testing.T) {
	p := newProject(t)
	p.draft(spec.Research)
	scope := p.draft(spec.Requirements)
	p.write(spec.Requirements, scope+"\nSee [REF-01](research.md).\n")
	p.draft(spec.Plan)
	p.draft(spec.Execution)
	p.record(spec.Batch{Observe: "M01", Evidence: "No clock skew."})
	p.write(spec.Review, strings.NewReplacer("**Phase** Confirm timeouts", "**Phase** local", "**Revision** Confirm timeouts", "**Revision** diff B", "**Verdict** PENDING", "**Verdict** APPROVED", "PENDING — Confirm timeouts", "PASS — [EV-001](execution.md#ev-001) ruled out clock skew.").Replace(p.draft(spec.Review)))
	first := p.indexReview()
	r := p.inspect()
	review := r.Records[spec.Review]
	if !review.Valid() {
		t.Fatal(issues(review))
	}
	for _, kind := range []string{spec.Plan, spec.Research, spec.Requirements, spec.Execution, spec.Review} {
		before := p.read(kind)
		after := before + "\nAdditional manual notes.\n"
		p.write(kind, after)
		expected := first
		if kind == spec.Review {
			expected = after
		}
		if _, err := r.IndexReview(p.root, review.Digest, false); err == nil || !strings.Contains(err.Error(), "concurrent edit") || p.read(spec.Review) != expected {
			t.Fatalf("index ignored %s: %v", kind, err)
		}
		if _, err := r.Reassess(p.root, spec.Change{Expected: review.Digest, Phase: "local", Revision: "next"}); err == nil || !strings.Contains(err.Error(), "concurrent edit") || p.read(spec.Review) != expected {
			t.Fatalf("reassessment ignored %s: %v", kind, err)
		}
		p.write(kind, before)
	}
}

func TestSharedObservation(t *testing.T) {
	p := newProject(t)
	p.draft(spec.Requirements)
	plan := p.draft(spec.Plan)
	start, end := strings.Index(plan, "### M01:"), strings.Index(plan, "## 5.")
	p.write(spec.Plan, plan[:end]+strings.ReplaceAll(plan[start:end], "M01", "M02")+plan[end:])
	p.draft(spec.Execution)
	p.record(spec.Batch{Observe: "M01,M02", Evidence: "Ran the clock suite across both milestones."})
	r := p.inspect()
	d := r.Records[spec.Execution]
	if !d.Valid() || len(d.Evidence) != 1 || !slices.Equal(d.Evidence[0].Milestones, []string{"M01", "M02"}) ||
		spec.Summarize(r).Items.Marked != 0 || !strings.Contains(p.read(spec.Execution), "**Observed** `M01`, `M02`") {
		t.Fatalf("shared observation: %+v %v", d.Evidence, issues(d))
	}
	p.record(spec.Batch{Correct: "EV-001", Evidence: "Two clocks differed."})
	r = p.inspect()
	d = r.Records[spec.Execution]
	if !slices.Equal(d.Evidence[1].Milestones, d.Evidence[0].Milestones) {
		t.Fatalf("lost shared scope: %+v", d.Evidence)
	}
	for _, scope := range []string{"M01,M01", "M01,FINAL", "M01,M03", "M01,"} {
		change := spec.Change{Expected: d.Digest, Phase: "local", Revision: "diff"}
		if _, err := r.Record(p.root, change, spec.Batch{Observe: scope, Evidence: "Ran tests"}); err == nil || p.document(spec.Execution).Digest != d.Digest {
			t.Fatalf("accepted invalid scope %q", scope)
		}
	}
}
