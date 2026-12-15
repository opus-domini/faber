package spec_test

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/internal/spec"
)

func TestPreviewFacts(t *testing.T) {
	p := newProject(t)
	req := p.draft(spec.Requirements)
	plan := p.draft(spec.Plan) + `
## Evidence

- 2026-12-14 · Completed M01.TASK01, M01.VAL01 · local · diff · Read &lt;b&gt; · mentions M01.CLOSE01
- 2026-12-14 · Reopened M01.VAL01 · local · diff · try again

~~~
- 2026-12-14 · Completed M01.CLOSE01 · local · diff · verbatim
~~~

## Notes

- 2026-12-14 · Completed M01.CLOSE01 · local · diff · unrelated

## Evidence

- 2026-12-15 · Completed M01.VAL01 · local · diff · last
- 2026-12-15 · Completed M01.TASK01, bogus · local · diff · malformed
`
	p.write(spec.Plan, plan)
	review := strings.NewReplacer("Revision: Confirm timeouts", "Revision: first", "Verdict: PENDING", "Verdict: APPROVED", "PENDING — Confirm timeouts", "PASS — native tests").Replace(p.draft(spec.Review))
	review += `
## Re-evaluation (2026-12-15)

> Phase: local
> Revision: second
> Verdict: CHANGES_REQUESTED

- AC-01: FAIL — timeout

## Re-evaluation (2026-12-15)

> Phase: local
> Revision: third
> Verdict: PENDING

- AC-01: PENDING — ...
`
	p.write(spec.Review, review)
	r := p.inspect()
	d := r.Records[spec.Plan]
	p.write(spec.Plan, strings.Replace(plan, "M01.VAL01 (", "M01.TASK01 (", 1))
	if d.Source() != plan || d.Digest != fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(plan))) {
		t.Fatal("inspection did not retain original source")
	}
	if !d.Valid() || len(d.Evidence) != 3 || !slices.Equal(d.Evidence[0].IDs, []string{"M01.TASK01", "M01.VAL01"}) || d.Evidence[1].Action != "Reopened" || d.Evidence[2].Text != "last" {
		t.Fatalf("%+v %v", d.Evidence, issues(d))
	}
	// A raw extra separator could belong to any of the three free-text fields.
	if e := d.Evidence[0]; e.Phase != "" || e.Revision != "" || e.Text != "local · diff · Read <b> · mentions M01.CLOSE01" {
		t.Fatalf("ambiguous evidence must keep the entire passage: %+v", e)
	}
	line := func(s string, n int) string { return strings.Split(s, "\n")[n-1] }
	if !strings.Contains(line(plan, d.Evidence[1].Line), "try again") || !strings.HasPrefix(line(plan, d.Milestones[0].Line), "### M01:") || !strings.Contains(line(req, r.Records[spec.Requirements].Declarations[0].Line), "AC-01:") {
		t.Fatal("wrong source lines")
	}
	if bad := p.document(spec.Plan); bad.State != markdown.Invalid || len(bad.Evidence) != 0 {
		t.Fatal("linked ambiguous evidence")
	}
	check := r.Records[spec.Review]
	ev := check.Evaluations
	if check.State != markdown.Partial || len(ev) != 3 || ev[0].Results[0].Status != "PASS" || ev[1].Results[0].Status != "FAIL" || !strings.HasSuffix(line(review, ev[1].Results[0].Line), "timeout") || len(ev[2].Results) != 0 || ev[2].Verdict != "PENDING" {
		t.Fatalf("%+v %v", ev, issues(check))
	}
	if !ev[0].Complete || !ev[1].Complete || ev[2].Complete {
		t.Fatalf("pending draft changed the scope of prior decisions: %+v", ev)
	}
	complete := strings.NewReplacer("Verdict: PENDING", "Verdict: APPROVED", "PENDING — ...", "PASS — fixed").Replace(review)
	for _, draft := range []string{
		strings.Replace(complete, "> Revision: third\n", "", 1),
		strings.Replace(complete, "PASS — fixed", "PENDING — ...", 1),
		strings.Replace(complete, "PASS — fixed", "PASS — ...", 1),
	} {
		p.write(spec.Review, draft)
		doc := p.document(spec.Review)
		if doc.State != markdown.Partial || !doc.Evaluations[0].Complete || doc.Evaluations[2].Complete || doc.Evaluations[2].Verdict != "APPROVED" {
			t.Errorf("unexpected evaluation scope: %+v, %v", doc.Evaluations, issues(doc))
		}
	}
}

func TestEvidenceFieldBoundaries(t *testing.T) {
	for _, tc := range []struct{ phase, revision, text string }{
		{"local · integration", "abc1234", "repeat only"},
		{"local", "base · head", "rerun"},
		{"local", "diff", "one · two · three"},
		{"· · tests", "A · · B", "<b> · &#183; · end"},
	} {
		p := newProject(t)
		p.draft(spec.Requirements)
		p.draft(spec.Plan)
		report := p.inspect()
		c := spec.Change{Expected: report.Records[spec.Plan].Digest, Phase: tc.phase, Revision: tc.revision}
		b := spec.Batch{Done: []string{"M01.VAL01"}, Evidence: tc.text}
		if _, err := report.Record(p.root, c, b); err != nil {
			t.Fatal(err)
		}
		events := p.document(spec.Plan).Evidence
		if len(events) != 1 || events[0].Phase != tc.phase || events[0].Revision != tc.revision || events[0].Text != tc.text {
			t.Errorf("recorded %+v, read %+v", tc, events)
		}
	}
}
