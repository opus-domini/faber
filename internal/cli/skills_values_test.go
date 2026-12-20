package cli

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/opus-domini/faber/internal/spec"
)

// Read back each addressed value from the published Markdown. The editor's
// proposal and its reconciliation could agree with each other on a wrong value.
func (s *installedCommands) verifyValues(p authorProposal, requests []map[string]any, effects []authorEffect) {
	s.t.Helper()
	previous := maps.Clone(s.values)
	defer func() { s.values = previous }()
	for i, op := range requests {
		e := effects[i]
		switch p.Kind {
		case spec.Requirements:
			s.verifyRequirementValue(op, e)
		case spec.Research, spec.Plan:
			s.verifyDraftValue(p.Kind, op, e)
		case spec.Review:
			if e.Op == "set-field" {
				s.values["<round>"], s.values["<subject>"] = e.Selector["round"], e.ID
				f := s.readReview(reviewItemRead)
				r := f.Recorded
				if r == nil {
					r = f.Pending
				}
				if r == nil || r.ID != op["round"] || len(r.Fields) != 1 || r.Fields[0].ID != e.ID || r.Fields[0].Value != op["text"] {
					s.t.Fatal("wrong evaluation field", op, r)
				}
			}
		}
	}
}

func (s *installedCommands) verifyDraftValue(kind string, op map[string]any, e authorEffect) {
	s.t.Helper()
	selector := "--item <item-id>"
	s.values["<item-id>"] = e.ID
	var want any
	switch e.Op {
	case "set-section", "clear-section":
		s.values["<field>"], selector = e.ID, "--section <field>"
		want, _ = op["new"].(string)
	case "add", "complete", "replace":
		want = op["text"]
		if kind == spec.Research {
			want = fmt.Sprintf("**Source** %s · **Revision** %s · **Claim** %s · **Limitation** %s",
				op["source"], op["revision"], op["claim"], op["limitation"])
		}
	case "decide", "answer", "defer", "supersede":
		want = op["title"]
	default:
		return
	}
	var f draftFocus
	raw := s.run(kind + " show <id> " + selector + " --json")
	if err := json.Unmarshal([]byte(raw), &f); err != nil || f.Item == nil || f.Item.ID != e.ID || f.Item.Text != want {
		s.t.Fatal("wrong draft field", kind, e.ID, want, raw, err)
	}
	if parent := e.Selector["parent"]; parent != "" && f.Item.Parent != parent {
		s.t.Fatal("wrong parent", e, f.Item)
	}
}

func (s *installedCommands) verifyRequirementValue(op map[string]any, e authorEffect) {
	s.t.Helper()
	var f spec.RequirementsFocus
	switch e.Op {
	case "set-section", "clear-section":
		s.values["<field>"] = e.ID
		raw := s.run("requirements show <id> --section <field> --json")
		want, _ := op["new"].(string)
		if err := json.Unmarshal([]byte(raw), &f); err != nil || f.Section == nil || f.Section.Name != e.ID || f.Section.Value != want {
			s.t.Fatal("wrong requirements section", e.ID, want, raw, err)
		}
		s.cover("requirements show", "requirements", "section")
		return
	case "add", "complete", "replace-text", "add-response", "replace-response", "ask", "decide", "answer", "defer", "supersede":
	default:
		return
	}
	s.values["<item-id>"] = e.ID
	raw := s.run("requirements show <id> --item <item-id> --json")
	if err := json.Unmarshal([]byte(raw), &f); err != nil || f.Item == nil || f.Item.ID != e.ID {
		s.t.Fatal(e, raw, err)
	}
	want := op["new"]
	if op["text"] != nil {
		want = op["text"]
	}
	if op["title"] != nil {
		want = op["title"]
	}
	if strings.HasSuffix(e.Op, "-response") {
		if !slices.ContainsFunc(f.Item.Responses, func(r spec.Response) bool { return r.Kind == op["kind"] && r.Text == want }) {
			s.t.Fatal("wrong risk response", op, f.Item.Responses)
		}
	} else if f.Item.Value != want {
		s.t.Fatal("wrong requirements item", op, f.Item.Value)
	}
}
