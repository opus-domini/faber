package spec_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/spec"
)

// Each step says what the spec waits for, and never which command to run.
func TestStands(t *testing.T) {
	p := newProject(t)
	says := func(want string) {
		t.Helper()
		if got := p.inspect().Stands(); got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	}
	scope := p.draft(spec.Requirements)
	says("Waits for the owner to approve the requirements")
	p.write(spec.Requirements, strings.Replace(scope, "Confirm timeouts", "...", 1))
	says("requirements.md is not complete yet")
	p.write(spec.Requirements, strings.Replace(scope, "AC-01 (FR-01", "AC-01 (FR-07", 1))
	says("requirements.md does not pass its check")
	p.write(spec.Requirements, scope)
	p.approve(spec.Requirements)
	says("The requirements are approved. No plan yet")
	p.write(spec.Requirements, p.read(spec.Requirements)+"\nOne more line.\n")
	says("Waits for the owner to approve the requirements again")
	p.approve(spec.Requirements)
	plan := p.draft(spec.Plan)
	says("Waits for the owner to approve the plan")
	p.write(spec.Plan, strings.Replace(plan, "**Status** pending", "**Status** approved", 1))
	says("plan.md does not pass its check")
	p.write(spec.Plan, plan)
	p.approve(spec.Plan)
	says("The plan is approved. No execution yet")
	p.draft(spec.Execution)
	says("Open: M01.TASK01 and 4 more")
	p.record(finish("The clock is read once", "Both clocks agree.")...)
	p.record(entry("It holds", "pass", "Both clocks agree.", "FINAL01")...)
	says("Open: FINAL02")
	p.record(entry("It still holds", "pass", "Both clocks agree.", "FINAL02")...)
	says("Every item is done. Ready for an independent review")
	p.draft(spec.Review)
	says("Every item is done. Ready for an independent review")
	p.evaluate("blocked", raise("REV-001", "blocker", "Race"), broken("fail", "REV-001", "AC-01"))
	says("Open findings: REV-001")
	p.record(entry("One timer is left", "observe", "The second timer is gone.", "M01.TASK01")...)
	says("Every item is done. Ready for another evaluation after EVAL-001")
	p.evaluate("approved", judge("resolve", "REV-001"), judge("pass", "AC-01"))
	says("Approved in EVAL-002")
}

// After an approval, the check names every item that is not what the owner read,
// with the items that rest on it.
func TestSinceApproval(t *testing.T) {
	p := newProject(t)
	scope := strings.Replace(p.draft(spec.Requirements), compactImpact, compactImpact+"\n- IMP-02: Update the guide.", 1)
	p.write(spec.Requirements, scope)
	versions := []string{}
	find := func(path string, match func([]byte) bool) ([]byte, error) {
		for _, text := range slices.Backward(versions) {
			if match([]byte(text)) {
				return []byte(text), nil
			}
		}
		return nil, nil
	}
	since := func() []spec.Comparison { return p.inspect().SinceApproval(spec.Requirements, find) }
	if got := since(); len(got) != 0 {
		t.Fatal("compared a text that nobody approved", got)
	}
	p.approve(spec.Requirements)
	approved := p.read(spec.Requirements)
	versions = append(versions, approved)
	if got := since(); got != nil {
		t.Fatal("compared a text that is still approved", got)
	}
	p.draft(spec.Plan)
	edited := strings.NewReplacer(
		"- FR-01: Confirm timeouts", "- FR-01: Confirm timeouts twice\n- FR-02: Confirm the clock",
		"- IMP-02: Update the guide.\n", "",
		"AC-01 (FR-01, NFR-01)", "AC-01 (FR-01, FR-02, NFR-01)").Replace(approved)
	p.write(spec.Requirements, edited)
	got := since()
	if len(got) != 1 || got[0].Result != spec.ComparedChanged || got[0].Actor != "Owner" || got[0].Date != "2026-12-19" {
		t.Fatalf("%+v", got)
	}
	var said []string
	for _, item := range got[0].Items {
		said = append(said, item.ID+" "+item.Change+" "+strings.Join(item.CitedBy, ","))
	}
	if want := []string{"FR-01 changed AC-01", "FR-02 new AC-01", "AC-01 changed M01.VAL01", "IMP-02 gone "}; !slices.Equal(said, want) {
		t.Fatalf("got %q, want %q", said, want)
	}
	// The plan that cites what is gone fails its check, and still says so.
	p.write(spec.Requirements, strings.ReplaceAll(approved, "AC-01 (", "AC-05 ("))
	if gone := since()[0].Items; !slices.ContainsFunc(gone, func(i spec.Drift) bool {
		return i.ID == "AC-01" && i.Change == "gone" && slices.Equal(i.CitedBy, []string{"M01.VAL01"})
	}) {
		t.Fatalf("%+v", gone)
	}
	p.write(spec.Requirements, edited)
	versions = nil
	if got := since(); len(got) != 1 || got[0].Result != spec.ComparedMissing || got[0].Items != nil {
		t.Fatalf("%+v", got)
	}
}

// An approval that a person or an agent wrote by hand names nobody who decided.
func TestApprovalWrittenByHand(t *testing.T) {
	p := newProject(t)
	scope := p.draft(spec.Requirements)
	for _, by := range []string{"- **Status** approved", "- **Status** approved\n- **Decided by** Ana\n- **Date** 2026-12-19\n- **Source** PR 12"} {
		p.write(spec.Requirements, strings.Replace(scope, "- **Status** pending", by, 1))
		d := p.document(spec.Requirements)
		if d.Valid() || !strings.Contains(strings.Join(issues(d), "\n"), "Nobody approved this text with Faber") || d.Issues[0].Line != 6 {
			t.Fatal(d.Issues)
		}
	}
}
