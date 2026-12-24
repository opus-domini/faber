package spec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/markdown"
)

const draftID = "2026-12/18-test-edited-draft"

// Neither the plan nor research that the record does not cite blocks a decision on
// the requirements, not even when nobody can read them.
func TestApproveNextToUnreadableRecords(t *testing.T) {
	const scope = "<!-- faber:requirements v8 en -->\n\n# Requirements — clock\n\n- **Track** standard (compact)\n- **Status** pending\n\n## 1. Problem and Scope (Including Out of Scope)\n\nOne clock.\n\n- G-01: One rule.\n\n" +
		"## 2. Requirements (FR / NFR)\n\n- FR-01 (G-01): Read one clock.\n- NFR-01: Local only.\n\n## 3. Acceptance Criteria\n\n- AC-01 (FR-01, NFR-01): Read it\n  - When a service asks\n  - Then it reads one clock\n\n## 4. Impacts and Risks (Code, Docs, and Open Questions)\n\n- IMP-01: Change the guide.\n- RISK-01: The clock drifts.\n"
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	path, plan, research := Record{draftID, Requirements}.Path(), Record{draftID, Plan}.Path(), Record{draftID, Research}.Path()
	if err := root.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{path: scope, plan: "Nobody can read this.\n", research: "Nor this.\n"} {
		if err := root.WriteFile(name, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	r := InspectSnapshot(draftID, map[string]string{path: scope})
	r.Records[Plan] = &Document{Report: markdown.Report{Path: plan, State: Unreadable}}
	r.Records[Research] = &Document{Report: markdown.Report{Path: research, State: Unreadable}}
	g := Approval{Actor: "Ana Lima", Date: "2026-12-22", Source: "PR 12", Digest: r.Records[Requirements].Digest}
	if err := r.CheckApproval(root, Requirements, g); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Approve(root, Requirements, g); err != nil {
		t.Fatal(err)
	}
	data, err := root.ReadFile(path)
	if err != nil || !strings.Contains(string(data), "- **Status** approved\n- **Decided by** Ana Lima\n") {
		t.Fatalf("%s %v", data, err)
	}
	// A link is another file that a writer must not replace. It stops only a
	// decision that rests on it.
	other := filepath.Join(root.Name(), "other.md")
	if err := os.WriteFile(other, []byte("Another file.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{plan, research} {
		if err := root.WriteFile(path, []byte(scope), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := root.Remove(name); err != nil {
			t.Fatal(err)
		}
		if err := os.Link(other, filepath.Join(root.Name(), name)); err != nil {
			t.Fatal(err)
		}
		linked := InspectSnapshot(draftID, map[string]string{path: scope, name: "Another file.\n"})
		if _, err := linked.Approve(root, Requirements, g); err != nil {
			t.Fatal(name, err)
		}
	}
	// What needs every record says which one it cannot read.
	if err := checkInputs(root, r.inputsExcept(nil)); err == nil || !strings.Contains(err.Error(), "cannot read "+research+". Check its permissions") {
		t.Fatal(err)
	}
	// An execution record that appears in between still stops it.
	if err := root.WriteFile(path, []byte(scope), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := root.WriteFile(Record{draftID, Execution}.Path(), []byte("# Work\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Approve(root, Requirements, g); err == nil {
		t.Fatal("the execution record has begun")
	}
}
