package spec_test

import (
	"os"
	"strings"
	"testing"

	"github.com/opus-domini/faber/internal/manifest"
	"github.com/opus-domini/faber/internal/spec"
)

func TestRequirementsPermissions(t *testing.T) {
	for _, mode := range []os.FileMode{0o640, 0o751, os.ModeSetuid | 0o750, os.ModeSetgid | 0o750, os.ModeSticky | 0o750} {
		t.Run(mode.String(), func(t *testing.T) {
			p := newProject(t)
			name := p.path(spec.Requirements)
			base := p.draft(spec.Requirements)
			if err := p.root.WriteFile(manifest.FileName, []byte(`{"schema_version":4,"faber_version":"dev"}`), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := p.root.Chmod(name, mode); err != nil {
				t.Fatal(err)
			}
			before, err := p.root.Lstat(name)
			if err != nil || before.Mode() != mode {
				t.Fatal("fixture mode", before, err)
			}
			report, err := spec.InspectRequirementsEdit(p.root, id)
			if mode != mode.Perm() {
				if err == nil || !strings.Contains(err.Error(), "special") {
					t.Fatal("expected preview to reject special permissions", err)
				}
				after, err := p.root.Lstat(name)
				if err != nil || !os.SameFile(before, after) || after.Mode() != mode || p.read(spec.Requirements) != base {
					t.Fatal("changed protected draft", after, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			req := spec.RequirementsRequest{ID: id, Before: manifest.HashContent([]byte(base)), Preview: true, Operations: []spec.RequirementOperation{
				{Op: "add", Kind: "G", Text: "Stay local."},
				{Op: "replace-text", ID: "FR-01", Old: "Confirm timeouts", New: "Check timeouts"},
			}}
			preview, err := report.PrepareRequirements(req)
			if err != nil || p.read(spec.Requirements) != base {
				t.Fatal(err)
			}
			req.Preview, req.After = false, preview.After
			edit, err := report.PrepareRequirements(req)
			if err != nil {
				t.Fatal(err)
			}
			if err := report.PublishRequirements(p.root, edit); err != nil {
				t.Fatal(err)
			}
			after, err := p.root.Lstat(name)
			body := p.read(spec.Requirements)
			if err != nil || after.Mode() != mode || os.SameFile(before, after) || !strings.Contains(body, "- G-01: Stay local.") || !strings.Contains(body, "- FR-01: Check timeouts") || manifest.HashContent([]byte(body)) != preview.After {
				t.Fatal(after, err, body)
			}
		})
	}
}
