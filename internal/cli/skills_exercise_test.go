package cli

import (
	"encoding/json"
	"fmt"
	"maps"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
)

// Each caller supplies the independent grants and literal operations. Only
// the installed command can produce the proposal consumed by the next call.
func (s *installedCommands) exercise(role, verb, arg, path, required, input string, addedIDs ...string) authorPreview {
	t := s.t
	t.Helper()
	prepare := verb + " " + arg + ` --input - --scope "<scope>" --dry-run --json`
	apply := verb + " " + arg + " --from - --review <reference> --json"
	domain, _, _ := strings.Cut(verb, " ")
	reconcile := domain + " reconcile " + arg + ` --from - --review <reference> --writer-status <exit> --receipt "<receipt>" --json`
	grant := fmt.Sprintf(`{"origin":"Installed workflow example","role":%q,"destination":%q,"required":[%s],"exclude":[]}`, role, path, required)
	var scope authorScope
	if err := json.Unmarshal([]byte(grant), &scope); err != nil || len(scope.Required) == 0 {
		t.Fatal(grant, err)
	}
	tree := projectTree(t)
	s.values["<scope>"] = strings.Replace(grant, `"exclude":[]`, fmt.Sprintf(`"exclude":[%q]`, scope.Required[0].Op), 1)
	callEdit(t, 64, input, s.args(prepare)...)
	if !maps.Equal(tree, projectTree(t)) {
		t.Fatal("denied scope changed a file", verb)
	}
	s.values["<scope>"] = grant
	raw := callEdit(t, 0, input, s.args(prepare)...)
	var preview authorPreview
	if err := json.Unmarshal([]byte(raw), &preview); err != nil || preview.Review == "" || preview.Proposal.Input != input || !reflect.DeepEqual(preview.Proposal.Scope, scope) || !maps.Equal(tree, projectTree(t)) {
		t.Fatal("unexpected proposal", raw, err)
	}
	var requests []map[string]any
	if err := json.Unmarshal([]byte(input), &requests); err != nil {
		t.Fatal(err)
	}
	direct, err := installedEffects(scope, requests, preview.Proposal.Effects, addedIDs)
	if err != nil {
		t.Fatal(verb, err)
	}
	s.values["<reference>"] = preview.Review
	receipt := callEdit(t, 0, raw, s.args(apply)...)
	var saved authorReceipt
	if err := json.Unmarshal([]byte(receipt), &saved); err != nil || saved.Type != "receipt" || saved.Review != preview.Review || !saved.OK {
		t.Fatal("missing or unrelated receipt", verb, receipt, err)
	}
	s.verifyPublication(tree, preview.Proposal)
	s.verifyValues(preview.Proposal, requests, direct)
	s.verifyExercise(preview, raw, reconcile, "0", receipt)
	// We saw the writer end. Without its reply a match cannot prove authorship.
	s.verifyExercise(preview, raw, reconcile, "terminated", "")
	s.values["<exit>"], s.values["<receipt>"] = "0", receipt
	s.coverExercise(verb, requests, direct, preview.Proposal)
	return preview
}

// No other file or mode may change, even in a different project.
func (s *installedCommands) verifyPublication(before map[string]string, p authorProposal) {
	t := s.t
	t.Helper()
	after := projectTree(t)
	paths := map[string]bool{}
	for _, effect := range p.Effects {
		paths[effect.Path] = true
	}
	for _, file := range p.Files {
		if !paths[file.Path] || file.AfterDigest != digest(file.After) {
			t.Fatal("unexpected or duplicate file", file.Path)
		}
		delete(paths, file.Path)
		path := filepath.Join(filepath.Base(s.root), file.Path)
		if file.Create {
			if p.Kind != "preview" || before[path] != "" {
				t.Fatal("unexpected creation", path)
			}
			before[path] = "-rw-r--r--" + digest(file.After)
			for dir := filepath.Dir(path); before[dir] == ""; dir = filepath.Dir(dir) {
				before[dir] = after[dir]
			}
		} else {
			mode, ok := strings.CutSuffix(before[path], digest(file.Before))
			if !ok {
				t.Fatal("wrong base", path)
			}
			before[path] = mode + digest(file.After)
		}
		assertFile(t, s.root+"/"+file.Path, file.After)
	}
	if len(paths) != 0 || !maps.Equal(before, after) {
		t.Fatal("publication changed the wrong paths or permissions", p.Kind, paths)
	}
}

func (s *installedCommands) verifyExercise(preview authorPreview, raw, cmd, exit, receipt string) {
	t := s.t
	t.Helper()
	s.values["<exit>"], s.values["<receipt>"] = exit, receipt
	tree := projectTree(t)
	var report authorReconciliation
	var out, stderr strings.Builder
	rc := execute(t.Context(), strings.NewReader(raw), &out, &stderr, s.args(cmd), defaultDeps())
	wantReceipt := authorMatches
	if receipt == "" {
		wantReceipt = "missing"
	}
	if err := json.Unmarshal([]byte(out.String()), &report); err != nil || report.Receipt != wantReceipt ||
		report.WriterStatus != exit || report.MayStillWrite || report.Review != preview.Review ||
		!matchesInstalledProposal(preview.Proposal, report) || !maps.Equal(tree, projectTree(t)) {
		t.Fatalf("%s: %v %s %s", cmd, err, out.String(), stderr.String())
	}
	wantOK := report.CheckOK && receipt != ""
	if report.OK != wantOK || (wantOK && rc != 0) || (!wantOK && rc != 1) {
		t.Fatal(rc, out.String())
	}
}

func matchesInstalledProposal(p authorProposal, r authorReconciliation) bool {
	if p.Kind != r.Kind || p.ID != r.ID || len(r.Changed) != 0 || len(p.Files) == 0 || len(p.Effects) == 0 {
		return false
	}
	return slices.EqualFunc(p.Files, r.Files, func(f authorFile, current authorCurrent) bool {
		return current.Path == f.Path && current.Digest == f.AfterDigest && f.Permissions != "" &&
			current.PermissionsMatch && current.MatchesReviewed && !current.Absent
	}) && slices.EqualFunc(p.Effects, r.Effects, sameInstalledEffect)
}

func (s *installedCommands) coverExercise(verb string, requests []map[string]any, direct []authorEffect, proposal authorProposal) {
	t := s.t
	t.Helper()
	catalog := authorCapabilities()
	var caps []authorCapability
	for i, op := range requests {
		e := direct[i]
		c := s.installedCapability(catalog, verb, op)
		if c.Role != proposal.Scope.Role {
			t.Error("wrong role advertised", c, proposal.Scope.Role)
		}
		for name := range op {
			if name != "op" && !slices.Contains(c.Fields, name) && !slices.Contains(c.Fields, name+"?") {
				t.Error("field missing from catalog", c, name)
			}
		}
		// Consecutive grants may repeat the same relation for different IDs.
		atRelation := 0
		for _, link := range e.Links {
			next := slices.Index(c.Relations, link.Relation)
			if next < atRelation {
				t.Error("relation missing or out of grant order in the catalog", c, e.Links)
			}
			atRelation = max(atRelation, next)
		}
		for name := range e.Selector {
			if !slices.Contains(c.Selector, name) && !slices.Contains(c.Selector, name+"?") {
				t.Error("selector missing from catalog", c, name)
			}
		}
		caps = append(caps, c)
		s.cover(verb, c.Subject, c.Action)
	}
	// A retirement belongs to its removal. An invalidation or index belongs
	// to the amendment or review operation that precedes it in these examples.
	parent := -1
	for _, e := range proposal.Effects {
		if !generatedInstalledEffect(e.Op) {
			parent++
			continue
		}
		if parent < 0 || !slices.Contains(caps[parent].Generated, e.Op) || e.Op == "retire" && e.ID != direct[parent].ID {
			t.Error("undeclared or unrelated generated effect", verb, e)
		}
	}
}

func (s *installedCommands) installedCapability(catalog authorCatalog, verb string, op map[string]any) authorCapability {
	s.t.Helper()
	var possible []authorCapability
	for _, c := range catalog.Operations {
		if c.Command == verb && c.Action == op["op"] {
			possible = append(possible, c)
		}
	}
	if len(possible) == 1 {
		return possible[0]
	}
	subject, _ := op["field"].(string)
	if subject == "" {
		subject, _ = op["kind"].(string)
	}
	if subject == "" {
		id, _ := op["id"].(string)
		subject, _, _ = strings.Cut(id, "-")
		if parent, child, ok := strings.Cut(subject, "."); ok && strings.HasPrefix(parent, "M") {
			subject = child
		}
		subject = strings.TrimRight(subject, "0123456789")
	}
	for _, c := range possible {
		if c.Subject == subject {
			return c
		}
	}
	s.t.Fatal("no installed capability", verb, subject, op["op"])
	return authorCapability{}
}

func (s *installedCommands) cover(command, subject, action string) {
	s.t.Helper()
	s.used["covered "+command+"/"+subject+"/"+action] = true
}
