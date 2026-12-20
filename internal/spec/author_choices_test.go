package spec_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/markdown"
	"github.com/opus-domini/faber/internal/spec"
)

func askOwner() spec.ChoiceEdit {
	return spec.ChoiceEdit{Op: "ask", Title: "What deadline should we keep?", Actor: "Designer", Date: "2026-12-18", Source: "Planning session",
		For: "Owner", Impact: "The checkout contract can change.", Suggested: "Keep noon.", Affects: []string{"FR-01", "IMP-01"}}
}

func ownerDecision() spec.ChoiceEdit {
	return spec.ChoiceEdit{Op: "decide", Title: "Use noon", Actor: "Owner", Date: "2026-12-19", Source: "Owner's reply",
		Affects: []string{"FR-01", "IMP-01"}, Why: "Both clients agree at noon."}
}

func proposeAmendment() spec.ChoiceEdit {
	return spec.ChoiceEdit{Op: "amend", Title: "Make the comparison inclusive", Actor: "Author", Date: "2026-12-19",
		Source: "Workshop minutes", Changes: []string{"AC-01", "IMP-01"}, Before: "After noon.", After: "At noon or later.",
		Why: "A strict inequality misses the boundary.", Impact: "Repeat the review at noon."}
}

func tryChoice(p project, kind string, op spec.ChoiceEdit) (spec.ChoiceChange, error) {
	p.t.Helper()
	r := p.inspect()
	before, err := json.Marshal(r)
	if err != nil {
		p.t.Fatal(err)
	}
	input := p.read(kind)
	change, err := r.PrepareChoice(kind, op)
	after, marshalErr := json.Marshal(r)
	if marshalErr != nil || !bytes.Equal(before, after) || p.read(kind) != input {
		p.t.Fatal("proposal mutated the inspected report or its source")
	}
	return change, err
}

func rejectChoice(p project, kind string, op spec.ChoiceEdit) {
	p.t.Helper()
	got, err := tryChoice(p, kind, op)
	if err == nil || got.Source != "" || got.ID != "" || len(got.Links) != 0 {
		p.t.Fatalf("unexpected proposal for %+v: %v %s", op, err, got.Source)
	}
}

func addChoice(p project, kind string, op spec.ChoiceEdit, expect, target string, links ...string) string {
	p.t.Helper()
	got, err := tryChoice(p, kind, op)
	if err != nil {
		p.t.Fatalf("%s: %v", op.Op, err)
	}
	if got.ID != expect || got.Target != target || got.Selector != nil || len(got.Links) != len(links) {
		p.t.Fatalf("unexpected effects for %s: %+v", op.Op, got)
	}
	lines := strings.Split(got.Source, "\n")
	for i, l := range got.Links {
		if l.Relation+" "+l.ID != links[i] || l.Line < 1 || l.Line > len(lines) || !strings.Contains(lines[l.Line-1], l.ID) {
			p.t.Fatalf("misdirected %s edge %v (expected %s)", op.Op, l, links[i])
		}
	}
	p.write(kind, got.Source)
	return got.Source
}

func TestAuthorChoices(t *testing.T) {
	t.Run("defer and supersede", choiceSupersession)
	t.Run("delegation and shared namespace", choiceDelegation)
	t.Run("independent amendment confirmation", choiceConfirmation)
	t.Run("partial and compact records", choiceDrafts)
	t.Run("protected histories and dependencies", choiceBoundaries)
	t.Run("invalid requests", choiceRequests)
}

func choiceSupersession(t *testing.T) {
	p := newProject(t)
	p.draft(spec.Requirements)
	q := askOwner()
	addChoice(p, spec.Requirements, q, "Q-01", "Q", "Affects FR-01", "Affects IMP-01")
	q.Title = "Should both clients agree?"
	addChoice(p, spec.Requirements, q, "Q-02", "Q", "Affects FR-01", "Affects IMP-01")
	d := ownerDecision()
	d.Op, d.Defers, d.RevisitWhen = "defer", []string{"Q-01", "Q-02"}, "The pilot finishes."
	first := addChoice(p, spec.Requirements, d, "DEC-01", "DEC", "Defers Q-01", "Defers Q-02", "Affects FR-01", "Affects IMP-01")
	req := p.document(spec.Requirements)
	if !req.Valid() || len(req.Choices) != 3 || req.Decision != "PENDING" {
		t.Fatal(req.Issues, req.Choices)
	}
	for _, c := range req.Choices[:2] {
		if c.State != "deferred" || c.Effective != "DEC-01" || c.Condition != d.RevisitWhen || c.Fields["Asked by"] != q.Actor ||
			c.Fields["Source"] != q.Source || c.Fields["Date"] != q.Date || c.Fields["For"] != q.For || c.Fields["Suggested"] != q.Suggested {
			t.Fatal(c)
		}
	}
	ans := ownerDecision()
	ans.Op, ans.ID, ans.Answers = "supersede", "DEC-01", []string{"Q-01"}
	rejectChoice(p, spec.Requirements, ans)
	ans.Answers = append(ans.Answers, "Q-02")
	ans.Actor = "Observer"
	rejectChoice(p, spec.Requirements, ans)
	ans.Actor = "Owner"
	next := addChoice(p, spec.Requirements, ans, "DEC-02", "DEC-01", "Supersedes DEC-01", "Answers Q-01", "Answers Q-02", "Affects FR-01", "Affects IMP-01")
	older, tail, _ := strings.Cut(first, "### Amendments")
	if !strings.HasPrefix(next, older) || !strings.HasSuffix(next, "### Amendments"+tail) {
		t.Fatal("previous decisions or neighboring group changed")
	}
	req = p.document(spec.Requirements)
	if len(req.Choices) != 4 || req.Choices[2].State != "superseded" || req.Choices[3].Fields["Source"] != ans.Source || req.Choices[3].Fields["Why"] != ans.Why {
		t.Fatal(req.Issues, req.Choices)
	}
	for _, c := range req.Choices[:3] {
		if c.Effective != "DEC-02" || c.Condition != "" {
			t.Fatal(c)
		}
	}
	rejectChoice(p, spec.Requirements, ans)
	stale := proposeAmendment()
	stale.Changes = []string{"DEC-01"}
	rejectChoice(p, spec.Requirements, stale)
}

func choiceDelegation(t *testing.T) {
	p := newProject(t)
	p.write(spec.Requirements, reserveIn(p.draft(spec.Requirements), "DEC-009"))
	q := askOwner()
	q.For, q.DelegatedTo = "", "Plan"
	addChoice(p, spec.Requirements, q, "Q-01", "Q", "Affects FR-01", "Affects IMP-01")
	addChoice(p, spec.Requirements, ownerDecision(), "DEC-10", "DEC", "Affects FR-01", "Affects IMP-01")
	plan := reserveIn(p.draft(spec.Plan), "DEC-030")
	p.write(spec.Plan, plan)
	req := p.read(spec.Requirements)
	ans := ownerDecision()
	ans.Op, ans.Answers, ans.Actor = "answer", []string{"Q-01"}, "Designer"
	rejectChoice(p, spec.Requirements, ans)
	added := addChoice(p, spec.Plan, ans, "DEC-31", "DEC", "Answers Q-01", "Affects FR-01", "Affects IMP-01")
	if !strings.Contains(added, "- Answers [Q-01](requirements.md#q-01)") || p.read(spec.Requirements) != req ||
		p.document(spec.Requirements).Choices[0].Effective != "DEC-31" {
		t.Fatal("wrong delegation", added)
	}
	ans.Op, ans.ID = "supersede", "DEC-10"
	rejectChoice(p, spec.Plan, ans)
	ans.ID = "DEC-31"
	rejectChoice(p, spec.Requirements, ans)
	addChoice(p, spec.Plan, ans, "DEC-32", "DEC-31", "Supersedes DEC-31", "Answers Q-01", "Affects FR-01", "Affects IMP-01")
	rejectChoice(p, spec.Requirements, ownerDecision())
	addChoice(p, spec.Plan, ownerDecision(), "DEC-33", "DEC", "Affects FR-01", "Affects IMP-01")
	if p.document(spec.Requirements).Choices[0].Effective != "DEC-32" {
		t.Fatal("adding an unrelated decision changed the outcome")
	}
	p.write(spec.Plan, strings.Replace(reserveIn(plan, "DEC-033"), "M01.CLOSE01: Confirm timeouts", "M01.CLOSE01: ...", 1))
	ans.Op, ans.ID = "answer", ""
	addChoice(p, spec.Plan, ans, "DEC-34", "DEC", "Answers Q-01", "Affects FR-01", "Affects IMP-01")
	if p.document(spec.Plan).State != markdown.Partial || p.document(spec.Requirements).Choices[0].State != "delegated" {
		t.Fatal("a partial plan published an outcome")
	}
	rejectChoice(p, spec.Plan, ans)
}

func choiceConfirmation(t *testing.T) {
	p := newProject(t)
	p.draft(spec.Research)
	p.draft(spec.Requirements)
	addChoice(p, spec.Requirements, ownerDecision(), "DEC-01", "DEC", "Affects FR-01", "Affects IMP-01")
	proposal := proposeAmendment()
	proposal.Changes = append(proposal.Changes, "DEC-01")
	proposal.Source = "[REF-01](research.md)"
	addChoice(p, spec.Requirements, proposal, "AMD-01", "AMD", "Changes AC-01", "Changes IMP-01", "Changes DEC-01", "Cites REF-01")
	pending := addChoice(p, spec.Requirements, proposeAmendment(), "AMD-02", "AMD", "Changes AC-01", "Changes IMP-01")
	send := spec.ChoiceEdit{Op: "confirm", ID: "AMD-01", Actor: "Owner", Date: "2026-12-18", Source: "Owner comment"}
	rejectChoice(p, spec.Requirements, send)
	send.Date = "2026-12-20"
	confirmed := addChoice(p, spec.Requirements, send, "AMD-01", "AMD-01")
	want := strings.Replace(pending, "- **Confirmation** Pending", "- **Confirmed by** Owner\n- **Confirmed** 2026-12-20\n- **Source** Owner comment", 1)
	req := p.document(spec.Requirements)
	if confirmed != want || len(req.Choices) != 3 || req.Choices[1].State != "confirmed" || req.Choices[2].State != "pending" || req.Decision != "PENDING" {
		t.Fatal(req.Issues, req.Choices, confirmed)
	}
	fields := req.Choices[1].Fields
	if fields["Changed"] != proposal.Date || fields["Proposed by"] != proposal.Actor || fields["Proposal source"] != proposal.Source ||
		fields["Confirmed"] != send.Date || fields["Source"] != send.Source || fields["Before"] != proposal.Before || fields["After"] != proposal.After {
		t.Fatal(fields)
	}
	rejectChoice(p, spec.Requirements, send)
	send.ID, send.Source = "AMD-02", "[REF-01](research.md)"
	addChoice(p, spec.Requirements, send, "AMD-02", "AMD-02", "Cites REF-01")
}

func choiceDrafts(t *testing.T) {
	p := newProject(t)
	if err := (spec.Record{ID: id, Kind: spec.Requirements}).Create(p.root, spec.Options{Language: "pt-BR", Track: "standard"}, false); err != nil {
		t.Fatal(err)
	}
	raw := reserveIn(p.read(spec.Requirements), "Q-003")
	raw = strings.Replace(raw, "## 6.", "- FR-01: ...\n\n## 6.", 1)
	raw = strings.Replace(raw, "### Questões", "~~~\n#### Q-55\n~~~\n\n### Questões", 1)
	raw = strings.ReplaceAll(raw, "\n", "\r\n")
	p.write(spec.Requirements, raw)
	q := askOwner()
	q.Affects = []string{"FR-01"}
	rejectChoice(p, spec.Requirements, q)
	q.Affects = nil
	q.Title = "Qual é o prazo?"
	got := addChoice(p, spec.Requirements, q, "Q-04", "Q")
	prefix, suffix, found := strings.Cut(raw, "### Decisões")
	if !found || !strings.HasPrefix(got, prefix+"#### Q-04\r\n\r\n**Qual é o prazo?**") || !strings.HasSuffix(got, "### Decisões"+suffix) ||
		strings.Contains(strings.ReplaceAll(got, "\r\n", ""), "\n") || p.document(spec.Requirements).State != markdown.Partial {
		t.Fatal(got)
	}
	ans := ownerDecision()
	ans.Affects, ans.Scope, ans.Op, ans.Answers = nil, "Checkout", "answer", []string{"Q-04"}
	addChoice(p, spec.Requirements, ans, "DEC-01", "DEC", "Answers Q-04")
	p = newProject(t)
	compact, _, _ := strings.Cut(p.draft(spec.Requirements), "\n### Questions")
	compact = strings.TrimRight(compact, "\n")
	p.write(spec.Requirements, compact)
	got = addChoice(p, spec.Requirements, q, "Q-01", "Q")
	if !strings.HasPrefix(got, compact+"\n\n#### Q-01") || strings.HasSuffix(got, "\n") || !p.document(spec.Requirements).Valid() {
		t.Fatal(got)
	}
}

func choiceBoundaries(t *testing.T) {
	p := newProject(t)
	original := p.draft(spec.Requirements)
	q := askOwner()
	for _, bad := range []string{
		original + "\n### Questions\n",
		original + "\n#### DEC-01\n\n**Incomplete**\n",
		original + "\n#### AMD-01\n\n**Incomplete**\n\n- Changes FR-01\n",
		strings.Replace(original, "### Decisions", "~~~\n### Decisions", 1),
		reserveIn(original, "Q-18446744073709551615"),
		strings.Replace(original, "v6 -->", "v5 -->", 1),
	} {
		p.write(spec.Requirements, bad)
		rejectChoice(p, spec.Requirements, q)
	}
	p.write(spec.Requirements, original+"\n~~~\n")
	if candidate, err := tryChoice(p, spec.Requirements, q); err != nil || !strings.HasSuffix(candidate.Source, "\n~~~\n") {
		t.Fatal("lost an unrelated code sample", err)
	}
	p.write(spec.Requirements, original)
	plan := p.draft(spec.Plan)
	p.write(spec.Plan, strings.Replace(plan, "v6 -->", "v5 -->", 1))
	rejectChoice(p, spec.Requirements, ownerDecision())
	p.write(spec.Plan, plan)
	for _, change := range []func(spec.Report){
		func(r spec.Report) { r.Records[spec.Plan].State = spec.Unreadable },
		func(r spec.Report) { delete(r.Records, spec.Execution) },
		func(r spec.Report) { r.Records[spec.Requirements].Digest = "stale" },
		func(r spec.Report) { r.Records[spec.Review].State = markdown.Partial },
		func(r spec.Report) { r.Records[spec.Research].State = markdown.Invalid },
	} {
		r := p.inspect()
		change(r)
		if got, err := r.PrepareChoice(spec.Requirements, q); err == nil || got.Source != "" {
			t.Fatal("malformed dependency permitted an edit")
		}
	}
	frozen := p.draft(spec.Execution)
	for _, kind := range []string{spec.Requirements, spec.Plan} {
		rejectChoice(p, kind, ownerDecision())
		rejectChoice(p, kind, proposeAmendment())
	}
	if p.read(spec.Execution) != frozen {
		t.Fatal("execution prefix changed")
	}
}

func choiceRequests(t *testing.T) {
	p := newProject(t)
	p.draft(spec.Requirements)
	for _, change := range []func(*spec.ChoiceEdit){
		func(op *spec.ChoiceEdit) { op.Actor = "Pending" },
		func(op *spec.ChoiceEdit) { op.Actor = "Unrecorded" },
		func(op *spec.ChoiceEdit) { op.Actor = "Owner\n- **Date** 2026-12-01" },
		func(op *spec.ChoiceEdit) { op.Source = "U<!--hidden-->nrecorded" },
		func(op *spec.ChoiceEdit) { op.Source = "[Unrecorded](notes.md)" },
		func(op *spec.ChoiceEdit) { op.Source = "[REF-01](research.md)" },
		func(op *spec.ChoiceEdit) { op.Source = "" },
		func(op *spec.ChoiceEdit) { op.Date = "2026-02-29" },
		func(op *spec.ChoiceEdit) { op.Op = "revise" },
		func(op *spec.ChoiceEdit) { op.ID = "Q-01" },
		func(op *spec.ChoiceEdit) { op.Title = "..." },
		func(op *spec.ChoiceEdit) { op.Impact = "" },
		func(op *spec.ChoiceEdit) { op.For = "" },
		func(op *spec.ChoiceEdit) { op.For = "Pending" },
		func(op *spec.ChoiceEdit) { op.DelegatedTo = "Plan" },
		func(op *spec.ChoiceEdit) { op.Affects = []string{"FR-01, IMP-01"} },
		func(op *spec.ChoiceEdit) { op.Affects = []string{"FR-01", "FR-01"} },
		func(op *spec.ChoiceEdit) { op.Affects = []string{"IMP-001"} },
		func(op *spec.ChoiceEdit) { op.Answers = []string{"Q-01"} },
		func(op *spec.ChoiceEdit) { op.RevisitWhen = "Before launch." },
		func(op *spec.ChoiceEdit) { op.Before = "Noon." },
		func(op *spec.ChoiceEdit) { op.Why = "Noon." },
	} {
		q := askOwner()
		change(&q)
		rejectChoice(p, spec.Requirements, q)
	}
	addChoice(p, spec.Requirements, askOwner(), "Q-01", "Q", "Affects FR-01", "Affects IMP-01")
	for _, change := range []func(*spec.ChoiceEdit){
		func(op *spec.ChoiceEdit) { op.Op = "answer" },
		func(op *spec.ChoiceEdit) { op.Answers = []string{"Q-01"} },
		func(op *spec.ChoiceEdit) { op.Op = "answer"; op.Answers = []string{"Q-01"}; op.Date = "2026-12-17" },
		func(op *spec.ChoiceEdit) { op.Op = "defer"; op.Defers = []string{"Q-01"} },
		func(op *spec.ChoiceEdit) { op.Op = "supersede"; op.ID = "DEC-09" },
		func(op *spec.ChoiceEdit) { op.Op = "supersede"; op.ID = "Q-01" },
		func(op *spec.ChoiceEdit) { op.Affects = nil },
		func(op *spec.ChoiceEdit) { op.Affects = []string{"Q-01"} },
		func(op *spec.ChoiceEdit) { op.Why = "" },
		func(op *spec.ChoiceEdit) { op.For = "Owner" },
	} {
		d := ownerDecision()
		change(&d)
		rejectChoice(p, spec.Requirements, d)
	}
	amd := proposeAmendment()
	amd.After = amd.Before
	rejectChoice(p, spec.Requirements, amd)
	amd = proposeAmendment()
	amd.Changes = []string{"Q-01"}
	rejectChoice(p, spec.Requirements, amd)
}

// A successful insertion must produce exactly the visible values that
// were requested. A refused proposal must leave no usable partial result.
func FuzzChoiceProposal(f *testing.F) {
	f.Add("Owner", "Meeting notes", "Use noon", "One clock is enough.")
	f.Add("Autora", "[Ata](notes.md)", "Ao meio-dia", "O prazo é inclusivo.")
	f.Add("Pending", "Owner", "No", "...")
	f.Add("Owner", "Meeting\n- Answers Q-01", "**cutoff**", "<!--hidden-->")
	f.Fuzz(func(t *testing.T, actor, source, title, why string) {
		if len(actor)+len(source)+len(title)+len(why) > 4096 {
			t.Skip()
		}
		p := newProject(t)
		raw := p.draft(spec.Requirements)
		op := ownerDecision()
		op.Actor, op.Source, op.Title, op.Why = actor, source, title, why
		got, err := tryChoice(p, spec.Requirements, op)
		if err != nil {
			if got.Source != "" || got.ID != "" || len(got.Links) != 0 {
				t.Fatal("partial result after refusal")
			}
			return
		}
		prefix, tail, _ := strings.Cut(raw, "### Amendments")
		if !strings.HasPrefix(got.Source, prefix) || !strings.HasSuffix(got.Source, "### Amendments"+tail) {
			t.Fatal("unrequested neighboring changes")
		}
		p.write(spec.Requirements, got.Source)
		d := p.document(spec.Requirements)
		if !d.Valid() || len(d.Choices) != 1 || d.Decision != "PENDING" {
			t.Fatal(d.Issues, d.Choices)
		}
		c := d.Choices[0]
		if c.ID != "DEC-01" || c.Title != title || c.Fields["Decided by"] != actor || c.Fields["Source"] != source ||
			c.Fields["Date"] != op.Date || c.Fields["Why"] != why || len(c.Links) != 2 {
			t.Fatal("unexpected outcome", c)
		}
	})
}
