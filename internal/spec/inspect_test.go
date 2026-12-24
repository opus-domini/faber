package spec

import (
	"bytes"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/markdown"
)

func FuzzRecordInspection(f *testing.F) {
	r := Report{ID: "2026-01/05-compare-expiry-clocks", Records: map[string]*Document{
		Research:     {Report: markdown.Report{State: markdown.Absent}},
		Execution:    {Report: markdown.Report{State: markdown.Absent}},
		Requirements: {Report: markdown.Report{State: markdown.Recognized, Digest: "requirements"}, Criteria: []string{"AC-01"}},
		Plan:         {Report: markdown.Report{State: markdown.Recognized, Digest: "plan"}, Final: []Item{{ID: "FINAL01", Phase: "Local", Text: "Check both clocks."}}},
	}}
	initial := r.renderExecution("en")
	f.Add(string(bytes.TrimPrefix(initial, []byte(marker(Execution, "en")+"\n"))) + "\n### EV-001\n\n**Both clocks agree**\n\n- **Recorded** 2026-12-15 on abc1234\n- **Observed** FINAL: Example\n")

	f.Add(`- **Track** standard (compact)
- **Status** pending

## 1. Scope

A deadline.

- G-01: Free up seats.

## 2. Rules

- FR-01 (G-01): Reject an expired row.
- NFR-01: Read the clock once.

## 3. Criteria

- AC-01 (FR-01, NFR-01): Check the deadline
  - Constraint: Read the clock once.

  #### Scenario Outline: Inspect a row

  - When the time is <time>
  - Then the decision is <result>
  - But the deadline stays fixed

  ##### Examples:

  | time | result |
  | ---- | ------ |
  | noon | expire |

## 4. Risks

Clock drift.

- IMP-02 (FR-01, NFR-01): **CLI** — Keep the
  same message.

- RISK-01: Late checkout.
  - Mitigation (FR-01): Check the clock.
  - Check (AC-01): Include the boundary.

#### Q-01

**Which clock?**

- **For** Owner

**Impact** Callers need one deadline.

#### DEC-01

**Wait for the pilot**

- **Defers** [Q-01](#q-01)
- **Affects** FR-01, IMP-02
- **Decided by** Owner
- **Date** 2026-12-18
- **Source** Planning

Measure drift in the pilot.

**Revisit when** Both clocks
have been measured.`)

	for _, s := range []string{"", "### M01: step\r\n- [ ] M01.TASK01: read\r\n", "- [ ] broken", "~~~\n- [x] M01.TASK01: skip", "# Review\n\n## 1. Verdict\n\nNo evaluation yet.\n\n## 2. Evaluations\n\n### EVAL-001\n\n**One timer wins**\n\n- **Verdict** blocked\n- **Reviewed** 2026-12-12 on abc1234\n- **Limit** One client.\n\n<!-- faber:reviewed after EV-001 -->\n\n#### Findings\n\n##### REV-001\n\n**Two win**\n\n- **Severity** blocker\n- **Where** `a.go:1`\n\nBoth won.\n\n- **Fix** Lock.\n\n#### Criteria\n\n- **Failed** AC-01 ([REV-001](#rev-001)): both won.\n\n#### Checks\n\nTwo clients.", "<div>\n- [ ] item\n</div>", "- [ ] item\n===\n", "## 5. Milestones\n\n### M01: Work\n- [X] M01.VAL01 (AC-01): check", "* 0\n~~~", "## 1. Verdict\n## 2. Evaluations\n### EVAL-000\n[EV-0]()0"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 32768 {
			t.Skip()
		}
		for _, kind := range []string{Research, Requirements, Plan, Execution, Review} {
			raw := []byte(marker(kind, "en") + "\n" + s)
			d := Document{source: bytes.Clone(raw)}
			d.Path = kind + ".md"
			r.analyze(kind, &d)
			if !bytes.Equal(raw, d.source) {
				t.Fatal("inspection changed source")
			}
			for _, f := range d.header().fields {
				if !bytes.HasPrefix(raw[f.from:], []byte("- **"+f.label+"**")) || strings.TrimSpace(string(raw[f.start:f.end])) != f.value {
					t.Fatalf("invalid header field: %+v", f)
				}
			}
			if d.Valid() && kind == Execution {
				lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
				for id, line := range d.past.lines {
					if box := map[bool]string{true: "- [x] ", false: "- [ ] "}[d.past.marks[id].checked]; !strings.HasPrefix(lines[line-1], box+id) {
						t.Fatalf("%s is not on line %d", id, line)
					}
				}
			}
			if d.Valid() && kind == Requirements {
				if (d.NoImpacts != nil) == (len(d.Impacts) != 0) {
					t.Fatalf("expected either impact declarations or an explicit reason: %v %v", d.NoImpacts, d.Impacts)
				}
				for _, impact := range d.Impacts {
					if impact.Line < 1 || impact.EndLine < impact.Line || markdown.Empty(impact.Text) {
						t.Fatalf("invalid impact passage: %+v", impact)
					}
					for _, source := range impact.Sources {
						if d.Rules[source].Line == 0 {
							t.Fatalf("invalid impact source: %+v", impact)
						}
					}
				}
				for _, c := range d.Declarations {
					if len(c.Scenarios)+len(c.Constraints) == 0 || len(c.Requirements) == 0 {
						t.Fatalf("criterion without a contract: %+v", c)
					}
					for _, scenario := range c.Scenarios {
						if len(scenario.Steps) == 0 || scenario.Steps[len(scenario.Steps)-1].Phase != "Then" {
							t.Fatalf("scenario without an outcome: %+v", scenario)
						}
					}
				}
			}
			if d.Valid() && len(d.Issues) != 0 {
				t.Fatal("recognized with issues")
			}
		}
	})
}
