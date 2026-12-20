package spec_test

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/spec"
)

func TestRequirementsAmbiguousIdentity(t *testing.T) {
	p := newProject(t)
	base := p.draft(spec.Requirements) + question + answer
	for _, second := range []string{"DEC-01", "DEC-001"} {
		copy := strings.NewReplacer("DEC-01", second, "Choose ELK", "Keep dagre", "- Answers [Q-01](#q-01)\n", "").Replace(answer)
		p.write(spec.Requirements, base+copy)
		r := p.inspect()
		for _, name := range []string{"DEC-01", second} {
			f, err := r.FocusRequirements(name)
			var detail *spec.RequirementError
			if !errors.As(err, &detail) || detail.Reason != "ambiguous_passage" || f.Item != nil {
				t.Fatalf("returned a decision for ambiguous %q: %+v %v", name, f.Item, err)
			}
		}
		if f, err := r.FocusRequirements("FR-01"); err != nil || f.Item == nil || f.Eligible {
			t.Fatal("unrelated declaration must remain readable without allowing changes", err)
		}
	}
}

func TestRequirementsEligibility(t *testing.T) {
	p := newProject(t)
	base := p.draft(spec.Requirements)
	read := func(id string) spec.RequirementsFocus {
		t.Helper()
		f, err := p.inspect().FocusRequirements(id)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	p.draft(spec.Research)
	if f := read(""); !f.Eligible {
		t.Fatal(f)
	}
	for _, kind := range []string{spec.Plan, spec.Review, spec.Execution} {
		p.write(kind, "")
		if f := read(""); f.Eligible || len(f.Reasons) == 0 {
			t.Fatal(f)
		}
		if err := p.root.Remove(p.path(kind)); err != nil {
			t.Fatal(err)
		}
	}
	for _, bad := range []string{strings.Replace(base, "PENDING", "Approved", 1), strings.Replace(base, "> Decision: PENDING", "", 1), strings.Replace(base, "## 2.", "## 1.", 1), strings.Replace(base, "standard", "other", 1), strings.Split(base, "## 4.")[0]} {
		p.write(spec.Requirements, bad)
		if f := read(""); f.Eligible {
			t.Fatal(bad)
		}
	}
	for _, line := range []string{">Decision: Approved", " > Decision : Approved", "> decision: Approved", "Decision: Approved"} {
		p.write(spec.Requirements, strings.Replace(base, "> Decision: PENDING", "> Decision: PENDING\n"+line, 1))
		if read("").Eligible {
			t.Fatalf("accepted an ambiguous decision in the opening quotation: %q", line)
		}
	}
	p.write(spec.Requirements, base+"\n> Decision: Approved in another example.\n")
	if !read("").Eligible {
		t.Fatal("a later quotation cannot decide the scope")
	}
	p.write(spec.Requirements, strings.Replace(base, "FR-01: Confirm timeouts", "FR-01: ...", 1)+question+answer+amendment)
	f := read("FR-01")
	if !f.Eligible || f.Item.Complete || f.Item.Line == 0 || strings.Join(f.Item.ProtectedBy, ",") != "DEC-01" || len(f.Item.Incoming) != 3 {
		t.Fatal(f, f.Item)
	}
	if a := read("AC-01").Item; strings.Join(a.ProtectedBy, ",") != "AMD-01" {
		t.Fatal(a)
	}
	if d := p.document(spec.Requirements); d.Choices != nil || d.Scope != nil {
		t.Fatal(d)
	}
	p.write(spec.Requirements, base+question)
	if a := read("FR-01").Item; strings.Join(a.ProtectedBy, ",") != "Q-01" {
		t.Fatal(a)
	}
	p.write(spec.Requirements, strings.Replace(base, "v6", "v5", 1))
	if _, err := p.inspect().FocusRequirements(""); err == nil {
		t.Fatal("accepted unknown format")
	}
	if err := p.root.Remove(p.path(spec.Requirements)); err != nil {
		t.Fatal(err)
	}
	if err := p.root.Symlink("research.md", p.path(spec.Requirements)); err != nil {
		t.Fatal(err)
	}
	if _, err := spec.Resolve(p.root, id, ""); err == nil {
		t.Fatal("accepted symlink")
	}
	if err := p.root.Remove(p.path(spec.Requirements)); err != nil {
		t.Fatal(err)
	}
	p.write(spec.Requirements, base)
	if err := p.root.Mkdir("specs/2026-01/06-"+slug, os.ModePerm); err != nil {
		t.Fatal(err)
	}
	if err := p.root.WriteFile("specs/2026-01/06-"+slug+"/requirements.md", []byte(base), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := spec.Resolve(p.root, slug, ""); err == nil {
		t.Fatal("accepted ambiguous slug")
	}
}
