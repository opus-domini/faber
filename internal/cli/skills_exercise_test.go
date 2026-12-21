package cli

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
)

// Take literal JSON from the installed skill. A new sample needs a caller
// in the workflow that supplies the records it describes.
func (s *installedCommands) sample(skill string, position int) string {
	s.t.Helper()
	samples := s.inputs[skill]
	if position < 1 || position > len(samples) {
		s.t.Fatalf("missing example %d in %s", position, skill)
	}
	input := samples[position-1]
	s.used["json "+skill+" "+input] = true
	return strings.NewReplacer(
		"<id>", s.values["<id>"],
		"<adr-path>", s.values["<adr-path>"],
		"<catalog-path>", s.values["<catalog-path>"],
	).Replace(input)
}

func (s *installedCommands) previewSample(skill, verb, arg string, first int) authorPreview {
	s.t.Helper()
	s.values["<scope>"] = s.sample(skill, first)
	input := s.sample(skill, first+1)
	before := projectTree(s.t)
	raw := callEdit(s.t, 0, input, s.args(verb+" "+arg+` --input - --scope "<scope>" --dry-run --json`)...)
	var p authorPreview
	if err := json.Unmarshal([]byte(raw), &p); err != nil || p.Review == "" || len(p.Proposal.Files) != 1 || p.Proposal.Input != input || !maps.Equal(before, projectTree(s.t)) {
		s.t.Fatal("unexpected proposal for installed example", skill, first, raw, err)
	}
	return p
}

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
	if verb != "preview prepare" {
		s.verifyConcurrentEdit(prepare, apply, reconcile, input)
	}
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
	// The same bytes cannot establish that a writer has finished.
	s.verifyExercise(preview, raw, reconcile, "unknown", "")
	s.values["<exit>"], s.values["<receipt>"] = "0", receipt
	s.coverExercise(verb, requests, direct, preview.Proposal)
	return preview
}

// Change the last destination after inspection. In a two-file ADR edit,
// a stale catalog must stop the writer before it touches the decision.
func (s *installedCommands) verifyConcurrentEdit(prepare, apply, reconcile, input string) {
	t := s.t
	t.Helper()
	tree := projectTree(t)
	raw := callEdit(t, 0, input, s.args(prepare)...)
	var p authorPreview
	if err := json.Unmarshal([]byte(raw), &p); err != nil || len(p.Proposal.Files) == 0 || !maps.Equal(tree, projectTree(t)) {
		t.Fatal("expected a read-only preview", prepare, err)
	}
	f := p.Proposal.Files[len(p.Proposal.Files)-1]
	path := filepath.Join(s.root, f.Path)
	before := readFile(t, path)
	peer := before + "\n"
	if err := os.WriteFile(path, []byte(peer), 0o600); err != nil {
		t.Fatal(err)
	}
	withPeer := projectTree(t)
	s.values["<reference>"] = p.Review
	failure := refusedEdit(t, 1, publishStale, raw, s.args(apply)...)
	if failure.Field != f.Path || !slices.Contains(failure.Changed, "digest") {
		t.Fatal("wrong conflict", failure)
	}
	s.values["<exit>"], s.values["<receipt>"] = "1", ""
	var report authorReconciliation
	response := callEdit(t, 1, raw, s.args(reconcile)...)
	if err := json.Unmarshal([]byte(response), &report); err != nil || report.OK || report.Review != p.Review ||
		report.WriterStatus != "1" || report.Receipt != "missing" || report.MayStillWrite ||
		len(report.Files) != len(p.Proposal.Files) || !maps.Equal(withPeer, projectTree(t)) {
		t.Fatal("expected read-only conflict recovery", response, err)
	}
	for i, current := range report.Files {
		file := p.Proposal.Files[i]
		want := file.Before
		if file.Path == f.Path {
			want = peer
		}
		if current.Path != file.Path || current.Digest != digest(want) || !current.PermissionsMatch ||
			current.MatchesReviewed || current.MatchesBase != (file.Path != f.Path) {
			t.Fatal("wrong surviving file after conflict", current)
		}
	}
	// Restore only this fixture. The success case starts with a fresh preview.
	if err := os.WriteFile(path, []byte(before), 0o600); err != nil || !maps.Equal(tree, projectTree(t)) {
		t.Fatal("failed to restore fixture", path, err)
	}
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
		report.WriterStatus != exit || report.MayStillWrite != (exit == "unknown") || report.Review != preview.Review ||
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

// The example and catalog must agree in both directions. An advertised
// mandatory field or selector must also occur in every successful example.
func checkInstalledKeys[V any](s *installedCommands, c authorCapability, names []string, supplied map[string]V, kind string) {
	s.t.Helper()
	for _, name := range names {
		if _, present := supplied[name]; !strings.HasSuffix(name, "?") && !present {
			s.t.Error("required "+kind+" missing from installed example", operationKey(c), name)
		}
	}
	for name := range supplied {
		if kind == "field" && name == "op" {
			continue
		}
		if !slices.Contains(names, name) && !slices.Contains(names, name+"?") {
			s.t.Error(kind+" missing from catalog", operationKey(c), name)
		}
	}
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
		checkInstalledKeys(s, c, c.Fields, op, "field")
		checkInstalledKeys(s, c, c.Selector, e.Selector, "selector")
		// Consecutive grants may repeat the same relation for different IDs.
		atRelation := 0
		for _, link := range e.Links {
			next := slices.Index(c.Relations, link.Relation)
			if next < atRelation {
				t.Error("relation missing or out of grant order in the catalog", c, e.Links)
			}
			atRelation = max(atRelation, next)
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
