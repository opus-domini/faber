package cli

import (
	"encoding/json"
	"fmt"
	"maps"
	"strings"

	"github.com/opus-domini/faber/internal/spec"
)

const partialID = "2026-03/01-select-early-shipments"
const partialPlanID = "2026-03/02-verify-expiry-cutoffs"

// Two earlier, incomplete drafts coexist with the new work. Generated
// requirements start empty and generated final checks already have text.
const pendingItems = `<!-- faber:requirements v7 en -->
# Requirements — early shipments

- **Track** standard (compact)
- **Status** pending

## 1. Scope

- G-01: ...
- NG-01: ...

## 2. Rules

- FR-01: ...
- NFR-01: ...

## 3. Criteria

## 4. Impacts and Risks

- IMP-01: ...
- RISK-01: ...

### Adversarial Consensus Summary
`
const partialChecks = `<!-- faber:plan v7 en -->
# Implementation plan — verify expiry cutoffs

- **Requirements** [requirements.md](requirements.md)
- **Status** pending

## 1. Summary

Exercise the deadline.

## 2. Design

Keep one clock.

## 3. Documentation

Explain expiration.

## 4. Strategy

Test before rollout.

## 5. Milestones

### M01: Test the deadline

#### M01 Tasks

- M01.TASK01: Implement expiry.

#### M01 Validations

- M01.VAL01 (AC-10): Verify the example.

#### M01 Closure criteria

- M01.CLOSE01: Check the deadline.

## 6. Final checks

### Local

- FINAL01: ...
`

func (s *installedCommands) incompleteRecords() {
	s.values["<id>"] = partialID
	s.request(`{"op":"complete","target":"G-01"},{"op":"complete","target":"NG-01"},
  {"op":"complete","target":"FR-01"},{"op":"complete","target":"NFR-01"},
  {"op":"complete","target":"IMP-01"},{"op":"complete","target":"RISK-01"}`,
		`[{"op":"complete","id":"G-01","old":"...","new":"Ship a day earlier."},
 {"op":"complete","id":"NG-01","old":"...","new":"Exclude express delivery."},
 {"op":"complete","id":"FR-01","old":"...","new":"Display early shipments."},
 {"op":"complete","id":"NFR-01","old":"...","new":"Keep one regional clock."},
 {"op":"complete","id":"IMP-01","old":"...","new":"Update the dispatch view."},
 {"op":"complete","id":"RISK-01","old":"...","new":"Rush orders may expire."}]`)
	if strings.Contains(s.run("requirements show <id>"), "...") {
		s.t.Fatal("placeholder left in draft")
	}
	s.narrative([]string{"challenge"})
	s.values["<id>"] = partialPlanID
	s.approve("requirements")
	s.exercise("plan", "plan edit", "<id>", "specs/"+partialPlanID+"/plan.md", `{"op":"complete","target":"FINAL01"}`,
		`[{"op":"complete","id":"FINAL01","old":"...","text":"Verify the final integrated record."}]`)
	if !strings.Contains(s.run("plan show <id>"), "- FINAL01: Verify the final integrated record.") {
		s.t.Fatal("final check was not completed")
	}
}

func (s *installedCommands) request(grant, input string, addedIDs ...string) {
	s.t.Helper()
	s.exercise("requirements", "requirements edit", "<id>", "specs/"+s.values["<id>"]+"/requirements.md", grant, input, addedIDs...)
}

func (s *installedCommands) narrative(fields []string) {
	s.t.Helper()
	before := s.run("requirements show <id>")
	var put, clear, grants, removal []string
	for _, field := range fields {
		text := "Compare clocks for " + field + "."
		put = append(put, fmt.Sprintf(`{"op":"set-section","field":%q,"old":"","new":%q}`, field, text))
		clear = append(clear, fmt.Sprintf(`{"op":"clear-section","field":%q,"old":%q}`, field, text))
		grants = append(grants, fmt.Sprintf(`{"op":"set-section","target":%q}`, field))
		removal = append(removal, fmt.Sprintf(`{"op":"clear-section","target":%q}`, field))
	}
	s.request(strings.Join(grants, ","), "["+strings.Join(put, ",")+"]")
	s.request(strings.Join(removal, ","), "["+strings.Join(clear, ",")+"]")
	if before != s.run("requirements show <id>") {
		s.t.Fatal("clearing new prose must restore the original separators", fields)
	}
}

func (s *installedCommands) requirementsDraft() {
	s.t.Helper()
	s.narrative([]string{"problem", "context", "goals", "non-goals", "functional", "non-functional", "criteria", "impact-context", "risks", "choices"})
	s.request(`{"op":"set-track","target":"track"},{"op":"set-section","target":"problem"},
 {"op":"set-section","target":"context","links":[{"relation":"Cites","id":"REF-01"}]},{"op":"set-no-impacts","target":"no-impacts"}`,
		`[{"op":"set-track","old":"standard","new":"architectural"},
 {"op":"set-section","field":"problem","old":"","new":"Orders currently survive the cutoff."},
 {"op":"set-section","field":"context","old":"","new":"The server clock controls [REF-01](research.md)."},
 {"op":"set-no-impacts","old":"","new":"No display changes yet."}]`)
	s.request(`{"op":"clear-no-impacts","target":"no-impacts"}`, `[{"op":"clear-no-impacts","old":"No display changes yet."}]`)
	s.request(goalGrant+`,{"op":"add","target":"NG"},{"op":"add","target":"FR"},
 {"op":"add","target":"NFR"},{"op":"add","target":"IMP","links":[{"relation":"Sourced from","id":"@cutoff"}]},{"op":"add","target":"RISK"}`,
		`[{"op":"add","kind":"G","text":"Protect orders."},
 {"op":"add","kind":"NG","text":"Exclude returns."},
 {"op":"add","kind":"FR","as":"cutoff","text":"Reject late payments."},
 {"op":"add","kind":"NFR","text":"Keep one clock."},
 {"op":"add","kind":"IMP","text":"Explain the time limit.","sources":["@cutoff"]},
 {"op":"add","kind":"RISK","text":"The clock may drift."}]`, "G-01", "NG-01", "FR-01", "NFR-01", "IMP-01", "RISK-01")
	// Exercise the actual grant shown to the agent on each installation.
	skill := readFile(s.t, s.root+"/.agents/skills/faber-requirements/SKILL.md")
	_, rest, found := strings.Cut(skill, "`{\"op\":\"replace-text\"")
	tail, _, ended := strings.Cut(rest, "`")
	if !found || !ended {
		s.t.Fatal("missing replace-text grant in the installed skill")
	}
	s.request(`{"op":"replace-text"`+tail, `[{"op":"replace-text","id":"IMP-01","old":"Explain the time limit.","new":"Print the room name."}]`)
	s.criteria()
	s.relationships()
	s.responses()
	s.retireSubjects()
	s.citedImpact()
	s.choices()
	body := s.run("requirements show <id>")
	for _, want := range []string{"- **Track** architectural", "- FR-01: Reject late payments.", "- IMP-01 (FR-01):", "- AC-01 (FR-01, NFR-01):", "- AC-02 (FR-01):", "Defers [Q-04]", "[REF-01](research.md)"} {
		if !strings.Contains(body, want) {
			s.t.Fatal("missing", want, body)
		}
	}
	s.run("requirements check <id>")
}

func (s *installedCommands) criteria() {
	example := s.previewSample("requirements", "requirements edit", "<id>", 3)
	if !strings.Contains(example.Proposal.Files[0].After, "\n  - When a payment arrives after the deadline\n  - Then the service rejects it") {
		s.t.Fatal("AC steps did not receive exactly one indent")
	}
	s.request(`{"op":"add","target":"AC","links":[{"relation":"Covers","id":"FR-01"},{"relation":"Covers","id":"NFR-01"}]},
 {"op":"add","target":"AC","links":[{"relation":"Covers","id":"FR-01"}]}`,
		`[{"op":"add","kind":"AC","title":"Check the time","covers":["FR-01","NFR-01"],"body":"#### Scenario Outline: Inspect order\n\n- Given a new order\n- When the clock shows <time>\n- Then return <outcome>\n\n##### Examples:\n\n| time | outcome |\n| --- | --- |\n| 11 | allow |\n| 13 | refuse |"},
 {"op":"add","kind":"AC","title":"Protect the limit","covers":["FR-01"],"body":"- Constraint: Expired orders cannot be paid."}]`, "AC-01", "AC-02")
	s.request(`{"op":"replace-scenario","target":"AC-01","selector":{"scenario":"Inspect order"}}`,
		`[{"op":"replace-scenario","id":"AC-01","old":"Inspect order","new":"Check expiry"}]`)
	s.request(`{"op":"replace-step","target":"AC-01","selector":{"scenario":"Check expiry","keyword":"Given","text":"a new order"}}`,
		`[{"op":"replace-step","id":"AC-01","scenario":"Check expiry","keyword":"Given","old":"a new order","new":"an unpaid order"}]`)
	s.request(`{"op":"replace-cell","target":"AC-01","selector":{"outline":"Check expiry","column":"outcome","key":"time","value":"13"}}`,
		`[{"op":"replace-cell","id":"AC-01","outline":"Check expiry","column":"outcome","where":{"time":"13"},"old":"refuse","new":"reject"}]`)
	s.request(`{"op":"replace-cell","target":"AC-01","selector":{"outline":"Check expiry","column":"outcome"}}`,
		`[{"op":"replace-cell","id":"AC-01","outline":"Check expiry","column":"outcome","old":"allow","new":"accept"}]`)
	s.request(`{"op":"replace-example","target":"AC-01","selector":{"outline":"Check expiry","key":"time","value":"11"}}`,
		`[{"op":"replace-example","id":"AC-01","outline":"Check expiry","where":{"time":"11"},"old":{"time":"11","outcome":"accept"},"new":{"time":"11","outcome":"proceed"}}]`)
	const outline = `- AC-01 (FR-01, NFR-01): Check the time

  #### Scenario Outline: Check expiry

  - Given an unpaid order
  - When the clock shows <time>
  - Then return <outcome>

  ##### Examples:

  | time | outcome |
  | --- | --- |
  | 11 | proceed |
  | 13 | reject |`
	s.values["<item-id>"] = "AC-01"
	var f spec.RequirementsFocus
	raw := s.run("requirements show <id> --item <item-id> --json")
	if err := json.Unmarshal([]byte(raw), &f); err != nil || f.Item == nil || f.Item.Block != outline {
		s.t.Fatal("wrong scenario, step or example", err, raw)
	}
}

func (s *installedCommands) relationships() {
	for _, op := range []string{"link", "unlink"} {
		grants, input := []string{}, []string{}
		for _, edge := range [][3]string{{"FR-01", "Supports", "G-01"}, {"NFR-01", "Supports", "G-01"}, {"AC-02", "Covers", "NFR-01"}, {"IMP-01", "Sourced from", "NFR-01"}} {
			grants = append(grants, fmt.Sprintf(`{"op":%q,"target":%q,"links":[{"relation":%q,"id":%q}]}`, op, edge[0], edge[1], edge[2]))
			input = append(input, fmt.Sprintf(`{"op":%q,"id":%q,"target":%q}`, op, edge[0], edge[2]))
		}
		s.request(strings.Join(grants, ","), "["+strings.Join(input, ",")+"]")
	}
}

func (s *installedCommands) responses() {
	s.request(`{"op":"add-response","target":"RISK-01","selector":{"kind":"Mitigation"}},
 {"op":"add-response","target":"RISK-01","selector":{"kind":"Check"},"links":[{"relation":"Check","id":"AC-02"}]}`,
		`[{"op":"add-response","id":"RISK-01","kind":"Mitigation","text":"Use a server clock."},
 {"op":"add-response","id":"RISK-01","kind":"Check","text":"Test drift.","targets":["AC-02"]}]`)
	s.request(`{"op":"replace-response","target":"RISK-01","selector":{"kind":"Mitigation","text":"Use a server clock."}},
 {"op":"replace-response","target":"RISK-01","selector":{"kind":"Check","text":"Test drift."}}`,
		`[{"op":"replace-response","id":"RISK-01","kind":"Mitigation","old":"Use a server clock.","new":"Use UTC."},
 {"op":"replace-response","id":"RISK-01","kind":"Check","old":"Test drift.","new":"Check both clocks."}]`)
	for _, op := range []string{"link-response", "unlink-response"} {
		s.request(fmt.Sprintf(`{"op":%q,"target":"RISK-01","selector":{"kind":"Mitigation","text":"Use UTC."},"links":[{"relation":"Mitigation","id":"FR-01"}]},
 {"op":%q,"target":"RISK-01","selector":{"kind":"Check","text":"Check both clocks."},"links":[{"relation":"Check","id":"AC-01"}]}`, op, op),
			fmt.Sprintf(`[{"op":%q,"id":"RISK-01","kind":"Mitigation","old":"Use UTC.","target":"FR-01"},
 {"op":%q,"id":"RISK-01","kind":"Check","old":"Check both clocks.","target":"AC-01"}]`, op, op))
	}
	s.request(`{"op":"remove-response","target":"RISK-01","selector":{"kind":"Mitigation","text":"Use UTC."}},
 {"op":"remove-response","target":"RISK-01","selector":{"kind":"Check","text":"Check both clocks."},"links":[{"relation":"Check","id":"AC-02"}]}`,
		`[{"op":"remove-response","id":"RISK-01","kind":"Mitigation","old":"Use UTC."},
 {"op":"remove-response","id":"RISK-01","kind":"Check","old":"Check both clocks."}]`)
}

func (s *installedCommands) retireSubjects() {
	s.request(`{"op":"add","target":"IMP"}`, `[{"op":"add","kind":"IMP","text":"Update screens."}]`, "IMP-02")
	s.request(`{"op":"set-area","target":"IMP-02"}`, `[{"op":"set-area","id":"IMP-02","old":"","new":"Display"}]`)
	s.request(`{"op":"clear-area","target":"IMP-02"}`, `[{"op":"clear-area","id":"IMP-02","old":"Display"}]`)
	for _, side := range []string{"before", "after"} {
		s.request(fmt.Sprintf(`{"op":"move","target":"IMP-02","selector":{%q:"IMP-01"}}`, side), fmt.Sprintf(`[{"op":"move","id":"IMP-02",%q:"IMP-01"}]`, side))
	}
	s.request(goalGrant+`,{"op":"add","target":"NG"},{"op":"add","target":"FR"},{"op":"add","target":"NFR"},{"op":"add","target":"RISK"},{"op":"add","target":"AC","links":[{"relation":"Covers","id":"FR-01"}]}`,
		`[{"op":"add","kind":"G","text":"Note orders."},{"op":"add","kind":"NG","text":"Note refunds."},{"op":"add","kind":"FR","text":"Note payments."},{"op":"add","kind":"NFR","text":"Note delays."},{"op":"add","kind":"RISK","text":"Note late returns."},{"op":"add","kind":"AC","title":"Note time","covers":["FR-01"],"body":"- Constraint: Time is visible."}]`, "G-02", "NG-02", "FR-02", "NFR-02", "RISK-02", "AC-03")
	var grants, input, retire, remove []string
	for _, v := range [][2]string{{"G-02", "Note orders."}, {"NG-02", "Note refunds."}, {"FR-02", "Note payments."}, {"NFR-02", "Note delays."}, {"RISK-02", "Note late returns."}, {"IMP-02", "Update screens."}, {"AC-03", "Note time"}} {
		id, old := v[0], v[1]
		text := "Inspect " + strings.TrimPrefix(old, "Note ")
		grants = append(grants, fmt.Sprintf(`{"op":"replace-text","target":%q,"exact":%q}`, id, text))
		input = append(input, fmt.Sprintf(`{"op":"replace-text","id":%q,"old":%q,"new":%q}`, id, old, text))
		edge := ""
		if id == "AC-03" {
			edge = `,"links":[{"relation":"Covers","id":"FR-01"}]`
		}
		retire = append(retire, fmt.Sprintf(`{"op":"remove","target":%q%s},{"op":"retire","target":%q}`, id, edge, id))
		if id != "AC-03" {
			remove = append(remove, fmt.Sprintf(`{"op":"remove","id":%q,"old":%q}`, id, text))
		}
	}
	s.request(strings.Join(grants, ","), "["+strings.Join(input, ",")+"]")
	s.values["<item-id>"] = "AC-03"
	var focused spec.RequirementsFocus
	raw := s.run("requirements show <id> --item <item-id> --json")
	if err := json.Unmarshal([]byte(raw), &focused); err != nil || focused.Item == nil || !strings.HasPrefix(focused.Item.Block, "- AC-03 (FR-01): Inspect time") || !strings.HasSuffix(focused.Item.Block, "- Constraint: Time is visible.") {
		s.t.Fatal(err, raw)
	}
	remove = append(remove, fmt.Sprintf(`{"op":"remove","id":"AC-03","old":%q}`, focused.Item.Block))
	s.request(strings.Join(retire, ","), "["+strings.Join(remove, ",")+"]")
	body := s.run("requirements show <id>")
	for _, id := range []string{"G-02", "NG-02", "FR-02", "NFR-02", "RISK-02", "IMP-02", "AC-03"} {
		if !strings.Contains(body, "- Retired: "+id) || strings.Contains(body, "- "+id+":") {
			s.t.Fatal("missing reservation", id)
		}
	}
}

func (s *installedCommands) citedImpact() {
	const source = `{"relation":"Sourced from","id":"FR-01"}`
	const citation = `{"relation":"Cites","id":"REF-01"}`
	const links = source + "," + citation
	for _, step := range []struct {
		grant, input string
		added        []string
	}{
		{`{"op":"add","target":"IMP","links":[` + links + `]}`,
			`[{"op":"add","kind":"IMP","sources":["FR-01"],"text":"Update docs [REF-01](research.md)."}]`, []string{"IMP-03"}},
		{`{"op":"remove","target":"IMP-03","links":[` + links + `]},{"op":"retire","target":"IMP-03"}`,
			`[{"op":"remove","id":"IMP-03","old":"Update docs [REF-01](research.md)."}]`, nil},
	} {
		reversed := strings.Replace(step.grant, links, citation+","+source, 1)
		s.refuseDraftEdit(64, "requirements", reversed, step.input, "invalid_input")
		s.request(step.grant, step.input, step.added...)
	}
}

func (s *installedCommands) choices() {
	const source = `"actor":"Owner","date":"2026-12-19","source":"Design call"`
	const ask = `{"op":"ask","target":"Q"}`
	s.request(ask+","+ask+","+ask+","+ask, `[
 {"op":"ask","delegated_to":"Plan","title":"Which clock?","impact":"Select one cutoff.",`+source+`},
 {"op":"ask","delegated_to":"Plan","title":"How to handle equality?","impact":"Test at noon.",`+source+`},
 {"op":"ask","for":"Owner","title":"When to notify?","impact":"Set notification timing.",`+source+`},
 {"op":"ask","for":"Owner","title":"When to record?","impact":"Audit the cutoff.",`+source+`}]`, "Q-01", "Q-02", "Q-03", "Q-04")
	s.request(`{"op":"decide","target":"DEC"},{"op":"answer","target":"DEC","links":[{"relation":"Answers","id":"Q-03"}]},
 {"op":"defer","target":"DEC","links":[{"relation":"Defers","id":"Q-04"}]}`,
		`[{"op":"decide","title":"Use UTC","scope":"Order time","why":"One reference.",`+source+`},
 {"op":"answer","answers":["Q-03"],"scope":"Notifications","title":"Notify at expiry","why":"One signal.",`+source+`},
 {"op":"defer","defers":["Q-04"],"scope":"Notifications","title":"Wait for the audit","why":"Confirm the fields.","revisit_when":"Before approval.",`+source+`}]`, "DEC-01", "DEC-02", "DEC-03")
	s.request(`{"op":"supersede","target":"DEC-03","links":[{"relation":"Supersedes","id":"DEC-03"},{"relation":"Answers","id":"Q-04"}]}`,
		`[{"op":"supersede","id":"DEC-03","answers":["Q-04"],"scope":"Notifications","title":"Record at expiry","why":"Audit confirmed.",`+source+`}]`, "DEC-04")
	before := projectTree(s.t)
	cliResult(s.t, 1, s.args("requirements new <id> --json")...)
	if !maps.Equal(before, projectTree(s.t)) {
		s.t.Fatal("creation overwrote an existing spec")
	}
}
