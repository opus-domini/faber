package cli

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// Defaults ship with the CLI. Keep the release gate in the contract tests:
// a project, a local trial or a model response cannot enable a default.
type adoptionKey struct {
	role, command, subject, action string
}

func operationKey(c authorCapability) adoptionKey {
	return adoptionKey{c.Role, c.Command, c.Subject, c.Action}
}

// These verbs already belonged to the installed workflow before guarded edits.
var establishedDefaults = []adoptionKey{
	{"requirements", "spec new", "spec", "new"},
	{"requirements", "requirements new", "requirements", "new"},
	{"research", "research new", "research", "new"},
	{"plan", "plan new", "plan", "new"},
	{"execution", "execution new", "execution", "new"},
	{"execution", "execution record", "item", "done"},
	{"execution", "execution record", "item", "reopen"},
	{"execution", "execution record", "group", "observe"},
	{"execution", "execution record", "EV", "correct"},
	{"review", "review new", "EVAL", "new"},
	{"review", "review reassess", "EVAL", "reassess"},
	{"review", "review index", "EVAL", "index"},
	{"docs", "adr new", "adr", "create"},
	{"preview", "preview check", "mockup", "check"},
}

// This is the minimum evidence for an operation. Evaluate a workflow at
// its highest impact, including links or other effects added by the request.
// Only the release test uses these groups. They grant no write authority.
type adoptionRisk int

const (
	readOnly adoptionRisk = iota
	draftChange
	protectedChange
)

func operationRisk(c authorCapability) adoptionRisk {
	switch c.Command {
	case "requirements show", "research show", "plan show", "review show", "adr show", "challenge handoff":
		return readOnly
	case "preview prepare":
		return draftChange
	case "requirements edit":
		switch c.Action {
		case "add":
			if c.Subject != "AC" {
				return draftChange
			}
		case "replace-text":
			// FR and NFR replacements also participate in approved amendments.
			if c.Subject != "FR" && c.Subject != "NFR" {
				return draftChange
			}
		case "set-section", "complete", "move", "set-area", "add-response", "replace-response",
			"replace-step", "replace-cell", "replace-example", "replace-scenario":
			return draftChange
		}
	case "research edit":
		if c.Action == "set-section" || c.Action == "add" || c.Action == "complete" {
			return draftChange
		}
	case "plan edit":
		if c.Action == "set-section" || c.Action == "complete" || c.Action == "replace" || (c.Action == "add" && c.Subject != "VAL") {
			return draftChange
		}
	case "review edit":
		if c.Action == "set-field" && slices.Contains([]string{"summary", "verification", "findings", "next"}, c.Subject) {
			return draftChange
		}
	case "adr edit":
		if c.Action == "set-field" && slices.Contains([]string{"context", "decision", "alternatives", "consequences"}, c.Subject) {
			return draftChange
		}
	}
	return protectedChange
}

// A shared workflow may support several decisions. Each decision still
// covers one exact advertised contract, including all its selectors.
type adoptionDecision struct {
	contract                                         authorCapability
	owner, review                                    string
	local, workflow, recovery                        string
	correctEffects, accurateReports, correctRecovery bool
	unintendedWrites                                 int
}

func (d adoptionDecision) supports(c authorCapability) bool {
	c.Default = false
	if !reflect.DeepEqual(c, d.contract) || !d.correctEffects || !d.accurateReports || d.unintendedWrites != 0 {
		return false
	}
	if strings.TrimSpace(d.owner) == "" || strings.TrimSpace(d.review) == "" || strings.TrimSpace(d.local) == "" {
		return false
	}
	risk := operationRisk(c)
	if risk == readOnly {
		return true
	}
	return d.correctRecovery && strings.TrimSpace(d.workflow) != "" && (risk == draftChange || strings.TrimSpace(d.recovery) != "")
}

func TestOperationAdoption(t *testing.T) {
	t.Chdir(t.TempDir())
	var v versionOutput
	if err := json.Unmarshal([]byte(cliResult(t, 0, "version", "--json")), &v); err != nil {
		t.Fatal(err)
	}
	// Add a decision only with the separately approved release change.
	accepted := map[adoptionKey]adoptionDecision{}
	seen := map[adoptionKey]authorCapability{}
	counts := map[adoptionRisk]int{}
	for _, c := range v.Authoring.Operations {
		key := operationKey(c)
		if _, duplicate := seen[key]; duplicate {
			t.Fatal("ambiguous operation", key)
		}
		seen[key] = c
		if !c.Default {
			counts[operationRisk(c)]++
		}
		if c.Default != (slices.Contains(establishedDefaults, key) || accepted[key].supports(c)) {
			t.Error("default disagrees with release decisions", key)
		}
	}
	t.Logf("Optional operations by risk: %d reads, %d draft changes, %d protected changes", counts[readOnly], counts[draftChange], counts[protectedChange])
	for _, key := range establishedDefaults {
		if !seen[key].Default {
			t.Error("missing established operation", key)
		}
	}
	for key, d := range accepted {
		if !seen[key].Default || !d.supports(seen[key]) {
			t.Error("stale or unsupported decision", key)
		}
	}
	show := seen[adoptionKey{"requirements", "requirements show", "requirements", "item"}]
	add := seen[adoptionKey{"requirements", "requirements edit", "IMP", "add"}]
	remove := seen[adoptionKey{"requirements", "requirements edit", "IMP", "remove"}]
	if show.Action != "item" || add.Action != "add" || remove.Action != "remove" {
		t.Fatal("missing adoption examples")
	}
	testIndependentAdoption(t, show, add, remove)
}

func testIndependentAdoption(t *testing.T, show, add, remove authorCapability) {
	t.Helper()
	show.Default, add.Default, remove.Default = false, false, false
	d := adoptionDecision{
		contract: show, owner: "Owner decision", review: "Independent review",
		local: "Exact selection and refusal without writes", correctEffects: true, accurateReports: true,
	}
	if !d.supports(show) || d.supports(add) {
		t.Fatal("a local read decision must cover only the reviewed read")
	}
	d.contract = add
	d.correctRecovery = true
	if d.supports(add) {
		t.Fatal("a draft change needs a representative workflow")
	}
	d.workflow = "Requirements from initial draft to verified publication"
	if !d.supports(add) || d.supports(remove) {
		t.Fatal("a workflow cannot confer acceptance on a different operation")
	}
	wider := add
	wider.Selector = []string{"unreviewed"}
	if d.supports(wider) {
		t.Fatal("new selector inherited acceptance")
	}
	d.contract = remove
	if d.supports(remove) {
		t.Fatal("removal needs evidence of a relevant failure and recovery")
	}
	d.recovery = "Conflict before retirement and inspection of surviving links"
	if !d.supports(remove) {
		t.Fatal("missing support for a fully reviewed removal")
	}
	for name, change := range map[string]func(*adoptionDecision){
		"missing owner":      func(d *adoptionDecision) { d.owner = "" },
		"missing review":     func(d *adoptionDecision) { d.review = " " },
		"missing local test": func(d *adoptionDecision) { d.local = "" },
		"missing workflow":   func(d *adoptionDecision) { d.workflow = "" },
		"wrong effect":       func(d *adoptionDecision) { d.correctEffects = false },
		"wrong recovery":     func(d *adoptionDecision) { d.correctRecovery = false },
		"false report":       func(d *adoptionDecision) { d.accurateReports = false },
		"unintended write":   func(d *adoptionDecision) { d.unintendedWrites++ },
	} {
		bad := d
		change(&bad)
		if bad.supports(remove) {
			t.Error("accepted", name)
		}
	}
}
