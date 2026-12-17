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
	plan := p.draft(spec.Plan)
	p.draft(spec.Execution)
	p.record(spec.Batch{Done: []string{"M01.TASK01", "M01.VAL01", "M01.CLOSE01"}, Evidence: "Expiry after one hour passed."})
	review := p.draft(spec.Review)
	body := strings.NewReplacer(
		"Phase: Confirm timeouts", "Phase: local",
		"Revision: Confirm timeouts", "Revision: diff B",
		"Verdict: PENDING", "Verdict: BLOCKED",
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
		"Verdict: PENDING", "Verdict: APPROVED",
		"### 1. Executive Summary", "### 1. Executive Summary\n\nThe race is fixed.",
		"### 2. Verification by Axis", "### 2. Verification by Axis\n\nThe timer ran twice.",
		"### 5. Recommended Next Steps", "### 5. Recommended Next Steps\n\nMonitor latency.",
		"PENDING — ...", "PASS — [EV-003](execution.md#ev-003) shows one release under contention.",
		"OPEN — ...", "RESOLVED — The race from [EVAL-001](#eval-001) no longer reproduces in [EV-003](execution.md#ev-003).",
	).Replace(last)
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
	p.write(spec.Review, strings.NewReplacer("Phase: Confirm timeouts", "Phase: local", "Revision: Confirm timeouts", "Revision: diff B", "Verdict: PENDING", "Verdict: APPROVED", "PENDING — Confirm timeouts", "PASS — [EV-001](execution.md#ev-001) ruled out clock skew.").Replace(p.draft(spec.Review)))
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
