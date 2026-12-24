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
- **Affects** FR-01

**Impact** Diagrams move.

**Suggested** Keep dagre.
`
const answer = `
#### DEC-01

**Choose ELK**

- **Decided by** Owner
- **Date** 2026-12-15
- **Source** Planning
- **Affects** FR-01
- **Answers** [Q-01](#q-01)

The default keeps the portal aligned.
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
	p.write(spec.Requirements, base+question+delay)
	d := p.document(spec.Requirements)
	if !d.Valid() || d.Choices[0].State != "deferred" || d.Choices[0].Condition != "Testing finishes." {
		t.Fatal(d.Issues, d.Choices)
	}
	resolved := strings.NewReplacer("DEC-01", "DEC-02", "- **Answers**", "- **Supersedes** [DEC-01](#dec-01)\n- **Answers**").Replace(answer)
	p.write(spec.Requirements, base+resolved+question+delay)
	d = p.document(spec.Requirements)
	if !d.Valid() || d.Choices[1].Effective != "DEC-02" || d.Choices[1].State != "answered" || d.Choices[2].State != "superseded" || initial.State != d.State {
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
	p.approve(spec.Requirements)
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
	d := install(strings.Replace(valid, "**Answers** ", "**Answers** [Q-01](requirements.md#q-01), ", 1))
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
	history := strings.Replace(question, "**For** Owner", "**Origin** draft\n- **Outcome** unrecorded", 1)
	p.write(spec.Requirements, base+history+"\n### Notes\n\n> #### DEC-02\n\n~~~markdown\n"+answer+"\n~~~\n\n<!--\n"+answer+"\n-->\n\n- **Residual dissent** Answers Q-01\n")
	if d := p.document(spec.Requirements); !d.Valid() || len(d.Choices) != 1 || d.Choices[0].State != "historical" {
		t.Fatal(d.Issues, d.Choices)
	}
	other := strings.Replace(answer, "DEC-01", "DEC-02", 1)
	for name, body := range map[string]string{
		"shape":     strings.Replace(question, "Q-01", "Q-1", 1),
		"version":   strings.Replace(answer, "####", "###", 1),
		"missing":   answer,
		"duplicate": question + answer + answer,
		"actor":     question + strings.Replace(answer, "Owner", "Designer", 1),
		"target":    question + strings.Replace(answer, "#q-01", "#q-02", 1),
		"competing": question + answer + other,
		"history":   history + answer,
		"condition": question + strings.Replace(answer, "Answers", "Defers", 1),
		"cycle":     question + strings.Replace(answer, "- **Answers**", "- **Supersedes** [DEC-02](#dec-02)\n- **Answers**", 1) + strings.Replace(other, "- **Answers**", "- **Supersedes** [DEC-01](#dec-01)\n- **Answers**", 1),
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
	scope := p.draft(spec.Requirements) + question
	p.write(spec.Requirements, scope)
	p.draft(spec.Plan)
	frozen := p.draft(spec.Execution)
	scope = p.read(spec.Requirements)
	plan := p.read(spec.Plan)
	direct := strings.Replace(answer, "- **Answers** [Q-01](#q-01)\n", "", 1)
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
	p.record(entry("The owner answered", "observe", "The owner answered Q-01 on 2026-12-16 in the pilot review.", "M01")...)
	r := p.inspect()
	if !r.Records[spec.Execution].Valid() || spec.Summarize(r).Items.Marked != 0 || r.Records[spec.Requirements].Choices[0].State != "open" || p.read(spec.Plan) != plan || p.read(spec.Requirements) != scope {
		t.Fatal("an observation changed the agreed work")
	}
}

func TestChoiceAuthorityMetadata(t *testing.T) {
	p := newProject(t)
	base := p.draft(spec.Requirements)
	plan := p.draft(spec.Plan)
	delegation := strings.Replace(question, "**For** Owner", "**Delegated to** Plan", 1)
	delegated := strings.Replace(answer, "(#q-01)", "(requirements.md#q-01)", 1)
	const source = "[Owner approval](review.md#approval)"
	sourced := strings.Replace(answer, "- **Source** Planning", "- **Source** "+source, 1)
	for _, unknown := range []string{
		"TBD", "**N/A**", "[n/a](source.md)", "Unrecorded  ", " Unrecorded", "Unrecorded <!-- check -->", "**Unrecorded**",
		"`Unrecorded`", "[Unrecorded](review.md)", "Un<!-- hidden -->recorded", "Unrecorded\u200b", "Unrec&#111;rded",
		"Unrecorded\ufe0f", "Unrecorded\u034f", "Unrecorded\u3164", "Un[recorded](review.md)",
		"[Un](review.md)recorded", "Unrec[ord](a)[ed](b)", "P[ending](review.md)", "[Pending](a) / [Unrecorded](b)", "Unrecorded.",
	} {
		t.Run(unknown, func(t *testing.T) {
			for _, body := range []string{
				question + strings.Replace(sourced, "by** Owner", "by** "+unknown, 1),
				question + strings.Replace(sourced, source, unknown, 1),
				strings.ReplaceAll(question+answer, "Owner", unknown),
			} {
				p.write(spec.Requirements, base+body)
				if d := p.document(spec.Requirements); d.Valid() || len(d.Choices) != 0 {
					t.Fatalf("accepted ambiguous authority in %s", body)
				}
			}
			p.write(spec.Requirements, base+delegation)
			bad := strings.Replace(delegated, "Owner", unknown, 1)
			p.write(spec.Plan, strings.Replace(plan, "\n## 3.", bad+"\n## 3.", 1))
			r := p.inspect()
			req := r.Records[spec.Requirements]
			if r.Records[spec.Plan].Valid() || !req.Valid() || req.Choices[0].State != "delegated" {
				t.Fatal("ambiguous plan decision changed the delegation")
			}
		})
	}
	for _, citation := range []string{source, source + ".", source + ", [Late confirmation](execution.md#ev-001)"} {
		p.write(spec.Requirements, base+question+strings.Replace(sourced, source, citation, 1))
		if d := p.document(spec.Requirements); !d.Valid() || d.Choices[1].Fields["Source"] != citation || d.Choices[0].State != "answered" {
			t.Fatal(citation, d.Issues, d.Choices)
		}
	}
}

func TestChoiceParagraphs(t *testing.T) {
	p := newProject(t)
	base := p.draft(spec.Requirements)
	body := strings.NewReplacer("Diagrams move.", "Diagrams\nmove.", "Keep dagre.", "Keep\ndagre.", "The default keeps", "**Why** The default\nkeeps",
		"aligned.", "aligned.\n\n**Alternative** Keep\nboth.").Replace(question + answer)
	p.write(spec.Requirements, base+body)
	d := p.document(spec.Requirements)
	if !d.Valid() || d.Choices[0].Fields["Suggested"] != "Keep dagre." {
		t.Fatal(d.Issues, d.Choices)
	}
	if got := d.Choices[0].Fields["Impact"]; got != "Diagrams move." {
		t.Error(got)
	}
	for key, want := range map[string]string{"Why": "The default keeps the portal aligned.", "Alternative": "Keep both."} {
		if got := d.Choices[1].Fields[key]; got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}
}
