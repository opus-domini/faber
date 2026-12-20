package cli

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Each caller supplies the independent grants and literal operations. Only
// the installed command can produce the proposal consumed by the next call.
func (s *installedCommands) exercise(role, verb, arg, path, required, input string) authorPreview {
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
	if err := json.Unmarshal([]byte(raw), &preview); err != nil || preview.Review == "" || preview.Proposal.Input != input || preview.Proposal.Scope.Destination != path || !maps.Equal(tree, projectTree(t)) {
		t.Fatal("unexpected proposal", raw, err)
	}
	s.values["<reference>"] = preview.Review
	receipt := callEdit(t, 0, raw, s.args(apply)...)
	var saved authorReceipt
	if err := json.Unmarshal([]byte(receipt), &saved); err != nil || saved.Type != "receipt" || saved.Review != preview.Review || !saved.OK {
		t.Fatal("missing or unrelated receipt", verb, receipt, err)
	}
	s.values["<receipt>"], s.values["<exit>"] = receipt, "0"
	for _, file := range preview.Proposal.Files {
		assertFile(t, s.root+"/"+file.Path, file.After)
	}
	s.verifyExercise(input, verb, preview, raw, reconcile)
	s.verifyTerminated(raw, reconcile, preview.Review)
	return preview
}

// Exercise the installed recovery command without the code or receipt.
// The test process saw the foreground command end. That alone cannot
// prove a successful write, even if the current effects match.
func (s *installedCommands) verifyTerminated(proposal, command, reference string) {
	t := s.t
	t.Helper()
	exit, receipt := s.values["<exit>"], s.values["<receipt>"]
	s.values["<exit>"], s.values["<receipt>"] = "terminated", ""
	before := projectTree(t)
	out := callEdit(t, 1, proposal, s.args(command)...)
	s.values["<exit>"], s.values["<receipt>"] = exit, receipt
	var report authorReconciliation
	if err := json.Unmarshal([]byte(out), &report); err != nil || report.WriterStatus != "terminated" || report.MayStillWrite ||
		report.OK || report.Receipt != "missing" || report.Review != reference || !report.allEffectsMatch() || !maps.Equal(before, projectTree(t)) {
		t.Fatalf("unable to reconcile a confirmed termination: %v %s", err, out)
	}
}

func (s *installedCommands) verifyExercise(input, verb string, preview authorPreview, raw, cmd string) {
	t := s.t
	t.Helper()
	tree := projectTree(t)
	var report authorReconciliation
	args := s.args(cmd)
	var out strings.Builder
	var stderr strings.Builder
	rc := execute(t.Context(), strings.NewReader(raw), &out, &stderr, args, defaultDeps())
	if err := json.Unmarshal([]byte(out.String()), &report); err != nil || report.Receipt != authorMatches || report.Review != preview.Review || len(report.Effects) != len(preview.Proposal.Effects) || !report.allEffectsMatch() || report.WriterStatus != "0" || len(report.Changed) > 0 || !maps.Equal(tree, projectTree(t)) {
		t.Fatalf("%s: %v %s %s", verb, err, out.String(), stderr.String())
	}
	if report.CheckOK && (rc != 0 || !report.OK) || !report.CheckOK && (rc != 1 || report.OK) {
		t.Fatal(rc, out.String())
	}
	if len(report.Files) != len(preview.Proposal.Files) {
		t.Fatal("missing destination in reconciliation", verb, report.Files)
	}
	for i, current := range report.Files {
		proposed := preview.Proposal.Files[i]
		if current.Path != proposed.Path || current.Digest != proposed.AfterDigest || proposed.Permissions == "" || !current.PermissionsMatch || !current.MatchesReviewed {
			t.Fatal("reconciliation lost the reviewed content or permissions", verb, current)
		}
	}
	var requests []map[string]any
	if err := json.Unmarshal([]byte(input), &requests); err != nil {
		t.Fatal(err)
	}
	catalog := authorCapabilities()
	effects := slices.Clone(preview.Proposal.Effects)
	var generated []string
	for _, op := range requests {
		action, _ := op["op"].(string)
		at := slices.IndexFunc(effects, func(e authorEffect) bool { return e.Op == action })
		if at < 0 {
			t.Fatal("no effect for installed request", verb, action)
		}
		e := effects[at]
		effects = slices.Delete(effects, at, at+1)
		c := s.installedCapability(catalog, verb, op)
		if c.Role != preview.Proposal.Scope.Role {
			t.Error("wrong role advertised", c, preview.Proposal.Scope.Role)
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
		generated = append(generated, c.Generated...)
		s.cover(verb, c.Subject, c.Action)
	}
	for _, e := range effects {
		if !slices.Contains(generated, e.Op) {
			t.Error("undeclared generated effect", verb, e.Op)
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
