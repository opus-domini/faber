package cli

import (
	"encoding/json"
	"os"
	"path"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func authorSubmit(t *testing.T, request, scope string, code int, flags ...string) string {
	t.Helper()
	args := []string{"requirements", "edit", workflowID, "--input", "-", "--scope", scope, "--json"}
	return callEdit(t, code, request, append(args, flags...)...)
}

func savedProposal(t *testing.T, request, grant, file string) authorPreview {
	t.Helper()
	body := callEdit(t, 0, request, previewArgs(grant, "--save", file)...)
	var v authorPreview
	if err := json.Unmarshal([]byte(body), &v); err != nil || v.Archive != file || v.Review == "" {
		t.Fatal(err, body)
	}
	assertFile(t, file, body)
	for name, mode := range map[string]os.FileMode{file: 0o600, path.Dir(file): 0o700} {
		info, err := os.Lstat(name)
		if err != nil || info.Mode().Perm() != mode {
			t.Fatal(name, info, err)
		}
	}
	return v
}

func savedAuthorArgs(file, review string) []string {
	return []string{"requirements", "edit", workflowID, "--from", file, "--review", review, "--json"}
}

func TestAuthorProposal(t *testing.T) {
	t.Run("resolve parent without rewriting the supplied permission", func(t *testing.T) {
		scope := authorScope{Required: []authorPermission{{Op: "add", Target: "TASK", Selector: map[string]string{"parent": "@phase", "other": "@phase"}}}}
		if _, err := scope.resolvePermissions(nil); err == nil {
			t.Fatal("accepted missing parent")
		}
		resolved, err := scope.resolvePermissions([]authorEffect{{Op: "add", Target: "M", ID: "M02", As: "phase"}})
		if err != nil || resolved[0].Selector["parent"] != "M02" || resolved[0].Selector["other"] != "@phase" || scope.Required[0].Selector["parent"] != "@phase" {
			t.Fatal(resolved, scope, err)
		}
	})
	const goal = "[" + addGoal + "]"
	t.Run("advertise operations before touching a project", func(t *testing.T) {
		t.Chdir(t.TempDir())
		out := cliResult(t, 0, "-C", "missing", "version", "--json")
		var version versionOutput
		if err := json.Unmarshal([]byte(out), &version); err != nil || version.Authoring.Limits != authorLimits() || version.Authoring.Limits.InputBytes != 1048576 {
			t.Fatal(err, out)
		}
		for _, want := range []struct {
			command, subject, action string
			fields, relations        []string
		}{
			{"spec new", "spec", "new", []string{"slug", "date?", "compact?", "track?"}, nil},
			{"requirements new", "requirements", "new", []string{"compact?", "track?"}, nil},
			{"requirements edit", "DEC", "answer", nil, []string{"Answers", "Affects", "Cites"}},
			{"plan edit", "DEC", "supersede", nil, []string{"Supersedes", "Answers", "Defers", "Affects", "Cites"}},
			{"research edit", "comparison", "set-section", nil, []string{"Uncites", "Cites"}},
			{"plan edit", "TASK", "remove", nil, []string{"Addresses", "Uncites"}},
			{"requirements edit", "FR", "replace-text", nil, []string{"Uncites", "Cites"}},
			{"requirements edit", "IMP", "remove", nil, []string{"Sourced from", "Cites"}},
			{"requirements edit", "no-impacts", "clear-no-impacts", nil, []string{"Uncites"}},
		} {
			if !slices.ContainsFunc(version.Authoring.Operations, func(op authorCapability) bool {
				return op.Command == want.command && op.Subject == want.subject && op.Action == want.action &&
					(want.fields == nil || slices.Equal(op.Fields, want.fields)) && slices.Equal(op.Relations, want.relations)
			}) {
				t.Errorf("missing capability or changed grant order for %v", want)
			}
		}
		found := false
		var literals []string
		for _, op := range version.Authoring.Operations {
			if op.Exact != "" {
				if op.Command != "requirements edit" || op.Action != "replace-text" || op.Exact != "new" {
					t.Fatal("unexpected literal grant", op)
				}
				literals = append(literals, op.Subject)
			}
			if op.Action == "amend" && !slices.Equal(op.Generated, []string{"invalidate"}) {
				t.Fatal("missing approval invalidation", op)
			}
			if op.Role == "requirements" && op.Subject == "AC" && op.Action == "replace-cell" {
				found = op.Phase != "" && op.Refusal != "" && len(op.Selector) >= 4
			}
		}
		slices.Sort(literals)
		if !slices.Equal(literals, []string{"AC", "FR", "G", "IMP", "NFR", "NG", "RISK"}) {
			t.Fatal("literal replacement grants", literals)
		}
		if !found || !slices.Contains(version.Capabilities, "requirements reconcile") {
			t.Fatal(out)
		}
		assertMissing(t, "missing")
	})
	t.Run("closed independent scope", func(t *testing.T) {
		draftProject(t, completeDraft)
		before := projectTree(t)
		for _, bad := range []struct{ request, scope string }{
			{strings.Replace(goal, `"G"`, `"NG"`, 1), goalScope},
			{goal, strings.Replace(goalScope, goalGrant, goalGrant+","+goalGrant, 1)},
			{"[" + addGoal + "," + addGoal + "]", goalScope},
			{goal, strings.Replace(goalScope, "requirements.md", "research.md", 1)},
			{goal, strings.Replace(goalScope, `"requirements"`, `"reviewer"`, 1)},
			{goal, strings.Replace(goalScope, `"create"`, `"G"`, 1)},
			{goal, strings.Replace(goalScope, `"create"`, `"G-02"`, 1)},
			{goal, strings.Replace(goalScope, `"origin"`, `"origin":"other","origin"`, 1)},
			{goal, strings.Replace(goalScope, "ticket 7", "\u200b", 1)},
			{goal, strings.Replace(goalScope, "ticket 7", "&#x3164;", 1)},
			{goal, strings.Replace(goalScope, `"role"`, `"Role"`, 1)},
			{goal, strings.Replace(goalScope, `"role"`, `"unused":true,"role"`, 1)},
			{goal, strings.Replace(goalScope, `"exclude":["create"]`, `"exclude":null`, 1)},
			{`[{"op":"add","kind":"FR","text":"Reference the goal.","goals":["G-01"]}]`, strings.Replace(goalScope, `"G"`, `"FR"`, 1)},
		} {
			out := authorSubmit(t, bad.request, bad.scope, 64, "--save", archiveFile)
			if !strings.Contains(out, "scope") || !reflect.DeepEqual(before, projectTree(t)) {
				t.Fatal(out)
			}
		}
		p := previewDraft(t, completeDraft, goal, goalGrant)
		if p.Proposal.Scope.Origin != "ticket 7" || p.Proposal.Effects[0].Target != "G" || p.Proposal.Effects[0].ID != "G-02" || p.Proposal.Check == nil {
			t.Fatal(p.Raw)
		}
		if err := os.Remove(scopeFile); err != nil {
			t.Fatal(err)
		}
		before = projectTree(t)
		authorSubmit(t, goal, goalScope, 1, "--save", archiveFile)
		if !reflect.DeepEqual(before, projectTree(t)) {
			t.Fatal("an edit created a destination")
		}
	})
	t.Run("same result different selector", func(t *testing.T) {
		body := strings.Replace(completeDraft, "NG-10a | malformed ID", "NG-10a | other", 1)
		draftProject(t, body)
		keyed := "[" + keyCell + "]"
		unique := strings.Replace(keyed, `"where":{"edit":"NG-1"},`, "", 1)
		grant := strings.Replace(cellGrant, `,"key":"edit","value":"NG-1"`, "", 1)
		first := previewDraft(t, body, keyed, cellGrant)
		second := previewDraft(t, body, unique, grant)
		if first.After != second.After || first.Review == second.Review || first.Proposal.Effects[0].Selector["value"] != "NG-1" {
			t.Fatal("controls must differ only in selection and identity")
		}
		callEdit(t, 64, unique, previewArgs(cellGrant, "--dry-run")...)
		callEdit(t, 64, second.Raw, publishArgs(first.Review)...)
		callEdit(t, 64, first.Raw, publishArgs(first.Review[:len(first.Review)-1])...)
		callEdit(t, 64, strings.Replace(first.Raw, first.After, digest("different result"), 1), publishArgs(first.Review)...)
		saved := savedProposal(t, keyed, cellGrant, archiveFile)
		other := savedProposal(t, unique, grant, ".work/tmp/other/proposal.json")
		callEdit(t, 64, "", savedAuthorArgs(other.Archive, saved.Review)...)
		assertFile(t, scopeFile, body)
		callEdit(t, 0, "", savedAuthorArgs(saved.Archive, saved.Review)...)
		assertFile(t, scopeFile, strings.Replace(body, "NG-1 |  malformed ID", "NG-1 |  malformed identifier", 1))
	})
	t.Run("private archive only", func(t *testing.T) {
		draftProject(t, completeDraft)
		for _, name := range []string{"proposal.json", ".work/tmp/proposal.json", "../proposal.json", ".work/notes/slot/proposal.json", ".work/tmp/previews/proposal.json", ".work/tmp/slot/../proposal.json"} {
			authorSubmit(t, goal, goalScope, 64, "--save", name)
		}
		saved := savedProposal(t, goal, goalGrant, archiveFile)
		authorSubmit(t, goal, goalScope, 1, "--save", archiveFile)
		data, err := os.ReadFile(archiveFile)
		if err != nil {
			t.Fatal(err)
		}
		apply := savedAuthorArgs(archiveFile, saved.Review)
		for _, mutation := range []func(*authorPreview){
			func(v *authorPreview) { v.Proposal.Input = " " + v.Proposal.Input },
			func(v *authorPreview) { v.Proposal.Project += "-other" },
			func(v *authorPreview) { v.Proposal.ID += "-other" },
			func(v *authorPreview) { v.Proposal.Files[0].After += "\n" },
			func(v *authorPreview) { v.Proposal.Scope.Origin = "different" },
			func(v *authorPreview) { v.Proposal.Check = nil },
		} {
			var altered authorPreview
			if err := json.Unmarshal(data, &altered); err != nil {
				t.Fatal(err)
			}
			mutation(&altered)
			raw, err := json.Marshal(altered)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(archiveFile, raw, 0600); err != nil {
				t.Fatal(err)
			}
			callEdit(t, 64, "", apply...)
		}
		if err := os.WriteFile(archiveFile, data, 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(archiveFile, 0644); err != nil {
			t.Fatal(err)
		}
		callEdit(t, 1, "", apply...)
		if err := os.Chmod(archiveFile, 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path.Dir(archiveFile), 0755); err != nil {
			t.Fatal(err)
		}
		callEdit(t, 1, "", apply...)
		assertFile(t, scopeFile, completeDraft)
	})
}
