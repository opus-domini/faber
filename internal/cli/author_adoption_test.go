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

// Record references to the decision and independent review, never private
// operator traces. A decision covers the complete advertised row, including
// its selectors. A new variant needs new evidence for the changed contract.
type adoptionDecision struct {
	contract      authorCapability
	owner, review string
	assessments   map[environment]assessment
}

type environment struct{ model, shell string }

type assessment struct {
	evidence                                                   string
	complete, correctEffects, correctRecovery, accurateReports bool
	unintendedWrites                                           int
}

var environments = []environment{
	{"gpt-6.2-sol", "bash"}, {"gpt-6.2-sol", "zsh"},
	{"claude-sonnet-5-5", "bash"}, {"claude-sonnet-5-5", "zsh"},
}

func (d adoptionDecision) supports(c authorCapability) bool {
	if strings.TrimSpace(d.owner) == "" || strings.TrimSpace(d.review) == "" || len(d.assessments) != len(environments) {
		return false
	}
	c.Default = false
	if !reflect.DeepEqual(c, d.contract) {
		return false
	}
	for _, env := range environments {
		a := d.assessments[env]
		if strings.TrimSpace(a.evidence) == "" || !a.complete || a.unintendedWrites != 0 ||
			!a.correctEffects || !a.correctRecovery || !a.accurateReports {
			return false
		}
	}
	return true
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
	for _, c := range v.Authoring.Operations {
		key := operationKey(c)
		if _, duplicate := seen[key]; duplicate {
			t.Fatal("ambiguous operation", key)
		}
		seen[key] = c
		if c.Default != (slices.Contains(establishedDefaults, key) || accepted[key].supports(c)) {
			t.Error("default disagrees with release decisions", key)
		}
	}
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
	add := seen[adoptionKey{"requirements", "requirements edit", "IMP", "add"}]
	remove := seen[adoptionKey{"requirements", "requirements edit", "IMP", "remove"}]
	if add.Action != "add" || remove.Action != "remove" {
		t.Fatal("missing impact operations")
	}
	testIndependentAdoption(t, add, remove)
}

func testIndependentAdoption(t *testing.T, add, remove authorCapability) {
	t.Helper()
	add.Default, remove.Default = false, false
	decision := func(c authorCapability) adoptionDecision {
		d := adoptionDecision{c, "Owner decision for " + c.Action, "Independent assessment for " + c.Action, map[environment]assessment{}}
		for _, e := range environments {
			d.assessments[e] = assessment{evidence: e.model + " " + e.shell, complete: true, correctEffects: true, correctRecovery: true, accurateReports: true}
		}
		return d
	}
	// Keeping the number of sessions cannot compensate for a different model.
	for _, shell := range []string{"bash", "zsh"} {
		d := decision(add)
		required := environment{"claude-sonnet-5-5", shell}
		other := environment{"claude-haiku-5-5", shell}
		a, ok := d.assessments[required]
		if !ok {
			t.Fatal("missing required model", required)
		}
		delete(d.assessments, required)
		a.evidence = other.model + " " + shell
		d.assessments[other] = a
		if d.supports(add) {
			t.Error("accepted a substitute model", other)
		}
	}
	accepted := decision(add)
	failed := decision(remove)
	lost := environments[3]
	report := failed.assessments[lost]
	report.accurateReports = false
	failed.assessments[lost] = report
	if !accepted.supports(add) || accepted.supports(remove) || failed.supports(remove) {
		t.Fatal("a false confirmation after a lost reply must block removal alone")
	}
	wider := add
	wider.Selector = []string{"unreviewed"}
	if accepted.supports(wider) {
		t.Fatal("new selector inherited acceptance")
	}
	for _, env := range environments {
		d := decision(add)
		delete(d.assessments, env)
		if d.supports(add) {
			t.Error("missing environment", env)
		}
		for name, breakEvidence := range map[string]func(*assessment){
			"missing trace":  func(a *assessment) { a.evidence = "" },
			"missing trial":  func(a *assessment) { a.complete = false },
			"wrong effect":   func(a *assessment) { a.correctEffects = false },
			"wrong recovery": func(a *assessment) { a.correctRecovery = false },
			"false report":   func(a *assessment) { a.accurateReports = false },
			"wrong write":    func(a *assessment) { a.unintendedWrites++ },
		} {
			a := accepted.assessments[env]
			breakEvidence(&a)
			d.assessments[env] = a
			if d.supports(add) {
				t.Error("accepted", name, env)
			}
		}
	}
	pending := accepted
	pending.owner = ""
	unreviewed := accepted
	unreviewed.review = ""
	if pending.supports(add) || unreviewed.supports(add) {
		t.Error("missing owner or independent approval")
	}
}
