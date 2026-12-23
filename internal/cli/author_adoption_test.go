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

// These verbs predate the edit protocol. Their original scope includes the
// required inputs and guards, not just the names of the commands.
func establishedDefaults() map[adoptionKey]authorCapability {
	const create = "Requires explicit creation authority, an existing dated spec and an absent record."
	accepted := map[adoptionKey]authorCapability{}
	accept := func(c authorCapability) {
		c.Default = true
		accepted[operationKey(c)] = c
	}
	accept(authorCapability{Role: "requirements", Command: "spec new", Subject: "spec", Action: "new", Phase: "absent",
		Fields: []string{"slug", "date?", "compact?", "track?"}, Refusal: "Requires a new topic, explicit creation authority and one template shape."})
	accept(authorCapability{Role: "requirements", Command: "requirements new", Subject: "requirements", Action: "new", Phase: "absent",
		Fields: []string{"compact?", "track?"}, Refusal: create + " Restore the original if a plan, execution or review exists."})
	accept(authorCapability{Role: "research", Command: "research new", Subject: "research", Action: "new", Phase: "absent", Refusal: create + " Create only before review."})
	accept(authorCapability{Role: "plan", Command: "plan new", Subject: "plan", Action: "new", Phase: "absent",
		Refusal: create + " Requires exact scope approval, known research dependencies and no execution or review."})
	accept(authorCapability{Role: "execution", Command: "execution new", Subject: "execution", Action: "new", Phase: "absent",
		Refusal: create + " Requires approval of both exact baselines."})
	for _, event := range []struct{ subject, action, rule string }{
		{"item", "done", "Select open items within one group."},
		{"item", "reopen", "Select completed items within one group."},
		{"group", "observe", "Select existing milestones or FINAL."},
		{"EV", "correct", "Cite one existing event and preserve its evidence."},
	} {
		accept(authorCapability{Role: "execution", Command: "execution record", Subject: event.subject, Action: event.action, Phase: "execution",
			Fields: []string{event.action, "expect", "phase", "revision", "evidence", "finding?"}, Selector: []string{event.action},
			Refusal: "Requires an unchanged execution digest, pinned inputs and valid history. " + event.rule})
	}
	accept(authorCapability{Role: "review", Command: "review new", Subject: "EVAL", Action: "new", Phase: "absent",
		Refusal: "Requires checked requirements and no existing review."})
	accept(authorCapability{Role: "review", Command: "review reassess", Subject: "EVAL", Action: "reassess", Phase: "complete",
		Fields: []string{"expect", "phase", "revision"}, Refusal: "Requires an unchanged complete review and a distinct phase and revision pair."})
	accept(authorCapability{Role: "review", Command: "review index", Subject: "EVAL", Action: "index", Phase: "existing",
		Fields: []string{"expect"}, Refusal: "Requires an unchanged digest and a structurally readable review."})
	accept(authorCapability{Role: "docs", Command: "adr new", Subject: "adr", Action: "create", Phase: "absent",
		Fields: []string{"slug", "title?"}, Refusal: "Refuse duplicate slugs and unlisted decisions. Recover a pending catalog entry first."})
	accept(authorCapability{Role: "preview", Command: "preview check", Subject: "mockup", Action: "check", Phase: "existing mockup",
		Fields: []string{"path"}, Refusal: "Require an offline mockup with a visible notice and an existing record."})
	return accepted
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
		if c.Action == "set-section" || c.Action == "set-field" || c.Action == "complete" || c.Action == "replace" || (c.Action == "add" && c.Subject != "VAL") {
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

// Pin the approved contracts independently of the CLI builders. A new field,
// selector or effect must not inherit the decision for a narrower operation.
func acceptedReadDefaults() map[adoptionKey]adoptionDecision {
	accepted := map[adoptionKey]adoptionDecision{}
	accept := func(c authorCapability) {
		accepted[operationKey(c)] = adoptionDecision{
			contract:       c,
			owner:          "Project owner, 2026-12-20, these 14 reads subject to independent review",
			review:         "Three independent reviewers rechecked selection, refusals and skill guidance after fixes",
			local:          "TestInstalledSkillCommands on fresh and upgraded projects and read-only checks against the project records",
			correctEffects: true, accurateReports: true,
		}
	}
	const draft = "Require one recognized or partial record and an unambiguous selector."
	const diagnostic = "Require readable requirements and an unambiguous selection. Invalid records allow diagnosis only. Missing links and sections are unknown."
	for record, rules := range map[string]map[string]string{
		"requirements": {"index": diagnostic, "item": diagnostic, "section": draft},
		"research":     {"index": draft, "item": draft, "section": draft},
		"plan":         {"index": draft, "item": draft, "section": draft},
	} {
		for action, rule := range rules {
			accept(authorCapability{
				Role: record, Command: record + " show", Subject: record, Action: action,
				Phase: "inspection", Selector: []string{action}, Refusal: rule,
			})
		}
	}
	for action, selector := range map[string][]string{
		"index": {"index"}, "round": {"round"}, "item": {"round", "item"},
	} {
		accept(authorCapability{
			Role: "review", Command: "review show", Subject: "EVAL", Action: action,
			Phase: "inspection", Selector: selector,
			Refusal: "Require a recognized or partial review. Choose the index or an existing evaluation with at most one unambiguous field.",
		})
	}
	accept(authorCapability{
		Role: "docs", Command: "adr show", Subject: "adr", Action: "index",
		Phase: "inspection", Selector: []string{"index"},
		Refusal: "Require one existing decision and a readable catalog.",
	})
	accept(authorCapability{
		Role: "challenge", Command: "challenge handoff", Subject: "narrative", Action: "handoff",
		Phase: "existing record", Fields: []string{"path", "field", "summary"},
		Refusal: "Require an existing narrative field or alternatives or consequences of a matching listed Proposed ADR. No write or permission.",
	})
	return accepted
}

func TestOperationAdoption(t *testing.T) {
	t.Chdir(t.TempDir())
	var v versionOutput
	if err := json.Unmarshal([]byte(cliResult(t, 0, "version", "--json")), &v); err != nil {
		t.Fatal(err)
	}
	established := establishedDefaults()
	accepted := acceptedReadDefaults()
	acceptDraftDefaults(t, accepted)
	acceptProtectedDefaults(t, accepted, v.Authoring.Operations)
	acceptPlanDesignDefaults(t, accepted)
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
		if c.Default != (established[key].Default || accepted[key].supports(c)) {
			t.Error("default disagrees with release decisions", key)
		}
	}
	t.Logf("Optional operations by risk: %d reads, %d draft changes, %d protected changes", counts[readOnly], counts[draftChange], counts[protectedChange])
	for key, want := range established {
		if _, overlap := accepted[key]; overlap || !reflect.DeepEqual(seen[key], want) {
			t.Error("missing, changed or overlapping established contract", key, seen[key], want)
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
	for _, mutate := range []func(*authorCapability){
		func(c *authorCapability) { c.Selector = []string{"item", "round"} },
		func(c *authorCapability) { c.Fields = []string{"summary"} },
		func(c *authorCapability) { c.Exact = "new" },
		func(c *authorCapability) { c.Generated = []string{"index"} },
		func(c *authorCapability) { c.Phase = "any" },
		func(c *authorCapability) { c.Refusal = "" },
	} {
		changed := show
		mutate(&changed)
		if d.supports(changed) {
			t.Fatal("changed read inherited acceptance", changed)
		}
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
