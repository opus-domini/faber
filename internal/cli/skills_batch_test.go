package cli

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func generatedInstalledEffect(op string) bool {
	return op == "retire" || op == "index" || op == "invalidate"
}

// The examples list their grants in expected effect order, including generated
// effects. The caller supplies allocated IDs independently of the CLI response.
func installedEffects(scope authorScope, requests []map[string]any, effects []authorEffect, addedIDs []string) ([]authorEffect, error) {
	if len(effects) != len(scope.Required) {
		return nil, fmt.Errorf("got %d effects for %d grants", len(effects), len(scope.Required))
	}
	var direct []authorEffect
	aliases := map[string]string{}
	for i, e := range effects {
		g := scope.Required[i]
		if g.Path == "" {
			g.Path = scope.Destination
		}
		if e.Op != g.Op || e.Target != g.Target || e.Path != g.Path || !matchesInstalledLinks(g, e, aliases) {
			return nil, fmt.Errorf("effect %d differs from grant %+v: %+v", i, g, e)
		}
		id := g.Target
		if e.Op == "index" {
			id = "index"
		}
		if generatedInstalledEffect(e.Op) {
			if e.ID != id || e.As != "" {
				return nil, fmt.Errorf("unexpected generated effect %d: %+v", i, e)
			}
			continue
		}
		if len(direct) >= len(requests) {
			return nil, fmt.Errorf("unexpected direct effect %d", i)
		}
		op := requests[len(direct)]
		switch e.Op {
		case "add", "ask", "decide", "answer", "defer", "supersede", "add-finding", "amend":
			if len(addedIDs) == 0 || e.ID != addedIDs[0] {
				return nil, fmt.Errorf("unexpected allocation %q at effect %d", e.ID, i)
			}
			id = addedIDs[0]
			addedIDs = addedIDs[1:]
			if e.As != "" {
				aliases["@"+e.As] = id
			}
		case "complete":
			if scope.Role == "review" {
				id = "verdict"
			}
		case "set-field", "clear-field":
			switch {
			case scope.Role == "docs":
				id, _, _ = strings.Cut(filepath.Base(e.Path), "-")
			case e.Target == "boundary":
				id += ":" + g.Selector["name"]
			case e.Target == "delivers":
				id = g.Selector["parent"] + "." + id
			}
		case "create", "set-link":
			id = ""
		}
		if e.ID != id || !matchesInstalledRequest(scope.Role, op, scope.Required[i], e) {
			return nil, fmt.Errorf("effect %d does not implement request %+v: %+v", i, op, e)
		}
		direct = append(direct, e)
	}
	if len(direct) != len(requests) || len(addedIDs) != 0 {
		return nil, fmt.Errorf("unmatched requests or allocations: %d, %v", len(requests)-len(direct), addedIDs)
	}
	return direct, nil
}

// Resolve only the aliases declared by the fixtures, from their pinned IDs.
func matchesInstalledLinks(g authorPermission, e authorEffect, aliases map[string]string) bool {
	if parent, ok := aliases[g.Selector["parent"]]; ok {
		g.Selector = maps.Clone(g.Selector)
		g.Selector["parent"] = parent
	}
	return maps.Equal(g.Selector, e.Selector) && slices.EqualFunc(g.Links, e.Links, func(want, got authorLink) bool {
		if resolved, ok := aliases[want.ID]; ok {
			want.ID = resolved
		}
		return want == got
	})
}

// Compare the request to the literal grant before aliases are resolved.
// This catches a fixture that grants a different parent, round or link.
func matchesInstalledRequest(role string, op map[string]any, g authorPermission, e authorEffect) bool {
	alias, _ := op["as"].(string)
	if e.Op != op["op"] || e.As != alias {
		return false
	}
	if role == "requirements" && e.Op == "replace-text" {
		if g.Exact == nil || *g.Exact != op["new"] {
			return false
		}
	} else if g.Exact != nil {
		return false
	}
	for name, value := range g.Selector {
		switch name {
		case "text":
			if op["old"] != value {
				return false
			}
		case "scenario":
			if op["scenario"] != value && (e.Op != "replace-scenario" || op["old"] != value) {
				return false
			}
		case "key", "value":
			where, _ := op["where"].(map[string]any)
			if len(where) != 1 || where[g.Selector["key"]] != g.Selector["value"] {
				return false
			}
		default:
			if op[name] != value {
				return false
			}
		}
	}
	if e.Op == "add" || e.Op == "add-response" {
		fields := map[string]string{
			"impacts": "Addresses", "criteria": "Validates", "covers": "Covers", "sources": "Sourced from",
			"targets": g.Selector["kind"], "goals": "Supports",
		}
		for name, relation := range fields {
			var ids []any
			for _, link := range g.Links {
				if link.Relation == relation {
					ids = append(ids, link.ID)
				}
			}
			want, _ := op[name].([]any)
			if !slices.Equal(want, ids) {
				return false
			}
		}
	}
	if e.Op == "add" {
		return e.Target == op["kind"]
	}
	if field, ok := op["field"].(string); ok {
		return e.Target == field
	}
	if id, ok := op["id"].(string); ok && role != "docs" {
		return e.Target == id
	}
	return true
}

func sameInstalledEffect(e authorEffect, r authorEffectResult) bool {
	return r.Status == authorMatches && r.Op == e.Op && r.ID == e.ID && r.Target == e.Target &&
		r.Path == e.Path && maps.Equal(e.Selector, r.Selector) &&
		slices.EqualFunc(e.Links, r.Links, func(l authorLink, got authorLinkResult) bool {
			return got.Status == authorMatches && got.Relation == l.Relation && got.ID == l.ID
		})
}

func TestInstalledBatchTargets(t *testing.T) {
	const path = "specs/2026-12/20-deadlines/plan.md"
	scope := authorScope{Role: "plan", Destination: path, Required: []authorPermission{
		{Op: "add", Target: "M"},
		{Op: "add", Target: "TASK", Selector: map[string]string{"parent": "@docs"}, Links: []authorLink{{Relation: "Addresses", ID: "IMP-01"}}},
	}}
	ops := []map[string]any{{"op": "add", "kind": "M", "as": "docs"}, {"op": "add", "kind": "TASK", "parent": "@docs", "impacts": []any{"IMP-01"}}}
	ids := []string{"M02", "M02.TASK01"}
	good := []authorEffect{
		{Op: "add", Target: "M", ID: "M02", As: "docs", Path: path},
		{Op: "add", Target: "TASK", ID: "M02.TASK01", Path: path, Selector: map[string]string{"parent": "M02"}, Links: []authorLink{{Relation: "Addresses", ID: "IMP-01"}}},
	}
	if _, err := installedEffects(scope, ops, good, ids); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]any{"parent": "M01", "impacts": []any{"IMP-02"}, "kind": "VAL"} {
		wrong := []map[string]any{ops[0], maps.Clone(ops[1])}
		wrong[1][name] = change
		if _, err := installedEffects(scope, wrong, good, ids); err == nil {
			t.Error("accepted changed request", name)
		}
	}
	for name, mutate := range map[string]func([]authorEffect){
		"swapped":   func(es []authorEffect) { es[0], es[1] = es[1], es[0] },
		"duplicate": func(es []authorEffect) { es[1] = es[0] },
		"id":        func(es []authorEffect) { es[1].ID = "M02.TASK02" },
		"selector":  func(es []authorEffect) { es[1].Selector = map[string]string{"parent": "M01"} },
		"path":      func(es []authorEffect) { es[1].Path = "other/plan.md" },
		"links":     func(es []authorEffect) { es[1].Links = []authorLink{{Relation: "Addresses", ID: "IMP-02"}} },
	} {
		bad := slices.Clone(good)
		mutate(bad)
		if _, err := installedEffects(scope, ops, bad, ids); err == nil {
			t.Error("accepted", name)
		}
	}
}

func TestInstalledReconciliationIdentity(t *testing.T) {
	const path = "review.md"
	p := authorProposal{
		Kind: "review", ID: "reviewed",
		Files: []authorFile{{Path: path, AfterDigest: "saved", Permissions: "644"}},
		Effects: []authorEffect{
			{Path: path, Op: "set-field", ID: "summary", Target: "summary"},
			{Path: path, Op: "set-field", ID: "next", Target: "next"},
		},
	}
	r := authorReconciliation{
		Kind: "review", ID: "reviewed", WriterStatus: "terminated", Receipt: "missing",
		Files: []authorCurrent{{Path: path, Digest: "saved", PermissionsMatch: true, MatchesReviewed: true}},
		Effects: []authorEffectResult{
			{Path: path, Op: "set-field", ID: "summary", Target: "summary", Status: "matches"},
			{Path: path, Op: "set-field", ID: "next", Target: "next", Status: "matches"},
		},
	}
	if !matchesInstalledProposal(p, r) {
		t.Fatal("expected both surviving fields despite the missing receipt")
	}
	for name, mutate := range map[string]func(*authorReconciliation){
		"empty files":   func(x *authorReconciliation) { x.Files = nil },
		"empty effects": func(x *authorReconciliation) { x.Effects = nil },
		"duplicate":     func(x *authorReconciliation) { x.Effects[1] = x.Effects[0] },
		"swapped":       func(x *authorReconciliation) { slices.Reverse(x.Effects) },
		"lost mode":     func(x *authorReconciliation) { x.Files[0].PermissionsMatch = false },
		"lost effect":   func(x *authorReconciliation) { x.Effects[1].Status = "missing" },
	} {
		bad := r
		bad.Files, bad.Effects = slices.Clone(r.Files), slices.Clone(r.Effects)
		mutate(&bad)
		if matchesInstalledProposal(p, bad) {
			t.Error("accepted", name)
		}
	}
}
