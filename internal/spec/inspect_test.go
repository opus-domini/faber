package spec

import (
	"bytes"
	"testing"

	"github.com/opus-domini/faber/internal/markdown"
)

func FuzzRecordInspection(f *testing.F) {
	r := Report{ID: "2026-01/05-compare-expiry-clocks", Records: map[string]*Document{
		Requirements: {Report: markdown.Report{State: markdown.Recognized, Digest: "requirements"}, Criteria: []string{"AC-01"}},
		Plan:         {Report: markdown.Report{State: markdown.Recognized, Digest: "plan"}, Final: []Item{{ID: "FINAL01", Phase: "Local", anchor: "local", Text: "Check both clocks."}}},
	}}
	initial, err := r.executionDraft(false)
	if err != nil {
		f.Fatal(err)
	}
	f.Add(string(bytes.TrimPrefix(initial, []byte(marker(Execution)+"\n"))) + "\n### Evidence\n\n#### EV-001\n\n**Observed**\n\n_2026-12-15 · local · diff_\n\nExample\n")

	for _, s := range []string{"", "### M01: step\r\n- [ ] M01.TASK01: read\r\n", "- [ ] broken", "~~~\n- [x] M01.TASK01: skip", "<!-- faber:index -->\n<!-- /faber:index -->\n\n## EVAL-001\n\n> Date: 2026-12-12\n> Phase: local", "<div>\n- [ ] item\n</div>", "- [ ] item\n===\n", "## 5. Milestones\n\n### M01: Work\n- [X] M01.VAL01 (AC-01): check"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 32768 {
			t.Skip()
		}
		for _, kind := range []string{Research, Requirements, Plan, Execution, Review} {
			raw := []byte(marker(kind) + "\n" + s)
			d := Document{source: bytes.Clone(raw)}
			r.analyze(kind, &d)
			if !bytes.Equal(raw, d.source) {
				t.Fatal("inspection changed source")
			}
			for _, item := range d.marks {
				if item.offset < 3 || !bytes.HasPrefix(raw[item.offset-3:], []byte("- [")) || !bytes.ContainsAny(raw[item.offset:item.offset+1], " xX") {
					t.Fatal("invalid source offset")
				}
			}
			if d.Valid() && len(d.Issues) != 0 {
				t.Fatal("recognized with issues")
			}
		}
	})
}
