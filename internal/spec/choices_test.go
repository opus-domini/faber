package spec_test

import (
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/spec"
)

const question = `
#### Q-01

**Which engine?**

- **For** Owner
- Affects FR-01

**Impact** Diagrams move.

**Suggested** Keep dagre.
`
const answer = `
#### DEC-01

**Choose ELK**

- **Decided by** Owner
- **Date** 2026-12-15
- Affects FR-01
- Answers [Q-01](#q-01)

The default keeps the portal aligned.
`
const amendment = `
#### AMD-01

**Use fill for the test**

- Changes AC-01
- **Changed** 2026-12-14
- **Confirmation** Pending

**Before** Border.

**After** Fill.

**Why** The old check passed even without conversion.

**Impact** Repeat the check and review.
`

func TestChoiceHistory(t *testing.T) {
	p := newProject(t)
	base := p.draft(spec.Requirements)
	p.write(spec.Requirements, base+question)
	initial := p.document(spec.Requirements)
	if !initial.Valid() || initial.Choices[0].State != "open" {
		t.Fatal(initial.Issues, initial.Choices)
	}
	delay := strings.Replace(answer, "Answers", "Defers", 1) + "\n**Revisit when** Testing finishes.\n\nTesting finished.\n"
	p.write(spec.Requirements, base+question+delay+amendment)
	d := p.document(spec.Requirements)
	if !d.Valid() || d.Choices[0].State != "deferred" || d.Choices[0].Condition != "Testing finishes." || d.Choices[2].State != "pending" {
		t.Fatal(d.Issues, d.Choices)
	}
	resolved := strings.NewReplacer("DEC-01", "DEC-02", "- Answers", "- Supersedes [DEC-01](#dec-01)\n- Answers").Replace(answer)
	confirmed := strings.Replace(amendment, "**Confirmation** Pending", "**Confirmed by** Owner\n- **Confirmed** 2026-12-15\n- **Source** Owner response", 1)
	p.write(spec.Requirements, base+resolved+question+delay+confirmed)
	d = p.document(spec.Requirements)
	if !d.Valid() || d.Choices[1].Effective != "DEC-02" || d.Choices[1].State != "answered" || d.Choices[2].State != "superseded" || d.Choices[3].State != "confirmed" || d.Choices[3].Fields["Changed"] == d.Choices[3].Fields["Confirmed"] || initial.Decision != d.Decision {
		t.Fatal(d.Issues, d.Choices)
	}
	third := strings.NewReplacer("DEC-02", "DEC-03", "DEC-01", "DEC-02", "dec-01", "dec-02").Replace(resolved)
	for _, order := range []string{question + delay + resolved + third, question + resolved + delay + third} {
		p.write(spec.Requirements, base+order)
		d = p.document(spec.Requirements)
		if !d.Valid() || len(d.Choices) != 4 || d.Choices[3].State == "superseded" {
			t.Fatal(d.Issues, d.Choices)
		}
		for _, c := range d.Choices[:3] {
			if c.Effective != "DEC-03" {
				t.Fatal(c.ID, c.Effective)
			}
		}
	}
}

func TestChoiceAuthority(t *testing.T) {
	p := newProject(t)
	delegated := strings.NewReplacer("Q-01", "Q-02", "**For** Owner", "**Delegated to** Plan").Replace(question)
	scope := p.draft(spec.Requirements) + question + delegated
	p.write(spec.Requirements, scope)
	before := p.document(spec.Requirements)
	plan := p.draft(spec.Plan)
	install := func(decision string) *spec.Document {
		p.write(spec.Plan, strings.Replace(plan, "\n## 3.", decision+"\n## 3.", 1))
		return p.document(spec.Plan)
	}
	valid := strings.Replace(answer, "[Q-01](#q-01)", "[Q-02](requirements.md#q-02)", 1)
	if d := install(valid); !d.Valid() {
		t.Fatal(d.Issues)
	}
	now := p.document(spec.Requirements)
	if now.Digest != before.Digest || before.Choices[1].State != "delegated" || now.Choices[1].Effective != "DEC-01" {
		t.Fatal(now.Choices)
	}
	d := install(strings.Replace(valid, "Answers ", "Answers [Q-01](requirements.md#q-01), ", 1))
	now = p.document(spec.Requirements)
	if d.Valid() || !now.Valid() || now.Choices[1].State != "delegated" || now.Choices[0].State != "open" || !strings.Contains(d.Issues[0].Message, "Q-01") {
		t.Fatal(d.Issues, now.Choices)
	}
	p.write(spec.Requirements, scope+answer)
	if d := install(valid); d.Valid() || !strings.Contains(d.Issues[0].Message, "Duplicate ID") {
		t.Fatal(d.Issues)
	}
}

func TestChoiceBoundaries(t *testing.T) {
	p := newProject(t)
	base := p.draft(spec.Requirements)
	history := strings.Replace(question, "**For** Owner", "**Origin** Draft\n- **Outcome** Unrecorded", 1)
	p.write(spec.Requirements, base+history+"\n### Notes\n\n> #### DEC-02\n\n~~~markdown\n"+answer+"\n~~~\n\n<!--\n"+answer+"\n-->\n\n- **Residual dissent** Answers Q-01\n")
	if d := p.document(spec.Requirements); !d.Valid() || len(d.Choices) != 1 || d.Choices[0].State != "historical" {
		t.Fatal(d.Issues, d.Choices)
	}
	other := strings.Replace(answer, "DEC-01", "DEC-02", 1)
	for name, body := range map[string]string{
		"shape":        strings.Replace(question, "Q-01", "Q-1", 1),
		"version":      strings.Replace(answer, "####", "###", 1),
		"missing":      answer,
		"duplicate":    question + answer + answer,
		"actor":        question + strings.Replace(answer, "Owner", "Designer", 1),
		"target":       question + strings.Replace(answer, "#q-01", "#q-02", 1),
		"competing":    question + answer + other,
		"history":      history + answer,
		"condition":    question + strings.Replace(answer, "Answers", "Defers", 1),
		"cycle":        question + strings.Replace(answer, "- Answers", "- Supersedes [DEC-02](#dec-02)\n- Answers", 1) + strings.Replace(other, "- Answers", "- Supersedes [DEC-01](#dec-01)\n- Answers", 1),
		"rule":         strings.Replace(amendment, "AC-01", "AC-90", 1),
		"missing rule": strings.Replace(amendment, "- Changes AC-01\n", "", 1),
		"consent":      strings.Replace(amendment, "Pending", "Unrecorded", 1),
		"unconfirmed":  strings.Replace(amendment, "**Confirmation** Pending", "Authorized by [DEC-01](#dec-01)", 1),
		"date":         strings.Replace(amendment, "12-14", "02-30", 1),
		"placeholder":  strings.Replace(amendment, "Border.", "...", 1),
	} {
		t.Run(name, func(t *testing.T) {
			p.write(spec.Requirements, base+body)
			d := p.document(spec.Requirements)
			if d.Valid() || len(d.Choices) > 0 || len(d.Issues) == 0 || d.Issues[0].Line < 2 {
				t.Fatal(d.Issues, d.Choices)
			}
		})
	}
}

func TestChoicesFreezeWithExecution(t *testing.T) {
	p := newProject(t)
	scope := p.draft(spec.Requirements) + question + amendment
	p.write(spec.Requirements, scope)
	plan := p.draft(spec.Plan)
	frozen := p.draft(spec.Execution)
	direct := strings.Replace(answer, "- Answers [Q-01](#q-01)\n", "", 1)
	for kind, body := range map[string]string{
		spec.Requirements: scope + answer,
		spec.Plan:         strings.Replace(plan, "\n## 3.", direct+"\n## 3.", 1),
	} {
		p.write(kind, body)
		r := p.inspect()
		d := r.Records[spec.Execution]
		if !r.Records[kind].Valid() || d.Valid() || len(d.Issues) == 0 || d.Issues[0].Code != "stale" || len(r.Records[spec.Plan].Items) > 0 || p.read(spec.Execution) != frozen {
			t.Fatal(kind, d.Issues, r.Records[kind].Issues)
		}
		p.write(spec.Requirements, scope)
		p.write(spec.Plan, plan)
	}
	p.record(spec.Batch{Observe: "M01", Evidence: "The owner confirmed AMD-01 on 2026-12-16 in the pilot review."})
	r := p.inspect()
	if !r.Records[spec.Execution].Valid() || spec.Summarize(r).Items.Marked != 0 || r.Records[spec.Requirements].Choices[1].State != "pending" || p.read(spec.Plan) != plan || p.read(spec.Requirements) != scope {
		t.Fatal("an observation changed the agreed work")
	}
}

func TestChoiceAuthorization(t *testing.T) {
	p := newProject(t)
	base := p.draft(spec.Requirements)
	direct := strings.Replace(answer, "- Answers [Q-01](#q-01)\n", "", 1)
	authorized := strings.Replace(amendment, "**Confirmation** Pending", "Authorized by [DEC-01](#dec-01)", 1)
	p.write(spec.Requirements, base+authorized+direct)
	if d := p.document(spec.Requirements); !d.Valid() || d.Choices[0].State != "confirmed" || d.Choices[0].Links[1].ID != "DEC-01" {
		t.Fatal(d.Issues, d.Choices)
	}
	historical := strings.Replace(amendment, "- **Changed** 2026-12-14\n- **Confirmation** Pending", "- **Origin** Historical\n- **Changed** Before release\n- **Confirmed by** Owner\n- **Confirmed** Before release\n- **Source** Owner reply", 1)
	p.write(spec.Requirements, base+historical)
	if d := p.document(spec.Requirements); !d.Valid() || d.Choices[0].Fields["Confirmed"] != "Before release" {
		t.Fatal(d.Issues)
	}
}
