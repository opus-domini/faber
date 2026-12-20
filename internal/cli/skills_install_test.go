package cli

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/manifest"
)

// Simulate eight older managed skills, each with a baseline the updater can
// verify. Leave the owner's files and record content outside this transaction.
func updateInstalledSkills(t *testing.T, root string) {
	t.Helper()
	file := root + "/.faber.json"
	var m manifest.Manifest
	if err := json.Unmarshal([]byte(readFile(t, file)), &m); err != nil {
		t.Fatal(err)
	}
	current := map[string]string{}
	for rel := range m.ManagedFiles {
		if !strings.HasSuffix(rel, "/SKILL.md") {
			continue
		}
		path := root + "/" + rel
		current[path] = readFile(t, path)
		older := strings.ReplaceAll(current[path], "faber version --json", "earlier capability check")
		if older == current[path] {
			t.Fatal("missing capability check", rel)
		}
		putFile(t, path, older)
		m.ManagedFiles[rel] = digest(older)
	}
	if len(current) != 8 {
		t.Fatal("wrong installed skill count", len(current))
	}
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	putFile(t, file, string(data))
	prior := projectTree(t)
	cliResult(t, 0, "-C", root, "update", "--dry-run", "--json")
	if !maps.Equal(prior, projectTree(t)) {
		t.Fatal("update preview changed the installation")
	}
	cliResult(t, 0, "-C", root, "update", "--json")
	for path, body := range current {
		assertFile(t, path, body)
	}
}

func (s *installedCommands) support() authorCatalog {
	t := s.t
	before := projectTree(t)
	var v versionOutput
	if err := json.Unmarshal([]byte(s.run("version --json")), &v); err != nil {
		t.Fatal(err)
	}
	if v.Authoring.Limits.Version != 1 || len(v.Authoring.Operations) == 0 || !maps.Equal(before, projectTree(t)) {
		t.Fatal("unavailable or impure capability discovery")
	}
	for template := range s.examples {
		command, _, _ := strings.Cut(template, " ")
		if !slices.Contains(v.Capabilities, command) {
			words := strings.Fields(template)
			if len(words) < 2 || !slices.Contains(v.Capabilities, strings.Join(words[:2], " ")) {
				t.Fatal("unsupported installed example", template)
			}
		}
	}
	if help := cliResult(t, 0, "status", "--help"); !strings.Contains(help, "faber version --json") {
		t.Fatalf("missing capability discovery: %s", help)
	}
	return v.Authoring
}

func (s *installedCommands) checkCoverage(c authorCatalog) {
	seen := map[string]bool{}
	for _, operation := range c.Operations {
		key := "covered " + operation.Command + "/" + operation.Subject + "/" + operation.Action
		if seen[key] || operation.Role == "" || operation.Phase == "" || operation.Refusal == "" {
			s.t.Error("incomplete or duplicate operation", operation)
		}
		for _, names := range [][]string{operation.Fields, operation.Selector, operation.Relations, operation.Generated} {
			for i, name := range names {
				if name == "" || slices.Contains(names[:i], name) {
					s.t.Error("empty or duplicate capability field", operation)
				}
			}
		}
		seen[key] = true
		if !s.used[key] {
			s.t.Error("no installed invocation for", key)
		}
	}
	for key := range s.used {
		if strings.HasPrefix(key, "covered ") && !seen[key] {
			s.t.Error("undiscoverable installed operation", key)
		}
	}
	s.t.Logf("exercised %d installed examples and %d operations from all eight skills", len(s.examples), len(seen))
}
