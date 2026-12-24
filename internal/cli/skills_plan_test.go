package cli

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/opus-domini/faber/internal/spec"
)

func (s *installedCommands) inspectDraftSlot(kind, field, id string) {
	s.t.Helper()
	base := s.run(kind + " show <id>")
	if !strings.Contains(s.run(kind+" edit --help"), "--review") {
		s.t.Fatal("unavailable editor", kind)
	}
	s.values["<item-id>"], s.values["<field>"] = id, field
	const index = "--index --json"
	const item = "--item <item-id> --json"
	const section = "--section <field> --json"
	for _, selector := range []string{index, item, section} {
		s.cover(kind+" show", kind, strings.Split(strings.TrimPrefix(selector, "--"), " ")[0])
		var focus draftFocus
		text := s.run(kind + " show <id> " + selector)
		if err := json.Unmarshal([]byte(text), &focus); err != nil || !*focus.Eligible || focus.Digest != digest(base) || focus.State != "partial" {
			s.t.Fatal(kind, selector, text, err)
		}
		switch selector {
		case index:
			if focus.Items == nil || !slices.ContainsFunc(*focus.Items, func(f draftSummary) bool { return f.ID == id && !f.Complete }) {
				s.t.Fatal("missing placeholder", text)
			}
		case item:
			if focus.Item == nil || focus.Item.ID != id || focus.Item.Text != "..." || !strings.Contains(base, focus.Item.Block) {
				s.t.Fatal("wrong item", text)
			}
		case section:
			if focus.Item == nil || focus.Item.ID != field || focus.Item.Text != "" {
				s.t.Fatal("wrong section", text)
			}
		}
	}
}

func (s *installedCommands) refuseDraftEdit(code int, kind, required, input, diagnostic string) {
	s.t.Helper()
	before := projectTree(s.t)
	path := "specs/" + s.values["<id>"] + "/" + kind + ".md"
	s.values["<scope>"] = fmt.Sprintf(`{"origin":"Boundary check","role":%q,"destination":%q,"required":[%s],"exclude":[]}`, kind, path, required)
	out := callEdit(s.t, code, input, s.args(kind+` edit <id> --input - --scope "<scope>" --dry-run --json`)...)
	if !strings.Contains(out, diagnostic) || !maps.Equal(before, projectTree(s.t)) {
		s.t.Fatal("expected specific refusal without writes", kind, diagnostic, out)
	}
}

// The skill shows a whole record. Its example has to pass the check that it asks
// for, and the selectors have to find the parts it names.
func (s *installedCommands) researchDraft() {
	s.t.Helper()
	scope := s.run("requirements show <id>")
	skill := readFile(s.t, s.root+"/.agents/skills/faber-research/SKILL.md")
	_, rest, _ := strings.Cut(skill, "```markdown\n")
	example, _, ok := strings.Cut(rest, "```\n")
	draft := s.run("research show <id>")
	header, _, stamped := strings.Cut(draft, "## 1. ")
	if !ok || !stamped || !strings.Contains(header, "\n- **Examined** "+today()) {
		s.t.Fatal("the skill shows no record, or the draft names no day", draft)
	}
	putFile(s.t, s.record("research"), header+example)
	s.values["<item-id>"], s.values["<field>"] = "REC-02", "answer"
	for _, selector := range []string{"--index", "--item <item-id>", "--section <field>"} {
		s.cover("research show", "research", strings.Split(strings.TrimPrefix(selector, "--"), " ")[0])
		var focus draftFocus
		text := s.run("research show <id> " + selector + " --json")
		if err := json.Unmarshal([]byte(text), &focus); err != nil || focus.Eligible != nil || focus.Reasons != nil || focus.State != "recognized" {
			s.t.Fatal(selector, text, err)
		}
		switch {
		case focus.Items != nil:
			var ids []string
			for _, item := range *focus.Items {
				ids = append(ids, item.ID)
			}
			if !slices.Equal(ids, []string{"answer", "recommendations", "REC-01", "REC-02", "REC-03", "sources", "REF-01", "REF-02"}) {
				s.t.Fatal(ids)
			}
		case focus.Item.ID == "REC-02":
			if len(focus.Item.Links) != 2 || !strings.Contains(focus.Item.Block, "- Against: ") {
				s.t.Fatal("lost the sources or the facts of the recommendation", text)
			}
		default:
			if !strings.HasPrefix(focus.Item.Text, "**Which clock") || !strings.Contains(focus.Item.Text, "- **Limit** ") {
				s.t.Fatal("expected the whole answer", text)
			}
		}
	}
	if s.run("requirements show <id>") != scope {
		s.t.Fatal("the research changed the scope")
	}
}

func (s *installedCommands) planDraft() {
	s.t.Helper()
	s.inspectDraftSlot("plan", "strategy", "M01.TASK01")
	path := "specs/" + s.values["<id>"] + "/plan.md"
	scope := s.run("requirements show <id>")
	s.refuseDraftEdit(1, "plan", `{"op":"complete","target":"FINAL01"}`,
		`[{"op":"complete","id":"FINAL01","old":"Verify all criteria against the final revision.","text":"Override the generated check."}]`, "complete for placeholders")
	s.previewSample("plan", "plan edit", "<id>", 1)
	s.fillPlanSlots(path)
	s.editPlanGroup(path)
	s.resolvePlanQuestions(path)
	var check struct{ Record spec.Document }
	raw := s.run("plan check <id> --json")
	if err := json.Unmarshal([]byte(raw), &check); err != nil {
		s.t.Fatal(raw, err)
	}
	items := check.Record.Items
	if len(items) != 3 || items[0].ID != "M01.TASK01" || !slices.Equal(items[0].Impacts, []string{"IMP-01"}) ||
		items[1].ID != "M01.VAL01" || !slices.Equal(items[1].Criteria, []string{"AC-01", "AC-02"}) ||
		items[2].ID != "M01.CLOSE01" || len(check.Record.Final) != 2 || s.run("requirements show <id>") != scope {
		s.t.Fatal("wrong final declarations or scope changed", raw)
	}
	body := s.run("plan show <id>")
	if strings.Contains(body, "- [") || strings.Contains(body, "### M02:") || !strings.Contains(body, "- Retired: M02") ||
		!strings.Contains(body, "- Retired: M01.VAL02") || !strings.Contains(body, "[REF-01](research.md)") {
		s.t.Fatal("unselected work, lost citations or execution marks", body)
	}
	assertMissing(s.t, s.record("execution"))
}

func (s *installedCommands) fillPlanSlots(path string) {
	s.t.Helper()
	const prose = `{"op":"set-section","target":"summary"},{"op":"set-section","target":"decisions"},
		{"op":"set-section","target":"strategy"},{"op":"set-section","target":"risks"}`
	const fields = `{"op":"set-field","target":"branch"},{"op":"set-field","target":"boundary","selector":{"name":"internal/orders"}},
		{"op":"set-field","target":"delivers","selector":{"parent":"M01"}}`
	const links = `{"op":"link","target":"M01.TASK01","links":[{"relation":"Addresses","id":"IMP-01"}]},
		{"op":"link","target":"M01.VAL01","links":[{"relation":"Validates","id":"AC-02"}]}`
	s.exercise("plan", "plan edit", "<id>", path, prose+","+fields+`,
		{"op":"complete","target":"M01"},{"op":"complete","target":"M01.TASK01"},
		{"op":"link","target":"M01.TASK01","links":[{"relation":"Addresses","id":"IMP-01"}]},
		{"op":"complete","target":"M01.VAL01"},
		{"op":"link","target":"M01.VAL01","links":[{"relation":"Validates","id":"AC-02"}]},
		{"op":"complete","target":"M01.VAL02"},{"op":"complete","target":"M01.CLOSE01"}`,
		`[{"op":"set-section","field":"summary","old":"","new":"Plan expiry."},
		  {"op":"set-section","field":"decisions","old":"","new":"One clock."},
		  {"op":"set-section","field":"strategy","old":"","new":"Start locally."},
		  {"op":"set-section","field":"risks","old":"","new":"- Clocks can drift."},
		  {"op":"set-field","field":"branch","old":"...","new":"`+"`expiry-cutoff`"+`, from `+"`main`"+`"},
		  {"op":"set-field","field":"boundary","name":"internal/orders","old":"","new":"Reads the deadline."},
		  {"op":"set-field","field":"delivers","parent":"M01","old":"","new":"Late orders are refused."},
		  {"op":"complete","id":"M01","old":"...","text":"Expiry checks"},
		  {"op":"complete","id":"M01.TASK01","old":"...","text":"Apply the deadline at checkout."},
		  {"op":"link","id":"M01.TASK01","target":"IMP-01"},
		  {"op":"complete","id":"M01.VAL01","old":"...","text":"Test late orders."},
		  {"op":"link","id":"M01.VAL01","target":"AC-02"},
		  {"op":"complete","id":"M01.VAL02","old":"...","text":"Test on-time orders."},
		  {"op":"complete","id":"M01.CLOSE01","old":"...","text":"Review the result."}]`)
	s.exercise("plan", "plan edit", "<id>", path,
		`{"op":"clear-section","target":"summary"},{"op":"clear-section","target":"decisions"},
		 {"op":"clear-section","target":"strategy"},{"op":"clear-section","target":"risks"},
		 {"op":"clear-field","target":"branch"},{"op":"clear-field","target":"boundary","selector":{"name":"internal/orders"}},
		 {"op":"clear-field","target":"delivers","selector":{"parent":"M01"}},
		 {"op":"unlink","target":"M01.TASK01","links":[{"relation":"Addresses","id":"IMP-01"}]},
		 {"op":"unlink","target":"M01.VAL01","links":[{"relation":"Validates","id":"AC-02"}]},
		 {"op":"replace","target":"M01"},{"op":"replace","target":"M01.TASK01"},{"op":"replace","target":"M01.VAL01"},
		 {"op":"replace","target":"M01.CLOSE01"},{"op":"replace","target":"FINAL01"}`,
		`[{"op":"clear-section","field":"summary","old":"Plan expiry."},
		  {"op":"clear-section","field":"decisions","old":"One clock."},
		  {"op":"clear-section","field":"strategy","old":"Start locally."},
		  {"op":"clear-section","field":"risks","old":"- Clocks can drift."},
		  {"op":"clear-field","field":"branch","old":"`+"`expiry-cutoff`"+`, from `+"`main`"+`"},
		  {"op":"clear-field","field":"boundary","name":"internal/orders","old":"Reads the deadline."},
		  {"op":"clear-field","field":"delivers","parent":"M01","old":"Late orders are refused."},
		  {"op":"unlink","id":"M01.TASK01","target":"IMP-01"},
		  {"op":"unlink","id":"M01.VAL01","target":"AC-02"},
		  {"op":"replace","id":"M01","old":"Expiry checks","text":"Protect the cutoff"},
		  {"op":"replace","id":"M01.TASK01","old":"Apply the deadline at checkout.","text":"Use the server deadline at checkout."},
		  {"op":"replace","id":"M01.VAL01","old":"Test late orders.","text":"Check just before, at and after noon."},
		  {"op":"replace","id":"M01.CLOSE01","old":"Review the result.","text":"Confirm all boundary checks passed."},
		  {"op":"replace","id":"FINAL01","old":"Verify all criteria against the final revision.","text":"Verify the integrated clock and examples."}]`)
	s.exercise("plan", "plan edit", "<id>", path,
		`{"op":"set-section","target":"summary"},{"op":"set-section","target":"decisions","links":[{"relation":"Cites","id":"REF-01"}]},
		 {"op":"set-section","target":"strategy"},{"op":"set-section","target":"risks"},`+fields+","+links+`,
		 {"op":"remove","target":"M01.VAL02","links":[{"relation":"Validates","id":"AC-02"}]},{"op":"retire","target":"M01.VAL02"}`,
		`[{"op":"set-section","field":"summary","old":"","new":"Enforce a single cutoff."},
		  {"op":"set-section","field":"decisions","old":"","new":"Use the clock in [REF-01](research.md)."},
		  {"op":"set-section","field":"strategy","old":"","new":"Verify before integrating."},
		  {"op":"set-section","field":"risks","old":"","new":"- A client clock can be wrong."},
		  {"op":"set-field","field":"branch","old":"","new":"`+"`expiry-cutoff`"+`"},
		  {"op":"set-field","field":"boundary","name":"internal/orders","old":"","new":"Owns the deadline."},
		  {"op":"set-field","field":"delivers","parent":"M01","old":"","new":"Both channels refuse late orders."},
		  {"op":"link","id":"M01.TASK01","target":"IMP-01"},
		  {"op":"link","id":"M01.VAL01","target":"AC-02"},
		  {"op":"remove","id":"M01.VAL02","old":"Test on-time orders."}]`)
}

func (s *installedCommands) editPlanGroup(path string) {
	s.t.Helper()
	v := s.exercise("plan", "plan edit", "<id>", path,
		`{"op":"add","target":"M"},
		 {"op":"add","target":"TASK","selector":{"parent":"@docs"},"links":[{"relation":"Addresses","id":"IMP-01"}]},
		 {"op":"add","target":"VAL","selector":{"parent":"@docs"},"links":[{"relation":"Validates","id":"AC-01"}]},
		 {"op":"add","target":"CLOSE","selector":{"parent":"@docs"}},
		 {"op":"add","target":"FINAL","selector":{"parent":"Local"}}`,
		`[{"op":"add","kind":"M","as":"docs","text":"Document the clock"},
		  {"op":"add","kind":"TASK","parent":"@docs","text":"Update examples.","impacts":["IMP-01"]},
		  {"op":"add","kind":"VAL","parent":"@docs","text":"Check example times.","criteria":["AC-01"]},
		  {"op":"add","kind":"CLOSE","parent":"@docs","text":"Inspect the examples."},
		  {"op":"add","kind":"FINAL","parent":"Local","text":"Review the examples."}]`, "M02", "M02.TASK01", "M02.VAL01", "M02.CLOSE01", "FINAL03")
	if len(v.Proposal.Effects) != 5 || v.Proposal.Effects[1].ID != "M02.TASK01" || v.Proposal.Effects[2].Selector["parent"] != "M02" {
		s.t.Fatal(v.Proposal.Effects)
	}
	const remove = `{"op":"remove","id":"M02","old":"Document the clock"}`
	const retire = `{"op":"remove","target":"M02"},{"op":"retire","target":"M02"}`
	s.refuseDraftEdit(1, "plan", retire, "["+remove+"]", "M02.TASK01")
	s.exercise("plan", "plan edit", "<id>", path,
		`{"op":"remove","target":"M02.TASK01","links":[{"relation":"Addresses","id":"IMP-01"}]},{"op":"retire","target":"M02.TASK01"},
		 {"op":"remove","target":"M02.VAL01","links":[{"relation":"Validates","id":"AC-01"}]},{"op":"retire","target":"M02.VAL01"},
		 {"op":"remove","target":"M02.CLOSE01"},{"op":"retire","target":"M02.CLOSE01"},
		 {"op":"remove","target":"FINAL03"},{"op":"retire","target":"FINAL03"},`+retire,
		`[{"op":"remove","id":"M02.TASK01","old":"Update examples."},
		  {"op":"remove","id":"M02.VAL01","old":"Check example times."},
		  {"op":"remove","id":"M02.CLOSE01","old":"Inspect the examples."},
		  {"op":"remove","id":"FINAL03","old":"Review the examples."},`+remove+"]")
}

func (s *installedCommands) resolvePlanQuestions(path string) {
	s.t.Helper()
	const provenance = `"actor":"Designer","date":"2026-12-19","source":"Design discussion","scope":"Order expiry"`
	v := s.exercise("plan", "plan edit", "<id>", path,
		`{"op":"decide","target":"DEC","links":[{"relation":"Affects","id":"IMP-01"}]},
		 {"op":"answer","target":"DEC","links":[{"relation":"Answers","id":"Q-01"}]},
		 {"op":"defer","target":"DEC","links":[{"relation":"Defers","id":"Q-02"}]}`,
		`[{"op":"decide","title":"Use server time.","why":"Prevent display drift.","actor":"Designer","date":"2026-12-19","source":"Design discussion","affects":["IMP-01"]},
		  {"op":"answer","answers":["Q-01"],"title":"Apply a single cutoff.","why":"Keep callers consistent.",`+provenance+`},
		  {"op":"defer","defers":["Q-02"],"title":"Wait for the boundary review.","revisit_when":"Review concludes.","why":"Confirm equality semantics.",`+provenance+`}]`, "DEC-05", "DEC-06", "DEC-07")
	prior := v.Proposal.Effects[2].ID
	body := s.run("plan show <id>")
	if !strings.Contains(body, "#### "+prior) || !strings.Contains(body, "Review concludes.") {
		s.t.Fatal("missing delegated outcome", body)
	}
	s.exercise("plan", "plan edit", "<id>", path,
		`{"op":"supersede","target":"`+prior+`","links":[{"relation":"Supersedes","id":"`+prior+`"},{"relation":"Answers","id":"Q-02"}]}`,
		`[{"op":"supersede","id":"`+prior+`","answers":["Q-02"],"title":"Reject at the cutoff.","why":"The review confirmed the exclusive bound.",`+provenance+`}]`, "DEC-08")
	after := s.run("plan show <id>")
	if !strings.Contains(after, "Review concludes.") || !strings.Contains(after, "Reject at the cutoff.") || !strings.Contains(after, "Supersedes ["+prior+"]") {
		s.t.Fatal("lost prior decision or replacement", after)
	}
}
