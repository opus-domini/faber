package spec

import (
	"bytes"
	"testing"

	"github.com/opus-domini/faber/internal/markdown"
)

func FuzzRecordInspection(f *testing.F) {
	for _, s := range []string{"", "### M01: step\r\n- [ ] M01.TASK01: read\r\n", "- [ ] broken", "~~~\n- [x] M01.TASK01: skip", "## Re-evaluation (2026-12-12)\n> Phase: local", "<div>\n- [ ] item\n</div>", "- [ ] item\n===\n", "## 5. Milestones\n\n### M01: Work\n- [X] M01.VAL01 (AC-01): check"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 32768 {
			t.Skip()
		}
		for _, kind := range []string{Requirements, Plan, Review} {
			raw := []byte(marker(kind) + "\n" + s)
			d := Document{source: bytes.Clone(raw)}
			d.analyze(kind, &Document{Report: markdown.Report{State: markdown.Recognized}, Criteria: []string{"AC-01"}})
			if !bytes.Equal(raw, d.source) {
				t.Fatal("inspection changed source")
			}
			for _, item := range d.Items {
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
